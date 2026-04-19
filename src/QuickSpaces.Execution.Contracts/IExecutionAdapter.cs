using System.Threading.Tasks;

namespace QuickSpaces.Execution.Contracts;

/// <summary>
/// The primary contract for execution providers.
/// Implementations translate workspace intent into runtime behavior.
/// 
/// Invariants:
/// - No cloud SDK imports in control plane code
/// - RuntimeConfig interpretation is adapter-specific
/// - Credentials are managed outside this interface
/// - Adapter decides execution mode internally
/// </summary>
public interface IExecutionAdapter
{
    /// <summary>
    /// Start execution of a workspace.
    /// 
    /// Responsibilities:
    /// - Provision infrastructure if needed
    /// - Deploy runtime environment
    /// - Apply configuration from RuntimeConfig
    /// - Inject environment variables
    /// - Return endpoint/resource information in Metadata
    /// 
    /// Expected transitions:
    /// - "transitioning" → "running" (success)
    /// - "error" (failure)
    /// </summary>
    /// <param name="context">Execution context (correlation ID, provider hint, timeout)</param>
    /// <param name="workspace">Workspace definition with config and environment</param>
    /// <returns>ObservedState reflecting current runtime status</returns>
    Task<ObservedState> StartAsync(
        ExecutionContext context,
        Workspace workspace);

    /// <summary>
    /// Stop execution of a workspace.
    /// 
    /// Responsibilities:
    /// - Gracefully shut down runtime
    /// - Clean up transient resources (not persistent storage)
    /// - Preserve state for restart if applicable
    /// 
    /// Expected transitions:
    /// - "transitioning" → "stopped" (success)
    /// - "error" (failure)
    /// </summary>
    /// <param name="context">Execution context</param>
    /// <param name="workspace">Workspace definition</param>
    /// <returns>ObservedState reflecting current runtime status</returns>
    Task<ObservedState> StopAsync(
        ExecutionContext context,
        Workspace workspace);

    /// <summary>
    /// Query the current status of a workspace execution.
    /// Non-mutating operation. Safe to call frequently.
    /// 
    /// Returns one of:
    /// - "running": Fully operational
    /// - "stopped": Not executing
    /// - "transitioning": Intermediate state (starting/stopping)
    /// - "error": Failed state
    /// </summary>
    /// <param name="context">Execution context</param>
    /// <param name="workspace">Workspace definition</param>
    /// <returns>ObservedState with current runtime information</returns>
    Task<ObservedState> StatusAsync(
        ExecutionContext context,
        Workspace workspace);
}
