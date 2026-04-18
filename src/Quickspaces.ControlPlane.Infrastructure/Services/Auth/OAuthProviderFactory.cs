using Microsoft.Extensions.Logging;
using Microsoft.Extensions.Options;
using Quickspaces.ControlPlane.Core.Configuration;
using System.Linq;
using Quickspaces.ControlPlane.Core.Dtos.Auth;
using Quickspaces.ControlPlane.Core.Services.Auth;

namespace Quickspaces.ControlPlane.Infrastructure.Services.Auth;

/// <summary>
/// Factory for creating OAuth2 providers based on configuration
/// </summary>
public interface IOAuthProviderFactory
{
    /// <summary>
    /// Get a provider by name
    /// </summary>
    IOAuthProvider GetProvider(string providerName);

    /// <summary>
    /// Get all configured provider names
    /// </summary>
    IEnumerable<string> GetAvailableProviders();

    /// <summary>
    /// Get metadata for all configured providers.
    /// </summary>
    IEnumerable<AuthProviderInfo> GetAvailableProvidersWithDetails();
}

/// <summary>
/// Implementation of OAuth2 provider factory
/// </summary>
public class OAuthProviderFactory : IOAuthProviderFactory
{
    private readonly OAuthProvidersConfig _config;
    private readonly IHttpClientFactory _httpClientFactory;
    private readonly ILoggerFactory _loggerFactory;
    private readonly Dictionary<string, IOAuthProvider> _providers;

    /// <summary>
    /// Initializes a new instance of the <see cref="OAuthProviderFactory"/> class.
    /// </summary>
    public OAuthProviderFactory(
        IOptions<OAuthProvidersConfig> config,
        IHttpClientFactory httpClientFactory,
        ILoggerFactory loggerFactory)
    {
        _config = config?.Value ?? new OAuthProvidersConfig();
        _httpClientFactory = httpClientFactory;
        _loggerFactory = loggerFactory;
        _providers = new Dictionary<string, IOAuthProvider>(StringComparer.OrdinalIgnoreCase);

        // Initialize all configured providers
        foreach (var (providerName, providerConfig) in _config.Providers)
        {
            if (ValidateProviderConfig(providerName, providerConfig))
            {
                _providers[providerName] = CreateProvider(providerName, providerConfig);
            }
        }
    }

    /// <summary>
    /// Gets a provider by name.
    /// </summary>
    public IOAuthProvider GetProvider(string providerName)
    {
        if (!_providers.TryGetValue(providerName, out var provider))
        {
            throw new ArgumentException($"Provider '{providerName}' is not configured or not found", nameof(providerName));
        }
        return provider;
    }

    /// <summary>
    /// Gets all available provider names.
    /// </summary>
    public IEnumerable<string> GetAvailableProviders() => _providers.Keys;

    /// <summary>
    /// Gets metadata for all configured providers.
    /// </summary>
    public IEnumerable<AuthProviderInfo> GetAvailableProvidersWithDetails()
    {
        return _config.Providers.Select(provider => new AuthProviderInfo
        {
            Provider = provider.Key,
            Name = provider.Key,
            AuthorizationUrl = provider.Value.AuthorizationUrl,
            TokenUrl = provider.Value.TokenUrl,
            UserUrl = provider.Value.UserUrl,
            ApiUrl = provider.Value.UserUrl
        });
    }

    private IOAuthProvider CreateProvider(string providerName, OAuthProviderConfig config)
    {
        var logger = _loggerFactory.CreateLogger<GenericOAuth2Provider>();
        return new GenericOAuth2Provider(
            providerName,
            config.ClientId,
            config.ClientSecret,
            config.AuthorizationUrl,
            config.TokenUrl,
            config.UserUrl,
            config.Scope,
            _httpClientFactory,
            logger,
            config.UserIdPath,
            config.UserLoginPath,
            config.UserNamePath,
            config.UserEmailPath);
    }

    private bool ValidateProviderConfig(string providerName, OAuthProviderConfig config)
    {
        if (string.IsNullOrWhiteSpace(config.ClientId))
        {
            throw new InvalidOperationException($"Provider '{providerName}' ClientId is not configured");
        }
        if (string.IsNullOrWhiteSpace(config.ClientSecret))
        {
            throw new InvalidOperationException($"Provider '{providerName}' ClientSecret is not configured");
        }
        if (string.IsNullOrWhiteSpace(config.AuthorizationUrl))
        {
            throw new InvalidOperationException($"Provider '{providerName}' AuthorizationUrl is not configured");
        }
        if (string.IsNullOrWhiteSpace(config.TokenUrl))
        {
            throw new InvalidOperationException($"Provider '{providerName}' TokenUrl is not configured");
        }
        if (string.IsNullOrWhiteSpace(config.UserUrl))
        {
            throw new InvalidOperationException($"Provider '{providerName}' UserUrl is not configured");
        }
        return true;
    }
}
