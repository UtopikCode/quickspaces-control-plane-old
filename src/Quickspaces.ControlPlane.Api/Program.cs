using Serilog;
using Microsoft.EntityFrameworkCore;
using Microsoft.AspNetCore.Authentication;
using Microsoft.AspNetCore.Authentication.JwtBearer;
using Microsoft.AspNetCore.Http;
using Microsoft.AspNetCore.OpenApi;
using Microsoft.IdentityModel.Tokens;
using System.Text;
using Quickspaces.ControlPlane.Infrastructure;
using Quickspaces.ControlPlane.Infrastructure.Extensions;
using Quickspaces.ControlPlane.Infrastructure.Data;
using Quickspaces.ControlPlane.Core.Services.Health;
using Quickspaces.ControlPlane.Core.Services.Auth;
using Quickspaces.ControlPlane.Core.Services.Workspace;
using Quickspaces.ControlPlane.Core.Services.Runner;
using Quickspaces.ControlPlane.Core.Services.Event;
using Quickspaces.ControlPlane.Core.Services.Identity;
using Quickspaces.ControlPlane.Core.Services.RepositoryProvider;
using Quickspaces.ControlPlane.Core.Configuration;
using Quickspaces.ControlPlane.Infrastructure.Services.Health;
using Quickspaces.ControlPlane.Infrastructure.Services.Auth;
using Quickspaces.ControlPlane.Infrastructure.Services.RepositoryProvider;
using Quickspaces.ControlPlane.Infrastructure.Services.Workspace;
using Quickspaces.ControlPlane.Infrastructure.Services.Runner;
using Quickspaces.ControlPlane.Infrastructure.Services.Event;
using Quickspaces.ControlPlane.Api.Services;
using Quickspaces.ControlPlane.Api;
using Scalar.AspNetCore;
using Microsoft.AspNetCore.HttpOverrides;

// Configure Serilog logging
Log.Logger = new LoggerConfiguration()
    .MinimumLevel.Information()
    .WriteTo.Console()
    .WriteTo.File("logs/.log", rollingInterval: RollingInterval.Day)
    .CreateLogger();

