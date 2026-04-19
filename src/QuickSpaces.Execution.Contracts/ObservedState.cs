using System;
using System.Collections.Generic;

namespace QuickSpaces.Execution.Contracts;

/// <summary>
/// Represents the current runtime state of a workspace execution.
/// Returned by the execution adapter after operations complete.
/// </summary>
public class ObservedState
{
    /// <summary>
    /// Unique identifier for this observation event.
    /// </summary>
    public string Id { get; set; } = Guid.NewGuid().ToString();

    /// <summary>
    /// Current execution state: "running", "stopped", "error", "transitioning".
    /// </summary>
    public string Status { get; set; } = string.Empty;

    /// <summary>
    /// Human-readable status message.
    /// </summary>
    public string Message { get; set; } = string.Empty;

    /// <summary>
    /// Timestamp when state was observed (UTC).
    /// </summary>
    public DateTime ObservedAt { get; set; } = DateTime.UtcNow;

    /// <summary>
    /// Provider-specific runtime information (endpoint, resource IDs, etc).
    /// Opaque to the Control Plane.
    /// </summary>
    public Dictionary<string, object> Metadata { get; set; } = new();

    /// <summary>
    /// Error details if Status is "error".
    /// </summary>
    public ErrorInfo? Error { get; set; }
}

/// <summary>
/// Error details for failed operations.
/// </summary>
public class ErrorInfo
{
    /// <summary>
    /// Error code (e.g., "ADAPTER_TIMEOUT", "INVALID_CONFIG").
    /// </summary>
    public string Code { get; set; } = string.Empty;

    /// <summary>
    /// Detailed error message.
    /// </summary>
    public string Message { get; set; } = string.Empty;

    /// <summary>
    /// Stack trace if available.
    /// </summary>
    public string? StackTrace { get; set; }
}
