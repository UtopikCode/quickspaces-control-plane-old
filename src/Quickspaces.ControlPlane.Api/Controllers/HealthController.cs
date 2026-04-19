using Microsoft.AspNetCore.Mvc;
using Quickspaces.ControlPlane.Core.Dtos;
using Quickspaces.ControlPlane.Core.Dtos.Health;
using Quickspaces.ControlPlane.Core.Services.Health;

namespace Quickspaces.ControlPlane.Api.Controllers;

/// <summary>
/// Health and status endpoints
/// </summary>
[ApiController]
[Route("api/v1")]
public class HealthController : ControllerBase
{
    private readonly IHealthService _healthService;
    private readonly ILogger<HealthController> _logger;

    /// <summary>
    /// Initializes a new instance of <see cref="HealthController" />
    /// </summary>
    public HealthController(IHealthService healthService, ILogger<HealthController> logger)
    {
        _healthService = healthService ?? throw new ArgumentNullException(nameof(healthService));
        _logger = logger ?? throw new ArgumentNullException(nameof(logger));
    }

    /// <summary>
    /// Check health status and database connectivity
    /// </summary>
    [HttpGet("health")]
    [ProducesResponseType(typeof(HealthResponse), StatusCodes.Status200OK)]
    [ProducesResponseType(typeof(ErrorResponse), StatusCodes.Status503ServiceUnavailable)]
    public async Task<IActionResult> GetHealth(CancellationToken cancellationToken)
    {
        try
        {
            var response = await _healthService.CheckHealthAsync(cancellationToken);
            return Ok(response);
        }
        catch (InvalidOperationException ex)
        {
            _logger.LogError(ex, "Health check failed");
            return StatusCode(
                StatusCodes.Status503ServiceUnavailable,
                new ErrorResponse
                {
                    Error = "database_unavailable",
                    Code = StatusCodes.Status503ServiceUnavailable,
                    Message = ex.Message
                });
        }
    }

    /// <summary>
    /// Get server status and version information
    /// </summary>
    [HttpGet("status")]
    [ProducesResponseType(typeof(StatusResponse), StatusCodes.Status200OK)]
    public IActionResult GetStatus()
    {
        var isDevelopment = HttpContext.RequestServices
            .GetRequiredService<IWebHostEnvironment>()
            .IsDevelopment();

        var response = _healthService.GetStatus(debug: isDevelopment);
        return Ok(response);
    }
}
