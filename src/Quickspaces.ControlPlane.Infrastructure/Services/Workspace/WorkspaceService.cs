using System;
using Microsoft.EntityFrameworkCore;
using Microsoft.Extensions.Logging;
using Quickspaces.ControlPlane.Core.Dtos.Workspace;
using Quickspaces.ControlPlane.Core.Services.Identity;
using Quickspaces.ControlPlane.Core.Services.Workspace;
using Quickspaces.ControlPlane.Infrastructure.Data;
using Quickspaces.ControlPlane.Infrastructure.Models;

namespace Quickspaces.ControlPlane.Infrastructure.Services.Workspace;

/// <summary>
/// Workspace service implementation
/// </summary>
public class WorkspaceService : IWorkspaceService
{
    private readonly ControlPlaneDbContext _dbContext;
    private readonly ILogger<WorkspaceService> _logger;
    private readonly IUserContext _userContext;

    /// <summary>
    /// Initializes a new instance of <see cref="WorkspaceService" />
    /// </summary>
    public WorkspaceService(
        ControlPlaneDbContext dbContext,
        ILogger<WorkspaceService> logger,
        IUserContext userContext)
    {
        _dbContext = dbContext ?? throw new ArgumentNullException(nameof(dbContext));
        _logger = logger ?? throw new ArgumentNullException(nameof(logger));
        _userContext = userContext ?? throw new ArgumentNullException(nameof(userContext));
    }

    /// <summary>
    /// Create a new workspace
    /// </summary>
    public async Task<WorkspaceDto> CreateWorkspaceAsync(WorkspaceCreateRequest request, CancellationToken cancellationToken = default)
    {
        _logger.LogInformation("Creating workspace for {RepoOwner}/{RepoName}", request.RepoOwner, request.RepoName);

        var repositoryUrl = BuildRepositoryUrl(request.RepoProvider, request.RepoOwner, request.RepoName);

        var workspace = new Models.Workspace
        {
            OwnerId = _userContext.UserId,
            RepositoryOwner = request.RepoOwner,
            RepositoryName = request.RepoName,
            RepositoryProvider = request.RepoProvider,
            RepositoryUrl = repositoryUrl,
            Ref = request.Ref,
            DesiredState = Models.WorkspaceDesiredState.Stopped,
            ActualState = Models.WorkspaceActualState.Unknown,
            AdapterType = request.AdapterType,
            RuntimeConfig = request.RuntimeConfig,
            ExecutionProfile = request.ExecutionProfile,
            Labels = request.Labels,
            TtlPolicy = request.TtlPolicy,
            CreatedAt = DateTime.UtcNow,
            UpdatedAt = DateTime.UtcNow,
            LastStateChangeAt = DateTime.UtcNow
        };

        _dbContext.Workspaces.Add(workspace);
        await _dbContext.SaveChangesAsync(cancellationToken);

        return MapToDto(workspace);
    }

    /// <summary>
    /// List all workspaces
    /// </summary>
    public async Task<List<WorkspaceDto>> ListWorkspacesAsync(CancellationToken cancellationToken = default)
    {
        var ownerId = _userContext.UserId;
        _logger.LogInformation("Listing workspaces for owner {OwnerId}", ownerId);

        var workspaces = await _dbContext.Workspaces
            .Where(w => w.OwnerId == ownerId)
            .ToListAsync(cancellationToken);

        return workspaces.Select(MapToDto).ToList();
    }

    /// <summary>
    /// Get a workspace by ID
    /// </summary>
    public async Task<WorkspaceDto> GetWorkspaceAsync(string workspaceId, CancellationToken cancellationToken = default)
    {
        _logger.LogInformation("Getting workspace with ID: {WorkspaceId}", workspaceId);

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

        return MapToDto(workspace);
    }

    /// <summary>
    /// Update a workspace
    /// </summary>
    public async Task<WorkspaceDto> UpdateWorkspaceAsync(string workspaceId, WorkspaceCreateRequest request, CancellationToken cancellationToken = default)
    {
        _logger.LogInformation("Updating workspace with ID: {WorkspaceId}", workspaceId);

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

        workspace.RepositoryOwner = request.RepoOwner;
        workspace.RepositoryName = request.RepoName;
        workspace.RepositoryProvider = request.RepoProvider;
        workspace.RepositoryUrl = BuildRepositoryUrl(request.RepoProvider, request.RepoOwner, request.RepoName);
        workspace.Ref = request.Ref;

        // Lifecycle state changes must happen through explicit lifecycle commands.
        // PATCH /workspaces/{id} may update metadata only, not trigger execution.
        workspace.Labels = request.Labels ?? workspace.Labels;
        workspace.TtlPolicy = request.TtlPolicy ?? workspace.TtlPolicy;
        workspace.AdapterType = request.AdapterType ?? workspace.AdapterType;
        workspace.RuntimeConfig = request.RuntimeConfig ?? workspace.RuntimeConfig;
        workspace.ExecutionProfile = request.ExecutionProfile ?? workspace.ExecutionProfile;
        workspace.UpdatedAt = DateTime.UtcNow;

        _dbContext.Workspaces.Update(workspace);
        await _dbContext.SaveChangesAsync(cancellationToken);

        return MapToDto(workspace);
    }

    /// <summary>
    /// Delete a workspace
    /// </summary>
    public async Task DeleteWorkspaceAsync(string workspaceId, CancellationToken cancellationToken = default)
    {
        _logger.LogInformation("Deleting workspace with ID: {WorkspaceId}", workspaceId);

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

        _dbContext.Workspaces.Remove(workspace);
        await _dbContext.SaveChangesAsync(cancellationToken);
    }

    // Helper methods

    private static WorkspaceDto MapToDto(Models.Workspace workspace)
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

    private static string BuildRepositoryUrl(string provider, string owner, string repo)
    {
        var template = $"https://{provider}.com/{{owner}}/{{repo}}";
        return template
            .Replace("{provider}", provider, StringComparison.OrdinalIgnoreCase)
            .Replace("{owner}", owner, StringComparison.OrdinalIgnoreCase)
            .Replace("{repo}", repo, StringComparison.OrdinalIgnoreCase);
    }
}
