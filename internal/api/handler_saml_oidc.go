package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/UtopikCode/quickspaces-control-plane/internal/auth"
)

// handleCreateSAMLConfig creates a new SAML configuration for an organization
// POST /api/v1/organizations/{org_id}/saml
func (h *Handler) handleCreateSAMLConfig(w http.ResponseWriter, r *http.Request) {
	orgID := r.PathValue("org_id")
	if orgID == "" {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_request",
			Code:    http.StatusBadRequest,
			Message: "org_id is required",
		})
		return
	}

	var req auth.SAMLCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_request",
			Code:    http.StatusBadRequest,
			Message: fmt.Sprintf("invalid request body: %v", err),
		})
		return
	}

	if err := req.Validate(); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error:   "validation_error",
			Code:    http.StatusBadRequest,
			Message: fmt.Sprintf("validation error: %v", err),
		})
		return
	}

	// Generate unique config ID
	idGen := auth.NewTokenGenerator()
	randomID, err := idGen.Generate(12)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error:   "internal_error",
			Code:    http.StatusInternalServerError,
			Message: "failed to generate config ID",
		})
		return
	}
	configID := "saml_" + randomID

	// Create SAML config
	config := auth.NewSAMLConfig(configID, orgID, &req)

	// Store in database
	if err := storeSAMLConfig(r.Context(), h.db, config); err != nil {
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error:   "database_error",
			Code:    http.StatusInternalServerError,
			Message: fmt.Sprintf("failed to create SAML config: %v", err),
		})
		return
	}

	writeJSON(w, http.StatusCreated, config)
}

// handleGetSAMLConfig retrieves SAML configuration for an organization
// GET /api/v1/organizations/{org_id}/saml
func (h *Handler) handleGetSAMLConfig(w http.ResponseWriter, r *http.Request) {
	orgID := r.PathValue("org_id")
	if orgID == "" {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_request",
			Code:    http.StatusBadRequest,
			Message: "org_id is required",
		})
		return
	}

	config, err := getSAMLConfigByOrgID(r.Context(), h.db, orgID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeJSON(w, http.StatusNotFound, ErrorResponse{
				Error:   "not_found",
				Code:    http.StatusNotFound,
				Message: "SAML configuration not found",
			})
			return
		}
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error:   "database_error",
			Code:    http.StatusInternalServerError,
			Message: fmt.Sprintf("failed to retrieve SAML config: %v", err),
		})
		return
	}

	writeJSON(w, http.StatusOK, config)
}

// handleUpdateSAMLConfig updates SAML configuration
// PATCH /api/v1/organizations/{org_id}/saml
func (h *Handler) handleUpdateSAMLConfig(w http.ResponseWriter, r *http.Request) {
	orgID := r.PathValue("org_id")
	if orgID == "" {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_request",
			Code:    http.StatusBadRequest,
			Message: "org_id is required",
		})
		return
	}

	var updates map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_request",
			Code:    http.StatusBadRequest,
			Message: fmt.Sprintf("invalid request body: %v", err),
		})
		return
	}

	config, err := getSAMLConfigByOrgID(r.Context(), h.db, orgID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeJSON(w, http.StatusNotFound, ErrorResponse{
				Error:   "not_found",
				Code:    http.StatusNotFound,
				Message: "SAML configuration not found",
			})
			return
		}
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error:   "database_error",
			Code:    http.StatusInternalServerError,
			Message: fmt.Sprintf("failed to retrieve SAML config: %v", err),
		})
		return
	}

	// Update allowed fields
	if status, ok := updates["status"].(string); ok {
		if status == "active" || status == "inactive" {
			config.Status = status
		}
	}

	if err := updateSAMLConfig(r.Context(), h.db, config); err != nil {
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error:   "database_error",
			Code:    http.StatusInternalServerError,
			Message: fmt.Sprintf("failed to update SAML config: %v", err),
		})
		return
	}

	writeJSON(w, http.StatusOK, config)
}

