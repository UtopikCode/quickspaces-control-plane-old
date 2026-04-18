using System.IdentityModel.Tokens.Jwt;
using System.Net.Http.Headers;
using System.Net.Http.Json;
using System.Security.Claims;
using System.Security.Cryptography;
using System.Text;
using System.Text.Json;
using System.Linq;
using System.Text.Json.Serialization;
using Microsoft.EntityFrameworkCore;
using Microsoft.Extensions.Logging;
using Microsoft.Extensions.Options;
using Microsoft.IdentityModel.Tokens;
using Quickspaces.ControlPlane.Core.Configuration;
using Quickspaces.ControlPlane.Core.Dtos.Auth;
using Quickspaces.ControlPlane.Core.Services.Auth;
using Quickspaces.ControlPlane.Infrastructure.Data;
using Quickspaces.ControlPlane.Infrastructure.Models;

namespace Quickspaces.ControlPlane.Infrastructure.Services.Auth;

/// <summary>
/// Authentication service implementation
/// </summary>
public class AuthService : IAuthService
{
    private readonly ILogger<AuthService> _logger;
    private readonly ControlPlaneDbContext _dbContext;
    private readonly IHttpClientFactory _httpClientFactory;
    private readonly IOAuthProviderFactory _providerFactory;
    private readonly GitHubSettings _githubSettings;
    private readonly GitHubAppSettings _githubAppSettings;
    private readonly JwtSettings _jwtSettings;

    /// <summary>
    /// Initializes a new instance of the AuthService
    /// </summary>
    public AuthService(
        ILogger<AuthService> logger,
        ControlPlaneDbContext dbContext,
        IHttpClientFactory httpClientFactory,
        IOAuthProviderFactory providerFactory,
        IOptions<GitHubSettings> githubSettings,
        IOptions<GitHubAppSettings> githubAppSettings,
        IOptions<JwtSettings> jwtSettings)
    {
        _logger = logger ?? throw new ArgumentNullException(nameof(logger));
        _dbContext = dbContext ?? throw new ArgumentNullException(nameof(dbContext));
        _httpClientFactory = httpClientFactory ?? throw new ArgumentNullException(nameof(httpClientFactory));
        _providerFactory = providerFactory ?? throw new ArgumentNullException(nameof(providerFactory));
        _githubSettings = githubSettings?.Value ?? throw new ArgumentNullException(nameof(githubSettings));
        _githubAppSettings = githubAppSettings?.Value ?? throw new ArgumentNullException(nameof(githubAppSettings));
        _jwtSettings = jwtSettings?.Value ?? throw new ArgumentNullException(nameof(jwtSettings));
    }


    /// <summary>
    /// Get available authentication providers
    /// </summary>
    public AuthProvidersResponse GetAvailableProviders()
    {
        var providerDetails = _providerFactory.GetAvailableProvidersWithDetails()
            .Select(provider => new AuthProviderInfo
            {
                Provider = provider.Provider,
                Name = provider.Name,
                AuthorizationUrl = provider.AuthorizationUrl,
                TokenUrl = provider.TokenUrl,
                UserUrl = provider.UserUrl,
                ApiUrl = provider.ApiUrl,
                InstallUrl = provider.InstallUrl
            })
            .ToList();

        // Add GitHub App if configured (not part of standard OAuth config)
        if (IsGitHubAppConfigured())
        {
            providerDetails.Add(new AuthProviderInfo
            {
                Provider = "github-app",
                Name = "GitHub App",
                AuthorizationUrl = string.Empty,
                TokenUrl = string.Empty,
                UserUrl = string.Empty,
                ApiUrl = string.Empty,
                InstallUrl = BuildGitHubAppInstallUrl()
            });
        }

        _logger.LogInformation("Available providers: {Providers}", string.Join(", ", providerDetails.Select(p => p.Provider)));
        return new AuthProvidersResponse { Providers = providerDetails };
    }

