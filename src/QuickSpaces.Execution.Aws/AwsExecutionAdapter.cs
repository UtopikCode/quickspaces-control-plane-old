using System;
using System.Collections.Generic;
using System.Threading.Tasks;

using QuickSpaces.Execution.Contracts;

namespace QuickSpaces.Execution.Aws;

/// <summary>
/// AWS execution adapter for QuickSpaces.
/// Supports multiple execution modes (ECS, EC2).
/// 
/// The adapter internally decides which mode to use based on:
/// 1. ExecutionContext.ExecutionMode hint (if provided)
/// 2. Workspace.RuntimeConfig schema
/// 3. Adapter configuration defaults
/// 
/// Cloud SDK integration is deferred until credentials are available.
/// Current implementation is a stub that returns deterministic responses.
/// </summary>
public class AwsExecutionAdapter : IExecutionAdapter
{
    private readonly string _region;
    private readonly Dictionary<string, object> _adapterConfig;

    public AwsExecutionAdapter(string region = "us-east-1", Dictionary<string, object>? config = null)
    {
        _region = region;
        _adapterConfig = config ?? new Dictionary<string, object>();
    }

    public async Task<ObservedState> StartAsync(
        ExecutionContext context,
        Workspace workspace)
    {
        // Determine execution mode
        var mode = DetermineExecutionMode(context, workspace);

        // Delegate to appropriate mode handler
        return await ExecuteModeAsync(mode, "start", context, workspace);
    }

    public async Task<ObservedState> StopAsync(
        ExecutionContext context,
        Workspace workspace)
    {
        var mode = DetermineExecutionMode(context, workspace);
        return await ExecuteModeAsync(mode, "stop", context, workspace);
    }

    public async Task<ObservedState> StatusAsync(
        ExecutionContext context,
        Workspace workspace)
    {
        var mode = DetermineExecutionMode(context, workspace);
        return await ExecuteModeAsync(mode, "status", context, workspace);
    }

    private string DetermineExecutionMode(ExecutionContext context, Workspace workspace)
    {
        // 1. Respect explicit mode hint if provided
        if (!string.IsNullOrEmpty(context.ExecutionMode))
        {
            return context.ExecutionMode;
        }

        // 2. Infer from RuntimeConfig structure
        if (workspace.RuntimeConfig.ContainsKey("taskFamily"))
        {
            return "ecs";
        }

        if (workspace.RuntimeConfig.ContainsKey("instanceType"))
        {
            return "ec2";
        }

        // 3. Default to ECS
        return "ecs";
    }

    private async Task<ObservedState> ExecuteModeAsync(
        string mode,
        string operation,
        ExecutionContext context,
        Workspace workspace)
    {
        // Stub implementation returns deterministic responses
        // Actual AWS SDK calls will be implemented in mode-specific classes

        return await Task.FromResult(new ObservedState
        {
            Status = operation switch
            {
                "start" => "transitioning",
                "stop" => "transitioning",
                "status" => "stopped",
                _ => "error",
            },
            Message = $"AWS adapter [{mode}]: {operation} operation (stub implementation)",
            Metadata = new Dictionary<string, object>
            {
                { "provider", "aws" },
                { "region", _region },
                { "mode", mode },
                { "workspaceId", workspace.Id },
                { "correlationId", context.CorrelationId },
            },
        });
    }
}
