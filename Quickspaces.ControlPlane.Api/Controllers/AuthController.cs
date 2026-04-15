using System.Text.Json;
using Microsoft.AspNetCore.Mvc;
using Microsoft.AspNetCore.WebUtilities;
using Quickspaces.ControlPlane.Core.Dtos;
using Quickspaces.ControlPlane.Core.Dtos.Auth;
using Quickspaces.ControlPlane.Core.Services.Auth;

namespace Quickspaces.ControlPlane.Api.Controllers;

/// <summary>
/// Authentication endpoints
/// </summary>
[ApiController]
[Route("api/v1/auth")]
public class AuthController : ControllerBase
{
    private readonly IAuthService _authService;
    private readonly ILogger<AuthController> _logger;

    /// <summary>
    /// Initializes a new instance of <see cref="AuthController" />
    /// </summary>
    public AuthController(IAuthService authService, ILogger<AuthController> logger)
    {
        _authService = authService ?? throw new ArgumentNullException(nameof(authService));
        _logger = logger ?? throw new ArgumentNullException(nameof(logger));
    }

    /// <summary>
    /// List available authentication providers
    /// </summary>
    [HttpGet("providers")]
    [ProducesResponseType(typeof(AuthProvidersResponse), StatusCodes.Status200OK)]
    public IActionResult GetAvailableProviders()
    {
        try
        {
            var response = _authService.GetAvailableProviders();
            return Ok(response);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Failed to get auth providers");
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
    /// Initiate OAuth login flow for a provider
    /// </summary>
    [HttpGet("{provider}/login")]
    [ProducesResponseType(StatusCodes.Status302Found)]
    [ProducesResponseType(typeof(ErrorResponse), StatusCodes.Status400BadRequest)]
    public IActionResult Login(string provider)
    {
        try
        {
            // Generate CSRF state token and encode the provider into the state
            var state = CreateOAuthState(provider);

            // Get OAuth URL for provider
            var authUrl = _authService.GetProviderAuthUrl(provider, state);

            // Store state in session for callback validation
            HttpContext.Session.SetString($"oauth_state_{provider}", state);

            _logger.LogInformation("Redirecting to {Provider} OAuth login", provider);
            return Redirect(authUrl);
        }
        catch (ArgumentException ex)
        {
            _logger.LogError(ex, "Invalid provider: {Provider}", provider);
            return BadRequest(
                new ErrorResponse
                {
                    Error = "invalid_provider",
                    Code = StatusCodes.Status400BadRequest,
                    Message = "Provider not configured or not found"
                });
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Failed to initiate login for provider: {Provider}", provider);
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
    /// OAuth callback handler
    /// </summary>
    [HttpGet("{provider}/callback")]
    [ProducesResponseType(typeof(OAuthCallbackResponse), StatusCodes.Status200OK)]
    [ProducesResponseType(typeof(ErrorResponse), StatusCodes.Status400BadRequest)]
    public async Task<IActionResult> Callback(string provider, [FromQuery] string code, [FromQuery] string state, [FromQuery] string? installationId, CancellationToken cancellationToken)
    {
        try
        {
            // Handle GitHub App installation flow separately
            if (provider.Equals("github-app", StringComparison.OrdinalIgnoreCase))
            {
                if (string.IsNullOrEmpty(installationId))
                {
                    return BadRequest(
                        new ErrorResponse
                        {
                            Error = "invalid_installation_id",
                            Code = StatusCodes.Status400BadRequest,
                            Message = "Installation ID not provided"
                        });
                }

                var appResponse = await _authService.ExchangeGitHubAppInstallationAsync(installationId, cancellationToken);
                _logger.LogInformation("GitHub App installation authenticated: {InstallationId}", installationId);
                return Ok(appResponse);
            }

            // Validate code
            if (string.IsNullOrEmpty(code))
            {
                return BadRequest(
                    new ErrorResponse
                    {
                        Error = "invalid_code",
                        Code = StatusCodes.Status400BadRequest,
                        Message = "Authorization code not provided"
                    });
            }

            // Validate state for CSRF protection
            var savedState = HttpContext.Session.GetString($"oauth_state_{provider}");
            if (string.IsNullOrEmpty(savedState) || savedState != state)
            {
                _logger.LogWarning("State mismatch for provider: {Provider}", provider);
                return BadRequest(
                    new ErrorResponse
                    {
                        Error = "invalid_state",
                        Code = StatusCodes.Status400BadRequest,
                        Message = "CSRF validation failed"
                    });
            }

            // Exchange code for token
            var response = await _authService.ExchangeCodeAsync(provider, code, cancellationToken);

            _logger.LogInformation("User authenticated with {Provider}", provider);
            return Ok(response);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Failed to process OAuth callback for provider: {Provider}", provider);
            return StatusCode(
                StatusCodes.Status500InternalServerError,
                new ErrorResponse
                {
                    Error = "code_exchange_failed",
                    Code = StatusCodes.Status500InternalServerError,
                    Message = ex.Message
                });
        }
    }

    /// <summary>
    /// Exchange GitHub App installation ID for a session token
    /// </summary>
    [HttpPost("github-app/token")]
    [ProducesResponseType(typeof(OAuthCallbackResponse), StatusCodes.Status200OK)]
    [ProducesResponseType(typeof(ErrorResponse), StatusCodes.Status400BadRequest)]
    public async Task<IActionResult> CreateGitHubAppToken([FromBody] Core.Dtos.Auth.GitHubAppInstallationTokenRequest request, CancellationToken cancellationToken)
    {
        try
        {
            if (request == null || string.IsNullOrWhiteSpace(request.InstallationId))
            {
                return BadRequest(
                    new ErrorResponse
                    {
                        Error = "invalid_installation_id",
                        Code = StatusCodes.Status400BadRequest,
                        Message = "GitHub App installation ID is required"
                    });
            }

            var response = await _authService.ExchangeGitHubAppInstallationAsync(request.InstallationId, cancellationToken);
            _logger.LogInformation("GitHub App installation authenticated: {InstallationId}", request.InstallationId);
            return Ok(response);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Failed to exchange GitHub App installation token");
            return StatusCode(
                StatusCodes.Status500InternalServerError,
                new ErrorResponse
                {
                    Error = "installation_exchange_failed",
                    Code = StatusCodes.Status500InternalServerError,
                    Message = ex.Message
                });
        }
    }

    /// <summary>
    /// Logout current user
    /// </summary>
    [HttpPost("logout")]
    [ProducesResponseType(StatusCodes.Status200OK)]
    [ProducesResponseType(typeof(ErrorResponse), StatusCodes.Status500InternalServerError)]
    public async Task<IActionResult> Logout([FromHeader(Name = "Authorization")] string? authorizationHeader, CancellationToken cancellationToken)
    {
        try
        {
            var token = authorizationHeader?.Replace("Bearer ", string.Empty) ?? string.Empty;

            if (string.IsNullOrEmpty(token))
            {
                return Ok(new { message = "logged_out" });
            }

            await _authService.LogoutAsync(token, cancellationToken);

            _logger.LogInformation("User logged out");
            return Ok(new { message = "logged_out" });
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Failed to logout user");
            return StatusCode(
                StatusCodes.Status500InternalServerError,
                new ErrorResponse
                {
                    Error = "logout_failed",
                    Code = StatusCodes.Status500InternalServerError,
                    Message = ex.Message
                });
        }
    }

    private static string CreateOAuthState(string provider)
    {
        var payload = new OAuthState
        {
            Provider = provider,
            Nonce = Guid.NewGuid().ToString("N")
        };

        var serialized = JsonSerializer.SerializeToUtf8Bytes(payload);
        return WebEncoders.Base64UrlEncode(serialized);
    }

    private sealed record OAuthState
    {
        public string Provider { get; init; } = string.Empty;
        public string Nonce { get; init; } = string.Empty;
    }
}
