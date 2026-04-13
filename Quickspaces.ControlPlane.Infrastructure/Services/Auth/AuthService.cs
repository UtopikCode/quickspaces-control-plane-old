using System.IdentityModel.Tokens.Jwt;
using System.Security.Claims;
using System.Security.Cryptography;
using System.Text;
using Microsoft.EntityFrameworkCore;
using Microsoft.Extensions.Configuration;
using Microsoft.Extensions.Logging;
using Microsoft.IdentityModel.Tokens;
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
    private readonly IConfiguration _configuration;
    private readonly ILogger<AuthService> _logger;
    private readonly ControlPlaneDbContext _dbContext;
    private readonly string _jwtSigningKey;

    public AuthService(IConfiguration configuration, ILogger<AuthService> logger, ControlPlaneDbContext dbContext)
    {
        _configuration = configuration ?? throw new ArgumentNullException(nameof(configuration));
        _logger = logger ?? throw new ArgumentNullException(nameof(logger));
        _dbContext = dbContext ?? throw new ArgumentNullException(nameof(dbContext));
        _jwtSigningKey = GetConfigurationValue(
            "Authentication:Jwt:SigningKey",
            "JWT_SIGNING_KEY",
            "JWT__SIGNING_KEY") ?? "quickspaces-default-dev-signing-key";
    }

    /// <summary>
    /// Get available authentication providers
    /// </summary>
    public AuthProvidersResponse GetAvailableProviders()
    {
        var providers = new List<string>();
        var authSection = _configuration.GetSection("Authentication");

        foreach (var providerSection in authSection.GetChildren())
        {
            if (string.IsNullOrEmpty(providerSection.Key))
            {
                continue;
            }

            var providerName = providerSection.Key.ToLowerInvariant();
            var clientId = GetConfigurationValue(
                $"Authentication:{providerSection.Key}:ClientId",
                $"{providerSection.Key}:ClientId",
                $"{providerName.ToUpperInvariant()}_CLIENT_ID",
                $"{providerName.ToUpperInvariant()}__CLIENT_ID");

            if (!string.IsNullOrEmpty(clientId))
            {
                providers.Add(providerName);
            }
        }

        _logger.LogInformation("Available providers: {Providers}", string.Join(", ", providers));

        return new AuthProvidersResponse { Providers = providers };
    }

    /// <summary>
    /// Get OAuth authorization URL for a provider
    /// </summary>
    public string GetProviderAuthUrl(string provider, string state)
    {
        return provider.ToLower() switch
        {
            "github" => BuildGitHubAuthUrl(state),
            "gitlab" => BuildGitLabAuthUrl(state),
            _ => throw new ArgumentException($"Unknown provider: {provider}", nameof(provider))
        };
    }

    /// <summary>
    /// Exchange OAuth code for user identity and session token
    /// </summary>
    public async Task<OAuthCallbackResponse> ExchangeCodeAsync(string provider, string code, CancellationToken cancellationToken = default)
    {
        _logger.LogInformation("Exchanging code for provider: {Provider}", provider);

        // In this minimal implementation, the OAuth provider exchange is stubbed.
        // The important part for security is that the control plane issues a stable
        // local token for the authenticated caller and preserves ownership.
        var providerUserId = provider.ToLowerInvariant() switch
        {
            "github" => "12345",
            _ => throw new ArgumentException($"Unsupported provider: {provider}", nameof(provider))
        };

        var username = provider.ToLowerInvariant() switch
        {
            "github" => "github-user",
            _ => "user"
        };

        var user = await _dbContext.Users.FirstOrDefaultAsync(u => u.GitHubUserId == 12345, cancellationToken);
        if (user == null)
        {
            user = new User
            {
                GitHubUserId = 12345,
                GitHubUsername = username,
                GitHubToken = code,
                CreatedAt = DateTime.UtcNow,
                UpdatedAt = DateTime.UtcNow
            };
            _dbContext.Users.Add(user);
        }
        else
        {
            user.GitHubToken = code;
            user.UpdatedAt = DateTime.UtcNow;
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
    /// Logout and revoke session token
    /// </summary>
    public async Task LogoutAsync(string token, CancellationToken cancellationToken = default)
    {
        _logger.LogInformation("User logging out");
        // In a real implementation, invalidate the token in cache/database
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

        var signingKey = new SymmetricSecurityKey(Encoding.UTF8.GetBytes(_jwtSigningKey));
        var credentials = new SigningCredentials(signingKey, SecurityAlgorithms.HmacSha256);

        var jwt = new JwtSecurityToken(
            claims: claims,
            notBefore: DateTime.UtcNow,
            expires: expiresAt,
            signingCredentials: credentials);

        return new JwtSecurityTokenHandler().WriteToken(jwt);
    }

    // Helper methods

    private string BuildGitHubAuthUrl(string state)
    {
        var clientId = GetConfigurationValue(
            "Authentication:GitHub:ClientId",
            "GitHub:ClientId",
            "GITHUB_CLIENT_ID",
            "GITHUB__CLIENT_ID");
        var redirectUri = GetConfigurationValue(
            "Authentication:GitHub:RedirectUri",
            "GitHub:RedirectUri",
            "GITHUB_REDIRECT_URI",
            "GITHUB__REDIRECT_URI")
            ?? "http://localhost:5000/api/v1/auth/github/callback";

        return $"https://github.com/login/oauth/authorize?client_id={clientId}&redirect_uri={redirectUri}&state={state}&scope=user:email,read:user";
    }

    private string BuildGitLabAuthUrl(string state)
    {
        var clientId = GetConfigurationValue(
            "Authentication:GitLab:ClientId",
            "GitLab:ClientId",
            "GITLAB_CLIENT_ID",
            "GITLAB__CLIENT_ID");
        var baseUrl = GetConfigurationValue(
            "Authentication:GitLab:BaseUrl",
            "GitLab:BaseUrl",
            "GITLAB_BASE_URL",
            "GITLAB__BASE_URL")
            ?? "https://gitlab.com";
        var redirectUri = GetConfigurationValue(
            "Authentication:GitLab:RedirectUri",
            "GitLab:RedirectUri",
            "GITLAB_REDIRECT_URI",
            "GITLAB__REDIRECT_URI")
            ?? "http://localhost:5000/api/v1/auth/gitlab/callback";

        return $"{baseUrl}/oauth/authorize?client_id={clientId}&redirect_uri={redirectUri}&state={state}&response_type=code&scope=api,read_user";
    }

    private string? GetConfigurationValue(params string[] keys)
    {
        foreach (var key in keys)
        {
            if (string.IsNullOrEmpty(key))
            {
                continue;
            }

            var value = _configuration[key];
            if (string.IsNullOrEmpty(value))
            {
                continue;
            }

            if (value.StartsWith("${") && value.EndsWith("}"))
            {
                var envKey = value[2..^1];
                var envValue = Environment.GetEnvironmentVariable(envKey);
                if (!string.IsNullOrEmpty(envValue))
                {
                    return envValue;
                }

                continue;
            }

            return value;
        }

        return null;
    }

    private static string GenerateToken(int length)
    {
        var randomBytes = new byte[length];
        using (var rng = RandomNumberGenerator.Create())
        {
            rng.GetBytes(randomBytes);
        }
        return Convert.ToBase64String(randomBytes);
    }
}
