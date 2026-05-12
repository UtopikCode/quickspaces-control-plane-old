package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/utopikcode/quickspaces-control-plane/internal/config"
	"github.com/utopikcode/quickspaces-control-plane/internal/models"
)

type APIHandler struct {
	cfg           *config.Config
	db            *pgxpool.Pool
	workspaceLock sync.RWMutex
	runnerLock    sync.RWMutex
	eventLock     sync.RWMutex
	workspaces    map[string]models.WorkspaceResponse
	runners       map[string]models.RunnerResponse
	events        map[string]models.EventResponse
}

func NewAPIHandler(cfg *config.Config, db *pgxpool.Pool) *APIHandler {
	return &APIHandler{
		cfg:        cfg,
		db:         db,
		workspaces: make(map[string]models.WorkspaceResponse),
		runners:    make(map[string]models.RunnerResponse),
		events:     make(map[string]models.EventResponse),
	}
}

func (h *APIHandler) Health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	status := "healthy"
	if h.db != nil {
		if err := h.db.Ping(ctx); err != nil {
			writeError(w, http.StatusServiceUnavailable, "database_unavailable", err.Error())
			return
		}
	}

	writeJSON(w, http.StatusOK, models.HealthResponse{Status: status})
}

func (h *APIHandler) Status(w http.ResponseWriter, r *http.Request) {
	debug := strings.EqualFold(h.cfg.Environment, "development")
	writeJSON(w, http.StatusOK, models.StatusResponse{
		Service: "Quickspaces Control Plane",
		Version: "0.0.1",
		Debug:   debug,
	})
}

func (h *APIHandler) AuthLogin(w http.ResponseWriter, r *http.Request) {
	writeError(w, http.StatusNotImplemented, "oauth_not_implemented", "OAuth login flow is not implemented in the Go port yet.")
}

func (h *APIHandler) AuthCallback(w http.ResponseWriter, r *http.Request) {
	writeError(w, http.StatusNotImplemented, "oauth_not_implemented", "OAuth callback flow is not implemented in the Go port yet.")
}

func (h *APIHandler) AuthToken(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "Unable to parse form data")
		return
	}

	code := r.Form.Get("code")
	if strings.TrimSpace(code) == "" {
		writeError(w, http.StatusBadRequest, "invalid_code", "Authorization code is required")
		return
	}

	claims := jwt.RegisteredClaims{
		Issuer:    h.cfg.JwtIssuer,
		Audience:  jwt.ClaimStrings{h.cfg.JwtAudience},
		Subject:   code,
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(1 * time.Hour)),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(h.cfg.JwtSigningKey))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "token_generation_failed", "Unable to generate token")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"access_token": signed,
		"token_type":   "Bearer",
		"expires_in":   3600,
	})
}

func (h *APIHandler) AuthLogout(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"message": "logged_out"})
}

func (h *APIHandler) CreateWorkspace(w http.ResponseWriter, r *http.Request) {
	var request models.WorkspaceCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "validation_error", "Invalid request payload")
		return
	}

	if strings.TrimSpace(request.Name) == "" || strings.TrimSpace(request.OwnerId) == "" {
		writeError(w, http.StatusBadRequest, "validation_error", "Workspace name and ownerId are required")
		return
	}

	workspace := models.WorkspaceResponse{
		WorkspaceId: fmt.Sprintf("ws-%d", time.Now().UnixNano()),
		Name:        request.Name,
		OwnerId:     request.OwnerId,
		Status:      "created",
		CreatedAt:   time.Now().UTC().Format(time.RFC3339),
	}

	h.workspaceLock.Lock()
	h.workspaces[workspace.WorkspaceId] = workspace
	h.workspaceLock.Unlock()

	h.recordEvent(models.EventResponse{
		EventId:     fmt.Sprintf("ev-%d", time.Now().UnixNano()),
		WorkspaceId: workspace.WorkspaceId,
		Type:        "workspace_created",
		Message:     "Workspace created",
		Timestamp:   time.Now().UTC().Format(time.RFC3339),
	})

	writeJSON(w, http.StatusCreated, workspace)
}

func (h *APIHandler) ListWorkspaces(w http.ResponseWriter, r *http.Request) {
	h.workspaceLock.RLock()
	workspaces := make([]models.WorkspaceResponse, 0, len(h.workspaces))
	for _, ws := range h.workspaces {
		workspaces = append(workspaces, ws)
	}
	h.workspaceLock.RUnlock()

	sort.Slice(workspaces, func(i, j int) bool {
		return workspaces[i].CreatedAt < workspaces[j].CreatedAt
	})

	writeJSON(w, http.StatusOK, workspaces)
}

