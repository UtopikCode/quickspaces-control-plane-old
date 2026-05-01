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
    /// Static service token used for runner API authentication.
    /// This token is a control-plane service secret and must never be derived from or forwarded from user GitHub OAuth credentials.
    /// Static service token authentication is supported for early v1 deployments only.
    /// Preferred long-term service authentication mechanisms are mTLS or cloud-native workload identity.
    /// </summary>
    public string ServiceToken { get; set; } = string.Empty;

    /// <summary>
    /// Authorization scheme for the service token.
    /// Defaults to Bearer.
    /// </summary>
    public string AuthenticationScheme { get; set; } = "Bearer";

    /// <summary>
    /// HTTP request timeout in seconds for runner API calls.
    /// </summary>
    public int TimeoutSeconds { get; set; } = 30;
}
