// Package api exposes the REST API for the QuickSpaces v1 control plane.
package api

import (
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"github.com/UtopikCode/quickspaces-control-plane/internal/auth"
	"github.com/UtopikCode/quickspaces-control-plane/internal/config"
	"github.com/UtopikCode/quickspaces-control-plane/internal/database"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	swaggerFiles "github.com/swaggo/files"
	ginswagger "github.com/swaggo/gin-swagger"
	"go.uber.org/zap"
)

// Handler is the main HTTP request handler for the control plane.
type Handler struct {
	db       database.DB
	cfg      *config.Config
	engine   *gin.Engine
	logger   *zap.SugaredLogger
	github   *auth.GitHubOAuthProvider
	stateMu  sync.RWMutex
	stateMap map[string]time.Time // state -> creation time (for CSRF validation)
}

// New creates a new HTTP handler with all routes configured for v1.
func New(db database.DB, cfg *config.Config, logger *zap.SugaredLogger) *Handler {
	engine := gin.Default()

	// Initialize GitHub OAuth provider
	githubProvider := auth.NewGitHubOAuthProvider(
		cfg.GitHubClientID,
		cfg.GitHubClientSecret,
		cfg.GitHubRedirectURL,
		db,
	)

	h := &Handler{
		db:       db,
		cfg:      cfg,
		engine:   engine,
		logger:   logger,
		github:   githubProvider,
		stateMap: make(map[string]time.Time),
	}

	// Middleware
	engine.Use(h.corsMiddleware())

	// Swagger documentation
	engine.GET("/swagger/*any", ginswagger.WrapHandler(swaggerFiles.Handler))

	// Health endpoints
	engine.GET("/api/v1/health", h.handleHealth)

	// Authentication endpoints (no auth required)
	engine.POST("/auth/github/login", h.handleGitHubLogin)
	engine.POST("/auth/github/callback", h.handleGitHubCallback)

	// Workspace endpoints (require auth)
	workspaceGroup := engine.Group("/api/v1/workspaces")
	workspaceGroup.Use(h.authMiddleware())
	{
		workspaceGroup.POST("", h.createWorkspace)
		workspaceGroup.GET("", h.listWorkspaces)
		workspaceGroup.GET("/:id", h.getWorkspace)
		workspaceGroup.PATCH("/:id", h.updateWorkspace)
		workspaceGroup.DELETE("/:id", h.deleteWorkspace)
		workspaceGroup.POST("/:id/start", h.startWorkspace)
		workspaceGroup.POST("/:id/pause", h.pauseWorkspace)
		workspaceGroup.POST("/:id/stop", h.stopWorkspace)
	}

	// Runner endpoints (public; auth via runner_secret)
	runnerGroup := engine.Group("/api/v1/runners")
	{
		runnerGroup.POST("/register", h.registerRunner)
		runnerGroup.POST("/:id/heartbeat", h.runnerHeartbeat)
	}

	return h
}

// ServeHTTP implements http.Handler interface.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.engine.ServeHTTP(w, r)
}

// Engine returns the underlying Gin engine.
func (h *Handler) Engine() *gin.Engine {
	return h.engine
}

// corsMiddleware adds CORS headers.
func (h *Handler) corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Max-Age", "3600")

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusOK)
			return
		}

		c.Next()
	}
}

// authMiddleware requires a valid session token (Bearer {account_id}).
func (h *Handler) authMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "missing authorization header"})
			c.Abort()
			return
		}

		// Extract token from "Bearer <token>" format
		var token string
		if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
			token = authHeader[7:]
		} else {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid authorization format"})
			c.Abort()
			return
		}

		// Token is account_id; verify account exists
		acc, err := h.db.GetAccountByID(c.Request.Context(), token)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			c.Abort()
			return
		}

		// Store account in context for handlers
		c.Set("account_id", acc.ID)
		c.Set("account", acc)
		c.Next()
	}
}

// handleHealth returns health status.
func (h *Handler) handleHealth(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"version": "v1",
	})
}

