namespace Quickspaces.ControlPlane.Core.Dtos.Event;

/// <summary>
/// Audit event response
/// </summary>
public class EventResponse
{
    /// <summary>
    /// Event unique identifier
    /// </summary>
    public required string EventId { get; set; }

    /// <summary>
    /// Event type classification
    /// </summary>
    public required string EventType { get; set; }

    /// <summary>
    /// When the event occurred
    /// </summary>
    public DateTime Timestamp { get; set; }

    /// <summary>
    /// Associated workspace ID
    /// </summary>
    public string? WorkspaceId { get; set; }

    /// <summary>
    /// Associated runner ID
    /// </summary>
    public string? RunnerId { get; set; }

    /// <summary>
    /// Associated user ID
    /// </summary>
    public string? UserId { get; set; }

    /// <summary>
    /// Actor who triggered the event
    /// </summary>
    public required string Actor { get; set; }

    /// <summary>
    /// Event severity (info, warning, error)
    /// </summary>
    public required string Severity { get; set; }

    /// <summary>
    /// Additional event details
    /// </summary>
    public Dictionary<string, object>? Details { get; set; }
}
