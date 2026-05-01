using Microsoft.AspNetCore.Authorization;
using Microsoft.AspNetCore.Mvc;
using Quickspaces.ControlPlane.Core.Dtos;
using Quickspaces.ControlPlane.Core.Dtos.Workspace;
using Quickspaces.ControlPlane.Core.Services.Workspace;

namespace Quickspaces.ControlPlane.Api.Controllers;

/// <summary>
/// Workspace management endpoints
/// </summary>
[ApiController]
[Authorize]
[Route("api/v1/workspaces")]
public class WorkspacesController : ControllerBase
{
    private readonly IWorkspaceService _workspaceService;
    private readonly IWorkspaceLifecycleService _workspaceLifecycleService;
    private readonly ILogger<WorkspacesController> _logger;

    /// <summary>
    /// Initializes a new instance of <see cref="WorkspacesController" />
    /// </summary>
    public WorkspacesController(
        IWorkspaceService workspaceService,
        IWorkspaceLifecycleService workspaceLifecycleService,
        ILogger<WorkspacesController> logger)
    {
        _workspaceService = workspaceService ?? throw new ArgumentNullException(nameof(workspaceService));
        _workspaceLifecycleService = workspaceLifecycleService ?? throw new ArgumentNullException(nameof(workspaceLifecycleService));
        _logger = logger ?? throw new ArgumentNullException(nameof(logger));
    }

    /// <summary>
    /// Create a new workspace
    /// </summary>
    [HttpPost]
    [ProducesResponseType(typeof(WorkspaceDto), StatusCodes.Status201Created)]
    [ProducesResponseType(typeof(ErrorResponse), StatusCodes.Status400BadRequest)]
    public async Task<IActionResult> CreateWorkspace([FromBody] WorkspaceCreateRequest request, CancellationToken cancellationToken)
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

            var workspace = await _workspaceService.CreateWorkspaceAsync(request, cancellationToken);

