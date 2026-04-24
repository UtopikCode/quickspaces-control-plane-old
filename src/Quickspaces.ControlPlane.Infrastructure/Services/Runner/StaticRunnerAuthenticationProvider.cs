using Microsoft.Extensions.Options;
using Quickspaces.ControlPlane.Core.Configuration;
using Quickspaces.ControlPlane.Core.Services.Runner;

namespace Quickspaces.ControlPlane.Infrastructure.Services.Runner;

/// <summary>
/// Provides a static service token for runner API authentication.
/// </summary>
public sealed class StaticRunnerAuthenticationProvider : IRunnerAuthenticationProvider
{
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

    public string Scheme { get; }
    public string Token { get; }
}
