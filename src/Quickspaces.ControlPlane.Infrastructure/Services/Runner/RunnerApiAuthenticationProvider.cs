using System;
using System.Collections.Generic;
using System.Threading;
using System.Threading.Tasks;
using Microsoft.Kiota.Abstractions;
using Microsoft.Kiota.Abstractions.Authentication;
using Quickspaces.ControlPlane.Core.Services.Runner;

namespace Quickspaces.ControlPlane.Infrastructure.Services.Runner;

public sealed class RunnerApiAuthenticationProvider : IAuthenticationProvider
{
    private readonly IRunnerAuthenticationProvider _authenticationProvider;

    public RunnerApiAuthenticationProvider(IRunnerAuthenticationProvider authenticationProvider)
    {
        _authenticationProvider = authenticationProvider ?? throw new ArgumentNullException(nameof(authenticationProvider));
    }

    public Task AuthenticateRequestAsync(RequestInformation request, Dictionary<string, object>? additionalAuthenticationContext, CancellationToken cancellationToken)
    {
        ArgumentNullException.ThrowIfNull(request);

        var authorizationHeader = $"{_authenticationProvider.Scheme} {_authenticationProvider.Token}";
        request.Headers.TryAdd("Authorization", new[] { authorizationHeader });
        return Task.CompletedTask;
    }
}
