using Microsoft.EntityFrameworkCore;
using Microsoft.Extensions.Logging;
using Quickspaces.ControlPlane.Core.Dtos.Workspace;
using Quickspaces.ControlPlane.Core.Services.Identity;
using Quickspaces.ControlPlane.Core.Services.Workspace;
using Quickspaces.ControlPlane.Infrastructure.Data;
using Quickspaces.ControlPlane.Infrastructure.Models;
using WorkspaceModel = Quickspaces.ControlPlane.Infrastructure.Models.Workspace;

namespace Quickspaces.ControlPlane.Infrastructure.Services.Workspace;

/// <summary>
/// Workspace lifecycle service that executes explicit start/stop/reconcile operations.
/// </summary>
public class WorkspaceLifecycleService : IWorkspaceLifecycleService
{
    private readonly ControlPlaneDbContext _dbContext;
    private readonly ILogger<WorkspaceLifecycleService> _logger;
    private readonly IUserContext _userContext;
    private readonly IWorkspaceExecutionAdapter? _executionAdapter;

    /// <summary>
    /// Initializes a new instance of <see cref="WorkspaceLifecycleService" />.
    /// </summary>
    public WorkspaceLifecycleService(
        ControlPlaneDbContext dbContext,
        ILogger<WorkspaceLifecycleService> logger,
        IUserContext userContext,
        IWorkspaceExecutionAdapter? executionAdapter = null)
    {
        _dbContext = dbContext ?? throw new ArgumentNullException(nameof(dbContext));
        _logger = logger ?? throw new ArgumentNullException(nameof(logger));
        _userContext = userContext ?? throw new ArgumentNullException(nameof(userContext));
        _executionAdapter = executionAdapter;
    }

    /// <summary>
    /// Start workspace execution via the adapter.
    /// </summary>
    public async Task<WorkspaceDto> StartWorkspaceAsync(string workspaceId, CancellationToken cancellationToken = default)
    {
        var workspace = await LoadWorkspaceAsync(workspaceId, cancellationToken);
        ValidateLifecycleOperation(workspace, "start");

        workspace.DesiredState = WorkspaceDesiredState.Running;
        workspace.LastStateChangeAt = DateTime.UtcNow;
        workspace.LastErrorMessage = null;
        workspace.LastErrorAt = null;
        workspace.UpdatedAt = DateTime.UtcNow;
        await _dbContext.SaveChangesAsync(cancellationToken);

        try
        {
            var result = await ExecutionAdapter.StartAsync(workspace, cancellationToken);
            return await FinalizeLifecycleAsync(workspace, result, WorkspaceActualState.Starting, WorkspaceActualState.Running, cancellationToken);
        }
        catch (Exception ex)
        {
            await PersistLifecycleErrorAsync(workspace, ex, cancellationToken);
            throw;
        }
    }

    /// <summary>
    /// Stop workspace execution via the adapter.
    /// </summary>
    public async Task<WorkspaceDto> StopWorkspaceAsync(string workspaceId, CancellationToken cancellationToken = default)
    {
        var workspace = await LoadWorkspaceAsync(workspaceId, cancellationToken);
        ValidateLifecycleOperation(workspace, "stop");

        workspace.DesiredState = WorkspaceDesiredState.Stopped;
        workspace.LastStateChangeAt = DateTime.UtcNow;
        workspace.LastErrorMessage = null;
        workspace.LastErrorAt = null;
        workspace.UpdatedAt = DateTime.UtcNow;
        await _dbContext.SaveChangesAsync(cancellationToken);

        try
        {
            var result = await ExecutionAdapter.StopAsync(workspace, cancellationToken);
            return await FinalizeLifecycleAsync(workspace, result, WorkspaceActualState.Stopping, WorkspaceActualState.Stopped, cancellationToken);
        }
        catch (Exception ex)
        {
            await PersistLifecycleErrorAsync(workspace, ex, cancellationToken);
            throw;
        }
    }

