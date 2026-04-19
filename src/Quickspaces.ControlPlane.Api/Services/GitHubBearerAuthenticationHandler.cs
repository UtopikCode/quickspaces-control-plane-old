using System.Net.Http.Headers;
using System.Net.Http.Json;
using System.Security.Claims;
using System.Text.Json;
using System.Text.Encodings.Web;
using Microsoft.AspNetCore.Authentication;
using Microsoft.EntityFrameworkCore;
using Microsoft.Extensions.Logging;
using Microsoft.Extensions.Options;
using Quickspaces.ControlPlane.Core.Configuration;
using Quickspaces.ControlPlane.Infrastructure.Data;
using Quickspaces.ControlPlane.Infrastructure.Models;

namespace Quickspaces.ControlPlane.Api.Services;

/// <summary>
/// Authenticates requests using a GitHub bearer token and maps the GitHub user to a QuickSpaces account.
/// </summary>
public sealed class GitHubBearerAuthenticationHandler : AuthenticationHandler<AuthenticationSchemeOptions>
{
    private readonly IHttpClientFactory _httpClientFactory;
    private readonly ControlPlaneDbContext _dbContext;
    private readonly GitHubAppSettings _githubAppSettings;

    /// <summary>
    /// Initializes a new instance of the <see cref="GitHubBearerAuthenticationHandler"/> class.
    /// </summary>
    /// <param name="options">The authentication scheme options monitor.</param>
    /// <param name="logger">The logger factory.</param>
    /// <param name="encoder">The URL encoder.</param>
    /// <param name="httpClientFactory">The HTTP client factory.</param>
    /// <param name="dbContext">The control plane database context.</param>
    /// <param name="githubAppSettings">GitHub application settings.</param>
    public GitHubBearerAuthenticationHandler(
        IOptionsMonitor<AuthenticationSchemeOptions> options,
        ILoggerFactory logger,
        UrlEncoder encoder,
        IHttpClientFactory httpClientFactory,
        ControlPlaneDbContext dbContext,
        IOptions<GitHubAppSettings> githubAppSettings)
        : base(options, logger, encoder)
    {
        _httpClientFactory = httpClientFactory ?? throw new ArgumentNullException(nameof(httpClientFactory));
        _dbContext = dbContext ?? throw new ArgumentNullException(nameof(dbContext));
        _githubAppSettings = githubAppSettings?.Value ?? throw new ArgumentNullException(nameof(githubAppSettings));
    }

    /// <summary>
    /// Authenticate the incoming request using the GitHub bearer token.
    /// </summary>
    /// <returns>An authentication result describing success or failure.</returns>
    protected override async Task<AuthenticateResult> HandleAuthenticateAsync()
    {
        if (!Request.Headers.TryGetValue("Authorization", out var authorizationHeaders))
        {
            return AuthenticateResult.NoResult();
        }

        var headerValue = authorizationHeaders.FirstOrDefault();
        if (string.IsNullOrWhiteSpace(headerValue) || !headerValue.StartsWith("Bearer ", StringComparison.OrdinalIgnoreCase))
        {
            return AuthenticateResult.Fail("Authorization header missing bearer token.");
        }

        var accessToken = headerValue.Substring("Bearer ".Length).Trim();
        if (string.IsNullOrWhiteSpace(accessToken))
        {
            return AuthenticateResult.Fail("Bearer token is empty.");
        }

        try
        {
            var githubUser = await ValidateGitHubTokenAsync(accessToken, Context.RequestAborted);
            if (githubUser == null)
            {
                return AuthenticateResult.Fail("GitHub token validation failed.");
            }

            var account = await ResolveQuickSpacesAccountAsync(githubUser, Context.RequestAborted);
            var claims = new List<Claim>
            {
                new Claim(ClaimTypes.NameIdentifier, account.Id.ToString()),
                new Claim(ClaimTypes.Name, account.GitHubUsername),
                new Claim("github_id", githubUser.Id.ToString())
            };

            var identity = new ClaimsIdentity(claims, Scheme.Name);
            var principal = new ClaimsPrincipal(identity);
            var ticket = new AuthenticationTicket(principal, Scheme.Name);
            return AuthenticateResult.Success(ticket);
        }
        catch (Exception ex)
        {
            Logger.LogError(ex, "GitHub bearer authentication failed.");
            return AuthenticateResult.Fail("GitHub authentication failed.");
        }
    }

