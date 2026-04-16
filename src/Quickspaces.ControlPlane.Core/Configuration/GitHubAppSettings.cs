namespace Quickspaces.ControlPlane.Core.Configuration;

/// <summary>
/// GitHub App configuration settings
/// </summary>
public class GitHubAppSettings
{
    /// <summary>
    /// GitHub App identifier
    /// </summary>
    public string AppId { get; set; } = string.Empty;

    /// <summary>
    /// GitHub App private key in PEM format
    /// </summary>
    public string PrivateKey { get; set; } = string.Empty;

    /// <summary>
    /// GitHub App slug
    /// </summary>
    public string Slug { get; set; } = string.Empty;
}
