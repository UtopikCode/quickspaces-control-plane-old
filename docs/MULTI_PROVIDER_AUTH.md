# Multi-Provider Authentication System

The Quickspaces control plane implements a provider-agnostic authentication system supporting GitHub, GitLab, and Azure DevOps.

See [README.md](../README.md) for an overview of the system.

## Architecture Overview

### 1. Provider Abstraction (`internal/auth/provider.go`)

**New Interface: `RepoProvider`**

All providers implement a common interface:

```go
type RepoProvider interface {
	Type() ProviderType
	AuthCodeURL(state string) string
	ExchangeCode(ctx context.Context, code string) (*UserIdentity, string, error)
	GetUser(ctx context.Context, accessToken string) (*UserIdentity, error)
	CheckRepositoryAccess(ctx context.Context, accessToken, owner, repo string) (*RepositoryPermission, error)
}
```

**Key Design Decisions:**
- **Provider-agnostic identity**: `UserIdentity` normalizes user data across providers
- **Short-lived tokens only**: `ExchangeCode` returns provider tokens but they are NOT stored in the database
- **Context-aware**: All methods accept `context.Context` for cancellation and timeouts
- **Permission snapshot**: `CheckRepositoryAccess` is called only when needed (workspace creation)

### 2. Provider Manager (`internal/auth/provider.go`)

**`Manager` routes to the correct provider:**

```go
type Manager struct {
	providers map[ProviderType]RepoProvider
}
```

- Supports dynamic provider registration
- Falls back to GitHub for backward compatibility
- Stateless and thread-safe

### 3. Normalized User Identity (`internal/auth/provider.go`)

**`UserIdentity` is provider-independent:**

| Field          | Purpose                               |
|---|---|
| `Provider`     | "github", "gitlab", "azure"          |
| `ProviderUserID` | Provider's unique user ID (not username/email) |
| `Username`     | Human-readable username              |
| `Email`        | Optional email                       |
| `Name`         | Display name                         |

### 4. Session Token Refactoring (`internal/auth/token.go`)

**Old model (GitHub-specific):**
```go
type SessionToken struct {
	Token     string
	GitHubID  string
	ExpiresAt time.Time
	CreatedAt time.Time
}
```

**New model (provider-agnostic):**
```go
type SessionToken struct {
	Token            string        // Control plane session token
	Provider         ProviderType  // "github", "gitlab", "azure"
	ProviderUserID   string        // Provider's unique user ID
	ExpiresAt        time.Time     // Session expiration
	CreatedAt        time.Time     // Session creation
	ProviderToken    string        // Short-lived provider token (post-auth API calls only)
	ProviderTokenExp time.Time     // Provider token expiration
}
```

### 5. Database Schema Changes (`internal/database/migrate.go`)

**Migration 003: Multi-provider support**

**Users table:**
```sql
ALTER TABLE users ADD COLUMN IF NOT EXISTS provider VARCHAR(50) DEFAULT 'github';
ALTER TABLE users ADD COLUMN IF NOT EXISTS provider_user_id VARCHAR(255);
ALTER TABLE users ADD COLUMN IF NOT EXISTS username VARCHAR(255);
ALTER TABLE users ADD COLUMN IF NOT EXISTS email VARCHAR(255);
ALTER TABLE users ADD COLUMN IF NOT EXISTS name VARCHAR(255);
```

**Workspaces table:**
```sql
ALTER TABLE workspaces ADD COLUMN IF NOT EXISTS owner_provider VARCHAR(50) DEFAULT 'github';
ALTER TABLE workspaces ADD COLUMN IF NOT EXISTS owner_provider_id VARCHAR(255);
ALTER TABLE workspaces ADD COLUMN IF NOT EXISTS repo_provider VARCHAR(50) DEFAULT 'github';
```

**Migration Strategy:**
- Backward compatible: existing GitHub users migrated automatically
- `provider_user_id` is the primary identifier (not `github_id`)
- Unique constraint on `(provider, provider_user_id)` ensures uniqueness across providers
- Workspace references use `(owner_provider, owner_provider_id)` instead of just `owner_id`

### 6. Configuration Updates (`internal/config/config.go`)

**Multi-provider credentials:**

```go
// GitHub
GITHUB_CLIENT_ID
GITHUB_CLIENT_SECRET
GITHUB_REDIRECT_URL

// GitLab
GITLAB_CLIENT_ID
GITLAB_CLIENT_SECRET
GITLAB_REDIRECT_URL
GITLAB_BASE_URL  // For self-hosted GitLab

// Azure DevOps
AZURE_CLIENT_ID
AZURE_CLIENT_SECRET
AZURE_REDIRECT_URL
```

### 7. Provider Implementations

#### GitHub (`internal/auth/github.go`)
- **OAuth 2.0** with standard client credentials flow
- **API**: GitHub REST API v3
- **Permissions**: Checked via repository collaborator endpoints
- **Scope**: `read:user user:email repo`

#### GitLab (`internal/auth/gitlab.go`)
- **OAuth 2.0** with authorization code grant
- **API**: GitLab API v4
- **Permissions**: Project access levels (10-50)
- **Scope**: `read_api read_repository`
- **Multi-instance**: Supports self-hosted GitLab via `GITLAB_BASE_URL`

#### Azure DevOps (`internal/auth/azure.go`)
- **Custom OAuth flow** (different from GitHub/GitLab)
- **API**: Azure DevOps REST API
- **Permissions**: Simplified (Pull assumed if readable)
- **Note**: Full push/admin checks would require project role API calls

### 8. API Routes

