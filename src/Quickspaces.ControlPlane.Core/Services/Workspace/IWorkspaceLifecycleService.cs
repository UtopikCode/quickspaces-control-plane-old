using Quickspaces.ControlPlane.Core.Dtos.Workspace;

namespace Quickspaces.ControlPlane.Core.Services.Workspace;

/// <summary>
/// Service for explicit workspace lifecycle operations.
/// </summary>
public interface IWorkspaceLifecycleService
{
    Task<WorkspaceDto> StartWorkspaceAsync(string workspaceId, CancellationToken cancellationToken = default);

    Task<WorkspaceDto> StopWorkspaceAsync(string workspaceId, CancellationToken cancellationToken = default);

    Task<WorkspaceDto> PauseWorkspaceAsync(string workspaceId, CancellationToken cancellationToken = default);

    Task<WorkspaceDto> ReconcileWorkspaceAsync(string workspaceId, CancellationToken cancellationToken = default);
}
