using System;
using System.Collections.Generic;
using System.Threading;
using System.Threading.Tasks;
using Microsoft.AspNetCore.OpenApi;
using Microsoft.Extensions.Configuration;
using Microsoft.OpenApi;

namespace Quickspaces.ControlPlane.Api;

internal sealed class BearerSecuritySchemeTransformer : IOpenApiDocumentTransformer
{
    private readonly IConfiguration _configuration;

    public BearerSecuritySchemeTransformer(IConfiguration configuration)
    {
        _configuration = configuration ?? throw new ArgumentNullException(nameof(configuration));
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
            Description = "JWT Bearer token from GitHub App authentication."
        };
        document.Components.SecuritySchemes["Bearer"] = bearerScheme;

        // OAuth2 scheme for GitHub OAuth App flow
        var oauth2Scheme = new OpenApiSecurityScheme
        {
            Type = SecuritySchemeType.OAuth2,
            Flows = new OpenApiOAuthFlows
            {
                AuthorizationCode = new OpenApiOAuthFlow
                {
                    AuthorizationUrl = new Uri("/api/v1/auth/github-app/login", UriKind.Relative),
                    TokenUrl = new Uri("/api/v1/auth/github/token", UriKind.Relative),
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

        // Apply OAuth2 scheme to all operations
        var oauth2Reference = new OpenApiSecuritySchemeReference("OAuth2", document, null);
        var oauth2Requirement = new OpenApiSecurityRequirement
        {
            [oauth2Reference] = new List<string> { "user", "repo" }
        };

        document.Security ??= new List<OpenApiSecurityRequirement>();
        document.Security.Add(oauth2Requirement);

        if (document.Paths is not null)
        {
            foreach (var path in document.Paths.Values)
            {
                if (path.Operations is not null)
                {
                    foreach (var operation in path.Operations.Values)
                    {
                        operation.Security ??= new List<OpenApiSecurityRequirement>();
                        operation.Security.Add(oauth2Requirement);
                    }
                }
            }
        }

        return Task.CompletedTask;
    }
}
