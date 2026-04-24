using System.Collections.Generic;

namespace Quickspaces.ControlPlane.Core.Dtos.Runner;

/// <summary>
/// Payload sent to the runner API for workspace lifecycle actions.
/// </summary>
public sealed class RunnerWorkspaceActionRequest
{
    public required string WorkspaceId { get; init; }
    public required string DesiredState { get; init; }
    public string? AdapterType { get; init; }
    public Dictionary<string, object>? ExecutionProfile { get; init; }
    public Dictionary<string, object>? RuntimeConfig { get; init; }
    public Dictionary<string, string>? Labels { get; init; }
}
