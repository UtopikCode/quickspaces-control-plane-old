using System;

namespace QuickSpaces.Execution.Contracts;

/// <summary>
/// Contextual information passed to execution adapters.
/// Provides runtime metadata without exposing cloud credentials.
/// </summary>
public class ExecutionContext
{
    /// <summary>
    /// Correlation ID for tracing across the system.
    /// </summary>
    public string CorrelationId { get; set; } = Guid.NewGuid().ToString();

    /// <summary>
    /// The control plane's workspace identity.
    /// </summary>
    public string WorkspaceId { get; set; } = string.Empty;

    /// <summary>
    /// The execution provider type requested (e.g., "aws", "mock").
    /// </summary>
    public string Provider { get; set; } = string.Empty;

    /// <summary>
    /// Execution mode hint if provider supports multiple modes (e.g., "ecs", "ec2").
    /// Adapter decides whether to honor this or choose based on config.
    /// </summary>
    public string? ExecutionMode { get; set; }

    /// <summary>
    /// Request timestamp (UTC).
    /// </summary>
    public DateTime RequestedAt { get; set; } = DateTime.UtcNow;

    /// <summary>
    /// Optional operation timeout in seconds.
    /// Adapter should respect reasonable limits.
    /// </summary>
    public int? TimeoutSeconds { get; set; }

    /// <summary>
    /// Tenant or account context if multi-tenant.
    /// </summary>
    public string? TenantId { get; set; }
}
