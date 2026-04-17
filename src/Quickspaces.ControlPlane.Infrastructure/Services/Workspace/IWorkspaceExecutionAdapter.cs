using System.Collections.Generic;
using Quickspaces.ControlPlane.Infrastructure.Models;
using WorkspaceModel = Quickspaces.ControlPlane.Infrastructure.Models.Workspace;

namespace Quickspaces.ControlPlane.Infrastructure.Services.Workspace;

/// <summary>
/// Adapter contract for workspace runtime execution.
/// </summary>
public interface IWorkspaceExecutionAdapter
{
    Task<WorkspaceExecutionResult> StartAsync(WorkspaceModel workspace, CancellationToken cancellationToken = default);

    Task<WorkspaceExecutionResult> StopAsync(WorkspaceModel workspace, CancellationToken cancellationToken = default);

    Task<WorkspaceExecutionResult> StatusAsync(WorkspaceModel workspace, CancellationToken cancellationToken = default);
}

/// <summary>
/// Execution result returned by a workspace adapter.
/// </summary>
public sealed class WorkspaceExecutionResult
{
    /// <summary>
    /// Status returned by the adapter: running, stopped, transitioning, or error.
    /// </summary>
    public required string Status { get; set; }

    /// <summary>
    /// Optional human readable message.
    /// </summary>
    public string? Message { get; set; }

    /// <summary>
    /// Adapter diagnostic details for failed operations.
    /// </summary>
    public WorkspaceExecutionError? Error { get; set; }

    /// <summary>
    /// Optional adapter metadata such as endpoints or resource ids.
    /// </summary>
    public Dictionary<string, object>? Metadata { get; set; }
}

/// <summary>
/// Execution error details returned by an adapter.
/// </summary>
public sealed class WorkspaceExecutionError
{
    /// <summary>
    /// Adapter error code.
    /// </summary>
    public required string Code { get; set; }

    /// <summary>
    /// Adapter error message.
    /// </summary>
    public required string Message { get; set; }
}
