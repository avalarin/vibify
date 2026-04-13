# Vibify MVP — Plan

## Overview

Web service for publishing static sites via MCP from Claude.
Users interact through Claude (AI agent) using MCP tools to publish and update pages.
Each user has a unique MCP URL. Admin panel provides login + MCP setup instructions.

---

## User Flows

### Flow 1: Publish a new page
1. User asks Claude: "Create a landing page for my project X"
2. Claude generates HTML
3. Claude calls MCP tool `publish_page(project_name="project-x", html_content="<html>...", filename="index.html")`
4. Server creates project + stores file in PostgreSQL
5. Returns `{ url: "https://vibify.example.com/p/{uuid}", project_name: "project-x" }`
6. Claude tells user the public URL

### Flow 2: Update an existing page
1. User asks Claude: "Update my project-x page, change the color scheme"
2. Claude calls `list_pages()` to find project by name → gets public_id
3. Claude calls `publish_page(project_name="project-x", html_content="<updated html>")` — upsert semantics
4. Server finds project by name + user, updates file content
5. Returns updated URL

### Flow 3: Admin panel setup
1. User opens `https://vibify.example.com`
2. Redirected to `/login` → enters admin/password
3. Redirected to `/admin` — sees:
   - Their unique MCP server URL
   - Copy button for the URL
   - `claude_desktop_config.json` snippet to paste into Claude Desktop config

### Flow 4: View a published page
1. Anyone with the URL visits `https://vibify.example.com/p/{uuid}`
2. Server looks up project by public_id
3. Serves `index.html` content from PostgreSQL
4. Future: `/p/{uuid}/style.css` for additional files

---

## Architecture

### Single Binary Deployment
- One Docker container: Go binary embeds the compiled React SPA
- One PostgreSQL container
- `PUBLIC_BASE_URL` env var for the public-facing URL

### Directory Structure

```
avalarin-vibify/
├── docker-compose.yml
├── .env.example
├── backend/
│   ├── cmd/server/main.go           # Entry point: load config, connect DB, run migrations, start HTTP server
│   ├── internal/
│   │   ├── config/
│   │   │   └── config.go            # Env-based config: DB_URL, PUBLIC_BASE_URL, ADMIN_PASSWORD, PORT
│   │   ├── db/
│   │   │   ├── db.go                # pgx/v5 connection pool setup
│   │   │   └── migrate.go           # Run migrations on startup via golang-migrate
│   │   ├── model/
│   │   │   ├── user.go              # User struct: ID, Username, PasswordHash, MCPToken, CreatedAt
│   │   │   ├── project.go           # Project struct: ID, UserID, Name, PublicID, CreatedAt
│   │   │   └── file.go              # ProjectFile struct: ID, ProjectID, Filename, Content, ContentType, UpdatedAt
│   │   ├── repository/
│   │   │   ├── user_repo.go         # FindByUsername, FindByMCPToken
│   │   │   ├── project_repo.go      # FindByUserAndName, FindByPublicID, Upsert
│   │   │   └── file_repo.go         # FindByProjectAndFilename, Upsert
│   │   ├── handler/
│   │   │   ├── router.go            # chi router: wires all routes
│   │   │   ├── auth.go              # POST /api/login, POST /api/logout
│   │   │   ├── admin.go             # GET /api/admin/me → { mcp_token, mcp_url, base_url }
│   │   │   ├── pages.go             # GET /p/{public_id}, GET /p/{public_id}/{filename}
│   │   │   └── mcp.go               # POST /mcp/{token} — MCP JSON-RPC dispatcher
│   │   ├── middleware/
│   │   │   └── session.go           # Cookie-based session: validates token, injects user into ctx
│   │   └── mcp/
│   │       ├── server.go            # MCP JSON-RPC 2.0 dispatcher: initialize, tools/list, tools/call
│   │       └── tools.go             # publish_page + list_pages tool implementations
│   ├── migrations/
│   │   ├── 001_initial.up.sql
│   │   └── 001_initial.down.sql
│   ├── static/                      # Embedded React build output (via go:embed)
│   ├── Dockerfile                   # Multi-stage: node → golang → minimal debian
│   └── go.mod
└── frontend/
    ├── src/
    │   ├── App.tsx                  # Router: /login → LoginPage, /admin → AdminPage (protected)
    │   ├── pages/
    │   │   ├── LoginPage.tsx        # Login form → POST /api/login → redirect /admin
    │   │   └── AdminPage.tsx        # Shows MCP URL + config snippet + copy buttons
    │   └── api/
    │       └── client.ts            # Typed fetch wrappers for the API
    ├── index.html
    ├── package.json
    ├── vite.config.ts
    └── tsconfig.json
```

