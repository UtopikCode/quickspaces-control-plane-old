using System;
using System.Text;
using System.Text.Json;
using Microsoft.AspNetCore.DataProtection;
using Microsoft.AspNetCore.Mvc;
using Microsoft.AspNetCore.WebUtilities;
using Microsoft.Extensions.Caching.Memory;
using Microsoft.Extensions.Options;
using Quickspaces.ControlPlane.Core.Configuration;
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
    private readonly OAuthSettings _oauthSettings;

    /// <summary>
    /// Initializes a new instance of <see cref="AuthController" />
    /// </summary>
    public AuthController(IAuthService authService, ILogger<AuthController> logger, IMemoryCache cache, IOptions<OAuthSettings> oauthSettings)
    {
        _authService = authService ?? throw new ArgumentNullException(nameof(authService));
        _logger = logger ?? throw new ArgumentNullException(nameof(logger));
        _cache = cache ?? throw new ArgumentNullException(nameof(cache));
        _oauthSettings = oauthSettings?.Value ?? throw new ArgumentNullException(nameof(oauthSettings));
    }

    /// <summary>
    /// Initiate OAuth login flow.
    /// Supports both direct web flow and Scalar UI OAuth2 Authorization Code flow.
    /// </summary>
    [HttpGet("oauth/login")]
    [ProducesResponseType(StatusCodes.Status302Found)]
    [ProducesResponseType(typeof(ErrorResponse), StatusCodes.Status400BadRequest)]
    public IActionResult Login(
        [FromQuery(Name = "response_type")] string? responseType,
        [FromQuery(Name = "client_id")] string? clientId,
        [FromQuery(Name = "redirect_uri")] string? redirectUri,
        [FromQuery(Name = "state")] string? state,
        [FromQuery(Name = "scope")] string? scope)
    {
        var provider = Request.Path.Value?.Contains("oauth", StringComparison.OrdinalIgnoreCase) == true
            ? "oauth"
            : "oauth";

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

            // Use our own callback URL as the redirect_uri for OAuth
            var redirectUriForProvider = GetOAuthRedirectUri(provider);

            // Get OAuth URL
            var authUrl = _authService.GetProviderAuthUrl(internalState, redirectUriForProvider, null, null, scope);

            _logger.LogInformation("Initiating OAuth login for {Provider}", provider);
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
        catch (InvalidOperationException ex)
        {
            _logger.LogWarning(ex, "OAuth login attempt failed because OAuth is not configured.");
            return BadRequest(
                new ErrorResponse
                {
                    Error = "oauth_not_configured",
                    Code = StatusCodes.Status400BadRequest,
                    Message = "GitHub OAuth is not configured. Set Authentication:OAuth:ClientId and Authentication:OAuth:ClientSecret."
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
    /// OAuth callback handler from provider
    /// </summary>
    [HttpGet("oauth/callback")]
    [ProducesResponseType(StatusCodes.Status302Found)]
    [ProducesResponseType(typeof(OAuthCallbackResponse), StatusCodes.Status200OK)]
    [ProducesResponseType(typeof(ErrorResponse), StatusCodes.Status400BadRequest)]
    public async Task<IActionResult> Callback(
        [FromQuery] string? code,
        [FromQuery(Name = "state")] string? callbackState,
        CancellationToken cancellationToken)
    {
        const string provider = "oauth";

        try
        {
            if (!string.IsNullOrWhiteSpace(callbackState) && !ValidateOAuthState(provider, callbackState))
            {
                _logger.LogWarning("OAuth callback state validation failed for provider: {Provider}", provider);
                return BadRequest(
                    new ErrorResponse
                    {
                        Error = "invalid_state",
                        Code = StatusCodes.Status400BadRequest,
                        Message = "OAuth state validation failed"
                    });
            }

            if (string.IsNullOrWhiteSpace(code))
            {
                return BadRequest(
                    new ErrorResponse
                    {
                        Error = "invalid_code",
                        Code = StatusCodes.Status400BadRequest,
                        Message = "Authorization code not provided"
                    });
            }

            var appResponse = await _authService.ExchangeAuthorizationCodeAsync(code, GetOAuthRedirectUri(provider), cancellationToken);
            _logger.LogInformation("OAuth authenticated for code exchange");

            var externalAppRedirectUri = Request.Cookies[$"oauth_external_redirect_{provider}"];
            var externalAppState = Request.Cookies[$"oauth_external_state_{provider}"];

            if (!string.IsNullOrWhiteSpace(externalAppRedirectUri) && !string.IsNullOrWhiteSpace(externalAppState))
            {
                if (!IsValidRedirectUri(externalAppRedirectUri))
                {
                    _logger.LogWarning("Rejecting untrusted redirect URI in OAuth callback");
                    return BadRequest(
                        new ErrorResponse
                        {
                            Error = "invalid_redirect_uri",
                            Code = StatusCodes.Status400BadRequest,
                            Message = "Redirect URI is not from a trusted domain"
                        });
                }

                Response.Cookies.Delete($"oauth_external_state_{provider}");
                Response.Cookies.Delete($"oauth_external_redirect_{provider}");

                var tempAuthCode = Guid.NewGuid().ToString("N");
                _cache.Set($"oauth_auth_code_{tempAuthCode}", appResponse, TimeSpan.FromMinutes(5));

                _logger.LogInformation("Created temporary auth code for OAuth2 flow");

                var redirectWithCode = $"{externalAppRedirectUri}?code={Uri.EscapeDataString(tempAuthCode)}&state={Uri.EscapeDataString(externalAppState)}";
                return Redirect(redirectWithCode);
            }

            return Ok(appResponse);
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
    [HttpPost("oauth/token")]
    [ProducesResponseType(StatusCodes.Status200OK)]
    [ProducesResponseType(typeof(ErrorResponse), StatusCodes.Status400BadRequest)]
    public async Task<IActionResult> ExchangeOAuthToken([FromForm] OAuthTokenExchangeRequest request, CancellationToken cancellationToken)
    {
        try
        {
            if (request != null && !string.IsNullOrWhiteSpace(request.Code))
            {
                // Look up the temporary authorization code we created in the callback
                var cacheKey = $"oauth_auth_code_{request.Code}";
                if (!_cache.TryGetValue(cacheKey, out OAuthCallbackResponse? response) || response == null)
                {
                    _logger.LogWarning("Temporary auth code not found or expired.");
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

            var accessToken = !string.IsNullOrWhiteSpace(request?.AccessToken)
                ? request.AccessToken
                : GetAuthorizationBearerToken();

            if (string.IsNullOrWhiteSpace(accessToken))
            {
                _logger.LogWarning("Token exchange request missing access token");
                return BadRequest(
                    new ErrorResponse
                    {
                        Error = "invalid_token",
                        Code = StatusCodes.Status400BadRequest,
                        Message = "Access token not provided"
                    });
            }

            var tokenResponse = await _authService.ExchangeAccessTokenAsync(accessToken, cancellationToken);
            _logger.LogInformation("Token exchange successful using access token");
            return Ok(new
            {
                access_token = tokenResponse.Token,
                token_type = "Bearer",
                expires_in = (int)Math.Max(0, (tokenResponse.ExpiresAt - DateTime.UtcNow).TotalSeconds),
                scope = _oauthSettings.RequiredAccessTokenScopes
            });
        }
        catch (ArgumentException ex)
        {
            _logger.LogError(ex, "Invalid token request.");
            return BadRequest(
                new ErrorResponse
                {
                    Error = "invalid_request",
                    Code = StatusCodes.Status400BadRequest,
                    Message = ex.Message
                });
        }
        catch (InvalidOperationException ex)
        {
            _logger.LogWarning(ex, "GitHub token exchange failed.");
            return BadRequest(
                new ErrorResponse
                {
                    Error = "invalid_token",
                    Code = StatusCodes.Status400BadRequest,
                    Message = ex.Message
                });
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Unexpected error during token exchange.");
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

    private string? GetAuthorizationBearerToken()
    {
        var authorizationHeader = Request.Headers["Authorization"].FirstOrDefault();
        if (string.IsNullOrWhiteSpace(authorizationHeader) || !authorizationHeader.StartsWith("Bearer ", StringComparison.OrdinalIgnoreCase))
        {
            return null;
        }

        return authorizationHeader["Bearer ".Length..].Trim();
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

        var callbackPath = "/api/v1/auth/oauth/callback";

        return $"{scheme}://{host}{callbackPath}";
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
    /// Request model for OAuth token exchange via form data.
    /// </summary>
    public sealed record OAuthTokenExchangeRequest
    {
        /// <summary>
        /// Gets or sets the grant type (authorization_code).
        /// </summary>
        [FromForm(Name = "grant_type")]
        public string? GrantType { get; init; }

        /// <summary>
        /// Gets or sets the authorization code.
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

        /// <summary>
        /// Gets or sets the access token for direct token exchange.
        /// </summary>
        [FromForm(Name = "access_token")]
        public string? AccessToken { get; init; }
    }

    private sealed record OAuthState
    {
        public string Provider { get; init; } = string.Empty;
        public string Nonce { get; init; } = string.Empty;
        public DateTimeOffset CreatedAt { get; init; }
    }
}
