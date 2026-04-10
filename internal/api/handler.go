// Package api exposes the HTTP API for the Quickspaces control plane.
package api

import (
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

	// Health & status endpoints
	engine.GET("/api/v1/health", h.handleHealth)
	engine.GET("/api/v1/status", h.handleStatus)

	// Authentication endpoints
	engine.GET("/auth/github/login", h.handleGitHubLogin)
	engine.GET("/auth/github/callback", h.handleGitHubCallback)

	// Account endpoints (require auth)
	account := engine.Group("/api/v1/accounts")
	account.Use(h.authMiddleware())
	{
		account.GET("/self", h.GetCurrentAccount)
		account.PATCH("/self", h.UpdateCurrentAccount)
	}

	// Workspace endpoints (require auth)
	workspace := engine.Group("/api/v1/workspaces")
	workspace.Use(h.authMiddleware())
	{
		workspace.GET("", h.ListWorkspaces)
		workspace.POST("", h.CreateWorkspace)
		workspace.GET("/:id", h.GetWorkspace)
		workspace.PATCH("/:id", h.UpdateWorkspaceState)
		workspace.DELETE("/:id", h.DeleteWorkspace)
	}

	// Runner endpoints
	runners := engine.Group("/api/v1/runners")
	{
		runners.POST("/register", h.RegisterRunner)
		runners.GET("", h.ListRunners)
		runners.GET("/:id", h.GetRunner)
		runners.POST("/:id/heartbeat", h.RunnerHeartbeat)
	}

	return h
}

// ServeHTTP implements http.Handler.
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

// authMiddleware requires a valid GitHub token.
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

		// For v1, token is the account_id (set during GitHub OAuth callback)
		// Verify account exists
		acc, err := h.db.GetAccountByID(c.Request.Context(), token)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			c.Abort()
			return
		}

		// Set account_id in context
		c.Set("account_id", acc.AccountID)
		c.Set("token", token)
		c.Next()
	}
}

// handleHealth returns the health status.
// handleHealth checks the server health.
// @Summary Health check
// @Description Check if the server is healthy and database is accessible
// @Tags health
// @Produce json
// @Success 200 {object} map[string]interface{} "Server is healthy"
// @Failure 503 {object} map[string]interface{} "Server is unhealthy"
// @Router /api/v1/health [get]
func (h *Handler) handleHealth(c *gin.Context) {
	ctx := c.Request.Context()
	if err := h.db.Ping(ctx); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unhealthy", "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "healthy"})
}

// handleStatus returns the server status.
// @Summary Server status
// @Description Get server status, version, and debug information
// @Tags status
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Router /api/v1/status [get]
func (h *Handler) handleStatus(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"version": "0.1.0",
		"debug":   h.cfg.Debug,
	})
}

// handleGitHubLogin initiates GitHub OAuth login.
// @Summary GitHub login
// @Description Initiate GitHub OAuth login flow
// @Tags authentication
// @Produce json
// @Success 302 "Redirect to GitHub OAuth authorization"
// @Router /auth/github/login [get]
func (h *Handler) handleGitHubLogin(c *gin.Context) {
	// Generate CSRF state
	state := uuid.New().String()

	// Store state with expiry (5 minutes)
	h.stateMu.Lock()
	h.stateMap[state] = time.Now().Add(5 * time.Minute)
	h.stateMu.Unlock()

	// Redirect to GitHub OAuth
	authURL := h.github.AuthCodeURL(state)
	c.Redirect(http.StatusFound, authURL)
}

// handleGitHubCallback handles GitHub OAuth callback.
// @Summary GitHub OAuth callback
// @Description GitHub OAuth callback endpoint - handles the authorization code
// @Tags authentication
// @Produce json
// @Param code query string true "GitHub authorization code"
// @Param state query string true "CSRF state token"
// @Success 302 "Redirect with authorization token"
// @Failure 400 {object} map[string]interface{} "Missing code or state"
// @Failure 401 {object} map[string]interface{} "Invalid state or authorization failed"
// @Router /auth/github/callback [get]
func (h *Handler) handleGitHubCallback(c *gin.Context) {
	// Get authorization code and state
	code := c.Query("code")
	state := c.Query("state")

	if code == "" || state == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing code or state"})
		return
	}

	// Validate CSRF state
	h.stateMu.Lock()
	createdAt, exists := h.stateMap[state]
	delete(h.stateMap, state) // Consume state (one-time use)
	h.stateMu.Unlock()

	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid state"})
		return
	}

	if time.Now().After(createdAt) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "state expired"})
		return
	}

	// Exchange code for account
	accountID, err := h.github.Exchange(c.Request.Context(), code)
	if err != nil {
		h.logger.Errorf("failed to exchange code: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "authentication failed"})
		return
	}

	// Return token (in real impl, could write to cookie or session)
	c.JSON(http.StatusOK, gin.H{
		"account_id": accountID,
		"token":      accountID, // For v1, account_id doubles as auth token
	})
}
