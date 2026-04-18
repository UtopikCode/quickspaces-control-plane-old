using Microsoft.AspNetCore.Mvc;
using Quickspaces.ControlPlane.Core.Configuration;
using Quickspaces.ControlPlane.Core.Services.RepositoryProvider;

namespace Quickspaces.ControlPlane.Api.Controllers;

/// <summary>
/// Repository provider configuration endpoints.
/// </summary>
[ApiController]
[Route("api/v1/repo-providers")]
public class RepositoryProvidersController : ControllerBase
{
    private readonly IRepositoryProviderService _repositoryProviderService;
    private readonly ILogger<RepositoryProvidersController> _logger;

    /// <summary>
    /// Initializes a new instance of <see cref="RepositoryProvidersController" />.
    /// </summary>
    public RepositoryProvidersController(
        IRepositoryProviderService repositoryProviderService,
        ILogger<RepositoryProvidersController> logger)
    {
        _repositoryProviderService = repositoryProviderService ?? throw new ArgumentNullException(nameof(repositoryProviderService));
        _logger = logger ?? throw new ArgumentNullException(nameof(logger));
    }

    /// <summary>
    /// List configured repository providers.
    /// </summary>
    [HttpGet]
    [ProducesResponseType(typeof(IEnumerable<RepositoryProviderConfig>), StatusCodes.Status200OK)]
    public ActionResult<IEnumerable<RepositoryProviderConfig>> GetProviders()
    {
        var providers = _repositoryProviderService.GetAvailableProviders();
        return Ok(providers);
    }

    /// <summary>
    /// Get a configured repository provider by key.
    /// </summary>
    [HttpGet("{provider}")]
    [ProducesResponseType(typeof(RepositoryProviderConfig), StatusCodes.Status200OK)]
    [ProducesResponseType(typeof(ProblemDetails), StatusCodes.Status404NotFound)]
    public ActionResult<RepositoryProviderConfig> GetProvider(string provider)
    {
        try
        {
            var providerInfo = _repositoryProviderService.GetProvider(provider);
            return Ok(providerInfo);
        }
        catch (ArgumentException ex)
        {
            _logger.LogWarning(ex, "Repository provider not found: {Provider}", provider);
            return NotFound(new ProblemDetails { Title = ex.Message, Status = StatusCodes.Status404NotFound });
        }
    }
}