    /// <summary>
    /// Reconcile workspace runtime status with the adapter.
    /// 
    /// This is the ONLY operation allowed to call StatusAsync for state-driving decisions.
    /// It must be invoked ONLY via explicit API endpoint: POST /api/v1/workspaces/{id}/reconcile
    /// 
    /// ARCHITECTURAL CONSTRAINT:
    /// This method is permitted to use StatusAsync to update ActualState because it is always
    /// explicitly triggered by the user/API layer, never automatically. This is enforced by
    /// the WorkspacesController routing layer.
    /// 
    /// If this method is ever called from background services, event handlers, timers, or
    /// any automatic process, it violates the edge-triggered lifecycle model.
    /// </summary>
    public async Task<WorkspaceDto> ReconcileWorkspaceAsync(string workspaceId, CancellationToken cancellationToken = default)
    {
        var workspace = await LoadWorkspaceAsync(workspaceId, cancellationToken);

        try
        {
            // StatusAsync is diagnostic, but permitted here because this method is endpoint-only.
            var result = await ExecutionAdapter.StatusAsync(workspace, cancellationToken);
            workspace.ActualState = MapReconcileObservedStatus(result.Status, workspace.DesiredState);

            if (result.Error is not null || workspace.ActualState == WorkspaceActualState.Error)
            {
                workspace.ActualState = WorkspaceActualState.Error;
                workspace.LastErrorMessage = result.Error?.Message ?? result.Message;
                workspace.LastErrorAt = DateTime.UtcNow;
            }
            else
            {
                workspace.LastErrorMessage = null;
                workspace.LastErrorAt = null;
            }

            workspace.UpdatedAt = DateTime.UtcNow;
            await _dbContext.SaveChangesAsync(cancellationToken);
            return MapToDto(workspace);
        }
        catch (Exception ex)
        {
            await PersistLifecycleErrorAsync(workspace, ex, cancellationToken);
            throw;
        }
    }

    private async Task<WorkspaceDto> FinalizeLifecycleAsync(
        WorkspaceModel workspace,
        WorkspaceExecutionResult result,
        WorkspaceActualState inProgressState,
        WorkspaceActualState successState,
        CancellationToken cancellationToken)
    {
        workspace.ActualState = MapObservedStatusToActualState(result.Status, inProgressState, successState, workspace.DesiredState);

        if (result.Error is not null || workspace.ActualState == WorkspaceActualState.Error)
        {
            workspace.ActualState = WorkspaceActualState.Error;
            workspace.LastErrorMessage = result.Error?.Message ?? result.Message;
            workspace.LastErrorAt = DateTime.UtcNow;
        }
        else
        {
            workspace.LastErrorMessage = null;
            workspace.LastErrorAt = null;
        }

        workspace.UpdatedAt = DateTime.UtcNow;
        await _dbContext.SaveChangesAsync(cancellationToken);
        return MapToDto(workspace);
    }

    private static WorkspaceActualState MapObservedStatusToActualState(
        string status,
        WorkspaceActualState inProgressState,
        WorkspaceActualState successState,
        WorkspaceDesiredState desiredState)
    {
        return status.Trim().ToLowerInvariant() switch
        {
            "running" => WorkspaceActualState.Running,
            "stopped" => successState,
            "transitioning" => inProgressState,
            _ => WorkspaceActualState.Error
        };
    }

    private static WorkspaceActualState MapReconcileObservedStatus(string status, WorkspaceDesiredState desiredState)
    {
        return status.Trim().ToLowerInvariant() switch
        {
            "running" => WorkspaceActualState.Running,
            "stopped" => WorkspaceActualState.Stopped,
            "transitioning" => desiredState switch
            {
                WorkspaceDesiredState.Running => WorkspaceActualState.Starting,
                WorkspaceDesiredState.Stopped => WorkspaceActualState.Stopping,
                _ => WorkspaceActualState.Unknown
            },
            _ => WorkspaceActualState.Error
        };
    }

