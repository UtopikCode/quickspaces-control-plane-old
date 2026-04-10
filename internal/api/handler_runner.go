package api

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/UtopikCode/quickspaces-control-plane/internal/runner"
	"github.com/UtopikCode/quickspaces-control-plane/internal/workspace"
	"github.com/gin-gonic/gin"
)

// RegisterRunner registers a new runner with the control plane.
// @Summary Register runner
// @Description Register a new runner or update an existing runner
// @Tags runners
// @Accept json
// @Produce json
// @Param body body map[string]interface{} true "Runner registration data"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{} "Bad request"
// @Router /api/v1/runners/register [post]
func (h *Handler) RegisterRunner(c *gin.Context) {
	var req runner.RunnerRegistrationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Check if runner already exists
	existing, _ := h.db.GetRunnerByID(c.Request.Context(), req.RunnerID)
	if existing != nil {
		// Update existing runner
		existing.Name = req.Name
		existing.OS = req.OS
		existing.Arch = req.Arch
		existing.PublicKey = req.PublicKey
		existing.Status = runner.StatusOnline
		existing.UpdatedAt = time.Now()

		if err := h.db.UpdateRunner(c.Request.Context(), existing); err != nil {
			h.logger.Errorf("failed to update runner: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update runner"})
			return
		}

		// Delete old capabilities and insert new ones
		if err := h.db.DeleteRunnerCapabilities(c.Request.Context(), req.RunnerID); err != nil {
			h.logger.Errorf("failed to delete runner capabilities: %v", err)
		}

		for _, cap := range req.Capabilities {
			capability := &runner.RunnerCapability{
				RunnerID:    req.RunnerID,
				AdapterType: cap.AdapterType,
				Version:     cap.Version,
				Metadata:    cap.Metadata,
			}
			if err := h.db.CreateRunnerCapability(c.Request.Context(), capability); err != nil {
				h.logger.Errorf("failed to create runner capability: %v", err)
			}
		}

		capabilities, _ := h.db.GetRunnerCapabilities(c.Request.Context(), req.RunnerID)
		c.JSON(http.StatusOK, existing.ToResponse(capabilities))
		return
	}

	// Create new runner
	r := &runner.Runner{
		RunnerID:     req.RunnerID,
		Name:         req.Name,
		Status:       runner.StatusOnline,
		OS:           req.OS,
		Arch:         req.Arch,
		PublicKey:    req.PublicKey,
		RegisteredAt: time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := h.db.CreateRunner(c.Request.Context(), r); err != nil {
		h.logger.Errorf("failed to create runner: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to register runner"})
		return
	}

	// Create capabilities
	for _, cap := range req.Capabilities {
		capability := &runner.RunnerCapability{
			RunnerID:    req.RunnerID,
			AdapterType: cap.AdapterType,
			Version:     cap.Version,
			Metadata:    cap.Metadata,
		}
		if err := h.db.CreateRunnerCapability(c.Request.Context(), capability); err != nil {
			h.logger.Errorf("failed to create runner capability: %v", err)
		}
	}

	capabilities, _ := h.db.GetRunnerCapabilities(c.Request.Context(), req.RunnerID)
	c.JSON(http.StatusCreated, r.ToResponse(capabilities))
}

