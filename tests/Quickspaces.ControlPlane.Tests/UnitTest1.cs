using System.Collections.Generic;
using System.Text.Json;
using FluentAssertions;
using Quickspaces.ControlPlane.Core.Dtos.Workspace;

namespace Quickspaces.ControlPlane.Tests;

public class ExecutionProfileTests
{
    [Fact]
    public void Serialize_ShouldUseConfiguredJsonPropertyNames()
    {
        var profile = new ExecutionProfile
        {
            Provider = "provider1",
            Backend = "backend1",
            RuntimeConfig = new Dictionary<string, object>
            {
                ["setting"] = "value"
            }
        };

        var json = JsonSerializer.Serialize(profile);

        json.Should().Contain("\"provider\"");
        json.Should().Contain("\"backend\"");
        json.Should().Contain("\"runtimeConfig\"");
        json.Should().Contain("\"setting\"");
        json.Should().Contain("\"value\"");
    }
}
