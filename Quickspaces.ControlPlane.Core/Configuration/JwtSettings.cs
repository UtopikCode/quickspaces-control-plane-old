namespace Quickspaces.ControlPlane.Core.Configuration;

/// <summary>
/// JWT configuration settings
/// </summary>
public class JwtSettings
{
    /// <summary>
    /// JWT signing key used for token generation and validation
    /// </summary>
    public string SigningKey { get; set; } = string.Empty;

    /// <summary>
    /// JWT issuer value for token validation
    /// </summary>
    public string Issuer { get; set; } = "quickspaces-control-plane";

    /// <summary>
    /// JWT audience value for token validation
    /// </summary>
    public string Audience { get; set; } = "quickspaces-control-plane-users";
}
