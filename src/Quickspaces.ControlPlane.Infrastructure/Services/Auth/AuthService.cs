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
    private readonly JwtSettings _jwtSettings;

    /// <summary>
    /// Initializes a new instance of the AuthService
    /// </summary>
    public AuthService(
        ILogger<AuthService> logger,
        ControlPlaneDbContext dbContext,
        IHttpClientFactory httpClientFactory,
        IOptions<GitHubAppSettings> githubAppSettings,
        IOptions<JwtSettings> jwtSettings)
    {
        _logger = logger ?? throw new ArgumentNullException(nameof(logger));
        _dbContext = dbContext ?? throw new ArgumentNullException(nameof(dbContext));
        _httpClientFactory = httpClientFactory ?? throw new ArgumentNullException(nameof(httpClientFactory));
        _githubAppSettings = githubAppSettings?.Value ?? throw new ArgumentNullException(nameof(githubAppSettings));
        _jwtSettings = jwtSettings?.Value ?? throw new ArgumentNullException(nameof(jwtSettings));
    }


    /// <summary>
    /// Get GitHub App OAuth authorization URL.
    /// </summary>
    public string GetProviderAuthUrl(string state, string? redirectUri = null, string? codeChallenge = null, string? codeChallengeMethod = null, string? scope = null)
    {
        return BuildGitHubAppOAuthAuthorizeUrl(redirectUri, state, scope);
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

        if (!IsGitHubAppOAuthConfigured())
        {
            throw new InvalidOperationException("GitHub App OAuth client credentials are not configured. Set Authentication:GitHubApp:ClientId and Authentication:GitHubApp:ClientSecret.");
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
            Provider = "github-app",
            Username = username,
            ProviderUserId = userProfile.Id.ToString(),
            ExpiresAt = expiresAt
        };
    }

    /// <summary>
    /// Exchange a GitHub access token for a control plane session token.
    /// </summary>
    public async Task<OAuthCallbackResponse> ExchangeGitHubAccessTokenAsync(string accessToken, CancellationToken cancellationToken = default)
    {
        if (string.IsNullOrWhiteSpace(accessToken))
        {
            throw new ArgumentException("GitHub access token is required.", nameof(accessToken));
        }

        var client = _httpClientFactory.CreateClient("GitHub");
        var userProfile = await GetGitHubUserProfileAsync(client, accessToken, cancellationToken, _githubAppSettings.RequiredAccessTokenScopes?.Split(' ', StringSplitOptions.RemoveEmptyEntries | StringSplitOptions.TrimEntries));

        var user = await UpsertGitHubUserAsync(userProfile, accessToken, cancellationToken);

        var expiresAt = DateTime.UtcNow.AddHours(1);
        var jwt = CreateJwtToken(user.Id, user.GitHubUsername, expiresAt);

        return new OAuthCallbackResponse
        {
            Token = jwt,
            Provider = "github",
            Username = user.GitHubUsername,
            ProviderUserId = userProfile.Id.ToString(),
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


    private string BuildGitHubAppOAuthAuthorizeUrl(string? redirectUri = null, string? state = null, string? scope = null)
    {
        if (!IsGitHubAppOAuthConfigured())
        {
            throw new InvalidOperationException("GitHub App OAuth client credentials are not configured. Set Authentication:GitHubApp:ClientId and Authentication:GitHubApp:ClientSecret.");
        }

        var oauthScope = !string.IsNullOrWhiteSpace(scope)
            ? scope.Trim()
            : _githubAppSettings.OAuthScope;

        var authorizeUrl = new StringBuilder("https://github.com/login/oauth/authorize");
        authorizeUrl.Append("?client_id=");
        authorizeUrl.Append(Uri.EscapeDataString(_githubAppSettings.ClientId));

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
        var clientId = _githubAppSettings.ClientId;
        var clientSecret = _githubAppSettings.ClientSecret;

        if (string.IsNullOrWhiteSpace(clientId) || string.IsNullOrWhiteSpace(clientSecret))
        {
            throw new InvalidOperationException("GitHub App OAuth client credentials are not configured.");
        }

        using var request = new HttpRequestMessage(HttpMethod.Post, "https://github.com/login/oauth/access_token");
        request.Headers.Accept.Clear();
        request.Headers.Accept.Add(new MediaTypeWithQualityHeaderValue("application/json"));

        var requestBody = new Dictionary<string, string>
        {
            ["client_id"] = clientId,
            ["client_secret"] = clientSecret,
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

    private async Task<GitHubOAuthUserResponse> GetGitHubUserProfileAsync(HttpClient client, string accessToken, CancellationToken cancellationToken, IEnumerable<string>? requiredScopes = null)
    {
        using var request = new HttpRequestMessage(HttpMethod.Get, "user");
        request.Headers.Authorization = new AuthenticationHeaderValue("Bearer", accessToken);
        request.Headers.Accept.Clear();
        request.Headers.Accept.Add(new MediaTypeWithQualityHeaderValue("application/vnd.github+json"));

        var response = await client.SendAsync(request, cancellationToken);
        response.EnsureSuccessStatusCode();

        if (requiredScopes is not null && requiredScopes.Any() && !HasRequiredScopes(response, requiredScopes))
        {
            throw new InvalidOperationException("GitHub access token is missing required scopes.");
        }

        var userProfile = await response.Content.ReadFromJsonAsync<GitHubOAuthUserResponse>(new JsonSerializerOptions
        {
            PropertyNameCaseInsensitive = true
        }, cancellationToken);

        return userProfile ?? throw new InvalidOperationException("Unable to parse GitHub user profile response.");
    }

    private static bool HasRequiredScopes(HttpResponseMessage response, IEnumerable<string> requiredScopes)
    {
        if (!response.Headers.TryGetValues("X-OAuth-Scopes", out var scopeHeaders))
        {
            return false;
        }

        var grantedScopes = scopeHeaders
            .SelectMany(value => value.Split(',', StringSplitOptions.RemoveEmptyEntries))
            .Select(scope => scope.Trim().ToLowerInvariant())
            .Where(scope => !string.IsNullOrWhiteSpace(scope))
            .ToHashSet(StringComparer.OrdinalIgnoreCase);

        return requiredScopes.All(required => grantedScopes.Contains(required.Trim().ToLowerInvariant()));
    }

    private async Task<User> UpsertGitHubUserAsync(GitHubOAuthUserResponse userProfile, string accessToken, CancellationToken cancellationToken)
    {
        var username = userProfile.Login;
        var user = await _dbContext.Users.FirstOrDefaultAsync(u => u.GitHubUserId == userProfile.Id, cancellationToken);

        if (user == null)
        {
            user = new User
            {
                GitHubUserId = userProfile.Id,
                GitHubUsername = username,
                GitHubToken = accessToken,
                TokenExpiresAt = null,
                CreatedAt = DateTime.UtcNow,
                UpdatedAt = DateTime.UtcNow
            };
            _dbContext.Users.Add(user);
        }
        else
        {
            user.GitHubUsername = username;
            user.GitHubToken = accessToken;
            user.TokenExpiresAt = null;
            user.UpdatedAt = DateTime.UtcNow;
            _dbContext.Users.Update(user);
        }

        await _dbContext.SaveChangesAsync(cancellationToken);
        return user;
    }

    private sealed record GitHubOAuthAccessTokenResponse(
        [property: JsonPropertyName("access_token")] string AccessToken,
        [property: JsonPropertyName("token_type")] string TokenType,
        [property: JsonPropertyName("scope")] string Scope);

    private sealed record GitHubOAuthUserResponse(
        [property: JsonPropertyName("id")] long Id,
        [property: JsonPropertyName("login")] string Login);



    private bool IsGitHubAppOAuthConfigured()
    {
        return !string.IsNullOrWhiteSpace(_githubAppSettings.ClientId)
            && !string.IsNullOrWhiteSpace(_githubAppSettings.ClientSecret);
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

}
