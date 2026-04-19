namespace Quickspaces.ControlPlane.Core.Dtos.Health;

/// <summary>
/// Health check response
/// </summary>
public class HealthResponse
{
    /// <summary>
    /// Status of the service ("healthy" or error description)
    /// </summary>
    public string Status { get; set; } = "healthy";
}
