# Development Hygiene Instructions

This file defines how code must be written, tested, and maintained in the QuickSpaces Control Plane API repo.

## Formatting and Style

- Follow `.editorconfig` and repository analyzer settings.
- Use `dotnet format` before committing code.
- Keep code readable and consistent with the existing ASP.NET Core conventions.
- Prefer small, single-responsibility methods and minimal controller logic.

## Async/Await Discipline

- Use `async`/`await` for asynchronous flows.
- Avoid blocking thread pool threads with `.Result`, `.Wait`, or `Task.GetAwaiter().GetResult()`.
- Prefer `Task`-returning methods on service abstractions.
- Maintain asynchronous behavior through the call stack.

## Testing Requirements

- All tests must live under `/tests`.
- Use xUnit and Moq patterns already established in this repo.
- Add unit tests for business logic, validation, and authorization behavior.
- Add integration tests for HTTP API flows, auth, and error responses.
- Ensure tests validate both success paths and failure modes.

## Error Handling Rules

- Handle errors at boundaries and avoid swallowing exceptions silently.
- Return HTTP-friendly errors using Problem Details.
- Reserve exceptions for exceptional conditions, not control flow.
- Keep validation errors explicit and user-facing.

## XML Documentation Requirements

- Add XML documentation to public types, interfaces, and service contracts.
- Document controller actions, DTOs, and public helpers when the intent is not obvious.
- Keep comments aligned with actual behavior; update docs when interfaces change.

## API and Workflow Guidance

- Maintain OpenAPI and Scalar documentation for HTTP endpoints.
- CI workflows in `.github/workflows/` are authoritative and must remain intact.
- Do not weaken quality gates, analyzer rules, or workflow checks.
- Any API contract changes must preserve compatibility where possible and update docs/tests.

## Common Dev Commands

- `dotnet build Quickspaces.ControlPlane.sln`
- `dotnet test tests/Quickspaces.ControlPlane.Tests/Quickspaces.ControlPlane.Tests.csproj`
- `dotnet test tests/Quickspaces.ControlPlane.Integration.Tests/Quickspaces.ControlPlane.Integration.Tests.csproj`
- `dotnet format Quickspaces.ControlPlane.sln`
- `dotnet watch run --project src/Quickspaces.ControlPlane.Api/Quickspaces.ControlPlane.Api.csproj`

## AI Implementation Checklist

- Keep the Control Plane responsible only for orchestration and intent.
- Do not add execution or provider-specific behavior.
- Preserve the service-to-service auth model between Control Plane and Runner.
- Keep infrastructure credentials out of this repo.
- Keep test code under `/tests` and preserve existing test structure.
- Update OpenAPI/Scalar documentation and CI workflows when API behavior changes.
