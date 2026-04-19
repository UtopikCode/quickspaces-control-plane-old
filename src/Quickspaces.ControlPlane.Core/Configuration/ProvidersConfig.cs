namespace Quickspaces.ControlPlane.Core.Configuration;

/// <summary>
/// Configuration for repository providers available to workspaces.
/// </summary>
public class ProvidersConfig
{
    /// <summary>
    /// Configured providers keyed by provider slug.
    /// </summary>
    public Dictionary<string, ProviderConfig> Providers { get; set; } = new();
}

/// <summary>
/// Configuration for a single provider.
/// </summary>
public class ProviderConfig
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

    private string[]? _scopes;

    /// <summary>
    /// Default OAuth scope for the provider, if applicable.
    /// When bound from configuration, this can be either a string or a string array.
    /// </summary>
    public string? Scope
    {
        get => _scopes == null || _scopes.Length == 0
            ? null
            : string.Join(" ", _scopes);
        set => _scopes = string.IsNullOrWhiteSpace(value)
            ? Array.Empty<string>()
            : value.Split(' ', StringSplitOptions.RemoveEmptyEntries);
    }

    /// <summary>
    /// Default OAuth scope values as a string array.
    /// This property is used for configuration binding but is not serialized in API responses.
    /// </summary>
    [System.Text.Json.Serialization.JsonIgnore]
    public string[]? Scopes
    {
        get => _scopes;
        set => _scopes = value;
    }
}
