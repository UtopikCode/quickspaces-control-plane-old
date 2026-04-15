using System.Security.Claims;
using Microsoft.AspNetCore.Http;
using Quickspaces.ControlPlane.Core.Services.Identity;

namespace Quickspaces.ControlPlane.Api.Services;

/// <summary>
/// Implementation of IUserContext that resolves the current authenticated user from HttpContext claims.
/// </summary>
public sealed class UserContext : IUserContext
{
    private readonly IHttpContextAccessor _httpContextAccessor;

    /// <summary>
    /// Initializes a new instance of <see cref="UserContext" />
    /// </summary>
    public UserContext(IHttpContextAccessor httpContextAccessor)
    {
        _httpContextAccessor = httpContextAccessor ?? throw new ArgumentNullException(nameof(httpContextAccessor));
    }

    /// <summary>
    /// Gets a value indicating whether the current request is authenticated
    /// </summary>
    public bool IsAuthenticated => _httpContextAccessor.HttpContext?.User?.Identity?.IsAuthenticated == true;

    /// <summary>
    /// Gets the current authenticated user's identifier
    /// </summary>
    public Guid UserId
    {
        get
        {
            var user = _httpContextAccessor.HttpContext?.User;
            if (user?.Identity?.IsAuthenticated != true)
            {
                throw new UnauthorizedAccessException("User is not authenticated");
            }

            var idClaim = user.FindFirst(ClaimTypes.NameIdentifier) ?? user.FindFirst("sub");
            if (idClaim == null || !Guid.TryParse(idClaim.Value, out var userId))
            {
                throw new UnauthorizedAccessException("Authenticated user does not contain a valid user identifier");
            }

            return userId;
        }
    }
}
