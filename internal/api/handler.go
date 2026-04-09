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
	"github.com/UtopikCode/quickspaces-control-plane/internal/organization"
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

	// Organization endpoints
	h.mux.HandleFunc("POST /api/v1/organizations", h.handleCreateOrganization)
	h.mux.HandleFunc("GET /api/v1/organizations", h.handleListOrganizations)
	h.mux.HandleFunc("GET /api/v1/organizations/{org_id}", h.handleGetOrganization)
	h.mux.HandleFunc("PATCH /api/v1/organizations/{org_id}", h.handleUpdateOrganization)
	h.mux.HandleFunc("DELETE /api/v1/organizations/{org_id}", h.handleDeleteOrganization)

	// Organization member endpoints
	h.mux.HandleFunc("POST /api/v1/organizations/{org_id}/members", h.handleAddOrganizationMember)
	h.mux.HandleFunc("GET /api/v1/organizations/{org_id}/members", h.handleListOrganizationMembers)
	h.mux.HandleFunc("PATCH /api/v1/organizations/{org_id}/members/{user_id}", h.handleUpdateOrganizationMember)
	h.mux.HandleFunc("DELETE /api/v1/organizations/{org_id}/members/{user_id}", h.handleRemoveOrganizationMember)

	// Provider endpoints
	h.mux.HandleFunc("POST /api/v1/organizations/{org_id}/providers", h.handleCreateProvider)
	h.mux.HandleFunc("GET /api/v1/organizations/{org_id}/providers", h.handleListProviders)
	h.mux.HandleFunc("GET /api/v1/organizations/{org_id}/providers/{provider_id}", h.handleGetProvider)
	h.mux.HandleFunc("PATCH /api/v1/organizations/{org_id}/providers/{provider_id}", h.handleUpdateProvider)
	h.mux.HandleFunc("DELETE /api/v1/organizations/{org_id}/providers/{provider_id}", h.handleDeleteProvider)

	// Service Principal endpoints
	h.mux.HandleFunc("POST /api/v1/organizations/{org_id}/principals", h.handleCreatePrincipal)
	h.mux.HandleFunc("GET /api/v1/organizations/{org_id}/principals", h.handleListPrincipals)
	h.mux.HandleFunc("GET /api/v1/organizations/{org_id}/principals/{principal_id}", h.handleGetPrincipal)
	h.mux.HandleFunc("PATCH /api/v1/organizations/{org_id}/principals/{principal_id}", h.handleUpdatePrincipal)
	h.mux.HandleFunc("DELETE /api/v1/organizations/{org_id}/principals/{principal_id}", h.handleDeletePrincipal)

	// Principal Token endpoints
	h.mux.HandleFunc("POST /api/v1/organizations/{org_id}/principals/{principal_id}/tokens", h.handleCreateToken)
	h.mux.HandleFunc("GET /api/v1/organizations/{org_id}/principals/{principal_id}/tokens", h.handleListTokens)
	h.mux.HandleFunc("DELETE /api/v1/organizations/{org_id}/principals/{principal_id}/tokens/{token_id}", h.handleRevokeToken)

	// Workspace endpoints
	h.mux.HandleFunc("POST /api/v1/workspaces", h.handleCreateWorkspace)
	h.mux.HandleFunc("GET /api/v1/workspaces", h.handleListWorkspaces)
	h.mux.HandleFunc("GET /api/v1/workspaces/{id}", h.handleGetWorkspace)
	h.mux.HandleFunc("PATCH /api/v1/workspaces/{id}", h.handleUpdateWorkspace)
	h.mux.HandleFunc("DELETE /api/v1/workspaces/{id}", h.handleDeleteWorkspace)

	// Organization workspace endpoints (for org-scoped resource provisioning)
	h.mux.HandleFunc("POST /api/v1/organizations/{org_id}/workspaces", h.handleCreateOrgWorkspace)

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

	w.Header().Set("Content-Type", "application/json")

	// CORS headers - fully permissive in debug mode
	if h.cfg.Debug {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With")
		w.Header().Set("Access-Control-Max-Age", "3600")
	}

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
// @Description Initiate OAuth login flow for a supported provider (github, gitlab)
// @Tags Authentication
// @Accept json
// @Produce json
// @Param provider path string true "Provider type: github or gitlab"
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
// @Param provider path string true "Provider type: github or gitlab"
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
func (h *Handler) handleCreateWorkspace(w http.ResponseWriter, r *http.Request) {
	var req workspace.WorkspaceCreateRequest
	// limit body to 1MB
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_request",
			Code:    http.StatusBadRequest,
			Message: err.Error(),
		})
		return
	}

	if err := req.Validate(); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_request",
			Code:    http.StatusBadRequest,
			Message: err.Error(),
		})
		return
	}

	// Generate workspace id
	idGen := auth.NewTokenGenerator()
	wid, err := idGen.Generate(8)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "internal_error", Code: http.StatusInternalServerError})
		return
	}

	now := time.Now().UTC()

	// Insert into DB
	_, err = h.db.Exec(`
		INSERT INTO workspaces (
			workspace_id, owner_provider, owner_provider_id, repo_provider, repo_owner, repo_name, repo_url, ref,
			devcontainer_config, workspace_settings, ttl_policy, labels, desired_state, actual_state, created_at, updated_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16)
	`,
		wid,
		req.OwnerProvider,
		req.OwnerProviderID,
		req.RepoProvider,
		req.RepoOwner,
		req.RepoName,
		req.RepoURL,
		req.Ref,
		req.DevcontainerConfig,
		req.WorkspaceSettings,
		req.TTLPolicy,
		req.Labels,
		workspace.StateStopped,
		workspace.ActualUnknown,
		now,
		now,
	)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "db_error", Code: http.StatusInternalServerError, Message: err.Error()})
		return
	}

	ws, _ := workspace.NewWorkspace(wid, &req)
	ws.CreatedAt = now
	ws.UpdatedAt = now

	writeJSON(w, http.StatusCreated, ws)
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
func (h *Handler) handleListWorkspaces(w http.ResponseWriter, r *http.Request) {
	rows, err := h.db.Query(`
		SELECT workspace_id, owner_provider, owner_provider_id, repo_provider, repo_owner, repo_name, repo_url, ref,
			   devcontainer_config, workspace_settings, desired_state, actual_state, runner_id, connection_url,
			   initial_startup, paused_at, ttl_policy, labels, created_at, updated_at
		FROM workspaces
		ORDER BY created_at DESC
		LIMIT 100
	`)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "db_error", Code: http.StatusInternalServerError, Message: err.Error()})
		return
	}
	defer rows.Close()

	list := make([]workspace.Workspace, 0)
	for rows.Next() {
		var (
			wid, ownerProv, ownerProvID, repoProv, repoOwner, repoName, repoURL, ref string
			devBytes, settingsBytes, labelsBytes                                     []byte
			desiredState, actualState                                                string
			runnerID                                                                 sql.NullString
			connectionURL                                                            sql.NullString
			initialStartup                                                           sql.NullTime
			pausedAt                                                                 sql.NullTime
			ttlPolicy                                                                sql.NullString
			createdAt                                                                time.Time
			updatedAt                                                                time.Time
		)

		if err := rows.Scan(&wid, &ownerProv, &ownerProvID, &repoProv, &repoOwner, &repoName, &repoURL, &ref,
			&devBytes, &settingsBytes, &desiredState, &actualState, &runnerID, &connectionURL,
			&initialStartup, &pausedAt, &ttlPolicy, &labelsBytes, &createdAt, &updatedAt); err != nil {
			log.Printf("failed to scan workspace row: %v", err)
			continue
		}

		var devCfg *map[string]interface{}
		if len(devBytes) > 0 {
			var m map[string]interface{}
			if err := json.Unmarshal(devBytes, &m); err == nil {
				devCfg = &m
			}
		}
		var wsSettings *map[string]interface{}
		if len(settingsBytes) > 0 {
			var m map[string]interface{}
			if err := json.Unmarshal(settingsBytes, &m); err == nil {
				wsSettings = &m
			}
		}
		var labels *map[string]string
		if len(labelsBytes) > 0 {
			var m map[string]string
			if err := json.Unmarshal(labelsBytes, &m); err == nil {
				labels = &m
			}
		}

		var runnerPtr *string
		if runnerID.Valid {
			runnerPtr = &runnerID.String
		}
		var connPtr *string
		if connectionURL.Valid {
			connPtr = &connectionURL.String
		}
		var initialPtr *time.Time
		if initialStartup.Valid {
			t := initialStartup.Time
			initialPtr = &t
		}
		var pausedPtr *time.Time
		if pausedAt.Valid {
			t := pausedAt.Time
			pausedPtr = &t
		}
		var ttlPtr *string
		if ttlPolicy.Valid {
			ttlPtr = &ttlPolicy.String
		}

		ws := workspace.Workspace{
			WorkspaceID:        wid,
			OwnerProvider:      ownerProv,
			OwnerProviderID:    ownerProvID,
			RepoProvider:       repoProv,
			RepoOwner:          repoOwner,
			RepoName:           repoName,
			RepoURL:            repoURL,
			Ref:                ref,
			DevcontainerConfig: devCfg,
			WorkspaceSettings:  wsSettings,
			DesiredState:       workspace.WorkspaceState(desiredState),
			ActualState:        workspace.ActualState(actualState),
			RunnerID:           runnerPtr,
			ConnectionURL:      connPtr,
			InitialStartup:     initialPtr,
			PausedAt:           pausedPtr,
			TTLPolicy:          ttlPtr,
			Labels:             labels,
			CreatedAt:          createdAt,
			UpdatedAt:          updatedAt,
		}

		list = append(list, ws)
	}

	if err := rows.Err(); err != nil {
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "db_error", Code: http.StatusInternalServerError, Message: err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, list)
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
func (h *Handler) handleGetWorkspace(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		id = r.URL.Query().Get("id")
	}
	if id == "" {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "invalid_request", Code: http.StatusBadRequest, Message: "workspace id required"})
		return
	}

	row := h.db.QueryRow(`
		SELECT workspace_id, owner_provider, owner_provider_id, repo_provider, repo_owner, repo_name, repo_url, ref,
			   devcontainer_config, workspace_settings, desired_state, actual_state, runner_id, connection_url,
			   initial_startup, paused_at, ttl_policy, labels, created_at, updated_at
		FROM workspaces WHERE workspace_id = $1 LIMIT 1
	`, id)

	var (
		wid, ownerProv, ownerProvID, repoProv, repoOwner, repoName, repoURL, ref string
		devBytes, settingsBytes, labelsBytes                                     []byte
		desiredState, actualState                                                string
		runnerID                                                                 sql.NullString
		connectionURL                                                            sql.NullString
		initialStartup                                                           sql.NullTime
		pausedAt                                                                 sql.NullTime
		ttlPolicy                                                                sql.NullString
		createdAt                                                                time.Time
		updatedAt                                                                time.Time
	)

	if err := row.Scan(&wid, &ownerProv, &ownerProvID, &repoProv, &repoOwner, &repoName, &repoURL, &ref,
		&devBytes, &settingsBytes, &desiredState, &actualState, &runnerID, &connectionURL,
		&initialStartup, &pausedAt, &ttlPolicy, &labelsBytes, &createdAt, &updatedAt); err != nil {
		if err == sql.ErrNoRows {
			writeJSON(w, http.StatusNotFound, ErrorResponse{Error: "not_found", Code: http.StatusNotFound})
			return
		}
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "db_error", Code: http.StatusInternalServerError, Message: err.Error()})
		return
	}

	var devCfg *map[string]interface{}
	if len(devBytes) > 0 {
		var m map[string]interface{}
		if err := json.Unmarshal(devBytes, &m); err == nil {
			devCfg = &m
		}
	}
	var wsSettings *map[string]interface{}
	if len(settingsBytes) > 0 {
		var m map[string]interface{}
		if err := json.Unmarshal(settingsBytes, &m); err == nil {
			wsSettings = &m
		}
	}
	var labels *map[string]string
	if len(labelsBytes) > 0 {
		var m map[string]string
		if err := json.Unmarshal(labelsBytes, &m); err == nil {
			labels = &m
		}
	}

	var runnerPtr *string
	if runnerID.Valid {
		runnerPtr = &runnerID.String
	}
	var connPtr *string
	if connectionURL.Valid {
		connPtr = &connectionURL.String
	}
	var initialPtr *time.Time
	if initialStartup.Valid {
		t := initialStartup.Time
		initialPtr = &t
	}
	var pausedPtr *time.Time
	if pausedAt.Valid {
		t := pausedAt.Time
		pausedPtr = &t
	}
	var ttlPtr *string
	if ttlPolicy.Valid {
		ttlPtr = &ttlPolicy.String
	}

	ws := workspace.Workspace{
		WorkspaceID:        wid,
		OwnerProvider:      ownerProv,
		OwnerProviderID:    ownerProvID,
		RepoProvider:       repoProv,
		RepoOwner:          repoOwner,
		RepoName:           repoName,
		RepoURL:            repoURL,
		Ref:                ref,
		DevcontainerConfig: devCfg,
		WorkspaceSettings:  wsSettings,
		DesiredState:       workspace.WorkspaceState(desiredState),
		ActualState:        workspace.ActualState(actualState),
		RunnerID:           runnerPtr,
		ConnectionURL:      connPtr,
		InitialStartup:     initialPtr,
		PausedAt:           pausedPtr,
		TTLPolicy:          ttlPtr,
		Labels:             labels,
		CreatedAt:          createdAt,
		UpdatedAt:          updatedAt,
	}

	writeJSON(w, http.StatusOK, ws)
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
func (h *Handler) handleUpdateWorkspace(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		id = r.URL.Query().Get("id")
	}
	if id == "" {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "invalid_request", Code: http.StatusBadRequest, Message: "workspace id required"})
		return
	}

	var req workspace.WorkspaceCreateRequest
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "invalid_request", Code: http.StatusBadRequest, Message: err.Error()})
		return
	}

	// Validate minimal fields for update where applicable
	if req.RepoURL == "" && req.Ref == "" && req.DevcontainerConfig == nil && req.WorkspaceSettings == nil && req.TTLPolicy == nil && req.Labels == nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "invalid_request", Code: http.StatusBadRequest, Message: "nothing to update"})
		return
	}

	now := time.Now().UTC()

	_, err := h.db.Exec(`
		UPDATE workspaces SET
			repo_url = COALESCE($2, repo_url),
			ref = COALESCE($3, ref),
			devcontainer_config = COALESCE($4, devcontainer_config),
			workspace_settings = COALESCE($5, workspace_settings),
			ttl_policy = COALESCE($6, ttl_policy),
			labels = COALESCE($7, labels),
			updated_at = $8
		WHERE workspace_id = $1
	`, id, req.RepoURL, req.Ref, req.DevcontainerConfig, req.WorkspaceSettings, req.TTLPolicy, req.Labels, now)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "db_error", Code: http.StatusInternalServerError, Message: err.Error()})
		return
	}

	// Return updated workspace
	// Delegate to handleGetWorkspace to fetch current state
	h.handleGetWorkspace(w, r)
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
func (h *Handler) handleDeleteWorkspace(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		id = r.URL.Query().Get("id")
	}
	if id == "" {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "invalid_request", Code: http.StatusBadRequest, Message: "workspace id required"})
		return
	}

	res, err := h.db.Exec(`DELETE FROM workspaces WHERE workspace_id = $1`, id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "db_error", Code: http.StatusInternalServerError, Message: err.Error()})
		return
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		writeJSON(w, http.StatusNotFound, ErrorResponse{Error: "not_found", Code: http.StatusNotFound})
		return
	}

	w.WriteHeader(http.StatusNoContent)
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

