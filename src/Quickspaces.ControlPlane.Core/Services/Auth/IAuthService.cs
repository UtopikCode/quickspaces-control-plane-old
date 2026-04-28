using Quickspaces.ControlPlane.Core.Dtos.Auth;

namespace Quickspaces.ControlPlane.Core.Services.Auth;

/// <summary>
/// Service for authentication and OAuth operations
/// </summary>
public interface IAuthService
{
    /// <summary>
    /// Get GitHub OAuth authorization URL.
    /// </summary>
    string GetProviderAuthUrl(
        string state,
        string? redirectUri = null,
        string? codeChallenge = null,
        string? codeChallengeMethod = null,
        string? scope = null);

    /// <summary>
    /// Exchange an OAuth authorization code for user identity and session token
    /// </summary>
    Task<OAuthCallbackResponse> ExchangeAuthorizationCodeAsync(string code, string? redirectUri, CancellationToken cancellationToken = default);

    /// <summary>
    /// Exchange an OAuth access token for a control plane session token.
    /// </summary>
    Task<OAuthCallbackResponse> ExchangeAccessTokenAsync(string accessToken, CancellationToken cancellationToken = default);

    /// <summary>
    /// Logout user (revoke session token)
    /// </summary>
    Task LogoutAsync(string token, CancellationToken cancellationToken = default);
}