    /// <summary>
    /// Get OAuth authorization URL for a provider
    /// </summary>
    public string GetProviderAuthUrl(string provider, string state, string? redirectUri = null, string? codeChallenge = null, string? codeChallengeMethod = null)
    {
        // Special case: GitHub App uses a different flow
        if (provider.Equals("github-app", StringComparison.OrdinalIgnoreCase))
        {
            return BuildGitHubAppInstallUrl();
        }

        // Use the agnostic provider factory for standard OAuth2 providers
        try
        {
            var oauthProvider = _providerFactory.GetProvider(provider);
            return oauthProvider.GetAuthorizationUrl(state, redirectUri ?? string.Empty);
        }
        catch (ArgumentException ex)
        {
            throw new ArgumentException($"Unknown provider: {provider}", nameof(provider), ex);
        }
    }

    /// <summary>
    /// Exchange OAuth code for user identity and session token
    /// </summary>
    public async Task<OAuthCallbackResponse> ExchangeCodeAsync(string provider, string code, string? redirectUri = null, string? codeVerifier = null, CancellationToken cancellationToken = default)
    {
        _logger.LogInformation("Exchanging code for provider: {Provider}", provider);

        // Use the agnostic provider factory for standard OAuth2 providers
        try
        {
            var oauthProvider = _providerFactory.GetProvider(provider);
            return await ExchangeProviderCodeAsync(oauthProvider, provider, code, redirectUri ?? string.Empty, cancellationToken);
        }
        catch (ArgumentException ex)
        {
            throw new ArgumentException($"Unsupported provider: {provider}", nameof(provider), ex);
        }
    }

    /// <summary>
    /// Validate a GitHub OAuth access token and resolve or create a QuickSpaces account.
    /// </summary>
    public async Task<Guid> ResolveGitHubAccessTokenAsync(string accessToken, CancellationToken cancellationToken = default)
    {
        if (string.IsNullOrWhiteSpace(accessToken))
        {
            throw new ArgumentException("GitHub access token is required", nameof(accessToken));
        }

        var userResponse = await GetGitHubUserAsync(accessToken, cancellationToken);
        var userId = userResponse.Id;
        var username = userResponse.Login ?? userResponse.Name ?? $"github-user-{userId}";

        var user = await _dbContext.Users.FirstOrDefaultAsync(u => u.GitHubUserId == userId, cancellationToken);
        if (user == null)
        {
            user = new User
            {
                GitHubUserId = userId,
                GitHubUsername = username,
                GitHubToken = string.Empty,
                TokenExpiresAt = null,
                CreatedAt = DateTime.UtcNow,
                UpdatedAt = DateTime.UtcNow
            };
            _dbContext.Users.Add(user);
            await _dbContext.SaveChangesAsync(cancellationToken);
        }
        else if (!string.Equals(user.GitHubUsername, username, StringComparison.OrdinalIgnoreCase))
        {
            user.GitHubUsername = username;
            user.UpdatedAt = DateTime.UtcNow;
            _dbContext.Users.Update(user);
            await _dbContext.SaveChangesAsync(cancellationToken);
        }

        return user.Id;
    }

