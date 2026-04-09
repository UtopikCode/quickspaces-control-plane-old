package api

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/UtopikCode/quickspaces-control-plane/internal/account"
	"github.com/UtopikCode/quickspaces-control-plane/internal/auth"
	"github.com/UtopikCode/quickspaces-control-plane/internal/principal"
)

// handleCreatePrincipal godoc
// @Summary Create service principal
// @Description Create a new service principal (non-human identity) for CI/CD automation
// @Tags Service Principals
// @Accept json
// @Produce json
// @Param org_id path string true "Organization ID"
// @Param body body principal.CreateRequest true "Principal creation request"
// @Success 201 {object} principal.ServicePrincipal "Created principal"
// @Failure 400 {object} ErrorResponse "Bad request"
// @Failure 401 {object} ErrorResponse "Unauthorized"
// @Failure 403 {object} ErrorResponse "Forbidden"
// @Failure 404 {object} ErrorResponse "Not found"
// @Failure 500 {object} ErrorResponse "Internal error"
// @Router /api/v1/organizations/{org_id}/principals [post]
func (h *Handler) handleCreatePrincipal(w http.ResponseWriter, r *http.Request) {
	orgID := r.PathValue("org_id")
	userID := r.Header.Get("X-User-ID")

	if orgID == "" || userID == "" {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error: "invalid_request",
			Code:  http.StatusBadRequest,
		})
		return
	}

	// Parse request
	var req principal.CreateRequest
	r.Body = http.MaxBytesReader(w, r.Body, 5<<20)
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_request",
			Code:    http.StatusBadRequest,
			Message: err.Error(),
		})
		return
	}

	// Validate
	if err := req.Validate(); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_request",
			Code:    http.StatusBadRequest,
			Message: err.Error(),
		})
		return
	}

	// Check org exists
	var orgExists bool
	err := h.db.QueryRow(`SELECT EXISTS(SELECT 1 FROM organizations WHERE org_id = $1)`, orgID).Scan(&orgExists)
	if err != nil || !orgExists {
		writeJSON(w, http.StatusNotFound, ErrorResponse{
			Error: "not_found",
			Code:  http.StatusNotFound,
		})
		return
	}

	// Check RBAC: Admin or Owner
	var memberRole string
	err = h.db.QueryRow(`
		SELECT role FROM organization_members
		WHERE org_id = $1 AND user_id = $2
	`, orgID, userID).Scan(&memberRole)
	if err == sql.ErrNoRows {
		writeJSON(w, http.StatusForbidden, ErrorResponse{
			Error: "forbidden",
			Code:  http.StatusForbidden,
		})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error: "db_error",
			Code:  http.StatusInternalServerError,
		})
		return
	}

	if memberRole != string(account.RoleOwner) && memberRole != string(account.RoleAdmin) {
		writeJSON(w, http.StatusForbidden, ErrorResponse{
			Error: "forbidden",
			Code:  http.StatusForbidden,
		})
		return
	}

	// Generate principal ID
	idGen := auth.NewTokenGenerator()
	principalID, err := idGen.Generate(12)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error: "internal_error",
			Code:  http.StatusInternalServerError,
		})
		return
	}
	principalID = "prin_" + principalID

	// Create principal
	p := principal.NewServicePrincipal(principalID, orgID, &req)

	// Insert into database
	now := time.Now().UTC()
	scopesJSON, _ := json.Marshal(p.Scopes)

	query := `
		INSERT INTO service_principals (
			principal_id, org_id, name, description, status, scopes, expires_at, 
			created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9
		)
	`
	_, err = h.db.Exec(query,
		principalID, orgID, req.Name, req.Description,
		principal.StatusActive, scopesJSON, p.ExpiresAt, now, now,
	)
	if err != nil {
		log.Printf("failed to create principal: %v", err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error: "db_error",
			Code:  http.StatusInternalServerError,
		})
		return
	}

	p.CreatedAt = now
	p.Links = map[string]string{
		"self":   "/v1/organizations/" + orgID + "/principals/" + principalID,
		"tokens": "/v1/organizations/" + orgID + "/principals/" + principalID + "/tokens",
	}

	writeJSON(w, http.StatusCreated, p)
}

