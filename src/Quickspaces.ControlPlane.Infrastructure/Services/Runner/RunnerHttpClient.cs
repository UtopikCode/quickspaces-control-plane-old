using System;
using System.IO;
using System.Net;
using System.Net.Http;
using System.Net.Http.Headers;
using System.Net.Http.Json;
using System.Text.Json;
using System.Threading;
using System.Threading.Tasks;
using Microsoft.Extensions.Logging;
using Microsoft.Kiota.Abstractions;
using Microsoft.Kiota.Http.HttpClientLibrary;
using Microsoft.Kiota.Serialization.Json;
using QuickSpaces.Runner.Api.Client;
using QuickSpaces.Runner.Api.Client.Api.V1.Workspaces.Item.Start;
using QuickSpaces.Runner.Api.Client.Api.V1.Workspaces.Item.Stop;
using QuickSpaces.Runner.Api.Client.Models;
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
    private readonly QuickSpacesRunnerClient _runnerClient;

    /// <summary>
    /// Initializes a new instance of the <see cref="RunnerHttpClient"/> class.
    /// </summary>
    /// <param name="httpClient">The HTTP client used to call the runner service.</param>
    /// <param name="authenticationProvider">The provider that supplies runner authentication credentials.</param>
    /// <param name="logger">The logger used for diagnostics.</param>
    public RunnerHttpClient(HttpClient httpClient, IRunnerAuthenticationProvider authenticationProvider, ILogger<RunnerHttpClient> logger)
    {
        _httpClient = httpClient ?? throw new ArgumentNullException(nameof(httpClient));
        _authenticationProvider = authenticationProvider ?? throw new ArgumentNullException(nameof(authenticationProvider));
        _logger = logger ?? throw new ArgumentNullException(nameof(logger));

        var requestAdapter = new HttpClientRequestAdapter(
            new RunnerApiAuthenticationProvider(authenticationProvider),
            new JsonParseNodeFactory(),
            new JsonSerializationWriterFactory(),
            httpClient,
            new ObservabilityOptions());

        _runnerClient = new QuickSpacesRunnerClient(requestAdapter);
    }

    /// <summary>
    /// Sends a start request for a workspace to the runner API.
    /// </summary>
    /// <param name="runnerId">The runner identifier.</param>
    /// <param name="request">The workspace action request.</param>
    /// <param name="cancellationToken">A cancellation token.</param>
    /// <returns>The runner workspace response.</returns>
    public async Task<RunnerWorkspaceResponse> StartWorkspaceAsync(string runnerId, RunnerWorkspaceActionRequest request, CancellationToken cancellationToken = default)
    {
        return await SendLifecycleRequestAsync(
            request.WorkspaceId,
            request,
            workspaceId => _runnerClient.Api.V1.Workspaces[workspaceId].Start,
            cancellationToken);
    }

    /// <summary>
    /// Sends a stop request for a workspace to the runner API.
    /// </summary>
    /// <param name="runnerId">The runner identifier.</param>
    /// <param name="request">The workspace action request.</param>
    /// <param name="cancellationToken">A cancellation token.</param>
    /// <returns>The runner workspace response.</returns>
    public async Task<RunnerWorkspaceResponse> StopWorkspaceAsync(string runnerId, RunnerWorkspaceActionRequest request, CancellationToken cancellationToken = default)
    {
        return await SendLifecycleRequestAsync(
            request.WorkspaceId,
            request,
            workspaceId => _runnerClient.Api.V1.Workspaces[workspaceId].Stop,
            cancellationToken);
    }

    /// <summary>
    /// Gets the current workspace status from the runner API.
    /// </summary>
    /// <param name="runnerId">The runner identifier.</param>
    /// <param name="workspaceId">The workspace identifier.</param>
    /// <param name="cancellationToken">A cancellation token.</param>
    /// <returns>The runner workspace response.</returns>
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

    private async Task<RunnerWorkspaceResponse> SendLifecycleRequestAsync(
        string workspaceId,
        RunnerWorkspaceActionRequest request,
        Func<string, object> actionBuilderFactory,
        CancellationToken cancellationToken)
    {
        var requestPayload = BuildLifecycleRequest(request);
        Stream? responseStream = null;

        try
        {
            var actionBuilder = actionBuilderFactory(workspaceId);
            switch (actionBuilder)
            {
                case StartRequestBuilder startBuilder:
                    responseStream = await startBuilder.PostAsync(requestPayload, null, cancellationToken);
                    break;
                case StopRequestBuilder stopBuilder:
                    responseStream = await stopBuilder.PostAsync(requestPayload, null, cancellationToken);
                    break;
                default:
                    throw new InvalidOperationException("Unsupported runner action builder.");
            }

            return await ParseResponseStreamAsync(responseStream, cancellationToken);
        }
        catch (Microsoft.Kiota.Abstractions.ApiException ex) when (ex.ResponseStatusCode == 401 || ex.ResponseStatusCode == 403)
        {
            _logger.LogError(ex, "Runner service authentication failed with status {StatusCode}: {Message}", ex.ResponseStatusCode, ex.Message);
            throw new RunnerAuthenticationException(ex.Message);
        }
        catch (Microsoft.Kiota.Abstractions.ApiException ex)
        {
            _logger.LogWarning(ex, "Runner lifecycle request failed with status {StatusCode}", ex.ResponseStatusCode);
            return new RunnerWorkspaceResponse
            {
                Status = "error",
                Message = ex.Message,
                Error = new RunnerWorkspaceError
                {
                    Code = "runner_api_error",
                    Message = ex.Message
                }
            };
        }
        catch (TaskCanceledException ex) when (!cancellationToken.IsCancellationRequested)
        {
            _logger.LogWarning(ex, "Runner lifecycle request timed out for workspace {WorkspaceId}", workspaceId);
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
            _logger.LogWarning(ex, "Runner lifecycle request failed for workspace {WorkspaceId}", workspaceId);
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

    private static LifecycleRequest BuildLifecycleRequest(RunnerWorkspaceActionRequest request)
    {
        var lifecycleRequest = new LifecycleRequest
        {
            AdapterSettings = new LifecycleRequest_adapterSettings
            {
                AdditionalData = request.RuntimeConfig is not null
                    ? new Dictionary<string, object>(request.RuntimeConfig)
                    : new Dictionary<string, object>()
            },
            ExecutionProfile = null,
            Parameters = new LifecycleRequest_parameters
            {
                AdditionalData = new Dictionary<string, object>()
            }
        };

        if (!string.IsNullOrWhiteSpace(request.AdapterType))
        {
            lifecycleRequest.AdapterSettings.AdditionalData["adapterType"] = request.AdapterType;
        }

        if (request.Labels is not null)
        {
            lifecycleRequest.AdapterSettings.AdditionalData["labels"] = request.Labels;
        }

        if (request.ExecutionProfile is not null)
        {
            lifecycleRequest.Parameters.AdditionalData["executionProfile"] = request.ExecutionProfile;
        }

        return lifecycleRequest;
    }

    private async Task<RunnerWorkspaceResponse> ParseResponseStreamAsync(Stream? responseStream, CancellationToken cancellationToken)
    {
        if (responseStream is null || responseStream == Stream.Null)
        {
            return new RunnerWorkspaceResponse
            {
                Status = "error",
                Message = "Runner API returned an empty response.",
                Error = new RunnerWorkspaceError
                {
                    Code = "runner_api_error",
                    Message = "Runner API returned an empty response."
                }
            };
        }

        try
        {
            var payload = await JsonSerializer.DeserializeAsync<RunnerWorkspaceResponse>(responseStream, new JsonSerializerOptions
            {
                PropertyNameCaseInsensitive = true
            }, cancellationToken);

            return payload ?? new RunnerWorkspaceResponse
            {
                Status = "error",
                Message = "Runner API returned an unrecognized response format.",
                Error = new RunnerWorkspaceError
                {
                    Code = "runner_api_error",
                    Message = "Runner API returned an unrecognized response format."
                }
            };
        }
        catch (Exception ex)
        {
            _logger.LogWarning(ex, "Failed to parse runner lifecycle response stream.");
            return new RunnerWorkspaceResponse
            {
                Status = "error",
                Message = "Failed to parse runner lifecycle response.",
                Error = new RunnerWorkspaceError
                {
                    Code = "runner_response_parse_error",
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
