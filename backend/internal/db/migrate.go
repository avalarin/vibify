package db

import (
	"embed"
	"fmt"
	"strings"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"
)

//go:embed migrations
var migrationsFS embed.FS

// RunMigrations runs all pending migrations against the given database URL.
// The URL should use the postgres:// scheme (it will be adjusted to pgx5:// internally).
func RunMigrations(dbURL string) error {
	sourceDriver, err := iofs.New(migrationsFS, "migrations")
	if err != nil {
		return fmt.Errorf("create migration source: %w", err)
	}

	// The golang-migrate pgx/v5 driver requires the scheme to be "pgx5"
	migrationURL := dbURL
	if strings.HasPrefix(dbURL, "postgres://") {
		migrationURL = "pgx5://" + dbURL[len("postgres://"):]
	} else if strings.HasPrefix(dbURL, "postgresql://") {
		migrationURL = "pgx5://" + dbURL[len("postgresql://"):]
	}

	m, err := migrate.NewWithSourceInstance("iofs", sourceDriver, migrationURL)
	if err != nil {
		return fmt.Errorf("create migrator: %w", err)
	}
	defer func() { _, _ = m.Close() }()

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("run migrations: %w", err)
	}

	return nil
}
