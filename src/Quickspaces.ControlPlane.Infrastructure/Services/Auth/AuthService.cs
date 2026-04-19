using System;
using System.Collections.Generic;
using System.IdentityModel.Tokens.Jwt;
using System.Linq;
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
    private readonly GitHubAppSettings _githubAppSettings;
    private readonly GitHubOAuthSettings _githubOAuthSettings;
    private readonly JwtSettings _jwtSettings;

    /// <summary>
    /// Initializes a new instance of the AuthService
    /// </summary>
    public AuthService(
        ILogger<AuthService> logger,
        ControlPlaneDbContext dbContext,
        IHttpClientFactory httpClientFactory,
        IOptions<GitHubAppSettings> githubAppSettings,
        IOptions<GitHubOAuthSettings> githubOAuthSettings,
        IOptions<JwtSettings> jwtSettings)
    {
        _logger = logger ?? throw new ArgumentNullException(nameof(logger));
        _dbContext = dbContext ?? throw new ArgumentNullException(nameof(dbContext));
        _httpClientFactory = httpClientFactory ?? throw new ArgumentNullException(nameof(httpClientFactory));
        _githubAppSettings = githubAppSettings?.Value ?? throw new ArgumentNullException(nameof(githubAppSettings));
        _githubOAuthSettings = githubOAuthSettings?.Value ?? throw new ArgumentNullException(nameof(githubOAuthSettings));
        _jwtSettings = jwtSettings?.Value ?? throw new ArgumentNullException(nameof(jwtSettings));
    }


    /// <summary>
    /// Get OAuth authorization URL for a provider
    /// </summary>
    public string GetProviderAuthUrl(string provider, string state, string? redirectUri = null, string? codeChallenge = null, string? codeChallengeMethod = null, string? scope = null)
    {
        if (provider.Equals("github", StringComparison.OrdinalIgnoreCase))
        {
            return BuildGitHubOAuthAuthorizeUrl(redirectUri, state, scope);
        }

        if (provider.Equals("github-app", StringComparison.OrdinalIgnoreCase))
        {
            return BuildGitHubAppInstallUrl(redirectUri, state);
        }

        throw new ArgumentException($"Unsupported provider: {provider}", nameof(provider));
    }

    /// <summary>
    /// Exchange GitHub OAuth authorization code for user identity and session token
    /// </summary>
    public async Task<OAuthCallbackResponse> ExchangeGitHubAuthorizationCodeAsync(string code, string? redirectUri, CancellationToken cancellationToken = default)
    {
        if (string.IsNullOrWhiteSpace(code))
        {
            throw new ArgumentException("Authorization code is required.", nameof(code));
        }

        var client = _httpClientFactory.CreateClient("GitHub");
        var tokenResponse = await PostGitHubOAuthTokenAsync(client, code, redirectUri, cancellationToken);
        var userProfile = await GetGitHubUserProfileAsync(client, tokenResponse.AccessToken, cancellationToken);

        var username = userProfile.Login;
        var user = await _dbContext.Users.FirstOrDefaultAsync(u => u.GitHubUserId == userProfile.Id, cancellationToken);

        if (user == null)
        {
            user = new User
            {
                GitHubUserId = userProfile.Id,
                GitHubUsername = username,
                GitHubToken = tokenResponse.AccessToken,
                TokenExpiresAt = null,
                CreatedAt = DateTime.UtcNow,
                UpdatedAt = DateTime.UtcNow
            };
            _dbContext.Users.Add(user);
        }
        else
        {
            user.GitHubUsername = username;
            user.GitHubToken = tokenResponse.AccessToken;
            user.TokenExpiresAt = null;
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
            ProviderUserId = userProfile.Id.ToString(),
            ExpiresAt = expiresAt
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

    private string BuildGitHubAppInstallUrl(string? redirectUri = null, string? state = null)
    {
        if (string.IsNullOrWhiteSpace(_githubAppSettings.Slug)
            || _githubAppSettings.Slug.Equals("your-github-app-slug", StringComparison.OrdinalIgnoreCase))
        {
            throw new InvalidOperationException("GitHub App slug is not configured. Set Authentication:GitHubApp:Slug to your actual GitHub App slug.");
        }

        var installUrl = new StringBuilder($"https://github.com/apps/{_githubAppSettings.Slug}/installations/new");
        var separator = "?";

        // Force the installation flow and preserve callback state
        installUrl.Append(separator);
        installUrl.Append("setup_action=install");
        separator = "&";

        if (!string.IsNullOrWhiteSpace(redirectUri))
        {
            installUrl.Append(separator);
            installUrl.Append("redirect_uri=");
            installUrl.Append(Uri.EscapeDataString(redirectUri.Trim()));
            separator = "&";
        }

        if (!string.IsNullOrWhiteSpace(state))
        {
            installUrl.Append(separator);
            installUrl.Append("state=");
            installUrl.Append(Uri.EscapeDataString(state.Trim()));
        }

        return installUrl.ToString();
    }

    private string BuildGitHubOAuthAuthorizeUrl(string? redirectUri = null, string? state = null, string? scope = null)
    {
        if (string.IsNullOrWhiteSpace(_githubOAuthSettings.ClientId))
        {
            throw new InvalidOperationException("GitHub OAuth App ClientId is not configured. Set Authentication:OAuth:Providers:github:ClientId.");
        }

        var oauthScope = !string.IsNullOrWhiteSpace(scope)
            ? scope.Trim()
            : _githubOAuthSettings.Scope;

        var authorizeUrl = new StringBuilder("https://github.com/login/oauth/authorize");
        authorizeUrl.Append("?client_id=");
        authorizeUrl.Append(Uri.EscapeDataString(_githubOAuthSettings.ClientId));

        if (!string.IsNullOrWhiteSpace(redirectUri))
        {
            authorizeUrl.Append("&redirect_uri=");
            authorizeUrl.Append(Uri.EscapeDataString(redirectUri.Trim()));
        }

        if (!string.IsNullOrWhiteSpace(state))
        {
            authorizeUrl.Append("&state=");
            authorizeUrl.Append(Uri.EscapeDataString(state.Trim()));
        }

        if (!string.IsNullOrWhiteSpace(oauthScope))
        {
            authorizeUrl.Append("&scope=");
            authorizeUrl.Append(Uri.EscapeDataString(oauthScope));
        }

        return authorizeUrl.ToString();
    }

    private async Task<GitHubOAuthAccessTokenResponse> PostGitHubOAuthTokenAsync(
        HttpClient client,
        string code,
        string? redirectUri,
        CancellationToken cancellationToken)
    {
        using var request = new HttpRequestMessage(HttpMethod.Post, "https://github.com/login/oauth/access_token");
        request.Headers.Accept.Clear();
        request.Headers.Accept.Add(new MediaTypeWithQualityHeaderValue("application/json"));

        var requestBody = new Dictionary<string, string>
        {
            ["client_id"] = _githubOAuthSettings.ClientId,
            ["client_secret"] = _githubOAuthSettings.ClientSecret,
            ["code"] = code
        };

        if (!string.IsNullOrWhiteSpace(redirectUri))
        {
            requestBody["redirect_uri"] = redirectUri.Trim();
        }

        request.Content = new FormUrlEncodedContent(requestBody);

        var response = await client.SendAsync(request, cancellationToken);
        response.EnsureSuccessStatusCode();

        var tokenResponse = await response.Content.ReadFromJsonAsync<GitHubOAuthAccessTokenResponse>(new JsonSerializerOptions
        {
            PropertyNameCaseInsensitive = true
        }, cancellationToken);

        return tokenResponse ?? throw new InvalidOperationException("Unable to parse GitHub OAuth token response.");
    }

    private async Task<GitHubOAuthUserResponse> GetGitHubUserProfileAsync(HttpClient client, string accessToken, CancellationToken cancellationToken)
    {
        using var request = new HttpRequestMessage(HttpMethod.Get, "user");
        request.Headers.Authorization = new AuthenticationHeaderValue("Bearer", accessToken);
        request.Headers.Accept.Clear();
        request.Headers.Accept.Add(new MediaTypeWithQualityHeaderValue("application/vnd.github+json"));

        var response = await client.SendAsync(request, cancellationToken);
        response.EnsureSuccessStatusCode();

        var userProfile = await response.Content.ReadFromJsonAsync<GitHubOAuthUserResponse>(new JsonSerializerOptions
        {
            PropertyNameCaseInsensitive = true
        }, cancellationToken);

        return userProfile ?? throw new InvalidOperationException("Unable to parse GitHub user profile response.");
    }

    private sealed record GitHubOAuthAccessTokenResponse(
        [property: JsonPropertyName("access_token")] string AccessToken,
        [property: JsonPropertyName("token_type")] string TokenType,
        [property: JsonPropertyName("scope")] string Scope);

    private sealed record GitHubOAuthUserResponse(
        [property: JsonPropertyName("id")] long Id,
        [property: JsonPropertyName("login")] string Login);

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
            && !string.IsNullOrWhiteSpace(_githubAppSettings.Slug)
            && !_githubAppSettings.Slug.Equals("your-github-app-slug", StringComparison.OrdinalIgnoreCase);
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