---

## Database Schema

```sql
-- migrations/001_initial.up.sql

CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE users (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    username      VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    mcp_token     UUID UNIQUE NOT NULL DEFAULT gen_random_uuid(),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE projects (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name       VARCHAR(255) NOT NULL,
    public_id  UUID UNIQUE NOT NULL DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(user_id, name)
);

CREATE TABLE project_files (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id   UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    filename     VARCHAR(255) NOT NULL DEFAULT 'index.html',
    content      BYTEA NOT NULL,
    content_type VARCHAR(255) NOT NULL DEFAULT 'text/html; charset=utf-8',
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(project_id, filename)
);
```

**Seed data (applied at server startup if no users exist):**
```sql
INSERT INTO users (username, password_hash) VALUES ('admin', bcrypt('admin'))
```
Password configured via `ADMIN_PASSWORD` env var, default `admin`.

---

## API Endpoints

### Public (no auth)
| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/p/{public_id}` | Serve project's `index.html` |
| `GET` | `/p/{public_id}/{filename}` | Serve specific file from project |
| `POST` | `/mcp/{token}` | MCP JSON-RPC endpoint (token = user's mcp_token) |

### Auth
| Method | Path | Body | Description |
|--------|------|------|-------------|
| `POST` | `/api/login` | `{ username, password }` | Set session cookie, return `{ ok: true }` |
| `POST` | `/api/logout` | — | Clear session cookie |

### Admin (requires session cookie)
| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/api/admin/me` | Returns `{ username, mcp_url, base_url }` |

### SPA fallback
All other `GET` routes serve the React SPA (`index.html` from embedded static).

---

## MCP Protocol (Streamable HTTP — 2025-03-26 spec)

**Transport:** Single POST endpoint `POST /mcp/{token}`

**Authentication:** `token` in URL path = user's `mcp_token` UUID. Server looks up user by token on every request.

**Implemented JSON-RPC methods:**

### `initialize`
```json
Request:  { "method": "initialize", "params": { "protocolVersion": "2025-03-26", ... } }
Response: {
  "protocolVersion": "2025-03-26",
  "capabilities": { "tools": {} },
  "serverInfo": { "name": "vibify", "version": "1.0.0" }
}
```

### `tools/list`
```json
Response: {
  "tools": [
    {
      "name": "publish_page",
      "description": "Publish or update a static page. Creates the project if it doesn't exist.",
      "inputSchema": {
        "type": "object",
        "properties": {
          "project_name": { "type": "string", "description": "Unique project name (slug-like, e.g. 'my-blog')" },
          "html_content": { "type": "string", "description": "Full HTML content of the page" },
          "filename": { "type": "string", "description": "Filename (default: index.html)", "default": "index.html" }
        },
        "required": ["project_name", "html_content"]
      }
    },
    {
      "name": "list_pages",
      "description": "List all published projects with their public URLs",
      "inputSchema": { "type": "object", "properties": {} }
    }
  ]
}
```

### `tools/call` — publish_page
```json
Request:  { "method": "tools/call", "params": { "name": "publish_page", "arguments": { "project_name": "my-blog", "html_content": "<html>..." } } }
Response: {
  "content": [{
    "type": "text",
    "text": "Page published!\nURL: https://vibify.example.com/p/550e8400-e29b-41d4-a716-446655440000\nProject: my-blog"
  }]
}
```