func (h *APIHandler) GetWorkspace(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	h.workspaceLock.RLock()
	workspace, ok := h.workspaces[id]
	h.workspaceLock.RUnlock()

	if !ok {
		writeError(w, http.StatusNotFound, "not_found", "Workspace not found")
		return
	}

	writeJSON(w, http.StatusOK, workspace)
}

func (h *APIHandler) UpdateWorkspace(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var request models.WorkspaceCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "validation_error", "Invalid request payload")
		return
	}

	if strings.TrimSpace(request.Name) == "" || strings.TrimSpace(request.OwnerId) == "" {
		writeError(w, http.StatusBadRequest, "validation_error", "Workspace name and ownerId are required")
		return
	}

	h.workspaceLock.Lock()
	workspace, ok := h.workspaces[id]
	if !ok {
		h.workspaceLock.Unlock()
		writeError(w, http.StatusNotFound, "not_found", "Workspace not found")
		return
	}

	workspace.Name = request.Name
	workspace.OwnerId = request.OwnerId
	workspace.Status = workspace.Status
	h.workspaces[id] = workspace
	h.workspaceLock.Unlock()

	h.recordEvent(models.EventResponse{
		EventId:     fmt.Sprintf("ev-%d", time.Now().UnixNano()),
		WorkspaceId: id,
		Type:        "workspace_updated",
		Message:     "Workspace updated",
		Timestamp:   time.Now().UTC().Format(time.RFC3339),
	})

	writeJSON(w, http.StatusOK, workspace)
}

func (h *APIHandler) DeleteWorkspace(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	h.workspaceLock.Lock()
	_, ok := h.workspaces[id]
	if !ok {
		h.workspaceLock.Unlock()
		writeError(w, http.StatusNotFound, "not_found", "Workspace not found")
		return
	}
	delete(h.workspaces, id)
	h.workspaceLock.Unlock()

	h.recordEvent(models.EventResponse{
		EventId:     fmt.Sprintf("ev-%d", time.Now().UnixNano()),
		WorkspaceId: id,
		Type:        "workspace_deleted",
		Message:     "Workspace deleted",
		Timestamp:   time.Now().UTC().Format(time.RFC3339),
	})

	writeJSON(w, http.StatusOK, map[string]string{"message": "workspace_deleted"})
}

func (h *APIHandler) StartWorkspace(w http.ResponseWriter, r *http.Request) {
	h.changeWorkspaceStatus(w, r, "running", "workspace_started", "Workspace started")
}

func (h *APIHandler) StopWorkspace(w http.ResponseWriter, r *http.Request) {
	h.changeWorkspaceStatus(w, r, "stopped", "workspace_stopped", "Workspace stopped")
}

func (h *APIHandler) ReconcileWorkspace(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	h.workspaceLock.Lock()
	workspace, ok := h.workspaces[id]
	if !ok {
		h.workspaceLock.Unlock()
		writeError(w, http.StatusNotFound, "not_found", "Workspace not found")
		return
	}

	workspace.Status = "reconciled"
	h.workspaces[id] = workspace
	h.workspaceLock.Unlock()

	h.recordEvent(models.EventResponse{
		EventId:     fmt.Sprintf("ev-%d", time.Now().UnixNano()),
		WorkspaceId: id,
		Type:        "workspace_reconciled",
		Message:     "Workspace reconciled",
		Timestamp:   time.Now().UTC().Format(time.RFC3339),
	})

	writeJSON(w, http.StatusOK, workspace)
}

func (h *APIHandler) RegisterRunner(w http.ResponseWriter, r *http.Request) {
	var request models.RunnerRegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "validation_error", "Invalid request payload")
		return
	}

	if strings.TrimSpace(request.Name) == "" {
		writeError(w, http.StatusBadRequest, "validation_error", "Runner name is required")
		return
	}

	runner := models.RunnerResponse{
		RunnerId:      fmt.Sprintf("runner-%d", time.Now().UnixNano()),
		Name:          request.Name,
		LastHeartbeat: time.Now().UTC().Format(time.RFC3339),
	}

	h.runnerLock.Lock()
	h.runners[runner.RunnerId] = runner
	h.runnerLock.Unlock()

	h.recordEvent(models.EventResponse{
		EventId:   fmt.Sprintf("ev-%d", time.Now().UnixNano()),
		RunnerId:  runner.RunnerId,
		Type:      "runner_registered",
		Message:   "Runner registered",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	})

	writeJSON(w, http.StatusCreated, runner)
}