    /// <summary>
    /// Exchange provider-agnostic OAuth code for user identity and session token
    /// </summary>
    private async Task<OAuthCallbackResponse> ExchangeProviderCodeAsync(IOAuthProvider oauthProvider, string provider, string code, string redirectUri, CancellationToken cancellationToken)
    {
        if (string.IsNullOrWhiteSpace(code))
        {
            throw new ArgumentException("Authorization code is required", nameof(code));
        }

        // Exchange code for token using provider
        var tokenResponse = await oauthProvider.ExchangeCodeAsync(code, redirectUri, cancellationToken);
        if (string.IsNullOrWhiteSpace(tokenResponse.AccessToken))
        {
            throw new InvalidOperationException($"{provider} did not return an access token.");
        }

        // Fetch user info using provider
        var userResponse = await oauthProvider.GetUserAsync(tokenResponse.AccessToken, cancellationToken);
        var providerUserId = userResponse.Id;
        var username = userResponse.Login ?? userResponse.Name ?? $"{provider}-user";

        // Upsert user to database (use consistent hashing for user ID)
        var userIdHash = HashProviderUserId(provider, userResponse.Id);
        var user = await _dbContext.Users.FirstOrDefaultAsync(u => u.GitHubUserId == userIdHash, cancellationToken);
        if (user == null)
        {
            user = new User
            {
                GitHubUserId = userIdHash,
                GitHubUsername = username,
                GitHubToken = string.Empty,
                TokenExpiresAt = null,
                CreatedAt = DateTime.UtcNow,
                UpdatedAt = DateTime.UtcNow
            };
            _dbContext.Users.Add(user);
        }
        else
        {
            user.UpdatedAt = DateTime.UtcNow;
            if (!string.Equals(user.GitHubUsername, username, StringComparison.OrdinalIgnoreCase))
            {
                user.GitHubUsername = username;
            }
            _dbContext.Users.Update(user);
        }

        await _dbContext.SaveChangesAsync(cancellationToken);

        var expiresAt = DateTime.UtcNow.AddHours(1);
        var jwt = CreateJwtToken(user.Id, username, expiresAt);

        return new OAuthCallbackResponse
        {
            Token = jwt,
            Provider = provider,
            Username = username,
            ProviderUserId = providerUserId,
            ExpiresAt = expiresAt
        };
    }

    /// <summary>
    /// Hash provider user ID to create a consistent identifier
    /// </summary>
    private int HashProviderUserId(string provider, string userId)
    {
        var combined = $"{provider}:{userId}";
        using var hash = System.Security.Cryptography.MD5.Create();
        var hashBytes = hash.ComputeHash(Encoding.UTF8.GetBytes(combined));
        return BitConverter.ToInt32(hashBytes, 0);
    }

    /// <summary>
    /// Exchange GitHub App installation ID for user identity and session token
    /// </summary>
    public async Task<OAuthCallbackResponse> ExchangeGitHubAppInstallationAsync(string installationId, CancellationToken cancellationToken = default)
    {
        if (string.IsNullOrWhiteSpace(installationId) || !long.TryParse(installationId, out var installationIdValue))
        {
            throw new ArgumentException("GitHub App installation ID is required and must be numeric", nameof(installationId));
        }

        var appJwt = CreateGitHubAppJwt();
        var client = _httpClientFactory.CreateClient("GitHub");
        var tokenResponse = await PostGitHubAppInstallationTokenAsync(client, installationIdValue, appJwt, cancellationToken);

        if (string.IsNullOrWhiteSpace(tokenResponse.Token))
        {
            throw new InvalidOperationException("GitHub App installation token response did not include a token.");
        }

        var username = $"{_githubAppSettings.Slug}-installation-{installationIdValue}";
        var user = await _dbContext.Users.FirstOrDefaultAsync(u => u.GitHubUserId == -installationIdValue, cancellationToken);

        if (user == null)
        {
            user = new User
            {
                GitHubUserId = -installationIdValue,
                GitHubUsername = username,
                GitHubToken = string.Empty,
                TokenExpiresAt = null,
                CreatedAt = DateTime.UtcNow,
                UpdatedAt = DateTime.UtcNow
            };
            _dbContext.Users.Add(user);
        }
        else
        {
            user.UpdatedAt = DateTime.UtcNow;
            if (!string.Equals(user.GitHubUsername, username, StringComparison.OrdinalIgnoreCase))
            {
                user.GitHubUsername = username;
            }
            _dbContext.Users.Update(user);
        }

        await _dbContext.SaveChangesAsync(cancellationToken);

        var expiresAt = DateTime.UtcNow.AddHours(1);
        var jwt = CreateJwtToken(user.Id, username, expiresAt);

        return new OAuthCallbackResponse
        {
            Token = jwt,
            Provider = "github-app",
            Username = username,
            ProviderUserId = installationId,
            ExpiresAt = expiresAt
        };
    }

