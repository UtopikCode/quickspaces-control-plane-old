namespace Quickspaces.ControlPlane.Core.Dtos.Auth;

/// <summary>
/// OAuth callback response containing session token
/// </summary>
public class OAuthCallbackResponse
{
    /// <summary>
    /// Session token for authenticated requests
    /// </summary>
    public string Token { get; set; } = string.Empty;

    /// <summary>
    /// OAuth provider that authenticated the user
    /// </summary>
    public string Provider { get; set; } = string.Empty;

    /// <summary>
    /// Username from the provider
    /// </summary>
    public string Username { get; set; } = string.Empty;

    /// <summary>
    /// Provider-specific user ID
    /// </summary>
    public string ProviderUserId { get; set; } = string.Empty;

    /// <summary>
    /// When the session token expires
    /// </summary>
    public DateTime ExpiresAt { get; set; }
}
