namespace Quickspaces.ControlPlane.Core.Configuration;

/// <summary>
/// Configuration for OAuth2 providers
/// </summary>
public class OAuthProvidersConfig
{
    /// <summary>
    /// List of configured OAuth2 providers
    /// </summary>
    public Dictionary<string, OAuthProviderConfig> Providers { get; set; } = new();
}

/// <summary>
/// Configuration for a single OAuth2 provider
/// </summary>
public class OAuthProviderConfig
{
    /// <summary>
    /// OAuth2 Client ID
    /// </summary>
    public string ClientId { get; set; } = string.Empty;

    /// <summary>
    /// OAuth2 Client Secret
    /// </summary>
    public string ClientSecret { get; set; } = string.Empty;

    /// <summary>
    /// Authorization endpoint URL
    /// </summary>
    public string AuthorizationUrl { get; set; } = string.Empty;

    /// <summary>
    /// Token endpoint URL
    /// </summary>
    public string TokenUrl { get; set; } = string.Empty;

    /// <summary>
    /// User API endpoint URL
    /// </summary>
    public string UserUrl { get; set; } = string.Empty;

    /// <summary>
    /// OAuth2 scopes to request
    /// </summary>
    public string Scope { get; set; } = "user:email";

    /// <summary>
    /// JSON path to user ID field (default: "id")
    /// </summary>
    public string UserIdPath { get; set; } = "id";

    /// <summary>
    /// JSON path to user login/username field (default: "login")
    /// </summary>
    public string UserLoginPath { get; set; } = "login";

    /// <summary>
    /// JSON path to user name field (default: "name")
    /// </summary>
    public string UserNamePath { get; set; } = "name";

    /// <summary>
    /// JSON path to user email field (default: "email")
    /// </summary>
    public string UserEmailPath { get; set; } = "email";
}
