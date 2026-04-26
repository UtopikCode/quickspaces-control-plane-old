using Microsoft.Extensions.Options;
using Quickspaces.ControlPlane.Core.Configuration;
using Quickspaces.ControlPlane.Core.Services.Runner;

namespace Quickspaces.ControlPlane.Infrastructure.Services.Runner;

/// <summary>
/// Provides a static service token for runner API authentication.
/// </summary>
public sealed class StaticRunnerAuthenticationProvider : IRunnerAuthenticationProvider
{
    /// <summary>
    /// Initializes a new instance of the <see cref="StaticRunnerAuthenticationProvider"/> class.
    /// </summary>
    /// <param name="runnerApiSettings">The runner API settings used to configure credentials.</param>
    public StaticRunnerAuthenticationProvider(IOptions<RunnerApiSettings> runnerApiSettings)
    {
        var settings = runnerApiSettings?.Value ?? throw new ArgumentNullException(nameof(runnerApiSettings));

        if (string.IsNullOrWhiteSpace(settings.ServiceToken))
        {
            throw new InvalidOperationException("Runner API service token is not configured. Set Execution:RunnerApi:ServiceToken.");
        }

        Scheme = string.IsNullOrWhiteSpace(settings.AuthenticationScheme)
            ? "Bearer"
            : settings.AuthenticationScheme.Trim();
        Token = settings.ServiceToken.Trim();
    }

    /// <summary>
    /// The authentication scheme used for runner API requests.
    /// </summary>
    public string Scheme { get; }

    /// <summary>
    /// The bearer token used for runner API requests.
    /// </summary>
    public string Token { get; }
}
