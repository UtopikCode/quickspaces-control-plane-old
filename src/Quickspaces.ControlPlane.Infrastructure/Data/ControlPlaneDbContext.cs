using Microsoft.EntityFrameworkCore;
using Microsoft.EntityFrameworkCore.ChangeTracking;
using Quickspaces.ControlPlane.Core.Dtos.Workspace;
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
    public DbSet<Quickspaces.ControlPlane.Infrastructure.Models.Runner> Runners { get; set; } = null!;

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

#pragma warning disable CS8602
        static ValueComparer<Dictionary<string, string>?> CreateNullableStringDictionaryComparer()
        {
            return new ValueComparer<Dictionary<string, string>?>(
                (a, b) => ReferenceEquals(a, b) || (a != null && b != null && a.Count == b.Count && !a.Except(b).Any()),
                a => a == null ? 0 : a.Aggregate(0, (hash, kv) => HashCode.Combine(hash, kv.Key, kv.Value)),
                a => a == null ? null : new Dictionary<string, string>(a));
        }

        static ValueComparer<Dictionary<string, string>> CreateStringDictionaryComparer() => new(
            (a, b) => a.Count == b.Count && !a.Except(b).Any(),
            a => a.Aggregate(0, (hash, kv) => HashCode.Combine(hash, kv.Key, kv.Value)),
            a => new Dictionary<string, string>(a));

        static ValueComparer<Dictionary<string, object>> CreateObjectDictionaryComparer() => new(
            (a, b) => a.Count == b.Count && !a.Except(b).Any(),
            a => a.Aggregate(0, (hash, kv) => HashCode.Combine(hash, kv.Key, kv.Value == null ? 0 : kv.Value.GetHashCode())),
            a => a.ToDictionary(kv => kv.Key, kv => kv.Value));

        static ValueComparer<Dictionary<string, object>?> CreateNullableObjectDictionaryComparer() => new(
            (a, b) => ReferenceEquals(a, b) || (a != null && b != null && a.Count == b.Count && !a.Except(b).Any()),
            a => a == null ? 0 : a.Aggregate(0, (hash, kv) => HashCode.Combine(hash, kv.Key, kv.Value == null ? 0 : kv.Value.GetHashCode())),
            a => a == null ? null : a.ToDictionary(kv => kv.Key, kv => kv.Value));

        static ValueComparer<ExecutionProfile?> CreateNullableExecutionProfileComparer() => new(
            (a, b) => ReferenceEquals(a, b) || (a != null && b != null && System.Text.Json.JsonSerializer.Serialize(a, (System.Text.Json.JsonSerializerOptions?)null) == System.Text.Json.JsonSerializer.Serialize(b, (System.Text.Json.JsonSerializerOptions?)null)),
            a => a == null ? 0 : System.Text.Json.JsonSerializer.Serialize(a, (System.Text.Json.JsonSerializerOptions?)null).GetHashCode(),
            a => a == null ? null : System.Text.Json.JsonSerializer.Deserialize<ExecutionProfile>(System.Text.Json.JsonSerializer.Serialize(a, (System.Text.Json.JsonSerializerOptions?)null), (System.Text.Json.JsonSerializerOptions?)null));
