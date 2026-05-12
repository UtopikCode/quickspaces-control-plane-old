# Architecture

The Quickspaces Control Plane is a Go service responsible for coordination and control-plane decisions.

## Design

- `main.go` boots the server and loads configuration
- `internal/config` parses environment variables
- `internal/database` connects to PostgreSQL
- `internal/server` wires the HTTP router
- `internal/handlers` implements API behavior and state management

## Responsibilities

- Manage workspace metadata
- Register and track runners
- Record audit events
- Expose a stable HTTP API
- Keep execution and adapter-specific logic out of this repo

## Database

This port uses PostgreSQL for connectivity, but core logic currently uses in-memory state to preserve API behavior in a Go-native implementation.
