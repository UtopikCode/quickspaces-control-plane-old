using Microsoft.AspNetCore.Mvc;
using Quickspaces.ControlPlane.Core.Configuration;
using Quickspaces.ControlPlane.Core.Services.Providers;

namespace Quickspaces.ControlPlane.Api.Controllers;

/// <summary>
/// Repository provider configuration endpoints.
/// </summary>
[ApiController]
[Route("api/v1/providers")]
public class ProvidersController : ControllerBase
{
    private readonly IProviderService _providerService;
    private readonly ILogger<ProvidersController> _logger;

    /// <summary>
    /// Initializes a new instance of <see cref="ProvidersController" />.
    /// </summary>
    public ProvidersController(
        IProviderService providerService,
        ILogger<ProvidersController> logger)
    {
        _providerService = providerService ?? throw new ArgumentNullException(nameof(providerService));
        _logger = logger ?? throw new ArgumentNullException(nameof(logger));
    }

    /// <summary>
    /// List configured providers.
    /// </summary>
    [HttpGet]
    [ProducesResponseType(typeof(IEnumerable<ProviderConfig>), StatusCodes.Status200OK)]
    public ActionResult<IEnumerable<ProviderConfig>> GetProviders()
    {
        var providers = _providerService.GetAvailableProviders();
        return Ok(providers);
    }

    /// <summary>
    /// Get a configured provider by key.
    /// </summary>
    [HttpGet("{provider}")]
    [ProducesResponseType(typeof(ProviderConfig), StatusCodes.Status200OK)]
    [ProducesResponseType(typeof(ProblemDetails), StatusCodes.Status404NotFound)]
    public ActionResult<ProviderConfig> GetProvider(string provider)
    {
        try
        {
            var providerInfo = _providerService.GetProvider(provider);
            return Ok(providerInfo);
        }
        catch (ArgumentException ex)
        {
            _logger.LogWarning(ex, "Repository provider not found: {Provider}", provider);
            return NotFound(new ProblemDetails { Title = ex.Message, Status = StatusCodes.Status404NotFound });
        }
    }
}
