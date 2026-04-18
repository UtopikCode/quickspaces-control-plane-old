using Quickspaces.ControlPlane.Core.Configuration;

namespace Quickspaces.ControlPlane.Core.Services.RepositoryProvider;

/// <summary>
/// Service for repository provider configuration.
/// </summary>
public interface IRepositoryProviderService
{
    /// <summary>
    /// Get all configured repository providers.
    /// </summary>
    IEnumerable<RepositoryProviderConfig> GetAvailableProviders();

    /// <summary>
    /// Get a configured repository provider by key.
    /// </summary>
    RepositoryProviderConfig GetProvider(string provider);
}
