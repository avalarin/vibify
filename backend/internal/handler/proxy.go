package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/avalarin/vibify/internal/repository"
)

var templateParamRe = regexp.MustCompile(`\{(\w+)\}`)

// privateIPNets lists IP ranges that must not be reachable via the proxy.
var privateIPNets []*net.IPNet

func init() {
	for _, cidr := range []string{
		"127.0.0.0/8",    // loopback
		"10.0.0.0/8",     // RFC 1918
		"172.16.0.0/12",  // RFC 1918
		"192.168.0.0/16", // RFC 1918
		"169.254.0.0/16", // link-local (AWS IMDS etc.)
		"100.64.0.0/10",  // shared address space
		"::1/128",        // IPv6 loopback
		"fc00::/7",       // IPv6 ULA
		"fe80::/10",      // IPv6 link-local
	} {
		_, n, _ := net.ParseCIDR(cidr)
		privateIPNets = append(privateIPNets, n)
	}
}

func isPrivateIP(ip net.IP) bool {
	for _, n := range privateIPNets {
		if n.Contains(ip) {
			return true
		}
	}
	return false
}

// validateProxyURL checks that the URL is safe to proxy to: https/http only,
// and the resolved host does not fall in a private/loopback range.
func validateProxyURL(rawURL string) error {
	u, err := url.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("invalid url: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("url scheme must be http or https")
	}
	host := u.Hostname()
	ips, err := net.LookupHost(host)
	if err != nil {
		return fmt.Errorf("cannot resolve host: %w", err)
	}
	for _, ipStr := range ips {
		ip := net.ParseIP(ipStr)
		if ip == nil {
			continue
		}
		if isPrivateIP(ip) {
			return fmt.Errorf("requests to private or loopback addresses are not allowed")
		}
	}
	return nil
}

const (
	proxyRequestMaxBytes  = 1 << 20  // 1 MB incoming request body
	proxyResponseMaxBytes = 10 << 20 // 10 MB upstream response body
)

type ProxyHandler struct {
	apiRepo     *repository.APIRepo
	projectRepo *repository.ProjectRepo
	httpClient  *http.Client
}

func NewProxyHandler(apiRepo *repository.APIRepo, projectRepo *repository.ProjectRepo) *ProxyHandler {
	return &ProxyHandler{
		apiRepo:     apiRepo,
		projectRepo: projectRepo,
		httpClient:  &http.Client{Timeout: 30 * time.Second},
	}
}

// proxyRequest is posted by a published page. Auth is via projectId (the project's public UUID),
// which is baked into the page by the MCP agent at publish time.
type proxyRequest struct {
	ProjectID string            `json:"projectId"`
	APIID     string            `json:"apiId"`
	Params    map[string]string `json:"params"`
}

func substituteTemplate(s string, params map[string]string, used map[string]bool) string {
	return templateParamRe.ReplaceAllStringFunc(s, func(match string) string {
		sub := templateParamRe.FindStringSubmatch(match)
		if len(sub) < 2 {
			return match
		}
		key := sub[1]
		if val, ok := params[key]; ok {
			used[key] = true
			return val
		}
		return match
	})
}

// extractProjectIDFromReferer tries to parse the project public UUID from a Referer
// URL of the form https://host/p/{uuid}[/...]. Returns empty string if not found.
func extractProjectIDFromReferer(referer string) string {
	u, err := url.Parse(referer)
	if err != nil {
		return ""
	}
	parts := strings.SplitN(strings.TrimPrefix(u.Path, "/"), "/", 3)
	if len(parts) >= 2 && parts[0] == "p" {
		if _, err := uuid.Parse(parts[1]); err == nil {
			return parts[1]
		}
	}
	return ""
}

