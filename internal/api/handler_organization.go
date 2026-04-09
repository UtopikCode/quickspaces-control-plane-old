package api

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/UtopikCode/quickspaces-control-plane/internal/account"
	"github.com/UtopikCode/quickspaces-control-plane/internal/auth"
)

// handleCreateOrganization godoc
// @Summary Create organization
// @Description Create a new organization
// @Tags Organizations
// @Accept json
// @Produce json
// @Param body body account.CreateRequest true "Organization creation request"
// @Success 201 {object} account.Organization "Created organization"
// @Failure 400 {object} ErrorResponse "Bad request"
// @Failure 409 {object} ErrorResponse "Conflict (slug already exists)"
// @Failure 500 {object} ErrorResponse "Internal error"
// @Router /api/v1/organizations [post]
func (h *Handler) handleCreateOrganization(w http.ResponseWriter, r *http.Request) {
	var req account.CreateRequest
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

	// Get authenticated user (from context or token)
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		writeJSON(w, http.StatusUnauthorized, ErrorResponse{
			Error: "unauthorized",
			Code:  http.StatusUnauthorized,
		})
		return
	}

	// Generate organization ID
	idGen := auth.NewTokenGenerator()
	orgID, err := idGen.Generate(8)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error: "internal_error",
			Code:  http.StatusInternalServerError,
		})
		return
	}
	orgID = "org_" + orgID

	now := time.Now().UTC()

	// Serialize auth providers to JSON
	authProvidersJSON, err := json.Marshal(req.AuthProviders)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_request",
			Code:    http.StatusBadRequest,
			Message: "invalid auth_providers format",
		})
		return
	}

	// Insert organization into database
	_, err = h.db.Exec(`
		INSERT INTO organizations (
			org_id, name, slug, description, owner_id, status, billing_contact, auth_providers,
			created_by, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`,
		orgID,
		req.Name,
		req.Slug,
		req.Description,
		userID,
		"active",
		req.BillingContact,
		authProvidersJSON,
		userID,
		now,
		now,
	)
	if err != nil {
		// Check for unique constraint violation on slug
		if err.Error() == "pq: duplicate key value violates unique constraint \"organizations_slug_key\"" {
			writeJSON(w, http.StatusConflict, ErrorResponse{
				Error:   "organization_exists",
				Code:    http.StatusConflict,
				Message: "Organization with slug '" + req.Slug + "' already exists",
			})
			return
		}
		log.Printf("failed to create organization: %v", err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error:   "db_error",
			Code:    http.StatusInternalServerError,
			Message: err.Error(),
		})
		return
	}

	// Add creator as owner member
	_, err = h.db.Exec(`
		INSERT INTO organization_members (org_id, user_id, role, invited_at, joined_at)
		VALUES ($1, $2, $3, $4, $5)
	`,
		orgID,
		userID,
		"owner",
		now,
		now,
	)
	if err != nil {
		log.Printf("failed to add owner member: %v", err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error: "internal_error",
			Code:  http.StatusInternalServerError,
		})
		return
	}

	// Create and return response
	org := account.NewOrganization(orgID, userID, &req)
	writeJSON(w, http.StatusCreated, org)
}