### `tools/call` — list_pages
```json
Response: {
  "content": [{
    "type": "text",
    "text": "Your pages:\n- my-blog: https://vibify.example.com/p/550e8400-...\n- portfolio: https://vibify.example.com/p/6ba7b810-..."
  }]
}
```

---

## Session Management

- On `POST /api/login`: validate username+password (bcrypt), generate random session token (UUID), store in memory map `sessionToken → userID` with TTL, set `Set-Cookie: session={token}; HttpOnly; Path=/; SameSite=Lax`
- On protected requests: middleware reads cookie, looks up userID in map
- For MVP: in-memory session store (process restart clears sessions — acceptable for single-user MVP)

---

## Frontend Pages

### LoginPage (`/login`)
- Simple centered form: username + password inputs
- POST `/api/login` → on success redirect to `/admin`
- Show error message on failure

### AdminPage (`/admin`)
- Fetches `GET /api/admin/me` on mount
- Shows:
  1. **Your MCP Server URL** — copyable input field with copy button
     ```
     https://vibify.example.com/mcp/550e8400-e29b-41d4-a716-446655440000
     ```
  2. **Claude Desktop config** — code block with copy button:
     ```json
     {
       "mcpServers": {
         "vibify": {
           "url": "https://vibify.example.com/mcp/550e8400-...",
           "transport": "sse"
         }
       }
     }
     ```
  3. Short instruction text: "Add this to your `claude_desktop_config.json`"

---

## Dockerfile (Multi-stage)

```dockerfile
# Stage 1: Build frontend
FROM node:22-alpine AS frontend-builder
WORKDIR /app/frontend
COPY frontend/package*.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

# Stage 2: Build backend
FROM golang:1.23-alpine AS backend-builder
WORKDIR /app/backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
COPY --from=frontend-builder /app/frontend/dist ./static/
RUN CGO_ENABLED=0 go build -o vibify ./cmd/server

# Stage 3: Runtime
FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y ca-certificates && rm -rf /var/lib/apt/lists/*
COPY --from=backend-builder /app/backend/vibify /usr/local/bin/vibify
EXPOSE 8080
CMD ["vibify"]
```

---

## docker-compose.yml

```yaml
services:
  app:
    build: .
    ports:
      - "8080:8080"
    environment:
      - DB_URL=postgres://vibify:vibify@db:5432/vibify?sslmode=disable
      - PUBLIC_BASE_URL=http://localhost:8080
      - ADMIN_PASSWORD=admin
      - PORT=8080
    depends_on:
      db:
        condition: service_healthy

  db:
    image: postgres:16-alpine
    environment:
      POSTGRES_USER: vibify
      POSTGRES_PASSWORD: vibify
      POSTGRES_DB: vibify
    volumes:
      - pgdata:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U vibify"]
      interval: 5s
      timeout: 5s
      retries: 5

volumes:
  pgdata:
```

---

## Go Dependencies

```
github.com/go-chi/chi/v5          — HTTP router
github.com/jackc/pgx/v5           — PostgreSQL driver
github.com/golang-migrate/migrate/v4 — DB migrations
golang.org/x/crypto/bcrypt        — Password hashing
github.com/google/uuid            — UUID generation
```

---

## Frontend Dependencies

```
react, react-dom, react-router-dom — SPA framework
typescript                         — Type safety
vite                               — Build tool
```

Minimal dependencies, no UI library (custom CSS for clean look).

---

## Implementation Order

1. `docker-compose.yml` + `.env.example`
2. Backend skeleton: `go.mod`, `config`, `db`, `migrations`
3. Backend models + repositories
4. Backend handlers: auth, admin, pages, MCP
5. Backend Dockerfile (multi-stage)
6. Frontend: LoginPage, AdminPage
7. Frontend wired into Go embed
8. End-to-end smoke test
