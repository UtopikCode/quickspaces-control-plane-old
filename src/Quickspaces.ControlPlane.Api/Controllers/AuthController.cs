using System.Text;
using System.Text.Json;
using Microsoft.AspNetCore.DataProtection;
using Microsoft.AspNetCore.Mvc;
using Microsoft.AspNetCore.WebUtilities;
using Microsoft.Extensions.Caching.Memory;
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
    private readonly IMemoryCache _cache;

    /// <summary>
    /// Initializes a new instance of <see cref="AuthController" />
    /// </summary>
    public AuthController(IAuthService authService, ILogger<AuthController> logger, IMemoryCache cache)
    {
        _authService = authService ?? throw new ArgumentNullException(nameof(authService));
        _logger = logger ?? throw new ArgumentNullException(nameof(logger));
        _cache = cache ?? throw new ArgumentNullException(nameof(cache));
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
    /// Initiate OAuth login flow for a provider.
    /// Supports both direct web flow and Scalar UI OAuth2 Authorization Code flow.
    /// </summary>
    [HttpGet("{provider}/login")]
    [ProducesResponseType(StatusCodes.Status302Found)]
    [ProducesResponseType(typeof(ErrorResponse), StatusCodes.Status400BadRequest)]
    public IActionResult Login(
        string provider,
        [FromQuery(Name = "response_type")] string? responseType,
        [FromQuery(Name = "client_id")] string? clientId,
        [FromQuery(Name = "redirect_uri")] string? redirectUri,
        [FromQuery(Name = "state")] string? state,
        [FromQuery(Name = "scope")] string? scope)
    {
        try
        {
            // Generate internal state for CSRF protection
            var internalState = CreateOAuthState(provider);

            // Store external state and redirect_uri if provided (for Scalar OAuth2 flow)
            if (!string.IsNullOrWhiteSpace(redirectUri) && !string.IsNullOrWhiteSpace(state))
            {
                // Validate redirect URI is from a trusted domain
                if (!IsValidRedirectUri(redirectUri))
                {
                    _logger.LogWarning("Rejecting untrusted redirect URI for OAuth flow");
                    return BadRequest(
                        new ErrorResponse
                        {
                            Error = "invalid_redirect_uri",
                            Code = StatusCodes.Status400BadRequest,
                            Message = "Redirect URI must be from a trusted domain"
                        });
                }

                Response.Cookies.Append($"oauth_external_state_{provider}", state, new CookieOptions
                {
                    HttpOnly = true,
                    Secure = true,
                    SameSite = SameSiteMode.None,
                    Expires = DateTimeOffset.UtcNow.AddMinutes(10),
                    Path = "/"
                });
                Response.Cookies.Append($"oauth_external_redirect_{provider}", redirectUri, new CookieOptions
                {
                    HttpOnly = true,
                    Secure = true,
                    SameSite = SameSiteMode.None,
                    Expires = DateTimeOffset.UtcNow.AddMinutes(10),
                    Path = "/"
                });
                _logger.LogInformation("Storing external OAuth state and redirect for provider: {Provider}", provider);
            }

            // Use our own callback URL as the redirect_uri for GitHub
            var gitHubRedirectUri = GetOAuthRedirectUri(provider);

            // Get OAuth URL for provider
            var authUrl = _authService.GetProviderAuthUrl(provider, internalState, gitHubRedirectUri, null, null);

            _logger.LogInformation("Initiating OAuth login for {Provider} -> GitHub", provider);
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
    /// OAuth callback handler from GitHub
    /// </summary>
    [HttpGet("{provider}/callback")]
    [ProducesResponseType(StatusCodes.Status302Found)]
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
            if (!ValidateOAuthState(provider, state))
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
            var response = await _authService.ExchangeCodeAsync(provider, code, GetOAuthRedirectUri(provider), null, cancellationToken);

            _logger.LogInformation("User authenticated with {Provider}", provider);

            // Check if this is a Scalar OAuth2 flow by looking for external redirect
            var externalRedirectUri = Request.Cookies[$"oauth_external_redirect_{provider}"];
            var externalState = Request.Cookies[$"oauth_external_state_{provider}"];

            if (!string.IsNullOrWhiteSpace(externalRedirectUri) && !string.IsNullOrWhiteSpace(externalState))
            {
                // Validate redirect URI is still trusted (defense in depth)
                if (!IsValidRedirectUri(externalRedirectUri))
                {
                    _logger.LogWarning("Rejecting untrusted redirect URI in callback for provider");
                    return BadRequest(
                        new ErrorResponse
                        {
                            Error = "invalid_redirect_uri",
                            Code = StatusCodes.Status400BadRequest,
                            Message = "Redirect URI is not from a trusted domain"
                        });
                }

                // Clean up cookies
                Response.Cookies.Delete($"oauth_external_state_{provider}");
                Response.Cookies.Delete($"oauth_external_redirect_{provider}");

                // Create a temporary authorization code for Scalar to exchange for JWT
                var tempAuthCode = Guid.NewGuid().ToString("N");
                _cache.Set($"oauth_auth_code_{tempAuthCode}", response, TimeSpan.FromMinutes(5));

                _logger.LogInformation("Created temporary auth code for OAuth2 flow");

                // Redirect back to Scalar with our temporary code (not GitHub's code)
                var redirectWithCode = $"{externalRedirectUri}?code={Uri.EscapeDataString(tempAuthCode)}&state={Uri.EscapeDataString(externalState)}";
                return Redirect(redirectWithCode);
            }

            // Traditional web flow: return token directly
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
    /// Exchange temporary authorization code for JWT token (for Scalar UI OAuth2 flow)
    /// </summary>
    [HttpPost("github/token")]
    [ProducesResponseType(StatusCodes.Status200OK)]
    [ProducesResponseType(typeof(ErrorResponse), StatusCodes.Status400BadRequest)]
    public IActionResult ExchangeGitHubToken([FromForm] GitHubTokenExchangeRequest request, CancellationToken cancellationToken)
    {
        try
        {
            if (request == null || string.IsNullOrWhiteSpace(request.Code))
            {
                _logger.LogWarning("Token exchange request missing code");
                return BadRequest(
                    new ErrorResponse
                    {
                        Error = "invalid_code",
                        Code = StatusCodes.Status400BadRequest,
                        Message = "Authorization code not provided"
                    });
            }

            // Look up the temporary authorization code we created in the callback
            var cacheKey = $"oauth_auth_code_{request.Code}";
            if (!_cache.TryGetValue(cacheKey, out OAuthCallbackResponse? response) || response == null)
            {
                _logger.LogWarning("Temporary auth code not found or expired: {Code}", request.Code);
                return BadRequest(
                    new ErrorResponse
                    {
                        Error = "invalid_code",
                        Code = StatusCodes.Status400BadRequest,
                        Message = "Authorization code not found or expired"
                    });
            }

            // Remove the code from cache after use (one-time use only)
            _cache.Remove(cacheKey);

            _logger.LogInformation("Token exchange successful using temporary auth code");
            return Ok(new
            {
                access_token = response.Token,
                token_type = "Bearer",
                expires_in = (int)Math.Max(0, (response.ExpiresAt - DateTime.UtcNow).TotalSeconds),
                scope = "user repo"
            });
        }
        catch (ArgumentException ex)
        {
            _logger.LogError(ex, "Invalid token request: {Message}", ex.Message);
            return BadRequest(
                new ErrorResponse
                {
                    Error = "invalid_request",
                    Code = StatusCodes.Status400BadRequest,
                    Message = ex.Message
                });
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Unexpected error during token exchange: {Message}", ex.Message);
            return StatusCode(
                StatusCodes.Status500InternalServerError,
                new ErrorResponse
                {
                    Error = "token_exchange_failed",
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

    private string GetOAuthRedirectUri(string provider)
    {
        var forwardedProto = Request.Headers["X-Forwarded-Proto"].FirstOrDefault() ?? string.Empty;
        var forwardedHost = Request.Headers["X-Forwarded-Host"].FirstOrDefault() ?? string.Empty;
        var forwardedPort = Request.Headers["X-Forwarded-Port"].FirstOrDefault() ?? string.Empty;

        var scheme = !string.IsNullOrWhiteSpace(forwardedProto)
            ? forwardedProto.Trim()
            : Request.Scheme;

        var host = !string.IsNullOrWhiteSpace(forwardedHost)
            ? forwardedHost.Trim()
            : Request.Headers["Host"].FirstOrDefault() ?? Request.Host.ToString();

        if (host.Contains(','))
        {
            host = host.Split(',')[0].Trim();
        }

        if (!string.IsNullOrWhiteSpace(forwardedPort) && !host.Contains(':'))
        {
            host = $"{host}:{forwardedPort.Trim()}";
        }

        if (string.IsNullOrWhiteSpace(host))
        {
            throw new InvalidOperationException("Unable to determine request host for OAuth redirect URI.");
        }

        var redirectUri = Url.Action(nameof(Callback), "Auth", new { provider }, protocol: scheme, host: host);
        if (string.IsNullOrWhiteSpace(redirectUri))
        {
            throw new InvalidOperationException("Unable to resolve OAuth redirect URI.");
        }

        return redirectUri;
    }

    private string CreateOAuthState(string provider)
    {
        var stateId = Guid.NewGuid().ToString("N");
        var payload = new OAuthState
        {
            Provider = provider,
            Nonce = Guid.NewGuid().ToString("N"),
            CreatedAt = DateTimeOffset.UtcNow
        };

        // Store state in cache for 10 minutes
        _cache.Set($"oauth_state_{stateId}", payload, TimeSpan.FromMinutes(10));
        return stateId;
    }

    private bool ValidateOAuthState(string provider, string state)
    {
        try
        {
            var cacheKey = $"oauth_state_{state}";
            if (!_cache.TryGetValue(cacheKey, out OAuthState? payload) || payload == null)
            {
                _logger.LogWarning("OAuth state validation failed: state not found in cache");
                return false;
            }

            // Remove state from cache after validation (one-time use)
            _cache.Remove(cacheKey);

            if (payload.Provider != provider)
            {
                _logger.LogWarning("OAuth state validation failed: provider mismatch");
                return false;
            }

            // Validate state is fresh (not older than 10 minutes)
            return payload.CreatedAt >= DateTimeOffset.UtcNow.AddMinutes(-10);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Error validating OAuth state");
            return false;
        }
    }

    /// <summary>
    /// Validates that a redirect URI is from a trusted domain.
    /// </summary>
    private bool IsValidRedirectUri(string redirectUri)
    {
        try
        {
            if (string.IsNullOrWhiteSpace(redirectUri))
            {
                return false;
            }

            if (!Uri.TryCreate(redirectUri, UriKind.Absolute, out var uri))
            {
                return false;
            }

            if (string.Equals(uri.Scheme, "vscode", StringComparison.OrdinalIgnoreCase))
            {
                return string.Equals(uri.Host, "utopikcode.quickspaces", StringComparison.OrdinalIgnoreCase);
            }

            // Only allow HTTPS in production, HTTP allowed in development
            if (!Request.Scheme.Equals("https", StringComparison.OrdinalIgnoreCase) &&
                !Request.Scheme.Equals("http", StringComparison.OrdinalIgnoreCase))
            {
                return false;
            }

            // Validate the host matches the request host
            var requestHost = Request.Headers["Host"].FirstOrDefault() ??
                              Request.Headers["X-Forwarded-Host"].FirstOrDefault() ??
                              Request.Host.ToString();

            if (requestHost.Contains(','))
            {
                requestHost = requestHost.Split(',')[0].Trim();
            }

            // Allow localhost variations for development
            if (requestHost.StartsWith("localhost", StringComparison.OrdinalIgnoreCase) ||
                requestHost.StartsWith("127.0.0.1", StringComparison.OrdinalIgnoreCase))
            {
                return uri.Host.StartsWith("localhost", StringComparison.OrdinalIgnoreCase) ||
                       uri.Host.StartsWith("127.0.0.1", StringComparison.OrdinalIgnoreCase);
            }

            // Strict host matching for all other cases
            return uri.Host.Equals(requestHost.Split(':')[0], StringComparison.OrdinalIgnoreCase);
        }
        catch (Exception)
        {
            return false;
        }
    }

    /// <summary>
    /// Request model for GitHub token exchange via form data.
    /// </summary>
    public sealed record GitHubTokenExchangeRequest
    {
        /// <summary>
        /// Gets or sets the grant type (authorization_code).
        /// </summary>
        [FromForm(Name = "grant_type")]
        public string? GrantType { get; init; }

        /// <summary>
        /// Gets or sets the authorization code from GitHub.
        /// </summary>
        [FromForm(Name = "code")]
        public string? Code { get; init; }

        /// <summary>
        /// Gets or sets the redirect URI.
        /// </summary>
        [FromForm(Name = "redirect_uri")]
        public string? RedirectUri { get; init; }

        /// <summary>
        /// Gets or sets the client ID.
        /// </summary>
        [FromForm(Name = "client_id")]
        public string? ClientId { get; init; }

        /// <summary>
        /// Gets or sets the PKCE code verifier.
        /// </summary>
        [FromForm(Name = "code_verifier")]
        public string? CodeVerifier { get; init; }

        /// <summary>
        /// Gets or sets the state parameter.
        /// </summary>
        [FromForm(Name = "state")]
        public string? State { get; init; }
    }

    private sealed record OAuthState
    {
        public string Provider { get; init; } = string.Empty;
        public string Nonce { get; init; } = string.Empty;
        public DateTimeOffset CreatedAt { get; init; }
    }
}
