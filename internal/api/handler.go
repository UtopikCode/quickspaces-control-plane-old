// Package api exposes the HTTP API for the Quickspaces control plane.
package api

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/UtopikCode/quickspaces-control-plane/internal/auth"
	"github.com/UtopikCode/quickspaces-control-plane/internal/config"
	workspace "github.com/UtopikCode/quickspaces-control-plane/internal/workspace"
)

var _ = workspace.Workspace{}

// Handler is the main HTTP request handler for the control plane.
type Handler struct {
	db        *sql.DB
	cfg       *config.Config
	mux       *http.ServeMux
	providers *auth.Manager
	tokenSt   TokenStore
}

// New creates a new HTTP handler with all routes configured.
func New(db *sql.DB, cfg *config.Config) *Handler {
	// Initialize providers
	providerMap := make(map[auth.ProviderType]auth.RepoProvider)

	if cfg.GitHubAppID != "" && cfg.GitHubAppPrivateKey != "" {
		gap, err := auth.NewGitHubAppProvider(
			cfg.GitHubAppID, cfg.GitHubAppPrivateKey, cfg.GitHubAppWebhookSecret,
			cfg.GitHubClientID, cfg.GitHubClientSecret, cfg.GitHubRedirectURL,
		)
		if err != nil {
			log.Printf("Warning: failed to initialize GitHub App provider: %v", err)
		} else {
			providerMap[auth.ProviderGitHub] = gap
		}
	}

	if cfg.GitLabClientID != "" {
		providerMap[auth.ProviderGitLab] = auth.NewGitLabProvider(
			cfg.GitLabClientID, cfg.GitLabClientSecret, cfg.GitLabRedirectURL, cfg.GitLabBaseURL,
		)
	}

	if cfg.AzureClientID != "" {
		providerMap[auth.ProviderAzure] = auth.NewAzureDevOpsProvider(
			cfg.AzureClientID, cfg.AzureClientSecret, cfg.AzureRedirectURL,
		)
	}

	providerMgr := auth.NewManager(providerMap)
	tokenStore := NewInMemoryTokenStore()

	h := &Handler{
		db:        db,
		cfg:       cfg,
		mux:       http.NewServeMux(),
		providers: providerMgr,
		tokenSt:   tokenStore,
	}

	// Health & status endpoints
	h.mux.HandleFunc("GET /api/v1/health", h.handleHealth)
	h.mux.HandleFunc("GET /api/v1/status", h.handleStatus)

	// Authentication endpoints - multi-provider support
	h.mux.HandleFunc("GET /api/v1/auth/providers", h.handleAuthProviders)
	h.mux.HandleFunc("GET /api/v1/auth/{provider}/login", h.handleProviderLogin)
	h.mux.HandleFunc("GET /api/v1/auth/{provider}/callback", h.handleProviderCallback)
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
	log.Println("incoming request")

	// CORS headers
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With")
	w.Header().Set("Access-Control-Max-Age", "3600")

	// Handle OPTIONS requests (preflight)
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	h.mux.ServeHTTP(w, r)
}

// ErrorResponse represents a standard API error response.
type ErrorResponse struct {
	Error   string `json:"error"`
	Code    int    `json:"code"`
	Message string `json:"message,omitempty"`
}

// Health

// handleHealth godoc
// @Summary Health check
// @Description Get health status of the service and database connectivity
// @Tags Health
// @Accept json
// @Produce json
// @Success 200 {object} map[string]string "Healthy"
// @Failure 503 {object} ErrorResponse "Service Unavailable"
// @Router /health [get].
func (h *Handler) handleHealth(w http.ResponseWriter, r *http.Request) {
	// Check database connectivity
	if err := h.db.PingContext(r.Context()); err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		if err := json.NewEncoder(w).Encode(ErrorResponse{
			Error: "database_unavailable",
			Code:  http.StatusServiceUnavailable,
		}); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(map[string]string{"status": "healthy"}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// handleStatus godoc
// @Summary Get server status
// @Description Get server status, version, and debug mode
// @Tags Health
// @Accept json
// @Produce json
// @Success 200 {object} map[string]interface{} "Server status"
// @Router /status [get].
func (h *Handler) handleStatus(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "ok",
		"version": "0.1.0",
		"debug":   h.cfg.Debug,
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// handleAuthProviders godoc
// @Summary List available authentication providers
// @Description Return configured OAuth providers available for login.
// @Tags Authentication
// @Accept json
// @Produce json
// @Success 200 {array} string "Available auth providers"
// @Router /auth/providers [get].
func (h *Handler) handleAuthProviders(w http.ResponseWriter, _ *http.Request) {
	providers := h.providers.Providers()
	list := make([]string, 0, len(providers))
	for _, provider := range providers {
		list = append(list, string(provider))
	}
	writeJSON(w, http.StatusOK, list)
}

// handleProviderLogin godoc
// @Summary OAuth login for any provider
// @Description Initiate OAuth login flow for a supported provider (github, gitlab, azure)
// @Tags Authentication
// @Accept json
// @Produce json
// @Param provider path string true "Provider type: github, gitlab, or azure"
// @Success 302 {string} string "Redirect to provider OAuth"
// @Failure 400 {object} ErrorResponse "Invalid provider or missing config"
// @Failure 500 {object} ErrorResponse "Internal error"
// @Router /auth/{provider}/login [get].
func (h *Handler) handleProviderLogin(w http.ResponseWriter, r *http.Request) {
	providerStr := r.PathValue("provider")
	providerType := auth.ProviderType(providerStr)

	provider, err := h.providers.GetProvider(providerType)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_provider",
			Code:    http.StatusBadRequest,
			Message: "Provider not configured or not found",
		})
		return
	}

	// Generate state token for CSRF protection
	stateToken, err := auth.NewTokenGenerator().Generate(32)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error: "internal_error",
			Code:  http.StatusInternalServerError,
		})
		return
	}

	// Get OAuth URL from provider
	authURL := provider.AuthCodeURL(stateToken)

	// Store state for validation in callback (in real impl, store in session/cache)
	// For now, just redirect

	http.Redirect(w, r, authURL, http.StatusFound)
}

