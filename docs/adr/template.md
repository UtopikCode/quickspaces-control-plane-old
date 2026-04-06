# ADR Template

Use this template for Architecture Decision Records. Save as `docs/adr/NNNN-title.md` where NNNN is the next number.

See [README.md](../../README.md) for an overview of the system.

---

# ADR-NNNN: Brief Decision Title

**Date:** 2024-04-05

**Status:** Proposed (or Accepted or Superseded)

---

## Context

Describe the problem or situation that prompted this decision. Include:

- Why this decision is needed
- What challenges or constraints exist
- What background information is relevant

Example:

> Currently, the control plane uses REST for all communication with runners. As the number of runners grows, heartbeat latency becomes a bottleneck, particularly with large payloads.

---

## Alternatives Considered

List at least 2-3 alternatives, with pros and cons for each.

### Option 1: Streaming (gRPC)

**Pros:**
- Lower latency via multiplexing
- Binary protocol more efficient
- Streaming updates in real-time

**Cons:**
- Higher operational complexity (Protobuf, gRPC infrastructure)
- Harder to debug (not human-readable)
- TLS/mTLS setup more involved

### Option 2: Keep REST, Optimize Payloads

**Pros:**
- Keeps things simple and boring
- Standard HTTP tooling and observability
- Easy to debug (JSON is human-readable)

**Cons:**
- Heartbeat polling still latent
- Payload size still large
- Not fundamentally different

### Option 3: Message Queue (RabbitMQ, Kafka)

**Pros:**
- Decouples control plane from runners
- Handles bursty load
- Audit trail built-in

**Cons:**
- Another critical service to operate
- Adds latency (queue round-trip)
- Increases deployment complexity

---

## Decision

**We will [choose one].**

Brief one-sentence or one-paragraph summary of the decision.

---

## Rationale

Explain why this option was chosen over others:

- How does it address the problem?
- What tradeoffs are we making?
- Why are we comfortable with the downsides?

Example:

> We chose to keep REST and optimize payloads because:
> 1. The control plane's boring, simple design is a core value.
> 2. Streaming may provide marginal latency improvements that don't justify the complexity.
> 3. Most delay comes from runner startup time, not heartbeat latency.
> 4. REST + structured payloads are easier for operators to debug.

---

## Implications

What changes are required, and what is the impact?

### Changes Required

- [ ] API changes (describe endpoints)
- [ ] Database schema changes
- [ ] Deployment changes
- [ ] Documentation updates
- [ ] Runner protocol changes

### Operational Impact

- Resource usage (CPU, memory, bandwidth)
- Deployment complexity
- Monitoring and observability
- Backward compatibility concerns

### Timeline

- Estimated effort: 2-3 weeks
- Breaking change? Yes / No
- Deprecation period? (if yes)

---

## Alternatives Rejected

Why was Option X rejected?

Example:

> **Rejected: Kafka queue**
> While Kafka offers excellent durability and auditability, it adds operational complexity and introduces a new critical dependency. For a project that values simplicity, this was not worth the marginal benefit.

---

## References

Links to related issues, discussions, or external resources:

- GitHub Issue #123: Initial design question
- GitHub Discussion: Streaming vs. polling tradeoffs
- [gRPC docs](https://grpc.io)
- [OpenAPI/REST best practices](https://openapis.org)

---

## Acceptance Criteria

How will we know this decision is successful?

- [ ] Implementation complete and tested
- [ ] Documentation updated
- [ ] Runners successfully use new protocol
- [ ] Performance metrics improved by X%
- [ ] Operational team confident in deployment

---

## Follow-up

Any future work or decisions that depend on this one?

- ADR-### (related decision)
- Future enhancement: streaming events
- Consider alternative when X happens
