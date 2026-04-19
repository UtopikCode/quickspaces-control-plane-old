using Serilog;
using System.Linq;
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
using Quickspaces.ControlPlane.Core.Services.Providers;
using Quickspaces.ControlPlane.Core.Configuration;
using Quickspaces.ControlPlane.Infrastructure.Services.Health;
using Quickspaces.ControlPlane.Infrastructure.Services.Auth;
using Quickspaces.ControlPlane.Infrastructure.Services.Workspace;
using Quickspaces.ControlPlane.Infrastructure.Services.Runner;
using Quickspaces.ControlPlane.Infrastructure.Services.Event;
using Quickspaces.ControlPlane.Infrastructure.Services.Providers;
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
    .AddScheme<AuthenticationSchemeOptions, GitHubBearerAuthenticationHandler>("GitHubBearer", options => { });

    builder.Services.AddAuthorization();
    builder.Services.AddHttpContextAccessor();
    builder.Services.AddScoped<IUserContext, UserContext>();
    builder.Services.AddOpenApi(options =>
    {
        options.AddDocumentTransformer<BearerSecuritySchemeTransformer>();
    });

    // Configure authentication options
    var providersSection = builder.Configuration.GetSection("Providers");
    builder.Services
        .Configure<GitHubAppSettings>(builder.Configuration.GetSection("Authentication:GitHubApp"))
        .Configure<JwtSettings>(builder.Configuration.GetSection("Authentication:Jwt"))
        .Configure<ProvidersConfig>(options =>
        {
            var providerList = providersSection.Get<List<ProviderConfig>>() ?? new List<ProviderConfig>();
            var providerDictionary = providersSection.Get<Dictionary<string, ProviderConfig>>();
            var configuredProviders = GetProviderDictionaryFromList(providerList) ?? providerDictionary;

            options.Providers = configuredProviders ?? new Dictionary<string, ProviderConfig>(StringComparer.OrdinalIgnoreCase);

            if (options.Providers.Count == 0)
            {
                var wrapper = providersSection.Get<ProvidersConfig>();
                if (wrapper?.Providers is { Count: > 0 })
                {
                    options.Providers = wrapper.Providers;
                }
            }
        });

    static Dictionary<string, ProviderConfig>? GetProviderDictionaryFromList(List<ProviderConfig>? providers)
    {
        if (providers == null || providers.Count == 0)
        {
            return null;
        }

        return providers
            .Where(provider => !string.IsNullOrWhiteSpace(provider.Slug))
            .ToDictionary(provider => provider.Slug!, provider => provider, StringComparer.OrdinalIgnoreCase);
    }

    builder.Services.AddHttpClient("GitHub", client =>
    {
        client.BaseAddress = new Uri("https://api.github.com/");
        client.DefaultRequestHeaders.UserAgent.ParseAdd("QuickspacesControlPlane/1.0");
        client.DefaultRequestHeaders.Accept.ParseAdd("application/vnd.github+json");
    });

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
    builder.Services.AddScoped<IProviderService, ProviderService>();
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
        var gitHubClientId = app.Configuration["Authentication:GitHubApp:ClientId"] ?? "empty";
        var gitHubClientSecret = app.Configuration["Authentication:GitHubApp:ClientSecret"] ?? "";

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
                    flow.RedirectUri = "/api/v1/auth/github-app/callback";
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
