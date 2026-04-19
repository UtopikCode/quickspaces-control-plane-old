namespace Quickspaces.ControlPlane.Core.Dtos;

/// <summary>
/// Standard API error response
/// </summary>
public class ErrorResponse
{
    /// <summary>
    /// Error code/identifier
    /// </summary>
    public string Error { get; set; } = string.Empty;

    /// <summary>
    /// HTTP status code
    /// </summary>
    public int Code { get; set; }

    /// <summary>
    /// Optional detailed message
    /// </summary>
    public string? Message { get; set; }
}
