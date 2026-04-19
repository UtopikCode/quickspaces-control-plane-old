using System;
using System.Collections.Generic;
using System.Linq;
using Microsoft.Extensions.Logging;
using Microsoft.Extensions.Options;
using Quickspaces.ControlPlane.Core.Configuration;
using Quickspaces.ControlPlane.Core.Services.RepositoryProvider;

namespace Quickspaces.ControlPlane.Infrastructure.Services.RepositoryProvider;

/// <summary>
/// Service for repository provider configuration.
/// </summary>
public class RepositoryProviderService : IRepositoryProviderService
{
    private readonly RepositoryProvidersConfig _config;
    private readonly ILogger<RepositoryProviderService> _logger;

    /// <summary>
    /// Initializes a new instance of the <see cref="RepositoryProviderService"/> class.
    /// </summary>
    public RepositoryProviderService(
        IOptions<RepositoryProvidersConfig> config,
        ILogger<RepositoryProviderService> logger)
    {
        _config = config?.Value ?? new RepositoryProvidersConfig();
        _logger = logger ?? throw new ArgumentNullException(nameof(logger));
    }

    /// <inheritdoc />
    public IEnumerable<RepositoryProviderConfig> GetAvailableProviders()
    {
        return _config.Providers.Select(provider => CloneProviderConfig(provider.Key, provider.Value));
    }

    /// <inheritdoc />
    public RepositoryProviderConfig GetProvider(string provider)
    {
        if (!_config.Providers.TryGetValue(provider, out var config))
        {
            _logger.LogWarning("Repository provider not configured: {Provider}", provider);
            throw new ArgumentException($"Repository provider '{provider}' is not configured", nameof(provider));
        }

        return CloneProviderConfig(provider, config);
    }

    private static RepositoryProviderConfig CloneProviderConfig(string provider, RepositoryProviderConfig config)
    {
        return new RepositoryProviderConfig
        {
            Slug = string.IsNullOrWhiteSpace(config.Slug) ? provider : config.Slug,
            Name = config.Name,
            ApiUrl = config.ApiUrl,
            RepositoryUrlTemplate = config.RepositoryUrlTemplate,
            AuthorizationUrl = config.AuthorizationUrl,
            TokenUrl = config.TokenUrl,
            RepoListUrl = config.RepoListUrl,
            RepoListPath = config.RepoListPath,
            Scope = config.Scope
        };
    }
}
