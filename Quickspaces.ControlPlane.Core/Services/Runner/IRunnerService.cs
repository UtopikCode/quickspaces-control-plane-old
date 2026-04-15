using Quickspaces.ControlPlane.Core.Dtos.Runner;

namespace Quickspaces.ControlPlane.Core.Services.Runner;

/// <summary>
/// Service for runner management operations
/// </summary>
public interface IRunnerService
{
    /// <summary>
    /// Register a new runner
    /// </summary>
    Task<RunnerResponse> RegisterRunnerAsync(RunnerRegisterRequest request, CancellationToken cancellationToken = default);

    /// <summary>
    /// List all runners
    /// </summary>
    Task<List<RunnerResponse>> ListRunnersAsync(CancellationToken cancellationToken = default);

    /// <summary>
    /// Get a runner by ID
    /// </summary>
    Task<RunnerResponse> GetRunnerAsync(string runnerId, CancellationToken cancellationToken = default);

    /// <summary>
    /// Record a runner heartbeat
    /// </summary>
    Task RecordHeartbeatAsync(string runnerId, CancellationToken cancellationToken = default);
}
