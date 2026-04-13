using Microsoft.EntityFrameworkCore;
using Microsoft.Extensions.Configuration;
using Microsoft.Extensions.DependencyInjection;
using Quickspaces.ControlPlane.Infrastructure.Data;

namespace Quickspaces.ControlPlane.Infrastructure.Extensions;

/// <summary>
/// Extension methods for configuring database services
/// </summary>
public static class DatabaseExtensions
{
    /// <summary>
    /// Add database context and related services
    /// </summary>
    public static IServiceCollection AddDatabase(
        this IServiceCollection services,
        IConfiguration configuration)
    {
        var connectionString = configuration.GetConnectionString("DefaultConnection")
            ?? throw new InvalidOperationException("Connection string 'DefaultConnection' not found.");

        services.AddDbContext<ControlPlaneDbContext>(options =>
        {
            options.UseNpgsql(connectionString, npgsqlOptions =>
            {
                npgsqlOptions.EnableRetryOnFailure(maxRetryCount: 3);
            });
        });

        return services;
    }
}
