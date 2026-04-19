using System.Collections.Generic;
using System.IO;
using System.Text;
using FluentAssertions;
using Microsoft.Extensions.Configuration;
using Quickspaces.ControlPlane.Core.Configuration;
using Xunit;

namespace Quickspaces.ControlPlane.Tests;

public class ProvidersConfigBindingTests
{
    [Fact]
    public void ProviderListArray_BindsToListAndCanConvertToDictionary()
    {
        const string json = @"
        {
          ""Providers"": [
            {
              ""slug"": ""github"",
              ""name"": ""GitHub"",
              ""apiUrl"": ""https://api.github.com"",
              ""repoListPath"": ""/user/repos?per_page=100"",
              ""repositoryUrlTemplate"": ""https://github.com/{owner}/{repo}"",
              ""authorizationUrl"": ""https://github.com/login/oauth/authorize"",
              ""tokenUrl"": ""https://github.com/login/oauth/access_token"",
              ""scope"": [""repo""]
            },
            {
              ""slug"": ""gitlab"",
              ""name"": ""GitLab"",
              ""apiUrl"": ""https://gitlab.com/api/v4"",
              ""repoListPath"": ""/projects?membership=true&per_page=100"",
              ""repositoryUrlTemplate"": ""https://gitlab.com/{owner}/{repo}"",
              ""authorizationUrl"": ""https://gitlab.com/oauth/authorize"",
              ""tokenUrl"": ""https://gitlab.com/oauth/token"",
              ""scope"": [""read_user"", ""api""]
            }
          ]
        }
        ";

        var configuration = new ConfigurationBuilder()
            .AddJsonStream(new MemoryStream(Encoding.UTF8.GetBytes(json)))
            .Build();

        var providersSection = configuration.GetSection("Providers");
        var providerList = providersSection.Get<List<ProviderConfig>>();

        providerList.Should().NotBeNull();
        providerList.Should().HaveCount(2);
        providerList![0].Slug.Should().Be("github");
        providerList[0].Scope.Should().Be("repo");
        providerList[1].Slug.Should().Be("gitlab");
        providerList[1].Scope.Should().Be("read_user api");

        var providerDictionary = providerList.ToDictionary(p => p.Slug, p => p, System.StringComparer.OrdinalIgnoreCase);
        providerDictionary.Should().ContainKey("gitlab");
        providerDictionary["gitlab"].ApiUrl.Should().Be("https://gitlab.com/api/v4");
        providerDictionary["gitlab"].RepoListPath.Should().Be("/projects?membership=true&per_page=100");
    }
}
