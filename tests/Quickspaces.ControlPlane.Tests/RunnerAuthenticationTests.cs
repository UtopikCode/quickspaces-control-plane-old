using System;
using System.Net;
using System.Net.Http;
using System.Threading;
using System.Threading.Tasks;
using FluentAssertions;
using Microsoft.Extensions.Logging.Abstractions;
using Microsoft.Extensions.Options;
using Quickspaces.ControlPlane.Core.Configuration;
using Quickspaces.ControlPlane.Core.Services.Runner;
using Quickspaces.ControlPlane.Infrastructure.Models;
using Quickspaces.ControlPlane.Infrastructure.Services.Runner;
using Xunit;

namespace Quickspaces.ControlPlane.Tests;

public class RunnerAuthenticationTests
{
    [Fact]
    public void StaticRunnerAuthenticationProvider_UsesConfiguredTokenAndScheme()
    {
        var runnerSettings = new RunnerApiSettings
        {
            ServiceToken = "my-service-token",
            AuthenticationScheme = "Bearer"
        };

        var provider = new StaticRunnerAuthenticationProvider(Options.Create(runnerSettings));

        provider.Scheme.Should().Be("Bearer");
        provider.Token.Should().Be("my-service-token");
    }

    [Fact]
    public void StaticRunnerAuthenticationProvider_ThrowsWhenServiceTokenIsMissing()
    {
        var runnerSettings = new RunnerApiSettings();

        Action action = () => _ = new StaticRunnerAuthenticationProvider(Options.Create(runnerSettings));

        action.Should().Throw<InvalidOperationException>()
            .WithMessage("Runner API service token is not configured. Set Execution:RunnerApi:ServiceToken.");
    }

    [Fact]
    public async Task RunnerHttpClient_AddsAuthorizationHeader_ToRunnerRequests()
    {
        var receivedAuthHeader = string.Empty;

        var handler = new DelegatingHandlerStub(request =>
        {
            receivedAuthHeader = request.Headers.Authorization?.ToString() ?? string.Empty;
            var response = new HttpResponseMessage(HttpStatusCode.OK)
            {
                Content = new StringContent("{\"status\":\"running\",\"message\":\"ok\"}", System.Text.Encoding.UTF8, "application/json")
            };
            return Task.FromResult(response);
        });

        var httpClient = new HttpClient(handler)
        {
            BaseAddress = new Uri("https://runner.example.com/")
        };

        var authProviderMock = new MockRunnerAuthenticationProvider("Bearer", "runner-service-token");
        var client = new RunnerHttpClient(httpClient, authProviderMock, NullLogger<RunnerHttpClient>.Instance);

        var result = await client.GetWorkspaceStatusAsync("runner-1", "workspace-1");

        result.Status.Should().Be("running");
        receivedAuthHeader.Should().Be("Bearer runner-service-token");
    }

    [Fact]
    public async Task RunnerHttpClient_ThrowsRunnerAuthenticationException_WhenRunnerReturnsUnauthorized()
    {
        var handler = new DelegatingHandlerStub(request =>
        {
            var response = new HttpResponseMessage(HttpStatusCode.Unauthorized)
            {
                Content = new StringContent("{\"error\":{\"message\":\"auth failed\",\"code\":\"unauthorized\"}}", System.Text.Encoding.UTF8, "application/json")
            };
            return Task.FromResult(response);
        });

        var httpClient = new HttpClient(handler)
        {
            BaseAddress = new Uri("https://runner.example.com/")
        };

        var authProviderMock = new MockRunnerAuthenticationProvider("Bearer", "runner-service-token");
        var client = new RunnerHttpClient(httpClient, authProviderMock, NullLogger<RunnerHttpClient>.Instance);

        Func<Task> action = async () => await client.GetWorkspaceStatusAsync("runner-1", "workspace-1");

        await action.Should().ThrowAsync<RunnerAuthenticationException>()
            .WithMessage("Runner API rejected service authentication.");
    }

    [Fact]
    public void UserModel_DoesNotExposeGitHubTokenProperty()
    {
        typeof(User).GetProperty("GitHubToken").Should().BeNull();
        typeof(User).GetProperty("TokenExpiresAt").Should().BeNull();
    }

    private sealed class MockRunnerAuthenticationProvider : IRunnerAuthenticationProvider
    {
        public MockRunnerAuthenticationProvider(string scheme, string token)
        {
            Scheme = scheme;
            Token = token;
        }

        public string Scheme { get; }
        public string Token { get; }
    }

    private sealed class DelegatingHandlerStub : DelegatingHandler
    {
        private readonly Func<HttpRequestMessage, Task<HttpResponseMessage>> _responder;

        public DelegatingHandlerStub(Func<HttpRequestMessage, Task<HttpResponseMessage>> responder)
        {
            _responder = responder;
        }

        protected override Task<HttpResponseMessage> SendAsync(HttpRequestMessage request, CancellationToken cancellationToken)
            => _responder(request);
    }
}
