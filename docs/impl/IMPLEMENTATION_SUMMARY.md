# Multi-Provider Authentication Implementation

## Architecture Overview

The authentication system provides a unified interface for multiple OAuth providers (GitHub, GitLab, Azure DevOps) while keeping core control-plane logic provider-agnostic.

## Architecture Components

### 1. `internal/auth/provider.go` (Provider Interface)
**Purpose**: Define the provider abstraction and manager

**Key Components**:
- `ProviderType` enum: github, gitlab, azure
- `UserIdentity` struct: provider-independent user representation
- `RepositoryPermission` struct: normalized permission model
- `RepoProvider` interface: unified OAuth API
- `Manager` type: routes to correct provider

**Design**: 
- Eliminates provider coupling in core logic
- New providers added by implementing interface
- Consistent behavior across all providers

#### 2. `internal/auth/errors.go` (Error Definitions)
**Purpose**: Centralized error types for auth package

**Errors**:
- `ErrProviderNotFound`: Provider not configured
- `ErrInvalidToken`: Session token invalid
- `ErrTokenExpired`: Session token expired
- `ErrCodeExchange`: OAuth code exchange failed
- `ErrUserFetch`: Failed to get user info
- `ErrRepositoryAccessCheck`: Repository permission check failed
- `ErrUnauthorized`: User lacks required access

#### 3. `internal/auth/gitlab.go` (GitLab Provider)
**Purpose**: Implement OAuth for GitLab

**Implementation Details**:
- Supports self-hosted GitLab via configurable baseURL
- Uses GitLab API v4
- Permission levels mapped to Push/Pull/Admin
- Handles authorization code grant

#### 4. `internal/auth/azure.go` (Azure DevOps Provider)
**Purpose**: Implement OAuth for Azure DevOps

**Implementation Details**:
- Custom OAuth flow (different from GitHub/GitLab)
- Uses Azure DevOps REST API
- Simplified permission model (read check only)
- Basic auth with PAT support

#### 5. `internal/api/middleware.go` (Context Middleware)
**Purpose**: Provider and auth middleware for HTTP handlers

**Key Functions**:
- `ProviderMiddleware()`: Injects provider manager into context
- `AuthMiddleware()`: Validates session tokens
- `GetProvider()`, `GetProviderToken()`, `GetSessionToken()`: Context extraction helpers
- `TokenStore` interface: Abstract token persistence
- `InMemoryTokenStore`: Simple single-node implementation

#### 6. `docs/MULTI_PROVIDER_AUTH.md` (Architecture Documentation)
**Purpose**: Comprehensive guide to the authentication system

**Sections**:
- Architecture overview
- Schema changes
- Migration path
- OAuth token handling
- Authorization checks
- Statelessness guarantee
- Testing recommendations
- Future enhancements

### Modified Files

#### 1. `internal/auth/github.go` (GitHub Provider Implementation)
**Purpose**: Implement OAuth for GitHub

**Implementation**:
- `GitHubProvider` implementing `RepoProvider`
- OAuth2 code exchange with server-side token handling
- User info retrieval from GitHub API
- Repository permission checking
- Uses context throughout for cancellation

#### 2. `internal/auth/token.go` (Session Token)
**Purpose**: Provider-agnostic session token representation

**Fields**:
- `Token`: Control plane-generated session token
- `Provider`: Provider type (github, gitlab, azure)
- `ProviderUserID`: Provider-specific user identifier
- `ExpiresAt`: Session expiration time
- `CreatedAt`: Session creation time
- `ProviderToken`: Short-lived provider token for post-auth API calls
- `ProviderTokenExp`: Provider token expiration time

#### 3. `internal/config/config.go` (Multi-Provider Configuration)
**Purpose**: Configuration for all supported OAuth providers

**Configuration Fields**:

GitHub OAuth:
- `GitHubClientID`, `GitHubClientSecret`, `GitHubRedirectURL`

