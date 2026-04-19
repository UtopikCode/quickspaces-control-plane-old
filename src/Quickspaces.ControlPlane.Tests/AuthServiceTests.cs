using System.Net;
using System.Net.Http;
using System.Net.Http.Headers;
using System.Net.Http.Json;
using System.Threading;
using FluentAssertions;
using Microsoft.EntityFrameworkCore;
using Microsoft.Extensions.Logging.Abstractions;
using Microsoft.Extensions.Options;
using Moq;
using Quickspaces.ControlPlane.Core.Configuration;
using Quickspaces.ControlPlane.Core.Dtos.Auth;
using Quickspaces.ControlPlane.Core.Services.Auth;
using Quickspaces.ControlPlane.Infrastructure.Data;
using Quickspaces.ControlPlane.Infrastructure.Services.Auth;
using Xunit;

namespace Quickspaces.ControlPlane.Tests;

public class AuthServiceTests
{


    [Fact]
    public void GetProviderAuthUrl_ReturnsGitHubAppOAuthAuthorizeUrl_WhenGitHubAppOAuthConfigured()
    {
        var githubAppSettings = new GitHubAppSettings
        {
            ClientId = "my-github-app-client-id",
            ClientSecret = "my-github-app-client-secret",
            OAuthScope = "read:user"
        };

        using var dbContext = CreateDbContext();
        var httpClientFactory = CreateHttpClientFactory(new DelegatingHandlerStub());
        var service = CreateAuthService(dbContext, httpClientFactory, githubAppSettings: githubAppSettings);

        var authUrl = service.GetProviderAuthUrl("test-state", "https://api.example.com/api/v1/auth/github-app/callback", null, null, "read:user");

        authUrl.Should().StartWith("https://github.com/login/oauth/authorize?");
        authUrl.Should().Contain("client_id=my-github-app-client-id");
        authUrl.Should().Contain("redirect_uri=https%3A%2F%2Fapi.example.com%2Fapi%2Fv1%2Fauth%2Fgithub-app%2Fcallback");
        authUrl.Should().Contain("state=test-state");
        authUrl.Should().Contain("scope=read%3Auser");
    }

    [Fact]
    public async Task ExchangeGitHubAuthorizationCodeAsync_ReturnsSessionToken_WhenGitHubAppOAuthConfigured()
    {
        var githubAppSettings = new GitHubAppSettings
        {
            ClientId = "my-github-app-client-id",
            ClientSecret = "my-github-app-client-secret"
        };

        var handler = new DelegatingHandlerStub(request =>
        {
            if (request.Method == HttpMethod.Post && request.RequestUri?.ToString().StartsWith("https://github.com/login/oauth/access_token") == true)
            {
                var responseBody = new
                {
                    access_token = "user-access-token",
                    token_type = "bearer",
                    scope = "read:user"
                };

                var json = JsonContent.Create(responseBody).ReadAsStringAsync().Result;
                return Task.FromResult(new HttpResponseMessage(HttpStatusCode.OK)
                {
                    Content = new StringContent(json, System.Text.Encoding.UTF8, "application/json")
                });
            }

            if (request.Method == HttpMethod.Get && request.RequestUri?.PathAndQuery == "/user")
            {
                var responseBody = new
                {
                    id = 12345,
                    login = "testuser"
                };

                var json = JsonContent.Create(responseBody).ReadAsStringAsync().Result;
                return Task.FromResult(new HttpResponseMessage(HttpStatusCode.OK)
                {
                    Content = new StringContent(json, System.Text.Encoding.UTF8, "application/json")
                });
            }

            return Task.FromResult(new HttpResponseMessage(HttpStatusCode.NotFound));
        });

        using var dbContext = CreateDbContext();
        var httpClientFactory = CreateHttpClientFactory(handler);
        var service = CreateAuthService(dbContext, httpClientFactory, githubAppSettings: githubAppSettings);

        var result = await service.ExchangeGitHubAuthorizationCodeAsync("test-code", "https://api.example.com/api/v1/auth/github-app/callback");

        result.Provider.Should().Be("github-app");
        result.ProviderUserId.Should().Be("12345");
        result.Username.Should().Be("testuser");
        result.Token.Should().NotBeNullOrWhiteSpace();
    }