// handleGitHubLogin initiates GitHub OAuth flow.
// @Summary Initiate GitHub OAuth login
// @Description Start GitHub OAuth flow
// @Tags auth
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Router /auth/github/login [post]
func (h *Handler) handleGitHubLogin(c *gin.Context) {
	// Generate state token for CSRF protection
	state := uuid.New().String()
	h.stateMu.Lock()
	h.stateMap[state] = time.Now()
	h.stateMu.Unlock()

	redirectURL := h.github.GetAuthURL(state)
	c.JSON(http.StatusOK, gin.H{
		"redirect_url": redirectURL,
	})
}

// handleGitHubCallback handles GitHub OAuth callback.
// @Summary Handle GitHub OAuth callback
// @Description Exchange GitHub code for account
// @Tags auth
// @Accept json
// @Produce json
// @Param body body map[string]interface{} true "OAuth callback data"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Router /auth/github/callback [post]
func (h *Handler) handleGitHubCallback(c *gin.Context) {
	var req struct {
		Code  string `json:"code" binding:"required"`
		State string `json:"state" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Verify state (CSRF)
	h.stateMu.RLock()
	_, ok := h.stateMap[req.State]
	h.stateMu.RUnlock()

	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid state"})
		return
	}

	// Clean up state
	h.stateMu.Lock()
	delete(h.stateMap, req.State)
	h.stateMu.Unlock()

	// Exchange code for token via GitHub
	acc, err := h.github.ExchangeCodeForAccount(c.Request.Context(), req.Code)
	if err != nil {
		h.logger.Errorf("failed to exchange OAuth code: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to authenticate"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"account_id":      acc.ID,
		"github_username": acc.GitHubUsername,
		"session_token":   acc.ID, // v1: session token is the account ID
		"expires_in":      86400,
	})
}

// createWorkspace creates a new workspace.
// @Summary Create workspace
// @Description Create a new workspace for the authenticated account
// @Tags workspaces
// @Accept json
// @Produce json
// @Security Bearer
// @Param body body map[string]interface{} true "Workspace creation data"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Router /api/v1/workspaces [post]
func (h *Handler) createWorkspace(c *gin.Context) {
	accountID, ok := c.Get("account_id")
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req struct {
		SourceType    string                 `json:"source_type" binding:"required"`
		SourceConfig  map[string]interface{} `json:"source_config" binding:"required"`
		AdapterType   string                 `json:"adapter_type" binding:"required"`
		RuntimeConfig map[string]interface{} `json:"runtime_config" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Convert maps to JSON
	sourceConfigJSON, _ := json.Marshal(req.SourceConfig)
	runtimeConfigJSON, _ := json.Marshal(req.RuntimeConfig)

	// Create workspace
	workspace := &database.Workspace{
		ID:            uuid.New().String(),
		AccountID:     accountID.(string),
		SourceType:    req.SourceType,
		SourceConfig:  sourceConfigJSON,
		AdapterType:   req.AdapterType,
		RuntimeConfig: runtimeConfigJSON,
		DesiredState:  "created",
		ActualState:   "created",
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	if err := h.db.CreateWorkspace(c.Request.Context(), workspace); err != nil {
		h.logger.Errorf("failed to create workspace: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create workspace"})
		return
	}

	c.JSON(http.StatusCreated, workspaceResponse(workspace))
}

// listWorkspaces lists all workspaces for the authenticated account.
// @Summary List workspaces
// @Description Get all workspaces for the authenticated account
// @Tags workspaces
// @Produce json
// @Security Bearer
// @Success 200 {array} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Router /api/v1/workspaces [get]
func (h *Handler) listWorkspaces(c *gin.Context) {
	accountID, ok := c.Get("account_id")
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	workspaces, err := h.db.ListWorkspacesByAccountID(c.Request.Context(), accountID.(string))
	if err != nil {
		h.logger.Errorf("failed to list workspaces: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list workspaces"})
		return
	}

	if workspaces == nil {
		workspaces = []*database.Workspace{}
	}

	responses := make([]map[string]interface{}, len(workspaces))
	for i, ws := range workspaces {
		responses[i] = workspaceResponse(ws)
	}

	c.JSON(http.StatusOK, gin.H{
		"workspaces": responses,
		"total":      len(workspaces),
	})
}

