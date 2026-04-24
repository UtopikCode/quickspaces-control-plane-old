using System.Net;
using System.Net.Http.Headers;
using System.Net.Http.Json;
using System.Text.Json;
using Microsoft.Extensions.Logging;
using Quickspaces.ControlPlane.Core.Dtos.Runner;
using Quickspaces.ControlPlane.Core.Services.Runner;

namespace Quickspaces.ControlPlane.Infrastructure.Services.Runner;

/// <summary>
/// HTTP client implementation for the external runner API.
/// </summary>
public class RunnerHttpClient : IRunnerClient
{
    private readonly HttpClient _httpClient;
    private readonly ILogger<RunnerHttpClient> _logger;
    private readonly IRunnerAuthenticationProvider _authenticationProvider;

    public RunnerHttpClient(HttpClient httpClient, IRunnerAuthenticationProvider authenticationProvider, ILogger<RunnerHttpClient> logger)
    {
        _httpClient = httpClient ?? throw new ArgumentNullException(nameof(httpClient));
        _authenticationProvider = authenticationProvider ?? throw new ArgumentNullException(nameof(authenticationProvider));
        _logger = logger ?? throw new ArgumentNullException(nameof(logger));
    }

    public async Task<RunnerWorkspaceResponse> StartWorkspaceAsync(string runnerId, RunnerWorkspaceActionRequest request, CancellationToken cancellationToken = default)
    {
        return await SendActionAsync(HttpMethod.Post, $"api/v1/runners/{Uri.EscapeDataString(runnerId)}/workspaces/{Uri.EscapeDataString(request.WorkspaceId)}/start", request, cancellationToken);
    }

    public async Task<RunnerWorkspaceResponse> StopWorkspaceAsync(string runnerId, RunnerWorkspaceActionRequest request, CancellationToken cancellationToken = default)
    {
        return await SendActionAsync(HttpMethod.Post, $"api/v1/runners/{Uri.EscapeDataString(runnerId)}/workspaces/{Uri.EscapeDataString(request.WorkspaceId)}/stop", request, cancellationToken);
    }

    public async Task<RunnerWorkspaceResponse> GetWorkspaceStatusAsync(string runnerId, string workspaceId, CancellationToken cancellationToken = default)
    {
        try
        {
            var httpRequest = new HttpRequestMessage(HttpMethod.Get, $"api/v1/runners/{Uri.EscapeDataString(runnerId)}/workspaces/{Uri.EscapeDataString(workspaceId)}/status");
            httpRequest.Headers.Authorization = new AuthenticationHeaderValue(_authenticationProvider.Scheme, _authenticationProvider.Token);
            var response = await _httpClient.SendAsync(httpRequest, cancellationToken);
            return await ParseResponseAsync(response, cancellationToken);
        }
        catch (TaskCanceledException ex) when (!cancellationToken.IsCancellationRequested)
        {
            _logger.LogWarning(ex, "Runner status request timed out for runner {RunnerId} workspace {WorkspaceId}", runnerId, workspaceId);
            return new RunnerWorkspaceResponse
            {
                Status = "error",
                Message = "Runner status request timed out.",
                Error = new RunnerWorkspaceError
                {
                    Code = "runner_request_timeout",
                    Message = "The runner API request exceeded the configured timeout."
                }
            };
        }
        catch (HttpRequestException ex)
        {
            _logger.LogWarning(ex, "Runner status request failed for runner {RunnerId} workspace {WorkspaceId}", runnerId, workspaceId);
            return new RunnerWorkspaceResponse
            {
                Status = "error",
                Message = "Failed to contact runner status endpoint.",
                Error = new RunnerWorkspaceError
                {
                    Code = "runner_request_failed",
                    Message = ex.Message
                }
            };
        }
    }

    private async Task<RunnerWorkspaceResponse> SendActionAsync(HttpMethod method, string uri, RunnerWorkspaceActionRequest request, CancellationToken cancellationToken)
    {
        var httpRequest = new HttpRequestMessage(method, uri)
        {
            Content = JsonContent.Create(request)
        };

        httpRequest.Headers.Authorization = new AuthenticationHeaderValue(_authenticationProvider.Scheme, _authenticationProvider.Token);

        try
        {
            var response = await _httpClient.SendAsync(httpRequest, cancellationToken);
            return await ParseResponseAsync(response, cancellationToken);
        }
        catch (TaskCanceledException ex) when (!cancellationToken.IsCancellationRequested)
        {
            _logger.LogWarning(ex, "Runner lifecycle request timed out for {Uri}", uri);
            return new RunnerWorkspaceResponse
            {
                Status = "error",
                Message = "Runner lifecycle request timed out.",
                Error = new RunnerWorkspaceError
                {
                    Code = "runner_request_timeout",
                    Message = "The runner API request exceeded the configured timeout."
                }
            };
        }
        catch (HttpRequestException ex)
        {
            _logger.LogWarning(ex, "Runner lifecycle request failed for {Uri}", uri);
            return new RunnerWorkspaceResponse
            {
                Status = "error",
                Message = "Failed to contact runner lifecycle endpoint.",
                Error = new RunnerWorkspaceError
                {
                    Code = "runner_request_failed",
                    Message = ex.Message
                }
            };
        }
    }

    private async Task<RunnerWorkspaceResponse> ParseResponseAsync(HttpResponseMessage response, CancellationToken cancellationToken)
    {
        RunnerWorkspaceResponse? payload = null;

        try
        {
            payload = await response.Content.ReadFromJsonAsync<RunnerWorkspaceResponse>(new JsonSerializerOptions
            {
                PropertyNameCaseInsensitive = true
            }, cancellationToken);
        }
        catch (Exception ex)
        {
            _logger.LogWarning(ex, "Failed to parse runner response body with status {StatusCode}", response.StatusCode);
        }

        if (response.StatusCode == HttpStatusCode.Unauthorized || response.StatusCode == HttpStatusCode.Forbidden)
        {
            var authMessage = payload?.Error?.Message ?? payload?.Message ?? "Runner API rejected service authentication.";
            _logger.LogError("Runner service authentication failed with status {StatusCode}: {Message}", response.StatusCode, authMessage);
            throw new RunnerAuthenticationException(authMessage);
        }

        if (response.IsSuccessStatusCode && payload is not null)
        {
            return payload;
        }

        var errorMessage = payload?.Error?.Message ?? payload?.Message ?? $"Runner API returned {(int)response.StatusCode} {response.ReasonPhrase}.";
        var errorCode = payload?.Error?.Code ?? "runner_api_error";

        return new RunnerWorkspaceResponse
        {
            Status = "error",
            Message = errorMessage,
            Error = new RunnerWorkspaceError
            {
                Code = errorCode,
                Message = errorMessage
            }
        };
    }
}