// handleListPrincipals godoc
// @Summary List service principals
// @Description List all service principals in an organization
// @Tags Service Principals
// @Produce json
// @Param org_id path string true "Organization ID"
// @Success 200 {array} principal.ServicePrincipal
// @Failure 401 {object} ErrorResponse "Unauthorized"
// @Failure 403 {object} ErrorResponse "Forbidden"
// @Failure 500 {object} ErrorResponse "Internal error"
// @Router /api/v1/organizations/{org_id}/principals [get]
func (h *Handler) handleListPrincipals(w http.ResponseWriter, r *http.Request) {
	orgID := r.PathValue("org_id")
	userID := r.Header.Get("X-User-ID")

	if orgID == "" || userID == "" {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error: "invalid_request",
			Code:  http.StatusBadRequest,
		})
		return
	}

	// Check org exists and user is member
	var exists bool
	err := h.db.QueryRow(`SELECT EXISTS(SELECT 1 FROM organization_members WHERE org_id = $1 AND user_id = $2)`, orgID, userID).Scan(&exists)
	if err != nil || !exists {
		writeJSON(w, http.StatusForbidden, ErrorResponse{
			Error: "forbidden",
			Code:  http.StatusForbidden,
		})
		return
	}

	// List principals
	query := `
		SELECT principal_id, org_id, name, description, status, scopes, expires_at, 
		       created_at, updated_at
		FROM service_principals
		WHERE org_id = $1 AND status = 'active'
		ORDER BY created_at DESC
	`

	rows, err := h.db.Query(query, orgID)
	if err != nil {
		log.Printf("failed to list principals: %v", err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error: "db_error",
			Code:  http.StatusInternalServerError,
		})
		return
	}
	defer rows.Close()

	principals := []principal.ServicePrincipal{}
	for rows.Next() {
		var p principal.ServicePrincipal
		var scopesJSON []byte

		if err := rows.Scan(
			&p.PrincipalID, &p.OrgID, &p.Name, &p.Description, &p.Status,
			&scopesJSON, &p.ExpiresAt, &p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			log.Printf("failed to scan principal: %v", err)
			writeJSON(w, http.StatusInternalServerError, ErrorResponse{
				Error: "db_error",
				Code:  http.StatusInternalServerError,
			})
			return
		}

		// Unmarshal scopes
		if err := json.Unmarshal(scopesJSON, &p.Scopes); err != nil {
			log.Printf("failed to unmarshal scopes: %v", err)
		}

		p.Links = map[string]string{
			"self": "/v1/organizations/" + orgID + "/principals/" + p.PrincipalID,
		}

		principals = append(principals, p)
	}

	if err = rows.Err(); err != nil {
		log.Printf("query error: %v", err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error: "db_error",
			Code:  http.StatusInternalServerError,
		})
		return
	}

	writeJSON(w, http.StatusOK, principals)
}

// handleGetPrincipal godoc
// @Summary Get service principal
// @Description Get details of a specific service principal
// @Tags Service Principals
// @Produce json
// @Param org_id path string true "Organization ID"
// @Param principal_id path string true "Principal ID"
// @Success 200 {object} principal.ServicePrincipal
// @Failure 401 {object} ErrorResponse "Unauthorized"
// @Failure 403 {object} ErrorResponse "Forbidden"
// @Failure 404 {object} ErrorResponse "Not found"
// @Failure 500 {object} ErrorResponse "Internal error"
// @Router /api/v1/organizations/{org_id}/principals/{principal_id} [get]
func (h *Handler) handleGetPrincipal(w http.ResponseWriter, r *http.Request) {
	orgID := r.PathValue("org_id")
	principalID := r.PathValue("principal_id")
	userID := r.Header.Get("X-User-ID")

	if orgID == "" || principalID == "" || userID == "" {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error: "invalid_request",
			Code:  http.StatusBadRequest,
		})
		return
	}

	// Check org exists and user is member
	var exists bool
	err := h.db.QueryRow(`SELECT EXISTS(SELECT 1 FROM organization_members WHERE org_id = $1 AND user_id = $2)`, orgID, userID).Scan(&exists)
	if err != nil || !exists {
		writeJSON(w, http.StatusForbidden, ErrorResponse{
			Error: "forbidden",
			Code:  http.StatusForbidden,
		})
		return
	}

	// Fetch principal
	query := `
		SELECT principal_id, org_id, name, description, status, scopes, expires_at, 
		       created_at, updated_at
		FROM service_principals
		WHERE principal_id = $1 AND org_id = $2
	`

	var p principal.ServicePrincipal
	var scopesJSON []byte
	if err := h.db.QueryRow(query, principalID, orgID).Scan(
		&p.PrincipalID, &p.OrgID, &p.Name, &p.Description, &p.Status,
		&scopesJSON, &p.ExpiresAt, &p.CreatedAt, &p.UpdatedAt,
	); err != nil {
		if err == sql.ErrNoRows {
			writeJSON(w, http.StatusNotFound, ErrorResponse{
				Error: "not_found",
				Code:  http.StatusNotFound,
			})
		} else {
			log.Printf("failed to get principal: %v", err)
			writeJSON(w, http.StatusInternalServerError, ErrorResponse{
				Error: "db_error",
				Code:  http.StatusInternalServerError,
			})
		}
		return
	}

	// Unmarshal scopes
	if err := json.Unmarshal(scopesJSON, &p.Scopes); err != nil {
		log.Printf("failed to unmarshal scopes: %v", err)
	}

	p.Links = map[string]string{
		"self":   "/v1/organizations/" + orgID + "/principals/" + principalID,
		"tokens": "/v1/organizations/" + orgID + "/principals/" + principalID + "/tokens",
	}

	writeJSON(w, http.StatusOK, p)
}

