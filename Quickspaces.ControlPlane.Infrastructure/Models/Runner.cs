namespace Quickspaces.ControlPlane.Infrastructure.Models;

/// <summary>
/// Runner status enumeration
/// </summary>
public enum RunnerStatus
{
    /// <summary>
    /// Runner is available for work
    /// </summary>
    Online = 0,

    /// <summary>
    /// Runner is draining and will stop accepting new workloads
    /// </summary>
    Draining = 1,

    /// <summary>
    /// Runner is offline and unavailable
    /// </summary>
    Offline = 2
}

/// <summary>
/// Represents a runner in the system
/// </summary>
public class Runner
{
    /// <summary>
    /// Unique identifier
    /// </summary>
    public Guid Id { get; set; }

    /// <summary>
    /// Runner name/hostname
    /// </summary>
    public required string RunnerName { get; set; }

    /// <summary>
    /// Current status of the runner
    /// </summary>
    public RunnerStatus Status { get; set; } = RunnerStatus.Offline;

    /// <summary>
    /// Last heartbeat timestamp
    /// </summary>
    public DateTime? LastHeartbeat { get; set; }

    /// <summary>
    /// Maximum concurrent workspaces
    /// </summary>
    public int MaxConcurrent { get; set; } = 10;

    /// <summary>
    /// Current number of workspaces
    /// </summary>
    public int CurrentCount { get; set; }

    /// <summary>
    /// Runner capabilities and region tags
    /// </summary>
    public Dictionary<string, string> Tags { get; set; } = new();

    /// <summary>
    /// TLS certificate fingerprint
    /// </summary>
    public string? CertFingerprint { get; set; }

    /// <summary>
    /// Runner's public key (PEM format)
    /// </summary>
    public string? PublicKey { get; set; }

    /// <summary>
    /// When the runner was registered
    /// </summary>
    public DateTime RegisteredAt { get; set; } = DateTime.UtcNow;

    /// <summary>
    /// When the runner was last updated
    /// </summary>
    public DateTime UpdatedAt { get; set; } = DateTime.UtcNow;

    /// <summary>
    /// Runner operator (self-hosted, managed, etc.)
    /// </summary>
    public string? Operator { get; set; }

    /// <summary>
    /// Operator-supplied region hint
    /// </summary>
    public string? RegionHint { get; set; }
}
