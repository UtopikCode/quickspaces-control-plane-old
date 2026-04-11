package workspace

import (
	"encoding/json"
	"time"
)

// InstructionAction represents the type of action to perform on a workspace.
type InstructionAction string

// Action constants define the operations that can be performed on a workspace.
const (
	ActionCreate InstructionAction = "create"
	ActionStart  InstructionAction = "start"
	ActionStop   InstructionAction = "stop"
	ActionPause  InstructionAction = "pause"
	ActionDelete InstructionAction = "delete"
)

// InstructionStatus represents the current status of an instruction.
type InstructionStatus string

// Status constants define the lifecycle states of an instruction.
const (
	StatusPending   InstructionStatus = "pending"
	StatusExecuting InstructionStatus = "executing"
	StatusCompleted InstructionStatus = "completed"
	StatusFailed    InstructionStatus = "failed"
	StatusTimeout   InstructionStatus = "timeout"
)

// Instruction represents an action that a runner must execute for a workspace.
// Instructions form a queue; runners fetch pending instructions on heartbeat.
type Instruction struct {
	InstructionID string `json:"instruction_id"`
	WorkspaceID   string `json:"workspace_id"`
	RunnerID      string `json:"runner_id"`

	Action  InstructionAction `json:"action"`
	Payload json.RawMessage   `json:"payload,omitempty"` // Action-specific config

	Status       InstructionStatus `json:"status"`
	ErrorMessage string            `json:"error_message,omitempty"`

	CreatedAt   time.Time  `json:"created_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

// InstructionPayload is the base structure for action payloads.
type InstructionPayload struct {
	// For ActionCreate:
	RepoURL       string            `json:"repo_url,omitempty"`
	Ref           string            `json:"ref,omitempty"`
	AdapterType   string            `json:"adapter_type,omitempty"`
	AdapterConfig json.RawMessage   `json:"adapter_config,omitempty"`
	WorkingDir    string            `json:"working_dir,omitempty"`
	EnvVars       map[string]string `json:"env_vars,omitempty"`
	Labels        map[string]string `json:"labels,omitempty"`
	ResourceHints json.RawMessage   `json:"resource_hints,omitempty"`

	// Generic fields
	Timeout int `json:"timeout,omitempty"` // Seconds
}

// InstructionResponse is the response for instruction endpoints.
type InstructionResponse struct {
	InstructionID string            `json:"instruction_id"`
	WorkspaceID   string            `json:"workspace_id"`
	RunnerID      string            `json:"runner_id"`
	Action        InstructionAction `json:"action"`
	Status        InstructionStatus `json:"status"`
	ErrorMessage  string            `json:"error_message,omitempty"`
	CreatedAt     time.Time         `json:"created_at"`
	CompletedAt   *time.Time        `json:"completed_at,omitempty"`
}

// ToResponse converts an Instruction to its response representation.
func (i *Instruction) ToResponse() InstructionResponse {
	return InstructionResponse{
		InstructionID: i.InstructionID,
		WorkspaceID:   i.WorkspaceID,
		RunnerID:      i.RunnerID,
		Action:        i.Action,
		Status:        i.Status,
		ErrorMessage:  i.ErrorMessage,
		CreatedAt:     i.CreatedAt,
		CompletedAt:   i.CompletedAt,
	}
}
