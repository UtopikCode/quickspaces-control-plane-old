namespace Quickspaces.ControlPlane.Core.Dtos.Workspace;

/// <summary>
/// Canonical workspace state returned by the control plane
/// </summary>
public class WorkspaceDto
{
    /// <summary>
    /// Workspace unique identifier
    /// </summary>
    public required string WorkspaceId { get; set; }

    /// <summary>
    /// Account identifier for the workspace owner
    /// </summary>
    public required string AccountId { get; set; }

    /// <summary>
    /// Source metadata for the workspace
    /// </summary>
    public required WorkspaceSource Source { get; set; }

    /// <summary>
    /// Execution adapter type, if assigned
    /// </summary>
    public string? AdapterType { get; set; }

    /// <summary>
    /// Opaque runtime adapter configuration
    /// </summary>
    public Dictionary<string, object>? RuntimeConfig { get; set; }

    /// <summary>
    /// Optional execution profile metadata supplied by the UI.
    /// This is for display and tooling only and is not used for placement or credential resolution.
    /// </summary>
    public Dictionary<string, object>? ExecutionProfile { get; set; }

    /// <summary>
    /// Desired workspace state
    /// </summary>
    public required string DesiredState { get; set; }

    /// <summary>
    /// Actual workspace state reported by the adapter
    /// </summary>
    public required string ActualState { get; set; }

    /// <summary>
    /// Runner assignment identifier
    /// </summary>
    public string? RunnerId { get; set; }

    /// <summary>
    /// Workspace labels
    /// </summary>
    public Dictionary<string, string>? Labels { get; set; }

    /// <summary>
    /// TTL policy for the workspace
    /// </summary>
    public string? TtlPolicy { get; set; }

    /// <summary>
    /// Optional runtime error details
    /// </summary>
    public WorkspaceError? Error { get; set; }

    /// <summary>
    /// System timestamps for the workspace
    /// </summary>
    public required WorkspaceTimestamps Timestamps { get; set; }
}

/// <summary>
/// Source metadata for Git workspaces
/// </summary>
public class WorkspaceSource
{
    /// <summary>
    /// Source type identifier
    /// </summary>
    public string Type { get; set; } = "git";

    /// <summary>
    /// Source configuration values
    /// </summary>
    public required WorkspaceSourceConfig Config { get; set; }
}

/// <summary>
/// Git source configuration
/// </summary>
public class WorkspaceSourceConfig
{
    /// <summary>
    /// Git provider name
    /// </summary>
    public required string Provider { get; set; }

    /// <summary>
    /// Repository owner/organization
    /// </summary>
    public required string Owner { get; set; }

    /// <summary>
    /// Repository name
    /// </summary>
    public required string Repo { get; set; }

    /// <summary>
    /// Repository reference (branch, tag, or commit SHA)
    /// </summary>
    public required string Ref { get; set; }
}

/// <summary>
/// Runtime error details for workspace state
/// </summary>
public class WorkspaceError
{
    /// <summary>
    /// Adapter error code
    /// </summary>
    public required string Code { get; set; }

    /// <summary>
    /// Error message
    /// </summary>
    public required string Message { get; set; }

    /// <summary>
    /// When the error was reported
    /// </summary>
    public required DateTime Timestamp { get; set; }
}

/// <summary>
/// Workspace timestamp metadata
/// </summary>
public class WorkspaceTimestamps
{
    /// <summary>
    /// When the workspace was created
    /// </summary>
    public required DateTime CreatedAt { get; set; }

    /// <summary>
    /// When the workspace was last updated
    /// </summary>
    public required DateTime UpdatedAt { get; set; }

    /// <summary>
    /// When the last lifecycle state change occurred
    /// </summary>
    public DateTime? LastStateChangeAt { get; set; }
}