    [Fact]
    public async Task ExchangeGitHubAccessTokenAsync_ReturnsSessionToken_WhenGitHubTokenHasRequiredScopes()
    {
        var githubAppSettings = new GitHubAppSettings
        {
            RequiredAccessTokenScopes = "repo"
        };

        var handler = new DelegatingHandlerStub(request =>
        {
            if (request.Method == HttpMethod.Get && request.RequestUri?.PathAndQuery == "/user")
            {
                var responseBody = new
                {
                    id = 12345,
                    login = "testuser"
                };

                var json = JsonContent.Create(responseBody).ReadAsStringAsync().Result;
                var response = new HttpResponseMessage(HttpStatusCode.OK)
                {
                    Content = new StringContent(json, System.Text.Encoding.UTF8, "application/json")
                };
                response.Headers.Add("X-OAuth-Scopes", "repo, read:user");
                return Task.FromResult(response);
            }

            return Task.FromResult(new HttpResponseMessage(HttpStatusCode.NotFound));
        });

        using var dbContext = CreateDbContext();
        var httpClientFactory = CreateHttpClientFactory(handler);
        var service = CreateAuthService(dbContext, httpClientFactory, githubAppSettings: githubAppSettings);

        var result = await service.ExchangeGitHubAccessTokenAsync("valid-token");

        result.Provider.Should().Be("github");
        result.ProviderUserId.Should().Be("12345");
        result.Username.Should().Be("testuser");
        result.Token.Should().NotBeNullOrWhiteSpace();
    }


    private static AuthService CreateAuthService(
        ControlPlaneDbContext dbContext,
        IHttpClientFactory httpClientFactory,
        GitHubAppSettings? githubAppSettings = null,
        JwtSettings? jwtSettings = null)
    {
        var githubAppMock = Options.Create(githubAppSettings ?? new GitHubAppSettings());
        var jwtMock = Options.Create(jwtSettings ?? new JwtSettings
        {
            SigningKey = "default-test-signing-key-1234567890"
        });

        return new AuthService(
            NullLogger<AuthService>.Instance,
            dbContext,
            httpClientFactory,
            githubAppMock,
            jwtMock);
    }

    private static ControlPlaneDbContext CreateDbContext()
    {
        var options = new DbContextOptionsBuilder<ControlPlaneDbContext>()
            .UseInMemoryDatabase(databaseName: Guid.NewGuid().ToString())
            .Options;

        return new ControlPlaneDbContext(options);
    }

    private static IHttpClientFactory CreateHttpClientFactory(HttpMessageHandler handler)
    {
        var client = new HttpClient(handler)
        {
            BaseAddress = new Uri("https://api.github.com/")
        };

        var mockFactory = new Mock<IHttpClientFactory>();
        mockFactory.Setup(factory => factory.CreateClient("GitHub")).Returns(client);
        return mockFactory.Object;
    }

    private sealed class DelegatingHandlerStub : DelegatingHandler
    {
        private readonly Func<HttpRequestMessage, Task<HttpResponseMessage>>? _responder;

        public DelegatingHandlerStub(Func<HttpRequestMessage, Task<HttpResponseMessage>>? responder = null)
        {
            _responder = responder;
        }

        protected override Task<HttpResponseMessage> SendAsync(HttpRequestMessage request, CancellationToken cancellationToken)
        {
            if (_responder is not null)
            {
                return _responder(request);
            }

            return Task.FromResult(new HttpResponseMessage(HttpStatusCode.OK));
        }
    }
}
