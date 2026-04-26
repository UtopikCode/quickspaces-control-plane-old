using System;
using System.Collections.Generic;
using System.Threading;
using System.Threading.Tasks;
using Microsoft.Kiota.Abstractions;
using Microsoft.Kiota.Abstractions.Authentication;
using Quickspaces.ControlPlane.Core.Services.Runner;

namespace Quickspaces.ControlPlane.Infrastructure.Services.Runner;

/// <summary>
/// A Kiota authentication provider that attaches runner service credentials to requests.
/// </summary>
public sealed class RunnerApiAuthenticationProvider : IAuthenticationProvider
{
    private readonly IRunnerAuthenticationProvider _authenticationProvider;

    /// <summary>
    /// Initializes a new instance of the <see cref="RunnerApiAuthenticationProvider"/> class.
    /// </summary>
    /// <param name="authenticationProvider">The underlying runner authentication provider.</param>
    public RunnerApiAuthenticationProvider(IRunnerAuthenticationProvider authenticationProvider)
    {
        _authenticationProvider = authenticationProvider ?? throw new ArgumentNullException(nameof(authenticationProvider));
    }

    /// <summary>
    /// Adds the runner authentication header to the outgoing request.
    /// </summary>
    /// <param name="request">The request information to authenticate.</param>
    /// <param name="additionalAuthenticationContext">Additional context for authentication.</param>
    /// <param name="cancellationToken">A cancellation token.</param>
    public Task AuthenticateRequestAsync(RequestInformation request, Dictionary<string, object>? additionalAuthenticationContext, CancellationToken cancellationToken)
    {
        ArgumentNullException.ThrowIfNull(request);

        var authorizationHeader = $"{_authenticationProvider.Scheme} {_authenticationProvider.Token}";
        request.Headers.TryAdd("Authorization", new[] { authorizationHeader });
        return Task.CompletedTask;
    }
}
