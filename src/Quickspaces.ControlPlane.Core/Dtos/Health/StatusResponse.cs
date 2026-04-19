namespace Quickspaces.ControlPlane.Core.Dtos.Health;

/// <summary>
/// Server status response
/// </summary>
public class StatusResponse
{
    /// <summary>
    /// Server status ("ok")
    /// </summary>
    public string Status { get; set; } = "ok";

    /// <summary>
    /// API version
    /// </summary>
    public string Version { get; set; } = "1.0.0";

    /// <summary>
    /// Whether debug mode is enabled
    /// </summary>
    public bool Debug { get; set; }
}