// handleUpdatePrincipal godoc
// @Summary Update service principal
// @Description Update name, description, or scopes of a service principal
// @Tags Service Principals
// @Accept json
// @Produce json
// @Param org_id path string true "Organization ID"
// @Param principal_id path string true "Principal ID"
// @Param body body principal.UpdateRequest true "Principal update request"
// @Success 200 {object} principal.ServicePrincipal "Updated principal"
// @Failure 400 {object} ErrorResponse "Bad request"
// @Failure 401 {object} ErrorResponse "Unauthorized"
// @Failure 403 {object} ErrorResponse "Forbidden"
// @Failure 404 {object} ErrorResponse "Not found"
// @Failure 500 {object} ErrorResponse "Internal error"
// @Router /api/v1/organizations/{org_id}/principals/{principal_id} [patch]
func (h *Handler) handleUpdatePrincipal(w http.ResponseWriter, r *http.Request) {
	orgID := r.PathValue("org_id")
	principalID := r.PathValue("principal_id")
	userID := r.Header.Get("X-User-ID")

	if orgID == "" || principalID == "" || userID == "" {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error: "invalid_request",
			Code:  http.StatusBadRequest,
		})
		return
	}

	// Check RBAC
	var memberRole string
	err := h.db.QueryRow(`
		SELECT role FROM organization_members
		WHERE org_id = $1 AND user_id = $2
	`, orgID, userID).Scan(&memberRole)
	if err == sql.ErrNoRows {
		writeJSON(w, http.StatusForbidden, ErrorResponse{
			Error: "forbidden",
			Code:  http.StatusForbidden,
		})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error: "db_error",
			Code:  http.StatusInternalServerError,
		})
		return
	}

	if memberRole != string(account.RoleOwner) && memberRole != string(account.RoleAdmin) {
		writeJSON(w, http.StatusForbidden, ErrorResponse{
			Error: "forbidden",
			Code:  http.StatusForbidden,
		})
		return
	}

	// Parse request
	var req principal.UpdateRequest
	r.Body = http.MaxBytesReader(w, r.Body, 5<<20)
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

	// Fetch existing principal
	query := `
		SELECT principal_id, org_id, name, description, status, scopes, expires_at, 
		       created_at, updated_at
		FROM service_principals
		WHERE principal_id = $1 AND org_id = $2
	`

	var p principal.ServicePrincipal
	var scopesJSON []byte
	if err := h.db.QueryRow(query, principalID, orgID).Scan(
		&p.PrincipalID, &p.OrgID, &p.Name, &p.Description, &p.Status,
		&scopesJSON, &p.ExpiresAt, &p.CreatedAt, &p.UpdatedAt,
	); err != nil {
		if err == sql.ErrNoRows {
			writeJSON(w, http.StatusNotFound, ErrorResponse{
				Error: "not_found",
				Code:  http.StatusNotFound,
			})
		} else {
			log.Printf("failed to get principal: %v", err)
			writeJSON(w, http.StatusInternalServerError, ErrorResponse{
				Error: "db_error",
				Code:  http.StatusInternalServerError,
			})
		}
		return
	}

	// Unmarshal existing scopes
	if err := json.Unmarshal(scopesJSON, &p.Scopes); err != nil {
		log.Printf("failed to unmarshal scopes: %v", err)
	}

	// Apply updates
	if req.Name != "" {
		p.Name = req.Name
	}
	if req.Description != "" {
		p.Description = req.Description
	}
	if len(req.Scopes) > 0 {
		p.Scopes = req.Scopes
	}

	// Update in database
	newScopesJSON, _ := json.Marshal(p.Scopes)
	now := time.Now().UTC()

	updateQuery := `
		UPDATE service_principals
		SET name = $1, description = $2, scopes = $3, updated_at = $4
		WHERE principal_id = $5 AND org_id = $6
	`

	_, err = h.db.Exec(updateQuery,
		p.Name, p.Description, newScopesJSON, now, principalID, orgID,
	)
	if err != nil {
		log.Printf("failed to update principal: %v", err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error: "db_error",
			Code:  http.StatusInternalServerError,
		})
		return
	}

	p.UpdatedAt = now
	p.Links = map[string]string{
		"self": "/v1/organizations/" + orgID + "/principals/" + principalID,
	}

	writeJSON(w, http.StatusOK, p)
}

