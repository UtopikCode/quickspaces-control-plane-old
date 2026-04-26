using Microsoft.Extensions.Logging;
using Quickspaces.ControlPlane.Core.Dtos.Runner;
using Quickspaces.ControlPlane.Core.Services.Runner;
using Quickspaces.ControlPlane.Infrastructure.Models;
using WorkspaceModel = Quickspaces.ControlPlane.Infrastructure.Models.Workspace;

namespace Quickspaces.ControlPlane.Infrastructure.Services.Workspace;

/// <summary>
/// Workspace execution adapter that forwards lifecycle commands to the runner HTTP API.
///
/// The Runner is an external execution service for the Control Plane.
/// User authentication and authorization end at the Control Plane.
/// Runner requests are authenticated using Control Plane service identity only.
/// The Runner does not receive or act on user OAuth tokens.
/// </summary>
public class RunnerHttpExecutionAdapter : IWorkspaceExecutionAdapter
{
    private readonly IRunnerClient _runnerClient;
    private readonly ILogger<RunnerHttpExecutionAdapter> _logger;

    /// <summary>
    /// Initializes a new instance of the <see cref="RunnerHttpExecutionAdapter"/> class.
    /// </summary>
    /// <param name="runnerClient">The runner client used to execute workspace lifecycle actions.</param>
    /// <param name="logger">The logger used for diagnostics.</param>
    public RunnerHttpExecutionAdapter(IRunnerClient runnerClient, ILogger<RunnerHttpExecutionAdapter> logger)
    {
        _runnerClient = runnerClient ?? throw new ArgumentNullException(nameof(runnerClient));
        _logger = logger ?? throw new ArgumentNullException(nameof(logger));
    }

    /// <summary>
    /// Starts the given workspace using the runner adapter.
    /// </summary>
    /// <param name="workspace">The workspace to start.</param>
    /// <param name="cancellationToken">A cancellation token.</param>
    /// <returns>The lifecycle execution result.</returns>
    public Task<WorkspaceExecutionResult> StartAsync(WorkspaceModel workspace, CancellationToken cancellationToken = default)
    {
        ValidateRunnerAssignment(workspace);
        return SendLifecycleRequestAsync(workspace.RunnerId!, workspace, "running", (runnerId, request, ct) => _runnerClient.StartWorkspaceAsync(runnerId, request, ct), cancellationToken);
    }

    /// <summary>
    /// Stops the given workspace using the runner adapter.
    /// </summary>
    /// <param name="workspace">The workspace to stop.</param>
    /// <param name="cancellationToken">A cancellation token.</param>
    /// <returns>The lifecycle execution result.</returns>
    public Task<WorkspaceExecutionResult> StopAsync(WorkspaceModel workspace, CancellationToken cancellationToken = default)
    {
        ValidateRunnerAssignment(workspace);
        return SendLifecycleRequestAsync(workspace.RunnerId!, workspace, "stopped", (runnerId, request, ct) => _runnerClient.StopWorkspaceAsync(runnerId, request, ct), cancellationToken);
    }

    /// <summary>
    /// Gets the current status of the runner-managed workspace.
    /// </summary>
    /// <param name="workspace">The workspace to query.</param>
    /// <param name="cancellationToken">A cancellation token.</param>
    /// <returns>The lifecycle execution result.</returns>
    public async Task<WorkspaceExecutionResult> StatusAsync(WorkspaceModel workspace, CancellationToken cancellationToken = default)
    {
        ValidateRunnerAssignment(workspace);
        var runnerResponse = await _runnerClient.GetWorkspaceStatusAsync(workspace.RunnerId!, workspace.Id.ToString(), cancellationToken);
        return MapRunnerResponse(runnerResponse);
    }

    private static void ValidateRunnerAssignment(WorkspaceModel workspace)
    {
        if (string.IsNullOrWhiteSpace(workspace.RunnerId))
        {
            throw new InvalidOperationException("Workspace is not assigned to a runner.");
        }
    }

    private async Task<WorkspaceExecutionResult> SendLifecycleRequestAsync(
        string runnerId,
        WorkspaceModel workspace,
        string desiredState,
        Func<string, RunnerWorkspaceActionRequest, CancellationToken, Task<RunnerWorkspaceResponse>> requestExecutor,
        CancellationToken cancellationToken)
    {
        var request = BuildActionRequest(workspace, desiredState);
        var runnerResponse = await requestExecutor(runnerId, request, cancellationToken);
        return MapRunnerResponse(runnerResponse);
    }

    private static RunnerWorkspaceActionRequest BuildActionRequest(WorkspaceModel workspace, string desiredState)
    {
        return new RunnerWorkspaceActionRequest
        {
            WorkspaceId = workspace.Id.ToString(),
            DesiredState = desiredState,
            AdapterType = workspace.AdapterType,
            ExecutionProfile = workspace.ExecutionProfile,
            RuntimeConfig = workspace.RuntimeConfig,
            Labels = workspace.Labels
        };
    }

    private static WorkspaceExecutionResult MapRunnerResponse(RunnerWorkspaceResponse runnerResponse)
    {
        return new WorkspaceExecutionResult
        {
            Status = runnerResponse.Status ?? "error",
            Message = runnerResponse.Message,
            Metadata = runnerResponse.Metadata,
            Error = runnerResponse.Error is null
                ? null
                : new WorkspaceExecutionError
                {
                    Code = runnerResponse.Error.Code,
                    Message = runnerResponse.Error.Message
                }
        };
    }
}
