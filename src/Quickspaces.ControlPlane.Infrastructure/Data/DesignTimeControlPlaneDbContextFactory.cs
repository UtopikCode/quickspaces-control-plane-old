using System.IO;
using Microsoft.EntityFrameworkCore;
using Microsoft.EntityFrameworkCore.Design;
using Microsoft.Extensions.Configuration;

namespace Quickspaces.ControlPlane.Infrastructure.Data;

public class DesignTimeControlPlaneDbContextFactory : IDesignTimeDbContextFactory<ControlPlaneDbContext>
{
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
