namespace Quickspaces.ControlPlane.Infrastructure.Models;

/// <summary>
/// Represents a user in the system
/// </summary>
public class User
{
    /// <summary>
    /// Unique identifier
    /// </summary>
    public Guid Id { get; set; }

    /// <summary>
    /// GitHub user ID
    /// </summary>
    public long GitHubUserId { get; set; }

    /// <summary>
    /// GitHub username
    /// </summary>
    public required string GitHubUsername { get; set; }

    /// <summary>
    /// GitHub OAuth token
    /// </summary>
    public required string GitHubToken { get; set; }

    /// <summary>
    /// Token expiration timestamp
    /// </summary>
    public DateTime? TokenExpiresAt { get; set; }

    /// <summary>
    /// When the user was created
    /// </summary>
    public DateTime CreatedAt { get; set; } = DateTime.UtcNow;

    /// <summary>
    /// When the user was last updated
    /// </summary>
    public DateTime UpdatedAt { get; set; } = DateTime.UtcNow;

    /// <summary>
    /// User preferences
    /// </summary>
    public Dictionary<string, string>? Metadata { get; set; }

    /// <summary>
    /// Related workspaces
    /// </summary>
    public virtual ICollection<Workspace> Workspaces { get; set; } = new List<Workspace>();
}