func (h *APIHandler) ListRunners(w http.ResponseWriter, r *http.Request) {
	h.runnerLock.RLock()
	runners := make([]models.RunnerResponse, 0, len(h.runners))
	for _, runner := range h.runners {
		runners = append(runners, runner)
	}
	h.runnerLock.RUnlock()

	sort.Slice(runners, func(i, j int) bool {
		return runners[i].RunnerId < runners[j].RunnerId
	})

	writeJSON(w, http.StatusOK, runners)
}

func (h *APIHandler) GetRunner(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	h.runnerLock.RLock()
	runner, ok := h.runners[id]
	h.runnerLock.RUnlock()

	if !ok {
		writeError(w, http.StatusNotFound, "not_found", "Runner not found")
		return
	}

	writeJSON(w, http.StatusOK, runner)
}

func (h *APIHandler) RecordHeartbeat(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	h.runnerLock.Lock()
	runner, ok := h.runners[id]
	if !ok {
		h.runnerLock.Unlock()
		writeError(w, http.StatusNotFound, "not_found", "Runner not found")
		return
	}

	runner.LastHeartbeat = time.Now().UTC().Format(time.RFC3339)
	h.runners[id] = runner
	h.runnerLock.Unlock()

	h.recordEvent(models.EventResponse{
		EventId:   fmt.Sprintf("ev-%d", time.Now().UnixNano()),
		RunnerId:  id,
		Type:      "runner_heartbeat",
		Message:   "Runner heartbeat recorded",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	})

	writeJSON(w, http.StatusOK, map[string]string{"message": "heartbeat_recorded"})
}

func (h *APIHandler) ListEvents(w http.ResponseWriter, r *http.Request) {
	workspaceId := r.URL.Query().Get("workspaceId")
	runnerId := r.URL.Query().Get("runnerId")
	limit := parseLimit(r.URL.Query().Get("limit"), 100)

	h.eventLock.RLock()
	events := make([]models.EventResponse, 0, len(h.events))
	for _, event := range h.events {
		if workspaceId != "" && event.WorkspaceId != workspaceId {
			continue
		}
		if runnerId != "" && event.RunnerId != runnerId {
			continue
		}
		events = append(events, event)
	}
	h.eventLock.RUnlock()

	sort.Slice(events, func(i, j int) bool {
		return events[i].Timestamp > events[j].Timestamp
	})

	if len(events) > limit {
		events = events[:limit]
	}

	writeJSON(w, http.StatusOK, events)
}

func (h *APIHandler) GetEvent(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	h.eventLock.RLock()
	event, ok := h.events[id]
	h.eventLock.RUnlock()

	if !ok {
		writeError(w, http.StatusNotFound, "not_found", "Event not found")
		return
	}

	writeJSON(w, http.StatusOK, event)
}

func (h *APIHandler) changeWorkspaceStatus(w http.ResponseWriter, r *http.Request, desiredStatus, eventType, eventMessage string) {
	id := chi.URLParam(r, "id")
	h.workspaceLock.Lock()
	workspace, ok := h.workspaces[id]
	if !ok {
		h.workspaceLock.Unlock()
		writeError(w, http.StatusNotFound, "not_found", "Workspace not found")
		return
	}

	if workspace.Status == desiredStatus {
		h.workspaceLock.Unlock()
		writeError(w, http.StatusConflict, "invalid_state", fmt.Sprintf("Workspace is already %s", desiredStatus))
		return
	}

	workspace.Status = desiredStatus
	h.workspaces[id] = workspace
	h.workspaceLock.Unlock()

	h.recordEvent(models.EventResponse{
		EventId:     fmt.Sprintf("ev-%d", time.Now().UnixNano()),
		WorkspaceId: id,
		Type:        eventType,
		Message:     eventMessage,
		Timestamp:   time.Now().UTC().Format(time.RFC3339),
	})

	writeJSON(w, http.StatusOK, workspace)
}

func (h *APIHandler) recordEvent(event models.EventResponse) {
	h.eventLock.Lock()
	h.events[event.EventId] = event
	h.eventLock.Unlock()
}

func parseLimit(value string, defaultLimit int) int {
	if value == "" {
		return defaultLimit
	}

	limit, err := strconv.Atoi(value)
	if err != nil || limit < 1 || limit > 1000 {
		return defaultLimit
	}

	return limit
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, models.ErrorResponse{Error: code, Code: status, Message: message})
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.WriteHeader(status)
	encoder := json.NewEncoder(w)
	encoder.SetEscapeHTML(false)
	_ = encoder.Encode(data)
}
