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

        // Check which providers are configured
        var githubClientId = _configuration["GitHub:ClientId"];
        if (!string.IsNullOrEmpty(githubClientId))
        {
            providers.Add("github");
        }

        var gitlabClientId = _configuration["GitLab:ClientId"];
        if (!string.IsNullOrEmpty(gitlabClientId))
        {
            providers.Add("gitlab");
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
        var clientId = _configuration["GitHub:ClientId"];
        var redirectUri = _configuration["GitHub:RedirectUri"] ?? "http://localhost:5000/api/v1/auth/github/callback";
        
        return $"https://github.com/login/oauth/authorize?client_id={clientId}&redirect_uri={redirectUri}&state={state}&scope=user:email,read:user";
    }

    private string BuildGitLabAuthUrl(string state)
    {
        var clientId = _configuration["GitLab:ClientId"];
        var baseUrl = _configuration["GitLab:BaseUrl"] ?? "https://gitlab.com";
        var redirectUri = _configuration["GitLab:RedirectUri"] ?? "http://localhost:5000/api/v1/auth/gitlab/callback";
        
        return $"{baseUrl}/oauth/authorize?client_id={clientId}&redirect_uri={redirectUri}&state={state}&response_type=code&scope=api,read_user";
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
