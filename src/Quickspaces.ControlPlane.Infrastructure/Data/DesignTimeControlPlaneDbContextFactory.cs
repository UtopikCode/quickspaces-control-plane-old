using System.IO;
using Microsoft.EntityFrameworkCore;
using Microsoft.EntityFrameworkCore.Design;
using Microsoft.Extensions.Configuration;

namespace Quickspaces.ControlPlane.Infrastructure.Data;

/// <summary>
/// Creates a <see cref="ControlPlaneDbContext"/> at design time for EF Core tools.
/// </summary>
public class DesignTimeControlPlaneDbContextFactory : IDesignTimeDbContextFactory<ControlPlaneDbContext>
{
    /// <summary>
    /// Create a new <see cref="ControlPlaneDbContext"/> using the application's configuration.
    /// </summary>
    /// <param name="args">Command-line arguments passed by EF Core tools.</param>
    /// <returns>A configured <see cref="ControlPlaneDbContext"/> instance.</returns>
    public ControlPlaneDbContext CreateDbContext(string[] args)
    {
        var baseDirectory = Directory.GetCurrentDirectory();
        var apiProjectDirectory = Path.Combine(baseDirectory, "..", "Quickspaces.ControlPlane.Api");
        var appSettingsDirectory = apiProjectDirectory;

        if (!File.Exists(Path.Combine(apiProjectDirectory, "appsettings.json")))
        {
            appSettingsDirectory = baseDirectory;
        }

        var configuration = new ConfigurationBuilder()
            .SetBasePath(appSettingsDirectory)
            .AddJsonFile("appsettings.json", optional: true, reloadOnChange: false)
            .AddJsonFile("appsettings.Development.json", optional: true, reloadOnChange: false)
            .AddEnvironmentVariables()
            .Build();

        var connectionString = configuration.GetConnectionString("DefaultConnection")
            ?? throw new InvalidOperationException("Connection string 'DefaultConnection' not found for design-time DbContext creation.");

        var optionsBuilder = new DbContextOptionsBuilder<ControlPlaneDbContext>();
        optionsBuilder.UseNpgsql(connectionString, npgsqlOptions => npgsqlOptions.EnableRetryOnFailure(maxRetryCount: 3));

        return new ControlPlaneDbContext(optionsBuilder.Options);
    }
}
