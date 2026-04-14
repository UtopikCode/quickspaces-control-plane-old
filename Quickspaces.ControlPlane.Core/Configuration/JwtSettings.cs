namespace Quickspaces.ControlPlane.Core.Configuration;

/// <summary>
/// JWT configuration settings
/// </summary>
public class JwtSettings
{
    public string SigningKey { get; set; } = "quickspaces-default-dev-signing-key";
}
