namespace Quickspaces.ControlPlane.Core.Configuration;

/// <summary>
/// GitHub OAuth settings
/// </summary>
public class GitHubSettings
{
    /// <summary>
    /// GitHub OAuth client identifier
    /// </summary>
    public string ClientId { get; set; } = string.Empty;

    /// <summary>
    /// GitHub OAuth client secret
    /// </summary>
    public string ClientSecret { get; set; } = string.Empty;
}
