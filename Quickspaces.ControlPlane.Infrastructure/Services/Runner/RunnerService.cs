using Microsoft.EntityFrameworkCore;
using Microsoft.Extensions.Logging;
using Quickspaces.ControlPlane.Core.Dtos.Runner;
using Quickspaces.ControlPlane.Core.Services.Runner;
using Quickspaces.ControlPlane.Infrastructure.Data;
using Quickspaces.ControlPlane.Infrastructure.Models;

namespace Quickspaces.ControlPlane.Infrastructure.Services.Runner;

/// <summary>
/// Runner service implementation
/// </summary>
public class RunnerService : IRunnerService
{
    private readonly ControlPlaneDbContext _dbContext;
    private readonly ILogger<RunnerService> _logger;

    /// <summary>
    /// Initializes a new instance of <see cref="RunnerService" />
    /// </summary>
    public RunnerService(ControlPlaneDbContext dbContext, ILogger<RunnerService> logger)
    {
        _dbContext = dbContext ?? throw new ArgumentNullException(nameof(dbContext));
        _logger = logger ?? throw new ArgumentNullException(nameof(logger));
    }

    /// <summary>
    /// Register a new runner
    /// </summary>
    public async Task<RunnerResponse> RegisterRunnerAsync(RunnerRegisterRequest request, CancellationToken cancellationToken = default)
    {
        _logger.LogInformation("Registering new runner with max concurrent: {MaxConcurrent}", request.MaxConcurrent);

        var runner = new Models.Runner
        {
            RunnerName = $"runner-{Guid.NewGuid().ToString().Substring(0, 8)}",
            Status = Models.RunnerStatus.Online,
            MaxConcurrent = request.MaxConcurrent,
            CurrentCount = 0,
            RegionHint = request.Region,
            Operator = request.Operator,
            CertFingerprint = request.CertFingerprint,
            PublicKey = request.PublicKey,
            RegisteredAt = DateTime.UtcNow,
            UpdatedAt = DateTime.UtcNow
        };

        // Add capabilities as tags
        if (request.Capabilities != null)
        {
            foreach (var capability in request.Capabilities)
            {
                runner.Tags[capability] = "true";
            }
        }

        // Add cost tier and container runtime as tags
        if (!string.IsNullOrEmpty(request.CostTier))
        {
            runner.Tags["cost_tier"] = request.CostTier;
        }
        if (!string.IsNullOrEmpty(request.ContainerRuntime))
        {
            runner.Tags["container_runtime"] = request.ContainerRuntime;
        }

        _dbContext.Runners.Add(runner);
        await _dbContext.SaveChangesAsync(cancellationToken);

        return MapToResponse(runner);
    }

    /// <summary>
    /// List all runners
    /// </summary>
    public async Task<List<RunnerResponse>> ListRunnersAsync(CancellationToken cancellationToken = default)
    {
        _logger.LogInformation("Listing all runners");

        var runners = await _dbContext.Runners.ToListAsync(cancellationToken);
        return runners.Select(MapToResponse).ToList();
    }

    /// <summary>
    /// Get a runner by ID
    /// </summary>
    public async Task<RunnerResponse> GetRunnerAsync(string runnerId, CancellationToken cancellationToken = default)
    {
        _logger.LogInformation("Getting runner with ID: {RunnerId}", runnerId);

        if (!Guid.TryParse(runnerId, out var guid))
        {
            throw new FormatException($"Invalid runner ID format: {runnerId}");
        }

        var runner = await _dbContext.Runners.FirstOrDefaultAsync(r => r.Id == guid, cancellationToken);
        if (runner == null)
        {
            throw new KeyNotFoundException($"Runner with ID '{runnerId}' not found");
        }

        return MapToResponse(runner);
    }

    /// <summary>
    /// Record a runner heartbeat
    /// </summary>
    public async Task RecordHeartbeatAsync(string runnerId, CancellationToken cancellationToken = default)
    {
        _logger.LogInformation("Recording heartbeat for runner: {RunnerId}", runnerId);

        if (!Guid.TryParse(runnerId, out var guid))
        {
            throw new FormatException($"Invalid runner ID format: {runnerId}");
        }

        var runner = await _dbContext.Runners.FirstOrDefaultAsync(r => r.Id == guid, cancellationToken);
        if (runner == null)
        {
            throw new KeyNotFoundException($"Runner with ID '{runnerId}' not found");
        }

        runner.LastHeartbeat = DateTime.UtcNow;
        runner.Status = Models.RunnerStatus.Online;
        runner.UpdatedAt = DateTime.UtcNow;

        _dbContext.Runners.Update(runner);
        await _dbContext.SaveChangesAsync(cancellationToken);
    }

    // Helper methods

    private static RunnerResponse MapToResponse(Models.Runner runner)
    {
        var capabilities = new List<string>();
        var costTier = string.Empty;
        var containerRuntime = string.Empty;

        foreach (var tag in runner.Tags)
        {
            if (tag.Key == "cost_tier")
                costTier = tag.Value;
            else if (tag.Key == "container_runtime")
                containerRuntime = tag.Value;
            else if (tag.Value == "true")
                capabilities.Add(tag.Key);
        }

        return new RunnerResponse
        {
            RunnerId = runner.Id.ToString(),
            Status = runner.Status.ToString().ToLower(),
            MaxConcurrent = runner.MaxConcurrent,
            CurrentCount = runner.CurrentCount,
            Region = runner.RegionHint,
            CostTier = string.IsNullOrEmpty(costTier) ? null : costTier,
            ContainerRuntime = string.IsNullOrEmpty(containerRuntime) ? null : containerRuntime,
            LastHeartbeat = runner.LastHeartbeat,
            Operator = runner.Operator,
            Capabilities = capabilities,
            RegisteredAt = runner.RegisteredAt,
            UpdatedAt = runner.UpdatedAt
        };
    }
}
