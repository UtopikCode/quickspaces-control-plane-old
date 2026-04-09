package api

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/UtopikCode/quickspaces-control-plane/internal/account"
	"github.com/UtopikCode/quickspaces-control-plane/internal/auth"
	"github.com/UtopikCode/quickspaces-control-plane/internal/provider"
)

// join is a helper function to join strings with a separator.
func join(strs []string, sep string) string {
	return strings.Join(strs, sep)
}

// handleCreateProvider godoc
// @Summary Attach provider to organization
// @Description Attach a cloud provider to an organization
// @Tags Providers
// @Accept json
// @Produce json
// @Param org_id path string true "Organization ID"
// @Param body body provider.CreateRequest true "Provider creation request"
// @Success 201 {object} provider.Provider "Created provider"
// @Failure 400 {object} ErrorResponse "Bad request"
// @Failure 404 {object} ErrorResponse "Not found"
// @Failure 409 {object} ErrorResponse "Conflict"
// @Failure 500 {object} ErrorResponse "Internal error"
// @Router /api/v1/organizations/{org_id}/providers [post]
func (h *Handler) handleCreateProvider(w http.ResponseWriter, r *http.Request) {
	orgID := r.PathValue("org_id")
	userID := r.Header.Get("X-User-ID")

	if orgID == "" || userID == "" {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error: "invalid_request",
			Code:  http.StatusBadRequest,
		})
		return
	}

	var req provider.CreateRequest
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

	// Verify organization exists
	var orgExists bool
	err := h.db.QueryRow(`SELECT EXISTS(SELECT 1 FROM organizations WHERE org_id = $1)`, orgID).Scan(&orgExists)
	if err != nil || !orgExists {
		writeJSON(w, http.StatusNotFound, ErrorResponse{
			Error: "not_found",
			Code:  http.StatusNotFound,
		})
		return
	}

	// Check authorization: user must be admin or owner in organization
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

	// Check RBAC: only admin and owner can attach providers
	if !account.CanPerformAction(account.OrganizationRole(memberRole), "provider:attach") {
		writeJSON(w, http.StatusForbidden, ErrorResponse{
			Error: "forbidden",
			Code:  http.StatusForbidden,
		})
		return
	}

	// Generate provider ID
	idGen := auth.NewTokenGenerator()
	provID, err := idGen.Generate(8)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error: "internal_error",
			Code:  http.StatusInternalServerError,
		})
		return
	}
	provID = "prov_" + provID

	now := time.Now().UTC()

	// Serialize credentials and other JSON fields
	credsJSON, _ := json.Marshal(req.Credentials)
	capsJSON, _ := json.Marshal(req.Capabilities)
	metadataJSON, _ := json.Marshal(req.Metadata)

	// Insert provider into database
	_, err = h.db.Exec(`
		INSERT INTO providers (
			provider_id, org_id, type, name, region, status, cost_tier,
			capabilities, credentials, metadata, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`,
		provID,
		orgID,
		req.Type,
		req.Name,
		req.Region,
		"active",
		req.CostTier,
		capsJSON,
		credsJSON,
		metadataJSON,
		now,
		now,
	)
	if err != nil {
		if err.Error() == "pq: duplicate key value violates unique constraint \"providers_org_id_name_key\"" {
			writeJSON(w, http.StatusConflict, ErrorResponse{
				Error:   "provider_exists",
				Code:    http.StatusConflict,
				Message: "Provider with name '" + req.Name + "' already exists in this organization",
			})
			return
		}
		log.Printf("failed to create provider: %v", err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error: "db_error",
			Code:  http.StatusInternalServerError,
		})
		return
	}

	// Create and return response (credentials not included)
	prov := provider.NewProvider(provID, orgID, &req)
	writeJSON(w, http.StatusCreated, prov)
}

