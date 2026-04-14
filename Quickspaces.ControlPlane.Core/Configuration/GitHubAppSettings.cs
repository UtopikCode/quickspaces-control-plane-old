namespace Quickspaces.ControlPlane.Core.Configuration;

/// <summary>
/// GitHub App configuration settings
/// </summary>
public class GitHubAppSettings
{
    public string AppId { get; set; } = string.Empty;
    public string PrivateKey { get; set; } = string.Empty;
    public string Slug { get; set; } = string.Empty;
}
