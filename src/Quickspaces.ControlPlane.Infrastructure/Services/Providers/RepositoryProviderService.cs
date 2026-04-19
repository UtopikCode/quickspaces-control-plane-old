using System;
using System.Collections.Generic;
using System.Linq;
using Microsoft.Extensions.Logging;
using Microsoft.Extensions.Options;
using Quickspaces.ControlPlane.Core.Configuration;
using Quickspaces.ControlPlane.Core.Services.Providers;

namespace Quickspaces.ControlPlane.Infrastructure.Services.Providers;

/// <summary>
/// Service for provider configuration.
/// </summary>
public class ProviderService : IProviderService
{
    private readonly ProvidersConfig _config;
    private readonly ILogger<ProviderService> _logger;

    /// <summary>
    /// Initializes a new instance of the <see cref="ProviderService"/> class.
    /// </summary>
    public ProviderService(
        IOptions<ProvidersConfig> config,
        ILogger<ProviderService> logger)
    {
        _config = config?.Value ?? new ProvidersConfig();
        _logger = logger ?? throw new ArgumentNullException(nameof(logger));
    }

    /// <inheritdoc />
    public IEnumerable<ProviderConfig> GetAvailableProviders()
    {
        return _config.Providers.Select(provider => CloneProviderConfig(provider.Key, provider.Value));
    }

    /// <inheritdoc />
    public ProviderConfig GetProvider(string provider)
    {
        if (!_config.Providers.TryGetValue(provider, out var config))
        {
            _logger.LogWarning("Repository provider not configured: {Provider}", provider);
            throw new ArgumentException($"Repository provider '{provider}' is not configured", nameof(provider));
        }

        return CloneProviderConfig(provider, config);
    }

    private static ProviderConfig CloneProviderConfig(string provider, ProviderConfig config)
    {
        var apiUrl = NormalizeApiUrl(config.ApiUrl);
        var repoListPath = NormalizeRepoListPath(config.RepoListPath);
        var repoListUrl = NormalizeRepoListUrl(config.RepoListUrl) ?? BuildRepoListUrl(apiUrl, repoListPath);

        return new ProviderConfig
        {
            Slug = string.IsNullOrWhiteSpace(config.Slug) ? provider : config.Slug,
            Name = config.Name,
            ApiUrl = apiUrl ?? string.Empty,
            RepositoryUrlTemplate = config.RepositoryUrlTemplate,
            AuthorizationUrl = config.AuthorizationUrl,
            TokenUrl = config.TokenUrl,
            RepoListUrl = repoListUrl,
            RepoListPath = repoListPath,
            Scope = config.Scope
        };
    }

    private static string? NormalizeApiUrl(string? apiUrl)
    {
        if (string.IsNullOrWhiteSpace(apiUrl))
        {
            return null;
        }

        return apiUrl.TrimEnd('/');
    }

    private static string? NormalizeRepoListPath(string? repoListPath)
    {
        if (string.IsNullOrWhiteSpace(repoListPath))
        {
            return null;
        }

        if (Uri.TryCreate(repoListPath, UriKind.Absolute, out _))
        {
            return null;
        }

        repoListPath = repoListPath.Trim();
        if (!repoListPath.StartsWith("/", StringComparison.Ordinal))
        {
            repoListPath = "/" + repoListPath;
        }

        return repoListPath;
    }

    private static string? NormalizeRepoListUrl(string? repoListUrl)
    {
        if (string.IsNullOrWhiteSpace(repoListUrl))
        {
            return null;
        }

        if (!Uri.TryCreate(repoListUrl, UriKind.Absolute, out var uri))
        {
            return null;
        }

        return uri.ToString().TrimEnd('/');
    }

    private static string? BuildRepoListUrl(string? apiUrl, string? repoListPath)
    {
        if (string.IsNullOrWhiteSpace(apiUrl) || string.IsNullOrWhiteSpace(repoListPath))
        {
            return null;
        }

        return apiUrl.TrimEnd('/') + repoListPath;
    }
}