// getWorkspace retrieves a single workspace.
// @Summary Get workspace
// @Description Get a single workspace by ID
// @Tags workspaces
// @Produce json
// @Security Bearer
// @Param id path string true "Workspace ID"
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /api/v1/workspaces/{id} [get]
func (h *Handler) getWorkspace(c *gin.Context) {
	accountID, ok := c.Get("account_id")
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	workspaceID := c.Param("id")
	ws, err := h.db.GetWorkspaceByID(c.Request.Context(), workspaceID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "workspace not found"})
		return
	}

	// Verify ownership
	if ws.AccountID != accountID.(string) {
		c.JSON(http.StatusNotFound, gin.H{"error": "workspace not found"})
		return
	}

	c.JSON(http.StatusOK, workspaceResponse(ws))
}

// updateWorkspace updates workspace metadata.
// @Summary Update workspace
// @Description Update workspace metadata (runtime_config, etc.)
// @Tags workspaces
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path string true "Workspace ID"
// @Param body body map[string]interface{} true "Workspace update data"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /api/v1/workspaces/{id} [patch]
func (h *Handler) updateWorkspace(c *gin.Context) {
	accountID, ok := c.Get("account_id")
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	workspaceID := c.Param("id")
	ws, err := h.db.GetWorkspaceByID(c.Request.Context(), workspaceID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "workspace not found"})
		return
	}

	// Verify ownership
	if ws.AccountID != accountID.(string) {
		c.JSON(http.StatusNotFound, gin.H{"error": "workspace not found"})
		return
	}

	var req struct {
		RuntimeConfig map[string]interface{} `json:"runtime_config"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.RuntimeConfig != nil {
		runtimeConfigJSON, _ := json.Marshal(req.RuntimeConfig)
		ws.RuntimeConfig = runtimeConfigJSON
	}

	ws.UpdatedAt = time.Now()

	if err := h.db.UpdateWorkspace(c.Request.Context(), ws); err != nil {
		h.logger.Errorf("failed to update workspace: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update workspace"})
		return
	}

	c.JSON(http.StatusOK, workspaceResponse(ws))
}

// deleteWorkspace deletes a workspace.
// @Summary Delete workspace
// @Description Delete a workspace by ID
// @Tags workspaces
// @Security Bearer
// @Param id path string true "Workspace ID"
// @Success 204
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /api/v1/workspaces/{id} [delete]
func (h *Handler) deleteWorkspace(c *gin.Context) {
	accountID, ok := c.Get("account_id")
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	workspaceID := c.Param("id")
	ws, err := h.db.GetWorkspaceByID(c.Request.Context(), workspaceID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "workspace not found"})
		return
	}

	// Verify ownership
	if ws.AccountID != accountID.(string) {
		c.JSON(http.StatusNotFound, gin.H{"error": "workspace not found"})
		return
	}

	if err := h.db.DeleteWorkspace(c.Request.Context(), workspaceID); err != nil {
		h.logger.Errorf("failed to delete workspace: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete workspace"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "deleted"})
}

// startWorkspace starts a workspace (desired_state = "running").
// @Summary Start workspace
// @Description Start a workspace
// @Tags workspaces
// @Produce json
// @Security Bearer
// @Param id path string true "Workspace ID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 409 {object} map[string]interface{} "No available runners"
// @Router /api/v1/workspaces/{id}/start [post]
func (h *Handler) startWorkspace(c *gin.Context) {
	accountID, ok := c.Get("account_id")
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	workspaceID := c.Param("id")
	ws, err := h.db.GetWorkspaceByID(c.Request.Context(), workspaceID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "workspace not found"})
		return
	}

	// Verify ownership
	if ws.AccountID != accountID.(string) {
		c.JSON(http.StatusNotFound, gin.H{"error": "workspace not found"})
		return
	}

	// Check valid state transition
	if ws.ActualState != "created" && ws.ActualState != "paused" && ws.ActualState != "stopped" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid workspace state for start"})
		return
	}

	// Find an available runner
	runners, err := h.db.GetAvailableRunners(c.Request.Context())
	if err != nil || len(runners) == 0 {
		c.JSON(http.StatusConflict, gin.H{"error": "no available runners"})
		return
	}

	// Assign runner (simple: first available)
	runner := runners[0]
	ws.RunnerID = &runner.ID
	ws.DesiredState = "running"
	ws.UpdatedAt = time.Now()

	if err := h.db.UpdateWorkspace(c.Request.Context(), ws); err != nil {
		h.logger.Errorf("failed to update workspace: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to start workspace"})
		return
	}

	c.JSON(http.StatusOK, workspaceResponse(ws))
}

// pauseWorkspace pauses a workspace (desired_state = "paused").
// @Summary Pause workspace
// @Description Pause a workspace
// @Tags workspaces
// @Produce json
// @Security Bearer
// @Param id path string true "Workspace ID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /api/v1/workspaces/{id}/pause [post]
func (h *Handler) pauseWorkspace(c *gin.Context) {
	accountID, ok := c.Get("account_id")
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	workspaceID := c.Param("id")
	ws, err := h.db.GetWorkspaceByID(c.Request.Context(), workspaceID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "workspace not found"})
		return
	}

	// Verify ownership
	if ws.AccountID != accountID.(string) {
		c.JSON(http.StatusNotFound, gin.H{"error": "workspace not found"})
		return
	}

	// Check valid state
	if ws.ActualState != "running" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "workspace must be running to pause"})
		return
	}

	ws.DesiredState = "paused"
	ws.UpdatedAt = time.Now()

	if err := h.db.UpdateWorkspace(c.Request.Context(), ws); err != nil {
		h.logger.Errorf("failed to update workspace: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to pause workspace"})
		return
	}

	c.JSON(http.StatusOK, workspaceResponse(ws))
}

// stopWorkspace stops a workspace (desired_state = "stopped").
// @Summary Stop workspace
// @Description Stop a workspace
// @Tags workspaces
// @Produce json
// @Security Bearer
// @Param id path string true "Workspace ID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /api/v1/workspaces/{id}/stop [post]
func (h *Handler) stopWorkspace(c *gin.Context) {
	accountID, ok := c.Get("account_id")
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	workspaceID := c.Param("id")
	ws, err := h.db.GetWorkspaceByID(c.Request.Context(), workspaceID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "workspace not found"})
		return
	}

	// Verify ownership
	if ws.AccountID != accountID.(string) {
		c.JSON(http.StatusNotFound, gin.H{"error": "workspace not found"})
		return
	}

	// Check valid state
	if ws.ActualState != "running" && ws.ActualState != "paused" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid workspace state for stop"})
		return
	}

	ws.DesiredState = "stopped"
	ws.UpdatedAt = time.Now()

	if err := h.db.UpdateWorkspace(c.Request.Context(), ws); err != nil {
		h.logger.Errorf("failed to update workspace: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to stop workspace"})
		return
	}

	c.JSON(http.StatusOK, workspaceResponse(ws))
}

// registerRunner registers a new runner.
// @Summary Register runner
// @Description Register a new runner with the control plane
// @Tags runners
// @Accept json
// @Produce json
// @Param body body map[string]interface{} true "Runner registration data"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Router /api/v1/runners/register [post]
func (h *Handler) registerRunner(c *gin.Context) {
	var req struct {
		RunnerID        string                 `json:"runner_id" binding:"required"`
		MaxConcurrent   int                    `json:"max_concurrent_workspaces" binding:"required"`
		Tags            map[string]interface{} `json:"tags" binding:"required"`
		CertFingerprint *string                `json:"cert_fingerprint"`
		PublicKey       *string                `json:"public_key"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Generate runner secret
	runnerSecret := uuid.New().String()
	runnerSecretHash := hash(runnerSecret)

	// Convert tags to JSON
	tagsJSON, _ := json.Marshal(req.Tags)

	// Create runner
	runner := &database.Runner{
		ID:                      uuid.New().String(),
		RunnerID:                req.RunnerID,
		Status:                  "online",
		MaxConcurrentWorkspaces: req.MaxConcurrent,
		Tags:                    tagsJSON,
		RunnerSecretHash:        runnerSecretHash,
		CertFingerprint:         req.CertFingerprint,
		PublicKey:               req.PublicKey,
		CreatedAt:               time.Now(),
		UpdatedAt:               time.Now(),
	}

	if err := h.db.CreateRunner(c.Request.Context(), runner); err != nil {
		h.logger.Errorf("failed to create runner: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to register runner"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":            runner.ID,
		"runner_id":     runner.RunnerID,
		"runner_secret": runnerSecret,
		"status":        "online",
	})
}

