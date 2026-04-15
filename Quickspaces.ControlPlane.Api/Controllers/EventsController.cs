using Microsoft.AspNetCore.Mvc;
using Quickspaces.ControlPlane.Core.Dtos;
using Quickspaces.ControlPlane.Core.Dtos.Event;
using Quickspaces.ControlPlane.Core.Services.Event;

namespace Quickspaces.ControlPlane.Api.Controllers;

/// <summary>
/// Event/audit endpoints
/// </summary>
[ApiController]
[Route("api/v1/events")]
public class EventsController : ControllerBase
{
    private readonly IEventService _eventService;
    private readonly ILogger<EventsController> _logger;

    /// <summary>
    /// Initializes a new instance of <see cref="EventsController" />
    /// </summary>
    public EventsController(IEventService eventService, ILogger<EventsController> logger)
    {
        _eventService = eventService ?? throw new ArgumentNullException(nameof(eventService));
        _logger = logger ?? throw new ArgumentNullException(nameof(logger));
    }

    /// <summary>
    /// List audit events
    /// </summary>
    [HttpGet]
    [ProducesResponseType(typeof(List<EventResponse>), StatusCodes.Status200OK)]
    public async Task<IActionResult> ListEvents(
        [FromQuery] string? workspaceId,
        [FromQuery] string? runnerId,
        [FromQuery] int limit = 100,
        CancellationToken cancellationToken = default)
    {
        try
        {
            if (limit < 1 || limit > 1000)
            {
                limit = 100;
            }

            var events = await _eventService.ListEventsAsync(workspaceId, runnerId, limit, cancellationToken);

            _logger.LogInformation("Listed {Count} events", events.Count);
            return Ok(events);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Failed to list events");
            return StatusCode(
                StatusCodes.Status500InternalServerError,
                new ErrorResponse
                {
                    Error = "internal_error",
                    Code = StatusCodes.Status500InternalServerError,
                    Message = ex.Message
                });
        }
    }
}
