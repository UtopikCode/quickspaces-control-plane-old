namespace Quickspaces.ControlPlane.Core.Services.Runner;

/// <summary>
/// Provides authentication information for service-to-service runner API calls.
/// </summary>
public interface IRunnerAuthenticationProvider
{
    /// <summary>
    /// HTTP authorization scheme used for runner requests.
    /// </summary>
    string Scheme { get; }

    /// <summary>
    /// Authentication token used for runner requests.
    /// </summary>
    string Token { get; }
}
