using System.Net;
using System.Net.Http.Headers;
using System.Threading.Tasks;
using FluentAssertions;
using Microsoft.AspNetCore.Hosting;
using Microsoft.AspNetCore.Mvc.Testing;
using Microsoft.Extensions.Configuration;
using Xunit;
using Testcontainers.PostgreSql;

namespace Quickspaces.ControlPlane.Integration.Tests;

public class AuthApiIntegrationTests : IAsyncLifetime
{
    private readonly PostgreSqlContainer _postgresContainer;
    private WebApplicationFactory<Program>? _factory;
    private HttpClient? _client;

    public AuthApiIntegrationTests()
    {
        _postgresContainer = new PostgreSqlBuilder("postgres:16-alpine")
            .WithDatabase("quickspaces_test")
            .WithUsername("postgres")
            .WithPassword("postgres")
            .Build();
    }

    public async Task InitializeAsync()
    {
        await _postgresContainer.StartAsync();

        _factory = new CustomWebApplicationFactory(_postgresContainer.GetConnectionString());
        _client = _factory.CreateClient();
    }

    public async Task DisposeAsync()
    {
        _client?.Dispose();
        _factory?.Dispose();
        await _postgresContainer.DisposeAsync();
    }

    [Fact]
    public async Task GetOAuthLogin_ReturnsRedirectToGitHub()
    {
        var response = await _client!.GetAsync("/api/v1/auth/oauth/login?redirect_uri=vscode://utopikcode.quickspaces/callback&state=external-state");

        response.StatusCode.Should().Be(HttpStatusCode.Redirect);
        response.Headers.Location.Should().NotBeNull();
        response.Headers.Location!.AbsoluteUri.Should().Contain("https://github.com/login/oauth/authorize");
        response.Headers.Location!.AbsoluteUri.Should().Contain("client_id=test-github-client-id");
    }

    [Fact]
    public async Task PostOAuthToken_InvalidCode_ReturnsBadRequest()
    {
        var formData = new Dictionary<string, string>
        {
            ["grant_type"] = "authorization_code",
            ["code"] = "invalid-code"
        };

        var request = new HttpRequestMessage(HttpMethod.Post, "/api/v1/auth/oauth/token")
        {
            Content = new FormUrlEncodedContent(formData)
        };

        request.Headers.Accept.Add(new MediaTypeWithQualityHeaderValue("application/json"));
        var response = await _client!.SendAsync(request);

        response.StatusCode.Should().Be(HttpStatusCode.BadRequest);
        var payload = await response.Content.ReadAsStringAsync();
        payload.Should().Contain("invalid_code");
    }

    private sealed class CustomWebApplicationFactory : WebApplicationFactory<Program>
    {
        private readonly string _connectionString;

        public CustomWebApplicationFactory(string connectionString)
        {
            _connectionString = connectionString;
        }

        protected override void ConfigureWebHost(IWebHostBuilder builder)
        {
            builder.ConfigureAppConfiguration((context, configBuilder) =>
            {
                var inMemorySettings = new Dictionary<string, string?>
                {
                    ["ConnectionStrings:DefaultConnection"] = _connectionString,
                    ["Authentication:Jwt:SigningKey"] = "test-signing-key-1234567890",
                    ["Authentication:Jwt:Issuer"] = "test-issuer",
                    ["Authentication:Jwt:Audience"] = "test-audience",
                    ["Authentication:OAuth:ClientId"] = "test-github-client-id",
                    ["Authentication:OAuth:ClientSecret"] = "test-github-client-secret",
                    ["Authentication:OAuth:OAuthScope"] = "read:user",
                    ["Execution:RunnerApi:BaseUrl"] = "http://localhost",
                    ["Execution:RunnerApi:ServiceToken"] = "runner-test-token"
                };

                configBuilder.AddInMemoryCollection(inMemorySettings);
            });
        }
    }
}
