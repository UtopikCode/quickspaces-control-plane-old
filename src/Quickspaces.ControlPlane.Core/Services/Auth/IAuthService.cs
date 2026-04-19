using Quickspaces.ControlPlane.Core.Dtos.Auth;

namespace Quickspaces.ControlPlane.Core.Services.Auth;

/// <summary>
/// Service for authentication and OAuth operations
/// </summary>
public interface IAuthService
{
    /// <summary>
    /// Get OAuth URL for a provider
    /// </summary>
    string GetProviderAuthUrl(
        string provider,
        string state,
        string? redirectUri = null,
        string? codeChallenge = null,
        string? codeChallengeMethod = null,
        string? scope = null);

    /// <summary>
    /// Exchange GitHub OAuth authorization code for user identity and session token
    /// </summary>
    Task<OAuthCallbackResponse> ExchangeGitHubAuthorizationCodeAsync(string code, string? redirectUri, CancellationToken cancellationToken = default);

    /// <summary>
    /// Exchange GitHub App installation ID for user identity and session token
    /// </summary>
    Task<OAuthCallbackResponse> ExchangeGitHubAppInstallationAsync(string installationId, CancellationToken cancellationToken = default);

    /// <summary>
    /// Logout user (revoke session token)
    /// </summary>
    Task LogoutAsync(string token, CancellationToken cancellationToken = default);
}
