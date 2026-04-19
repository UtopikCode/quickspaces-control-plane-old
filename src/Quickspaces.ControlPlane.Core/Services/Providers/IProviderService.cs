using Quickspaces.ControlPlane.Core.Configuration;

namespace Quickspaces.ControlPlane.Core.Services.Providers;

/// <summary>
/// Service for provider configuration.
/// </summary>
public interface IProviderService
{
    /// <summary>
    /// Get all configured providers.
    /// </summary>
    IEnumerable<ProviderConfig> GetAvailableProviders();

    /// <summary>
    /// Get a configured provider by key.
    /// </summary>
    ProviderConfig GetProvider(string provider);
}
