using Microsoft.EntityFrameworkCore.Migrations;

#nullable disable

namespace Quickspaces.ControlPlane.Infrastructure.Migrations
{
    /// <inheritdoc />
    public partial class AddRunnerIdMaxLengthAndJsonComparers : Migration
    {
        /// <inheritdoc />
        protected override void Up(MigrationBuilder migrationBuilder)
        {
            migrationBuilder.AddColumn<DateTime>(
                name: "LastErrorAt",
                table: "Workspaces",
                type: "timestamp with time zone",
                nullable: true);

            migrationBuilder.AddColumn<string>(
                name: "LastErrorMessage",
                table: "Workspaces",
                type: "character varying(2000)",
                maxLength: 2000,
                nullable: true);
        }

        /// <inheritdoc />
        protected override void Down(MigrationBuilder migrationBuilder)
        {
            migrationBuilder.Sql(@"DO $$
BEGIN
    IF EXISTS (
        SELECT 1
        FROM information_schema.columns
        WHERE table_name = 'Workspaces'
          AND column_name = 'LastErrorAt'
    ) THEN
        ALTER TABLE ""Workspaces"" DROP COLUMN ""LastErrorAt"";
    END IF;

    IF EXISTS (
        SELECT 1
        FROM information_schema.columns
        WHERE table_name = 'Workspaces'
          AND column_name = 'LastErrorMessage'
    ) THEN
        ALTER TABLE ""Workspaces"" DROP COLUMN ""LastErrorMessage"";
    END IF;
END$$;");
        }
    }
}