GitLab OAuth:
- `GitLabClientID`, `GitLabClientSecret`, `GitLabRedirectURL`
- `GitLabBaseURL`: URL for self-hosted GitLab (default: https://gitlab.com)

Azure DevOps OAuth:
- `AzureClientID`, `AzureClientSecret`, `AzureRedirectURL`

Each provider is optional and independently configurable.

#### 4. `internal/database/models.go` (Provider-Agnostic Models)
**Purpose**: Database models supporting multiple providers

**User Model**:
- `Provider`: Provider type identifier
- `ProviderUserID`: User identifier from provider (not username)
- `Username`: Human-readable username
- `Email`: Email address
- `Name`: Display name
- `PreferredRegion`: Workspace execution region preference

**Workspace Model**:
- `OwnerProvider`: Provider type of workspace creator
- `OwnerProviderID`: Provider user ID of creator
- `RepoProvider`: Provider type of repository
- `RepoOwner`: Owner/org on the provider
- `RepoName`: Repository name on the provider
- Additional fields for configuration and state

#### 5. `internal/database/migrate.go` (Provider Migration)
**Purpose**: Database schema updates for multi-provider support

**Migration 003**:
- Adds `provider` column to users table (default: "github")
- Adds `provider_user_id`, `username`, `email`, `name` columns to users
- Adds `owner_provider`, `owner_provider_id`, `repo_provider` columns to workspaces
- Unique constraint on (provider, provider_user_id)
- Indexes for efficient provider-based lookups
- Automatic data migration for existing users

Migration is idempotent (safe to re-run) and backward-compatible (adds columns with defaults).

#### 6. `internal/api/handler.go` (Multi-Provider Routes)
**Purpose**: HTTP handlers for multi-provider OAuth

**Routes**:
- `GET /api/v1/auth/{provider}/login`: Initiate OAuth flow for provider
- `GET /api/v1/auth/{provider}/callback`: Handle OAuth callback

Supports: `github`, `gitlab`, `azure`

**Legacy Routes** (for backward compatibility):
- `POST /api/v1/auth/github/login`: GitHub login
- `GET /api/v1/auth/github/callback`: GitHub callback

**Response Format**:
```json
{
    "token": "session_token_hex",
    "provider": "github|gitlab|azure",
    "username": "user",
    "expires_at": "2025-01-01T00:00:00Z",
    "provider_user_id": "12345"
}
```

## Design Rules Compliance

### 1. GitHub NOT Baked Into Core
✅ **Achieved**: `RepoProvider` interface with multiple implementations
- GitHub is one provider among three
- Core logic uses `RepoProvider`, not GitHub APIs
- New providers added by implementing interface

### 2. Core Logic Provider-Agnostic
✅ **Achieved**: Handler and middleware accept `RepoProvider`
- No GitHub-specific code in handlers
- All providers unified via `UserIdentity`
- Authorization checks identical for all providers

### 3. OAuth Provider-Specific, Downstream Unified
✅ **Achieved**: 
- OAuth: Provider-specific (each file handles its OAuth flow)
- Downstream: Unified `UserIdentity` and `RepositoryPermission`
- Short-lived tokens: Never persisted

### 4. Internal Auth Uses Short-Lived Tokens
✅ **Achieved**: 
- Provider tokens not stored in database
- Session tokens generated by control-plane
- Post-auth API calls use short-lived provider token
- All tokens expire (configurable, default 1 hour)

### 5. Authorization Only When Needed  
✅ **Achieved**: Authorization checks happen:
- ✓ At workspace creation (permission snapshot)
- ✗ NOT on every API request
- ✗ NOT in middleware (avoided performance drain)

### 6. Minimal Database Migrations
✅ **Achieved**: 
- Single migration (003) adds needed columns
- No dropping of existing columns (backward compatible)
- Existing data automatically migrated
- Future: drop old columns optional after verification period

### 7. Minimal, Incremental, Reviewable
✅ **Achieved**: 
- Each provider is independent file (review one provider at a time)
- New files focused on specific responsibility
- Modified files show clear before/after
- Changes are additive (no rewrites)
- Builds successfully and compiles cleanly

## Testing Checklist

### Unit Tests (To Be Added)
- [ ] Each provider OAuth flow (mock HTTP)
- [ ] Token generation and validation
- [ ] Migration both directions (GitHub → provider, empty → provider)
- [ ] Error handling for each provider
- [ ] Context middleware isolation

### Integration Tests (To Be Added)
- [ ] Full OAuth flow for each provider
- [ ] Session token storage/retrieval
- [ ] Multi-workspace scenarios
- [ ] Backward compatibility with GitHub-only flow
- [ ] Permission checks for mixed-provider workspaces

### Manual Testing
- [ ] `GET /api/v1/auth/github/login` → redirects to GitHub
- [ ] `GET /api/v1/auth/gitlab/login` → redirects to GitLab  
- [ ] `GET /api/v1/auth/azure/login` → redirects to Azure
- [ ] Callback handling for each provider
- [ ] Invalid provider returns 400
- [ ] Unconfigured provider returns 400
- [ ] Bearer token auth works post-login

## Rollback Plan

If issues arise:

1. **Before migration runs** (safest):
   ```bash
   # Deploy previous version, don't run --migrate
   git checkout main
   go build ./cmd/control-plane
   ./control-plane  # Existing sessions continue working
   ```

2. **After migration** (more complex):
   - New columns are safe to leave
   - Create downtime backup
   - Delete provider columns from users/workspaces
   - Restore from backup
   - Revert code changes

3. **Partial rollback** (GitHub-only):
   - Keep new code
   - Set GITHUB_CLIENT_ID, unset GITLAB_CLIENT_ID and AZURE_CLIENT_ID
   - Routes work as before (GitHub only)

## Environment Variables Reference

### GitHub (Required if using GitHub OAuth)
```bash
GITHUB_CLIENT_ID=your_github_app_id
GITHUB_CLIENT_SECRET=your_github_app_secret
GITHUB_REDIRECT_URL=http://localhost:8080/api/v1/auth/github/callback
```

### GitLab (Optional)
```bash
GITLAB_CLIENT_ID=your_gitlab_app_id
GITLAB_CLIENT_SECRET=your_gitlab_app_secret
GITLAB_REDIRECT_URL=http://localhost:8080/api/v1/auth/gitlab/callback
GITLAB_BASE_URL=https://gitlab.com  # or your GitLab instance
```

### Azure DevOps (Optional)
```bash
AZURE_CLIENT_ID=your_azure_app_id
AZURE_CLIENT_SECRET=your_azure_app_secret
AZURE_REDIRECT_URL=http://localhost:8080/api/v1/auth/azure/callback
```

### Control Plane (Unchanged)
```bash
DATABASE_DSN=postgres://localhost/quickspaces?sslmode=disable
DEBUG=false
PORT=8080
```

## Performance Implications

### Negligible Impact:
- OAuth validation: Once per session (not per request)
- Token storage: In-memory, O(1) lookup
- Database queries: Indexed on (provider, provider_user_id)

### Future Optimizations:
- Persistent token store (Redis) for multi-node
- Permission caching with TTL
- Async permission sync for revocation handling