    /// <summary>
    /// Logout and revoke session token
    /// </summary>
    public async Task LogoutAsync(string token, CancellationToken cancellationToken = default)
    {
        _logger.LogInformation("User logging out");
        await Task.CompletedTask;
    }


    private string CreateJwtToken(Guid userId, string username, DateTime expiresAt)
    {
        var claims = new List<Claim>
        {
            new Claim(ClaimTypes.NameIdentifier, userId.ToString()),
            new Claim(JwtRegisteredClaimNames.Sub, userId.ToString()),
            new Claim(JwtRegisteredClaimNames.UniqueName, username),
            new Claim(JwtRegisteredClaimNames.Jti, Guid.NewGuid().ToString())
        };

        if (string.IsNullOrWhiteSpace(_jwtSettings.SigningKey))
        {
            throw new InvalidOperationException("JWT signing key is not configured.");
        }

        if (string.IsNullOrWhiteSpace(_jwtSettings.Issuer))
        {
            throw new InvalidOperationException("JWT issuer is not configured.");
        }

        if (string.IsNullOrWhiteSpace(_jwtSettings.Audience))
        {
            throw new InvalidOperationException("JWT audience is not configured.");
        }

        var signingKey = new SymmetricSecurityKey(Encoding.UTF8.GetBytes(_jwtSettings.SigningKey));
        var credentials = new SigningCredentials(signingKey, SecurityAlgorithms.HmacSha256);

        var jwt = new JwtSecurityToken(
            issuer: _jwtSettings.Issuer,
            audience: _jwtSettings.Audience,
            claims: claims,
            notBefore: DateTime.UtcNow,
            expires: expiresAt,
            signingCredentials: credentials);

        _logger.LogInformation("JWT created for user: {UserId}, username: {Username}, expires: {ExpiresAt}", userId, username, expiresAt);
        return new JwtSecurityTokenHandler().WriteToken(jwt);
    }

    private async Task<OAuthCallbackResponse> ExchangeGitHubCodeAsync(string code, string? redirectUri, string? codeVerifier, CancellationToken cancellationToken)
    {
        if (string.IsNullOrWhiteSpace(code))
        {
            throw new ArgumentException("Authorization code is required", nameof(code));
        }

        var tokenResponse = await GetGitHubAccessTokenAsync(code, redirectUri, codeVerifier, cancellationToken);
        if (string.IsNullOrWhiteSpace(tokenResponse.AccessToken))
        {
            throw new InvalidOperationException("GitHub did not return an access token.");
        }

        var userResponse = await GetGitHubUserAsync(tokenResponse.AccessToken, cancellationToken);
        var providerUserId = userResponse.Id.ToString();
        var username = userResponse.Login ?? userResponse.Name ?? "github-user";

        var user = await _dbContext.Users.FirstOrDefaultAsync(u => u.GitHubUserId == userResponse.Id, cancellationToken);
        if (user == null)
        {
            user = new User
            {
                GitHubUserId = userResponse.Id,
                GitHubUsername = username,
                GitHubToken = string.Empty,
                TokenExpiresAt = null,
                CreatedAt = DateTime.UtcNow,
                UpdatedAt = DateTime.UtcNow
            };
            _dbContext.Users.Add(user);
        }
        else
        {
            user.UpdatedAt = DateTime.UtcNow;
            if (!string.Equals(user.GitHubUsername, username, StringComparison.OrdinalIgnoreCase))
            {
                user.GitHubUsername = username;
            }
            _dbContext.Users.Update(user);
        }

        await _dbContext.SaveChangesAsync(cancellationToken);

        var expiresAt = DateTime.UtcNow.AddHours(1);
        var jwt = CreateJwtToken(user.Id, username, expiresAt);

        return new OAuthCallbackResponse
        {
            Token = jwt,
            Provider = "github",
            Username = username,
            ProviderUserId = providerUserId,
            ExpiresAt = expiresAt
        };
    }