// handleListOrganizations godoc
// @Summary List organizations
// @Description List all organizations where current user is a member
// @Tags Organizations
// @Produce json
// @Success 200 {array} account.Organization "Organizations"
// @Failure 500 {object} ErrorResponse "Internal error"
// @Router /api/v1/organizations [get]
func (h *Handler) handleListOrganizations(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		writeJSON(w, http.StatusUnauthorized, ErrorResponse{
			Error: "unauthorized",
			Code:  http.StatusUnauthorized,
		})
		return
	}

	rows, err := h.db.Query(`
		SELECT o.org_id, o.name, o.slug, o.description, o.owner_id, o.status,
		       o.billing_contact, o.auth_providers, o.created_by, o.created_at, o.updated_at
		FROM organizations o
		INNER JOIN organization_members om ON o.org_id = om.org_id
		WHERE om.user_id = $1
		ORDER BY o.created_at DESC
	`, userID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error: "db_error",
			Code:  http.StatusInternalServerError,
		})
		return
	}
	defer rows.Close()

	list := make([]account.Organization, 0)
	for rows.Next() {
		var (
			orgID, name, slug, ownerID, status, createdBy  string
			description, billingContact, authProvidersJSON sql.NullString
			createdAt, updatedAt                           time.Time
		)

		if err := rows.Scan(&orgID, &name, &slug, &description, &ownerID, &status,
			&billingContact, &authProvidersJSON, &createdBy, &createdAt, &updatedAt); err != nil {
			log.Printf("failed to scan organization: %v", err)
			continue
		}

		var authProviders []account.AuthProviderConfig
		if authProvidersJSON.Valid && authProvidersJSON.String != "" {
			if err := json.Unmarshal([]byte(authProvidersJSON.String), &authProviders); err != nil {
				log.Printf("failed to unmarshal auth_providers: %v", err)
			}
		}

		org := account.Organization{
			ID:             orgID,
			Name:           name,
			Slug:           slug,
			Description:    description.String,
			OwnerID:        ownerID,
			Status:         status,
			BillingContact: billingContact.String,
			CreatedBy:      createdBy,
			CreatedAt:      createdAt,
			UpdatedAt:      updatedAt,
			AuthProviders:  authProviders,
			Links: map[string]string{
				"self":       "/v1/organizations/" + orgID,
				"members":    "/v1/organizations/" + orgID + "/members",
				"providers":  "/v1/organizations/" + orgID + "/providers",
				"workspaces": "/v1/organizations/" + orgID + "/workspaces",
			},
		}

		list = append(list, org)
	}

	writeJSON(w, http.StatusOK, list)
}

// handleGetOrganization godoc
// @Summary Get organization
// @Description Get a specific organization by ID
// @Tags Organizations
// @Produce json
// @Param org_id path string true "Organization ID"
// @Success 200 {object} account.Organization "Organization"
// @Failure 404 {object} ErrorResponse "Not found"
// @Failure 500 {object} ErrorResponse "Internal error"
// @Router /api/v1/organizations/{org_id} [get]
func (h *Handler) handleGetOrganization(w http.ResponseWriter, r *http.Request) {
	orgID := r.PathValue("org_id")
	if orgID == "" {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error: "invalid_request",
			Code:  http.StatusBadRequest,
		})
		return
	}

	var (
		id, name, slug, ownerID, status, createdBy     string
		description, billingContact, authProvidersJSON sql.NullString
		createdAt, updatedAt                           time.Time
	)

	err := h.db.QueryRow(`
		SELECT org_id, name, slug, description, owner_id, status, billing_contact,
		       auth_providers, created_by, created_at, updated_at
		FROM organizations
		WHERE org_id = $1
	`, orgID).Scan(&id, &name, &slug, &description, &ownerID, &status,
		&billingContact, &authProvidersJSON, &createdBy, &createdAt, &updatedAt)

	if err == sql.ErrNoRows {
		writeJSON(w, http.StatusNotFound, ErrorResponse{
			Error: "not_found",
			Code:  http.StatusNotFound,
		})
		return
	}
	if err != nil {
		log.Printf("failed to get organization: %v", err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error: "db_error",
			Code:  http.StatusInternalServerError,
		})
		return
	}

	var authProviders []account.AuthProviderConfig
	if authProvidersJSON.Valid && authProvidersJSON.String != "" {
		if err := json.Unmarshal([]byte(authProvidersJSON.String), &authProviders); err != nil {
			log.Printf("failed to unmarshal auth_providers: %v", err)
		}
	}

	org := account.Organization{
		ID:             id,
		Name:           name,
		Slug:           slug,
		Description:    description.String,
		OwnerID:        ownerID,
		Status:         status,
		BillingContact: billingContact.String,
		CreatedBy:      createdBy,
		CreatedAt:      createdAt,
		UpdatedAt:      updatedAt,
		AuthProviders:  authProviders,
		Links: map[string]string{
			"self":       "/v1/organizations/" + id,
			"members":    "/v1/organizations/" + id + "/members",
			"providers":  "/v1/organizations/" + id + "/providers",
			"workspaces": "/v1/organizations/" + id + "/workspaces",
		},
	}

	writeJSON(w, http.StatusOK, org)
}

