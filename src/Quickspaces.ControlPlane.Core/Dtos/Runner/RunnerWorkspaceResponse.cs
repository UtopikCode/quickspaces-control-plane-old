using System.Collections.Generic;

namespace Quickspaces.ControlPlane.Core.Dtos.Runner;

/// <summary>
/// Response returned by the runner API for workspace lifecycle operations.
/// </summary>
public sealed class RunnerWorkspaceResponse
{
    /// <summary>
    /// The current status of the workspace.
    /// </summary>
    public required string Status { get; init; }

    /// <summary>
    /// Optional human-readable message for the workspace state.
    /// </summary>
    public string? Message { get; init; }

    /// <summary>
    /// Optional error details returned by the runner.
    /// </summary>
    public RunnerWorkspaceError? Error { get; init; }

    /// <summary>
    /// Optional additional metadata returned by the runner API.
    /// </summary>
    public Dictionary<string, object>? Metadata { get; init; }
}

/// <summary>
/// Error details returned from the runner API.
/// </summary>
public sealed class RunnerWorkspaceError
{
    /// <summary>
    /// Error code returned by the runner.
    /// </summary>
    public required string Code { get; init; }

    /// <summary>
    /// Error message returned by the runner.
    /// </summary>
    public required string Message { get; init; }
}
