package database

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/UtopikCode/quickspaces-control-plane/internal/account"
	"github.com/UtopikCode/quickspaces-control-plane/internal/runner"
	"github.com/UtopikCode/quickspaces-control-plane/internal/workspace"
)

// SQLDatabase is a concrete implementation of DB interface using PostgreSQL.
type SQLDatabase struct {
	conn *sql.DB
}

// NewSQLDatabase creates a new SQL database instance.
func NewSQLDatabase(conn *sql.DB) *SQLDatabase {
	return &SQLDatabase{conn: conn}
}

// Ping checks database connectivity.
func (db *SQLDatabase) Ping(ctx context.Context) error {
	return db.conn.PingContext(ctx)
}

// === Account Operations ===

// GetAccountByID retrieves an account by ID.
func (db *SQLDatabase) GetAccountByID(ctx context.Context, accountID string) (*account.Account, error) {
	acc := &account.Account{}
	err := db.conn.QueryRowContext(ctx, `
		SELECT account_id, provider, provider_user_id, username, email, avatar_url, created_at
		FROM accounts WHERE account_id = $1
	`, accountID).Scan(&acc.AccountID, &acc.Provider, &acc.ProviderUserID, &acc.Username, &acc.Email, &acc.AvatarURL, &acc.CreatedAt)

	if err == sql.ErrNoRows {
		return nil, sql.ErrNoRows
	}
	if err != nil {
		return nil, err
	}
	return acc, nil
}