try
{
    Log.Information("Starting Quickspaces Control Plane API...");

    var builder = WebApplication.CreateBuilder(args);

    if (builder.Environment.IsDevelopment())
    {
        var urls = builder.Configuration["ASPNETCORE_URLS"] ?? string.Empty;
        if (urls.Contains("https://", StringComparison.OrdinalIgnoreCase))
        {
            Log.Warning("Development HTTPS profile detected. Falling back to HTTP only because a local ASP.NET Core developer certificate is not available.");
            builder.WebHost.UseUrls("http://0.0.0.0:8080");
        }
        else if (string.IsNullOrWhiteSpace(urls))
        {
            Log.Information("No ASPNETCORE_URLS configured. Listening on all interfaces for forwarded development ports.");
            builder.WebHost.UseUrls("http://0.0.0.0:8080");
        }
    }

    // Add logging
    builder.Host.UseSerilog();

    // Add services
    builder.Services.AddDataProtection();
    builder.Services.AddMemoryCache();
    builder.Services.AddEndpointsApiExplorer();
    builder.Services.AddControllers();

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
        options.DefaultAuthenticateScheme = "GitHubBearer";
        options.DefaultChallengeScheme = "GitHubBearer";
    })
    .AddScheme<AuthenticationSchemeOptions, GitHubBearerAuthenticationHandler>("GitHubBearer", options => { })
    .AddJwtBearer("Jwt", options =>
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
    });

    builder.Services.AddAuthorization();
    builder.Services.AddHttpContextAccessor();
    builder.Services.AddScoped<IUserContext, UserContext>();
    builder.Services.AddOpenApi(options =>
    {
        options.AddDocumentTransformer<BearerSecuritySchemeTransformer>();
    });

    // Configure authentication options
    builder.Services
        .Configure<GitHubSettings>(builder.Configuration.GetSection("Authentication:GitHub"))
        .Configure<GitHubAppSettings>(builder.Configuration.GetSection("Authentication:GitHubApp"))
        .Configure<JwtSettings>(builder.Configuration.GetSection("Authentication:Jwt"))
        .Configure<OAuthProvidersConfig>(builder.Configuration.GetSection("Authentication:OAuth"))
        .Configure<RepositoryProvidersConfig>(builder.Configuration.GetSection("RepositoryProviders"));

    builder.Services.AddHttpClient("GitHub", client =>
    {
        client.BaseAddress = new Uri("https://api.github.com/");
        client.DefaultRequestHeaders.UserAgent.ParseAdd("QuickspacesControlPlane/1.0");
        client.DefaultRequestHeaders.Accept.ParseAdd("application/vnd.github+json");
    });

    // Register OAuth provider factory for agnostic OAuth2 support
    builder.Services.AddSingleton<IOAuthProviderFactory, OAuthProviderFactory>();
    builder.Services.AddScoped<IRepositoryProviderService, RepositoryProviderService>();

    // Add distributed cache for session (using in-memory)
    builder.Services.AddDistributedMemoryCache();

    // Add session support for OAuth state management
    builder.Services.AddSession(options =>
    {
        options.IdleTimeout = TimeSpan.FromMinutes(30);
        options.Cookie.HttpOnly = true;
        options.Cookie.IsEssential = true;
        options.Cookie.SameSite = SameSiteMode.None;
        options.Cookie.SecurePolicy = CookieSecurePolicy.Always;
    });

    // Add CORS
    var corsOrigins = builder.Configuration.GetSection("Cors:AllowedOrigins").Get<string[]>() ?? Array.Empty<string>();
    var corsMethods = builder.Configuration.GetSection("Cors:AllowedMethods").Get<string[]>() ?? new[] { "GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS" };
    var corsHeaders = builder.Configuration.GetSection("Cors:AllowedHeaders").Get<string[]>() ?? new[] { "Content-Type", "Authorization" };

    if (corsOrigins.Length == 0)
    {
        corsOrigins = new[] { "http://localhost:8080" };
    }

    builder.Services.AddCors(options =>
    {
        options.AddPolicy("DefaultCors", policy =>
        {
            if (corsOrigins.Length == 1 && corsOrigins[0] == "*")
            {
                policy.AllowAnyOrigin();
            }
            else
            {
                policy.WithOrigins(corsOrigins)
                      .AllowCredentials();
            }

            policy.WithMethods(corsMethods)
                  .WithHeaders(corsHeaders);
        });
    });

    // Add database
    builder.Services.AddDatabase(builder.Configuration);

    // Add health checks
    builder.Services.AddHealthChecks()
        .AddDbContextCheck<ControlPlaneDbContext>();

    // Register application services
    builder.Services.AddScoped<IHealthService, HealthService>();
    builder.Services.AddScoped<IAuthService, AuthService>();
    builder.Services.AddScoped<IWorkspaceService, WorkspaceService>();
    builder.Services.AddScoped<IWorkspaceLifecycleService, WorkspaceLifecycleService>();
    builder.Services.AddScoped<IWorkspaceExecutionAdapter, QuickSpacesExecutionAdapter>();
    builder.Services.AddScoped<IRunnerService, RunnerService>();
    builder.Services.AddScoped<IEventService, EventService>();

    builder.Services.Configure<ForwardedHeadersOptions>(options =>
    {
        options.ForwardedHeaders = ForwardedHeaders.XForwardedFor | ForwardedHeaders.XForwardedProto | ForwardedHeaders.XForwardedHost;
        options.KnownIPNetworks.Clear();
        options.KnownProxies.Clear();
    });

    var app = builder.Build();

    // Apply migrations if needed
    using (var scope = app.Services.CreateScope())
    {
        var dbContext = scope.ServiceProvider.GetRequiredService<ControlPlaneDbContext>();
        await dbContext.Database.MigrateAsync();
    }

    // Configure the HTTP request pipeline
    app.UseForwardedHeaders();
    app.UseRouting();
    app.UseCors("DefaultCors");
    app.UseSession();
    app.UseAuthentication();
    app.UseAuthorization();

    if (app.Environment.IsDevelopment())
    {
        var gitHubClientId = app.Configuration["Authentication:OAuth:Providers:github:ClientId"] ?? "empty";
        var gitHubClientSecret = app.Configuration["Authentication:OAuth:Providers:github:ClientSecret"] ?? "";

        app.MapOpenApi();
        app.MapScalarApiReference(options =>
        {
            options.WithTitle("Quickspaces Control Plane API");
            options.WithOpenApiRoutePattern("/openapi/{documentName}.json");
            options.AddDocument("v1");
            options
                .AddPreferredSecuritySchemes("OAuth2")
                .AddAuthorizationCodeFlow("OAuth2", flow =>
                {
                    flow.ClientId = gitHubClientId;
                    flow.ClientSecret = gitHubClientSecret;
                    flow.RedirectUri = "/api/v1/auth/github/callback";
                })
                .AddDefaultScopes("OAuth2", ["user", "repo"])
                .EnablePersistentAuthentication();
        });
    }

    app.MapHealthChecks("/health");

    // Map API endpoints
    app.MapControllers();

    // Default route
    app.MapGet("/", () => new { message = "Quickspaces Control Plane API", version = "1.0" })
        .WithName("Index");

    await app.RunAsync();
}
catch (Exception ex)
{
    Log.Fatal(ex, "Application terminated unexpectedly");
}
finally
{
    await Log.CloseAndFlushAsync();
}
