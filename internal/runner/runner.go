// Package runner provides runner-related functionality and types.
package runner

import (
	"encoding/json"
	"time"
)

// RunnerStatus represents the current status of a runner.
type RunnerStatus string

// Status constants define the operational states of a runner.
const (
	StatusOnline  RunnerStatus = "online"
	StatusOffline RunnerStatus = "offline"
	StatusError   RunnerStatus = "error"
)

// Runner represents a compute host that executes workspaces.
// Runners are long-lived, trusted agents that self-register with the control plane.
type Runner struct {
	RunnerID      string       `json:"runner_id"`
	Name          string       `json:"name,omitempty"`
	Status        RunnerStatus `json:"status"`
	OS            string       `json:"os,omitempty"`
	Arch          string       `json:"arch,omitempty"`
	LastHeartbeat *time.Time   `json:"last_heartbeat,omitempty"`
	PublicKey     string       `json:"public_key,omitempty"` // For signature verification
	RegisteredAt  time.Time    `json:"registered_at"`
	UpdatedAt     time.Time    `json:"updated_at"`
}

// RunnerCapability describes an adapter that a runner supports.
type RunnerCapability struct {
	RunnerID    string          `json:"runner_id"`
	AdapterType string          `json:"adapter_type"`
	Version     string          `json:"version,omitempty"`
	Metadata    json.RawMessage `json:"metadata,omitempty"` // Adapter-specific capabilities
}

// RunnerRegistrationRequest is the payload for runner self-registration.
type RunnerRegistrationRequest struct {
	RunnerID     string                    `binding:"required"  json:"runner_id"`
	Name         string                    `json:"name"`
	OS           string                    `json:"os"`
	Arch         string                    `json:"arch"`
	PublicKey    string                    `json:"public_key"`
	Capabilities []RunnerCapabilityRequest `json:"capabilities"`
}

// RunnerCapabilityRequest is a single capability in the registration request.
type RunnerCapabilityRequest struct {
	AdapterType string          `binding:"required"        json:"adapter_type"`
	Version     string          `json:"version,omitempty"`
	Metadata    json.RawMessage `json:"metadata,omitempty"`
}

// RunnerHeartbeatRequest is the payload for the heartbeat polling endpoint.
type RunnerHeartbeatRequest struct {
	RunnerID           string                           `json:"runner_id"`
	WorkspaceUpdates   map[string]WorkspaceStatusUpdate `json:"workspace_updates,omitempty"`
	InstructionResults map[string]InstructionResult     `json:"instruction_results,omitempty"`
}

// WorkspaceStatusUpdate is the status of a workspace from a runner.
type WorkspaceStatusUpdate struct {
	WorkspaceID string `json:"workspace_id"`
	ActualState string `json:"actual_state"`
	Error       string `json:"error,omitempty"`
}

// InstructionResult is the result of an instruction execution.
type InstructionResult struct {
	InstructionID string `json:"instruction_id"`
	Status        string `json:"status"`
	ErrorMessage  string `json:"error_message,omitempty"`
}

// RunnerHeartbeatResponse contains pending instructions for the runner.
type RunnerHeartbeatResponse struct {
	Instructions []Instruction `json:"instructions,omitempty"`
}

// Instruction is an action for a runner to execute.
type Instruction struct {
	InstructionID string          `json:"instruction_id"`
	WorkspaceID   string          `json:"workspace_id"`
	Action        string          `json:"action"`
	Payload       json.RawMessage `json:"payload,omitempty"`
}

// RunnerResponse is the response for runner endpoints.
type RunnerResponse struct {
	RunnerID      string             `json:"runner_id"`
	Name          string             `json:"name"`
	Status        RunnerStatus       `json:"status"`
	OS            string             `json:"os"`
	Arch          string             `json:"arch"`
	LastHeartbeat *time.Time         `json:"last_heartbeat,omitempty"`
	RegisteredAt  time.Time          `json:"registered_at"`
	UpdatedAt     time.Time          `json:"updated_at"`
	Capabilities  []RunnerCapability `json:"capabilities,omitempty"`
}

// ToResponse converts a Runner to its response representation.
func (r *Runner) ToResponse(capabilities []RunnerCapability) RunnerResponse {
	return RunnerResponse{
		RunnerID:      r.RunnerID,
		Name:          r.Name,
		Status:        r.Status,
		OS:            r.OS,
		Arch:          r.Arch,
		LastHeartbeat: r.LastHeartbeat,
		RegisteredAt:  r.RegisteredAt,
		UpdatedAt:     r.UpdatedAt,
		Capabilities:  capabilities,
	}
}