    private string BuildGitHubAuthUrl(string state, string? redirectUri, string? codeChallenge = null, string? codeChallengeMethod = null)
    {
        var clientId = _githubSettings.ClientId;
        if (string.IsNullOrWhiteSpace(clientId))
        {
            throw new InvalidOperationException("GitHub Client ID is not configured.");
        }

        redirectUri = !string.IsNullOrWhiteSpace(redirectUri)
            ? redirectUri.Trim()
            : "http://localhost:5000/api/v1/auth/github/callback";

        var query = new List<string>
        {
            $"client_id={Uri.EscapeDataString(clientId)}",
            $"redirect_uri={Uri.EscapeDataString(redirectUri)}",
            $"state={Uri.EscapeDataString(state)}",
            $"scope={Uri.EscapeDataString("user:email read:user")}"
        };

        return $"https://github.com/login/oauth/authorize?{string.Join('&', query)}";
    }

    private string BuildGitHubAppInstallUrl()
    {
        if (string.IsNullOrWhiteSpace(_githubAppSettings.Slug))
        {
            throw new InvalidOperationException("GitHub App slug is not configured.");
        }

        return $"https://github.com/apps/{_githubAppSettings.Slug}/installations/new";
    }

    private string CreateGitHubAppJwt()
    {
        if (string.IsNullOrWhiteSpace(_githubAppSettings.AppId) || string.IsNullOrWhiteSpace(_githubAppSettings.PrivateKey))
        {
            throw new InvalidOperationException("GitHub App ID and PrivateKey are required.");
        }

        var normalizedKey = _githubAppSettings.PrivateKey.Replace("\\n", "\n", StringComparison.Ordinal).Trim();
        using var rsa = RSA.Create();
        rsa.ImportFromPem(normalizedKey);

        var signingCredentials = new SigningCredentials(new RsaSecurityKey(rsa), SecurityAlgorithms.RsaSha256);
        var now = DateTimeOffset.UtcNow;

        var jwt = new JwtSecurityToken(
            issuer: _githubAppSettings.AppId,
            notBefore: now.UtcDateTime,
            expires: now.AddMinutes(9).UtcDateTime,
            signingCredentials: signingCredentials);

        return new JwtSecurityTokenHandler().WriteToken(jwt);
    }

    private async Task<GitHubAccessTokenResponse> GetGitHubAccessTokenAsync(string code, string? redirectUri, string? codeVerifier = null, CancellationToken cancellationToken = default)
    {
        if (string.IsNullOrWhiteSpace(_githubSettings.ClientId) || string.IsNullOrWhiteSpace(_githubSettings.ClientSecret))
        {
            throw new InvalidOperationException("GitHub ClientId and ClientSecret are required.");
        }

        if (string.IsNullOrWhiteSpace(code))
        {
            throw new ArgumentException("Code is required", nameof(code));
        }

        var finalRedirectUri = !string.IsNullOrWhiteSpace(redirectUri)
            ? redirectUri.Trim()
            : "http://localhost:5000/api/v1/auth/github/callback";

        _logger.LogInformation("Initiating GitHub token exchange for redirect callback");

        var formData = new List<KeyValuePair<string, string>>
        {
            new("client_id", _githubSettings.ClientId),
            new("client_secret", _githubSettings.ClientSecret),
            new("code", code),
            new("redirect_uri", finalRedirectUri)
        };

        var client = _httpClientFactory.CreateClient("GitHub");
        var request = new HttpRequestMessage(HttpMethod.Post, "https://github.com/login/oauth/access_token")
        {
            Content = new FormUrlEncodedContent(formData)
        };
        request.Headers.Accept.Clear();
        request.Headers.Accept.Add(new MediaTypeWithQualityHeaderValue("application/json"));

        var response = await client.SendAsync(request, cancellationToken);

        // Log raw response content for debugging (but only status code, not full content)
        var responseContent = await response.Content.ReadAsStringAsync(cancellationToken);
        _logger.LogInformation("GitHub token exchange response received with status: {StatusCode}", response.StatusCode);

        if (!response.IsSuccessStatusCode)
        {
            _logger.LogError("GitHub token exchange failed with status: {StatusCode}", response.StatusCode);
            response.EnsureSuccessStatusCode();
        }

        var tokenResponse = await JsonSerializer.DeserializeAsync<GitHubAccessTokenResponse>(
            new System.IO.MemoryStream(Encoding.UTF8.GetBytes(responseContent)),
            new JsonSerializerOptions { PropertyNameCaseInsensitive = true },
            cancellationToken);

        if (tokenResponse?.AccessToken == null)
        {
            _logger.LogError("GitHub token response missing required access_token field");
            throw new InvalidOperationException("GitHub did not return an access token.");
        }

        _logger.LogInformation("GitHub token exchange successful");
        return tokenResponse;
    }

