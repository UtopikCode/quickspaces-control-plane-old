namespace Quickspaces.ControlPlane.Core.Dtos.Runner;

/// <summary>
/// Request to register a new runner
/// </summary>
public class RunnerRegisterRequest
{
    /// <summary>
    /// Maximum concurrent workspaces this runner can handle
    /// </summary>
    public required int MaxConcurrent { get; set; }

    /// <summary>
    /// Geographic region where runner operates
    /// </summary>
    public string? Region { get; set; }

    /// <summary>
    /// Cost tier classification
    /// </summary>
    public string? CostTier { get; set; }

    /// <summary>
    /// Container runtime (docker, containerd, etc.)
    /// </summary>
    public string? ContainerRuntime { get; set; }

    /// <summary>
    /// Certificate fingerprint for validation
    /// </summary>
    public string? CertFingerprint { get; set; }

    /// <summary>
    /// Public key for secure communication
    /// </summary>
    public string? PublicKey { get; set; }

    /// <summary>
    /// Operator/team managing this runner
    /// </summary>
    public string? Operator { get; set; }

    /// <summary>
    /// Runner capabilities/features
    /// </summary>
    public List<string>? Capabilities { get; set; }
}
