namespace Quickspaces.ControlPlane.Core.Dtos.Auth;

/// <summary>
/// Information about an available authentication provider.
/// </summary>
public class AuthProviderInfo
{
    /// <summary>
    /// Provider key or slug (for example, "github", "gitlab", "github-app").
    /// </summary>
    public string Provider { get; set; } = string.Empty;

    /// <summary>
    /// Display name for the provider.
    /// </summary>
    public string Name { get; set; } = string.Empty;

    /// <summary>
    /// OAuth authorization endpoint for the provider.
    /// </summary>
    public string AuthorizationUrl { get; set; } = string.Empty;

    /// <summary>
    /// OAuth token endpoint for the provider.
    /// </summary>
    public string TokenUrl { get; set; } = string.Empty;

    /// <summary>
    /// User API endpoint for the provider.
    /// </summary>
    public string UserUrl { get; set; } = string.Empty;

    /// <summary>
    /// API URL associated with the provider (same as UserUrl for OAuth providers).
    /// </summary>
    public string ApiUrl { get; set; } = string.Empty;

    /// <summary>
    /// Installation URL for providers that require an app installation, such as GitHub App.
    /// </summary>
    public string? InstallUrl { get; set; }
}