**New Multi-Provider Endpoints:**

`GET /api/v1/auth/{provider}/login` - Initiate OAuth login
- Supports: `github`, `gitlab`, `azure`
- Redirects to provider OAuth page
- Generates CSRF state token

`GET /api/v1/auth/{provider}/callback` - Handle OAuth callback
- Receives authorization code from provider
- Exchanges for access token
- Creates control-plane session token
- Returns: `{ token, provider, username, expires_at }`

**Legacy Endpoints (Backward Compatibility):**

`POST /api/v1/auth/github/login` - GitHub login (legacy)
`GET /api/v1/auth/github/callback` - GitHub callback (legacy)

Both legacy endpoints delegate to the multi-provider system.

### 9. Middleware (`internal/api/middleware.go`)

**ProviderMiddleware**: Adds provider manager to context
```go
func ProviderMiddleware(pm *auth.Manager) func(http.Handler) http.Handler
```

**AuthMiddleware**: Validates session tokens
```go
func AuthMiddleware(tokenStore TokenStore) func(http.Handler) http.Handler
```

**TokenStore Interface**: Abstract token persistence
```go
type TokenStore interface {
	Store(ctx context.Context, token *auth.SessionToken) error
	Get(ctx context.Context, tokenStr string) (*auth.SessionToken, error)
	Delete(ctx context.Context, tokenStr string) error
}
```

**InMemoryTokenStore**: Simple implementation for single-node deployments

## API Compatibility

### Multi-Provider Endpoints

New OAuth routes support all configured providers:

`GET /api/v1/auth/{provider}/login` - Initiate OAuth
- Supports: github, gitlab, azure
- Returns: 302 redirect to provider OAuth page

`GET /api/v1/auth/{provider}/callback` - Handle OAuth callback
- Receives: authorization code from provider
- Returns: session token in JSON response

### Legacy GitHub Routes

For compatibility, GitHub-specific routes also work:

`POST /api/v1/auth/github/login` - GitHub OAuth (backward compatible)
`GET /api/v1/auth/github/callback` - GitHub OAuth callback (backward compatible)

These routes delegate to the multi-provider system.

### Session Token Response

All OAuth callbacks return:
```json
{
    "token": "session_token_hex",
    "provider": "github|gitlab|azure",
    "username": "user",
    "expires_at": "2025-01-01T00:00:00Z",
    "provider_user_id": "provider_id"
}
```

## Implementation Details

### OAuth Token Handling

**Control Plane Session Token** (stored in memory/session):
- Generated by control plane after successful OAuth
- Short-lived (1 hour default)
- Used for subsequent API calls
- Bearer token in `Authorization` header

**Provider Token** (NOT stored):
- Returned from provider OAuth
- Used only for post-auth API calls (e.g., checking repository permissions)
- Discarded after use
- Never persisted in database

### Authorization Checks

**Checked at Workspace Creation Only:**
- User provides `provider`, `repoOwner`, `repoName`
- Control plane verifies access via provider API
- Result is stored as workspace metadata (snapshot, not live)

**NOT Checked on Every Request:**
- Authorization state is read-only after creation
- Revoked provider permissions don't immediately revoke workspace access
- Future enhancement: async reconciliation for permission revocation

### Statelessness Guarantee

- No background jobs or long-lived state
- Restart-safe: session tokens can be in-memory (ephemeral)
- Authentication is always fresh (via provider APIs)
- Workspace reconciliation is unchanged

## Migration Steps for Deployment

1. **Backup database** (standard pre-deployment procedure)

2. **Deploy code changes** (includes new provider implementations)

3. **Run migrations** (`--migrate` flag or manual):
   ```bash
   control-plane --migrate
   ```

   This will:
   - Add new columns to users and workspaces
   - Migrate existing GitHub users to provider model
   - Create indexes for provider lookups

4. **Configure providers** (set environment variables):
   ```bash
   # GitHub (minimum)
   export GITHUB_CLIENT_ID=...
   export GITHUB_CLIENT_SECRET=...
   export GITHUB_REDIRECT_URL=...
   
   # GitLab (optional)
   export GITLAB_CLIENT_ID=...
   export GITLAB_CLIENT_SECRET=...
   
   # Azure (optional)
   export AZURE_CLIENT_ID=...
   export AZURE_CLIENT_SECRET=...
   ```

5. **Test authentication** for each configured provider

6. **Monitor logs** for any authentication-related errors

## Error Handling

All provider implementations handle:
- Network timeouts
- Invalid credentials
- Rate limiting (transparent to caller)
- Malformed responses
- Authorization failures (403/404 from provider)

Errors are wrapped with context:
```go
ErrCodeExchange, ErrUserFetch, ErrRepositoryAccessCheck, ErrUnauthorized
```

## Testing Recommendations

### Unit Tests:
- Provider implementations against mock HTTP responses
- Token generation and validation
- Migration idempotence

### Integration Tests:
- OAuth flow with provider sandbox/test accounts
- Session token creation and validation
- Multi-workspace scenarios with different providers

### E2E Tests:
- Full auth flow for each provider
- Workspace creation with permission checks
- Backward compatibility with GitHub-only flows

## Future Enhancements

1. **Persistent Token Store**: Replace in-memory store with Redis/database
2. **Async Permission Sync**: Background job to sync permission changes
3. **Multi-account Support**: Users with multiple provider accounts
4. **OAuth Scopes**: Configurable scopes per provider
5. **PKCE Support**: Enhanced security for mobile/SPA clients
6. **Provider Linking**: Link multiple provider accounts to one control-plane user