            _logger.LogInformation("Created workspace.");
            return CreatedAtAction(nameof(GetWorkspace), new { id = workspace.WorkspaceId }, workspace);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Failed to create workspace");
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
    /// List all workspaces
    /// </summary>
    [HttpGet]
    [ProducesResponseType(typeof(List<WorkspaceDto>), StatusCodes.Status200OK)]
    public async Task<IActionResult> ListWorkspaces(CancellationToken cancellationToken)
    {
        try
        {
            var workspaces = await _workspaceService.ListWorkspacesAsync(cancellationToken);

            _logger.LogInformation("Listed {Count} workspaces", workspaces.Count);
            return Ok(workspaces);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Failed to list workspaces");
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
    /// Get a workspace by ID
    /// </summary>
    [HttpGet("{id}")]
    [ProducesResponseType(typeof(WorkspaceDto), StatusCodes.Status200OK)]
    [ProducesResponseType(typeof(ErrorResponse), StatusCodes.Status404NotFound)]
    public async Task<IActionResult> GetWorkspace(string id, CancellationToken cancellationToken)
    {
        try
        {
            var workspace = await _workspaceService.GetWorkspaceAsync(id, cancellationToken);
            return Ok(workspace);
        }
        catch (KeyNotFoundException ex)
        {
            _logger.LogWarning(ex, "Workspace not found.");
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
            _logger.LogError(ex, "Failed to get workspace.");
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
    /// Start a workspace execution lifecycle.
    /// </summary>
    [HttpPost("{id}/start")]
    [ProducesResponseType(typeof(WorkspaceDto), StatusCodes.Status200OK)]
    [ProducesResponseType(typeof(ErrorResponse), StatusCodes.Status404NotFound)]
    public async Task<IActionResult> StartWorkspace(string id, CancellationToken cancellationToken)
    {
        try
        {
            var workspace = await _workspaceLifecycleService.StartWorkspaceAsync(id, cancellationToken);
            _logger.LogInformation("Started workspace.");
            return Ok(workspace);
        }
        catch (KeyNotFoundException ex)
        {
            _logger.LogWarning(ex, "Workspace not found.");
            return NotFound(
                new ErrorResponse
                {
                    Error = "not_found",
                    Code = StatusCodes.Status404NotFound,
                    Message = ex.Message
                });
        }
        catch (InvalidOperationException ex)
        {
            _logger.LogWarning(ex, "Invalid lifecycle transition.");
            return Conflict(
                new ErrorResponse
                {
                    Error = "invalid_state",
                    Code = StatusCodes.Status409Conflict,
                    Message = ex.Message
                });
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Failed to start workspace.");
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
    /// Stop a workspace execution lifecycle.
    /// </summary>
    [HttpPost("{id}/stop")]
    [ProducesResponseType(typeof(WorkspaceDto), StatusCodes.Status200OK)]
    [ProducesResponseType(typeof(ErrorResponse), StatusCodes.Status404NotFound)]
    public async Task<IActionResult> StopWorkspace(string id, CancellationToken cancellationToken)
    {
        try
        {
            var workspace = await _workspaceLifecycleService.StopWorkspaceAsync(id, cancellationToken);
            _logger.LogInformation("Stopped workspace.");
            return Ok(workspace);
        }
        catch (KeyNotFoundException ex)
        {
            _logger.LogWarning(ex, "Workspace not found.");
            return NotFound(
                new ErrorResponse
                {
                    Error = "not_found",
                    Code = StatusCodes.Status404NotFound,
                    Message = ex.Message
                });
        }
        catch (InvalidOperationException ex)
        {
            _logger.LogWarning(ex, "Invalid lifecycle transition.");
            return Conflict(
                new ErrorResponse
                {
                    Error = "invalid_state",
                    Code = StatusCodes.Status409Conflict,
                    Message = ex.Message
                });
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Failed to stop workspace.");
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
    /// Reconcile workspace runtime status with the adapter.
    /// </summary>
    [HttpPost("{id}/reconcile")]
    [ProducesResponseType(typeof(WorkspaceDto), StatusCodes.Status200OK)]
    [ProducesResponseType(typeof(ErrorResponse), StatusCodes.Status404NotFound)]
    public async Task<IActionResult> ReconcileWorkspace(string id, CancellationToken cancellationToken)
    {
        try
        {
            var workspace = await _workspaceLifecycleService.ReconcileWorkspaceAsync(id, cancellationToken);
            _logger.LogInformation("Reconciled workspace.");
            return Ok(workspace);
        }
        catch (KeyNotFoundException ex)
        {
            _logger.LogWarning(ex, "Workspace not found.");
            return NotFound(
                new ErrorResponse
                {
                    Error = "not_found",
                    Code = StatusCodes.Status404NotFound,
                    Message = ex.Message
                });
        }
        catch (InvalidOperationException ex)
        {
            _logger.LogWarning(ex, "Invalid lifecycle transition.");
            return Conflict(
                new ErrorResponse
                {
                    Error = "invalid_state",
                    Code = StatusCodes.Status409Conflict,
                    Message = ex.Message
                });
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Failed to reconcile workspace.");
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
    /// Update a workspace
    /// </summary>
    [HttpPatch("{id}")]
    [ProducesResponseType(typeof(WorkspaceDto), StatusCodes.Status200OK)]
    [ProducesResponseType(typeof(ErrorResponse), StatusCodes.Status404NotFound)]
    [ProducesResponseType(typeof(ErrorResponse), StatusCodes.Status400BadRequest)]
    public async Task<IActionResult> UpdateWorkspace(string id, [FromBody] WorkspaceCreateRequest request, CancellationToken cancellationToken)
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

            var workspace = await _workspaceService.UpdateWorkspaceAsync(id, request, cancellationToken);

            _logger.LogInformation("Updated workspace.");
            return Ok(workspace);
        }
        catch (KeyNotFoundException ex)
        {
            _logger.LogWarning(ex, "Workspace not found.");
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
            _logger.LogError(ex, "Failed to update workspace.");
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
    /// Delete a workspace
    /// </summary>
    [HttpDelete("{id}")]
    [ProducesResponseType(StatusCodes.Status204NoContent)]
    [ProducesResponseType(typeof(ErrorResponse), StatusCodes.Status404NotFound)]
    public async Task<IActionResult> DeleteWorkspace(string id, CancellationToken cancellationToken)
    {
        try
        {
            await _workspaceService.DeleteWorkspaceAsync(id, cancellationToken);

            _logger.LogInformation("Deleted workspace.");
            return NoContent();
        }
        catch (KeyNotFoundException ex)
        {
            _logger.LogWarning(ex, "Workspace not found.");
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
            _logger.LogError(ex, "Failed to delete workspace.");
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
