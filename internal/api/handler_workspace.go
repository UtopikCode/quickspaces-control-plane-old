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
// GET /api/v1/workspaces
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
// POST /api/v1/workspaces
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
// GET /api/v1/workspaces/:id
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
// PATCH /api/v1/workspaces/:id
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
// DELETE /api/v1/workspaces/:id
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