// handleListProviders godoc
// @Summary List organization providers
// @Description List all providers attached to an organization
// @Tags Providers
// @Produce json
// @Param org_id path string true "Organization ID"
// @Success 200 {array} provider.Provider "Providers"
// @Failure 404 {object} ErrorResponse "Not found"
// @Failure 500 {object} ErrorResponse "Internal error"
// @Router /api/v1/organizations/{org_id}/providers [get]
func (h *Handler) handleListProviders(w http.ResponseWriter, r *http.Request) {
	orgID := r.PathValue("org_id")

	if orgID == "" {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error: "invalid_request",
			Code:  http.StatusBadRequest,
		})
		return
	}

	// Verify organization exists
	var exists bool
	err := h.db.QueryRow(`SELECT EXISTS(SELECT 1 FROM organizations WHERE org_id = $1)`, orgID).Scan(&exists)
	if err != nil || !exists {
		writeJSON(w, http.StatusNotFound, ErrorResponse{
			Error: "not_found",
			Code:  http.StatusNotFound,
		})
		return
	}

	rows, err := h.db.Query(`
		SELECT provider_id, type, name, region, status, cost_tier,
		       capabilities, metadata, created_at, updated_at
		FROM providers
		WHERE org_id = $1
		ORDER BY created_at DESC
	`, orgID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error: "db_error",
			Code:  http.StatusInternalServerError,
		})
		return
	}
	defer rows.Close()

	list := make([]provider.Provider, 0)
	for rows.Next() {
		var (
			provID, pType, name, status, costTier string
			region, capsJSON, metadataJSON        sql.NullString
			createdAt, updatedAt                  time.Time
		)

		if err := rows.Scan(&provID, &pType, &name, &region, &status, &costTier,
			&capsJSON, &metadataJSON, &createdAt, &updatedAt); err != nil {
			log.Printf("failed to scan provider: %v", err)
			continue
		}

		var capabilities []string
		if capsJSON.Valid && capsJSON.String != "" {
			if err := json.Unmarshal([]byte(capsJSON.String), &capabilities); err != nil {
				log.Printf("failed to unmarshal capabilities: %v", err)
			}
		}

		var metadata map[string]interface{}
		if metadataJSON.Valid && metadataJSON.String != "" {
			if err := json.Unmarshal([]byte(metadataJSON.String), &metadata); err != nil {
				log.Printf("failed to unmarshal metadata: %v", err)
			}
		}

		prov := provider.Provider{
			ProviderID:   provID,
			OrgID:        orgID,
			Type:         pType,
			Name:         name,
			Region:       region.String,
			Status:       status,
			CostTier:     costTier,
			Capabilities: capabilities,
			Metadata:     metadata,
			CreatedAt:    createdAt,
			UpdatedAt:    updatedAt,
			Links: map[string]string{
				"self": "/v1/organizations/" + orgID + "/providers/" + provID,
			},
		}

		list = append(list, prov)
	}

	writeJSON(w, http.StatusOK, list)
}

