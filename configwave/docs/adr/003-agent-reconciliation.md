# ADR-003: Agent Reconciliation Strategy

## Status
**Accepted**

## Context

In a distributed config distribution system, the "happy path" (config change →
push to agent → ACK) works most of the time. However, several failure modes
can cause agents to drift from the desired state:

1. **Network partitions**: Agent disconnects and misses updates
2. **Agent restarts**: Agent comes up with stale or empty state
3. **Slow consumer drops**: Agent's send queue was full, events were dropped
4. **Server restarts**: Server loses in-memory subscriber state
5. **Race conditions**: Config written to etcd but watch event not yet processed

Without a reconciliation mechanism, agents may silently run with stale configs
indefinitely. This is unacceptable for traffic infrastructure where a stale
proxy config could route traffic to dead backends.

## Decision

Implement a **periodic full-state reconciliation** as a safety net alongside
the primary push-based distribution.

## Design

### Two-Phase Approach

**Phase 1: Push (Primary)**
- Config changes are pushed to agents via gRPC streaming in real-time
- This handles 99.9%+ of config updates with <100ms latency
- Agents acknowledge receipt

**Phase 2: Reconcile (Safety Net)**
- Every 60 seconds, the reconciler runs
- It asks each agent to report its full config state (namespace/key → version)
- It compares the agent's state with the desired state from etcd
- Any missing or outdated configs are pushed to the agent

### Reconciliation Flow

```
Reconciler                     Agent                      etcd
    │                            │                          │
    │── ReconcileRequest ──────▶│                          │
    │                            │── StateReport ─────────▶│
    │                            │   (all config versions)  │
    │                            │                          │
    │◀── StateReport ───────────│                          │
    │                            │                          │
    │── Get desired state ─────────────────────────────────▶│
    │◀── desired state ────────────────────────────────────│
    │                            │                          │
    │── Compare ────────────────│                          │
    │   (find drift)            │                          │
    │                            │                          │
    │── Push missing configs ──▶│                          │
    │                            │── Apply & ACK ──────────▶│
    │◀── ACK ──────────────────│                          │
```

### Key Properties

1. **Idempotent**: Pushing a config that already exists is a no-op (checked by
   version number). Safe to run multiple times.

2. **Eventual consistency**: Even if the push path fails completely, the
   reconciler guarantees convergence within one reconciliation interval
   (60 seconds default).

3. **Lightweight**: The state report is just a map of key→version (not full
   config values). For 1000 configs, this is ~20KB.

4. **Drift metrics**: The reconciler emits `configwave_reconciliation_drift_total`
   metrics, allowing operators to detect systemic distribution issues.

## Alternatives Considered

### 1. Reliable Delivery (TCP-style ACK/retry)
- Retry individual failed pushes with backoff
- Pro: Lower latency for recovery
- Con: Complex state management, doesn't handle agent restarts
- **Verdict**: Good for transient failures, but doesn't solve all drift cases

### 2. Log-based Distribution (Kafka-style)
- Store all config changes in an ordered log
- Agents track their position in the log
- Pro: Guaranteed delivery, replay capability
- Con: Requires additional infrastructure (Kafka/NATS), adds latency
- **Verdict**: Over-engineered for our scale; the push + reconcile approach
  is simpler and sufficient

### 3. Pull-based (Agent polls etcd directly)
- Agents watch etcd directly for their relevant configs
- Pro: Removes the distribution engine entirely
- Con: Doesn't scale (1000 agents × 100 watches = 100K etcd watches),
  no targeting/filtering at the application level
- **Verdict**: Defeats the purpose of the control plane

## Decision

Use **push + periodic reconciliation** as the hybrid approach. This gives us
the low latency of push with the correctness guarantee of reconciliation.

## Consequences

- The reconciliation interval (default: 60s) is the upper bound for how long
  an agent can have stale config after a failure
- Agents must implement the `StateReport` RPC to report their full state
- The reconciler adds a small amount of periodic network traffic
  (~20KB per agent per 60 seconds for state reports)
- Drift metrics provide visibility into distribution health
- The system is resilient to all identified failure modes without requiring
  a message broker
