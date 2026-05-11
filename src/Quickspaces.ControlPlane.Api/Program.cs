using System.Linq;
using System.Text;
using Microsoft.AspNetCore.Authentication;
using Microsoft.AspNetCore.Authentication.JwtBearer;
using Microsoft.AspNetCore.Builder;
using Microsoft.AspNetCore.Hosting;
using Microsoft.AspNetCore.Http;
using Microsoft.AspNetCore.OpenApi;
using Microsoft.EntityFrameworkCore;
using Microsoft.Extensions.DependencyInjection;
using Microsoft.Extensions.Hosting;
using Microsoft.IdentityModel.Tokens;
using Quickspaces.ControlPlane.Api;
using Quickspaces.ControlPlane.Api.Services;
using Quickspaces.ControlPlane.Core.Configuration;
using Quickspaces.ControlPlane.Core.Services.Auth;
using Quickspaces.ControlPlane.Core.Services.Event;
using Quickspaces.ControlPlane.Core.Services.Health;
using Quickspaces.ControlPlane.Core.Services.Identity;
using Quickspaces.ControlPlane.Core.Services.Runner;
using Quickspaces.ControlPlane.Core.Services.Workspace;
using Quickspaces.ControlPlane.Infrastructure;
using Quickspaces.ControlPlane.Infrastructure.Data;
using Quickspaces.ControlPlane.Infrastructure.Extensions;
using Quickspaces.ControlPlane.Infrastructure.Services.Auth;
using Quickspaces.ControlPlane.Infrastructure.Services.Event;
using Quickspaces.ControlPlane.Infrastructure.Services.Health;
using Quickspaces.ControlPlane.Infrastructure.Services.Runner;
using Quickspaces.ControlPlane.Infrastructure.Services.Workspace;
using Scalar.AspNetCore;

var builder = WebApplication.CreateBuilder(new WebApplicationOptions
{
    Args = args,
    ContentRootPath = AppContext.BaseDirectory
});

var isOpenApiMode = builder.Environment.IsEnvironment("OpenApi");

// Core services
builder.Services.AddControllers();
builder.Services.AddEndpointsApiExplorer();
builder.Services.AddSwaggerGen();
builder.Services.AddDataProtection();
builder.Services.AddMemoryCache();

// Authentication configuration
var jwtSettings = builder.Configuration.GetSection("Authentication:Jwt").Get<JwtSettings>() ?? new JwtSettings();

if (string.IsNullOrWhiteSpace(jwtSettings.SigningKey))
{
    throw new InvalidOperationException("JWT signing key is not configured. Set Authentication:Jwt:SigningKey.");
}

if (string.IsNullOrWhiteSpace(jwtSettings.Issuer))
{
    throw new InvalidOperationException("JWT issuer is not configured. Set Authentication:Jwt:Issuer.");
}

if (string.IsNullOrWhiteSpace(jwtSettings.Audience))
{
    throw new InvalidOperationException("JWT audience is not configured. Set Authentication:Jwt:Audience.");
}

builder.Services.AddAuthentication(options =>
{
    options.DefaultScheme = "SmartBearer";
    options.DefaultAuthenticateScheme = "SmartBearer";
    options.DefaultChallengeScheme = "SmartBearer";
})
.AddPolicyScheme("SmartBearer", "JWT or GitHub bearer token", options =>
{
    options.ForwardDefaultSelector = context =>
    {
        var authorization = context.Request.Headers["Authorization"].FirstOrDefault();
        if (string.IsNullOrWhiteSpace(authorization) || !authorization.StartsWith("Bearer ", StringComparison.OrdinalIgnoreCase))
        {
            return JwtBearerDefaults.AuthenticationScheme;
        }

        var token = authorization["Bearer ".Length..].Trim();
        return token.Count(c => c == '.') == 2
            ? JwtBearerDefaults.AuthenticationScheme
            : "GitHubBearer";
    };
})
.AddJwtBearer(options =>
{
    options.SaveToken = true;
    options.RequireHttpsMetadata = !builder.Environment.IsDevelopment();
    options.TokenValidationParameters = new TokenValidationParameters
    {
        ValidateIssuer = true,
        ValidIssuer = jwtSettings.Issuer,
        ValidateAudience = true,
        ValidAudience = jwtSettings.Audience,
        ValidateLifetime = true,
        RequireExpirationTime = true,
        ClockSkew = TimeSpan.FromMinutes(2),
        ValidateIssuerSigningKey = true,
        IssuerSigningKey = new SymmetricSecurityKey(Encoding.UTF8.GetBytes(jwtSettings.SigningKey))
    };
})
.AddScheme<AuthenticationSchemeOptions, GitHubBearerAuthenticationHandler>("GitHubBearer", _ => { });

builder.Services.AddAuthorization();
builder.Services.AddHttpContextAccessor();
builder.Services.AddScoped<IUserContext, UserContext>();

builder.Services.AddSingleton<IOpenApiDocumentTransformer, BearerSecuritySchemeTransformer>();