// handleDeletePrincipal godoc
// @Summary Delete service principal
// @Description Revoke a service principal (soft delete)
// @Tags Service Principals
// @Param org_id path string true "Organization ID"
// @Param principal_id path string true "Principal ID"
// @Success 204 "Principal revoked"
// @Failure 401 {object} ErrorResponse "Unauthorized"
// @Failure 403 {object} ErrorResponse "Forbidden"
// @Failure 404 {object} ErrorResponse "Not found"
// @Failure 500 {object} ErrorResponse "Internal error"
// @Router /api/v1/organizations/{org_id}/principals/{principal_id} [delete]
func (h *Handler) handleDeletePrincipal(w http.ResponseWriter, r *http.Request) {
	orgID := r.PathValue("org_id")
	principalID := r.PathValue("principal_id")
	userID := r.Header.Get("X-User-ID")

	if orgID == "" || principalID == "" || userID == "" {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error: "invalid_request",
			Code:  http.StatusBadRequest,
		})
		return
	}

	// Check RBAC
	var memberRole string
	err := h.db.QueryRow(`
		SELECT role FROM organization_members
		WHERE org_id = $1 AND user_id = $2
	`, orgID, userID).Scan(&memberRole)
	if err == sql.ErrNoRows {
		writeJSON(w, http.StatusForbidden, ErrorResponse{
			Error: "forbidden",
			Code:  http.StatusForbidden,
		})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error: "db_error",
			Code:  http.StatusInternalServerError,
		})
		return
	}

	if memberRole != string(account.RoleOwner) && memberRole != string(account.RoleAdmin) {
		writeJSON(w, http.StatusForbidden, ErrorResponse{
			Error: "forbidden",
			Code:  http.StatusForbidden,
		})
		return
	}

	// Update status to revoked
	query := `
		UPDATE service_principals
		SET status = 'revoked', updated_at = $1
		WHERE principal_id = $2 AND org_id = $3
	`

	result, err := h.db.Exec(query, time.Now().UTC(), principalID, orgID)
	if err != nil {
		log.Printf("failed to revoke principal: %v", err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error: "db_error",
			Code:  http.StatusInternalServerError,
		})
		return
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		writeJSON(w, http.StatusNotFound, ErrorResponse{
			Error: "not_found",
			Code:  http.StatusNotFound,
		})
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// handleCreateToken godoc
// @Summary Create principal token
// @Description Generate a new API token for a service principal
// @Tags Principal Tokens
// @Produce json
// @Param org_id path string true "Organization ID"
// @Param principal_id path string true "Principal ID"
// @Success 201 {object} principal.TokenResponse "Token created (shown only at creation)"
// @Failure 401 {object} ErrorResponse "Unauthorized"
// @Failure 403 {object} ErrorResponse "Forbidden"
// @Failure 404 {object} ErrorResponse "Not found"
// @Failure 500 {object} ErrorResponse "Internal error"
// @Router /api/v1/organizations/{org_id}/principals/{principal_id}/tokens [post]
func (h *Handler) handleCreateToken(w http.ResponseWriter, r *http.Request) {
	orgID := r.PathValue("org_id")
	principalID := r.PathValue("principal_id")
	userID := r.Header.Get("X-User-ID")

	if orgID == "" || principalID == "" || userID == "" {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error: "invalid_request",
			Code:  http.StatusBadRequest,
		})
		return
	}

	// Check RBAC
	var memberRole string
	err := h.db.QueryRow(`
		SELECT role FROM organization_members
		WHERE org_id = $1 AND user_id = $2
	`, orgID, userID).Scan(&memberRole)
	if err == sql.ErrNoRows {
		writeJSON(w, http.StatusForbidden, ErrorResponse{
			Error: "forbidden",
			Code:  http.StatusForbidden,
		})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error: "db_error",
			Code:  http.StatusInternalServerError,
		})
		return
	}

	if memberRole != string(account.RoleOwner) && memberRole != string(account.RoleAdmin) {
		writeJSON(w, http.StatusForbidden, ErrorResponse{
			Error: "forbidden",
			Code:  http.StatusForbidden,
		})
		return
	}

	// Check principal exists
	query := `SELECT expires_at FROM service_principals WHERE principal_id = $1 AND org_id = $2`
	var expiresAt *time.Time
	if err := h.db.QueryRow(query, principalID, orgID).Scan(&expiresAt); err != nil {
		if err == sql.ErrNoRows {
			writeJSON(w, http.StatusNotFound, ErrorResponse{
				Error: "not_found",
				Code:  http.StatusNotFound,
			})
		} else {
			log.Printf("failed to get principal: %v", err)
			writeJSON(w, http.StatusInternalServerError, ErrorResponse{
				Error: "db_error",
				Code:  http.StatusInternalServerError,
			})
		}
		return
	}

	// Generate token
	plainToken, hash, err := principal.GenerateToken(principalID)
	if err != nil {
		log.Printf("failed to generate token: %v", err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error: "internal_error",
			Code:  http.StatusInternalServerError,
		})
		return
	}

	// Determine token expiry (same as principal or 30 days from now)
	tokenExpiry := time.Now().UTC().AddDate(0, 0, 30)
	if expiresAt != nil && expiresAt.Before(tokenExpiry) {
		tokenExpiry = *expiresAt
	}

	// Store token in database
	idGen := auth.NewTokenGenerator()
	tokenID, _ := idGen.Generate(16)
	tokenID = "tok_" + tokenID

	insertQuery := `
		INSERT INTO principal_tokens (token_id, principal_id, hash, created_at, expires_at)
		VALUES ($1, $2, $3, $4, $5)
	`

	_, err = h.db.Exec(insertQuery, tokenID, principalID, hash, time.Now().UTC(), tokenExpiry)
	if err != nil {
		log.Printf("failed to store token: %v", err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error: "db_error",
			Code:  http.StatusInternalServerError,
		})
		return
	}

	// Return response (token is shown only once)
	resp := principal.CreateTokenResponse(principalID, orgID, plainToken, tokenExpiry)
	writeJSON(w, http.StatusCreated, resp)
}

