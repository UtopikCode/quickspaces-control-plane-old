using System.Net.Http.Headers;
using System.Net.Http.Json;
using System.Text.Json;
using System.Text.Json.Serialization;
using Microsoft.Extensions.Logging;
using Quickspaces.ControlPlane.Core.Services.Auth;

namespace Quickspaces.ControlPlane.Infrastructure.Services.Auth;

/// <summary>
/// Generic OAuth2 provider that works with any standard OAuth2-compliant service
/// </summary>
public class GenericOAuth2Provider : IOAuthProvider
{
    private readonly string _providerName;
    private readonly string _clientId;
    private readonly string _clientSecret;
    private readonly string _authorizationUrl;
    private readonly string _tokenUrl;
    private readonly string _userUrl;
    private readonly string _userIdPath;
    private readonly string _userLoginPath;
    private readonly string _userNamePath;
    private readonly string _userEmailPath;
    private readonly string _scope;
    private readonly IHttpClientFactory _httpClientFactory;
    private readonly ILogger<GenericOAuth2Provider> _logger;

    /// <summary>
    /// Initializes a new instance of the <see cref="GenericOAuth2Provider"/> class.
    /// </summary>
    public GenericOAuth2Provider(
        string providerName,
        string clientId,
        string clientSecret,
        string authorizationUrl,
        string tokenUrl,
        string userUrl,
        string scope,
        IHttpClientFactory httpClientFactory,
        ILogger<GenericOAuth2Provider> logger,
        string userIdPath = "id",
        string userLoginPath = "login",
        string userNamePath = "name",
        string userEmailPath = "email")
    {
        _providerName = providerName;
        _clientId = clientId;
        _clientSecret = clientSecret;
        _authorizationUrl = authorizationUrl;
        _tokenUrl = tokenUrl;
        _userUrl = userUrl;
        _scope = scope;
        _httpClientFactory = httpClientFactory;
        _logger = logger;
        _userIdPath = userIdPath;
        _userLoginPath = userLoginPath;
        _userNamePath = userNamePath;
        _userEmailPath = userEmailPath;
    }

    /// <summary>
    /// Gets the provider name.
    /// </summary>
    public string GetProviderName() => _providerName;

    /// <summary>
    /// Gets the OAuth authorization URL.
    /// </summary>
    public string GetAuthorizationUrl(string state, string redirectUri)
    {
        var query = new List<string>
        {
            $"client_id={Uri.EscapeDataString(_clientId)}",
            $"redirect_uri={Uri.EscapeDataString(redirectUri)}",
            $"response_type=code",
            $"state={Uri.EscapeDataString(state)}",
            $"scope={Uri.EscapeDataString(_scope)}"
        };

        return $"{_authorizationUrl}?{string.Join('&', query)}";
    }

    /// <summary>
    /// Exchanges an authorization code for an access token.
    /// </summary>
    public async Task<OAuthTokenResponse> ExchangeCodeAsync(string code, string redirectUri, CancellationToken cancellationToken = default)
    {
        _logger.LogInformation("Exchanging code for {Provider}", _providerName);

        var formData = new List<KeyValuePair<string, string>>
        {
            new("client_id", _clientId),
            new("client_secret", _clientSecret),
            new("code", code),
            new("redirect_uri", redirectUri),
            new("grant_type", "authorization_code")
        };

        var client = _httpClientFactory.CreateClient();
        var request = new HttpRequestMessage(HttpMethod.Post, _tokenUrl)
        {
            Content = new FormUrlEncodedContent(formData)
        };
        request.Headers.Accept.Clear();
        request.Headers.Accept.Add(new MediaTypeWithQualityHeaderValue("application/json"));
        request.Headers.UserAgent.ParseAdd("QuickspacesControlPlane/1.0");

        var response = await client.SendAsync(request, cancellationToken);
        var responseContent = await response.Content.ReadAsStringAsync(cancellationToken);

        _logger.LogInformation("Token response from {Provider} - Status: {StatusCode}", _providerName, response.StatusCode);

        if (!response.IsSuccessStatusCode)
        {
            _logger.LogError("Token exchange failed for {Provider}: {Content}", _providerName, responseContent);
            response.EnsureSuccessStatusCode();
        }

        var tokenResponse = JsonSerializer.Deserialize<JsonElement>(responseContent);

        var accessToken = tokenResponse.GetProperty("access_token").GetString();
        if (string.IsNullOrEmpty(accessToken))
        {
            _logger.LogError("No access_token in response from {Provider}", _providerName);
            throw new InvalidOperationException($"{_providerName} did not return an access token.");
        }

        var expiresIn = tokenResponse.TryGetProperty("expires_in", out var expiresInProp)
            ? expiresInProp.GetInt32()
            : (int?)null;

        var refreshToken = tokenResponse.TryGetProperty("refresh_token", out var refreshProp)
            ? refreshProp.GetString()
            : null;

        _logger.LogInformation("Successfully exchanged code for {Provider}", _providerName);
        return new OAuthTokenResponse(accessToken, "Bearer", expiresIn, refreshToken);
    }

    /// <summary>
    /// Gets user information using an access token.
    /// </summary>
    public async Task<OAuthUserInfo> GetUserAsync(string accessToken, CancellationToken cancellationToken = default)
    {
        _logger.LogInformation("Fetching user info from {Provider}", _providerName);

        var client = _httpClientFactory.CreateClient();
        var request = new HttpRequestMessage(HttpMethod.Get, _userUrl);
        request.Headers.Authorization = new AuthenticationHeaderValue("Bearer", accessToken);
        request.Headers.Accept.Clear();
        request.Headers.Accept.Add(new MediaTypeWithQualityHeaderValue("application/json"));
        request.Headers.UserAgent.ParseAdd("QuickspacesControlPlane/1.0");

        var response = await client.SendAsync(request, cancellationToken);
        var responseContent = await response.Content.ReadAsStringAsync(cancellationToken);

        if (!response.IsSuccessStatusCode)
        {
            _logger.LogError("Failed to get user from {Provider}: {Content}", _providerName, responseContent);
            response.EnsureSuccessStatusCode();
        }

        var userJson = JsonSerializer.Deserialize<JsonElement>(responseContent);

        var id = GetJsonValue(userJson, _userIdPath);
        var login = GetJsonValue(userJson, _userLoginPath);
        var name = GetJsonValue(userJson, _userNamePath);
        var email = GetJsonValue(userJson, _userEmailPath);

        if (string.IsNullOrEmpty(id) || string.IsNullOrEmpty(login))
        {
            _logger.LogError("Missing required user fields from {Provider}", _providerName);
            throw new InvalidOperationException($"Required user fields missing from {_providerName}");
        }

        _logger.LogInformation("Successfully fetched user from {Provider}: {UserId}", _providerName, id);
        return new OAuthUserInfo(id, login, name, email);
    }

    private string? GetJsonValue(JsonElement element, string path)
    {
        var parts = path.Split('.');
        var current = element;

        foreach (var part in parts)
        {
            if (!current.TryGetProperty(part, out var next))
            {
                return null;
            }
            current = next;
        }

        return current.ValueKind switch
        {
            JsonValueKind.String => current.GetString(),
            JsonValueKind.Number => current.GetInt32().ToString(),
            _ => null
        };
    }
}
