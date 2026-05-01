using Quickspaces.ControlPlane.Core.Dtos.Workspace;

namespace Quickspaces.ControlPlane.Core.Services.Workspace;

/// <summary>
/// Service for explicit workspace lifecycle operations.
/// 
/// All methods must be invoked only via explicit API endpoints or user actions.
/// Do NOT call these methods from background services, event handlers, timers, or automatic reconciliation loops.
/// This service enforces the edge-triggered lifecycle model: adapters execute only when explicitly commanded.
/// Execution failures are represented explicitly by adapter/runner error responses and stored error metadata.
/// The control plane does not retry, poll, or perform automatic recovery when lifecycle requests fail.
/// </summary>
public interface IWorkspaceLifecycleService
{
    /// <summary>
    /// Start a workspace. Sets DesiredState=Running and invokes the execution adapter.
    /// MUST only be called via explicit user action or API endpoint.
    /// </summary>
    Task<WorkspaceDto> StartWorkspaceAsync(string workspaceId, CancellationToken cancellationToken = default);

    /// <summary>
    /// Stop a workspace. Sets DesiredState=Stopped and invokes the execution adapter.
    /// MUST only be called via explicit user action or API endpoint.
    /// </summary>
    Task<WorkspaceDto> StopWorkspaceAsync(string workspaceId, CancellationToken cancellationToken = default);

    /// <summary>
    /// Reconcile workspace runtime status with the adapter.
    /// Queries current execution state via adapter.StatusAsync() and updates ActualState.
    /// This is the ONLY method allowed to use StatusAsync to drive state decisions.
    /// 
    /// CRITICAL CONSTRAINT:
    /// - MUST only be called via explicit API endpoint (POST /api/v1/workspaces/{id}/reconcile)
    /// - MUST NOT be called from background services, event handlers, timers, or scheduled jobs
    /// - MUST NOT be called automatically or conditionally based on state comparison
    /// - MUST NOT be called in loops or periodic reconciliation
    /// 
    /// Violation of these constraints converts the control plane to an implicit reconciliation system,
    /// breaking the edge-triggered lifecycle model.
    /// </summary>
    Task<WorkspaceDto> ReconcileWorkspaceAsync(string workspaceId, CancellationToken cancellationToken = default);
}
