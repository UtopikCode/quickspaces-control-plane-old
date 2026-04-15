using Quickspaces.ControlPlane.Core.Dtos.Health;

namespace Quickspaces.ControlPlane.Core.Services.Health;

/// <summary>
/// Service for health and status checks
/// </summary>
public interface IHealthService
{
    /// <summary>
    /// Check health status including database connectivity
    /// </summary>
    Task<HealthResponse> CheckHealthAsync(CancellationToken cancellationToken = default);

    /// <summary>
    /// Get server status and information
    /// </summary>
    StatusResponse GetStatus(bool debug = false);
}
