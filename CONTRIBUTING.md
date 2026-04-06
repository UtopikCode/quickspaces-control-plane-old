# Contributing to Quickspaces Control Plane

Thank you for considering a contribution to the Quickspaces control plane! This document outlines how to get involved, what kinds of contributions are welcome, and our development process.

See [README.md](README.md) for an overview of the system.

---

## Getting Started

### Prerequisites

- Familiarity with distributed systems concepts (state machines, eventual consistency)
- Understanding of GitHub OAuth and API
- Basic knowledge of containerization and runners (not required, but helpful)

### Code of Conduct

We are committed to providing a welcoming and inspiring community for all. Please read and follow our [Code of Conduct](CODE_OF_CONDUCT.md) (forthcoming).

---

## Types of Contributions

### 🎯 Architecture & Design Discussions

The most valuable early contributions are **architectural debates** and **design reviews**.

- **Open an issue or discussion** with design questions
- Challenge assumptions in the README or ARCHITECTURE
- Propose alternatives for runner scheduling, state management, policy enforcement, etc.
- Share operational insights from similar systems (Codespaces, Heroku, etc.)

These discussions shape the direction before code is written, and are deeply appreciated.

### 📋 ADRs (Architecture Decision Records)

For significant decisions, we formalize them as ADRs:

1. **Document the problem** – What are we deciding?
2. **Propose alternatives** – At least 2–3 options
3. **Evaluate tradeoffs** – Pros/cons, cost, operational complexity
4. **Recommend one** – With clear rationale

**Process:**

1. Create a GitHub discussion or issue with the subject
2. Draft an ADR in `docs/adr/NNNN-short-name.md` (see template in `docs/adr/template.md`)
3. Request review from core maintainers (@UtopikCode/maintainers)
4. Iterate based on feedback
5. Once approved, merge the ADR
6. Implement the decision in code

**Examples of ADR-worthy decisions:**

- REST vs. gRPC for runner API
- Event storage: Postgres table vs. Kafka
- State machine transitions and error recovery
- Quota enforcement strategies
- TTL and retention policies

### 🔧 Implementation

Once architecture is stable:

- **Tests** – Unit, integration, end-to-end
- **API endpoints** – Implement GET, POST, PUT, DELETE handlers
- **State machine** – Workspace lifecycle and transitions
- **Runner management** – Registration, heartbeat, assignment
- **Authorization** – GitHub OAuth and GitHub API integration
- **Observability** – Events, metrics, structured logging
- **Deployment** – Docker, Kubernetes, systemd configs

All implementation should be:
- ✅ Tested (target: >80% coverage)
- ✅ Documented (API contracts, state diagrams)
- ✅ Observable (structured logs, metrics)
- ✅ Boring and auditable (no magic, no surprises)

### 📚 Documentation

- **API documentation** – OpenAPI specs, examples
- **Operational guides** – Deployment, troubleshooting
- **Protocol specs** – Runner ↔ control plane communication
- **Examples** – Self-hosted setup, runner registration
- **Tutorials** – Getting started guides

Good documentation is sometimes as valuable as good code.

### 🐛 Bug Reports & Fixes

- **Report bugs** in GitHub Issues with reproducible steps
- **Fix bugs** with attached tests that verify the fix
- **No high-stakes production fixes to README** – Use discussions first

---

## Development Workflow

### 1. Set Up Your Environment

```bash
git clone https://github.com/UtopikCode/quickspaces-control-plane.git
cd quickspaces-control-plane

# See ARCHITECTURE.md for language/framework decisions (forthcoming)
# Install dependencies
make install
# or: pip install -r requirements.txt (Python)
# or: go mod download (Go)
# or: cargo build (Rust)
```

### 2. Create a Feature Branch

```bash
git checkout -b feature/your-feature-name
# or: git checkout -b adr/runner-scheduling-strategy
# or: git checkout -b fix/quota-enforcement-bug
```

**Branch naming:**

- `feature/descriptive-name` – New features, APIs
- `adr/decision-name` – Architecture decision records
- `fix/issue-name` – Bug fixes
- `docs/topic` – Documentation
- `refactor/module-name` – Code improvements

### 3. Make Your Changes

Commit frequently with clear messages:

```bash
git commit -m "api: add workspace start endpoint"
git commit -m "state: implement running → paused transition"
git commit -m "docs: clarify runner registration flow"
```

**Commit message format:**

```
<type>: <subject>

<body>

Fixes: #123
```

Where `<type>` is one of:

- `feat` – New feature
- `fix` – Bug fix
- `docs` – Documentation
- `refactor` – Code refactoring (no functional change)
- `test` – Adding tests
- `chore` – Build, CI, dependencies
- `adr` – Architecture decision record

### 4. Run Tests & Linters

```bash
make test          # Run all tests
make lint          # Run linters (fmt, clippy, mypy, etc.)
make coverage      # Generate coverage report
make build         # Build the control plane
```

Before pushing, ensure:

- ✅ All tests pass
- ✅ Linter warnings fixed
- ✅ Code coverage maintained or improved
- ✅ No unintended formatting changes

### 5. Push & Create a Pull Request

```bash
git push origin feature/your-feature-name
```

Then, open a PR on GitHub. Include:

- **Clear title** – What does this PR do?
- **Description** – Why this change? Any context?
- **Related issues** – `Fixes #123` or `Related to #456`
- **Testing** – How was this tested?
- **Checklist** – Tests, docs, linter, etc.

**Example PR description:**