// handleUpdateOrganization godoc
// @Summary Update organization
// @Description Update organization details
// @Tags Organizations
// @Accept json
// @Produce json
// @Param org_id path string true "Organization ID"
// @Param body body account.UpdateRequest true "Update request"
// @Success 200 {object} account.Organization "Updated organization"
// @Failure 400 {object} ErrorResponse "Bad request"
// @Failure 404 {object} ErrorResponse "Not found"
// @Failure 500 {object} ErrorResponse "Internal error"
// @Router /api/v1/organizations/{org_id} [patch]
func (h *Handler) handleUpdateOrganization(w http.ResponseWriter, r *http.Request) {
	orgID := r.PathValue("org_id")
	userID := r.Header.Get("X-User-ID")

	if orgID == "" || userID == "" {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error: "invalid_request",
			Code:  http.StatusBadRequest,
		})
		return
	}

	// Check if user is owner
	var ownerID string
	err := h.db.QueryRow(`SELECT owner_id FROM organizations WHERE org_id = $1`, orgID).Scan(&ownerID)
	if err == sql.ErrNoRows {
		writeJSON(w, http.StatusNotFound, ErrorResponse{
			Error: "not_found",
			Code:  http.StatusNotFound,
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

	if ownerID != userID {
		writeJSON(w, http.StatusForbidden, ErrorResponse{
			Error: "forbidden",
			Code:  http.StatusForbidden,
		})
		return
	}

	var req account.UpdateRequest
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
	desc := req.Description
	billing := req.BillingContact

	_, err = h.db.Exec(`
		UPDATE organizations
		SET name = COALESCE(NULLIF($1, ''), name),
		    description = CASE WHEN $2 != '' THEN $2 ELSE description END,
		    billing_contact = CASE WHEN $3 != '' THEN $3 ELSE billing_contact END,
		    updated_at = $4
		WHERE org_id = $5
	`,
		req.Name,
		desc,
		billing,
		now,
		orgID,
	)
	if err != nil {
		log.Printf("failed to update organization: %v", err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error: "db_error",
			Code:  http.StatusInternalServerError,
		})
		return
	}

	// Fetch updated organization
	var (
		name, slug, status, createdBy                  string
		description, billingContact, authProvidersJSON sql.NullString
		createdAt, updatedAt                           time.Time
	)

	err = h.db.QueryRow(`
		SELECT org_id, name, slug, description, owner_id, status, billing_contact,
		       auth_providers, created_by, created_at, updated_at
		FROM organizations
		WHERE org_id = $1
	`, orgID).Scan(&orgID, &name, &slug, &description, &ownerID, &status,
		&billingContact, &authProvidersJSON, &createdBy, &createdAt, &updatedAt)

	if err != nil {
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error: "db_error",
			Code:  http.StatusInternalServerError,
		})
		return
	}

	var authProviders []account.AuthProviderConfig
	if authProvidersJSON.Valid && authProvidersJSON.String != "" {
		if err := json.Unmarshal([]byte(authProvidersJSON.String), &authProviders); err != nil {
			log.Printf("failed to unmarshal auth_providers: %v", err)
		}
	}

	org := account.Organization{
		ID:             orgID,
		Name:           name,
		Slug:           slug,
		Description:    description.String,
		OwnerID:        ownerID,
		Status:         status,
		BillingContact: billingContact.String,
		CreatedBy:      createdBy,
		CreatedAt:      createdAt,
		UpdatedAt:      updatedAt,
		AuthProviders:  authProviders,
		Links: map[string]string{
			"self":       "/v1/organizations/" + orgID,
			"members":    "/v1/organizations/" + orgID + "/members",
			"providers":  "/v1/organizations/" + orgID + "/providers",
			"workspaces": "/v1/organizations/" + orgID + "/workspaces",
		},
	}

	writeJSON(w, http.StatusOK, org)
}

