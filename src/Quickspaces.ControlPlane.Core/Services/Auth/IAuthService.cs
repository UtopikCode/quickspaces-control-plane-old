using Quickspaces.ControlPlane.Core.Dtos.Auth;

namespace Quickspaces.ControlPlane.Core.Services.Auth;

/// <summary>
/// Service for authentication and OAuth operations
/// </summary>
public interface IAuthService
{
    /// <summary>
    /// Get list of available authentication providers
    /// </summary>
    AuthProvidersResponse GetAvailableProviders();

    /// <summary>
    /// Get OAuth URL for a provider
    /// </summary>
    string GetProviderAuthUrl(
        string provider,
        string state,
        string? redirectUri = null,
        string? codeChallenge = null,
        string? codeChallengeMethod = null);

    /// <summary>
    /// Exchange OAuth code for user identity and session token
    /// </summary>
    Task<OAuthCallbackResponse> ExchangeCodeAsync(string provider, string code, string? redirectUri = null, string? codeVerifier = null, CancellationToken cancellationToken = default);

    /// <summary>
    /// Validate a GitHub OAuth access token and resolve or create a QuickSpaces account.
    /// </summary>
    Task<Guid> ResolveGitHubAccessTokenAsync(string accessToken, CancellationToken cancellationToken = default);

    /// <summary>
    /// Exchange GitHub App installation ID for user identity and session token
    /// </summary>
    Task<OAuthCallbackResponse> ExchangeGitHubAppInstallationAsync(string installationId, CancellationToken cancellationToken = default);

    /// <summary>
    /// Logout user (revoke session token)
    /// </summary>
    Task LogoutAsync(string token, CancellationToken cancellationToken = default);
}
