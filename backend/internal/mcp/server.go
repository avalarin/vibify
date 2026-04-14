package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"sync"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/avalarin/vibify/internal/repository"
)

// maxBodySize limits MCP message POST bodies to 16 MB to prevent memory exhaustion.
const maxBodySize = 16 << 20

type session struct {
	userID uuid.UUID
	msgCh  chan []byte
	done   chan struct{}
}

type Server struct {
	sessions sync.Map
	tools    *ToolSet
	baseURL  string
	userRepo *repository.UserRepo
}

func NewServer(tools *ToolSet, userRepo *repository.UserRepo, baseURL string) *Server {
	return &Server{
		tools:    tools,
		userRepo: userRepo,
		baseURL:  baseURL,
	}
}

type Request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      any             `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

type Response struct {
	JSONRPC string    `json:"jsonrpc"`
	ID      any       `json:"id"`
	Result  any       `json:"result,omitempty"`
	Error   *RPCError `json:"error,omitempty"`
}

type RPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (s *Server) HandleSSE(w http.ResponseWriter, r *http.Request) {
	tokenStr := chi.URLParam(r, "token")
	token, err := uuid.Parse(tokenStr)
	if err != nil {
		http.Error(w, "invalid token", http.StatusUnauthorized)
		return
	}

	user, err := s.userRepo.FindByMCPToken(r.Context(), token)
	if err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	// Check flusher support before writing any headers so we can still send an error response.
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming not supported", http.StatusInternalServerError)
		return
	}

	sessionID := uuid.New().String()
	sess := &session{
		userID: user.ID,
		msgCh:  make(chan []byte, 32),
		done:   make(chan struct{}),
	}
	s.sessions.Store(sessionID, sess)
	defer func() {
		s.sessions.Delete(sessionID)
		close(sess.done)
	}()

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	// Send endpoint event so the client knows where to POST messages.
	endpointURL := fmt.Sprintf("%s/mcp/%s/message?sessionId=%s", s.baseURL, tokenStr, sessionID)
	_, _ = fmt.Fprintf(w, "event: endpoint\ndata: %s\n\n", endpointURL)
	flusher.Flush()

	ctx := r.Context()
	for {
		select {
		case <-ctx.Done():
			return
		case msg, ok := <-sess.msgCh:
			if !ok {
				return
			}
			_, _ = fmt.Fprintf(w, "event: message\ndata: %s\n\n", string(msg))
			flusher.Flush()
		}
	}
}

// HandleStreamableHTTP implements the MCP Streamable HTTP transport (2025-03-26).
// Claude Desktop sends a POST to the SSE endpoint with a JSON-RPC body and
// expects a JSON response. All our tools are synchronous so we respond inline.
func (s *Server) HandleStreamableHTTP(w http.ResponseWriter, r *http.Request) {
	tokenStr := chi.URLParam(r, "token")
	token, err := uuid.Parse(tokenStr)
	if err != nil {
		http.Error(w, "invalid token", http.StatusUnauthorized)
		return
	}
	user, err := s.userRepo.FindByMCPToken(r.Context(), token)
	if err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxBodySize)
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "read error", http.StatusBadRequest)
		return
	}

	var req Request
	if err := json.Unmarshal(body, &req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	resp := s.dispatch(r.Context(), user.ID, &req)
	if resp == nil {
		// Notification — no response body needed.
		w.WriteHeader(http.StatusAccepted)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

func (s *Server) HandleMessage(w http.ResponseWriter, r *http.Request) {
	tokenStr := chi.URLParam(r, "token")
	token, err := uuid.Parse(tokenStr)
	if err != nil {
		http.Error(w, "invalid token", http.StatusUnauthorized)
		return
	}

	user, err := s.userRepo.FindByMCPToken(r.Context(), token)
	if err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	sessionID := r.URL.Query().Get("sessionId")
	val, ok := s.sessions.Load(sessionID)
	if !ok {
		http.Error(w, "session not found", http.StatusNotFound)
		return
	}
	sess := val.(*session)

	// Ensure the session belongs to the token owner to prevent cross-user routing.
	if sess.userID != user.ID {
		http.Error(w, "session mismatch", http.StatusForbidden)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxBodySize)
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "read error", http.StatusBadRequest)
		return
	}

	var req Request
	if err := json.Unmarshal(body, &req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	// Detach from the request context so DB work completes even if the client
	// disconnects after receiving the 202. (context.WithoutCancel is Go 1.21+)
	dispatchCtx := context.WithoutCancel(r.Context())
	go func() {
		resp := s.dispatch(dispatchCtx, user.ID, &req)
		if resp == nil {
			return
		}
		data, err := json.Marshal(resp)
		if err != nil {
			log.Printf("marshal response error: %v", err)
			return
		}
		select {
		case sess.msgCh <- data:
		case <-sess.done:
		}
	}()

	w.WriteHeader(http.StatusAccepted)
}

func (s *Server) dispatch(ctx context.Context, userID uuid.UUID, req *Request) *Response {
	makeResp := func(result any, rpcErr *RPCError) *Response {
		return &Response{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  result,
			Error:   rpcErr,
		}
	}

	switch req.Method {
	case "initialize":
		return makeResp(map[string]any{
			"protocolVersion": "2024-11-05",
			"capabilities":    map[string]any{"tools": map[string]any{}},
			"serverInfo":      map[string]any{"name": "vibify", "version": "1.0.0"},
		}, nil)

	case "notifications/initialized":
		// No response needed per MCP spec.
		return nil

	case "tools/list":
		tools := s.tools.ListTools()
		return makeResp(map[string]any{"tools": tools}, nil)

	case "tools/call":
		var params struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &params); err != nil {
			return makeResp(nil, &RPCError{Code: -32602, Message: "invalid params"})
		}
		result, err := s.tools.CallTool(ctx, userID, params.Name, params.Arguments)
		if err != nil {
			return makeResp(nil, &RPCError{Code: -32603, Message: err.Error()})
		}
		return makeResp(result, nil)

	default:
		return makeResp(nil, &RPCError{Code: -32601, Message: fmt.Sprintf("method not found: %s", req.Method)})
	}
}
