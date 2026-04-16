# Agnostic OAuth2 Provider Architecture

## Overview

The new architecture makes OAuth2 **completely provider-agnostic**. Any OAuth2-compliant service (GitHub, GitLab, Gitea, Bitbucket, etc.) can be added **purely through configuration** - no code changes needed.

## How It Works

### 1. **IOAuthProvider Interface** (Core)
Generic contract for any OAuth2 provider:
```csharp
public interface IOAuthProvider
{
    string GetAuthorizationUrl(string state, string redirectUri);
    Task<OAuthTokenResponse> ExchangeCodeAsync(string code, string redirectUri, CancellationToken ct);
    Task<OAuthUserInfo> GetUserAsync(string accessToken, CancellationToken ct);
    string GetProviderName();
}
```

### 2. **GenericOAuth2Provider** (Infrastructure)
Single implementation that works for ANY OAuth2 provider:
- Builds authorization URL with configurable parameters
- Exchanges code for token using standard OAuth2 flow
- Fetches user info with configurable JSON paths
- **No provider-specific code** - all behavior from configuration

### 3. **OAuthProviderFactory** (Infrastructure)
Creates provider instances from configuration:
- Reads `Authentication:OAuth:Providers` section
- Validates each provider config
- Instantiates `GenericOAuth2Provider` with provider-specific settings

### 4. **OAuthProvidersConfig** (Configuration)
JSON structure for defining providers:
```json
{
  "Authentication": {
    "OAuth": {
      "Providers": {
        "github": { ... },
        "gitlab": { ... },
        "gitea": { ... }
      }
    }
  }
}
```

## Key Configuration Fields

| Field | Purpose |
|-------|---------|
| `ClientId` | OAuth2 app ID |
| `ClientSecret` | OAuth2 app secret |
| `AuthorizationUrl` | Where user logs in |
| `TokenUrl` | Where we get access token |
| `UserUrl` | Where we fetch user info |
| `Scope` | Permissions to request |
| `UserIdPath` | JSON path to user ID (e.g., `"id"` or `"uuid"`) |
| `UserLoginPath` | JSON path to username (e.g., `"login"` or `"username"`) |
| `UserNamePath` | JSON path to name (e.g., `"name"` or `"full_name"`) |
| `UserEmailPath` | JSON path to email |

## How to Add a New Provider

### Before (GitHub-specific code):
```csharp
// Had to write provider-specific code
private string BuildGitLabAuthUrl(...) { ... }
private async Task<OAuthCallbackResponse> ExchangeGitLabCodeAsync(...) { ... }
```

### After (Just configuration):
```json
{
  "Authentication": {
    "OAuth": {
      "Providers": {
        "gitlab": {
          "ClientId": "your-id",
          "ClientSecret": "your-secret",
          "AuthorizationUrl": "https://gitlab.com/oauth/authorize",
          "TokenUrl": "https://gitlab.com/oauth/token",
          "UserUrl": "https://gitlab.com/api/v4/user",
          "Scope": "api read_user",
          "UserIdPath": "id",
          "UserLoginPath": "username"
        }
      }
    }
  }
}
```

**That's it!** No code changes needed. The system automatically:
1. Discovers the "gitlab" provider
2. Creates a `GenericOAuth2Provider` with those settings
3. Uses it for OAuth flow
4. Parses user data using `UserIdPath`, `UserLoginPath`, etc.

## Service Registration (Program.cs)

```csharp
// Add to Program.cs
builder.Services
    .Configure<OAuthProvidersConfig>(builder.Configuration.GetSection("Authentication:OAuth"))
    .AddSingleton<IOAuthProviderFactory, OAuthProviderFactory>();

// In controller
public class AuthController : ControllerBase
{
    private readonly IOAuthProviderFactory _providerFactory;
    
    public AuthController(IOAuthProviderFactory providerFactory) 
    {
        _providerFactory = providerFactory;
    }

    [HttpGet("{provider}/login")]
    public IActionResult Login(string provider)
    {
        var oauthProvider = _providerFactory.GetProvider(provider);
        var authUrl = oauthProvider.GetAuthorizationUrl(state, redirectUri);
        return Redirect(authUrl);
    }
}
```

## Supported Providers (Examples)

See `OAUTH_PROVIDERS_EXAMPLE.json` for configurations for:
- ✅ GitHub
- ✅ GitLab
- ✅ Gitea
- ✅ Bitbucket
- ✅ Any OAuth2-compliant service

## Benefits

| Aspect | Old Approach | New Approach |
|--------|------------|--------------|
| **Add new provider** | Write code | Add JSON config |
| **Code duplication** | High (provider-specific methods) | Zero (all providers use same code) |
| **Testing** | Test each provider individually | Test once, works for all |
| **Maintenance** | Update multiple places | Update config only |
| **Scalability** | Hard to add many providers | Easy - infinite providers |
| **Flexibility** | Limited | Supports any OAuth2 service |

## Migration from Old Code

Current GitHub/GitLab-specific code → Delete → Just use configuration

The old `AuthService` provider-specific methods can be completely removed and replaced with:
```csharp
var provider = _providerFactory.GetProvider("github");
var authUrl = provider.GetAuthorizationUrl(state, redirectUri);
var token = await provider.ExchangeCodeAsync(code, redirectUri);
var user = await provider.GetUserAsync(token.AccessToken);
```

## Edge Cases Handled

1. **Different JSON response formats** - Uses `UserIdPath`, `UserLoginPath` with dot notation (e.g., `"user.profile.id"`)
2. **Different field names** - Configurable paths for every field
3. **Numeric IDs** - Automatically converts numbers to strings
4. **Token expiration** - Stores `expires_in` from token response
5. **Refresh tokens** - Captures if provider supports it

This is a truly **provider-agnostic** solution!
