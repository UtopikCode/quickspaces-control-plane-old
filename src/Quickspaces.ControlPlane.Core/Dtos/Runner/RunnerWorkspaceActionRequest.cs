using System.Collections.Generic;
using Quickspaces.ControlPlane.Core.Dtos.Workspace;

namespace Quickspaces.ControlPlane.Core.Dtos.Runner;

/// <summary>
/// Payload sent to the runner API for workspace lifecycle actions.
/// </summary>
public sealed class RunnerWorkspaceActionRequest
{
    /// <summary>
    /// The workspace identifier inside the runner service.
    /// </summary>
    public required string WorkspaceId { get; init; }

    /// <summary>
    /// The desired workspace state, such as "running" or "stopped".
    /// </summary>
    public required string DesiredState { get; init; }

    /// <summary>
    /// Optional adapter type to use when starting the workspace.
    /// </summary>
    public string? AdapterType { get; init; }

    /// <summary>
    /// Optional execution profile data for the workspace.
    /// The runner receives this as intent only; the control plane does not validate backend semantics.
    /// </summary>
    public ExecutionProfile? ExecutionProfile { get; init; }

    /// <summary>
    /// Optional runtime configuration values for the runner.
    /// </summary>
    public Dictionary<string, object>? RuntimeConfig { get; init; }

    /// <summary>
    /// Optional labels to attach to the workspace.
    /// </summary>
    public Dictionary<string, string>? Labels { get; init; }
}
