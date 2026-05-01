using FluentAssertions;
using Microsoft.AspNetCore.Http;
using Microsoft.AspNetCore.Mvc;
using Microsoft.AspNetCore.Mvc.Routing;
using Microsoft.Extensions.Caching.Memory;
using Microsoft.Extensions.Logging;
using Microsoft.Extensions.Options;
using Moq;
using Quickspaces.ControlPlane.Api.Controllers;
using Quickspaces.ControlPlane.Core.Configuration;
using Quickspaces.ControlPlane.Core.Dtos;
using Quickspaces.ControlPlane.Core.Dtos.Auth;
using Quickspaces.ControlPlane.Core.Services.Auth;

namespace Quickspaces.ControlPlane.Tests;

public class AuthControllerTests
{
    [Fact]
    public void Login_Allows_TrustedRedirectHost_FromConfiguration()
    {
        var authService = new Mock<IAuthService>(MockBehavior.Strict);
        var providerUrlCalled = false;

        authService
            .Setup(x => x.GetProviderAuthUrl(It.IsAny<string>(), It.IsAny<string>(), null, null, null))
            .Callback(() => providerUrlCalled = true)
            .Returns("https://github.com/login/oauth/authorize?client_id=my-github-app-client-id");

        var logger = Mock.Of<ILogger<AuthController>>();
        var memoryCache = new MemoryCache(new MemoryCacheOptions());

        var controller = new AuthController(authService.Object, logger, memoryCache, Options.Create(new OAuthSettings()))
        {
            ControllerContext = new ControllerContext
            {
                HttpContext = new DefaultHttpContext()
            }
        };

        controller.ControllerContext.HttpContext.Request.Scheme = "https";
        controller.ControllerContext.HttpContext.Request.Host = new HostString("api.example.com");
        controller.ControllerContext.HttpContext.Request.Path = "/api/v1/auth/oauth/login";

        var urlHelper = new Mock<IUrlHelper>();
        urlHelper
            .Setup(x => x.Action(It.IsAny<UrlActionContext>()))
            .Returns("https://api.example.com/api/v1/auth/oauth/callback");
        controller.Url = urlHelper.Object;

        var result = controller.Login(null, null, "vscode://utopikcode.quickspaces/callback", "external-state", null);

        authService.Verify(x => x.GetProviderAuthUrl(It.IsAny<string>(), It.IsAny<string>(), null, null, null), Times.Once);
        providerUrlCalled.Should().BeTrue();
        result.Should().BeOfType<RedirectResult>();
    }

    [Fact]
    public void Login_Rejects_UntrustedRedirectHost()
    {
        var authService = new Mock<IAuthService>(MockBehavior.Strict);
        var logger = Mock.Of<ILogger<AuthController>>();
        var memoryCache = new MemoryCache(new MemoryCacheOptions());

        var controller = new AuthController(authService.Object, logger, memoryCache, Options.Create(new OAuthSettings()))
        {
            ControllerContext = new ControllerContext
            {
                HttpContext = new DefaultHttpContext()
            }
        };

        controller.ControllerContext.HttpContext.Request.Scheme = "https";
        controller.ControllerContext.HttpContext.Request.Host = new HostString("api.example.com");

        var result = controller.Login(null, null, "https://evil.example.com/callback", "external-state", null);

        result.Should().BeOfType<BadRequestObjectResult>();

        var badRequest = result as BadRequestObjectResult;
        badRequest.Should().NotBeNull();
        badRequest!.Value.Should().BeOfType<ErrorResponse>();

        var errorResponse = badRequest.Value as ErrorResponse;
        errorResponse!.Error.Should().Be("invalid_redirect_uri");
        errorResponse.Code.Should().Be(StatusCodes.Status400BadRequest);
        errorResponse.Message.Should().Be("Redirect URI must be from a trusted domain");
    }

