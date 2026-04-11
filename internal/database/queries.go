package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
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

// GetAccountByID retrieves an account by ID (UUID).
func (db *SQLDatabase) GetAccountByID(ctx context.Context, accountID string) (*Account, error) {
	acc := &Account{}
	err := db.conn.QueryRowContext(ctx, `
		SELECT id, provider, provider_id, provider_user_id, username, email, avatar_url, oauth_token, token_expires_at, created_at, updated_at
		FROM accounts WHERE id = $1
	`, accountID).Scan(
		&acc.ID,
		&acc.Provider,
		&acc.ProviderID,
		&acc.ProviderUserID,
		&acc.Username,
		&acc.Email,
		&acc.AvatarURL,
		&acc.OAuthToken,
		&acc.TokenExpiresAt,
		&acc.CreatedAt,
		&acc.UpdatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, sql.ErrNoRows
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get account by id: %w", err)
	}
	return acc, nil
}

// GetAccountByProviderID retrieves an account by provider and provider ID.
func (db *SQLDatabase) GetAccountByProviderID(ctx context.Context, provider string, providerID interface{}) (*Account, error) {
	acc := &Account{}
	providerIDStr := fmt.Sprintf("%v", providerID)
	err := db.conn.QueryRowContext(ctx, `
		SELECT id, provider, provider_id, provider_user_id, username, email, avatar_url, oauth_token, token_expires_at, created_at, updated_at
		FROM accounts WHERE provider = $1 AND provider_id = $2
	`, provider, providerIDStr).Scan(
		&acc.ID,
		&acc.Provider,
		&acc.ProviderID,
		&acc.ProviderUserID,
		&acc.Username,
		&acc.Email,
		&acc.AvatarURL,
		&acc.OAuthToken,
		&acc.TokenExpiresAt,
		&acc.CreatedAt,
		&acc.UpdatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, sql.ErrNoRows
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get account by provider id: %w", err)
	}
	return acc, nil
}

// GetAccountByGitHubID retrieves an account by GitHub ID (deprecated; use GetAccountByProviderID).
func (db *SQLDatabase) GetAccountByGitHubID(ctx context.Context, githubID int64) (*Account, error) {
	return db.GetAccountByProviderID(ctx, "github", githubID)
}

// CreateAccount creates a new account.
func (db *SQLDatabase) CreateAccount(ctx context.Context, acc *Account) error {
	_, err := db.conn.ExecContext(ctx, `
		INSERT INTO accounts (id, provider, provider_id, provider_user_id, username, email, avatar_url, oauth_token, token_expires_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`, acc.ID, acc.Provider, acc.ProviderID, acc.ProviderUserID, acc.Username, acc.Email, acc.AvatarURL, acc.OAuthToken, acc.TokenExpiresAt, acc.CreatedAt, acc.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to create account: %w", err)
	}
	return nil
}

// UpdateAccount updates an existing account.
func (db *SQLDatabase) UpdateAccount(ctx context.Context, acc *Account) error {
	_, err := db.conn.ExecContext(ctx, `
		UPDATE accounts
		SET provider = $2, provider_id = $3, provider_user_id = $4, username = $5, email = $6, avatar_url = $7, oauth_token = $8, token_expires_at = $9, updated_at = $10
		WHERE id = $1
	`, acc.ID, acc.Provider, acc.ProviderID, acc.ProviderUserID, acc.Username, acc.Email, acc.AvatarURL, acc.OAuthToken, acc.TokenExpiresAt, acc.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to update account: %w", err)
	}
	return nil
}

// === Workspace Operations ===

// GetWorkspaceByID retrieves a workspace by ID.
func (db *SQLDatabase) GetWorkspaceByID(ctx context.Context, workspaceID string) (*Workspace, error) {
	ws := &Workspace{}
	err := db.conn.QueryRowContext(ctx, `
		SELECT id, account_id, source_type, source_config, adapter_type, runtime_config,
		       desired_state, actual_state, runner_id, connection_url, created_at, updated_at
		FROM workspaces WHERE id = $1
	`, workspaceID).Scan(
		&ws.ID,
		&ws.AccountID,
		&ws.SourceType,
		&ws.SourceConfig,
		&ws.AdapterType,
		&ws.RuntimeConfig,
		&ws.DesiredState,
		&ws.ActualState,
		&ws.RunnerID,
		&ws.ConnectionURL,
		&ws.CreatedAt,
		&ws.UpdatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, sql.ErrNoRows
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get workspace by id: %w", err)
	}
	return ws, nil
}

// CreateWorkspace creates a new workspace.
func (db *SQLDatabase) CreateWorkspace(ctx context.Context, ws *Workspace) error {
	_, err := db.conn.ExecContext(ctx, `
		INSERT INTO workspaces (id, account_id, source_type, source_config, adapter_type, runtime_config,
		                         desired_state, actual_state, runner_id, connection_url, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`, ws.ID, ws.AccountID, ws.SourceType, ws.SourceConfig, ws.AdapterType, ws.RuntimeConfig,
		ws.DesiredState, ws.ActualState, ws.RunnerID, ws.ConnectionURL, ws.CreatedAt, ws.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to create workspace: %w", err)
	}
	return nil
}

