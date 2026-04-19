using FluentAssertions;
using Microsoft.Extensions.Logging.Abstractions;
using Microsoft.Extensions.Options;
using Quickspaces.ControlPlane.Core.Configuration;
using Quickspaces.ControlPlane.Core.Services.Providers;
using Quickspaces.ControlPlane.Infrastructure.Services.Providers;

namespace Quickspaces.ControlPlane.Tests;

public class ProviderServiceTests
{
    [Fact]
    public void GetProvider_ReturnsNormalizedGitLabRepoListUrl_WhenRepoListPathConfigured()
    {
        var config = new ProvidersConfig
        {
            Providers = new Dictionary<string, ProviderConfig>
            {
                ["gitlab"] = new ProviderConfig
                {
                    Name = "GitLab",
                    Slug = "gitlab",
                    ApiUrl = "https://gitlab.com/api/v4/",
                    RepoListPath = "projects?membership=true&per_page=100",
                    RepositoryUrlTemplate = "https://gitlab.com/{owner}/{repo}",
                    AuthorizationUrl = "https://gitlab.com/oauth/authorize",
                    TokenUrl = "https://gitlab.com/oauth/token",
                    Scope = "read_user api"
                }
            }
        };

        var service = new ProviderService(Options.Create(config), NullLogger<ProviderService>.Instance);

        var provider = service.GetProvider("gitlab");

        provider.ApiUrl.Should().Be("https://gitlab.com/api/v4");
        provider.RepoListPath.Should().Be("/projects?membership=true&per_page=100");
        provider.RepoListUrl.Should().Be("https://gitlab.com/api/v4/projects?membership=true&per_page=100");
    }

    [Fact]
    public void GetProvider_ReturnsAbsoluteRepoListUrl_WhenRepoListUrlConfigured()
    {
        var config = new ProvidersConfig
        {
            Providers = new Dictionary<string, ProviderConfig>
            {
                ["gitlab"] = new ProviderConfig
                {
                    Name = "GitLab",
                    Slug = "gitlab",
                    ApiUrl = "https://gitlab.com/api/v4",
                    RepoListUrl = "https://gitlab.com/api/v4/projects?membership=true&per_page=100",
                    RepositoryUrlTemplate = "https://gitlab.com/{owner}/{repo}",
                    AuthorizationUrl = "https://gitlab.com/oauth/authorize",
                    TokenUrl = "https://gitlab.com/oauth/token",
                    Scope = "read_user api"
                }
            }
        };

        var service = new ProviderService(Options.Create(config), NullLogger<ProviderService>.Instance);

        var provider = service.GetProvider("gitlab");

        provider.ApiUrl.Should().Be("https://gitlab.com/api/v4");
        provider.RepoListPath.Should().BeNull();
        provider.RepoListUrl.Should().Be("https://gitlab.com/api/v4/projects?membership=true&per_page=100");
    }
}
