using Microsoft.EntityFrameworkCore;
using Quickspaces.ControlPlane.Infrastructure.Models;

namespace Quickspaces.ControlPlane.Infrastructure.Data;

/// <summary>
/// Entity Framework Core database context for Quickspaces Control Plane
/// </summary>
public class ControlPlaneDbContext : DbContext
{
    /// <summary>
    /// Initializes a new instance of the database context
    /// </summary>
    public ControlPlaneDbContext(DbContextOptions<ControlPlaneDbContext> options)
        : base(options)
    {
    }

    /// <summary>
    /// Users table
    /// </summary>
    public DbSet<User> Users { get; set; } = null!;

    /// <summary>
    /// Workspaces table
    /// </summary>
    public DbSet<Workspace> Workspaces { get; set; } = null!;

    /// <summary>
    /// Runners table
    /// </summary>
    public DbSet<Runner> Runners { get; set; } = null!;

    /// <summary>
    /// Events table for audit logging
    /// </summary>
    public DbSet<AuditEvent> Events { get; set; } = null!;

    /// <summary>
    /// Configures the entity model for the database context
    /// </summary>
    protected override void OnModelCreating(ModelBuilder modelBuilder)
    {
        base.OnModelCreating(modelBuilder);

        // Configure Users
        modelBuilder.Entity<User>(entity =>
        {
            entity.HasKey(e => e.Id);
            entity.Property(e => e.Id).ValueGeneratedOnAdd();
            entity.Property(e => e.GitHubUsername).IsRequired().HasMaxLength(255);
            entity.Property(e => e.GitHubUserId).IsRequired();
            entity.Property(e => e.GitHubToken).IsRequired();
            entity.Property(e => e.Metadata)
                .HasConversion(
                    v => System.Text.Json.JsonSerializer.Serialize(v, (System.Text.Json.JsonSerializerOptions?)null),
                    v => string.IsNullOrEmpty(v) ? new Dictionary<string, string>() : System.Text.Json.JsonSerializer.Deserialize<Dictionary<string, string>>(v, (System.Text.Json.JsonSerializerOptions?)null) ?? new Dictionary<string, string>());
            entity.HasIndex(e => e.GitHubUserId).IsUnique();
            entity.HasIndex(e => e.GitHubUsername);
        });

        // Configure Workspaces
        modelBuilder.Entity<Workspace>(entity =>
        {
            entity.HasKey(e => e.Id);
            entity.Property(e => e.Id).ValueGeneratedOnAdd();
            entity.Property(e => e.OwnerId).IsRequired();
            entity.Property(e => e.RepositoryOwner).IsRequired().HasMaxLength(255);
            entity.Property(e => e.RepositoryName).IsRequired().HasMaxLength(255);
            entity.Property(e => e.RepositoryProvider).IsRequired().HasMaxLength(255);
            entity.Property(e => e.Ref).IsRequired().HasMaxLength(255);
            entity.Property(e => e.DesiredState).IsRequired();
            entity.Property(e => e.ActualState).IsRequired();
            entity.Property(e => e.RunnerId).HasMaxLength(512);
            entity.Property(e => e.LastStateChangeAt);
            entity.Property(e => e.LastErrorMessage).HasMaxLength(2000);
            entity.Property(e => e.LastErrorAt);
            entity.Property(e => e.Labels)
                .HasConversion(
                    v => System.Text.Json.JsonSerializer.Serialize(v, (System.Text.Json.JsonSerializerOptions?)null),
                    v => string.IsNullOrEmpty(v) ? new Dictionary<string, string>() : System.Text.Json.JsonSerializer.Deserialize<Dictionary<string, string>>(v, (System.Text.Json.JsonSerializerOptions?)null) ?? new Dictionary<string, string>());
            entity.HasOne(e => e.Owner).WithMany().HasForeignKey(e => e.OwnerId);
            entity.HasIndex(e => new { e.RepositoryOwner, e.RepositoryName });
        });

        // Configure Runners
        modelBuilder.Entity<Runner>(entity =>
        {
            entity.HasKey(e => e.Id);
            entity.Property(e => e.Id).ValueGeneratedOnAdd();
            entity.Property(e => e.RunnerName).IsRequired().HasMaxLength(255);
            entity.Property(e => e.Status).IsRequired();
            entity.Property(e => e.Tags).HasConversion(
                v => System.Text.Json.JsonSerializer.Serialize(v, (System.Text.Json.JsonSerializerOptions?)null),
                v => System.Text.Json.JsonSerializer.Deserialize<Dictionary<string, string>>(v, (System.Text.Json.JsonSerializerOptions?)null) ?? new());
            entity.HasIndex(e => e.RunnerName).IsUnique();
        });

        // Configure Events
        modelBuilder.Entity<AuditEvent>(entity =>
        {
            entity.HasKey(e => e.Id);
            entity.Property(e => e.Id).ValueGeneratedOnAdd();
            entity.Property(e => e.EventType).IsRequired();
            entity.Property(e => e.Timestamp).IsRequired();
            entity.Property(e => e.Details).HasConversion(
                v => System.Text.Json.JsonSerializer.Serialize(v, (System.Text.Json.JsonSerializerOptions?)null),
                v => System.Text.Json.JsonSerializer.Deserialize<Dictionary<string, object>>(v, (System.Text.Json.JsonSerializerOptions?)null) ?? new());
            entity.HasIndex(e => e.Timestamp);
            entity.HasIndex(e => e.EventType);
        });
    }
}
