package handler

import (
	"net/http"

	"github.com/avalarin/vibify/internal/mcp"
)

type MCPHandler struct {
	server *mcp.Server
}

func NewMCPHandler(server *mcp.Server) *MCPHandler {
	return &MCPHandler{server: server}
}

func (h *MCPHandler) SSE(w http.ResponseWriter, r *http.Request) {
	h.server.HandleSSE(w, r)
}

func (h *MCPHandler) Message(w http.ResponseWriter, r *http.Request) {
	h.server.HandleMessage(w, r)
}

func (h *MCPHandler) StreamableHTTP(w http.ResponseWriter, r *http.Request) {
	h.server.HandleStreamableHTTP(w, r)
}
