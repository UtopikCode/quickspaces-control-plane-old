namespace Quickspaces.ControlPlane.Core.Dtos.Workspace;

/// <summary>
/// Request to create a new workspace
/// </summary>
public class WorkspaceCreateRequest
{
    /// <summary>
    /// Repository owner/organization
    /// </summary>
    public required string RepoOwner { get; set; }

    /// <summary>
    /// Repository name
    /// </summary>
    public required string RepoName { get; set; }

    /// <summary>
    /// Repository provider (github, gitlab)
    /// </summary>
    public required string RepoProvider { get; set; }

    /// <summary>
    /// Branch, tag, or commit reference
    /// </summary>
    public required string Ref { get; set; }

    /// <summary>
    /// Desired state for initial workspace creation. Ignored by the control plane.
    /// Workspaces are created with a stopped intent and require an explicit lifecycle command to execute.
    /// </summary>
    public string? DesiredState { get; set; }

    /// <summary>
    /// Workspace labels/tags
    /// </summary>
    public Dictionary<string, string>? Labels { get; set; }

    /// <summary>
    /// TTL policy for automatic termination
    /// </summary>
    public string? TtlPolicy { get; set; }
}
