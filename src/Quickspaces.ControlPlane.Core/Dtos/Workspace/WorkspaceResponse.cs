namespace Quickspaces.ControlPlane.Core.Dtos.Workspace;

/// <summary>
/// Workspace response
/// </summary>
public class WorkspaceResponse
{
    /// <summary>
    /// Workspace unique identifier
    /// </summary>
    public required string WorkspaceId { get; set; }

    /// <summary>
    /// Repository owner
    /// </summary>
    public required string RepoOwner { get; set; }

    /// <summary>
    /// Repository name
    /// </summary>
    public required string RepoName { get; set; }

    /// <summary>
    /// Repository URL
    /// </summary>
    public required string RepoUrl { get; set; }

    /// <summary>
    /// Repository provider (github, gitlab)
    /// </summary>
    public required string RepoProvider { get; set; }

    /// <summary>
    /// Branch/tag/commit reference
    /// </summary>
    public required string Ref { get; set; }

    /// <summary>
    /// Desired workspace state
    /// </summary>
    public required string DesiredState { get; set; }

    /// <summary>
    /// Actual workspace state (as reported by runner)
    /// </summary>
    public required string ActualState { get; set; }

    /// <summary>
    /// Runner ID if workspace is active
    /// </summary>
    public string? RunnerId { get; set; }

    /// <summary>
    /// Connection URL to the running workspace
    /// </summary>
    public string? ConnectionUrl { get; set; }

    /// <summary>
    /// When the workspace was created
    /// </summary>
    public DateTime CreatedAt { get; set; }

    /// <summary>
    /// When the workspace was last updated
    /// </summary>
    public DateTime UpdatedAt { get; set; }

    /// <summary>
    /// Workspace labels
    /// </summary>
    public Dictionary<string, string>? Labels { get; set; }
}
