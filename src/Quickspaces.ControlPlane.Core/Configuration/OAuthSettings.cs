namespace Quickspaces.ControlPlane.Core.Configuration;

/// <summary>
/// OAuth configuration settings.
/// Default provider is GitHub.
/// </summary>
public class OAuthSettings
{
    /// <summary>
    /// OAuth client ID for user authorization flows.
    /// Supports binding from Authentication:OAuth:ClientId.
    /// </summary>
    public string ClientId { get; set; } = string.Empty;

    /// <summary>
    /// OAuth client secret for user authorization flows.
    /// Supports binding from Authentication:OAuth:ClientSecret.
    /// </summary>
    public string ClientSecret { get; set; } = string.Empty;

    /// <summary>
    /// OAuth scope for user authorization flows.
    /// </summary>
    public string OAuthScope { get; set; } = "user:email read:user";

    /// <summary>
    /// Required scopes for direct access token authentication.
    /// </summary>
    public string RequiredAccessTokenScopes { get; set; } = "repo";
}