    private async Task PersistLifecycleErrorAsync(WorkspaceModel workspace, Exception exception, CancellationToken cancellationToken)
    {
        _logger.LogError(exception, "Lifecycle operation failed for workspace {WorkspaceId}", workspace.Id);

        workspace.ActualState = WorkspaceActualState.Error;
        workspace.LastErrorMessage = exception.Message;
        workspace.LastErrorAt = DateTime.UtcNow;
        workspace.UpdatedAt = DateTime.UtcNow;

        await _dbContext.SaveChangesAsync(cancellationToken);
    }

    private void ValidateLifecycleOperation(WorkspaceModel workspace, string operation)
    {
        if (workspace.DesiredState == WorkspaceDesiredState.Deleted)
        {
            throw new InvalidOperationException($"Cannot {operation} a deleted workspace.");
        }

        if (string.Equals(operation, "start", StringComparison.OrdinalIgnoreCase))
        {
            if (workspace.DesiredState == WorkspaceDesiredState.Running)
            {
                throw new InvalidOperationException("Cannot start workspace; desired state is already running.");
            }

            if (workspace.ActualState == WorkspaceActualState.Running || workspace.ActualState == WorkspaceActualState.Starting)
            {
                throw new InvalidOperationException("Cannot start workspace; workspace is already running or starting.");
            }
        }

        if (string.Equals(operation, "stop", StringComparison.OrdinalIgnoreCase))
        {
            if (workspace.DesiredState == WorkspaceDesiredState.Stopped)
            {
                throw new InvalidOperationException("Cannot stop workspace; desired state is already stopped.");
            }

            if (workspace.ActualState == WorkspaceActualState.Stopped || workspace.ActualState == WorkspaceActualState.Stopping)
            {
                throw new InvalidOperationException("Cannot stop workspace; workspace is already stopped or stopping.");
            }
        }
    }

    private async Task<WorkspaceModel> LoadWorkspaceAsync(string workspaceId, CancellationToken cancellationToken)
    {
        if (!Guid.TryParse(workspaceId, out var guid))
        {
            throw new FormatException($"Invalid workspace ID format: {workspaceId}");
        }

        var ownerId = _userContext.UserId;
        var workspace = await _dbContext.Workspaces.FirstOrDefaultAsync(w => w.Id == guid && w.OwnerId == ownerId, cancellationToken);
        if (workspace == null)
        {
            throw new KeyNotFoundException($"Workspace with ID '{workspaceId}' not found");
        }

        return workspace;
    }

    private static WorkspaceDto MapToDto(WorkspaceModel workspace)
    {
        return new WorkspaceDto
        {
            WorkspaceId = workspace.Id.ToString(),
            AccountId = workspace.OwnerId.ToString(),
            Source = new WorkspaceSource
            {
                Config = new WorkspaceSourceConfig
                {
                    Provider = workspace.RepositoryProvider,
                    Owner = workspace.RepositoryOwner,
                    Repo = workspace.RepositoryName,
                    Ref = workspace.Ref
                }
            },
            AdapterType = workspace.AdapterType,
            RuntimeConfig = workspace.RuntimeConfig,
            ExecutionProfile = workspace.ExecutionProfile,
            DesiredState = workspace.DesiredState.ToString().ToLower(),
            ActualState = workspace.ActualState.ToString().ToLower(),
            RunnerId = workspace.RunnerId,
            Labels = workspace.Labels,
            TtlPolicy = workspace.TtlPolicy,
            Error = workspace.LastErrorMessage is null ? null : new WorkspaceError
            {
                Code = "adapter_error",
                Message = workspace.LastErrorMessage,
                Timestamp = workspace.LastErrorAt ?? workspace.UpdatedAt
            },
            Timestamps = new WorkspaceTimestamps
            {
                CreatedAt = workspace.CreatedAt,
                UpdatedAt = workspace.UpdatedAt,
                LastStateChangeAt = workspace.LastStateChangeAt
            }
        };
    }

    private IWorkspaceExecutionAdapter ExecutionAdapter => _executionAdapter ?? throw new InvalidOperationException("Workspace execution adapter is not configured.");
}
