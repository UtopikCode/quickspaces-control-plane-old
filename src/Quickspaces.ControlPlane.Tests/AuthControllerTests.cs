using FluentAssertions;
using Microsoft.AspNetCore.Http;
using Microsoft.AspNetCore.Mvc;
using Microsoft.AspNetCore.Mvc.Routing;
using Microsoft.Extensions.Caching.Memory;
using Microsoft.Extensions.Logging;
using Moq;
using Quickspaces.ControlPlane.Api.Controllers;
using Quickspaces.ControlPlane.Core.Dtos;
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
            .Setup(x => x.GetProviderAuthUrl("github-app", It.IsAny<string>(), It.IsAny<string>(), null, null))
            .Callback(() => providerUrlCalled = true)
            .Returns("https://github.com/apps/my-github-app/installations/new");

        var logger = Mock.Of<ILogger<AuthController>>();
        var memoryCache = new MemoryCache(new MemoryCacheOptions());

        var controller = new AuthController(authService.Object, logger, memoryCache)
        {
            ControllerContext = new ControllerContext
            {
                HttpContext = new DefaultHttpContext()
            }
        };

        controller.ControllerContext.HttpContext.Request.Scheme = "https";
        controller.ControllerContext.HttpContext.Request.Host = new HostString("api.example.com");
        controller.ControllerContext.HttpContext.Request.Path = "/api/v1/auth/github-app/login";

        var urlHelper = new Mock<IUrlHelper>();
        urlHelper
            .Setup(x => x.Action(It.IsAny<UrlActionContext>()))
            .Returns("https://api.example.com/api/v1/auth/github/callback");
        controller.Url = urlHelper.Object;

        var result = controller.Login(null, null, "vscode://utopikcode.quickspaces/callback", "external-state", null);

        authService.Verify(x => x.GetProviderAuthUrl("github-app", It.IsAny<string>(), It.IsAny<string>(), null, null), Times.Once);
        providerUrlCalled.Should().BeTrue();
        result.Should().BeOfType<RedirectResult>();
    }

    [Fact]
    public void Login_Rejects_UntrustedRedirectHost()
    {
        var authService = new Mock<IAuthService>(MockBehavior.Strict);
        var logger = Mock.Of<ILogger<AuthController>>();
        var memoryCache = new MemoryCache(new MemoryCacheOptions());

        var controller = new AuthController(authService.Object, logger, memoryCache)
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
}