func (h *ProxyHandler) Call(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, proxyRequestMaxBytes)

	var req proxyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("[proxy] bad request: decode error: %v", err)
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	// Fallback: if projectId not in body, try to extract from Referer header.
	// Pages generated before projectId was introduced won't include it in the body.
	if req.ProjectID == "" {
		req.ProjectID = extractProjectIDFromReferer(r.Header.Get("Referer"))
		if req.ProjectID != "" {
			log.Printf("[proxy] projectId extracted from Referer: %s", req.ProjectID)
		}
	}

	projectPublicID, err := uuid.Parse(req.ProjectID)
	if err != nil {
		log.Printf("[proxy] bad request: invalid projectId=%q referer=%q", req.ProjectID, r.Header.Get("Referer"))
		writeError(w, http.StatusBadRequest, "invalid projectId")
		return
	}

	apiID, err := uuid.Parse(req.APIID)
	if err != nil {
		log.Printf("[proxy] bad request: invalid apiId=%q", req.APIID)
		writeError(w, http.StatusBadRequest, "invalid apiId")
		return
	}

	log.Printf("[proxy] call projectId=%s apiId=%s", projectPublicID, apiID)

	// Resolve project → owner
	project, err := h.projectRepo.FindByPublicID(r.Context(), projectPublicID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			log.Printf("[proxy] project not found projectId=%s", projectPublicID)
			writeError(w, http.StatusNotFound, "project not found")
			return
		}
		log.Printf("[proxy] error looking up project projectId=%s: %v", projectPublicID, err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	// Resolve API
	userAPI, err := h.apiRepo.FindByID(r.Context(), apiID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			log.Printf("[proxy] api not found apiId=%s", apiID)
			writeError(w, http.StatusNotFound, "api not found")
			return
		}
		log.Printf("[proxy] error looking up api apiId=%s: %v", apiID, err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	// Auth: project owner must own the API
	if project.UserID != userAPI.UserID {
		log.Printf("[proxy] forbidden: projectUserID=%s apiUserID=%s projectId=%s apiId=%s",
			project.UserID, userAPI.UserID, projectPublicID, apiID)
		writeError(w, http.StatusForbidden, "api not accessible from this project")
		return
	}

	if req.Params == nil {
		req.Params = make(map[string]string)
	}

	used := make(map[string]bool)

	// Substitute URL template params
	finalURL := substituteTemplate(userAPI.URL, req.Params, used)

	// Substitute header value template params
	finalHeaders := make(map[string]string, len(userAPI.Headers))
	for k, v := range userAPI.Headers {
		finalHeaders[k] = substituteTemplate(v, req.Params, used)
	}

	// Remaining params not used in URL or headers
	remaining := make(map[string]string)
	for k, v := range req.Params {
		if !used[k] {
			remaining[k] = v
		}
	}

	// SSRF: validate the final URL before dialling
	if err := validateProxyURL(finalURL); err != nil {
		log.Printf("[proxy] ssrf block projectId=%s apiId=%s url=%q reason=%v",
			projectPublicID, apiID, finalURL, err)
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	method := strings.ToUpper(userAPI.Method)

	var bodyReader io.Reader
	var outReq *http.Request

	switch method {
	case "GET", "HEAD", "DELETE":
		// Append remaining params as query string
		if len(remaining) > 0 {
			parsed, parseErr := url.Parse(finalURL)
			if parseErr != nil {
				log.Printf("[proxy] bad url after substitution apiId=%s url=%q: %v", apiID, finalURL, parseErr)
				writeError(w, http.StatusBadRequest, "invalid url after parameter substitution")
				return
			}
			q := parsed.Query()
			for k, v := range remaining {
				q.Set(k, v)
			}
			parsed.RawQuery = q.Encode()
			finalURL = parsed.String()
		}
		outReq, err = http.NewRequestWithContext(r.Context(), method, finalURL, nil)
	default:
		// POST/PUT/PATCH: remaining params become JSON body
		if len(remaining) > 0 {
			bodyBytes, _ := json.Marshal(remaining)
			bodyReader = bytes.NewReader(bodyBytes)
		} else {
			bodyReader = bytes.NewReader([]byte("{}"))
		}
		outReq, err = http.NewRequestWithContext(r.Context(), method, finalURL, bodyReader)
		if err == nil {
			outReq.Header.Set("Content-Type", "application/json")
		}
	}

	if err != nil {
		log.Printf("[proxy] failed to build request apiId=%s method=%s url=%q: %v", apiID, method, finalURL, err)
		writeError(w, http.StatusBadRequest, "failed to build request")
		return
	}

	// Set stored headers (may override Content-Type if user defined one)
	for k, v := range finalHeaders {
		outReq.Header.Set(k, v)
	}

	log.Printf("[proxy] upstream %s %s apiId=%s projectId=%s", method, finalURL, apiID, projectPublicID)

	resp, err := h.httpClient.Do(outReq)
	if err != nil {
		log.Printf("[proxy] upstream error apiId=%s url=%q: %v", apiID, finalURL, err)
		writeError(w, http.StatusBadGateway, "upstream request failed")
		return
	}
	defer resp.Body.Close()

	log.Printf("[proxy] upstream response status=%d apiId=%s projectId=%s", resp.StatusCode, apiID, projectPublicID)

	// Forward content-type and status code; stream body with size cap
	if ct := resp.Header.Get("Content-Type"); ct != "" {
		w.Header().Set("Content-Type", ct)
	}
	w.WriteHeader(resp.StatusCode)
	_, _ = io.Copy(w, io.LimitReader(resp.Body, proxyResponseMaxBytes))
}
