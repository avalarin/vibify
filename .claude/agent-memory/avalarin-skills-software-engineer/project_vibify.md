---
name: Vibify project overview
description: Vibify is a greenfield MCP-based static site publishing platform where Claude AI publishes HTML pages via MCP tools
type: project
---

Vibify is a Go + React web service that lets users publish static sites via MCP (Model Context Protocol) from Claude Desktop.

**Architecture:**
- Backend: Go 1.23, chi router, pgx/v5, golang-migrate, bcrypt, uuid
- Frontend: React 18, TypeScript, Vite, react-router-dom
- DB: PostgreSQL 16

**Key design decisions:**
- MCP transport: hand-rolled SSE (no library), token in URL path `/mcp/{token}/sse`
- go:embed for static files placed in `backend/internal/handler/static/` (Dockerfile copies frontend dist there)
- Migrations placed in `backend/internal/db/migrations/` (go:embed can't traverse `..`)
- Session store: in-memory sync.Map (sessionToken -> uuid.UUID)
- Admin seeding: on startup, if no users exist, create "admin" with ADMIN_PASSWORD

**How to apply:** When extending the backend, note that the static embed path is `backend/internal/handler/static/` and the Dockerfile copies frontend dist there before building Go.