// handleDeleteSAMLConfig removes SAML configuration
// DELETE /api/v1/organizations/{org_id}/saml
func (h *Handler) handleDeleteSAMLConfig(w http.ResponseWriter, r *http.Request) {
	orgID := r.PathValue("org_id")
	if orgID == "" {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_request",
			Code:    http.StatusBadRequest,
			Message: "org_id is required",
		})
		return
	}

	if err := deleteSAMLConfig(r.Context(), h.db, orgID); err != nil {
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error:   "database_error",
			Code:    http.StatusInternalServerError,
			Message: fmt.Sprintf("failed to delete SAML config: %v", err),
		})
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// handleCreateOIDCConfig creates a new OIDC configuration for an organization
// POST /api/v1/organizations/{org_id}/oidc
func (h *Handler) handleCreateOIDCConfig(w http.ResponseWriter, r *http.Request) {
	orgID := r.PathValue("org_id")
	if orgID == "" {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_request",
			Code:    http.StatusBadRequest,
			Message: "org_id is required",
		})
		return
	}

	var req auth.OIDCCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_request",
			Code:    http.StatusBadRequest,
			Message: fmt.Sprintf("invalid request body: %v", err),
		})
		return
	}

	if err := req.Validate(); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error:   "validation_error",
			Code:    http.StatusBadRequest,
			Message: fmt.Sprintf("validation error: %v", err),
		})
		return
	}

	// Generate unique config ID
	idGen := auth.NewTokenGenerator()
	randomID, err := idGen.Generate(12)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error:   "internal_error",
			Code:    http.StatusInternalServerError,
			Message: "failed to generate config ID",
		})
		return
	}
	configID := "oidc_" + randomID

	// Create OIDC config
	config := auth.NewOIDCConfig(configID, orgID, &req)

	// Store in database
	if err := storeOIDCConfig(r.Context(), h.db, config); err != nil {
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error:   "database_error",
			Code:    http.StatusInternalServerError,
			Message: fmt.Sprintf("failed to create OIDC config: %v", err),
		})
		return
	}

	writeJSON(w, http.StatusCreated, config)
}

// handleGetOIDCConfig retrieves OIDC configuration for an organization
// GET /api/v1/organizations/{org_id}/oidc
func (h *Handler) handleGetOIDCConfig(w http.ResponseWriter, r *http.Request) {
	orgID := r.PathValue("org_id")
	if orgID == "" {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_request",
			Code:    http.StatusBadRequest,
			Message: "org_id is required",
		})
		return
	}

	config, err := getOIDCConfigByOrgID(r.Context(), h.db, orgID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeJSON(w, http.StatusNotFound, ErrorResponse{
				Error:   "not_found",
				Code:    http.StatusNotFound,
				Message: "OIDC configuration not found",
			})
			return
		}
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error:   "database_error",
			Code:    http.StatusInternalServerError,
			Message: fmt.Sprintf("failed to retrieve OIDC config: %v", err),
		})
		return
	}

	writeJSON(w, http.StatusOK, config)
}

// handleUpdateOIDCConfig updates OIDC configuration
// PATCH /api/v1/organizations/{org_id}/oidc
func (h *Handler) handleUpdateOIDCConfig(w http.ResponseWriter, r *http.Request) {
	orgID := r.PathValue("org_id")
	if orgID == "" {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_request",
			Code:    http.StatusBadRequest,
			Message: "org_id is required",
		})
		return
	}

	var updates map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_request",
			Code:    http.StatusBadRequest,
			Message: fmt.Sprintf("invalid request body: %v", err),
		})
		return
	}

	config, err := getOIDCConfigByOrgID(r.Context(), h.db, orgID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeJSON(w, http.StatusNotFound, ErrorResponse{
				Error:   "not_found",
				Code:    http.StatusNotFound,
				Message: "OIDC configuration not found",
			})
			return
		}
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error:   "database_error",
			Code:    http.StatusInternalServerError,
			Message: fmt.Sprintf("failed to retrieve OIDC config: %v", err),
		})
		return
	}

	// Update allowed fields
	if status, ok := updates["status"].(string); ok {
		if status == "active" || status == "inactive" {
			config.Status = status
		}
	}

	if err := updateOIDCConfig(r.Context(), h.db, config); err != nil {
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error:   "database_error",
			Code:    http.StatusInternalServerError,
			Message: fmt.Sprintf("failed to update OIDC config: %v", err),
		})
		return
	}

	writeJSON(w, http.StatusOK, config)
}

// handleDeleteOIDCConfig removes OIDC configuration
// DELETE /api/v1/organizations/{org_id}/oidc
func (h *Handler) handleDeleteOIDCConfig(w http.ResponseWriter, r *http.Request) {
	orgID := r.PathValue("org_id")
	if orgID == "" {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_request",
			Code:    http.StatusBadRequest,
			Message: "org_id is required",
		})
		return
	}

	if err := deleteOIDCConfig(r.Context(), h.db, orgID); err != nil {
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error:   "database_error",
			Code:    http.StatusInternalServerError,
			Message: fmt.Sprintf("failed to delete OIDC config: %v", err),
		})
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// Database helper functions

func storeSAMLConfig(ctx context.Context, db *sql.DB, config *auth.SAMLConfig) error {
	query := `
		INSERT INTO saml_configs (
			config_id, org_id, provider_name, idp_metadata_url, idp_metadata_xml,
			entity_id, acs, certificate, private_key, status, name_id_format,
			attribute_mappings, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14
		)
	`

	attributeMappingsJSON, err := json.Marshal(config.AttributeMappings)
	if err != nil {
		return err
	}

	_, err = db.ExecContext(ctx, query,
		config.ID, config.OrgID, config.ProviderName, config.IDPMetadataURL, config.IDPMetadataXML,
		config.EntityID, config.ACS, config.Certificate, config.PrivateKey, config.Status,
		config.NameIDFormat, attributeMappingsJSON, config.CreatedAt, config.UpdatedAt,
	)
	return err
}

