using System;
using System.Collections.Generic;
using System.Threading;
using System.Threading.Tasks;
using Microsoft.AspNetCore.Http;
using Microsoft.AspNetCore.OpenApi;
using Microsoft.Extensions.Configuration;
using Microsoft.OpenApi;

namespace Quickspaces.ControlPlane.Api;

internal sealed class BearerSecuritySchemeTransformer : IOpenApiDocumentTransformer
{
    private readonly IConfiguration _configuration;
    private readonly IHttpContextAccessor _httpContextAccessor;

    public BearerSecuritySchemeTransformer(IConfiguration configuration, IHttpContextAccessor httpContextAccessor)
    {
        _configuration = configuration ?? throw new ArgumentNullException(nameof(configuration));
        _httpContextAccessor = httpContextAccessor ?? throw new ArgumentNullException(nameof(httpContextAccessor));
    }

    public Task TransformAsync(OpenApiDocument document, OpenApiDocumentTransformerContext context, CancellationToken cancellationToken = default)
    {
        document.Components ??= new OpenApiComponents();
        document.Components.SecuritySchemes ??= new Dictionary<string, IOpenApiSecurityScheme>();

        // Bearer scheme for manual JWT token input
        var bearerScheme = new OpenApiSecurityScheme
        {
            Type = SecuritySchemeType.Http,
            Scheme = "bearer",
            BearerFormat = "JWT",
            In = ParameterLocation.Header,
            Description = "JWT Bearer token from OAuth authentication."
        };
        document.Components.SecuritySchemes["Bearer"] = bearerScheme;

        var bearerReference = new OpenApiSecuritySchemeReference("Bearer", document, null);
        var bearerRequirement = new OpenApiSecurityRequirement
        {
            [bearerReference] = new List<string>()
        };

        var oAuthClientId = _configuration["Authentication:OAuth:ClientId"];
        var oAuthClientSecret = _configuration["Authentication:OAuth:ClientSecret"];
        var isOAuthConfigured = !string.IsNullOrWhiteSpace(oAuthClientId) && !string.IsNullOrWhiteSpace(oAuthClientSecret);

        OpenApiSecurityRequirement? oauth2Requirement = null;
        if (isOAuthConfigured)
        {
            var authorizationUrl = BuildAbsoluteUrl("/api/v1/auth/oauth/login");
            var tokenUrl = BuildAbsoluteUrl("/api/v1/auth/oauth/token");

            // OAuth2 scheme for OAuth authorization flow
            var oauth2Scheme = new OpenApiSecurityScheme
            {
                Type = SecuritySchemeType.OAuth2,
                Flows = new OpenApiOAuthFlows
                {
                    AuthorizationCode = new OpenApiOAuthFlow
                    {
                        AuthorizationUrl = new Uri(authorizationUrl, UriKind.Absolute),
                        TokenUrl = new Uri(tokenUrl, UriKind.Absolute),
                        Scopes = new Dictionary<string, string>
                        {
                            { "user", "User profile information" },
                            { "repo", "Repository access" }
                        }
                    }
                },
                Description = "GitHub OAuth App authorization. Click 'Authorize' to sign in with GitHub and get a token."
            };
            document.Components.SecuritySchemes["OAuth2"] = oauth2Scheme;

            oauth2Requirement = new OpenApiSecurityRequirement
            {
                [new OpenApiSecuritySchemeReference("OAuth2", document, null)] = new List<string> { "user", "repo" }
            };
        }

        document.Security ??= new List<OpenApiSecurityRequirement>();
        document.Security.Add(bearerRequirement);
        if (oauth2Requirement is not null)
        {
            document.Security.Add(oauth2Requirement);
        }

        if (document.Paths is not null)
        {
            foreach (var path in document.Paths.Values)
            {
                if (path.Operations is not null)
                {
                    foreach (var operation in path.Operations.Values)
                    {
                        operation.Security ??= new List<OpenApiSecurityRequirement>();
                        operation.Security.Add(bearerRequirement);
                        if (oauth2Requirement is not null)
                        {
                            operation.Security.Add(oauth2Requirement);
                        }
                    }
                }
            }
        }

        return Task.CompletedTask;
    }

    private string BuildAbsoluteUrl(string relativePath)
    {
        var httpContext = _httpContextAccessor.HttpContext;
        if (httpContext?.Request is not { Scheme: { } scheme, Host: { } host } request)
        {
            return new Uri(new Uri("http://localhost"), NormalizePath(relativePath)).ToString();
        }

        if (string.IsNullOrWhiteSpace(host.Host))
        {
            return new Uri(new Uri("http://localhost"), NormalizePath(relativePath)).ToString();
        }

        var uriBuilder = new UriBuilder
        {
            Scheme = scheme,
            Host = host.Host,
            Path = NormalizePath(relativePath)
        };

        if (host.Port.HasValue)
        {
            uriBuilder.Port = host.Port.Value;
        }

        return uriBuilder.Uri.ToString();
    }

    private static string NormalizePath(string relativePath)
    {
        if (string.IsNullOrEmpty(relativePath))
        {
            return "/";
        }

        return relativePath.StartsWith("/") ? relativePath : "/" + relativePath;
    }
}
