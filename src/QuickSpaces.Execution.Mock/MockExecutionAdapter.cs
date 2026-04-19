using System;
using System.Collections.Generic;
using System.Threading.Tasks;

using QuickSpaces.Execution.Contracts;

namespace QuickSpaces.Execution.Mock;

/// <summary>
/// Mock execution adapter for testing and local development.
/// Simulates workspace lifecycle transitions deterministically.
/// 
/// Behavior:
/// - Start: Transitions stopped → transitioning → running over configurable delay
/// - Stop: Transitions running → transitioning → stopped over configurable delay
/// - Status: Returns current simulated state
/// - Fully deterministic for CI/test scenarios
/// </summary>
public class MockExecutionAdapter : IExecutionAdapter
{
    private readonly Dictionary<string, WorkspaceState> _workspaceStates = new();
    private readonly int _transitionDelayMs;

    public MockExecutionAdapter(int transitionDelayMs = 100)
    {
        _transitionDelayMs = transitionDelayMs;
    }

    public async Task<ObservedState> StartAsync(
        ExecutionContext context,
        Workspace workspace)
    {
        var key = workspace.Id;

        // Initialize or retrieve state
        if (!_workspaceStates.ContainsKey(key))
        {
            _workspaceStates[key] = new WorkspaceState { Status = "stopped" };
        }

        var state = _workspaceStates[key];

        // Transition: stopped → transitioning
        state.Status = "transitioning";
        state.Message = "Mock: starting workspace";

        // Simulate work
        await Task.Delay(_transitionDelayMs);

        // Transition: transitioning → running
        state.Status = "running";
        state.Message = "Mock: workspace is running";
        state.Endpoint = $"mock://workspace-{workspace.Id}";
        state.StartedAt = DateTime.UtcNow;

        return BuildObservedState(context, workspace, state);
    }

    public async Task<ObservedState> StopAsync(
        ExecutionContext context,
        Workspace workspace)
    {
        var key = workspace.Id;

        if (!_workspaceStates.ContainsKey(key))
        {
            _workspaceStates[key] = new WorkspaceState { Status = "stopped" };
        }

        var state = _workspaceStates[key];

        // Transition: running → transitioning
        state.Status = "transitioning";
        state.Message = "Mock: stopping workspace";

        // Simulate work
        await Task.Delay(_transitionDelayMs);

        // Transition: transitioning → stopped
        state.Status = "stopped";
        state.Message = "Mock: workspace is stopped";
        state.Endpoint = null;
        state.StartedAt = null;

        return BuildObservedState(context, workspace, state);
    }

    public Task<ObservedState> StatusAsync(
        ExecutionContext context,
        Workspace workspace)
    {
        var key = workspace.Id;

        if (!_workspaceStates.ContainsKey(key))
        {
            _workspaceStates[key] = new WorkspaceState { Status = "stopped" };
        }

        var state = _workspaceStates[key];
        return Task.FromResult(BuildObservedState(context, workspace, state));
    }

    private static ObservedState BuildObservedState(
        ExecutionContext context,
        Workspace workspace,
        WorkspaceState state)
    {
        var metadata = new Dictionary<string, object>
        {
            { "provider", "mock" },
            { "workspaceId", workspace.Id },
            { "correlationId", context.CorrelationId },
        };

        if (!string.IsNullOrEmpty(state.Endpoint))
        {
            metadata["endpoint"] = state.Endpoint;
        }

        if (state.StartedAt.HasValue)
        {
            metadata["startedAt"] = state.StartedAt;
        }

        return new ObservedState
        {
            Status = state.Status,
            Message = state.Message,
            Metadata = metadata,
            ObservedAt = DateTime.UtcNow,
        };
    }

    /// <summary>
    /// Internal state tracking for mock workspace.
    /// </summary>
    private class WorkspaceState
    {
        public string Status { get; set; } = "stopped";
        public string Message { get; set; } = string.Empty;
        public string? Endpoint { get; set; }
        public DateTime? StartedAt { get; set; }
    }
}