func getSAMLConfigByOrgID(ctx context.Context, db *sql.DB, orgID string) (*auth.SAMLConfig, error) {
	query := `
		SELECT config_id, org_id, provider_name, idp_metadata_url, idp_metadata_xml,
			   entity_id, acs, certificate, private_key, status, name_id_format,
			   attribute_mappings, created_at, updated_at, last_metadata_sync
		FROM saml_configs
		WHERE org_id = $1
	`

	var config auth.SAMLConfig
	var attributeMappingsJSON json.RawMessage

	err := db.QueryRowContext(ctx, query, orgID).Scan(
		&config.ID, &config.OrgID, &config.ProviderName, &config.IDPMetadataURL, &config.IDPMetadataXML,
		&config.EntityID, &config.ACS, &config.Certificate, &config.PrivateKey, &config.Status,
		&config.NameIDFormat, &attributeMappingsJSON, &config.CreatedAt, &config.UpdatedAt, &config.LastMetadataSync,
	)

	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal(attributeMappingsJSON, &config.AttributeMappings); err != nil {
		return nil, err
	}

	return &config, nil
}

func updateSAMLConfig(ctx context.Context, db *sql.DB, config *auth.SAMLConfig) error {
	query := `
		UPDATE saml_configs
		SET status = $1, updated_at = CURRENT_TIMESTAMP
		WHERE org_id = $2
	`

	_, err := db.ExecContext(ctx, query, config.Status, config.OrgID)
	return err
}

func deleteSAMLConfig(ctx context.Context, db *sql.DB, orgID string) error {
	query := `DELETE FROM saml_configs WHERE org_id = $1`
	_, err := db.ExecContext(ctx, query, orgID)
	return err
}

func storeOIDCConfig(ctx context.Context, db *sql.DB, config *auth.OIDCConfig) error {
	query := `
		INSERT INTO oidc_configs (
			config_id, org_id, provider_name, discovery_url, client_id, client_secret,
			scopes, redirect_uri, status, authentication_timeout, token_endpoint_auth,
			userinfo_endpoint_auth, claim_mappings, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15
		)
	`

	scopesJSON, err := json.Marshal(config.Scopes)
	if err != nil {
		return err
	}

	claimMappingsJSON, err := json.Marshal(config.ClaimMappings)
	if err != nil {
		return err
	}

	_, err = db.ExecContext(ctx, query,
		config.ID, config.OrgID, config.ProviderName, config.DiscoveryURL, config.ClientID,
		config.ClientSecret, scopesJSON, config.RedirectURI, config.Status,
		config.AuthenticationTimeout, config.TokenEndpointAuth, config.UserinfoEndpointAuth,
		claimMappingsJSON, config.CreatedAt, config.UpdatedAt,
	)
	return err
}

func getOIDCConfigByOrgID(ctx context.Context, db *sql.DB, orgID string) (*auth.OIDCConfig, error) {
	query := `
		SELECT config_id, org_id, provider_name, discovery_url, client_id, client_secret,
			   scopes, redirect_uri, status, authentication_timeout, token_endpoint_auth,
			   userinfo_endpoint_auth, claim_mappings, created_at, updated_at, last_discovery_sync
		FROM oidc_configs
		WHERE org_id = $1
	`

	var config auth.OIDCConfig
	var scopesJSON, claimMappingsJSON json.RawMessage
	var lastDiscoverySyncPtr *time.Time

	err := db.QueryRowContext(ctx, query, orgID).Scan(
		&config.ID, &config.OrgID, &config.ProviderName, &config.DiscoveryURL, &config.ClientID,
		&config.ClientSecret, &scopesJSON, &config.RedirectURI, &config.Status,
		&config.AuthenticationTimeout, &config.TokenEndpointAuth, &config.UserinfoEndpointAuth,
		&claimMappingsJSON, &config.CreatedAt, &config.UpdatedAt, &lastDiscoverySyncPtr,
	)

	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal(scopesJSON, &config.Scopes); err != nil {
		return nil, err
	}

	if err := json.Unmarshal(claimMappingsJSON, &config.ClaimMappings); err != nil {
		return nil, err
	}

	if lastDiscoverySyncPtr != nil {
		config.LastDiscoverySynctime = lastDiscoverySyncPtr
	}

	return &config, nil
}

func updateOIDCConfig(ctx context.Context, db *sql.DB, config *auth.OIDCConfig) error {
	query := `
		UPDATE oidc_configs
		SET status = $1, updated_at = CURRENT_TIMESTAMP
		WHERE org_id = $2
	`

	_, err := db.ExecContext(ctx, query, config.Status, config.OrgID)
	return err
}

func deleteOIDCConfig(ctx context.Context, db *sql.DB, orgID string) error {
	query := `DELETE FROM oidc_configs WHERE org_id = $1`
	_, err := db.ExecContext(ctx, query, orgID)
	return err
}
