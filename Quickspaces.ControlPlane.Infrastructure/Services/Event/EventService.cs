using Microsoft.EntityFrameworkCore;
using Microsoft.Extensions.Logging;
using Quickspaces.ControlPlane.Core.Dtos.Event;
using Quickspaces.ControlPlane.Core.Services.Event;
using Quickspaces.ControlPlane.Infrastructure.Data;
using Quickspaces.ControlPlane.Infrastructure.Models;

namespace Quickspaces.ControlPlane.Infrastructure.Services.Event;

/// <summary>
/// Audit event service implementation
/// </summary>
public class EventService : IEventService
{
    private readonly ControlPlaneDbContext _dbContext;
    private readonly ILogger<EventService> _logger;

    /// <summary>
    /// Initializes a new instance of <see cref="EventService" />
    /// </summary>
    public EventService(ControlPlaneDbContext dbContext, ILogger<EventService> logger)
    {
        _dbContext = dbContext ?? throw new ArgumentNullException(nameof(dbContext));
        _logger = logger ?? throw new ArgumentNullException(nameof(logger));
    }

    /// <summary>
    /// List audit events with optional filtering
    /// </summary>
    public async Task<List<EventResponse>> ListEventsAsync(
        string? workspaceId = null,
        string? runnerId = null,
        int limit = 100,
        CancellationToken cancellationToken = default)
    {
        _logger.LogInformation("Listing events (limit: {Limit})", limit);

        var query = _dbContext.Events.AsQueryable();

        if (!string.IsNullOrEmpty(workspaceId) && Guid.TryParse(workspaceId, out var wsGuid))
        {
            query = query.Where(e => e.WorkspaceId == wsGuid);
        }

        if (!string.IsNullOrEmpty(runnerId) && Guid.TryParse(runnerId, out var runnerGuid))
        {
            query = query.Where(e => e.RunnerId == runnerGuid);
        }

        var events = await query
            .OrderByDescending(e => e.Timestamp)
            .Take(limit)
            .ToListAsync(cancellationToken);

        return events.Select(MapToResponse).ToList();
    }

    /// <summary>
    /// Record an audit event
    /// </summary>
    public async Task RecordEventAsync(
        string eventType,
        string actor,
        string severity,
        string? workspaceId = null,
        string? runnerId = null,
        Dictionary<string, object>? details = null,
        CancellationToken cancellationToken = default)
    {
        _logger.LogInformation(
            "Recording event: {EventType} by {Actor} (workspace: {WorkspaceId}, runner: {RunnerId})",
            eventType,
            actor,
            workspaceId ?? "N/A",
            runnerId ?? "N/A");

        var severityEnum = severity.ToLower() switch
        {
            "error" => Models.EventSeverity.Error,
            "warning" => Models.EventSeverity.Warning,
            _ => Models.EventSeverity.Info
        };

        Guid? wsGuid = null;
        if (!string.IsNullOrEmpty(workspaceId) && Guid.TryParse(workspaceId, out var wsParsed))
        {
            wsGuid = wsParsed;
        }

        Guid? runnerGuid = null;
        if (!string.IsNullOrEmpty(runnerId) && Guid.TryParse(runnerId, out var runnerParsed))
        {
            runnerGuid = runnerParsed;
        }

        var auditEvent = new Models.AuditEvent
        {
            EventType = eventType,
            Actor = actor,
            Severity = severityEnum,
            WorkspaceId = wsGuid,
            RunnerId = runnerGuid,
            Timestamp = DateTime.UtcNow,
            Details = details ?? new()
        };

        _dbContext.Events.Add(auditEvent);
        await _dbContext.SaveChangesAsync(cancellationToken);
    }

    // Helper methods

    private static EventResponse MapToResponse(Models.AuditEvent auditEvent)
    {
        return new EventResponse
        {
            EventId = auditEvent.Id.ToString(),
            EventType = auditEvent.EventType,
            Timestamp = auditEvent.Timestamp,
            WorkspaceId = auditEvent.WorkspaceId?.ToString(),
            RunnerId = auditEvent.RunnerId?.ToString(),
            UserId = auditEvent.UserId?.ToString(),
            Actor = auditEvent.Actor ?? "system",
            Severity = auditEvent.Severity.ToString().ToLower(),
            Details = auditEvent.Details
        };
    }
}
