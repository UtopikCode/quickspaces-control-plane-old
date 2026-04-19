using System;
using System.Collections.Generic;

namespace QuickSpaces.Execution.Contracts;

/// <summary>
/// Runtime workspace definition passed to execution adapters.
/// Contains execution configuration but NOT credentials.
/// </summary>
public class Workspace
{
    /// <summary>
    /// Unique workspace identifier from the control plane.
    /// </summary>
    public string Id { get; set; } = string.Empty;

    /// <summary>
    /// Human-readable workspace name.
    /// </summary>
    public string Name { get; set; } = string.Empty;

    /// <summary>
    /// Workspace description.
    /// </summary>
    public string? Description { get; set; }

    /// <summary>
    /// Runtime configuration as opaque JSON/dictionary data.
    /// Each execution mode interprets this according to its schema.
    /// 
    /// Example (ECS):
    /// {
    ///   "cluster": "workspace-cluster",
    ///   "taskFamily": "workspace-task",
    ///   "containerPort": 3000,
    ///   "cpu": "256",
    ///   "memory": "512"
    /// }
    /// 
    /// Example (EC2):
    /// {
    ///   "instanceType": "t3.medium",
    ///   "amiId": "ami-0c55b159cbfafe1f0",
    ///   "subnetId": "subnet-abc123",
    ///   "securityGroupId": "sg-abc123"
    /// }
    /// </summary>
    public Dictionary<string, object> RuntimeConfig { get; set; } = new();

    /// <summary>
    /// Environment variables to inject at execution time.
    /// Adapter applies these to the runtime environment.
    /// Sensitive values should be handled by credential providers.
    /// </summary>
    public Dictionary<string, string> EnvironmentVariables { get; set; } = new();

    /// <summary>
    /// Labels/tags for organizational purposes.
    /// </summary>
    public Dictionary<string, string> Labels { get; set; } = new();

    /// <summary>
    /// Creation timestamp.
    /// </summary>
    public DateTime CreatedAt { get; set; } = DateTime.UtcNow;

    /// <summary>
    /// Last modification timestamp.
    /// </summary>
    public DateTime UpdatedAt { get; set; } = DateTime.UtcNow;
}