    private async Task<GitHubUserResponse> GetGitHubUserAsync(string token, CancellationToken cancellationToken)
    {
        var client = _httpClientFactory.CreateClient("GitHub");
        var request = new HttpRequestMessage(HttpMethod.Get, "https://api.github.com/user");
        request.Headers.Authorization = new AuthenticationHeaderValue("Bearer", token);
        request.Headers.Accept.Clear();
        request.Headers.Accept.Add(new MediaTypeWithQualityHeaderValue("application/vnd.github+json"));

        var response = await client.SendAsync(request, cancellationToken);
        response.EnsureSuccessStatusCode();

        var userResponse = await response.Content.ReadFromJsonAsync<GitHubUserResponse>(new JsonSerializerOptions
        {
            PropertyNameCaseInsensitive = true
        }, cancellationToken);

        return userResponse ?? throw new InvalidOperationException("Unable to parse GitHub user response.");
    }

    private async Task<GitHubAppInstallationTokenResponse> PostGitHubAppInstallationTokenAsync(
        HttpClient client,
        long installationId,
        string appJwt,
        CancellationToken cancellationToken)
    {
        using var request = new HttpRequestMessage(HttpMethod.Post, $"app/installations/{installationId}/access_tokens");
        request.Headers.Authorization = new AuthenticationHeaderValue("Bearer", appJwt);
        request.Headers.Accept.Clear();
        request.Headers.Accept.Add(new MediaTypeWithQualityHeaderValue("application/vnd.github+json"));

        var response = await client.SendAsync(request, cancellationToken);
        response.EnsureSuccessStatusCode();

        var tokenResponse = await response.Content.ReadFromJsonAsync<GitHubAppInstallationTokenResponse>(new JsonSerializerOptions
        {
            PropertyNameCaseInsensitive = true
        }, cancellationToken);

        return tokenResponse ?? throw new InvalidOperationException("Unable to parse GitHub App installation token response.");
    }

    private bool IsGitHubAppConfigured()
    {
        return !string.IsNullOrWhiteSpace(_githubAppSettings.AppId)
            && !string.IsNullOrWhiteSpace(_githubAppSettings.PrivateKey)
            && !string.IsNullOrWhiteSpace(_githubAppSettings.Slug);
    }

    private sealed record GitHubAccessTokenResponse(
        [property: JsonPropertyName("access_token")] string? AccessToken,
        [property: JsonPropertyName("token_type")] string? TokenType,
        [property: JsonPropertyName("scope")] string? Scope,
        [property: JsonPropertyName("expires_in")] int? ExpiresIn);

    private sealed record GitHubUserResponse(
        [property: JsonPropertyName("id")] long Id,
        [property: JsonPropertyName("login")] string? Login,
        [property: JsonPropertyName("name")] string? Name);

    private sealed record GitHubAppInstallationTokenResponse(
        [property: JsonPropertyName("token")] string? Token,
        [property: JsonPropertyName("expires_at")] DateTimeOffset? ExpiresAt);
}