// handleDeleteOrganization godoc
// @Summary Delete organization
// @Description Delete (archive) an organization
// @Tags Organizations
// @Produce json
// @Param org_id path string true "Organization ID"
// @Success 204 "Deleted"
// @Failure 404 {object} ErrorResponse "Not found"
// @Failure 500 {object} ErrorResponse "Internal error"
// @Router /api/v1/organizations/{org_id} [delete]
func (h *Handler) handleDeleteOrganization(w http.ResponseWriter, r *http.Request) {
	orgID := r.PathValue("org_id")
	userID := r.Header.Get("X-User-ID")

	if orgID == "" || userID == "" {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error: "invalid_request",
			Code:  http.StatusBadRequest,
		})
		return
	}

	// Check if user is owner
	var ownerID string
	err := h.db.QueryRow(`SELECT owner_id FROM organizations WHERE org_id = $1`, orgID).Scan(&ownerID)
	if err == sql.ErrNoRows {
		writeJSON(w, http.StatusNotFound, ErrorResponse{
			Error: "not_found",
			Code:  http.StatusNotFound,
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

	if ownerID != userID {
		writeJSON(w, http.StatusForbidden, ErrorResponse{
			Error: "forbidden",
			Code:  http.StatusForbidden,
		})
		return
	}

	// Archive organization (soft delete)
	_, err = h.db.Exec(`UPDATE organizations SET status = 'archived', updated_at = $1 WHERE org_id = $2`,
		time.Now().UTC(),
		orgID,
	)
	if err != nil {
		log.Printf("failed to delete organization: %v", err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error: "db_error",
			Code:  http.StatusInternalServerError,
		})
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// handleAddOrganizationMember godoc
// @Summary Add organization member
// @Description Add a user as a member of an organization
// @Tags Organization Members
// @Accept json
// @Produce json
// @Param org_id path string true "Organization ID"
// @Param body body account.AddMemberRequest true "Add member request"
// @Success 201 {object} account.Member "Member"
// @Failure 400 {object} ErrorResponse "Bad request"
// @Failure 409 {object} ErrorResponse "Conflict (already member)"
// @Failure 500 {object} ErrorResponse "Internal error"
// @Router /api/v1/organizations/{org_id}/members [post]
func (h *Handler) handleAddOrganizationMember(w http.ResponseWriter, r *http.Request) {
	orgID := r.PathValue("org_id")
	userID := r.Header.Get("X-User-ID")

	if orgID == "" {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error: "invalid_request",
			Code:  http.StatusBadRequest,
		})
		return
	}

	var req account.AddMemberRequest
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

	// Verify organization exists and check authorization
	var ownerID string
	err := h.db.QueryRow(`SELECT owner_id FROM organizations WHERE org_id = $1`, orgID).Scan(&ownerID)
	if err == sql.ErrNoRows {
		writeJSON(w, http.StatusNotFound, ErrorResponse{
			Error: "not_found",
			Code:  http.StatusNotFound,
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

	// Get actor's role and check RBAC permission for member:add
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

	if !account.CanPerformAction(account.OrganizationRole(memberRole), "member:add") {
		writeJSON(w, http.StatusForbidden, ErrorResponse{
			Error: "forbidden",
			Code:  http.StatusForbidden,
		})
		return
	}

	now := time.Now().UTC()

	_, err = h.db.Exec(`
		INSERT INTO organization_members (org_id, user_id, role, invited_at, joined_at)
		VALUES ($1, $2, $3, $4, $5)
	`,
		orgID,
		req.UserID,
		req.Role,
		now,
		now,
	)
	if err != nil {
		if err.Error() == "pq: duplicate key value violates unique constraint \"organization_members_org_id_user_id_key\"" {
			writeJSON(w, http.StatusConflict, ErrorResponse{
				Error:   "member_exists",
				Code:    http.StatusConflict,
				Message: "User is already a member of this organization",
			})
			return
		}
		log.Printf("failed to add member: %v", err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error: "db_error",
			Code:  http.StatusInternalServerError,
		})
		return
	}

	member := account.Member{
		UserID:    req.UserID,
		Role:      req.Role,
		InvitedAt: now,
		JoinedAt:  &now,
	}

	writeJSON(w, http.StatusCreated, member)
}

// handleListOrganizationMembers godoc
// @Summary List organization members
// @Description List all members of an organization
// @Tags Organization Members
// @Produce json
// @Param org_id path string true "Organization ID"
// @Success 200 {array} account.Member "Members"
// @Failure 404 {object} ErrorResponse "Not found"
// @Failure 500 {object} ErrorResponse "Internal error"
// @Router /api/v1/organizations/{org_id}/members [get]
func (h *Handler) handleListOrganizationMembers(w http.ResponseWriter, r *http.Request) {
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
		SELECT user_id, role, invited_at, joined_at
		FROM organization_members
		WHERE org_id = $1
		ORDER BY invited_at DESC
	`, orgID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error: "db_error",
			Code:  http.StatusInternalServerError,
		})
		return
	}
	defer rows.Close()

	list := make([]account.Member, 0)
	for rows.Next() {
		var userID, role string
		var invitedAt time.Time
		var joinedAt sql.NullTime

		if err := rows.Scan(&userID, &role, &invitedAt, &joinedAt); err != nil {
			log.Printf("failed to scan member: %v", err)
			continue
		}

		member := account.Member{
			UserID:    userID,
			Role:      role,
			InvitedAt: invitedAt,
		}
		if joinedAt.Valid {
			member.JoinedAt = &joinedAt.Time
		}

		list = append(list, member)
	}

	writeJSON(w, http.StatusOK, list)
}

// handleUpdateOrganizationMember godoc
// @Summary Update organization member role
// @Description Update a member's role in an organization
// @Tags Organization Members
// @Accept json
// @Produce json
// @Param org_id path string true "Organization ID"
// @Param user_id path string true "User ID"
// @Param body body account.UpdateMemberRequest true "Update request"
// @Success 200 {object} account.Member "Updated member"
// @Failure 400 {object} ErrorResponse "Bad request"
// @Failure 404 {object} ErrorResponse "Not found"
// @Failure 500 {object} ErrorResponse "Internal error"
// @Router /api/v1/organizations/{org_id}/members/{user_id} [patch]
func (h *Handler) handleUpdateOrganizationMember(w http.ResponseWriter, r *http.Request) {
	orgID := r.PathValue("org_id")
	targetUserID := r.PathValue("user_id")
	actorUserID := r.Header.Get("X-User-ID")

	if orgID == "" || targetUserID == "" {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error: "invalid_request",
			Code:  http.StatusBadRequest,
		})
		return
	}

	var req account.UpdateMemberRequest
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

	// Check authorization (get actor's role and check RBAC)
	var ownerID string
	err := h.db.QueryRow(`SELECT owner_id FROM organizations WHERE org_id = $1`, orgID).Scan(&ownerID)
	if err == sql.ErrNoRows {
		writeJSON(w, http.StatusNotFound, ErrorResponse{
			Error: "not_found",
			Code:  http.StatusNotFound,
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

	// Get actor's role from organization_members
	var memberRole string
	err = h.db.QueryRow(`
		SELECT role FROM organization_members
		WHERE org_id = $1 AND user_id = $2
	`, orgID, actorUserID).Scan(&memberRole)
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

	// Check RBAC permission for member:update_role
	if !account.CanPerformAction(account.OrganizationRole(memberRole), "member:update_role") {
		writeJSON(w, http.StatusForbidden, ErrorResponse{
			Error: "forbidden",
			Code:  http.StatusForbidden,
		})
		return
	}

	now := time.Now().UTC()

	_, err = h.db.Exec(`
		UPDATE organization_members
		SET role = $1, joined_at = COALESCE(joined_at, $2)
		WHERE org_id = $3 AND user_id = $4
	`,
		req.Role,
		now,
		orgID,
		targetUserID,
	)
	if err != nil {
		log.Printf("failed to update member: %v", err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error: "db_error",
			Code:  http.StatusInternalServerError,
		})
		return
	}

	// Fetch updated member
	var userID, role string
	var invitedAt time.Time
	var joinedAt sql.NullTime

	err = h.db.QueryRow(`
		SELECT user_id, role, invited_at, joined_at
		FROM organization_members
		WHERE org_id = $1 AND user_id = $2
	`, orgID, targetUserID).Scan(&userID, &role, &invitedAt, &joinedAt)

	if err == sql.ErrNoRows {
		writeJSON(w, http.StatusNotFound, ErrorResponse{
			Error: "not_found",
			Code:  http.StatusNotFound,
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

	member := account.Member{
		UserID:    userID,
		Role:      role,
		InvitedAt: invitedAt,
	}
	if joinedAt.Valid {
		member.JoinedAt = &joinedAt.Time
	}

	writeJSON(w, http.StatusOK, member)
}

// handleRemoveOrganizationMember godoc
// @Summary Remove organization member
// @Description Remove a user from an organization
// @Tags Organization Members
// @Produce json
// @Param org_id path string true "Organization ID"
// @Param user_id path string true "User ID"
// @Success 204 "Removed"
// @Failure 400 {object} ErrorResponse "Bad request"
// @Failure 404 {object} ErrorResponse "Not found"
// @Failure 500 {object} ErrorResponse "Internal error"
// @Router /api/v1/organizations/{org_id}/members/{user_id} [delete]
func (h *Handler) handleRemoveOrganizationMember(w http.ResponseWriter, r *http.Request) {
	orgID := r.PathValue("org_id")
	targetUserID := r.PathValue("user_id")
	actorUserID := r.Header.Get("X-User-ID")

	if orgID == "" || targetUserID == "" {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error: "invalid_request",
			Code:  http.StatusBadRequest,
		})
		return
	}

	// Check authorization
	var ownerID string
	err := h.db.QueryRow(`SELECT owner_id FROM organizations WHERE org_id = $1`, orgID).Scan(&ownerID)
	if err == sql.ErrNoRows {
		writeJSON(w, http.StatusNotFound, ErrorResponse{
			Error: "not_found",
			Code:  http.StatusNotFound,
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

	// Get actor's role from organization_members
	var memberRole string
	err = h.db.QueryRow(`
		SELECT role FROM organization_members
		WHERE org_id = $1 AND user_id = $2
	`, orgID, actorUserID).Scan(&memberRole)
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

	// Check RBAC permission for member:remove
	if !account.CanPerformAction(account.OrganizationRole(memberRole), "member:remove") {
		writeJSON(w, http.StatusForbidden, ErrorResponse{
			Error: "forbidden",
			Code:  http.StatusForbidden,
		})
		return
	}

	// Prevent removing the sole owner
	if targetUserID == ownerID {
		// Count other owners
		var ownerCount int
		err := h.db.QueryRow(`
			SELECT COUNT(*) FROM organization_members
			WHERE org_id = $1 AND role = 'owner' AND user_id != $2
		`, orgID, targetUserID).Scan(&ownerCount)
		if err != nil || ownerCount == 0 {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{
				Error:   "cannot_remove_sole_owner",
				Code:    http.StatusBadRequest,
				Message: "Cannot remove the sole owner of an organization",
			})
			return
		}
	}

	_, err = h.db.Exec(`
		DELETE FROM organization_members
		WHERE org_id = $1 AND user_id = $2
	`,
		orgID,
		targetUserID,
	)
	if err != nil {
		log.Printf("failed to remove member: %v", err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error: "db_error",
			Code:  http.StatusInternalServerError,
		})
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
