using Microsoft.EntityFrameworkCore.Migrations;

#nullable disable

namespace Quickspaces.ControlPlane.Infrastructure.Migrations
{
    /// <inheritdoc />
    public partial class AddWorkspaceExecutionFields : Migration
    {
        /// <inheritdoc />
        protected override void Up(MigrationBuilder migrationBuilder)
        {
            migrationBuilder.AddColumn<string>(
                name: "AdapterType",
                table: "Workspaces",
                type: "character varying(255)",
                maxLength: 255,
                nullable: true);

            migrationBuilder.AddColumn<string>(
                name: "ExecutionProfile",
                table: "Workspaces",
                type: "text",
                nullable: true);

            migrationBuilder.AddColumn<string>(
                name: "RuntimeConfig",
                table: "Workspaces",
                type: "text",
                nullable: true);
        }

        /// <inheritdoc />
        protected override void Down(MigrationBuilder migrationBuilder)
        {
            migrationBuilder.DropColumn(
                name: "AdapterType",
                table: "Workspaces");

            migrationBuilder.DropColumn(
                name: "ExecutionProfile",
                table: "Workspaces");

            migrationBuilder.DropColumn(
                name: "RuntimeConfig",
                table: "Workspaces");
        }
    }
}
