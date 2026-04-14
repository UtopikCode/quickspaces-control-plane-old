namespace Quickspaces.ControlPlane.Core.Configuration;

/// <summary>
/// GitHub OAuth settings
/// </summary>
public class GitHubSettings
{
    public string ClientId { get; set; } = string.Empty;
    public string ClientSecret { get; set; } = string.Empty;
}
