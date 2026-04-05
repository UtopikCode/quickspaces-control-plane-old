package api

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"

	"github.com/UtopikCode/quickspaces-control-plane/internal/config"
)

// Handler is the main HTTP request handler for the control plane.
type Handler struct {
	db  *sql.DB
	cfg *config.Config
	mux *http.ServeMux
}

// New creates a new HTTP handler with all routes configured.
func New(db *sql.DB, cfg *config.Config) *Handler {
	h := &Handler{
		db:  db,
		cfg: cfg,
		mux: http.NewServeMux(),
	}

	// Health & status endpoints
	h.mux.HandleFunc("GET /api/v1/health", h.handleHealth)
	h.mux.HandleFunc("GET /api/v1/status", h.handleStatus)

	// Authentication endpoints
	h.mux.HandleFunc("POST /api/v1/auth/github/login", h.handleGitHubLogin)
	h.mux.HandleFunc("GET /api/v1/auth/github/callback", h.handleGitHubCallback)
	h.mux.HandleFunc("POST /api/v1/auth/logout", h.handleLogout)

	// Workspace endpoints
	h.mux.HandleFunc("POST /api/v1/workspaces", h.handleCreateWorkspace)
	h.mux.HandleFunc("GET /api/v1/workspaces", h.handleListWorkspaces)
	h.mux.HandleFunc("GET /api/v1/workspaces/{id}", h.handleGetWorkspace)
	h.mux.HandleFunc("PATCH /api/v1/workspaces/{id}", h.handleUpdateWorkspace)
	h.mux.HandleFunc("DELETE /api/v1/workspaces/{id}", h.handleDeleteWorkspace)

	// Runner endpoints
	h.mux.HandleFunc("POST /api/v1/runners", h.handleRegisterRunner)
	h.mux.HandleFunc("GET /api/v1/runners", h.handleListRunners)
	h.mux.HandleFunc("GET /api/v1/runners/{id}", h.handleGetRunner)
	h.mux.HandleFunc("POST /api/v1/runners/{id}/heartbeat", h.handleRunnerHeartbeat)

	// Event/audit endpoints
	h.mux.HandleFunc("GET /api/v1/events", h.handleListEvents)

	// Middleware wrapper
	return h
}

// ServeHTTP implements http.Handler.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Logging middleware
	log.Printf("%s %s", r.Method, r.URL.Path)

	// CORS headers
	w.Header().Set("Content-Type", "application/json")

	h.mux.ServeHTTP(w, r)
}

// Response types
type ErrorResponse struct {
	Error   string `json:"error"`
	Code    int    `json:"code"`
	Message string `json:"message,omitempty"`
}

// Health

func (h *Handler) handleHealth(w http.ResponseWriter, r *http.Request) {
	// Check database connectivity
	if err := h.db.Ping(); err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(ErrorResponse{
			Error: "database_unavailable",
			Code:  http.StatusServiceUnavailable,
		})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "healthy"})
}

func (h *Handler) handleStatus(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "ok",
		"version": "0.1.0",
		"debug":   h.cfg.Debug,
	})
}

// Placeholder handlers

func (h *Handler) handleGitHubLogin(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusNotImplemented, ErrorResponse{
		Error: "not_implemented",
		Code:  http.StatusNotImplemented,
	})
}

func (h *Handler) handleGitHubCallback(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusNotImplemented, ErrorResponse{
		Error: "not_implemented",
		Code:  http.StatusNotImplemented,
	})
}

func (h *Handler) handleLogout(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusNotImplemented, ErrorResponse{
		Error: "not_implemented",
		Code:  http.StatusNotImplemented,
	})
}

func (h *Handler) handleCreateWorkspace(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusNotImplemented, ErrorResponse{
		Error: "not_implemented",
		Code:  http.StatusNotImplemented,
	})
}

func (h *Handler) handleListWorkspaces(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusNotImplemented, ErrorResponse{
		Error: "not_implemented",
		Code:  http.StatusNotImplemented,
	})
}

func (h *Handler) handleGetWorkspace(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusNotImplemented, ErrorResponse{
		Error: "not_implemented",
		Code:  http.StatusNotImplemented,
	})
}

func (h *Handler) handleUpdateWorkspace(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusNotImplemented, ErrorResponse{
		Error: "not_implemented",
		Code:  http.StatusNotImplemented,
	})
}

func (h *Handler) handleDeleteWorkspace(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusNotImplemented, ErrorResponse{
		Error: "not_implemented",
		Code:  http.StatusNotImplemented,
	})
}

func (h *Handler) handleRegisterRunner(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusNotImplemented, ErrorResponse{
		Error: "not_implemented",
		Code:  http.StatusNotImplemented,
	})
}

func (h *Handler) handleListRunners(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusNotImplemented, ErrorResponse{
		Error: "not_implemented",
		Code:  http.StatusNotImplemented,
	})
}

func (h *Handler) handleGetRunner(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusNotImplemented, ErrorResponse{
		Error: "not_implemented",
		Code:  http.StatusNotImplemented,
	})
}

func (h *Handler) handleRunnerHeartbeat(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusNotImplemented, ErrorResponse{
		Error: "not_implemented",
		Code:  http.StatusNotImplemented,
	})
}

func (h *Handler) handleListEvents(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusNotImplemented, ErrorResponse{
		Error: "not_implemented",
		Code:  http.StatusNotImplemented,
	})
}

// Helper

func writeJSON(w http.ResponseWriter, statusCode int, v interface{}) {
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(v)
}
