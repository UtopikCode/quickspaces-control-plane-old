using System.Collections.Generic;

namespace Quickspaces.ControlPlane.Core.Dtos.Runner;

/// <summary>
/// Response returned by the runner API for workspace lifecycle operations.
/// </summary>
public sealed class RunnerWorkspaceResponse
{
    public required string Status { get; init; }
    public string? Message { get; init; }
    public RunnerWorkspaceError? Error { get; init; }
    public Dictionary<string, object>? Metadata { get; init; }
}

/// <summary>
/// Error details returned from the runner API.
/// </summary>
public sealed class RunnerWorkspaceError
{
    public required string Code { get; init; }
    public required string Message { get; init; }
}