    [Fact]
    public void Login_WithTrustedRedirectUri_SetsExternalRedirectCookies()
    {
        var authService = new Mock<IAuthService>(MockBehavior.Strict);
        authService
            .Setup(x => x.GetProviderAuthUrl(It.IsAny<string>(), It.IsAny<string>(), null, null, null))
            .Returns("https://github.com/login/oauth/authorize?client_id=my-github-app-client-id");

        var logger = Mock.Of<ILogger<AuthController>>();
        var memoryCache = new MemoryCache(new MemoryCacheOptions());

        var controller = new AuthController(authService.Object, logger, memoryCache, Options.Create(new OAuthSettings()))
        {
            ControllerContext = new ControllerContext
            {
                HttpContext = new DefaultHttpContext()
            }
        };

        controller.ControllerContext.HttpContext.Request.Scheme = "https";
        controller.ControllerContext.HttpContext.Request.Host = new HostString("api.example.com");

        var urlHelper = new Mock<IUrlHelper>();
        urlHelper
            .Setup(x => x.Action(It.IsAny<UrlActionContext>()))
            .Returns("https://api.example.com/api/v1/auth/oauth/callback");
        controller.Url = urlHelper.Object;

        var result = controller.Login(null, null, "vscode://utopikcode.quickspaces/callback", "external-state", null);

        authService.Verify(x => x.GetProviderAuthUrl(It.IsAny<string>(), It.IsAny<string>(), null, null, null), Times.Once);
        result.Should().BeOfType<RedirectResult>();

        var setCookieHeaders = controller.ControllerContext.HttpContext.Response.Headers["Set-Cookie"].ToString();
        setCookieHeaders.Should().Contain("oauth_external_state_oauth=");
        setCookieHeaders.Should().Contain("oauth_external_redirect_oauth=");
    }

    [Fact]
    public async Task ExchangeOAuthToken_ReturnsBadRequest_WhenAccessTokenMissing()
    {
        var authService = new Mock<IAuthService>(MockBehavior.Strict);
        var logger = Mock.Of<ILogger<AuthController>>();
        var memoryCache = new MemoryCache(new MemoryCacheOptions());

        var controller = new AuthController(authService.Object, logger, memoryCache, Options.Create(new OAuthSettings()));
        controller.ControllerContext = new ControllerContext
        {
            HttpContext = new DefaultHttpContext()
        };

        var result = await controller.ExchangeOAuthToken(new AuthController.OAuthTokenExchangeRequest(), CancellationToken.None);

        result.Should().BeOfType<BadRequestObjectResult>();
        var badRequest = result as BadRequestObjectResult;
        badRequest.Should().NotBeNull();
        badRequest!.Value.Should().BeOfType<ErrorResponse>();

        var errorResponse = badRequest.Value as ErrorResponse;
        errorResponse!.Error.Should().Be("invalid_token");
        errorResponse.Code.Should().Be(StatusCodes.Status400BadRequest);
        errorResponse.Message.Should().Be("Access token not provided");
    }

    [Fact]
    public async Task ExchangeOAuthToken_WithAuthorizationHeader_ReturnsControlPlaneToken()
    {
        var authService = new Mock<IAuthService>(MockBehavior.Strict);
        authService
            .Setup(x => x.ExchangeAccessTokenAsync("github-token", It.IsAny<CancellationToken>()))
            .ReturnsAsync(new OAuthCallbackResponse
            {
                Token = "control-plane-jwt",
                Provider = "github",
                Username = "testuser",
                ProviderUserId = "12345",
                ExpiresAt = DateTime.UtcNow.AddHours(1)
            });

        var logger = Mock.Of<ILogger<AuthController>>();
        var memoryCache = new MemoryCache(new MemoryCacheOptions());

        var controller = new AuthController(authService.Object, logger, memoryCache, Options.Create(new OAuthSettings()));
        controller.ControllerContext = new ControllerContext
        {
            HttpContext = new DefaultHttpContext()
        };
        controller.ControllerContext.HttpContext.Request.Headers["Authorization"] = "Bearer github-token";

        var result = await controller.ExchangeOAuthToken(new AuthController.OAuthTokenExchangeRequest(), CancellationToken.None);

        result.Should().BeOfType<OkObjectResult>();
        var okResult = result as OkObjectResult;
        okResult.Should().NotBeNull();
        var response = okResult!.Value!;
        var tokenProperty = response.GetType().GetProperty("access_token");
        var typeProperty = response.GetType().GetProperty("token_type");

        tokenProperty.Should().NotBeNull();
        typeProperty.Should().NotBeNull();
        tokenProperty!.GetValue(response)?.Should().Be("control-plane-jwt");
        typeProperty!.GetValue(response)?.Should().Be("Bearer");

        authService.Verify(x => x.ExchangeAccessTokenAsync("github-token", It.IsAny<CancellationToken>()), Times.Once);
    }
}
