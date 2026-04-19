using System;
using System.Collections.Generic;
using Microsoft.Extensions.Configuration;
using QuickSpaces.Execution.Aws;
using QuickSpaces.Execution.Contracts;
using Quickspaces.ControlPlane.Infrastructure.Models;
using ControlPlaneWorkspace = Quickspaces.ControlPlane.Infrastructure.Models.Workspace;
using ExecutionContextContract = QuickSpaces.Execution.Contracts.ExecutionContext;

namespace Quickspaces.ControlPlane.Infrastructure.Services.Workspace;

/// <summary>
/// Passive execution bridge from the control plane workspace model into the QuickSpaces execution SDK.
/// </summary>
/// <remarks>
/// ARCHITECTURE:
/// This adapter is invoked ONLY by explicit lifecycle commands through IWorkspaceLifecycleService:
/// - StartAsync() ← called from StartWorkspaceAsync()
/// - StopAsync() ← called from StopWorkspaceAsync()
/// - StatusAsync() ← called from ReconcileWorkspaceAsync() ONLY (endpoint-driven)
/// 
/// CONSTRAINTS (MANDATORY):
/// - MUST NOT decide when to start/stop or retry
/// - MUST NOT compare desired_state vs actual_state to drive behavior
/// - MUST NOT persist data to control plane database
/// - MUST NOT be called from background services, event handlers, or timers
/// - MUST NOT evolve into a reconciler/controller pattern
/// - StatusAsync MUST NEVER drive state changes except through explicit ReconcileWorkspaceAsync
/// 
/// If any of these constraints are violated, the system converts from edge-triggered to implicit
/// reconciliation, breaking the control plane architecture.
/// </remarks>
public class QuickSpacesExecutionAdapter : IWorkspaceExecutionAdapter
{
    private readonly IExecutionAdapter _innerAdapter;
    private readonly string _provider;

    /// <summary>
    /// Initializes a new instance of <see cref="QuickSpacesExecutionAdapter"/>.
    /// </summary>
    /// <param name="configuration">Application configuration for execution adapter selection.</param>
    public QuickSpacesExecutionAdapter(IConfiguration configuration)
    {
        _provider = configuration["Execution:AdapterType"]?.Trim().ToLowerInvariant() ?? "aws";
        _innerAdapter = _provider switch
        {
            "aws" => new AwsExecutionAdapter(configuration["Execution:Aws:Region"] ?? "us-east-1"),
            _ => throw new NotSupportedException($"Unsupported execution adapter: {_provider}")
        };
    }

    /// <summary>
    /// Start workspace execution without an explicit correlation identifier.
    /// </summary>
    /// <param name="workspace">The control plane workspace model.</param>
    /// <param name="cancellationToken">Cancellation token for the start operation.</param>
    /// <returns>The observed execution result.</returns>
    public Task<WorkspaceExecutionResult> StartAsync(ControlPlaneWorkspace workspace, CancellationToken cancellationToken = default)
        => StartAsync(workspace, null, cancellationToken);

    /// <summary>
    /// Start workspace execution with an optional correlation identifier.
    /// </summary>
    /// <param name="workspace">The control plane workspace model.</param>
    /// <param name="correlationId">Optional correlation id for traceability.</param>
    /// <param name="cancellationToken">Cancellation token for the start operation.</param>
    /// <returns>The observed execution result.</returns>
    public async Task<WorkspaceExecutionResult> StartAsync(ControlPlaneWorkspace workspace, string? correlationId, CancellationToken cancellationToken = default)
    {
        var observedState = await _innerAdapter.StartAsync(CreateExecutionContext(workspace, correlationId), ToExecutionWorkspace(workspace));
        return MapResult(observedState);
    }

    /// <summary>
    /// Stop workspace execution without an explicit correlation identifier.
    /// </summary>
    /// <param name="workspace">The control plane workspace model.</param>
    /// <param name="cancellationToken">Cancellation token for the stop operation.</param>
    /// <returns>The observed execution result.</returns>
    public Task<WorkspaceExecutionResult> StopAsync(ControlPlaneWorkspace workspace, CancellationToken cancellationToken = default)
        => StopAsync(workspace, null, cancellationToken);

