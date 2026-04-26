namespace Quickspaces.ControlPlane.Core.Services.Runner;

/// <summary>
/// Indicates that a runner API request failed due to service authentication issues.
/// </summary>
public sealed class RunnerAuthenticationException : Exception
{
    /// <summary>
    /// Initializes a new instance of the <see cref="RunnerAuthenticationException"/> class.
    /// </summary>
    /// <param name="message">The error message describing the authentication failure.</param>
    public RunnerAuthenticationException(string message)
        : base(message)
    {
    }

    /// <summary>
    /// Initializes a new instance of the <see cref="RunnerAuthenticationException"/> class.
    /// </summary>
    /// <param name="message">The error message describing the authentication failure.</param>
    /// <param name="innerException">The inner exception that caused this exception.</param>
    public RunnerAuthenticationException(string message, Exception innerException)
        : base(message, innerException)
    {
    }
}
