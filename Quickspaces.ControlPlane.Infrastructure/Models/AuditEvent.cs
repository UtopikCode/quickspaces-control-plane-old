namespace Quickspaces.ControlPlane.Infrastructure.Models;

/// <summary>
/// Audit event severity levels
/// </summary>
public enum EventSeverity
{
    /// <summary>
    /// Informational event severity
    /// </summary>
    Info = 0,

    /// <summary>
    /// Warning level event severity
    /// </summary>
    Warning = 1,

    /// <summary>
    /// Error level event severity
    /// </summary>
    Error = 2
}

/// <summary>
/// Audit event for logging and tracing
/// </summary>
public class AuditEvent
{
    /// <summary>
    /// Unique event identifier
    /// </summary>
    public Guid Id { get; set; }

    /// <summary>
    /// Event timestamp
    /// </summary>
    public DateTime Timestamp { get; set; } = DateTime.UtcNow;

    /// <summary>
    /// Type of event (e.g., "workspace.created", "runner.heartbeat")
    /// </summary>
    public required string EventType { get; set; }

    /// <summary>
    /// Related workspace ID (if applicable)
    /// </summary>
    public Guid? WorkspaceId { get; set; }

    /// <summary>
    /// Related runner ID (if applicable)
    /// </summary>
    public Guid? RunnerId { get; set; }

    /// <summary>
    /// Related user ID (if applicable)
    /// </summary>
    public Guid? UserId { get; set; }

    /// <summary>
    /// Actor that triggered the event
    /// </summary>
    public string? Actor { get; set; }

    /// <summary>
    /// Event severity
    /// </summary>
    public EventSeverity Severity { get; set; } = EventSeverity.Info;

    /// <summary>
    /// Event-specific details (JSON)
    /// </summary>
    public Dictionary<string, object> Details { get; set; } = new();
}
