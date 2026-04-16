using System;

namespace Quickspaces.ControlPlane.Core.Services.Identity;

/// <summary>
/// Provides access to the current authenticated user context.
/// </summary>
public interface IUserContext
{
    /// <summary>
    /// Gets the canonical identifier for the authenticated user.
    /// </summary>
    Guid UserId { get; }

    /// <summary>
    /// Gets whether the current request is authenticated.
    /// </summary>
    bool IsAuthenticated { get; }
}
