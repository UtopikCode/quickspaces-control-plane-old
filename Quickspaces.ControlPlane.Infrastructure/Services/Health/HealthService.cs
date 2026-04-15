using Microsoft.EntityFrameworkCore;
using Microsoft.Extensions.Logging;
using Quickspaces.ControlPlane.Core.Dtos.Health;
using Quickspaces.ControlPlane.Core.Services.Health;
using Quickspaces.ControlPlane.Infrastructure.Data;

namespace Quickspaces.ControlPlane.Infrastructure.Services.Health;

/// <summary>
/// Health service implementation
/// </summary>
public class HealthService : IHealthService
{
    private readonly ControlPlaneDbContext _dbContext;
    private readonly ILogger<HealthService> _logger;

    /// <summary>
    /// Initializes a new instance of <see cref="HealthService" />
    /// </summary>
    public HealthService(ControlPlaneDbContext dbContext, ILogger<HealthService> logger)
    {
        _dbContext = dbContext ?? throw new ArgumentNullException(nameof(dbContext));
        _logger = logger ?? throw new ArgumentNullException(nameof(logger));
    }

    /// <summary>
    /// Check health status and database connectivity
    /// </summary>
    public async Task<HealthResponse> CheckHealthAsync(CancellationToken cancellationToken = default)
    {
        try
        {
            // Test database connection
            await _dbContext.Database.CanConnectAsync(cancellationToken);

            return new HealthResponse { Status = "healthy" };
        }
        catch (Exception)
        {
            throw new InvalidOperationException("Database is unavailable");
        }
    }

    /// <summary>
    /// Get server status and version information
    /// </summary>
    public StatusResponse GetStatus(bool debug = false)
    {
        return new StatusResponse
        {
            Status = "ok",
            Version = "1.0.0",
            Debug = debug
        };
    }
}
