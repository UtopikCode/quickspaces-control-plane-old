using Quickspaces.ControlPlane.Core.Dtos.Workspace;

namespace Quickspaces.ControlPlane.Infrastructure.Models;

/// <summary>
/// Desired workspace state (control plane intent)
/// </summary>
public enum WorkspaceDesiredState
{
    /// <summary>
    /// Workspace should be stopped
    /// </summary>
    Stopped = 0,

    /// <summary>
    /// Workspace should be running
    /// </summary>
    Running = 1,


    /// <summary>
    /// Workspace should be deleted
    /// </summary>
    Deleted = 3
}

/// <summary>
/// Actual workspace state as reported by the execution adapter
/// </summary>
public enum WorkspaceActualState
{
    /// <summary>
    /// Adapter has not reported a known state yet
    /// </summary>
    Unknown = 0,

    /// <summary>
    /// Workspace is starting
    /// </summary>
    Starting = 1,

    /// <summary>
    /// Workspace is currently running
    /// </summary>
    Running = 2,

    /// <summary>
    /// Workspace is stopping
    /// </summary>
    Stopping = 4,

    /// <summary>
    /// Workspace has stopped
    /// </summary>
    Stopped = 5,

    /// <summary>
    /// Workspace is in an error state
    /// </summary>
    Error = 6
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
    /// Owner's user ID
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
    /// Repository provider (github, gitlab, etc.)
    /// </summary>
    public required string RepositoryProvider { get; set; }

    /// <summary>
    /// Optional repository URL
    /// </summary>
    public string? RepositoryUrl { get; set; }

    /// <summary>
    /// Git reference (branch, tag, or commit SHA)
    /// </summary>
    public required string Ref { get; set; }

    /// <summary>
    /// Desired workspace state set by the control plane
    /// </summary>
    public WorkspaceDesiredState DesiredState { get; set; } = WorkspaceDesiredState.Stopped;

    /// <summary>
    /// Actual workspace state reported by the adapter
    /// </summary>
    public WorkspaceActualState ActualState { get; set; } = WorkspaceActualState.Unknown;

    /// <summary>
    /// Runner assignment identifier
    /// </summary>
    public string? RunnerId { get; set; }

    /// <summary>
    /// Execution adapter type for this workspace.
    /// </summary>
    public string? AdapterType { get; set; }

    /// <summary>
    /// Opaque runtime adapter configuration for the selected adapter.
    /// </summary>
    public Dictionary<string, object>? RuntimeConfig { get; set; }

    /// <summary>
    /// Optional execution profile.
    /// This captures execution intent and is passed through to the Runner.
    /// The control plane does not validate provider, backend, or runtimeConfig semantics.
    /// </summary>
    public ExecutionProfile? ExecutionProfile { get; set; }

    /// <summary>
    /// When the last lifecycle state change occurred
    /// </summary>
    public DateTime? LastStateChangeAt { get; set; }

    /// <summary>
    /// Last error message returned from an execution adapter
    /// </summary>
    public string? LastErrorMessage { get; set; }

    /// <summary>
    /// When the last adapter error was recorded
    /// </summary>
    public DateTime? LastErrorAt { get; set; }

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
