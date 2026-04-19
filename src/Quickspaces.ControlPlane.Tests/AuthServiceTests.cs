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
    private readonly string _testPrivateKey = @"-----BEGIN PRIVATE KEY-----
MIIEvgIBADANBgkqhkiG9w0BAQEFAASCBKgwggSkAgEAAoIBAQDMn0RHI11ulav7
Q0imV8Cmh24fCaok0SPRcPyqzAbCwz0/G1CQtPooJexRPDtzpW3rQzgXvprUhjnM
BP7Nn6aEVVEqHtVsQquKTthB/kmd9cJCfnmqpFpemgoIoS6ER3gzI3fzfiuB54UI
ucq2NMhlGNo1u0a50IKSeK9aSpz6svxdirFvdSoyMPv5xWMb715wb8MNGnksV/HK
wcyCYPO3+dNzqe4evK1LRipWgkW5zskoOw0B0pPIF7XB+E4H6FvqNdgsaX7x9SeK
a1etCaasd10KEuzr+7s3jCqYK4t3T653gjvdkkDZflz394J2GbPIB0BH3eWoqwc2
citvh2/JAgMBAAECggEABf7XqQ7x9qLHjH/q8cbJ9ActVJb7p4MCPemF2bpLK2s9
kOsLuAW5e7Iqw7GUW13aQ+WvD9ELp9T7/gyaa6t1HVUDoQyQu9CTRqTrRLm+7fQs
ujaK+ZNBu5pfV2PjoUgXz0XHhriobTC7rucEt8SBp6asBB2F471migSjvK1JfrXw
3TZK6/mF8CyeqywNDWl7cEIjGPY46rf3io2eU1kFJAJaNczkdVmZJ28ek7vRDDN3
ljy1aWzv7o+1Tg9E6YSaKeXuU6g998Y780llvM9JqWCPVLWczgbK7oquYgn5w8qc
4QBN7qjMWGhKU1eUa/QZW4mIcxSJewUqa/rTWLos4QKBgQD/efI+uALE3oMxOZXC
tvc6r3CO/9J2Sia/LdX3mNzEo+2bcd/AhjkHEDB7Ki9s+zvEIGPijqvys9XQYYrp
WJdDTxDAvNB5vLxfwf/dlGhEGidQOxMXEVg7ffuOnQ/U4924sGc18DXlA2pmAZWO
HFWIXkZti0AoxoSk6o8NGjjmEQKBgQDNCqLcu9qG9nu4Lk8gN03Qqn1fbtv5jy9l
iXgYpCVdTT2/74MFAIbIH0B6KpJEfqW2UEqqDHN4t8i6x6MoHwAVGz+5iVGL2tcH
o3Hn/NSmG3+mQLEtUvoGy8fg+dPINGg9Fiu613/jBkl1wvf3aZhEZES9uXOinM5e
rXEF7erWOQKBgQDHOK9BXXk7UFF592/jsY5Fgz4BJVlXySdB+lpahCfUaAkIKNrV
ZVXfPi6wPQtSru/CV4fMynkoADkCEK6knOMIKAXmZtcjt5wmCECg5/QO914k4IxY
drwZWHrskWohF7h1J4q0sycz+V/lP+MCOPIyL2I4Vlin83bIq+j1zLcGIQKBgHLJ
Xo12OQtPV8mvWyqs60pC97cCZ/GZAC62u94HnsdR45zc6BtXxRypqj36MTJZOEoN
Pw9dsxNEyAIQmz1txW0LeSxUPKuv0qt7C9yUxTNMt7SKCOZXypMdaAOBuNcex7BT
Bh4uYHDm5x8fDBSdL9oxy+3usVa6tCl6rYhlPg+5AoGBAN957IpbvF9XAj1Vc9FR
T6AP1ziOfxncxXN/yI2dkS4kP/dJUkRPfc4HreqoCRZjPkTvV1WVbv9YpIm5D/id
csYVIpfZu4SF3sMa2Kp/JYJDx1JDbmO5pL5y3oiwIKCHOJlJYd460OQiXCgFsxtZ
vBtxIEWrKweOPxMH10iTelZT
-----END PRIVATE KEY-----";

    [Fact]
    public void GetProviderAuthUrl_ReturnsGitHubAppInstallUrl_WhenConfigured()
    {
        var githubAppSettings = new GitHubAppSettings
        {
            AppId = "123456",
            PrivateKey = _testPrivateKey,
            Slug = "my-github-app"
        };

        using var dbContext = CreateDbContext();
        var httpClientFactory = CreateHttpClientFactory(new DelegatingHandlerStub());
        var service = CreateAuthService(dbContext, httpClientFactory, githubAppSettings);

        var authUrl = service.GetProviderAuthUrl("github-app", "ignored-state");

        authUrl.Should().Be("https://github.com/apps/my-github-app/installations/new?setup_action=install&state=ignored-state");
    }

    [Fact]
    public void GetProviderAuthUrl_Throws_WhenGitHubAppSlugIsPlaceholder()
    {
        var githubAppSettings = new GitHubAppSettings
        {
            AppId = "123456",
            PrivateKey = _testPrivateKey,
            Slug = "your-github-app-slug"
        };

        using var dbContext = CreateDbContext();
        var httpClientFactory = CreateHttpClientFactory(new DelegatingHandlerStub());
        var service = CreateAuthService(dbContext, httpClientFactory, githubAppSettings);

        service.Invoking(s => s.GetProviderAuthUrl("github-app", "ignored-state"))
            .Should().Throw<InvalidOperationException>()
            .WithMessage("GitHub App slug is not configured. Set Authentication:GitHubApp:Slug to your actual GitHub App slug.");
    }

    [Fact]
    public void GetProviderAuthUrl_ReturnsGitHubOAuthAuthorizeUrl_WhenConfigured()
    {
        var githubOAuthSettings = new GitHubOAuthSettings
        {
            ClientId = "my-client-id",
            ClientSecret = "my-client-secret",
            Scope = "repo user"
        };

        using var dbContext = CreateDbContext();
        var httpClientFactory = CreateHttpClientFactory(new DelegatingHandlerStub());
        var service = CreateAuthService(dbContext, httpClientFactory, githubOAuthSettings: githubOAuthSettings);

        var authUrl = service.GetProviderAuthUrl("github", "test-state", "https://api.example.com/api/v1/auth/github/callback", null, null, "repo");

        authUrl.Should().StartWith("https://github.com/login/oauth/authorize?");
        authUrl.Should().Contain("client_id=my-client-id");
        authUrl.Should().Contain("redirect_uri=https%3A%2F%2Fapi.example.com%2Fapi%2Fv1%2Fauth%2Fgithub%2Fcallback");
        authUrl.Should().Contain("state=test-state");
        authUrl.Should().Contain("scope=repo");
    }

    [Fact]
    public async Task ExchangeGitHubAppInstallationAsync_ReturnsSessionToken_WhenInstallationTokenRetrieved()
    {
        var githubAppSettings = new GitHubAppSettings
        {
            AppId = "123456",
            PrivateKey = _testPrivateKey,
            Slug = "my-github-app"
        };

        var responseBody = new
        {
            token = "installation-token",
            expires_at = "2099-01-01T00:00:00Z"
        };

        var handler = new DelegatingHandlerStub(request =>
        {
            if (request.Method == HttpMethod.Post && request.RequestUri?.PathAndQuery == "/app/installations/123/access_tokens")
            {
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
        var service = CreateAuthService(dbContext, httpClientFactory, githubAppSettings);

        var result = await service.ExchangeGitHubAppInstallationAsync("123", CancellationToken.None);

        result.Provider.Should().Be("github-app");
        result.ProviderUserId.Should().Be("123");
        result.Username.Should().Contain("my-github-app");
        result.Token.Should().NotBeNullOrWhiteSpace();
    }

    private static AuthService CreateAuthService(
        ControlPlaneDbContext dbContext,
        IHttpClientFactory httpClientFactory,
        GitHubAppSettings? githubAppSettings = null,
        GitHubOAuthSettings? githubOAuthSettings = null,
        JwtSettings? jwtSettings = null)
    {
        var githubAppMock = Options.Create(githubAppSettings ?? new GitHubAppSettings());
        var githubOAuthMock = Options.Create(githubOAuthSettings ?? new GitHubOAuthSettings());
        var jwtMock = Options.Create(jwtSettings ?? new JwtSettings
        {
            SigningKey = "default-test-signing-key-1234567890"
        });

        return new AuthService(
            NullLogger<AuthService>.Instance,
            dbContext,
            httpClientFactory,
            githubAppMock,
            githubOAuthMock,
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