// CreateAccount creates a new account.
func (db *SQLDatabase) CreateAccount(ctx context.Context, acc *account.Account) error {
	_, err := db.conn.ExecContext(ctx, `
		INSERT INTO accounts (account_id, provider, provider_user_id, username, email, avatar_url, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, acc.AccountID, acc.Provider, acc.ProviderUserID, acc.Username, acc.Email, acc.AvatarURL, acc.CreatedAt)
	return err
}

// UpdateAccount updates an account.
func (db *SQLDatabase) UpdateAccount(ctx context.Context, acc *account.Account) error {
	_, err := db.conn.ExecContext(ctx, `
		UPDATE accounts
		SET email = $2, updated_at = NOW()
		WHERE account_id = $1
	`, acc.AccountID, acc.Email)
	return err
}

// GetAccountByProvider retrieves an account by provider and provider user ID.
func (db *SQLDatabase) GetAccountByProvider(ctx context.Context, provider, providerUserID string) (*account.Account, error) {
	acc := &account.Account{}
	err := db.conn.QueryRowContext(ctx, `
		SELECT account_id, provider, provider_user_id, username, email, avatar_url, created_at
		FROM accounts WHERE provider = $1 AND provider_user_id = $2
	`, provider, providerUserID).Scan(&acc.AccountID, &acc.Provider, &acc.ProviderUserID, &acc.Username, &acc.Email, &acc.AvatarURL, &acc.CreatedAt)

	if err == sql.ErrNoRows {
		return nil, sql.ErrNoRows
	}
	if err != nil {
		return nil, err
	}
	return acc, nil
}

// === Workspace Operations ===

// GetWorkspaceByID retrieves a workspace by ID.
func (db *SQLDatabase) GetWorkspaceByID(ctx context.Context, workspaceID string) (*workspace.Workspace, error) {
	ws := &workspace.Workspace{}
	err := db.conn.QueryRowContext(ctx, `
		SELECT workspace_id, account_id, runner_id, repo_url, ref, adapter_type, adapter_config,
		       desired_state, actual_state, working_dir, env_vars, labels, resource_hints,
		       created_at, updated_at, started_at, stopped_at
		FROM workspaces WHERE workspace_id = $1
	`, workspaceID).Scan(
		&ws.WorkspaceID, &ws.AccountID, &ws.RunnerID, &ws.RepoURL, &ws.Ref, &ws.AdapterType, &ws.AdapterConfig,
		&ws.DesiredState, &ws.ActualState, &ws.WorkingDir, &ws.EnvVars, &ws.Labels, &ws.ResourceHints,
		&ws.CreatedAt, &ws.UpdatedAt, &ws.StartedAt, &ws.StoppedAt,
	)

	if err == sql.ErrNoRows {
		return nil, sql.ErrNoRows
	}
	if err != nil {
		return nil, err
	}
	return ws, nil
}

// CreateWorkspace creates a new workspace.
func (db *SQLDatabase) CreateWorkspace(ctx context.Context, ws *workspace.Workspace) error {
	_, err := db.conn.ExecContext(ctx, `
		INSERT INTO workspaces
		(workspace_id, account_id, repo_url, ref, adapter_type, adapter_config, desired_state, actual_state,
		 working_dir, env_vars, labels, resource_hints, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
	`, ws.WorkspaceID, ws.AccountID, ws.RepoURL, ws.Ref, ws.AdapterType, ws.AdapterConfig,
		ws.DesiredState, ws.ActualState, ws.WorkingDir, ws.EnvVars, ws.Labels, ws.ResourceHints,
		ws.CreatedAt, ws.UpdatedAt)
	return err
}

// UpdateWorkspace updates a workspace.
func (db *SQLDatabase) UpdateWorkspace(ctx context.Context, ws *workspace.Workspace) error {
	_, err := db.conn.ExecContext(ctx, `
		UPDATE workspaces
		SET runner_id = $2, desired_state = $3, actual_state = $4, updated_at = $5, started_at = $6, stopped_at = $7
		WHERE workspace_id = $1
	`, ws.WorkspaceID, ws.RunnerID, ws.DesiredState, ws.ActualState, ws.UpdatedAt, ws.StartedAt, ws.StoppedAt)
	return err
}

// ListWorkspacesByAccountID lists all workspaces for an account.
func (db *SQLDatabase) ListWorkspacesByAccountID(ctx context.Context, accountID string) ([]*workspace.Workspace, error) {
	rows, err := db.conn.QueryContext(ctx, `
		SELECT workspace_id, account_id, runner_id, repo_url, ref, adapter_type, adapter_config,
		       desired_state, actual_state, working_dir, env_vars, labels, resource_hints,
		       created_at, updated_at, started_at, stopped_at
		FROM workspaces WHERE account_id = $1 ORDER BY created_at DESC
	`, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var workspaces []*workspace.Workspace
	for rows.Next() {
		ws := &workspace.Workspace{}
		err := rows.Scan(
			&ws.WorkspaceID, &ws.AccountID, &ws.RunnerID, &ws.RepoURL, &ws.Ref, &ws.AdapterType, &ws.AdapterConfig,
			&ws.DesiredState, &ws.ActualState, &ws.WorkingDir, &ws.EnvVars, &ws.Labels, &ws.ResourceHints,
			&ws.CreatedAt, &ws.UpdatedAt, &ws.StartedAt, &ws.StoppedAt,
		)
		if err != nil {
			return nil, err
		}
		workspaces = append(workspaces, ws)
	}
	return workspaces, rows.Err()
}

// ListWorkspacesByRunnerID lists all workspaces for a runner.
func (db *SQLDatabase) ListWorkspacesByRunnerID(ctx context.Context, runnerID string) ([]*workspace.Workspace, error) {
	rows, err := db.conn.QueryContext(ctx, `
		SELECT workspace_id, account_id, runner_id, repo_url, ref, adapter_type, adapter_config,
		       desired_state, actual_state, working_dir, env_vars, labels, resource_hints,
		       created_at, updated_at, started_at, stopped_at
		FROM workspaces WHERE runner_id = $1 ORDER BY created_at DESC
	`, runnerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var workspaces []*workspace.Workspace
	for rows.Next() {
		ws := &workspace.Workspace{}
		err := rows.Scan(
			&ws.WorkspaceID, &ws.AccountID, &ws.RunnerID, &ws.RepoURL, &ws.Ref, &ws.AdapterType, &ws.AdapterConfig,
			&ws.DesiredState, &ws.ActualState, &ws.WorkingDir, &ws.EnvVars, &ws.Labels, &ws.ResourceHints,
			&ws.CreatedAt, &ws.UpdatedAt, &ws.StartedAt, &ws.StoppedAt,
		)
		if err != nil {
			return nil, err
		}
		workspaces = append(workspaces, ws)
	}
	return workspaces, rows.Err()
}

// === Instruction Operations ===

// CreateInstruction creates a new instruction.
func (db *SQLDatabase) CreateInstruction(ctx context.Context, instr *workspace.Instruction) error {
	_, err := db.conn.ExecContext(ctx, `
		INSERT INTO workspace_instructions
		(instruction_id, workspace_id, runner_id, action, payload, status, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, instr.InstructionID, instr.WorkspaceID, instr.RunnerID, instr.Action, instr.Payload, instr.Status, instr.CreatedAt)
	return err
}

// GetInstructionByID retrieves an instruction by ID.
func (db *SQLDatabase) GetInstructionByID(ctx context.Context, instructionID string) (*workspace.Instruction, error) {
	instr := &workspace.Instruction{}
	err := db.conn.QueryRowContext(ctx, `
		SELECT instruction_id, workspace_id, runner_id, action, payload, status, error_message, created_at, completed_at
		FROM workspace_instructions WHERE instruction_id = $1
	`, instructionID).Scan(
		&instr.InstructionID, &instr.WorkspaceID, &instr.RunnerID, &instr.Action, &instr.Payload,
		&instr.Status, &instr.ErrorMessage, &instr.CreatedAt, &instr.CompletedAt,
	)

	if err == sql.ErrNoRows {
		return nil, sql.ErrNoRows
	}
	if err != nil {
		return nil, err
	}
	return instr, nil
}

// UpdateInstructionStatus updates an instruction's status.
func (db *SQLDatabase) UpdateInstructionStatus(ctx context.Context, instructionID, status, errorMsg string) error {
	now := time.Now()
	_, err := db.conn.ExecContext(ctx, `
		UPDATE workspace_instructions
		SET status = $2, error_message = $3, completed_at = $4
		WHERE instruction_id = $1
	`, instructionID, status, errorMsg, now)
	return err
}

// GetPendingInstructionsForRunner gets all pending instructions for a runner.
func (db *SQLDatabase) GetPendingInstructionsForRunner(ctx context.Context, runnerID string) ([]*runner.Instruction, error) {
	rows, err := db.conn.QueryContext(ctx, `
		SELECT instruction_id, workspace_id, action, payload
		FROM workspace_instructions
		WHERE runner_id = $1 AND status = 'pending'
		ORDER BY created_at ASC
	`, runnerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var instructions []*runner.Instruction
	for rows.Next() {
		instr := &runner.Instruction{}
		err := rows.Scan(&instr.InstructionID, &instr.WorkspaceID, &instr.Action, &instr.Payload)
		if err != nil {
			return nil, err
		}
		instructions = append(instructions, instr)
	}
	return instructions, rows.Err()
}

// ListInstructionsForWorkspace lists all instructions for a workspace.
func (db *SQLDatabase) ListInstructionsForWorkspace(ctx context.Context, workspaceID string) ([]*workspace.Instruction, error) {
	rows, err := db.conn.QueryContext(ctx, `
		SELECT instruction_id, workspace_id, runner_id, action, payload, status, error_message, created_at, completed_at
		FROM workspace_instructions WHERE workspace_id = $1
		ORDER BY created_at DESC
	`, workspaceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var instructions []*workspace.Instruction
	for rows.Next() {
		instr := &workspace.Instruction{}
		err := rows.Scan(
			&instr.InstructionID, &instr.WorkspaceID, &instr.RunnerID, &instr.Action, &instr.Payload,
			&instr.Status, &instr.ErrorMessage, &instr.CreatedAt, &instr.CompletedAt,
		)
		if err != nil {
			return nil, err
		}
		instructions = append(instructions, instr)
	}
	return instructions, rows.Err()
}

// === Runner Operations ===

// GetRunnerByID retrieves a runner by ID.
func (db *SQLDatabase) GetRunnerByID(ctx context.Context, runnerID string) (*runner.Runner, error) {
	r := &runner.Runner{}
	err := db.conn.QueryRowContext(ctx, `
		SELECT runner_id, name, status, os, arch, last_heartbeat, public_key, registered_at, updated_at
		FROM runners WHERE runner_id = $1
	`, runnerID).Scan(
		&r.RunnerID, &r.Name, &r.Status, &r.OS, &r.Arch, &r.LastHeartbeat, &r.PublicKey, &r.RegisteredAt, &r.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, sql.ErrNoRows
	}
	if err != nil {
		return nil, err
	}
	return r, nil
}

// CreateRunner creates a new runner.
func (db *SQLDatabase) CreateRunner(ctx context.Context, r *runner.Runner) error {
	_, err := db.conn.ExecContext(ctx, `
		INSERT INTO runners (runner_id, name, status, os, arch, public_key, registered_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, r.RunnerID, r.Name, r.Status, r.OS, r.Arch, r.PublicKey, r.RegisteredAt, r.UpdatedAt)
	return err
}

// UpdateRunner updates a runner.
func (db *SQLDatabase) UpdateRunner(ctx context.Context, r *runner.Runner) error {
	_, err := db.conn.ExecContext(ctx, `
		UPDATE runners
		SET name = $2, status = $3, os = $4, arch = $5, last_heartbeat = $6, public_key = $7, updated_at = $8
		WHERE runner_id = $1
	`, r.RunnerID, r.Name, r.Status, r.OS, r.Arch, r.LastHeartbeat, r.PublicKey, r.UpdatedAt)
	return err
}

// ListRunners lists all runners.
func (db *SQLDatabase) ListRunners(ctx context.Context) ([]*runner.Runner, error) {
	rows, err := db.conn.QueryContext(ctx, `
		SELECT runner_id, name, status, os, arch, last_heartbeat, public_key, registered_at, updated_at
		FROM runners ORDER BY registered_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var runners []*runner.Runner
	for rows.Next() {
		r := &runner.Runner{}
		err := rows.Scan(&r.RunnerID, &r.Name, &r.Status, &r.OS, &r.Arch, &r.LastHeartbeat, &r.PublicKey, &r.RegisteredAt, &r.UpdatedAt)
		if err != nil {
			return nil, err
		}
		runners = append(runners, r)
	}
	return runners, rows.Err()
}

// === Runner Capability Operations ===

// GetRunnerCapabilities retrieves all capabilities for a runner.
func (db *SQLDatabase) GetRunnerCapabilities(ctx context.Context, runnerID string) ([]runner.RunnerCapability, error) {
	rows, err := db.conn.QueryContext(ctx, `
		SELECT runner_id, adapter_type, version, metadata
		FROM runner_capabilities WHERE runner_id = $1
	`, runnerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var capabilities []runner.RunnerCapability
	for rows.Next() {
		cap := runner.RunnerCapability{}
		err := rows.Scan(&cap.RunnerID, &cap.AdapterType, &cap.Version, &cap.Metadata)
		if err != nil {
			return nil, err
		}
		capabilities = append(capabilities, cap)
	}
	return capabilities, rows.Err()
}

// CreateRunnerCapability creates a new runner capability.
func (db *SQLDatabase) CreateRunnerCapability(ctx context.Context, cap *runner.RunnerCapability) error {
	_, err := db.conn.ExecContext(ctx, `
		INSERT INTO runner_capabilities (runner_id, adapter_type, version, metadata)
		VALUES ($1, $2, $3, $4)
	`, cap.RunnerID, cap.AdapterType, cap.Version, cap.Metadata)
	return err
}

// DeleteRunnerCapabilities deletes all capabilities for a runner.
func (db *SQLDatabase) DeleteRunnerCapabilities(ctx context.Context, runnerID string) error {
	_, err := db.conn.ExecContext(ctx, `
		DELETE FROM runner_capabilities WHERE runner_id = $1
	`, runnerID)
	return err
}

// === Heartbeat Operations ===

// CreateRunnerHeartbeat logs a runner heartbeat.
func (db *SQLDatabase) CreateRunnerHeartbeat(ctx context.Context, runnerID string, data json.RawMessage) error {
	heartbeatID := fmt.Sprintf("hb_%d", time.Now().UnixNano())
	_, err := db.conn.ExecContext(ctx, `
		INSERT INTO runner_heartbeats (heartbeat_id, runner_id, workspace_updates, instruction_results, timestamp)
		VALUES ($1, $2, $3, $4, NOW())
	`, heartbeatID, runnerID, data, data)
	return err
}

// GetRunnerHeartbeats retrieves recent heartbeats for a runner.
func (db *SQLDatabase) GetRunnerHeartbeats(ctx context.Context, runnerID string, limit int) ([]json.RawMessage, error) {
	rows, err := db.conn.QueryContext(ctx, `
		SELECT workspace_updates FROM runner_heartbeats
		WHERE runner_id = $1 ORDER BY timestamp DESC LIMIT $2
	`, runnerID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var heartbeats []json.RawMessage
	for rows.Next() {
		var data json.RawMessage
		err := rows.Scan(&data)
		if err != nil {
			return nil, err
		}
		heartbeats = append(heartbeats, data)
	}
	return heartbeats, rows.Err()
}
