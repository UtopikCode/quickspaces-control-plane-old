using System.Collections.Generic;
using Quickspaces.ControlPlane.Infrastructure.Models;
using WorkspaceModel = Quickspaces.ControlPlane.Infrastructure.Models.Workspace;

namespace Quickspaces.ControlPlane.Infrastructure.Services.Workspace;

/// <summary>
/// Adapter contract for workspace runtime execution.
/// 
/// This adapter is a PASSIVE execution bridge. It does not decide when to execute.
/// All invocations must originate from explicit lifecycle commands (Start, Stop, Reconcile).
/// </summary>
public interface IWorkspaceExecutionAdapter
{
    /// <summary>
    /// Execute a workspace start operation.
    /// Called only from IWorkspaceLifecycleService.StartWorkspaceAsync().
    /// </summary>
    Task<WorkspaceExecutionResult> StartAsync(WorkspaceModel workspace, CancellationToken cancellationToken = default);

    /// <summary>
    /// Execute a workspace stop operation.
    /// Called only from IWorkspaceLifecycleService.StopWorkspaceAsync().
    /// </summary>
    Task<WorkspaceExecutionResult> StopAsync(WorkspaceModel workspace, CancellationToken cancellationToken = default);

    /// <summary>
    /// Query current workspace execution status (diagnostic inspection only).
    /// 
    /// IMPORTANT: This method must never be called to drive automatic reconciliation, retry logic, or state inference.
    /// The ONLY exception is IWorkspaceLifecycleService.ReconcileWorkspaceAsync(), which is explicitly endpoint-driven.
    /// 
    /// Called from:
    /// - IWorkspaceLifecycleService.ReconcileWorkspaceAsync() [ONLY permitted use case for state-driven decisions]
    /// - Diagnostic/monitoring endpoints
    /// - User-initiated status queries
    /// 
    /// NOT called from:
    /// - Background services or hosted services
    /// - Event handlers or timers
    /// - Implicit reconciliation or auto-healing loops
    /// - Conditional logic comparing desired_state vs actual_state without explicit user action
    /// </summary>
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
    /// This can represent runner rejection, partial execution, or underlying infrastructure failure.
    /// The control plane records the failure and preserves the error metadata without retrying.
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
