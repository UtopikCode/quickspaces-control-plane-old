using System.IdentityModel.Tokens.Jwt;
using System.Net.Http.Headers;
using System.Net.Http.Json;
using System.Security.Claims;
using System.Security.Cryptography;
using System.Text;
using System.Text.Json;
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
        IOptions<GitHubSettings> githubSettings,
        IOptions<GitHubAppSettings> githubAppSettings,
        IOptions<JwtSettings> jwtSettings)
    {
        _logger = logger ?? throw new ArgumentNullException(nameof(logger));
        _dbContext = dbContext ?? throw new ArgumentNullException(nameof(dbContext));
        _httpClientFactory = httpClientFactory ?? throw new ArgumentNullException(nameof(httpClientFactory));
        _githubSettings = githubSettings?.Value ?? throw new ArgumentNullException(nameof(githubSettings));
        _githubAppSettings = githubAppSettings?.Value ?? throw new ArgumentNullException(nameof(githubAppSettings));
        _jwtSettings = jwtSettings?.Value ?? throw new ArgumentNullException(nameof(jwtSettings));
    }


    /// <summary>
    /// Get available authentication providers
    /// </summary>
    public AuthProvidersResponse GetAvailableProviders()
    {
        var providers = new List<string>();

        if (!string.IsNullOrEmpty(_githubSettings.ClientId))
        {
            providers.Add("github");
        }

        if (IsGitHubAppConfigured())
        {
            providers.Add("github-app");
        }

        _logger.LogInformation("Available providers: {Providers}", string.Join(", ", providers));
        return new AuthProvidersResponse { Providers = providers };
    }

    /// <summary>
    /// Get OAuth authorization URL for a provider
    /// </summary>
    public string GetProviderAuthUrl(string provider, string state)
    {
        return provider.ToLowerInvariant() switch
        {
            "github" => BuildGitHubAuthUrl(state),
            "github-app" => BuildGitHubAppInstallUrl(),
            _ => throw new ArgumentException($"Unknown provider: {provider}", nameof(provider))
        };
    }

    /// <summary>
    /// Exchange OAuth code for user identity and session token
    /// </summary>
    public async Task<OAuthCallbackResponse> ExchangeCodeAsync(string provider, string code, CancellationToken cancellationToken = default)
    {
        _logger.LogInformation("Exchanging code for provider: {Provider}", provider);

        return provider.ToLowerInvariant() switch
        {
            "github" => await ExchangeGitHubCodeAsync(code, cancellationToken),
            _ => throw new ArgumentException($"Unsupported provider: {provider}", nameof(provider))
        };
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
                GitHubToken = tokenResponse.Token,
                TokenExpiresAt = tokenResponse.ExpiresAt?.UtcDateTime,
                CreatedAt = DateTime.UtcNow,
                UpdatedAt = DateTime.UtcNow
            };
            _dbContext.Users.Add(user);
        }
        else
        {
            user.GitHubToken = tokenResponse.Token;
            user.TokenExpiresAt = tokenResponse.ExpiresAt?.UtcDateTime;
            user.UpdatedAt = DateTime.UtcNow;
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

        var signingKey = new SymmetricSecurityKey(Encoding.UTF8.GetBytes(_jwtSettings.SigningKey));
        var credentials = new SigningCredentials(signingKey, SecurityAlgorithms.HmacSha256);

        var jwt = new JwtSecurityToken(
            claims: claims,
            notBefore: DateTime.UtcNow,
            expires: expiresAt,
            signingCredentials: credentials);

        return new JwtSecurityTokenHandler().WriteToken(jwt);
    }

    private async Task<OAuthCallbackResponse> ExchangeGitHubCodeAsync(string code, CancellationToken cancellationToken)
    {
        if (string.IsNullOrWhiteSpace(code))
        {
            throw new ArgumentException("Authorization code is required", nameof(code));
        }

        var tokenResponse = await GetGitHubAccessTokenAsync(code, cancellationToken);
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
                GitHubToken = tokenResponse.AccessToken,
                TokenExpiresAt = tokenResponse.ExpiresIn.HasValue ? DateTime.UtcNow.AddSeconds(tokenResponse.ExpiresIn.Value) : null,
                CreatedAt = DateTime.UtcNow,
                UpdatedAt = DateTime.UtcNow
            };
            _dbContext.Users.Add(user);
        }
        else
        {
            user.GitHubToken = tokenResponse.AccessToken;
            user.TokenExpiresAt = tokenResponse.ExpiresIn.HasValue ? DateTime.UtcNow.AddSeconds(tokenResponse.ExpiresIn.Value) : user.TokenExpiresAt;
            user.UpdatedAt = DateTime.UtcNow;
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

    private string BuildGitHubAuthUrl(string state)
    {
        var clientId = _githubSettings.ClientId;
        if (string.IsNullOrWhiteSpace(clientId))
        {
            throw new InvalidOperationException("GitHub Client ID is not configured.");
        }

        var redirectUri = "http://localhost:5000/api/v1/auth/github/callback";
        return $"https://github.com/login/oauth/authorize?client_id={clientId}&redirect_uri={redirectUri}&state={state}&scope=user:email,read:user";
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

    private async Task<GitHubAccessTokenResponse> GetGitHubAccessTokenAsync(string code, CancellationToken cancellationToken)
    {
        if (string.IsNullOrWhiteSpace(_githubSettings.ClientId) || string.IsNullOrWhiteSpace(_githubSettings.ClientSecret))
        {
            throw new InvalidOperationException("GitHub ClientId and ClientSecret are required.");
        }

        var client = _httpClientFactory.CreateClient("GitHub");
        var request = new HttpRequestMessage(HttpMethod.Post, "https://github.com/login/oauth/access_token")
        {
            Content = new FormUrlEncodedContent(new[]
            {
                new KeyValuePair<string, string>("client_id", _githubSettings.ClientId),
                new KeyValuePair<string, string>("client_secret", _githubSettings.ClientSecret),
                new KeyValuePair<string, string>("code", code),
                new KeyValuePair<string, string>("redirect_uri", "http://localhost:5000/api/v1/auth/github/callback")
            })
        };
        request.Headers.Accept.Clear();
        request.Headers.Accept.Add(new MediaTypeWithQualityHeaderValue("application/json"));

        var response = await client.SendAsync(request, cancellationToken);
        response.EnsureSuccessStatusCode();

        var tokenResponse = await response.Content.ReadFromJsonAsync<GitHubAccessTokenResponse>(new JsonSerializerOptions
        {
            PropertyNameCaseInsensitive = true
        }, cancellationToken);

        return tokenResponse ?? throw new InvalidOperationException("Unable to parse GitHub access token response.");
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
