// Package main starts the Quickspaces control plane server.
package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/UtopikCode/quickspaces-control-plane/internal/api"
	"github.com/UtopikCode/quickspaces-control-plane/internal/config"
	"github.com/UtopikCode/quickspaces-control-plane/internal/database"
	"github.com/joho/godotenv"
	"go.uber.org/zap"
)

// @title           Quickspaces Control Plane API
// @version         1.0
// @description     REST API for managing workspaces and runners
// @contact.name    API Support
// @license.name    Apache 2.0
// @license.url     http://www.apache.org/licenses/LICENSE-2.0.html
// @host            localhost:8080
// @schemes         http https
// @basePath        /
// @securityDefinitions.oauth2.implicit OAuth2Implicit
// @authorizationUrl http://localhost:8080/api/v1/auth/github/login
// @description      GitHub OAuth2 authentication
// @scopes.read:user Read user info
// @scopes.repo      Access repositories

func main() {
	// Load .env file for local development (won't fail if missing)
	// In production, environment variables are set directly

	// Try loading from current directory and parent directories
	envFile := ".env"
	if err := godotenv.Load(envFile); err != nil {
		// Try from workspace root (useful when running from different directories)
		if err := godotenv.Load("../../.env"); err != nil {
			log.Printf("Warning: .env file not found or failed to load: %v", err)
		} else {
			log.Println("Loaded .env file from ../../.env successfully")
		}
	} else {
		log.Printf("Loaded .env file from %s successfully", envFile)
	}

	var (
		addr  = flag.String("addr", ":8080", "HTTP listen address")
		dbDSN = flag.String("db", "", "Database DSN (PostgreSQL or SQLite)")
		debug = flag.Bool("debug", false, "Enable debug logging")
	)

	flag.Parse()

	ctx := context.Background()

	// Load configuration from environment or flags
	cfg := config.Load()
	if *dbDSN != "" {
		cfg.DatabaseDSN = *dbDSN
	}

	if *debug {
		cfg.Debug = true
	}

	// Initialize logger
	var logger *zap.Logger
	if cfg.Debug {
		logger, _ = zap.NewDevelopment()
	} else {
		logger, _ = zap.NewProduction()
	}
	defer func() { _ = logger.Sync() }()
	sugarLogger := logger.Sugar()

	// Initialize database
	databaseConn, err := database.Open(cfg.DatabaseDSN)
	if err != nil {
		sugarLogger.Fatalf("failed to open database: %v", err)
	}
	defer func() {
		_ = databaseConn.Close()
	}()

	// Wrap database connection
	dbWrapper := database.NewSQLDatabase(databaseConn)

	// Initialize database schema on startup (idempotent)
	if err := database.InitSchema(ctx, databaseConn); err != nil {
		_ = databaseConn.Close()
		sugarLogger.Fatalf("failed to initialize database schema: %v", err)
	}

	// Initialize API handler (uses Gin internally)
	handler := api.New(dbWrapper, cfg, sugarLogger)

	// Create HTTP server
	srv := &http.Server{
		Addr:         *addr,
		Handler:      handler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		log.Printf("starting server on %s", *addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	// Wait for interrupt signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	// Graceful shutdown
	log.Println("shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("server shutdown error: %v", err)
	}
	log.Println("server stopped")
}
