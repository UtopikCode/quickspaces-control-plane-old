package api

import (
	"database/sql"
	"net/http"

	"github.com/UtopikCode/quickspaces-control-plane/internal/account"
	"github.com/gin-gonic/gin"
)

// GetCurrentAccount retrieves the authenticated account's profile.
// GET /api/v1/accounts/self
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
// PATCH /api/v1/accounts/self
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