// handleGetProvider godoc
// @Summary Get provider details
// @Description Get a specific provider by ID
// @Tags Providers
// @Produce json
// @Param org_id path string true "Organization ID"
// @Param provider_id path string true "Provider ID"
// @Success 200 {object} provider.Provider "Provider"
// @Failure 404 {object} ErrorResponse "Not found"
// @Failure 500 {object} ErrorResponse "Internal error"
// @Router /api/v1/organizations/{org_id}/providers/{provider_id} [get]
func (h *Handler) handleGetProvider(w http.ResponseWriter, r *http.Request) {
	orgID := r.PathValue("org_id")
	provID := r.PathValue("provider_id")

	if orgID == "" || provID == "" {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error: "invalid_request",
			Code:  http.StatusBadRequest,
		})
		return
	}

	var (
		pType, name, status, costTier              string
		region, capsJSON, metadataJSON, healthJSON sql.NullString
		createdAt, updatedAt, lastHealthCheck      sql.NullTime
	)

	err := h.db.QueryRow(`
		SELECT type, name, region, status, cost_tier,
		       capabilities, metadata, health_data, last_health_check,
		       created_at, updated_at
		FROM providers
		WHERE org_id = $1 AND provider_id = $2
	`, orgID, provID).Scan(&pType, &name, &region, &status, &costTier,
		&capsJSON, &metadataJSON, &healthJSON, &lastHealthCheck,
		&createdAt, &updatedAt)

	if err == sql.ErrNoRows {
		writeJSON(w, http.StatusNotFound, ErrorResponse{
			Error: "not_found",
			Code:  http.StatusNotFound,
		})
		return
	}
	if err != nil {
		log.Printf("failed to get provider: %v", err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error: "db_error",
			Code:  http.StatusInternalServerError,
		})
		return
	}

	var capabilities []string
	if capsJSON.Valid && capsJSON.String != "" {
		if err := json.Unmarshal([]byte(capsJSON.String), &capabilities); err != nil {
			log.Printf("failed to unmarshal capabilities: %v", err)
		}
	}

	var metadata map[string]interface{}
	if metadataJSON.Valid && metadataJSON.String != "" {
		if err := json.Unmarshal([]byte(metadataJSON.String), &metadata); err != nil {
			log.Printf("failed to unmarshal metadata: %v", err)
		}
	}

	var health *provider.ProviderHealth
	if healthJSON.Valid && healthJSON.String != "" {
		health = &provider.ProviderHealth{}
		if err := json.Unmarshal([]byte(healthJSON.String), health); err != nil {
			log.Printf("failed to unmarshal health: %v", err)
		}
		if lastHealthCheck.Valid {
			health.LastCheck = lastHealthCheck.Time
		}
	}

	prov := provider.Provider{
		ProviderID:   provID,
		OrgID:        orgID,
		Type:         pType,
		Name:         name,
		Region:       region.String,
		Status:       status,
		CostTier:     costTier,
		Capabilities: capabilities,
		Metadata:     metadata,
		Health:       health,
		CreatedAt:    createdAt.Time,
		UpdatedAt:    updatedAt.Time,
		Links: map[string]string{
			"self": "/v1/organizations/" + orgID + "/providers/" + provID,
		},
	}

	writeJSON(w, http.StatusOK, prov)
}

