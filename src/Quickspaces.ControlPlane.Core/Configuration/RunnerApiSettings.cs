namespace Quickspaces.ControlPlane.Core.Configuration;

/// <summary>
/// Settings required to call the runner HTTP API.
/// </summary>
public sealed class RunnerApiSettings
{
    /// <summary>
    /// Base URL for the runner HTTP API.
    /// </summary>
    public string BaseUrl { get; set; } = string.Empty;

    /// <summary>
    /// HTTP request timeout in seconds for runner API calls.
    /// </summary>
    public int TimeoutSeconds { get; set; } = 30;
}
