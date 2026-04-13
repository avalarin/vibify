---
name: Go embed migrations pattern
description: go:embed path rules and golang-migrate pgx/v5 URL scheme
type: reference
---

## go:embed path constraints

- go:embed paths are relative to the source file
- go:embed CANNOT traverse parent directories (no `../../migrations`)
- Solution: place migrations inside the package that embeds them, e.g. `internal/db/migrations/`

## golang-migrate pgx/v5 driver URL scheme

The golang-migrate pgx/v5 driver requires scheme `pgx5://` not `postgres://`:

```go
// Convert postgres:// to pgx5:// for golang-migrate
if strings.HasPrefix(dbURL, "postgres://") {
    migrationURL = "pgx5://" + dbURL[len("postgres://"):]
}
m, err := migrate.NewWithSourceInstance("iofs", sourceDriver, migrationURL)
```

Import blank driver: `_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"`

## go:embed with empty directories

go:embed fails if the embedded directory has no embeddable files (hidden files like `.gitkeep` don't count). Add a placeholder `index.html` or similar non-hidden file.
