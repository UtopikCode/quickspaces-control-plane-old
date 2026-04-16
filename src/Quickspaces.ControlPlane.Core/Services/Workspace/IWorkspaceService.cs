using Quickspaces.ControlPlane.Core.Dtos.Workspace;

namespace Quickspaces.ControlPlane.Core.Services.Workspace;

/// <summary>
/// Service for workspace management operations
/// </summary>
public interface IWorkspaceService
{
    /// <summary>
    /// Create a new workspace
    /// </summary>
    Task<WorkspaceDto> CreateWorkspaceAsync(WorkspaceCreateRequest request, CancellationToken cancellationToken = default);

    /// <summary>
    /// List all workspaces
    /// </summary>
    Task<List<WorkspaceDto>> ListWorkspacesAsync(CancellationToken cancellationToken = default);

    /// <summary>
    /// Get a workspace by ID
    /// </summary>
    Task<WorkspaceDto> GetWorkspaceAsync(string workspaceId, CancellationToken cancellationToken = default);

    /// <summary>
    /// Update a workspace
    /// </summary>
    Task<WorkspaceDto> UpdateWorkspaceAsync(string workspaceId, WorkspaceCreateRequest request, CancellationToken cancellationToken = default);

    /// <summary>
    /// Delete a workspace
    /// </summary>
    Task DeleteWorkspaceAsync(string workspaceId, CancellationToken cancellationToken = default);
}
