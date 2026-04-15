namespace Quickspaces.ControlPlane.Core.Configuration;

/// <summary>
/// JWT configuration settings
/// </summary>
public class JwtSettings
{
    /// <summary>
    /// JWT signing key used for token generation and validation
    /// </summary>
    public string SigningKey { get; set; } = "quickspaces-default-dev-signing-key";
}
