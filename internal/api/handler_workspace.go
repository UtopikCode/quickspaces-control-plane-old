package api

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/UtopikCode/quickspaces-control-plane/internal/workspace"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// ListWorkspaces retrieves all workspaces for the authenticated account.
// @Summary List workspaces
// @Description Get all workspaces for the authenticated account
// @Tags workspaces
// @Produce json
// @Security Bearer
// @Success 200 {array} map[string]interface{}
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Router /api/v1/workspaces [get]
func (h *Handler) ListWorkspaces(c *gin.Context) {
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
		workspaces = []*workspace.Workspace{}
	}

	responses := make([]workspace.WorkspaceResponse, len(workspaces))
	for i, ws := range workspaces {
		responses[i] = ws.ToResponse()
	}

	c.JSON(http.StatusOK, responses)
}

// CreateWorkspace creates a new workspace for the authenticated account.
// @Summary Create workspace
// @Description Create a new workspace for the authenticated account
// @Tags workspaces
// @Accept json
// @Produce json
// @Security Bearer
// @Param body body map[string]interface{} true "Workspace creation data"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{} "Bad request"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Router /api/v1/workspaces [post]
func (h *Handler) CreateWorkspace(c *gin.Context) {
	accountID, ok := c.Get("account_id")
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req workspace.WorkspaceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Create workspace
	ws := &workspace.Workspace{
		WorkspaceID:   uuid.New().String(),
		AccountID:     accountID.(string),
		RepoURL:       req.RepoURL,
		Ref:           req.Ref,
		AdapterType:   req.AdapterType,
		AdapterConfig: req.AdapterConfig,
		DesiredState:  workspace.StateStopped,
		ActualState:   workspace.StateUnknown,
		WorkingDir:    req.WorkingDir,
		EnvVars:       req.EnvVars,
		Labels:        req.Labels,
		ResourceHints: req.ResourceHints,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	if err := h.db.CreateWorkspace(c.Request.Context(), ws); err != nil {
		h.logger.Errorf("failed to create workspace: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create workspace"})
		return
	}

	// Create initial instruction to create the workspace on the runner
	// (This will be handled once a runner is assigned via reconciliation loop)

	c.JSON(http.StatusCreated, ws.ToResponse())
}

// GetWorkspace retrieves a specific workspace.
// @Summary Get workspace
// @Description Retrieve a specific workspace by ID
// @Tags workspaces
// @Produce json
// @Security Bearer
// @Param id path string true "Workspace ID"
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 403 {object} map[string]interface{} "Forbidden"
// @Failure 404 {object} map[string]interface{} "Not found"
// @Router /api/v1/workspaces/{id} [get]
func (h *Handler) GetWorkspace(c *gin.Context) {
	accountID, ok := c.Get("account_id")
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	workspaceID := c.Param("id")

	ws, err := h.db.GetWorkspaceByID(c.Request.Context(), workspaceID)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "workspace not found"})
		return
	}
	if err != nil {
		h.logger.Errorf("failed to get workspace: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to retrieve workspace"})
		return
	}

	// Verify ownership
	if ws.AccountID != accountID.(string) {
		c.JSON(http.StatusForbidden, gin.H{"error": "access denied"})
		return
	}

	c.JSON(http.StatusOK, ws.ToResponse())
}

// UpdateWorkspaceState updates the desired state of a workspace.
// @Summary Update workspace state
// @Description Update the desired state of a workspace
// @Tags workspaces
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path string true "Workspace ID"
// @Param body body map[string]interface{} true "State update data"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{} "Bad request"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 403 {object} map[string]interface{} "Forbidden"
// @Failure 404 {object} map[string]interface{} "Not found"
// @Router /api/v1/workspaces/{id} [patch]
func (h *Handler) UpdateWorkspaceState(c *gin.Context) {
	accountID, ok := c.Get("account_id")
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	workspaceID := c.Param("id")

	var req workspace.UpdateStateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get workspace
	ws, err := h.db.GetWorkspaceByID(c.Request.Context(), workspaceID)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "workspace not found"})
		return
	}
	if err != nil {
		h.logger.Errorf("failed to get workspace: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to retrieve workspace"})
		return
	}

	// Verify ownership
	if ws.AccountID != accountID.(string) {
		c.JSON(http.StatusForbidden, gin.H{"error": "access denied"})
		return
	}

	// Update desired state
	ws.DesiredState = req.DesiredState
	ws.UpdatedAt = time.Now()

	if err := h.db.UpdateWorkspace(c.Request.Context(), ws); err != nil {
		h.logger.Errorf("failed to update workspace: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update workspace"})
		return
	}

	c.JSON(http.StatusOK, ws.ToResponse())
}

// DeleteWorkspace deletes a workspace.
// @Summary Delete workspace
// @Description Delete a workspace by ID
// @Tags workspaces
// @Produce json
// @Security Bearer
// @Param id path string true "Workspace ID"
// @Success 204 "No content"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 403 {object} map[string]interface{} "Forbidden"
// @Failure 404 {object} map[string]interface{} "Not found"
// @Router /api/v1/workspaces/{id} [delete]
func (h *Handler) DeleteWorkspace(c *gin.Context) {
	accountID, ok := c.Get("account_id")
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	workspaceID := c.Param("id")

	// Get workspace
	ws, err := h.db.GetWorkspaceByID(c.Request.Context(), workspaceID)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "workspace not found"})
		return
	}
	if err != nil {
		h.logger.Errorf("failed to get workspace: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to retrieve workspace"})
		return
	}

	// Verify ownership
	if ws.AccountID != accountID.(string) {
		c.JSON(http.StatusForbidden, gin.H{"error": "access denied"})
		return
	}

	// Soft delete: set state to deleted and mark for cleanup
	ws.DesiredState = workspace.StateDeleted
	ws.UpdatedAt = time.Now()

	if err := h.db.UpdateWorkspace(c.Request.Context(), ws); err != nil {
		h.logger.Errorf("failed to delete workspace: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete workspace"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "workspace marked for deletion"})
}