#pragma warning restore CS8602

        var nullableStringDictionaryComparer = CreateNullableStringDictionaryComparer();
        var stringDictionaryComparer = CreateStringDictionaryComparer();
        var objectDictionaryComparer = CreateObjectDictionaryComparer();
        var nullableObjectDictionaryComparer = CreateNullableObjectDictionaryComparer();
        var nullableExecutionProfileComparer = CreateNullableExecutionProfileComparer();

        // Configure Users
        modelBuilder.Entity<User>(entity =>
        {
            entity.HasKey(e => e.Id);
            entity.Property(e => e.Id).ValueGeneratedOnAdd();
            entity.Property(e => e.GitHubUsername).IsRequired().HasMaxLength(255);
            entity.Property(e => e.GitHubUserId).IsRequired();
            var metadataProperty = entity.Property(e => e.Metadata)
                .HasConversion(
                    v => System.Text.Json.JsonSerializer.Serialize(v, (System.Text.Json.JsonSerializerOptions?)null),
                    v => string.IsNullOrEmpty(v) ? new Dictionary<string, string>() : System.Text.Json.JsonSerializer.Deserialize<Dictionary<string, string>>(v, (System.Text.Json.JsonSerializerOptions?)null) ?? new Dictionary<string, string>());
            metadataProperty.Metadata.SetValueComparer(nullableStringDictionaryComparer);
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
            entity.Property(e => e.AdapterType).HasMaxLength(255);
            var runtimeConfigProperty = entity.Property(e => e.RuntimeConfig)
                .HasConversion(
                    v => System.Text.Json.JsonSerializer.Serialize(v, (System.Text.Json.JsonSerializerOptions?)null),
                    v => string.IsNullOrEmpty(v) ? null : System.Text.Json.JsonSerializer.Deserialize<Dictionary<string, object>>(v, (System.Text.Json.JsonSerializerOptions?)null) ?? new Dictionary<string, object>());
            runtimeConfigProperty.Metadata.SetValueComparer(nullableObjectDictionaryComparer);
            var executionProfileProperty = entity.Property(e => e.ExecutionProfile)
                .HasConversion(
                    v => System.Text.Json.JsonSerializer.Serialize(v, (System.Text.Json.JsonSerializerOptions?)null),
                    v => string.IsNullOrEmpty(v) ? null : System.Text.Json.JsonSerializer.Deserialize<ExecutionProfile>(v, (System.Text.Json.JsonSerializerOptions?)null));
            executionProfileProperty.Metadata.SetValueComparer(nullableExecutionProfileComparer);
            entity.Property(e => e.LastStateChangeAt);
            entity.Property(e => e.LastErrorMessage).HasMaxLength(2000);
            entity.Property(e => e.LastErrorAt);
            var labelsProperty = entity.Property(e => e.Labels)
                .HasConversion(
                    v => System.Text.Json.JsonSerializer.Serialize(v, (System.Text.Json.JsonSerializerOptions?)null),
                    v => string.IsNullOrEmpty(v) ? new Dictionary<string, string>() : System.Text.Json.JsonSerializer.Deserialize<Dictionary<string, string>>(v, (System.Text.Json.JsonSerializerOptions?)null) ?? new Dictionary<string, string>());
            labelsProperty.Metadata.SetValueComparer(nullableStringDictionaryComparer);
            entity.HasOne(e => e.Owner).WithMany().HasForeignKey(e => e.OwnerId);
            entity.HasIndex(e => new { e.RepositoryOwner, e.RepositoryName });
        });

        // Configure Runners
        modelBuilder.Entity<Quickspaces.ControlPlane.Infrastructure.Models.Runner>(entity =>
        {
            entity.HasKey(e => e.Id);
            entity.Property(e => e.Id).ValueGeneratedOnAdd();
            entity.Property(e => e.RunnerName).IsRequired().HasMaxLength(255);
            entity.Property(e => e.Status).IsRequired();
            var tagsProperty = entity.Property(e => e.Tags).HasConversion(
                v => System.Text.Json.JsonSerializer.Serialize(v, (System.Text.Json.JsonSerializerOptions?)null),
                v => System.Text.Json.JsonSerializer.Deserialize<Dictionary<string, string>>(v, (System.Text.Json.JsonSerializerOptions?)null) ?? new());
            tagsProperty.Metadata.SetValueComparer(stringDictionaryComparer);
            entity.HasIndex(e => e.RunnerName).IsUnique();
        });

        // Configure Events
        modelBuilder.Entity<AuditEvent>(entity =>
        {
            entity.HasKey(e => e.Id);
            entity.Property(e => e.Id).ValueGeneratedOnAdd();
            entity.Property(e => e.EventType).IsRequired();
            entity.Property(e => e.Timestamp).IsRequired();
            var detailsProperty = entity.Property(e => e.Details).HasConversion(
                v => System.Text.Json.JsonSerializer.Serialize(v, (System.Text.Json.JsonSerializerOptions?)null),
                v => System.Text.Json.JsonSerializer.Deserialize<Dictionary<string, object>>(v, (System.Text.Json.JsonSerializerOptions?)null) ?? new());
            detailsProperty.Metadata.SetValueComparer(objectDictionaryComparer);
            entity.HasIndex(e => e.Timestamp);
            entity.HasIndex(e => e.EventType);
        });
    }
}
