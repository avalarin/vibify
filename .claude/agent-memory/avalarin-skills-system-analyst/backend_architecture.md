---
name: Backend Architecture
description: Go backend patterns — handler/repo/middleware structure, session store, DB migrations
type: project
---

Go + chi router, pgx/v5 for Postgres, golang-migrate for schema. No ORM.

Key layers:
- `backend/cmd/server/main.go` — wiring only; seeds admin on empty DB; runs migrations
- `backend/internal/config/config.go` — flat env loading into Config struct; no viper
- `backend/internal/middleware/session.go` — in-memory sync.Map session store; no expiry; cookie name "session"
- `backend/internal/handler/` — plain structs with repo/store deps injected; all JSON responses
- `backend/internal/repository/` — thin pgx wrappers; one file per entity; no interfaces (concrete types only)
- `backend/internal/model/` — plain structs; no tags
- `backend/internal/db/migrations/` — numbered SQL files via golang-migrate

Auth pattern: POST /api/login sets HttpOnly "session" cookie via sessionStore.Create(userID); middleware reads it via store.Lookup().

Admin seeding: on CountUsers==0, creates user with bcrypt hash from cfg.AdminPassword env var.

`/api/admin/me` is the only protected endpoint; uses middleware.UserIDFromContext to get UUID then fetches user.
