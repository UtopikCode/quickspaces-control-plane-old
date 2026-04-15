namespace Quickspaces.ControlPlane.Core.Dtos.Auth;

/// <summary>
/// Response containing available authentication providers
/// </summary>
public class AuthProvidersResponse
{
    /// <summary>
    /// List of available provider names (e.g., "github", "gitlab")
    /// </summary>
    public List<string> Providers { get; set; } = new();
}
