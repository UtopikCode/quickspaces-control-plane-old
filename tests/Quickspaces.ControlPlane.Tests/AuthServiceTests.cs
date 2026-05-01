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
    public void GetProviderAuthUrl_ReturnsOAuthAuthorizeUrl_WhenOAuthConfigured()
    {
        var oauthSettings = new OAuthSettings
        {
            ClientId = "my-github-app-client-id",
            ClientSecret = "my-github-app-client-secret",
            OAuthScope = "read:user"
        };

        using var dbContext = CreateDbContext();
        var httpClientFactory = CreateHttpClientFactory(new DelegatingHandlerStub());
        var service = CreateAuthService(dbContext, httpClientFactory, oauthSettings: oauthSettings);

        var authUrl = service.GetProviderAuthUrl("test-state", "https://api.example.com/api/v1/auth/oauth/callback", null, null, "read:user");

        authUrl.Should().StartWith("https://github.com/login/oauth/authorize?");
        authUrl.Should().Contain("client_id=my-github-app-client-id");
        authUrl.Should().Contain("redirect_uri=https%3A%2F%2Fapi.example.com%2Fapi%2Fv1%2Fauth%2Foauth%2Fcallback");
        authUrl.Should().Contain("state=test-state");
        authUrl.Should().Contain("scope=read%3Auser");
    }

    [Fact]
    public async Task ExchangeAuthorizationCodeAsync_ReturnsSessionToken_WhenOAuthConfigured()
    {
        var oauthSettings = new OAuthSettings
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
        var service = CreateAuthService(dbContext, httpClientFactory, oauthSettings: oauthSettings);

        var result = await service.ExchangeAuthorizationCodeAsync("test-code", "https://api.example.com/api/v1/auth/oauth/callback");

        result.Provider.Should().Be("oauth");
        result.ProviderUserId.Should().Be("12345");
        result.Username.Should().Be("testuser");
        result.Token.Should().NotBeNullOrWhiteSpace();
    }

    [Fact]
    public async Task ExchangeAccessTokenAsync_ReturnsSessionToken_WhenTokenHasRequiredScopes()
    {
        var oauthSettings = new OAuthSettings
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
        var service = CreateAuthService(dbContext, httpClientFactory, oauthSettings: oauthSettings);

        var result = await service.ExchangeAccessTokenAsync("valid-token");

        result.Provider.Should().Be("oauth");
        result.ProviderUserId.Should().Be("12345");
        result.Username.Should().Be("testuser");
        result.Token.Should().NotBeNullOrWhiteSpace();
    }

    [Fact]
    public void GetProviderAuthUrl_Throws_WhenOAuthNotConfigured()
    {
        using var dbContext = CreateDbContext();
        var httpClientFactory = CreateHttpClientFactory(new DelegatingHandlerStub());
        var service = CreateAuthService(dbContext, httpClientFactory);

        Action action = () => service.GetProviderAuthUrl("test-state", "https://api.example.com/api/v1/auth/oauth/callback", null, null, null);

        action.Should().Throw<InvalidOperationException>()
            .WithMessage("OAuth client credentials are not configured. Set Authentication:OAuth:ClientId and Authentication:OAuth:ClientSecret.");
    }

    [Fact]
    public async Task ExchangeAuthorizationCodeAsync_Throws_WhenCodeIsMissing()
    {
        var oauthSettings = new OAuthSettings
        {
            ClientId = "my-github-app-client-id",
            ClientSecret = "my-github-app-client-secret"
        };

        using var dbContext = CreateDbContext();
        var httpClientFactory = CreateHttpClientFactory(new DelegatingHandlerStub());
        var service = CreateAuthService(dbContext, httpClientFactory, oauthSettings: oauthSettings);

        Func<Task> action = async () => await service.ExchangeAuthorizationCodeAsync(string.Empty, "https://api.example.com/api/v1/auth/oauth/callback");

        await action.Should().ThrowAsync<ArgumentException>()
            .WithMessage("Authorization code is required.*");
    }

    [Fact]
    public async Task ExchangeAccessTokenAsync_Throws_WhenRequiredScopesMissing()
    {
        var oauthSettings = new OAuthSettings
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
                response.Headers.Add("X-OAuth-Scopes", "read:user");
                return Task.FromResult(response);
            }

            return Task.FromResult(new HttpResponseMessage(HttpStatusCode.NotFound));
        });

        using var dbContext = CreateDbContext();
        var httpClientFactory = CreateHttpClientFactory(handler);
        var service = CreateAuthService(dbContext, httpClientFactory, oauthSettings: oauthSettings);

        Func<Task> action = async () => await service.ExchangeAccessTokenAsync("valid-token");

        await action.Should().ThrowAsync<InvalidOperationException>()
            .WithMessage("Access token is missing required scopes.");
    }

    private static AuthService CreateAuthService(
        ControlPlaneDbContext dbContext,
        IHttpClientFactory httpClientFactory,
        OAuthSettings? oauthSettings = null,
        JwtSettings? jwtSettings = null)
    {
        var oauthSettingsMock = Options.Create(oauthSettings ?? new OAuthSettings());
        var jwtMock = Options.Create(jwtSettings ?? new JwtSettings
        {
            SigningKey = "default-test-signing-key-1234567890"
        });

        return new AuthService(
            NullLogger<AuthService>.Instance,
            dbContext,
            httpClientFactory,
            oauthSettingsMock,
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
