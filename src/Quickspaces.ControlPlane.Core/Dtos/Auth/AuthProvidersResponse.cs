namespace Quickspaces.ControlPlane.Core.Dtos.Auth;

/// <summary>
/// Response containing available authentication providers
/// </summary>
public class AuthProvidersResponse
{
    /// <summary>
    /// List of available provider metadata entries.
    /// </summary>
    public List<AuthProviderInfo> Providers { get; set; } = new();
}
