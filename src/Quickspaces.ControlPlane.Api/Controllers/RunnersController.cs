using Microsoft.AspNetCore.Mvc;
using Quickspaces.ControlPlane.Core.Dtos;
using Quickspaces.ControlPlane.Core.Dtos.Runner;
using Quickspaces.ControlPlane.Core.Services.Runner;

namespace Quickspaces.ControlPlane.Api.Controllers;

/// <summary>
/// Runner management endpoints
/// </summary>
[ApiController]
[Route("api/v1/runners")]
public class RunnersController : ControllerBase
{
    private readonly IRunnerService _runnerService;
    private readonly ILogger<RunnersController> _logger;

    /// <summary>
    /// Initializes a new instance of <see cref="RunnersController" />
    /// </summary>
    public RunnersController(IRunnerService runnerService, ILogger<RunnersController> logger)
    {
        _runnerService = runnerService ?? throw new ArgumentNullException(nameof(runnerService));
        _logger = logger ?? throw new ArgumentNullException(nameof(logger));
    }

    /// <summary>
    /// Register a new runner
    /// </summary>
    [HttpPost]
    [ProducesResponseType(typeof(RunnerResponse), StatusCodes.Status201Created)]
    [ProducesResponseType(typeof(ErrorResponse), StatusCodes.Status400BadRequest)]
    public async Task<IActionResult> RegisterRunner([FromBody] RunnerRegisterRequest request, CancellationToken cancellationToken)
    {
        try
        {
            if (!ModelState.IsValid)
            {
                return BadRequest(
                    new ErrorResponse
                    {
                        Error = "validation_error",
                        Code = StatusCodes.Status400BadRequest,
                        Message = "Invalid request"
                    });
            }

            var runner = await _runnerService.RegisterRunnerAsync(request, cancellationToken);

            _logger.LogInformation("Registered runner: {RunnerId}", runner.RunnerId);
            return CreatedAtAction(nameof(GetRunner), new { id = runner.RunnerId }, runner);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Failed to register runner");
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

    /// <summary>
    /// List all runners
    /// </summary>
    [HttpGet]
    [ProducesResponseType(typeof(List<RunnerResponse>), StatusCodes.Status200OK)]
    public async Task<IActionResult> ListRunners(CancellationToken cancellationToken)
    {
        try
        {
            var runners = await _runnerService.ListRunnersAsync(cancellationToken);

            _logger.LogInformation("Listed {Count} runners", runners.Count);
            return Ok(runners);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Failed to list runners");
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

    /// <summary>
    /// Get a runner by ID
    /// </summary>
    [HttpGet("{id}")]
    [ProducesResponseType(typeof(RunnerResponse), StatusCodes.Status200OK)]
    [ProducesResponseType(typeof(ErrorResponse), StatusCodes.Status404NotFound)]
    public async Task<IActionResult> GetRunner(string id, CancellationToken cancellationToken)
    {
        try
        {
            var runner = await _runnerService.GetRunnerAsync(id, cancellationToken);
            return Ok(runner);
        }
        catch (KeyNotFoundException ex)
        {
            _logger.LogWarning(ex, "Runner not found: {RunnerId}", id);
            return NotFound(
                new ErrorResponse
                {
                    Error = "not_found",
                    Code = StatusCodes.Status404NotFound,
                    Message = ex.Message
                });
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Failed to get runner: {RunnerId}", id);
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

    /// <summary>
    /// Record a runner heartbeat
    /// </summary>
    [HttpPost("{id}/heartbeat")]
    [ProducesResponseType(StatusCodes.Status200OK)]
    [ProducesResponseType(typeof(ErrorResponse), StatusCodes.Status404NotFound)]
    public async Task<IActionResult> RecordHeartbeat(string id, CancellationToken cancellationToken)
    {
        try
        {
            await _runnerService.RecordHeartbeatAsync(id, cancellationToken);

            _logger.LogInformation("Recorded heartbeat for runner: {RunnerId}", id);
            return Ok(new { message = "heartbeat_recorded" });
        }
        catch (KeyNotFoundException ex)
        {
            _logger.LogWarning(ex, "Runner not found: {RunnerId}", id);
            return NotFound(
                new ErrorResponse
                {
                    Error = "not_found",
                    Code = StatusCodes.Status404NotFound,
                    Message = ex.Message
                });
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Failed to record heartbeat for runner: {RunnerId}", id);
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