    /// <summary>
    /// Stop workspace execution with an optional correlation identifier.
    /// </summary>
    /// <param name="workspace">The control plane workspace model.</param>
    /// <param name="correlationId">Optional correlation id for traceability.</param>
    /// <param name="cancellationToken">Cancellation token for the stop operation.</param>
    /// <returns>The observed execution result.</returns>
    public async Task<WorkspaceExecutionResult> StopAsync(ControlPlaneWorkspace workspace, string? correlationId, CancellationToken cancellationToken = default)
    {
        var observedState = await _innerAdapter.StopAsync(CreateExecutionContext(workspace, correlationId), ToExecutionWorkspace(workspace));
        return MapResult(observedState);
    }

    /// <summary>
    /// Query current workspace execution status (diagnostic inspection only).
    /// 
    /// PERMITTED CALLERS:
    /// - IWorkspaceLifecycleService.ReconcileWorkspaceAsync() [endpoint-driven reconciliation]
    /// - User-initiated status queries via API
    /// - Monitoring/diagnostic endpoints
    /// 
    /// FORBIDDEN CALLERS:
    /// - Background services or hosted services
    /// - Event handlers, timers, scheduled jobs
    /// - Automatic reconciliation loops
    /// - Any implicit state-inference or auto-healing logic
    /// 
    /// This method must NEVER drive lifecycle decisions except through explicit ReconcileWorkspaceAsync.
    /// </summary>
    public Task<WorkspaceExecutionResult> StatusAsync(ControlPlaneWorkspace workspace, CancellationToken cancellationToken = default)
        => StatusAsync(workspace, null, cancellationToken);

    /// <summary>
    /// Query current workspace execution status with correlation ID.
    /// Caller may provide a correlation id for traceability.
    /// See StatusAsync(ControlPlaneWorkspace) for usage constraints.
    /// </summary>
    public async Task<WorkspaceExecutionResult> StatusAsync(ControlPlaneWorkspace workspace, string? correlationId, CancellationToken cancellationToken = default)
    {
        var observedState = await _innerAdapter.StatusAsync(CreateExecutionContext(workspace, correlationId), ToExecutionWorkspace(workspace));
        return MapResult(observedState);
    }

    private ExecutionContextContract CreateExecutionContext(ControlPlaneWorkspace workspace, string? correlationId)
    {
        return new ExecutionContextContract
        {
            CorrelationId = !string.IsNullOrWhiteSpace(correlationId)
                ? correlationId!
                : Guid.NewGuid().ToString(),
            WorkspaceId = workspace.Id.ToString(),
            Provider = _provider,
            RequestedAt = DateTime.UtcNow,
            TenantId = workspace.OwnerId.ToString()
        };
    }

    private static QuickSpaces.Execution.Contracts.Workspace ToExecutionWorkspace(ControlPlaneWorkspace workspace)
    {
        return new QuickSpaces.Execution.Contracts.Workspace
        {
            Id = workspace.Id.ToString(),
            Name = string.IsNullOrEmpty(workspace.RepositoryUrl)
                ? $"{workspace.RepositoryOwner}/{workspace.RepositoryName}@{workspace.Ref}"
                : workspace.RepositoryUrl,
            Description = workspace.RepositoryUrl,
            RuntimeConfig = new Dictionary<string, object>(),
            EnvironmentVariables = new Dictionary<string, string>(),
            Labels = workspace.Labels ?? new Dictionary<string, string>(),
            CreatedAt = workspace.CreatedAt,
            UpdatedAt = workspace.UpdatedAt
        };
    }

    private static WorkspaceExecutionResult MapResult(ObservedState observedState)
    {
        return new WorkspaceExecutionResult
        {
            Status = observedState.Status,
            Message = observedState.Message,
            Metadata = observedState.Metadata,
            Error = observedState.Error is null ? null : new WorkspaceExecutionError
            {
                Code = observedState.Error.Code,
                Message = observedState.Error.Message
            }
        };
    }
}