    private async Task<GitHubUserResponse?> ValidateGitHubTokenAsync(string accessToken, CancellationToken cancellationToken)
    {
        var client = _httpClientFactory.CreateClient("GitHub");
        using var request = new HttpRequestMessage(HttpMethod.Get, "user");
        request.Headers.Authorization = new AuthenticationHeaderValue("Bearer", accessToken);
        request.Headers.Accept.Clear();
        request.Headers.Accept.Add(new MediaTypeWithQualityHeaderValue("application/vnd.github+json"));

        var response = await client.SendAsync(request, cancellationToken);
        if (!response.IsSuccessStatusCode)
        {
            return null;
        }

        var requiredScopes = _githubAppSettings.RequiredAccessTokenScopes?.Split(' ', StringSplitOptions.RemoveEmptyEntries | StringSplitOptions.TrimEntries);
        if (requiredScopes is not null && requiredScopes.Any() && !HasRequiredScopes(response, requiredScopes))
        {
            Logger.LogWarning("GitHub token missing required scopes: {RequiredScopes}", _githubAppSettings.RequiredAccessTokenScopes);
            return null;
        }

        return await response.Content.ReadFromJsonAsync<GitHubUserResponse>(new JsonSerializerOptions
        {
            PropertyNameCaseInsensitive = true
        }, cancellationToken);
    }

    private static bool HasRequiredScopes(HttpResponseMessage response, IEnumerable<string> requiredScopes)
    {
        if (!response.Headers.TryGetValues("X-OAuth-Scopes", out var scopeHeaders))
        {
            return false;
        }

        var grantedScopes = scopeHeaders
            .SelectMany(value => value.Split(',', StringSplitOptions.RemoveEmptyEntries))
            .Select(scope => scope.Trim().ToLowerInvariant())
            .Where(scope => !string.IsNullOrWhiteSpace(scope))
            .ToHashSet(StringComparer.OrdinalIgnoreCase);

        return requiredScopes.All(required => grantedScopes.Contains(required.Trim().ToLowerInvariant()));
    }

    private async Task<User> ResolveQuickSpacesAccountAsync(GitHubUserResponse githubUser, CancellationToken cancellationToken)
    {
        var username = githubUser.Login ?? githubUser.Name ?? $"github-user-{githubUser.Id}";
        var user = await _dbContext.Users.FirstOrDefaultAsync(u => u.GitHubUserId == githubUser.Id, cancellationToken);
        if (user == null)
        {
            user = new User
            {
                GitHubUserId = githubUser.Id,
                GitHubUsername = username,
                GitHubToken = string.Empty,
                TokenExpiresAt = null,
                CreatedAt = DateTime.UtcNow,
                UpdatedAt = DateTime.UtcNow
            };
            _dbContext.Users.Add(user);
            await _dbContext.SaveChangesAsync(cancellationToken);
            return user;
        }

        if (!string.Equals(user.GitHubUsername, username, StringComparison.OrdinalIgnoreCase))
        {
            user.GitHubUsername = username;
            user.UpdatedAt = DateTime.UtcNow;
            _dbContext.Users.Update(user);
            await _dbContext.SaveChangesAsync(cancellationToken);
        }

        return user;
    }

    private sealed class GitHubUserResponse
    {
        public long Id { get; set; }
        public string? Login { get; set; }
        public string? Name { get; set; }
    }
}
