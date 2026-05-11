using System.Collections.Generic;
using System.Reflection;
using System.Text.Json;
using FluentAssertions;
using Microsoft.Extensions.Logging.Abstractions;
using Quickspaces.ControlPlane.Core.Dtos.Runner;
using Quickspaces.ControlPlane.Core.Dtos.Workspace;
using Quickspaces.ControlPlane.Infrastructure.Services.Runner;
using RunnerModels = Quickspaces.Runner.Api.Client.Generated.Models;
using Xunit;

namespace Quickspaces.ControlPlane.Tests;

public class RunnerHttpClientTests
{
    [Fact]
    public void BuildLifecycleRequest_MapsRunnerWorkspaceActionRequest_ToExternalLifecycleRequest()
    {
        var request = new RunnerWorkspaceActionRequest
        {
            WorkspaceId = "workspace-1",
            DesiredState = "running",
            AdapterType = "test-adapter",
            RuntimeConfig = new Dictionary<string, object>
            {
                ["key"] = "value"
            },
            Labels = new Dictionary<string, string>
            {
                ["env"] = "dev"
            },
            ExecutionProfile = new ExecutionProfile
            {
                Provider = "provider1",
                Backend = "backend1",
                RuntimeConfig = new Dictionary<string, object>
                {
                    ["profileKey"] = "profileValue"
                }
            }
        };

        var method = typeof(RunnerHttpClient).GetMethod("BuildLifecycleRequest", BindingFlags.NonPublic | BindingFlags.Static);
        method.Should().NotBeNull();

        var lifecycleRequest = method!.Invoke(null, new object[] { request });
        lifecycleRequest.Should().NotBeNull();

        var lifecycleType = lifecycleRequest!.GetType();
        var adapterSettingsProperty = lifecycleType.GetProperty("AdapterSettings");
        var parametersProperty = lifecycleType.GetProperty("Parameters");
        var executionProfileProperty = lifecycleType.GetProperty("ExecutionProfile");

        adapterSettingsProperty.Should().NotBeNull();
        parametersProperty.Should().NotBeNull();
        executionProfileProperty.Should().NotBeNull();

        var adapterSettingsObject = adapterSettingsProperty!.GetValue(lifecycleRequest);
        var adapterSettingsAdditionalData = adapterSettingsObject!
            .GetType()
            .GetProperty("AdditionalData")!
            .GetValue(adapterSettingsObject) as IDictionary<string, object>;
        adapterSettingsAdditionalData.Should().NotBeNull();
        adapterSettingsAdditionalData!["adapterType"].Should().Be("test-adapter");
        adapterSettingsAdditionalData!["labels"].Should().BeEquivalentTo(request.Labels);
        adapterSettingsAdditionalData!["key"].Should().Be("value");

        var parametersObject = parametersProperty!.GetValue(lifecycleRequest);
        var parametersAdditionalData = parametersObject!
            .GetType()
            .GetProperty("AdditionalData")!
            .GetValue(parametersObject) as IDictionary<string, object>;
        parametersAdditionalData.Should().NotBeNull();
        parametersAdditionalData!["executionProfile"].Should().NotBeNull();

        var executionProfile = executionProfileProperty!.GetValue(lifecycleRequest);
        executionProfile.Should().BeNull();

        parametersAdditionalData["executionProfile"].Should().BeOfType<ExecutionProfile>();
        var returnedProfile = (ExecutionProfile)parametersAdditionalData["executionProfile"];
        returnedProfile.Provider.Should().Be("provider1");
        returnedProfile.Backend.Should().Be("backend1");
        returnedProfile.RuntimeConfig.Should().ContainKey("profileKey");
        returnedProfile.RuntimeConfig!["profileKey"].Should().Be("profileValue");
    }

    [Fact]
    public void ConvertLifecycleResponse_MapsExternalLifecycleResponse_ToRunnerWorkspaceResponse()
    {
        var lifecycleResponse = new RunnerModels.LifecycleResponse
        {
            Success = true,
            Errors = new List<string>(),
            ActualState = null
        };

        var method = typeof(RunnerHttpClient).GetMethod("ConvertLifecycleResponse", BindingFlags.NonPublic | BindingFlags.Instance);
        method.Should().NotBeNull();

        var instance = new RunnerHttpClient(new HttpClient(), new TestRunnerAuthenticationProvider(), NullLogger<RunnerHttpClient>.Instance);
        var result = method!.Invoke(instance, new object?[] { lifecycleResponse });

        result.Should().NotBeNull();
        var workspaceResponse = result as RunnerWorkspaceResponse;
        workspaceResponse.Should().NotBeNull();
        workspaceResponse!.Status.Should().Be("success");
        workspaceResponse.Message.Should().Be("Runner action completed successfully.");
        workspaceResponse.Error.Should().BeNull();
    }

    private sealed class TestRunnerAuthenticationProvider : Quickspaces.ControlPlane.Core.Services.Runner.IRunnerAuthenticationProvider
    {
        public string Scheme => "Bearer";
        public string Token => "token";
    }
}