// handleCreateOrgWorkspace godoc
// @Summary Create organization workspace
// @Description Create a new workspace within an organization with policies and ownership
// @Tags Organization Workspaces
// @Accept json
// @Produce json
// @Param org_id path string true "Organization ID"
// @Param body body organization.CreateRequest true "Workspace creation request"
// @Success 201 {object} organization.Workspace "Created workspace"
// @Failure 400 {object} ErrorResponse "Bad request"
// @Failure 409 {object} ErrorResponse "Conflict (slug already exists)"
// @Failure 500 {object} ErrorResponse "Internal error"
// @Router /organizations/{org_id}/workspaces [post].
func (h *Handler) handleCreateOrgWorkspace(w http.ResponseWriter, r *http.Request) {
	orgID := r.PathValue("org_id")
	if orgID == "" {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_request",
			Code:    http.StatusBadRequest,
			Message: "org_id is required",
		})
		return
	}

	var req organization.CreateRequest
	// Limit body to 1MB
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_request",
			Code:    http.StatusBadRequest,
			Message: err.Error(),
		})
		return
	}

	// Validate request
	if err := req.Validate(); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_request",
			Code:    http.StatusBadRequest,
			Message: err.Error(),
		})
		return
	}

	// Generate workspace ID (format: ws_<random>)
	idGen := auth.NewTokenGenerator()
	wid, err := idGen.Generate(8)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error: "internal_error",
			Code:  http.StatusInternalServerError,
		})
		return
	}
	workspaceID := "ws_" + wid

	now := time.Now().UTC()

	// Serialize policies and metadata to JSON
	var policiesJSON []byte
	if req.Policies != nil {
		var err2 error
		policiesJSON, err2 = json.Marshal(req.Policies)
		if err2 != nil {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{
				Error:   "invalid_request",
				Code:    http.StatusBadRequest,
				Message: "invalid policies format: " + err2.Error(),
			})
			return
		}
	}

	var metadataJSON []byte
	if req.Metadata != nil {
		var err2 error
		metadataJSON, err2 = json.Marshal(req.Metadata)
		if err2 != nil {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{
				Error:   "invalid_request",
				Code:    http.StatusBadRequest,
				Message: "invalid metadata format: " + err2.Error(),
			})
			return
		}
	}

	// Insert into org_workspaces table
	_, err = h.db.Exec(`
		INSERT INTO org_workspaces (
			workspace_id, org_id, name, slug, description, status, type, owner_id, owner_role,
			policies, metadata, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
	`,
		workspaceID,
		orgID,
		req.Name,
		req.Slug,
		req.Description,
		"active",
		req.Type,
		req.OwnerID,
		"owner",
		policiesJSON,
		metadataJSON,
		now,
		now,
	)
	if err != nil {
		// Check if this is a unique constraint violation (slug already exists)
		if err.Error() == "pq: duplicate key value violates unique constraint \"org_workspaces_org_id_slug_key\"" {
			writeJSON(w, http.StatusConflict, ErrorResponse{
				Error:   "workspace_exists",
				Code:    http.StatusConflict,
				Message: "Workspace with slug '" + req.Slug + "' already exists in this organization",
			})
			return
		}
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error:   "db_error",
			Code:    http.StatusInternalServerError,
			Message: err.Error(),
		})
		return
	}

	// Create and return response
	ws := organization.NewWorkspace(workspaceID, orgID, &req)
	writeJSON(w, http.StatusCreated, ws)
}

// Helper

func writeJSON(w http.ResponseWriter, statusCode int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("failed to encode json response: %v", err)
	}
}