// handleListTokens godoc
// @Summary List principal tokens
// @Description List token metadata (not secrets) for a service principal
// @Tags Principal Tokens
// @Produce json
// @Param org_id path string true "Organization ID"
// @Param principal_id path string true "Principal ID"
// @Success 200 {array} object "Token metadata"
// @Failure 401 {object} ErrorResponse "Unauthorized"
// @Failure 403 {object} ErrorResponse "Forbidden"
// @Failure 500 {object} ErrorResponse "Internal error"
// @Router /api/v1/organizations/{org_id}/principals/{principal_id}/tokens [get]
func (h *Handler) handleListTokens(w http.ResponseWriter, r *http.Request) {
	orgID := r.PathValue("org_id")
	principalID := r.PathValue("principal_id")
	userID := r.Header.Get("X-User-ID")

	if orgID == "" || principalID == "" || userID == "" {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error: "invalid_request",
			Code:  http.StatusBadRequest,
		})
		return
	}

	// Check membership
	var exists bool
	err := h.db.QueryRow(`SELECT EXISTS(SELECT 1 FROM organization_members WHERE org_id = $1 AND user_id = $2)`, orgID, userID).Scan(&exists)
	if err != nil || !exists {
		writeJSON(w, http.StatusForbidden, ErrorResponse{
			Error: "forbidden",
			Code:  http.StatusForbidden,
		})
		return
	}

	// List tokens (excluding hash and revoked tokens)
	query := `
		SELECT token_id, created_at, expires_at, revoked_at, last_used_at
		FROM principal_tokens
		WHERE principal_id = $1 AND revoked_at IS NULL
		ORDER BY created_at DESC
	`

	rows, err := h.db.Query(query, principalID)
	if err != nil {
		log.Printf("failed to list tokens: %v", err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error: "db_error",
			Code:  http.StatusInternalServerError,
		})
		return
	}
	defer rows.Close()

	type TokenMeta struct {
		TokenID    string     `json:"token_id"`
		Prefix     string     `json:"prefix"`
		CreatedAt  time.Time  `json:"created_at"`
		ExpiresAt  time.Time  `json:"expires_at"`
		LastUsedAt *time.Time `json:"last_used_at,omitempty"`
	}

	tokens := []TokenMeta{}
	for rows.Next() {
		var tokenID string
		var createdAt, expiresAt time.Time
		var revokedAt, lastUsedAt *time.Time

		if err := rows.Scan(&tokenID, &createdAt, &expiresAt, &revokedAt, &lastUsedAt); err != nil {
			log.Printf("failed to scan token: %v", err)
			writeJSON(w, http.StatusInternalServerError, ErrorResponse{
				Error: "db_error",
				Code:  http.StatusInternalServerError,
			})
			return
		}

		tokens = append(tokens, TokenMeta{
			TokenID:    tokenID,
			Prefix:     tokenID[:min(8, len(tokenID))], // Show first 8 chars for identification
			CreatedAt:  createdAt,
			ExpiresAt:  expiresAt,
			LastUsedAt: lastUsedAt,
		})
	}

	writeJSON(w, http.StatusOK, tokens)
}

