namespace Quickspaces.ControlPlane.Core.Services.Auth;

/// <summary>
/// Generic OAuth2 provider interface for any OAuth2-compliant service
/// </summary>
public interface IOAuthProvider
{
    /// <summary>
    /// Get the authorization URL for the provider
    /// </summary>
    string GetAuthorizationUrl(string state, string redirectUri);

    /// <summary>
    /// Exchange an authorization code for an access token
    /// </summary>
    Task<OAuthTokenResponse> ExchangeCodeAsync(string code, string redirectUri, CancellationToken cancellationToken = default);

    /// <summary>
    /// Get user information from the provider using the access token
    /// </summary>
    Task<OAuthUserInfo> GetUserAsync(string accessToken, CancellationToken cancellationToken = default);

    /// <summary>
    /// Get the provider's display name
    /// </summary>
    string GetProviderName();
}

/// <summary>
/// OAuth2 token response from provider
/// </summary>
public record OAuthTokenResponse(
    string AccessToken,
    string? TokenType = "Bearer",
    int? ExpiresIn = null,
    string? RefreshToken = null);

/// <summary>
/// OAuth2 user information
/// </summary>
public record OAuthUserInfo(
    string Id,
    string Login,
    string? Name = null,
    string? Email = null);
