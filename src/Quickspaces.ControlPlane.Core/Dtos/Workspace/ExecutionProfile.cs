using System.Collections.Generic;
using System.Text.Json.Serialization;

namespace Quickspaces.ControlPlane.Core.Dtos.Workspace;

/// <summary>
/// Execution profile conveys runtime execution intent for the Runner.
/// The control plane treats this as an opaque descriptor and does not validate backend semantics.
/// </summary>
public sealed class ExecutionProfile
{
    /// <summary>
    /// Execution provider identifier.
    /// This is an opaque string and is not interpreted by the control plane.
    /// </summary>
    [JsonPropertyName("provider")]
    public required string Provider { get; init; }

    /// <summary>
    /// Execution backend identifier.
    /// The control plane does not validate backend semantics.
    /// </summary>
    [JsonPropertyName("backend")]
    public required string Backend { get; init; }

    /// <summary>
    /// Opaque runtime configuration passed through to the Runner.
    /// </summary>
    [JsonPropertyName("runtimeConfig")]
    public Dictionary<string, object>? RuntimeConfig { get; init; }
}