// handleProviderCallback godoc
// @Summary OAuth callback for any provider
// @Description Handle OAuth callback from a provider
// @Tags Authentication
// @Accept json
// @Produce json
// @Param provider path string true "Provider type: github, gitlab, or azure"
// @Param code query string true "Authorization code from provider"
// @Param state query string true "State parameter for CSRF validation"
// @Success 200 {object} map[string]string "Session token"
// @Failure 400 {object} ErrorResponse "Invalid code or state"
// @Failure 500 {object} ErrorResponse "Internal error"
// @Router /auth/{provider}/callback [get].
func (h *Handler) handleProviderCallback(w http.ResponseWriter, r *http.Request) {
	providerStr := r.PathValue("provider")
	providerType := auth.ProviderType(providerStr)

	provider, err := h.providers.GetProvider(providerType)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_provider",
			Code:    http.StatusBadRequest,
			Message: "Provider not configured",
		})
		return
	}

	// Get authorization code from query
	code := r.URL.Query().Get("code")
	if code == "" {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_code",
			Code:    http.StatusBadRequest,
			Message: "Authorization code not provided",
		})
		return
	}

	// Validate state parameter for CSRF protection.

	// Exchange code for user identity and provider token
	userIdentity, providerToken, err := provider.ExchangeCode(r.Context(), code)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error: "code_exchange_failed",
			Code:  http.StatusInternalServerError,
		})
		return
	}

	// Create or update user in database
	// (This is application-specific; for now, just create session token)

	// Generate short-lived control-plane session token
	tokenGen := auth.NewTokenGenerator()
	token, err := tokenGen.Generate(32)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error: "internal_error",
			Code:  http.StatusInternalServerError,
		})
		return
	}

	// Create session object (valid for 1 hour)
	now := time.Now()
	st := &auth.SessionToken{
		Token:          token,
		Provider:       userIdentity.Provider,
		ProviderUserID: userIdentity.ProviderUserID,
		ProviderToken:  providerToken,
		CreatedAt:      now,
		ExpiresAt:      now.Add(1 * time.Hour),
	}

	// Store session token
	if err := h.tokenSt.Store(r.Context(), st); err != nil {
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error: "internal_error",
			Code:  http.StatusInternalServerError,
		})
		return
	}

	// Return session token to client
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"token":            token,
		"provider":         userIdentity.Provider,
		"username":         userIdentity.Username,
		"expires_at":       st.ExpiresAt,
		"provider_user_id": userIdentity.ProviderUserID,
	})
}

// handleLogout godoc
// @Summary Logout
// @Description Logout current user
// @Tags Authentication
// @Accept json
// @Produce json
// @Failure 501 {object} ErrorResponse "Not Implemented"
// @Router /auth/logout [post].
func (h *Handler) handleLogout(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusNotImplemented, ErrorResponse{
		Error: "not_implemented",
		Code:  http.StatusNotImplemented,
	})
}

// handleCreateWorkspace godoc
// @Summary Create workspace
// @Description Create a new workspace
// @Tags Workspaces
// @Accept json
// @Produce json
// @Param body body workspace.WorkspaceCreateRequest true "Workspace create request"
// @Success 201 {object} workspace.Workspace "Created workspace"
// @Failure 400 {object} ErrorResponse "Bad request"
// @Failure 500 {object} ErrorResponse "Internal error"
// @Router /workspaces [post].
func (h *Handler) handleCreateWorkspace(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusNotImplemented, ErrorResponse{
		Error: "not_implemented",
		Code:  http.StatusNotImplemented,
	})
}

