// Package main starts the Quickspaces control plane server.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"syscall"
	"time"

	_ "github.com/UtopikCode/quickspaces-control-plane/docs"
	"github.com/UtopikCode/quickspaces-control-plane/internal/api"
	"github.com/UtopikCode/quickspaces-control-plane/internal/config"
	"github.com/UtopikCode/quickspaces-control-plane/internal/database"
	"github.com/joho/godotenv"
	httpSwagger "github.com/swaggo/http-swagger"
)

// @title Quickspaces Control Plane API
// @version 1.0
// @description REST API for Quickspaces control plane - manages workspaces and runners
// @termsOfService http://swagger.io/terms/
// @contact.name API Support
// @license.name Apache 2.0
// @host localhost:8080
// @BasePath /api/v1
// @schemes http https
//
// @securityDefinitions.oauth2.implicit OAuth2Implicit
// @authorizationUrl http://localhost:8080/api/v1/auth/github/login
// @description GitHub OAuth2 authentication
// @scopes.read:user Read user info
// @scopes.repo Access repositories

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
		addr    = flag.String("addr", ":8080", "HTTP listen address")
		dbDSN   = flag.String("db", "", "Database DSN (PostgreSQL or SQLite)")
		debug   = flag.Bool("debug", false, "Enable debug logging")
		migrate = flag.Bool("migrate", false, "Run database migrations on startup")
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

	// Initialize database
	databaseConn, err := database.Open(cfg.DatabaseDSN)
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}
	defer func() {
		_ = databaseConn.Close()
	}()

	// Run migrations if requested.
	if *migrate {
		if err := database.Migrate(ctx, databaseConn); err != nil {
			_ = databaseConn.Close()
			log.Printf("failed to run migrations: %v", err)
			return
		}

		log.Println("migrations completed successfully")
	}

	// Initialize API handler
	handler := api.New(databaseConn, cfg)

	// Create HTTP server
	srv := &http.Server{
		Addr:         *addr,
		Handler:      setupRoutes(handler, cfg),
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

// setupRoutes configures all routes including Swagger UI.
func setupRoutes(apiHandler *api.Handler, cfg *config.Config) http.Handler {
	mux := http.NewServeMux()

	// Swagger UI with pre-populated OAuth clientId
	mux.Handle("/swagger/", corsMiddleware(httpSwagger.Handler(
		httpSwagger.URL("/swagger.json"),
		httpSwagger.DocExpansion("list"),
		httpSwagger.AfterScript(fmt.Sprintf(`
			window.ui.initOAuth({
				clientId: %q,
				appName: "Quickspaces Control Plane",
				scopeSeparator: " ",
				realm: "quickspaces"
			});
		`, cfg.GitHubClientID)),
	)))

	// Serve swagger.json with CORS headers and dynamic host.
	swaggerHandler := http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Type", "application/json")

		data, err := loadSwaggerJSON()
		if err != nil {
			writer.WriteHeader(http.StatusInternalServerError)
			log.Printf("swagger.json not found")

			if _, writeErr := writer.Write([]byte(`{"error":"swagger.json not found"}`)); writeErr != nil {
				log.Printf("failed to write swagger error response: %v", writeErr)
			}
			return
		}

		updatedData, err := updateSwaggerSpec(data, request)
		if err != nil {
			if _, err := writer.Write(data); err != nil {
				log.Printf("failed to write swagger response: %v", err)
			}
			return
		}

		if _, err := writer.Write(updatedData); err != nil {
			log.Printf("failed to write swagger response: %v", err)
		}
	})
	mux.Handle("/swagger.json", corsMiddleware(swaggerHandler))

	// All other routes go through the API handler.
	mux.Handle("/", apiHandler)

	return mux
}

var errSwaggerJSONNotFound = errors.New("swagger.json not found")

func loadSwaggerJSON() ([]byte, error) {
	paths := []string{
		"docs/swagger.json",
		"./docs/swagger.json",
	}

	if cwd, err := os.Getwd(); err == nil {
		paths = append(paths, filepath.Join(cwd, "docs/swagger.json"))
		if moduleRoot := findModuleRoot(cwd); moduleRoot != "" {
			paths = append(paths, filepath.Join(moduleRoot, "docs/swagger.json"))
		}
	}

	if _, sourceFile, _, ok := runtime.Caller(0); ok {
		sourceDir := filepath.Dir(sourceFile)
		paths = append(paths,
			filepath.Join(sourceDir, "../../docs/swagger.json"),
		)
	}

	for _, path := range paths {
		cleanPath := filepath.Clean(path)
		if filepath.Base(cleanPath) != "swagger.json" {
			continue
		}

		data, err := os.ReadFile(cleanPath)
		if err == nil {
			return data, nil
		}
	}

	return nil, errSwaggerJSONNotFound
}

func findModuleRoot(dir string) string {
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

func updateSwaggerSpec(data []byte, request *http.Request) ([]byte, error) {
	var spec map[string]interface{}
	if err := json.Unmarshal(data, &spec); err != nil {
		return nil, fmt.Errorf("unmarshal swagger spec: %w", err)
	}

	// Use X-Forwarded-Host if available (for proxies/reverse proxies/Codespaces)
	host := request.Header.Get("X-Forwarded-Host")
	if host == "" {
		host = request.Host
	}
	spec["host"] = host

	scheme := "http"
	if request.TLS != nil || request.Header.Get("X-Forwarded-Proto") == "https" {
		scheme = "https"
	}

	spec["schemes"] = []string{scheme}

	updatedData, err := json.Marshal(spec)
	if err != nil {
		return nil, fmt.Errorf("marshal swagger spec: %w", err)
	}

	return updatedData, nil
}

// corsMiddleware wraps an HTTP handler to add CORS headers (fully permissive in debug mode).
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// CORS headers - permissive
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		// Handle preflight requests
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}
