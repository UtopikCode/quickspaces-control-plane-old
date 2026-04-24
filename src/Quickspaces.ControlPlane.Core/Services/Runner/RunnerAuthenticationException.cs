namespace Quickspaces.ControlPlane.Core.Services.Runner;

/// <summary>
/// Indicates that a runner API request failed due to service authentication issues.
/// </summary>
public sealed class RunnerAuthenticationException : Exception
{
    public RunnerAuthenticationException(string message)
        : base(message)
    {
    }

    public RunnerAuthenticationException(string message, Exception innerException)
        : base(message, innerException)
    {
    }
}
