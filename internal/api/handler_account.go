package api

import (
	"database/sql"
	"net/http"

	"github.com/UtopikCode/quickspaces-control-plane/internal/account"
	"github.com/gin-gonic/gin"
)

// GetCurrentAccount retrieves the authenticated account's profile.
// @Summary Get current account
// @Description Retrieve the authenticated account's profile information
// @Tags accounts
// @Produce json
// @Security Bearer
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 404 {object} map[string]interface{} "Account not found"
// @Router /api/v1/accounts/self [get]
func (h *Handler) GetCurrentAccount(c *gin.Context) {
	// Extract account_id from middleware (set by auth middleware)
	accountID, ok := c.Get("account_id")
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	acc, err := h.db.GetAccountByID(c.Request.Context(), accountID.(string))
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "account not found"})
		return
	}
	if err != nil {
		h.logger.Errorf("failed to get account: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to retrieve account"})
		return
	}

	c.JSON(http.StatusOK, acc.ToResponse())
}

// UpdateCurrentAccount updates the authenticated account's profile.
// @Summary Update current account
// @Description Update the authenticated account's profile information
// @Tags accounts
// @Accept json
// @Produce json
// @Security Bearer
// @Param body body map[string]interface{} true "Account update data"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{} "Bad request"
// @Failure 401 {object} map[string]interface{} "Unauthorized"
// @Failure 500 {object} map[string]interface{} "Internal error"
// @Router /api/v1/accounts/self [patch]
func (h *Handler) UpdateCurrentAccount(c *gin.Context) {
	// Extract account_id from middleware
	accountID, ok := c.Get("account_id")
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req account.AccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get current account
	acc, err := h.db.GetAccountByID(c.Request.Context(), accountID.(string))
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "account not found"})
		return
	}
	if err != nil {
		h.logger.Errorf("failed to get account: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to retrieve account"})
		return
	}

	// Update fields
	if req.Email != "" {
		acc.Email = req.Email
	}

	if err := h.db.UpdateAccount(c.Request.Context(), acc); err != nil {
		h.logger.Errorf("failed to update account: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update account"})
		return
	}

	c.JSON(http.StatusOK, acc.ToResponse())
}