// handleUpdateProvider godoc
// @Summary Update provider
// @Description Update provider configuration
// @Tags Providers
// @Accept json
// @Produce json
// @Param org_id path string true "Organization ID"
// @Param provider_id path string true "Provider ID"
// @Param body body provider.UpdateRequest true "Update request"
// @Success 200 {object} provider.Provider "Updated provider"
// @Failure 400 {object} ErrorResponse "Bad request"
// @Failure 404 {object} ErrorResponse "Not found"
// @Failure 500 {object} ErrorResponse "Internal error"
// @Router /api/v1/organizations/{org_id}/providers/{provider_id} [patch]
func (h *Handler) handleUpdateProvider(w http.ResponseWriter, r *http.Request) {
	orgID := r.PathValue("org_id")
	provID := r.PathValue("provider_id")
	userID := r.Header.Get("X-User-ID")

	if orgID == "" || provID == "" || userID == "" {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error: "invalid_request",
			Code:  http.StatusBadRequest,
		})
		return
	}

	// Check authorization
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

	if !account.CanPerformAction(account.OrganizationRole(memberRole), "provider:update") {
		writeJSON(w, http.StatusForbidden, ErrorResponse{
			Error: "forbidden",
			Code:  http.StatusForbidden,
		})
		return
	}

	var req provider.UpdateRequest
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

	now := time.Now().UTC()

	// Build dynamic UPDATE query
	updateFields := []interface{}{}
	var setClauses []string

	if req.Name != "" {
		setClauses = append(setClauses, "name = $"+fmt.Sprintf("%d", len(updateFields)+1))
		updateFields = append(updateFields, req.Name)
	}

	if req.CostTier != "" {
		setClauses = append(setClauses, "cost_tier = $"+fmt.Sprintf("%d", len(updateFields)+1))
		updateFields = append(updateFields, req.CostTier)
	}

	if len(req.Capabilities) > 0 {
		capsJSON, _ := json.Marshal(req.Capabilities)
		setClauses = append(setClauses, "capabilities = $"+fmt.Sprintf("%d", len(updateFields)+1))
		updateFields = append(updateFields, capsJSON)
	}

	if len(req.Metadata) > 0 {
		metadataJSON, _ := json.Marshal(req.Metadata)
		setClauses = append(setClauses, "metadata = $"+fmt.Sprintf("%d", len(updateFields)+1))
		updateFields = append(updateFields, metadataJSON)
	}

	setClauses = append(setClauses, "updated_at = $"+fmt.Sprintf("%d", len(updateFields)+1))
	updateFields = append(updateFields, now)

	updateFields = append(updateFields, orgID, provID)

	query := "UPDATE providers SET " + join(setClauses, ", ") +
		" WHERE org_id = $" + fmt.Sprintf("%d", len(updateFields)-1) +
		" AND provider_id = $" + fmt.Sprintf("%d", len(updateFields))

	_, err = h.db.Exec(query, updateFields...)
	if err != nil {
		log.Printf("failed to update provider: %v", err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error: "db_error",
			Code:  http.StatusInternalServerError,
		})
		return
	}

	// Fetch updated provider
	var (
		pType, name, status, costTier  string
		region, capsJSON, metadataJSON sql.NullString
		createdAt, updatedAt           time.Time
	)

	err = h.db.QueryRow(`
		SELECT type, name, region, status, cost_tier,
		       capabilities, metadata, created_at, updated_at
		FROM providers
		WHERE org_id = $1 AND provider_id = $2
	`, orgID, provID).Scan(&pType, &name, &region, &status, &costTier,
		&capsJSON, &metadataJSON, &createdAt, &updatedAt)

	if err != nil {
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error: "db_error",
			Code:  http.StatusInternalServerError,
		})
		return
	}

	var capabilities []string
	if capsJSON.Valid && capsJSON.String != "" {
		if err := json.Unmarshal([]byte(capsJSON.String), &capabilities); err != nil {
			log.Printf("failed to unmarshal capabilities: %v", err)
		}
	}

	var metadata map[string]interface{}
	if metadataJSON.Valid && metadataJSON.String != "" {
		if err := json.Unmarshal([]byte(metadataJSON.String), &metadata); err != nil {
			log.Printf("failed to unmarshal metadata: %v", err)
		}
	}

	prov := provider.Provider{
		ProviderID:   provID,
		OrgID:        orgID,
		Type:         pType,
		Name:         name,
		Region:       region.String,
		Status:       status,
		CostTier:     costTier,
		Capabilities: capabilities,
		Metadata:     metadata,
		CreatedAt:    createdAt,
		UpdatedAt:    updatedAt,
		Links: map[string]string{
			"self": "/v1/organizations/" + orgID + "/providers/" + provID,
		},
	}

	writeJSON(w, http.StatusOK, prov)
}

// handleDeleteProvider godoc
// @Summary Delete provider
// @Description Remove a provider from an organization
// @Tags Providers
// @Produce json
// @Param org_id path string true "Organization ID"
// @Param provider_id path string true "Provider ID"
// @Success 204 "Deleted"
// @Failure 404 {object} ErrorResponse "Not found"
// @Failure 500 {object} ErrorResponse "Internal error"
// @Router /api/v1/organizations/{org_id}/providers/{provider_id} [delete]
func (h *Handler) handleDeleteProvider(w http.ResponseWriter, r *http.Request) {
	orgID := r.PathValue("org_id")
	provID := r.PathValue("provider_id")
	userID := r.Header.Get("X-User-ID")

	if orgID == "" || provID == "" || userID == "" {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error: "invalid_request",
			Code:  http.StatusBadRequest,
		})
		return
	}

	// Check authorization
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

	if !account.CanPerformAction(account.OrganizationRole(memberRole), "provider:detach") {
		writeJSON(w, http.StatusForbidden, ErrorResponse{
			Error: "forbidden",
			Code:  http.StatusForbidden,
		})
		return
	}

	// Delete provider (cascade will handle any dependencies)
	result, err := h.db.Exec(`
		DELETE FROM providers
		WHERE org_id = $1 AND provider_id = $2
	`, orgID, provID)
	if err != nil {
		log.Printf("failed to delete provider: %v", err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error: "db_error",
			Code:  http.StatusInternalServerError,
		})
		return
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil || rowsAffected == 0 {
		writeJSON(w, http.StatusNotFound, ErrorResponse{
			Error: "not_found",
			Code:  http.StatusNotFound,
		})
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
