namespace Quickspaces.ControlPlane.Infrastructure.Models;

/// <summary>
/// Workspace state enumeration
/// </summary>
public enum WorkspaceState
{
    /// <summary>
    /// Workspace has been created but not started
    /// </summary>
    Created = 0,

    /// <summary>
    /// Workspace is currently running
    /// </summary>
    Running = 1,

    /// <summary>
    /// Workspace is paused
    /// </summary>
    Paused = 2,

    /// <summary>
    /// Workspace has been stopped
    /// </summary>
    Stopped = 3,

    /// <summary>
    /// Workspace has been terminated
    /// </summary>
    Terminated = 4
}

/// <summary>
/// Represents a workspace in the system
/// </summary>
public class Workspace
{
    /// <summary>
    /// Unique identifier
    /// </summary>
    public Guid Id { get; set; }

    /// <summary>
    /// Owner's user ID (GitHub user ID)
    /// </summary>
    public Guid OwnerId { get; set; }

    /// <summary>
    /// Repository owner (GitHub org/user)
    /// </summary>
    public required string RepositoryOwner { get; set; }

    /// <summary>
    /// Repository name
    /// </summary>
    public required string RepositoryName { get; set; }

    /// <summary>
    /// Repository URL
    /// </summary>
    public string? RepositoryUrl { get; set; }

    /// <summary>
    /// Git reference (branch, tag, or commit SHA)
    /// </summary>
    public required string Ref { get; set; }

    /// <summary>
    /// Desired workspace state
    /// </summary>
    public WorkspaceState DesiredState { get; set; } = WorkspaceState.Created;

    /// <summary>
    /// Actual workspace state (as reported by runner)
    /// </summary>
    public WorkspaceState ActualState { get; set; } = WorkspaceState.Created;

    /// <summary>
    /// Assigned runner ID
    /// </summary>
    public Guid? AssignedRunnerId { get; set; }

    /// <summary>
    /// Connection URL for accessing the workspace
    /// </summary>
    public string? ConnectionUrl { get; set; }

    /// <summary>
    /// When the workspace was initially started
    /// </summary>
    public DateTime? StartedAt { get; set; }

    /// <summary>
    /// When the workspace was paused
    /// </summary>
    public DateTime? PausedAt { get; set; }

    /// <summary>
    /// When the workspace was created
    /// </summary>
    public DateTime CreatedAt { get; set; } = DateTime.UtcNow;

    /// <summary>
    /// When the workspace was last updated
    /// </summary>
    public DateTime UpdatedAt { get; set; } = DateTime.UtcNow;

    /// <summary>
    /// TTL policy for the workspace
    /// </summary>
    public string? TtlPolicy { get; set; }

    /// <summary>
    /// Custom labels for the workspace
    /// </summary>
    public Dictionary<string, string>? Labels { get; set; }

    /// <summary>
    /// DevContainer configuration (JSON)
    /// </summary>
    public string? DevContainerConfig { get; set; }

    /// <summary>
    /// User workspace settings (JSON)
    /// </summary>
    public string? WorkspaceSettings { get; set; }

    // Navigation properties
    /// <summary>
    /// Navigation property for the workspace owner
    /// </summary>
    public virtual User? Owner { get; set; }
}