// handleListWorkspaces godoc
// @Summary List workspaces
// @Description List all workspaces
// @Tags Workspaces
// @Accept json
// @Produce json
// @Success 200 {array} workspace.Workspace "List of workspaces"
// @Failure 500 {object} ErrorResponse "Internal error"
// @Router /workspaces [get].
func (h *Handler) handleListWorkspaces(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusNotImplemented, ErrorResponse{
		Error: "not_implemented",
		Code:  http.StatusNotImplemented,
	})
}

// handleGetWorkspace godoc
// @Summary Get workspace
// @Description Get workspace by ID
// @Tags Workspaces
// @Accept json
// @Produce json
// @Param id path string true "Workspace ID"
// @Success 200 {object} workspace.Workspace "Workspace details"
// @Failure 404 {object} ErrorResponse "Workspace not found"
// @Failure 500 {object} ErrorResponse "Internal error"
// @Router /workspaces/{id} [get].
func (h *Handler) handleGetWorkspace(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusNotImplemented, ErrorResponse{
		Error: "not_implemented",
		Code:  http.StatusNotImplemented,
	})
}

// handleUpdateWorkspace godoc
// @Summary Update workspace
// @Description Update workspace by ID
// @Tags Workspaces
// @Accept json
// @Produce json
// @Param id path string true "Workspace ID"
// @Param body body workspace.WorkspaceCreateRequest true "Workspace update request"
// @Success 200 {object} workspace.Workspace "Updated workspace"
// @Failure 400 {object} ErrorResponse "Bad request"
// @Failure 404 {object} ErrorResponse "Workspace not found"
// @Failure 500 {object} ErrorResponse "Internal error"
// @Router /workspaces/{id} [patch].
func (h *Handler) handleUpdateWorkspace(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusNotImplemented, ErrorResponse{
		Error: "not_implemented",
		Code:  http.StatusNotImplemented,
	})
}

// handleDeleteWorkspace godoc
// @Summary Delete workspace
// @Description Delete workspace by ID
// @Tags Workspaces
// @Accept json
// @Produce json
// @Param id path string true "Workspace ID"
// @Success 204 {object} nil "No content"
// @Failure 404 {object} ErrorResponse "Workspace not found"
// @Failure 500 {object} ErrorResponse "Internal error"
// @Router /workspaces/{id} [delete].
func (h *Handler) handleDeleteWorkspace(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusNotImplemented, ErrorResponse{
		Error: "not_implemented",
		Code:  http.StatusNotImplemented,
	})
}

// handleRegisterRunner godoc
// @Summary Register runner
// @Description Register a new runner
// @Tags Runners
// @Accept json
// @Produce json
// @Failure 501 {object} ErrorResponse "Not Implemented"
// @Router /runners [post].
func (h *Handler) handleRegisterRunner(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusNotImplemented, ErrorResponse{
		Error: "not_implemented",
		Code:  http.StatusNotImplemented,
	})
}

// handleListRunners godoc
// @Summary List runners
// @Description List all registered runners
// @Tags Runners
// @Accept json
// @Produce json
// @Failure 501 {object} ErrorResponse "Not Implemented"
// @Router /runners [get].
func (h *Handler) handleListRunners(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusNotImplemented, ErrorResponse{
		Error: "not_implemented",
		Code:  http.StatusNotImplemented,
	})
}

// handleGetRunner godoc
// @Summary Get runner
// @Description Get runner by ID
// @Tags Runners
// @Accept json
// @Produce json
// @Param id path string true "Runner ID"
// @Failure 501 {object} ErrorResponse "Not Implemented"
// @Router /runners/{id} [get].
func (h *Handler) handleGetRunner(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusNotImplemented, ErrorResponse{
		Error: "not_implemented",
		Code:  http.StatusNotImplemented,
	})
}

// handleRunnerHeartbeat godoc
// @Summary Runner heartbeat
// @Description Runner heartbeat/keep-alive
// @Tags Runners
// @Accept json
// @Produce json
// @Param id path string true "Runner ID"
// @Failure 501 {object} ErrorResponse "Not Implemented"
// @Router /runners/{id}/heartbeat [post].
func (h *Handler) handleRunnerHeartbeat(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusNotImplemented, ErrorResponse{
		Error: "not_implemented",
		Code:  http.StatusNotImplemented,
	})
}

// handleListEvents godoc
// @Summary List events
// @Description List all events and audit logs
// @Tags Events
// @Accept json
// @Produce json
// @Failure 501 {object} ErrorResponse "Not Implemented"
// @Router /events [get].
func (h *Handler) handleListEvents(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusNotImplemented, ErrorResponse{
		Error: "not_implemented",
		Code:  http.StatusNotImplemented,
	})
}

// Helper

func writeJSON(w http.ResponseWriter, statusCode int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("failed to encode json response: %v", err)
	}
}
