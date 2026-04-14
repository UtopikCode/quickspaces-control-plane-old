namespace Quickspaces.ControlPlane.Core.Dtos.Auth;

/// <summary>
/// Request to exchange a GitHub App installation ID for a session token.
/// </summary>
public class GitHubAppInstallationTokenRequest
{
    /// <summary>
    /// GitHub App installation ID.
    /// </summary>
    public string InstallationId { get; set; } = string.Empty;
}
