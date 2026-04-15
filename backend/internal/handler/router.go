package handler

import (
	"embed"
	"io/fs"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"

	"github.com/avalarin/vibify/internal/middleware"
)

//go:embed static
var staticFiles embed.FS

func NewRouter(
	authHandler *AuthHandler,
	adminHandler *AdminHandler,
	inviteHandler *InviteHandler,
	pagesHandler *PagesHandler,
	mcpHandler *MCPHandler,
	apisHandler *APIsHandler,
	proxyHandler *ProxyHandler,
	dataTablesHandler *DataTablesHandler,
	dataRecordsPublicHandler *DataRecordsPublicHandler,
	dataRecordsAdminHandler *DataRecordsAdminHandler,
	openAPIHandler *OpenAPIHandler,
	sessionStore *middleware.Store,
) http.Handler {
	r := chi.NewRouter()

	r.Use(skipHealthLogger)
	r.Use(chimiddleware.Recoverer)
	r.Use(corsMiddleware)

	// Public page serving
	r.Get("/p/{publicID}", pagesHandler.ServeRoot)
	r.Get("/p/{publicID}/{filename}", pagesHandler.ServeFile)

	// MCP endpoints (auth via token in URL)
	// GET: old SSE transport (2024-11-05) — kept for backward compat
	// POST: new Streamable HTTP transport (2025-03-26) used by current Claude Desktop
	r.Get("/mcp/{token}/sse", mcpHandler.SSE)
	r.Post("/mcp/{token}/sse", mcpHandler.StreamableHTTP)
	r.Post("/mcp/{token}/message", mcpHandler.Message)

	// Public OpenAPI spec — used by agents and developers
	r.Get("/api/openapi.json", openAPIHandler.Spec)

	// Health check (used by docker rollout script)
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	})

	// Auth API
	r.Post("/api/auth/request-code", authHandler.RequestCode)
	r.Post("/api/auth/verify-code", authHandler.VerifyCode)
	r.Post("/api/logout", authHandler.Logout)

	// Invite API (public)
	r.Get("/api/invite/{token}", inviteHandler.ValidateInvite)
	r.Post("/api/invite/{token}/code", inviteHandler.RequestInviteCode)
	r.Post("/api/invite/{token}/verify", inviteHandler.VerifyInviteCode)

	// Admin API (requires session auth)
	r.Group(func(r chi.Router) {
		r.Use(middleware.RequireAuth(sessionStore))
		r.Get("/api/admin/me", adminHandler.Me)
		r.Post("/api/admin/invites", inviteHandler.CreateInvite)
		r.Get("/api/admin/apis", apisHandler.List)
		r.Post("/api/admin/apis", apisHandler.Create)
		r.Put("/api/admin/apis/{id}", apisHandler.Update)
		r.Delete("/api/admin/apis/{id}", apisHandler.Delete)
		r.Get("/api/admin/tables", dataTablesHandler.List)
		r.Post("/api/admin/tables", dataTablesHandler.Create)
		r.Get("/api/admin/tables/{id}", dataTablesHandler.Get)
		r.Put("/api/admin/tables/{id}", dataTablesHandler.Update)
		r.Delete("/api/admin/tables/{id}", dataTablesHandler.Delete)
		r.Post("/api/admin/tables/{id}/columns", dataTablesHandler.AddColumn)
		r.Delete("/api/admin/tables/{id}/columns/{colName}", dataTablesHandler.DropColumn)
		r.Put("/api/admin/tables/{id}/columns/{colName}", dataTablesHandler.RenameColumn)
		r.Get("/api/admin/tables/{id}/records", dataRecordsAdminHandler.List)
		r.Post("/api/admin/tables/{id}/records", dataRecordsAdminHandler.Insert)
		r.Put("/api/admin/tables/{id}/records/{rowId}", dataRecordsAdminHandler.Update)
		r.Delete("/api/admin/tables/{id}/records/{rowId}", dataRecordsAdminHandler.DeleteOne)
		r.Delete("/api/admin/tables/{id}/records", dataRecordsAdminHandler.BulkDelete)
	})

	// Proxy: auth via projectId (public UUID) — no session cookie needed from sandboxed pages
	r.Post("/api/proxy/call", proxyHandler.Call)

	// Data records: auth via projectId (public UUID)
	r.Post("/api/data/{tableId}/records", dataRecordsPublicHandler.Insert)
	r.Get("/api/data/{tableId}/records", dataRecordsPublicHandler.List)
	r.Put("/api/data/{tableId}/records/{rowId}", dataRecordsPublicHandler.Update)
	r.Patch("/api/data/{tableId}/records/{rowId}", dataRecordsPublicHandler.Update)
	r.Delete("/api/data/{tableId}/records/{rowId}", dataRecordsPublicHandler.Delete)

	// SPA fallback
	r.Get("/*", spaHandler())

	return r
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func spaHandler() http.HandlerFunc {
	subFS, err := fs.Sub(staticFiles, "static")
	if err != nil {
		panic(err)
	}
	fileServer := http.FileServer(http.FS(subFS))

	return func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path

		// Check if it looks like a static asset (has a file extension)
		if hasFileExtension(path) {
			fileServer.ServeHTTP(w, r)
			return
		}

		// For all SPA routes, serve index.html
		indexFile, err := staticFiles.ReadFile("static/index.html")
		if err != nil {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(indexFile)
	}
}

// skipHealthLogger wraps chi's Logger middleware but skips logging for /health
// to avoid polluting logs with frequent health-check noise.
func skipHealthLogger(next http.Handler) http.Handler {
	withLog := chimiddleware.Logger(next)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/health" {
			next.ServeHTTP(w, r)
			return
		}
		withLog.ServeHTTP(w, r)
	})
}

func hasFileExtension(path string) bool {
	base := path
	if idx := strings.LastIndex(path, "/"); idx >= 0 {
		base = path[idx+1:]
	}
	return strings.Contains(base, ".")
}
