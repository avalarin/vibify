package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/avalarin/vibify/internal/config"
	"github.com/avalarin/vibify/internal/db"
	"github.com/avalarin/vibify/internal/email"
	"github.com/avalarin/vibify/internal/handler"
	"github.com/avalarin/vibify/internal/mcp"
	"github.com/avalarin/vibify/internal/middleware"
	"github.com/avalarin/vibify/internal/repository"
	"github.com/avalarin/vibify/internal/service"
)

func main() {
	cfg := config.Load()
	if cfg.DBUrl == "" {
		log.Fatal("DB_URL is required")
	}
	if cfg.AdminEmail == "" {
		log.Fatal("ADMIN_EMAIL is required")
	}
	if cfg.ResendAPIKey == "" {
		log.Fatal("RESEND_API_KEY is required")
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

	// Repositories
	userRepo := repository.NewUserRepo(pool)
	authCodeRepo := repository.NewAuthCodeRepo(pool)
	inviteRepo := repository.NewInviteRepo(pool)
	projectRepo := repository.NewProjectRepo(pool)
	fileRepo := repository.NewFileRepo(pool)
	apiRepo := repository.NewAPIRepo(pool)
	dataTablesRepo := repository.NewDataTablesRepo(pool)
	dataRecordsRepo := repository.NewDataRecordsRepo(pool)

	// Seed admin user on first boot
	count, err := userRepo.CountUsers(ctx)
	if err != nil {
		log.Fatalf("count users: %v", err)
	}
	if count == 0 {
		if _, err := userRepo.Create(ctx, cfg.AdminEmail); err != nil {
			log.Fatalf("create admin user: %v", err)
		}
		log.Printf("Admin user created: %s", cfg.AdminEmail)
	}

	// Email service
	emailSvc := email.NewResendService(cfg.ResendAPIKey, cfg.FromEmail)

	// Services
	authSvc := service.NewAuthService(userRepo, authCodeRepo, emailSvc, cfg.AdminEmail)
	inviteSvc := service.NewInviteService(inviteRepo, authCodeRepo, userRepo, emailSvc)

	// Session store
	sessionStore := middleware.NewStore()

	// MCP
	toolSet := mcp.NewToolSet(projectRepo, fileRepo, apiRepo, dataTablesRepo, dataRecordsRepo, cfg.PublicBaseURL)
	mcpServer := mcp.NewServer(toolSet, userRepo, cfg.PublicBaseURL)

	// Handlers
	authHandler := handler.NewAuthHandler(authSvc, sessionStore, cfg.IsHTTPS())
	adminHandler := handler.NewAdminHandler(userRepo, cfg.PublicBaseURL)
	inviteHandler := handler.NewInviteHandler(inviteSvc, sessionStore, cfg.IsHTTPS(), cfg.PublicBaseURL)
	pagesHandler := handler.NewPagesHandler(projectRepo, fileRepo)
	mcpHandler := handler.NewMCPHandler(mcpServer)
	apisHandler := handler.NewAPIsHandler(apiRepo)
	proxyHandler := handler.NewProxyHandler(apiRepo, projectRepo)
	dataTablesHandler := handler.NewDataTablesHandler(dataTablesRepo)
	dataRecordsPublicHandler := handler.NewDataRecordsPublicHandler(dataTablesRepo, dataRecordsRepo, projectRepo)
	dataRecordsAdminHandler := handler.NewDataRecordsAdminHandler(dataTablesRepo, dataRecordsRepo)
	openAPIHandler := handler.NewOpenAPIHandler(cfg.PublicBaseURL)

	// Background: delete expired auth codes every 10 minutes
	go func() {
		ticker := time.NewTicker(10 * time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			if err := authCodeRepo.DeleteExpired(context.Background()); err != nil {
				log.Printf("delete expired auth codes: %v", err)
			}
		}
	}()

	// Router
	router := handler.NewRouter(authHandler, adminHandler, inviteHandler, pagesHandler, mcpHandler, apisHandler, proxyHandler, dataTablesHandler, dataRecordsPublicHandler, dataRecordsAdminHandler, openAPIHandler, sessionStore)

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
