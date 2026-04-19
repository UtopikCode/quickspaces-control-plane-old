using Quickspaces.ControlPlane.Core.Dtos.Auth;

namespace Quickspaces.ControlPlane.Core.Services.Auth;

/// <summary>
/// Service for authentication and OAuth operations
/// </summary>
public interface IAuthService
{
    /// <summary>
    /// Get GitHub App OAuth authorization URL.
    /// </summary>
    string GetProviderAuthUrl(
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
    /// Exchange a GitHub personal access token or VS Code GitHub session token for a control plane session token.
    /// </summary>
    Task<OAuthCallbackResponse> ExchangeGitHubAccessTokenAsync(string accessToken, CancellationToken cancellationToken = default);

    /// <summary>
    /// Logout user (revoke session token)
    /// </summary>
    Task LogoutAsync(string token, CancellationToken cancellationToken = default);
}
