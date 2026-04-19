using Quickspaces.ControlPlane.Core.Dtos.Event;

namespace Quickspaces.ControlPlane.Core.Services.Event;

/// <summary>
/// Service for audit event operations
/// </summary>
public interface IEventService
{
    /// <summary>
    /// List all audit events
    /// </summary>
    Task<List<EventResponse>> ListEventsAsync(
        string? workspaceId = null,
        string? runnerId = null,
        int limit = 100,
        CancellationToken cancellationToken = default);

    /// <summary>
    /// Record an audit event
    /// </summary>
    Task RecordEventAsync(
        string eventType,
        string actor,
        string severity,
        string? workspaceId = null,
        string? runnerId = null,
        Dictionary<string, object>? details = null,
        CancellationToken cancellationToken = default);
}
