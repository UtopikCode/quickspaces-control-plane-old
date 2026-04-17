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
/// Adapter bridge from the control plane workspace model to the QuickSpaces execution SDK.
/// </summary>
public class QuickSpacesExecutionAdapter : IWorkspaceExecutionAdapter
{
    private readonly AwsExecutionAdapter _innerAdapter;

    public QuickSpacesExecutionAdapter(IConfiguration configuration)
    {
        var region = configuration["Execution:Aws:Region"] ?? "us-east-1";
        _innerAdapter = new AwsExecutionAdapter(region);
    }

    public async Task<WorkspaceExecutionResult> StartAsync(ControlPlaneWorkspace workspace, CancellationToken cancellationToken = default)
    {
        var observedState = await _innerAdapter.StartAsync(CreateExecutionContext(workspace), ToExecutionWorkspace(workspace));
        return MapResult(observedState);
    }

    public async Task<WorkspaceExecutionResult> StopAsync(ControlPlaneWorkspace workspace, CancellationToken cancellationToken = default)
    {
        var observedState = await _innerAdapter.StopAsync(CreateExecutionContext(workspace), ToExecutionWorkspace(workspace));
        return MapResult(observedState);
    }

    public async Task<WorkspaceExecutionResult> StatusAsync(ControlPlaneWorkspace workspace, CancellationToken cancellationToken = default)
    {
        var observedState = await _innerAdapter.StatusAsync(CreateExecutionContext(workspace), ToExecutionWorkspace(workspace));
        return MapResult(observedState);
    }

    private static ExecutionContextContract CreateExecutionContext(ControlPlaneWorkspace workspace)
    {
        return new ExecutionContextContract
        {
            CorrelationId = Guid.NewGuid().ToString(),
            WorkspaceId = workspace.Id.ToString(),
            Provider = "aws",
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
