using System;
using System.Threading.Tasks;
using FluentAssertions;
using Microsoft.AspNetCore.Http;
using Microsoft.AspNetCore.Mvc.ApiExplorer;
using Microsoft.AspNetCore.OpenApi;
using Microsoft.Extensions.Configuration;
using Microsoft.Extensions.DependencyInjection;
using Microsoft.OpenApi;
using Moq;
using Quickspaces.ControlPlane.Api;

namespace Quickspaces.ControlPlane.Tests;

public class BearerSecuritySchemeTransformerTests
{
    [Fact]
    public async Task TransformAsync_BuildsAbsoluteUrls_WhenHostIncludesPort()
    {
        var configuration = new ConfigurationBuilder().AddInMemoryCollection(new Dictionary<string, string?>
        {
            ["Authentication:OAuth:ClientId"] = "test-client-id",
            ["Authentication:OAuth:ClientSecret"] = "test-client-secret"
        }).Build();
        var httpContext = new DefaultHttpContext();
        httpContext.Request.Scheme = "https";
        httpContext.Request.Host = new HostString("api.example.com", 5001);

        var httpContextAccessor = new Mock<IHttpContextAccessor>();
        httpContextAccessor.SetupGet(x => x.HttpContext).Returns(httpContext);

        var transformer = new BearerSecuritySchemeTransformer(configuration, httpContextAccessor.Object);
        var document = new OpenApiDocument();
        var context = new OpenApiDocumentTransformerContext
        {
            DocumentName = "Default",
            DescriptionGroups = Array.Empty<ApiDescriptionGroup>(),
            ApplicationServices = new ServiceCollection().BuildServiceProvider()
        };

        await transformer.TransformAsync(document, context);

        document.Components.Should().NotBeNull();
        document.Components.SecuritySchemes.Should().ContainKey("OAuth2");

        var oauth2Scheme = document.Components.SecuritySchemes["OAuth2"] as OpenApiSecurityScheme;
        oauth2Scheme.Should().NotBeNull();

        var oauth2SchemeValue = oauth2Scheme!;
        oauth2SchemeValue.Flows.Should().NotBeNull();
        var authorizationCodeFlow = oauth2SchemeValue.Flows!.AuthorizationCode;
        authorizationCodeFlow.Should().NotBeNull();

        authorizationCodeFlow!.AuthorizationUrl!.ToString().Should().Be("https://api.example.com:5001/api/v1/auth/oauth/login");
        authorizationCodeFlow.TokenUrl!.ToString().Should().Be("https://api.example.com:5001/api/v1/auth/oauth/token");
    }

    [Fact]
    public async Task TransformAsync_DoesNotAddOAuthScheme_WhenOAuthNotConfigured()
    {
        var configuration = new ConfigurationBuilder().AddInMemoryCollection(new Dictionary<string, string?>
        {
            ["Authentication:OAuth:ClientId"] = string.Empty,
            ["Authentication:OAuth:ClientSecret"] = string.Empty
        }).Build();

        var httpContext = new DefaultHttpContext();
        httpContext.Request.Scheme = "https";
        httpContext.Request.Host = new HostString("api.example.com", 5001);

        var httpContextAccessor = new Mock<IHttpContextAccessor>();
        httpContextAccessor.SetupGet(x => x.HttpContext).Returns(httpContext);

        var transformer = new BearerSecuritySchemeTransformer(configuration, httpContextAccessor.Object);
        var document = new OpenApiDocument();
        var context = new OpenApiDocumentTransformerContext
        {
            DocumentName = "Default",
            DescriptionGroups = Array.Empty<ApiDescriptionGroup>(),
            ApplicationServices = new ServiceCollection().BuildServiceProvider()
        };

        await transformer.TransformAsync(document, context);

        document.Components.Should().NotBeNull();
        document.Components.SecuritySchemes.Should().ContainKey("Bearer");
        document.Components.SecuritySchemes.Should().NotContainKey("OAuth2");
    }
}
