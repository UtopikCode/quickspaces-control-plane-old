namespace Quickspaces.ControlPlane.Core.Configuration;

/// <summary>
/// GitHub App configuration settings
/// </summary>
public class GitHubAppSettings
{
    /// <summary>
    /// GitHub App OAuth client ID for user authorization flows.
    /// Supports binding from Authentication:GitHubApp:ClientId.
    /// </summary>
    public string ClientId { get; set; } = string.Empty;

    /// <summary>
    /// GitHub App OAuth client secret for user authorization flows.
    /// Supports binding from Authentication:GitHubApp:ClientSecret.
    /// </summary>
    public string ClientSecret { get; set; } = string.Empty;

    /// <summary>
    /// GitHub App OAuth scope for user authorization flows.
    /// </summary>
    public string OAuthScope { get; set; } = "user:email read:user";

    /// <summary>
    /// Required GitHub scopes for direct access token authentication.
    /// </summary>
    public string RequiredAccessTokenScopes { get; set; } = "repo";
}