// RunnerHeartbeat receives heartbeat updates from a runner and sends pending instructions.
// @Summary Runner heartbeat
// @Description Send a heartbeat update from a runner and receive pending instructions
// @Tags runners
// @Accept json
// @Produce json
// @Param id path string true "Runner ID"
// @Param body body map[string]interface{} true "Heartbeat data including status and capacity"
// @Success 200 {object} map[string]interface{} "Instructions to execute"
// @Failure 400 {object} map[string]interface{} "Bad request"
// @Failure 404 {object} map[string]interface{} "Runner not found"
// @Router /api/v1/runners/{id}/heartbeat [post]
func (h *Handler) RunnerHeartbeat(c *gin.Context) {
	runnerID := c.Param("id")

	var req runner.RunnerHeartbeatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get runner
	r, err := h.db.GetRunnerByID(c.Request.Context(), runnerID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "runner not found"})
		return
	}

	// Update runner heartbeat
	now := time.Now()
	r.LastHeartbeat = &now
	r.Status = runner.StatusOnline
	r.UpdatedAt = now

	if err := h.db.UpdateRunner(c.Request.Context(), r); err != nil {
		h.logger.Errorf("failed to update runner heartbeat: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to process heartbeat"})
		return
	}

	// Record heartbeat in audit log
	heartbeat := map[string]interface{}{
		"runner_id":           runnerID,
		"workspace_updates":   req.WorkspaceUpdates,
		"instruction_results": req.InstructionResults,
		"timestamp":           now,
	}

	heartbeatJSON, _ := json.Marshal(heartbeat)
	if err := h.db.CreateRunnerHeartbeat(c.Request.Context(), runnerID, heartbeatJSON); err != nil {
		h.logger.Warnf("failed to record heartbeat: %v", err)
	}

	// Process workspace updates
	for wsID, update := range req.WorkspaceUpdates {
		ws, err := h.db.GetWorkspaceByID(c.Request.Context(), wsID)
		if err != nil {
			continue
		}

		// Update actual state (cast string to WorkspaceState)
		ws.ActualState = workspace.WorkspaceState(update.ActualState)
		ws.UpdatedAt = now

		if err := h.db.UpdateWorkspace(c.Request.Context(), ws); err != nil {
			h.logger.Errorf("failed to update workspace state: %v", err)
		}
	}

	// Process instruction results
	for instrID, result := range req.InstructionResults {
		if err := h.db.UpdateInstructionStatus(
			c.Request.Context(),
			instrID,
			result.Status,
			result.ErrorMessage,
		); err != nil {
			h.logger.Errorf("failed to update instruction status: %v", err)
		}
	}

	// Fetch pending instructions for this runner
	instructions, err := h.db.GetPendingInstructionsForRunner(c.Request.Context(), runnerID)
	if err != nil {
		instructions = []*runner.Instruction{}
	}

	if instructions == nil {
		instructions = []*runner.Instruction{}
	}

	resp := runner.RunnerHeartbeatResponse{
		Instructions: make([]runner.Instruction, len(instructions)),
	}
	for i, instr := range instructions {
		resp.Instructions[i] = runner.Instruction{
			InstructionID: instr.InstructionID,
			WorkspaceID:   instr.WorkspaceID,
			Action:        instr.Action,
			Payload:       instr.Payload,
		}
	}

	c.JSON(http.StatusOK, resp)
}

// GetRunner retrieves runner details.
// @Summary Get runner
// @Description Retrieve runner details including capabilities
// @Tags runners
// @Produce json
// @Param id path string true "Runner ID"
// @Success 200 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{} "Runner not found"
// @Router /api/v1/runners/{id} [get]
func (h *Handler) GetRunner(c *gin.Context) {
	runnerID := c.Param("id")

	r, err := h.db.GetRunnerByID(c.Request.Context(), runnerID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "runner not found"})
		return
	}

	capabilities, err := h.db.GetRunnerCapabilities(c.Request.Context(), runnerID)
	if err != nil {
		capabilities = []runner.RunnerCapability{}
	}

	c.JSON(http.StatusOK, r.ToResponse(capabilities))
}

// ListRunners retrieves all runners.
// @Summary List runners
// @Description Get all registered runners
// @Tags runners
// @Produce json
// @Success 200 {array} map[string]interface{}
// @Failure 500 {object} map[string]interface{} "Internal error"
// @Router /api/v1/runners [get]
func (h *Handler) ListRunners(c *gin.Context) {
	runners, err := h.db.ListRunners(c.Request.Context())
	if err != nil {
		h.logger.Errorf("failed to list runners: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list runners"})
		return
	}

	if runners == nil {
		runners = []*runner.Runner{}
	}

	responses := make([]runner.RunnerResponse, len(runners))
	for i, r := range runners {
		capabilities, _ := h.db.GetRunnerCapabilities(c.Request.Context(), r.RunnerID)
		responses[i] = r.ToResponse(capabilities)
	}

	c.JSON(http.StatusOK, responses)
}
