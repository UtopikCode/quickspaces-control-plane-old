package main

import (
	"context"
	"encoding/json"
	"flag"
	"log"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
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

func main() {
	// Load .env file for local development (won't fail if missing)
	// In production, environment variables are set directly
	godotenv.Load()

	var (
		addr    = flag.String("addr", ":8080", "HTTP listen address")
		dbDSN   = flag.String("db", "", "Database DSN (PostgreSQL or SQLite)")
		debug   = flag.Bool("debug", false, "Enable debug logging")
		migrate = flag.Bool("migrate", false, "Run database migrations on startup")
	)
	flag.Parse()

	// Load configuration from environment or flags
	cfg := config.Load()
	if *dbDSN != "" {
		cfg.DatabaseDSN = *dbDSN
	}
	if *debug {
		cfg.Debug = true
	}

	// Initialize database
	db, err := database.Open(cfg.DatabaseDSN)
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}
	defer db.Close()

	// Run migrations if requested
	if *migrate {
		if err := database.Migrate(db); err != nil {
			log.Fatalf("failed to run migrations: %v", err)
		}
		log.Println("migrations completed successfully")
	}

	// Initialize API handler
	handler := api.New(db, cfg)

	// Create HTTP server
	srv := &http.Server{
		Addr:         *addr,
		Handler:      setupRoutes(handler),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		log.Printf("starting server on %s", *addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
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

// setupRoutes configures all routes including Swagger UI
func setupRoutes(apiHandler *api.Handler) http.Handler {
	mux := http.NewServeMux()

	// Swagger UI with dynamic host and CORS headers
	mux.Handle("GET /swagger/", corsMiddleware(httpSwagger.Handler(
		httpSwagger.URL("/swagger.json"),
		httpSwagger.DocExpansion("list"),
	)))

	// Serve swagger.json with CORS headers and dynamic host
	mux.HandleFunc("GET /swagger.json", corsMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		// Try multiple paths to find swagger.json
		paths := []string{
			"docs/swagger.json",
			"./docs/swagger.json",
			filepath.Join(os.Getenv("PWD"), "docs/swagger.json"),
		}

		// Try to find the project root from git
		if gitRoot, err := exec.Command("git", "rev-parse", "--show-toplevel").Output(); err == nil {
			paths = append(paths, filepath.Join(string(gitRoot[:len(gitRoot)-1]), "docs/swagger.json"))
		}

		var data []byte
		var err error
		for _, path := range paths {
			if data, err = os.ReadFile(path); err == nil {
				// Update the host dynamically based on current request
				var spec map[string]interface{}
				if err := json.Unmarshal(data, &spec); err == nil {
					// Use the request's host (handles localhost, remote hosts, and ports)
					spec["host"] = r.Host
					// Determine scheme from request
					scheme := "http"
					if r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https" {
						scheme = "https"
					}
					spec["schemes"] = []string{scheme}
					if updatedData, err := json.Marshal(spec); err == nil {
						w.Write(updatedData)
						return
					}
				}
				// Fallback to original if modification fails
				w.Write(data)
				return
			}
		}

		w.WriteHeader(http.StatusInternalServerError)
		log.Printf("swagger.json not found in: %v", paths)
		w.Write([]byte(`{"error":"swagger.json not found"}`))
	})).ServeHTTP)

	// All other routes go through the API handler
	mux.Handle("/", apiHandler)

	return mux
}

// corsMiddleware wraps an HTTP handler to add CORS headers
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
