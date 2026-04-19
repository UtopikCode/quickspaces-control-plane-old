namespace Quickspaces.ControlPlane.Core.Configuration;

/// <summary>
/// GitHub OAuth App configuration settings
/// </summary>
public class GitHubOAuthSettings
{
    /// <summary>
    /// GitHub OAuth App client ID
    /// </summary>
    public string ClientId { get; set; } = string.Empty;

    /// <summary>
    /// GitHub OAuth App client secret
    /// </summary>
    public string ClientSecret { get; set; } = string.Empty;

    /// <summary>
    /// OAuth authorization scope
    /// </summary>
    public string Scope { get; set; } = "repo user";
}
