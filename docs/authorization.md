# Authorization Model

The Quickspaces control plane uses **GitHub as the source of truth** for all authorization decisions. No ACLs or permissions are stored in the control plane itself.

See [README.md](../README.md) for an overview of the system.

---

## Principles

1. **GitHub is source of truth** – All repos, teams, organizations are in GitHub
2. **No duplication** – Control plane queries GitHub on every access decision
3. **Transparent to users** – Changes in GitHub immediately reflected (within cache TTL)
4. **Minimal access** – Control plane uses only necessary GitHub API scopes

---

## OAuth Scopes

Required GitHub OAuth scopes:

- `user:email` – Get user email and profile
- `repo` – Access to public/private repositories (read repos, no write)
- `read:org` – Read organization membership

**Not requested:**
- `admin:*` – No admin scope
- `gist` – Not needed
- `workflow` – Not needed (CI/CD out of scope)

---

## Authorization Checks

### Can User Access Repository?

For every workspace creation:

```python
def can_access_repo(user_id, repo_owner, repo_name):
    # Query GitHub API
    repos = github_api('/user/repos')
    for repo in repos:
        if repo['owner']['login'] == repo_owner and repo['name'] == repo_name:
            if repo['permissions']['pull']:  # Read access
                return True
    return False
```

### Is User in Organization or Team?

For organizational quotas or policies:

```python
def is_user_in_org(user_id, org_name):
    membership = github_api(f'/orgs/{org_name}/members')
    # Or: is_user_in_team(org, team) returns bool
```

### Can User Create How Many Workspaces?

Per-user quota check:

```python
def check_quota(user_id, quota_policy):
    # GitHub doesn't define quotas; control plane enforces policy
    current_count = count_workspaces(owner_id=user_id, running=True)
    quota = quota_policy[user_id] or quota_policy['default']
    return current_count < quota
```

---

## GitHub Token Management

### Token Validation

On every request:

1. Extract token from `Authorization: Bearer ...` header
2. Query GitHub API: `GET /user` with token
3. If 401 → token expired or invalid
4. If 200 → token valid

### Token Refresh

GitHub OAuth tokens may expire:

1. When token approaches expiry, refresh it (if refresh token available)
2. Or prompt user to re-authenticate
3. Control plane stores new token

### Token Revocation

When user logs out:

```python
def logout(user_id):
    # Invalidate token in control plane
    user_tokens.revoke(user_id)
    # GitHub API: This is user's responsibility to revoke
```

---

## Caching

GitHub API queries are cached to reduce latency and API rate limits:

- **`can_access_repo`** – Cached for 5 minutes
- **`is_user_in_org`** – Cached for 15 minutes
- **User profile** – Cached for 1 hour

Cache invalidation:

- Explicit: User logs out → clear all tokens and cache
- Implicit: Cache TTL expires
- Manual: Admin can invalidate cache entry

---

## Admin Overrides

Admins (control plane operators) can:

- Increase user quota temporarily
- Extend workspace TTL
- Assign workspace to non-standard runner
- Audit user access logs

**Not:** Bypass GitHub authorization for repository access. If GitHub says "no access," control plane enforces it.

---

## Audit & Logging

Every authorization decision is logged:

```json
{
  "timestamp": "2024-04-05T12:00:00Z",
  "user_id": "github-user-42",
  "action": "workspace.create",
  "repository": "org/repo",
  "decision": "approved",
  "reason": "user has pull access",
  "github_api_calls": 1,
  "cache_hits": 0,
  "cache_misses": 1
}
```

---

## Error Cases

### User Not in Organization

```
403 Forbidden
{
  "error": "access_denied",
  "message": "User org-user is not a member of org-name",
  "request_id": "req-xyz"
}
```

### GitHub API Unavailable

```
503 Service Unavailable
{
  "error": "github_unavailable",
  "message": "Cannot verify repository access; GitHub API is down",
  "request_id": "req-xyz"
}
```

Fallback: Use cached entry if available (degraded but operational).

### Token Expired

```
401 Unauthorized
{
  "error": "invalid_token",
  "message": "GitHub token expired; please re-authenticate",
  "request_id": "req-xyz"
}
```

---

## Future Enhancements

- Support for GitHub App instead of OAuth token
- SAML/OIDC for enterprise
- Advanced delegation policies (e.g., "admin can approve workspaces")
- GitHub team-based quotas
