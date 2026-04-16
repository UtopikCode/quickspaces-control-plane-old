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

        // Get OAuth URLs from configuration
        // AuthorizationUrl points to our backend which handles redirect_uri calculation
        // TokenUrl points to our backend for secure client-secret exchange
        var gitHubAuthUrl = _configuration["Authentication:GitHub:AuthorizationUrl"] ?? "/api/v1/auth/github/login";
        var gitHubTokenUrl = _configuration["Authentication:GitHub:TokenUrl"] ?? "/api/v1/auth/github/token";

        // Bearer scheme for manual JWT token input
        var bearerScheme = new OpenApiSecurityScheme
        {
            Type = SecuritySchemeType.Http,
            Scheme = "bearer",
            BearerFormat = "JWT",
            In = ParameterLocation.Header,
            Description = "JWT Bearer token. Obtain one by logging in via OAuth or the /api/v1/auth endpoint."
        };
        document.Components.SecuritySchemes["Bearer"] = bearerScheme;

        // OAuth2 scheme for OAuth login button
        var oauth2Scheme = new OpenApiSecurityScheme
        {
            Type = SecuritySchemeType.OAuth2,
            Flows = new OpenApiOAuthFlows
            {
                AuthorizationCode = new OpenApiOAuthFlow
                {
                    AuthorizationUrl = new Uri(gitHubAuthUrl, UriKind.RelativeOrAbsolute),
                    TokenUrl = new Uri(gitHubTokenUrl, UriKind.RelativeOrAbsolute),
                    Scopes = new Dictionary<string, string>
                    {
                        { "user", "User profile information" },
                        { "repo", "Repository access" }
                    }
                }
            },
            Description = "OAuth2 authentication via GitHub"
        };
        document.Components.SecuritySchemes["OAuth2"] = oauth2Scheme;

        // Apply OAuth2 scheme to all operations
        // The OAuth2 token endpoint returns a JWT that should be used as Bearer token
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
