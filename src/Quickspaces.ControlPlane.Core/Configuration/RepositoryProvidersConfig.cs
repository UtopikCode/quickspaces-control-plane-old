namespace Quickspaces.ControlPlane.Core.Configuration;

/// <summary>
/// Configuration for repository providers available to workspaces.
/// </summary>
public class RepositoryProvidersConfig
{
    /// <summary>
    /// Configured repository providers keyed by provider slug.
    /// </summary>
    public Dictionary<string, RepositoryProviderConfig> Providers { get; set; } = new();
}

/// <summary>
/// Configuration for a single repository provider.
/// </summary>
public class RepositoryProviderConfig
{
    /// <summary>
    /// Display name for the provider.
    /// </summary>
    public string Name { get; set; } = string.Empty;

    /// <summary>
    /// Repository provider key/slug (for example, github, gitlab).
    /// </summary>
    public string Slug { get; set; } = string.Empty;

    /// <summary>
    /// Provider API base URL.
    /// </summary>
    public string ApiUrl { get; set; } = string.Empty;

    /// <summary>
    /// Template used to build repository URLs for this provider.
    /// </summary>
    public string RepositoryUrlTemplate { get; set; } = "https://{provider}.com/{owner}/{repo}";

    /// <summary>
    /// OAuth authorization URL for provider authentication, if applicable.
    /// </summary>
    public string? AuthorizationUrl { get; set; }

    /// <summary>
    /// OAuth token URL for provider authentication, if applicable.
    /// </summary>
    public string? TokenUrl { get; set; }

    /// <summary>
    /// Full endpoint URL for listing repositories for this provider.
    /// </summary>
    public string? RepoListUrl { get; set; }

    /// <summary>
    /// Path to append to the API base URL for listing repositories.
    /// </summary>
    public string? RepoListPath { get; set; }

    /// <summary>
    /// Default OAuth scope for the provider, if applicable.
    /// </summary>
    public string? Scope { get; set; }
}