// handleRevokeToken godoc
// @Summary Revoke principal token
// @Description Revoke a specific API token
// @Tags Principal Tokens
// @Param org_id path string true "Organization ID"
// @Param principal_id path string true "Principal ID"
// @Param token_id path string true "Token ID"
// @Success 204 "Token revoked"
// @Failure 401 {object} ErrorResponse "Unauthorized"
// @Failure 403 {object} ErrorResponse "Forbidden"
// @Failure 404 {object} ErrorResponse "Not found"
// @Failure 500 {object} ErrorResponse "Internal error"
// @Router /api/v1/organizations/{org_id}/principals/{principal_id}/tokens/{token_id} [delete]
func (h *Handler) handleRevokeToken(w http.ResponseWriter, r *http.Request) {
	orgID := r.PathValue("org_id")
	principalID := r.PathValue("principal_id")
	tokenID := r.PathValue("token_id")
	userID := r.Header.Get("X-User-ID")

	if orgID == "" || principalID == "" || tokenID == "" || userID == "" {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error: "invalid_request",
			Code:  http.StatusBadRequest,
		})
		return
	}

	// Check RBAC
	var memberRole string
	err := h.db.QueryRow(`
		SELECT role FROM organization_members
		WHERE org_id = $1 AND user_id = $2
	`, orgID, userID).Scan(&memberRole)
	if err == sql.ErrNoRows {
		writeJSON(w, http.StatusForbidden, ErrorResponse{
			Error: "forbidden",
			Code:  http.StatusForbidden,
		})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error: "db_error",
			Code:  http.StatusInternalServerError,
		})
		return
	}

	if memberRole != string(account.RoleOwner) && memberRole != string(account.RoleAdmin) {
		writeJSON(w, http.StatusForbidden, ErrorResponse{
			Error: "forbidden",
			Code:  http.StatusForbidden,
		})
		return
	}

	// Verify principal belongs to org
	checkQuery := `SELECT principal_id FROM service_principals WHERE principal_id = $1 AND org_id = $2`
	var pid string
	if err := h.db.QueryRow(checkQuery, principalID, orgID).Scan(&pid); err != nil {
		writeJSON(w, http.StatusNotFound, ErrorResponse{
			Error: "not_found",
			Code:  http.StatusNotFound,
		})
		return
	}

	// Revoke token
	query := `
		UPDATE principal_tokens
		SET revoked_at = $1
		WHERE token_id = $2 AND principal_id = $3
	`

	result, err := h.db.Exec(query, time.Now().UTC(), tokenID, principalID)
	if err != nil {
		log.Printf("failed to revoke token: %v", err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error: "db_error",
			Code:  http.StatusInternalServerError,
		})
		return
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		writeJSON(w, http.StatusNotFound, ErrorResponse{
			Error: "not_found",
			Code:  http.StatusNotFound,
		})
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// min is a helper function.
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