// Options binding
builder.Services
    .Configure<OAuthSettings>(builder.Configuration.GetSection("Authentication:OAuth"))
    .Configure<JwtSettings>(builder.Configuration.GetSection("Authentication:Jwt"))
    .Configure<RunnerApiSettings>(builder.Configuration.GetSection("Execution:RunnerApi"));

// HTTP clients
builder.Services.AddHttpClient("GitHub", client =>
{
    client.BaseAddress = new Uri("https://api.github.com/");
    client.DefaultRequestHeaders.UserAgent.ParseAdd("QuickspacesControlPlane/1.0");
    client.DefaultRequestHeaders.Accept.ParseAdd("application/vnd.github+json");
});

var runnerApiSettings = builder.Configuration.GetSection("Execution:RunnerApi").Get<RunnerApiSettings>() ?? new RunnerApiSettings();

if (string.IsNullOrWhiteSpace(runnerApiSettings.BaseUrl))
{
    throw new InvalidOperationException("Runner API base URL is not configured. Set Execution:RunnerApi:BaseUrl.");
}

if (string.IsNullOrWhiteSpace(runnerApiSettings.ServiceToken))
{
    throw new InvalidOperationException("Runner API service token is not configured. Set Execution:RunnerApi:ServiceToken.");
}

builder.Services.AddSingleton<IRunnerAuthenticationProvider, StaticRunnerAuthenticationProvider>();

builder.Services.AddHttpClient<IRunnerClient, RunnerHttpClient>(client =>
{
    client.BaseAddress = new Uri(runnerApiSettings.BaseUrl);
    client.Timeout = TimeSpan.FromSeconds(runnerApiSettings.TimeoutSeconds);
    client.DefaultRequestHeaders.Accept.ParseAdd("application/json");
});

// Session and caching
builder.Services.AddDistributedMemoryCache();

builder.Services.AddSession(options =>
{
    options.IdleTimeout = TimeSpan.FromMinutes(30);
    options.Cookie.HttpOnly = true;
    options.Cookie.IsEssential = true;
    options.Cookie.SameSite = SameSiteMode.None;
    options.Cookie.SecurePolicy = CookieSecurePolicy.Always;
});

// Database and health
if (!isOpenApiMode)
{
    builder.Services.AddDatabase(builder.Configuration);
    builder.Services.AddHealthChecks()
        .AddDbContextCheck<ControlPlaneDbContext>();
}
else
{
    builder.Services.AddHealthChecks();
}

// Application services
builder.Services.AddScoped<IHealthService, HealthService>();
builder.Services.AddScoped<IAuthService, AuthService>();
builder.Services.AddScoped<IWorkspaceService, WorkspaceService>();
builder.Services.AddScoped<IWorkspaceLifecycleService, WorkspaceLifecycleService>();
builder.Services.AddScoped<IWorkspaceExecutionAdapter, RunnerHttpExecutionAdapter>();
builder.Services.AddScoped<IRunnerService, RunnerService>();
builder.Services.AddScoped<IEventService, EventService>();

var app = builder.Build();

if (!isOpenApiMode)
{
    using var scope = app.Services.CreateScope();
    var dbContext = scope.ServiceProvider.GetRequiredService<ControlPlaneDbContext>();
    await dbContext.Database.MigrateAsync();
}

// HTTP request pipeline
app.UseRouting();
app.UseSession();
app.UseAuthentication();
app.UseAuthorization();

app.UseSwagger(options =>
{
    options.RouteTemplate = "openapi/{documentName}.json";
});

if (app.Environment.IsDevelopment())
{
    var oauthClientId = app.Configuration["Authentication:OAuth:ClientId"] ?? "empty";
    var oauthClientSecret = app.Configuration["Authentication:OAuth:ClientSecret"] ?? string.Empty;

    app.MapScalarApiReference("/scalar/v1", options =>
    {
        options.WithTitle("Quickspaces Control Plane API");
        options.WithOpenApiRoutePattern("/openapi/{documentName}.json");
        options.AddDocument("v1", "Control Plane API V1", "/openapi/v1.json", true);

        var isOAuthConfigured = !string.IsNullOrWhiteSpace(oauthClientId) && !string.IsNullOrWhiteSpace(oauthClientSecret);
        if (isOAuthConfigured)
        {
            options
                .AddPreferredSecuritySchemes("OAuth2")
                .AddAuthorizationCodeFlow("OAuth2", flow =>
                {
                    flow.ClientId = oauthClientId;
                    flow.ClientSecret = oauthClientSecret;
                    flow.AuthorizationUrl = "/api/v1/auth/oauth/login";
                    flow.TokenUrl = "/api/v1/auth/oauth/token";
                    flow.RedirectUri = "/api/v1/auth/oauth/callback";
                })
                .AddDefaultScopes("OAuth2", ["user", "repo"])
                .EnablePersistentAuthentication();
        }
    });
}

app.MapHealthChecks("/health");
app.MapControllers();

await app.RunAsync();