// UpdateWorkspace updates an existing workspace.
func (db *SQLDatabase) UpdateWorkspace(ctx context.Context, ws *Workspace) error {
	_, err := db.conn.ExecContext(ctx, `
		UPDATE workspaces
		SET desired_state = $2, actual_state = $3, runner_id = $4, connection_url = $5, runtime_config = $6, updated_at = $7
		WHERE id = $1
	`, ws.ID, ws.DesiredState, ws.ActualState, ws.RunnerID, ws.ConnectionURL, ws.RuntimeConfig, ws.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to update workspace: %w", err)
	}
	return nil
}

// DeleteWorkspace deletes a workspace.
func (db *SQLDatabase) DeleteWorkspace(ctx context.Context, workspaceID string) error {
	_, err := db.conn.ExecContext(ctx, `DELETE FROM workspaces WHERE id = $1`, workspaceID)
	if err != nil {
		return fmt.Errorf("failed to delete workspace: %w", err)
	}
	return nil
}

// ListWorkspacesByAccountID lists all workspaces for an account.
func (db *SQLDatabase) ListWorkspacesByAccountID(ctx context.Context, accountID string) ([]*Workspace, error) {
	rows, err := db.conn.QueryContext(ctx, `
		SELECT id, account_id, source_type, source_config, adapter_type, runtime_config,
		       desired_state, actual_state, runner_id, connection_url, created_at, updated_at
		FROM workspaces WHERE account_id = $1 ORDER BY created_at DESC
	`, accountID)

	if err != nil {
		return nil, fmt.Errorf("failed to list workspaces: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var workspaces []*Workspace
	for rows.Next() {
		ws := &Workspace{}
		if scanErr := rows.Scan(
			&ws.ID,
			&ws.AccountID,
			&ws.SourceType,
			&ws.SourceConfig,
			&ws.AdapterType,
			&ws.RuntimeConfig,
			&ws.DesiredState,
			&ws.ActualState,
			&ws.RunnerID,
			&ws.ConnectionURL,
			&ws.CreatedAt,
			&ws.UpdatedAt,
		); scanErr != nil {
			return nil, fmt.Errorf("failed to scan workspace: %w", scanErr)
		}
		workspaces = append(workspaces, ws)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating workspaces: %w", err)
	}

	return workspaces, nil
}

// ListWorkspacesByRunnerID lists all workspaces assigned to a runner.
func (db *SQLDatabase) ListWorkspacesByRunnerID(ctx context.Context, runnerID string) ([]*Workspace, error) {
	rows, err := db.conn.QueryContext(ctx, `
		SELECT id, account_id, source_type, source_config, adapter_type, runtime_config,
		       desired_state, actual_state, runner_id, connection_url, created_at, updated_at
		FROM workspaces WHERE runner_id = $1 ORDER BY created_at DESC
	`, runnerID)

	if err != nil {
		return nil, fmt.Errorf("failed to list workspaces: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var workspaces []*Workspace
	for rows.Next() {
		ws := &Workspace{}
		if scanErr := rows.Scan(
			&ws.ID,
			&ws.AccountID,
			&ws.SourceType,
			&ws.SourceConfig,
			&ws.AdapterType,
			&ws.RuntimeConfig,
			&ws.DesiredState,
			&ws.ActualState,
			&ws.RunnerID,
			&ws.ConnectionURL,
			&ws.CreatedAt,
			&ws.UpdatedAt,
		); scanErr != nil {
			return nil, fmt.Errorf("failed to scan workspace: %w", scanErr)
		}
		workspaces = append(workspaces, ws)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating workspaces: %w", err)
	}

	return workspaces, nil
}

// === Runner Operations ===

// GetRunnerByID retrieves a runner by ID (UUID).
func (db *SQLDatabase) GetRunnerByID(ctx context.Context, runnerID string) (*Runner, error) {
	runner := &Runner{}
	err := db.conn.QueryRowContext(ctx, `
		SELECT id, runner_id, status, last_heartbeat_at, max_concurrent_workspaces, tags,
		       runner_secret_hash, cert_fingerprint, public_key, created_at, updated_at
		FROM runners WHERE id = $1
	`, runnerID).Scan(
		&runner.ID,
		&runner.RunnerID,
		&runner.Status,
		&runner.LastHeartbeatAt,
		&runner.MaxConcurrentWorkspaces,
		&runner.Tags,
		&runner.RunnerSecretHash,
		&runner.CertFingerprint,
		&runner.PublicKey,
		&runner.CreatedAt,
		&runner.UpdatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, sql.ErrNoRows
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get runner by id: %w", err)
	}
	return runner, nil
}

// GetRunnerByRunnerID retrieves a runner by its user-assigned runner_id.
func (db *SQLDatabase) GetRunnerByRunnerID(ctx context.Context, userRunnerID string) (*Runner, error) {
	runner := &Runner{}
	err := db.conn.QueryRowContext(ctx, `
		SELECT id, runner_id, status, last_heartbeat_at, max_concurrent_workspaces, tags,
		       runner_secret_hash, cert_fingerprint, public_key, created_at, updated_at
		FROM runners WHERE runner_id = $1
	`, userRunnerID).Scan(
		&runner.ID,
		&runner.RunnerID,
		&runner.Status,
		&runner.LastHeartbeatAt,
		&runner.MaxConcurrentWorkspaces,
		&runner.Tags,
		&runner.RunnerSecretHash,
		&runner.CertFingerprint,
		&runner.PublicKey,
		&runner.CreatedAt,
		&runner.UpdatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, sql.ErrNoRows
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get runner by runner_id: %w", err)
	}
	return runner, nil
}

// CreateRunner creates a new runner.
func (db *SQLDatabase) CreateRunner(ctx context.Context, r *Runner) error {
	_, err := db.conn.ExecContext(ctx, `
		INSERT INTO runners (id, runner_id, status, last_heartbeat_at, max_concurrent_workspaces, tags,
		                      runner_secret_hash, cert_fingerprint, public_key, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`, r.ID, r.RunnerID, r.Status, r.LastHeartbeatAt, r.MaxConcurrentWorkspaces, r.Tags,
		r.RunnerSecretHash, r.CertFingerprint, r.PublicKey, r.CreatedAt, r.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to create runner: %w", err)
	}
	return nil
}

// UpdateRunner updates an existing runner.
func (db *SQLDatabase) UpdateRunner(ctx context.Context, r *Runner) error {
	_, err := db.conn.ExecContext(ctx, `
		UPDATE runners
		SET status = $2, last_heartbeat_at = $3, max_concurrent_workspaces = $4, tags = $5, updated_at = $6
		WHERE id = $1
	`, r.ID, r.Status, r.LastHeartbeatAt, r.MaxConcurrentWorkspaces, r.Tags, r.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to update runner: %w", err)
	}
	return nil
}

// ListRunners lists all runners.
func (db *SQLDatabase) ListRunners(ctx context.Context) ([]*Runner, error) {
	rows, err := db.conn.QueryContext(ctx, `
		SELECT id, runner_id, status, last_heartbeat_at, max_concurrent_workspaces, tags,
		       runner_secret_hash, cert_fingerprint, public_key, created_at, updated_at
		FROM runners ORDER BY created_at DESC
	`)

	if err != nil {
		return nil, fmt.Errorf("failed to list runners: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var runners []*Runner
	for rows.Next() {
		runner := &Runner{}
		if scanErr := rows.Scan(
			&runner.ID,
			&runner.RunnerID,
			&runner.Status,
			&runner.LastHeartbeatAt,
			&runner.MaxConcurrentWorkspaces,
			&runner.Tags,
			&runner.RunnerSecretHash,
			&runner.CertFingerprint,
			&runner.PublicKey,
			&runner.CreatedAt,
			&runner.UpdatedAt,
		); scanErr != nil {
			return nil, fmt.Errorf("failed to scan runner: %w", scanErr)
		}
		runners = append(runners, runner)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating runners: %w", err)
	}

	return runners, nil
}

// GetAvailableRunners returns runners that are online and have capacity.
func (db *SQLDatabase) GetAvailableRunners(ctx context.Context) ([]*Runner, error) {
	rows, err := db.conn.QueryContext(ctx, `
		SELECT r.id, r.runner_id, r.status, r.last_heartbeat_at, r.max_concurrent_workspaces, r.tags,
		       r.runner_secret_hash, r.cert_fingerprint, r.public_key, r.created_at, r.updated_at
		FROM runners r
		WHERE r.status = 'online'
		  AND (SELECT COUNT(*) FROM workspaces WHERE runner_id = r.id) < r.max_concurrent_workspaces
		ORDER BY created_at ASC
	`)

	if err != nil {
		return nil, fmt.Errorf("failed to get available runners: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var runners []*Runner
	for rows.Next() {
		runner := &Runner{}
		if scanErr := rows.Scan(
			&runner.ID,
			&runner.RunnerID,
			&runner.Status,
			&runner.LastHeartbeatAt,
			&runner.MaxConcurrentWorkspaces,
			&runner.Tags,
			&runner.RunnerSecretHash,
			&runner.CertFingerprint,
			&runner.PublicKey,
			&runner.CreatedAt,
			&runner.UpdatedAt,
		); scanErr != nil {
			return nil, fmt.Errorf("failed to scan runner: %w", scanErr)
		}
		runners = append(runners, runner)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating available runners: %w", err)
	}

	return runners, nil
}
