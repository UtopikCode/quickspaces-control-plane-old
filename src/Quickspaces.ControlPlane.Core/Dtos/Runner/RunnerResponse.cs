namespace Quickspaces.ControlPlane.Core.Dtos.Runner;

/// <summary>
/// Runner response
/// </summary>
public class RunnerResponse
{
    /// <summary>
    /// Runner unique identifier
    /// </summary>
    public required string RunnerId { get; set; }

    /// <summary>
    /// Runner status (online, draining, offline)
    /// </summary>
    public required string Status { get; set; }

    /// <summary>
    /// Maximum concurrent workspaces
    /// </summary>
    public required int MaxConcurrent { get; set; }

    /// <summary>
    /// Current number of running workspaces
    /// </summary>
    public required int CurrentCount { get; set; }

    /// <summary>
    /// Geographic region
    /// </summary>
    public string? Region { get; set; }

    /// <summary>
    /// Cost tier classification
    /// </summary>
    public string? CostTier { get; set; }

    /// <summary>
    /// Container runtime
    /// </summary>
    public string? ContainerRuntime { get; set; }

    /// <summary>
    /// Last heartbeat timestamp
    /// </summary>
    public DateTime? LastHeartbeat { get; set; }

    /// <summary>
    /// Operator managing this runner
    /// </summary>
    public string? Operator { get; set; }

    /// <summary>
    /// Runner capabilities
    /// </summary>
    public List<string> Capabilities { get; set; } = new();

    /// <summary>
    /// When runner was registered
    /// </summary>
    public DateTime RegisteredAt { get; set; }

    /// <summary>
    /// When runner was last updated
    /// </summary>
    public DateTime UpdatedAt { get; set; }
}