```markdown
## What

Implement workspace start endpoint to assign workspace to runner.

## Why

This completes the API for workspace lifecycle control, allowing users to start workspaces via the control plane.

## How

- Add `POST /workspaces/{id}/start` endpoint
- Query available runners and select based on tags/capacity
- Send workspace assignment to runner
- Return connection URL to caller

## Tests

- Unit tests for runner selection logic
- Integration test: full start flow with mock runner
- E2E: start workspace in test environment

## Checklist

- [x] Tests passing
- [x] Linter happy
- [x] API documented
- [x] Logs added for observability
```

### 6. Code Review

Core maintainers will review your PR:

- **Architecture alignment** – Does this match our design?
- **Code quality** – Clear, idiomatic, testable?
- **Observability** – Logs, metrics, audit trail?
- **Performance** – Any regressions?
- **Security** – No vulnerabilities introduced?

Be open to feedback. Iterate and re-request review.

### 7. Merge

Once approved, a maintainer will merge your PR. Our CI/CD will:

- Run all tests
- Deploy to staging (TBD)
- Run smoke tests
- Merge to `main`

---

## Testing Guidelines

### Test Coverage

- **Unit tests** – >70% for new modules
- **Integration tests** – Cover critical paths (auth, workspace start, state transitions)
- **End-to-end** – Optional but encouraged for complex features
- **Manual testing** – For UI-adjacent features once UI exists

### Writing Tests

**Example (Python with pytest):**

```python
import pytest
from control_plane.workspaces import create_workspace

def test_create_workspace_authorized_user():
    # Setup
    user = create_test_user(github_token="valid-token")
    repo = create_test_repo(user=user)
    
    # Execute
    workspace = create_workspace(user_id=user.id, repo=repo)
    
    # Assert
    assert workspace.owner_id == user.id
    assert workspace.desired_state == "created"
    assert workspace.actual_state is None

def test_create_workspace_unauthorized_user():
    # Setup
    user = create_test_user(github_token="valid-token")
    repo = create_test_repo(user=other_user)  # Different owner
    
    # Execute & Assert
    with pytest.raises(AuthorizationError):
        create_workspace(user_id=user.id, repo=repo)
```

### Mocking External Services

- **GitHub API** – Mock with `responses` or `pytest-mock`
- **Runners** – Mock with in-memory test runner
- **Database** – Use in-memory SQLite or test Postgres instance

---

## Documentation Guidelines

### API Documentation

Use OpenAPI for REST APIs:

```yaml
paths:
  /workspaces/{workspace_id}/start:
    post:
      summary: Start a workspace
      description: |
        Transition workspace to running state and assign to a runner.
        Requires user to have access to the workspace's repository.
      parameters:
        - name: workspace_id
          in: path
          required: true
          schema:
            type: string
      responses:
        '200':
          description: Workspace started successfully
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/Workspace'
        '403':
          description: User not authorized to start this workspace
        '409':
          description: Workspace not in valid state for start
```

### Code Comments

- **Explain the "why"**, not the "what"
- **Link to ADRs** for architectural decisions
- **Document edge cases** and error conditions

Example:

```python
# ADR-0002: Least-loaded runner selection
# We prefer the runner with lowest current_count to balance load.
# Alternative: prefer sticky runner (same as last assignment) if available.
# But this is simpler and avoids runner cache thrashing.
def select_runner(workspace) -> Runner:
    available = runners_with_tags(workspace.runner_tags)
    available_by_load = sorted(available, key=lambda r: r.current_count)
    return available_by_load[0]
```

---

## Code Style

Language-specific styles (TBD):

- **Python** – Black (formatter), isort (imports), mypy (type checking)
- **Go** – gofmt, golangci-lint
- **Rust** – rustfmt, clippy
- **TypeScript** – Prettier, ESLint

Check CI output for style violations.

---

## Commit History

We use a clean, linear history when possible:

- Rebase + force-push your branch before creating a PR
- Squash commits if they're incomplete experiments
- Keep commits small and logical
- Use explicit merge commits for external PRs

Example:

```bash
# Before submitting PR
git rebase main
git rebase -i HEAD~5  # Clean up commits

# If force-pushing:
git push origin feature/name -f
```

---

## Staying Up to Date

```bash
# Fetch latest changes
git fetch origin

# Rebase your branch on main
git rebase origin/main

# Resolve conflicts if needed
git add .
git rebase --continue
```

---

## Communication

### GitHub Issues

Used for:

- Bug reports
- Feature requests
- Design questions

Include:

- Clear title
- Reproducible steps (for bugs)
- Expected vs. actual behavior
- Environment (OS, Python version, etc.)

### GitHub Discussions

Used for:

- Architectural debate
- Design alternatives
- Sharing knowledge

More conversational than Issues; great for early-stage ideas.

### GitHub Pull Requests

- Comments on specific code lines
- Request changes for significant issues
- Approve when satisfied

### Maintainer Contact

For urgent matters: GitHub Issues with `[urgent]` tag, or reach out to @UtopikCode/maintainers.

---

## License

By contributing to Quickspaces, you agree that your contributions will be licensed under the [Apache License 2.0](LICENSE).

---

## Recognition

Contributors are valued. Once the project is public, we maintain a [CONTRIBUTORS.md](CONTRIBUTORS.md) recognizing:

- Commits accepted
- Issues contributed
- Documentation improvements
- ADRs written
- Significant community participation

---

## Questions?

- Check existing issues/discussions
- Ask in a new GitHub discussion
- Review [README.md](README.md) and [ARCHITECTURE.md](ARCHITECTURE.md)

**We're here to help. Welcome aboard!**
