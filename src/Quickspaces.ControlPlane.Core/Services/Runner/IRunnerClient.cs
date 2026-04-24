using System.Collections.Generic;
using System.Threading;
using System.Threading.Tasks;
using Quickspaces.ControlPlane.Core.Dtos.Runner;

namespace Quickspaces.ControlPlane.Core.Services.Runner;

/// <summary>
/// HTTP client contract for the external runner API.
/// </summary>
public interface IRunnerClient
{
    /// <summary>
    /// Request the runner to start the workspace.
    /// </summary>
    Task<RunnerWorkspaceResponse> StartWorkspaceAsync(string runnerId, RunnerWorkspaceActionRequest request, CancellationToken cancellationToken = default);

    /// <summary>
    /// Request the runner to stop the workspace.
    /// </summary>
    Task<RunnerWorkspaceResponse> StopWorkspaceAsync(string runnerId, RunnerWorkspaceActionRequest request, CancellationToken cancellationToken = default);

    /// <summary>
    /// Query the runner for the current workspace status.
    /// </summary>
    Task<RunnerWorkspaceResponse> GetWorkspaceStatusAsync(string runnerId, string workspaceId, CancellationToken cancellationToken = default);
}
