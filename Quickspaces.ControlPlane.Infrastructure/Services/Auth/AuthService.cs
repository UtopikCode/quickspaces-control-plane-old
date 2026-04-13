using System.Security.Cryptography;
using Microsoft.Extensions.Configuration;
using Microsoft.Extensions.Logging;
using Quickspaces.ControlPlane.Core.Dtos.Auth;
using Quickspaces.ControlPlane.Core.Services.Auth;

namespace Quickspaces.ControlPlane.Infrastructure.Services.Auth;

/// <summary>
/// Authentication service implementation
/// </summary>
public class AuthService : IAuthService
{
    private readonly IConfiguration _configuration;
    private readonly ILogger<AuthService> _logger;

    public AuthService(IConfiguration configuration, ILogger<AuthService> logger)
    {
        _configuration = configuration ?? throw new ArgumentNullException(nameof(configuration));
        _logger = logger ?? throw new ArgumentNullException(nameof(logger));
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

        // For now, return a stub response
        // In a real implementation, this would:
        // 1. Exchange code with OAuth provider
        // 2. Get user identity
        // 3. Create/update user in database
        // 4. Generate session token

        var token = GenerateToken(32);

        return new OAuthCallbackResponse
        {
            Token = token,
            Provider = provider,
            Username = "user",
            ProviderUserId = "12345",
            ExpiresAt = DateTime.UtcNow.AddHours(1)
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
