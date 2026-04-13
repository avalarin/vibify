package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"

	"github.com/avalarin/vibify/internal/config"
	"github.com/avalarin/vibify/internal/db"
	"github.com/avalarin/vibify/internal/handler"
	"github.com/avalarin/vibify/internal/mcp"
	"github.com/avalarin/vibify/internal/middleware"
	"github.com/avalarin/vibify/internal/repository"
)

func main() {
	cfg := config.Load()
	if cfg.DBUrl == "" {
		log.Fatal("DB_URL is required")
	}
	if cfg.AdminPasswordIsDefault {
		log.Println("WARNING: ADMIN_PASSWORD env var is not set. Using default password 'admin'. Set ADMIN_PASSWORD before exposing this service.")
	}

	ctx := context.Background()

	// Connect to DB with retry
	var pool *pgxpool.Pool
	for i := 0; i < 10; i++ {
		p, err := db.Connect(ctx, cfg.DBUrl)
		if err == nil {
			pool = p
			break
		}
		log.Printf("DB connect attempt %d/10 failed: %v, retrying in 2s...", i+1, err)
		time.Sleep(2 * time.Second)
	}
	if pool == nil {
		log.Fatal("failed to connect to DB after 10 attempts")
	}
	defer pool.Close()

	// Run migrations
	if err := db.RunMigrations(cfg.DBUrl); err != nil {
		log.Fatalf("migrations failed: %v", err)
	}

	// Seed admin user if no users exist
	userRepo := repository.NewUserRepo(pool)
	count, err := userRepo.CountUsers(ctx)
	if err != nil {
		log.Fatalf("count users: %v", err)
	}
	if count == 0 {
		hash, err := bcrypt.GenerateFromPassword([]byte(cfg.AdminPassword), bcrypt.DefaultCost)
		if err != nil {
			log.Fatalf("hash password: %v", err)
		}
		if _, err := userRepo.Create(ctx, "admin", string(hash)); err != nil {
			log.Fatalf("create admin user: %v", err)
		}
		log.Println("Admin user created")
	}

	// Repositories
	projectRepo := repository.NewProjectRepo(pool)
	fileRepo := repository.NewFileRepo(pool)

	// Session store
	sessionStore := middleware.NewStore()

	// MCP
	toolSet := mcp.NewToolSet(projectRepo, fileRepo, cfg.PublicBaseURL)
	mcpServer := mcp.NewServer(toolSet, userRepo, cfg.PublicBaseURL)

	// Handlers
	authHandler := handler.NewAuthHandler(userRepo, sessionStore, cfg.IsHTTPS())
	adminHandler := handler.NewAdminHandler(userRepo, cfg.PublicBaseURL)
	pagesHandler := handler.NewPagesHandler(projectRepo, fileRepo)
	mcpHandler := handler.NewMCPHandler(mcpServer)

	// Router
	router := handler.NewRouter(authHandler, adminHandler, pagesHandler, mcpHandler, sessionStore)

	addr := fmt.Sprintf(":%s", cfg.Port)
	log.Printf("Starting server on %s (public URL: %s)", addr, cfg.PublicBaseURL)

	srv := &http.Server{
		Addr:              addr,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
		WriteTimeout:      0, // SSE connections are long-lived; per-handler timeouts handle abuse
		IdleTimeout:       120 * time.Second,
	}
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
