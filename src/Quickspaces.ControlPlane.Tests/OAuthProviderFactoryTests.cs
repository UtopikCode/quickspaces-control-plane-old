using System;
using System.Collections.Generic;
using FluentAssertions;
using Microsoft.Extensions.DependencyInjection;
using Microsoft.Extensions.Logging.Abstractions;
using Microsoft.Extensions.Options;
using Moq;
using Quickspaces.ControlPlane.Core.Configuration;
using Quickspaces.ControlPlane.Core.Services.Auth;
using Quickspaces.ControlPlane.Infrastructure.Services.Auth;
using Xunit;

namespace Quickspaces.ControlPlane.Tests;

public class OAuthProviderFactoryTests
{
    [Fact]
    public void GetProvider_ShouldFindProvider_IgnoringCase()
    {
        var config = new OAuthProvidersConfig
        {
            Providers = new Dictionary<string, OAuthProviderConfig>(StringComparer.OrdinalIgnoreCase)
            {
                ["GitHub"] = new OAuthProviderConfig
                {
                    ClientId = "id",
                    ClientSecret = "secret",
                    AuthorizationUrl = "https://github.com/login/oauth/authorize",
                    TokenUrl = "https://github.com/login/oauth/access_token",
                    UserUrl = "https://api.github.com/user"
                }
            }
        };

        var options = Options.Create(config);
        var httpClientFactoryMock = new Mock<IHttpClientFactory>();
        var loggerFactory = NullLoggerFactory.Instance;

        var factory = new OAuthProviderFactory(options, httpClientFactoryMock.Object, loggerFactory);

        var provider = factory.GetProvider("github");

        provider.Should().NotBeNull();
    }

    [Fact]
    public void GetProvider_ShouldThrow_WhenProviderNotConfigured()
    {
        var config = new OAuthProvidersConfig();
        var options = Options.Create(config);
        var httpClientFactoryMock = new Mock<IHttpClientFactory>();
        var loggerFactory = NullLoggerFactory.Instance;

        var factory = new OAuthProviderFactory(options, httpClientFactoryMock.Object, loggerFactory);

        Action act = () => factory.GetProvider("github");

        act.Should().Throw<ArgumentException>().WithMessage("Provider 'github' is not configured or not found*");
    }
}
