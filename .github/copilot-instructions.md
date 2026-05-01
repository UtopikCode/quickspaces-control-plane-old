# Quickspaces Global Copilot Instructions

These instructions codify the invariant architecture and security model that must never be violated.

## Architecture Truths

- This system is strictly **edge-triggered**.
  - No background polling, no reconciliation loops, no agents.
  - Nothing happens unless an explicit request arrives.
- Quickspaces enforces strict separation of concern:
  - Control Plane decides **WHEN** execution happens.
  - Runner executes **HOW** execution happens.
  - Execution adapters implement **WHAT** happens.
  - Execution contracts are passive capability boundaries only.

## Security Boundaries

- User authentication ends at the Control Plane.
- The Control Plane makes authorization decisions and validates intent.
- Control Plane ↔ Runner communication uses service-to-service authentication.
- Infrastructure credentials are owned only by the Runner or execution adapters.
- Never store or forward user credentials to the Runner.
- Never embed cloud provider secrets or execution credentials in the Control Plane.

## Control Plane ↔ Runner Auth Model

- The Runner authenticates to the Control Plane using service identity.
- The Control Plane authenticates to the Runner using service-to-service credentials.
- Trust is granted only after successful authentication and request validation.
- After auth, the Runner is trusted to execute requested intents.

## Never Do

- Never implement polling, schedulers, watchers, or reconciliation in this repo.
- Never add execution or infrastructure provisioning code here.
- Never make the Control Plane responsible for provider-specific logic.
- Never bypass CI quality gates or weaken existing workflows.
- Never let user auth flow beyond the Control Plane boundary.