// runnerHeartbeat handles runner heartbeat requests.
// @Summary Runner heartbeat
// @Description Handle runner heartbeat and receive commands
// @Tags runners
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path string true "Runner ID"
// @Param body body map[string]interface{} true "Heartbeat data"
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /api/v1/runners/{id}/heartbeat [post]
func (h *Handler) runnerHeartbeat(c *gin.Context) {
	runnerID := c.Param("id")

	var req struct {
		CurrentWorkspaces map[string]map[string]interface{} `json:"current_workspaces"`
		AvailableCapacity int                               `json:"available_capacity"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get runner
	runner, err := h.db.GetRunnerByID(c.Request.Context(), runnerID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "runner not found"})
		return
	}

	// Update runner heartbeat
	now := time.Now()
	runner.LastHeartbeatAt = &now
	runner.Status = "online"
	runner.UpdatedAt = now

	if err := h.db.UpdateRunner(c.Request.Context(), runner); err != nil {
		h.logger.Errorf("failed to update runner: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to process heartbeat"})
		return
	}

	// Update workspace states from runner report
	for wsID, wsStatus := range req.CurrentWorkspaces {
		if state, ok := wsStatus["actual_state"].(string); ok && state != "" {
			ws, _ := h.db.GetWorkspaceByID(c.Request.Context(), wsID)
			if ws != nil {
				ws.ActualState = state
				if connURL, ok := wsStatus["connection_url"].(string); ok && connURL != "" {
					ws.ConnectionURL = &connURL
				}
				ws.UpdatedAt = time.Now()
				h.db.UpdateWorkspace(c.Request.Context(), ws)
			}
		}
	}

	// Generate commands for workspaces on this runner
	workspaces, _ := h.db.ListWorkspacesByRunnerID(c.Request.Context(), runnerID)
	commands := []map[string]interface{}{}
	for _, ws := range workspaces {
		if ws.DesiredState != ws.ActualState {
			// Generate command based on desired state
			cmd := map[string]interface{}{
				"command_type": getCommandType(ws.DesiredState),
				"workspace_id": ws.ID,
			}

			// If starting, include full config
			if ws.DesiredState == "running" {
				cmd["source_config"] = json.RawMessage(ws.SourceConfig)
				cmd["adapter_type"] = ws.AdapterType
				cmd["runtime_config"] = json.RawMessage(ws.RuntimeConfig)
				cmd["environment"] = map[string]string{
					"GITHUB_TOKEN":             "ghu_...", // TODO: fetch from account
					"QUICKSPACES_WORKSPACE_ID": ws.ID,
				}
			}

			commands = append(commands, cmd)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"acknowledged":          true,
		"next_heartbeat_due_at": time.Now().Add(30 * time.Second).Format(time.RFC3339),
		"commands":              commands,
	})
}

// Helper function to convert workspace to response
func workspaceResponse(ws *database.Workspace) map[string]interface{} {
	sourceConfig := map[string]interface{}{}
	runtimeConfig := map[string]interface{}{}

	json.Unmarshal(ws.SourceConfig, &sourceConfig)
	json.Unmarshal(ws.RuntimeConfig, &runtimeConfig)

	resp := map[string]interface{}{
		"id":             ws.ID,
		"account_id":     ws.AccountID,
		"source_type":    ws.SourceType,
		"source_config":  sourceConfig,
		"adapter_type":   ws.AdapterType,
		"runtime_config": runtimeConfig,
		"desired_state":  ws.DesiredState,
		"actual_state":   ws.ActualState,
		"runner_id":      ws.RunnerID,
		"connection_url": ws.ConnectionURL,
		"created_at":     ws.CreatedAt.Format(time.RFC3339),
		"updated_at":     ws.UpdatedAt.Format(time.RFC3339),
	}

	return resp
}

// Helper function to get command type from desired state
func getCommandType(desiredState string) string {
	switch desiredState {
	case "running":
		return "start"
	case "paused":
		return "pause"
	case "stopped":
		return "stop"
	default:
		return "noop"
	}
}

// Hash helper (simple for now; use bcrypt in production)
func hash(s string) string {
	// TODO: use proper hashing (bcrypt)
	return s
}
