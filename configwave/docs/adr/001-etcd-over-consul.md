# ADR-001: etcd Over Consul for Config Storage

## Status
**Accepted**

## Context

ConfigWave needs a distributed key-value store for storing configuration data
with the following requirements:

1. Strong consistency (configs must not be lost or corrupted)
2. Watch API (real-time change notifications for the distribution engine)
3. High availability (survives node failures)
4. Versioning support (for config history and rollback)
5. Go native client library
6. Proven at massive scale (1000+ servers)

The two primary candidates are **etcd** and **HashiCorp Consul**.

## Decision

We chose **etcd** as the config storage backend.

## Rationale

### etcd Advantages for ConfigWave

| Criteria | etcd | Consul |
|---|---|---|
| **Consistency** | Linearizable reads & writes (Raft) | Linearizable writes, eventually consistent reads by default |
| **Watch API** | First-class, ordered, reliable watches with revision tracking | Blocking queries (long-poll) — less efficient |
| **MVCC** | Built-in multi-version concurrency control | No built-in MVCC |
| **Kubernetes** | Powers K8s — battle-tested at huge scale | Not the K8s standard |
| **Go client** | Official, well-maintained `clientv3` | Official Go client available |
| **Operational simplicity** | Focused on being a KV store | More complex (service mesh, health checks, DNS) |
| **Data model** | Flat key-value (perfect for config) | Key-value + service catalog |

### Key Factors

1. **Watch API Quality**: etcd's Watch API provides ordered, reliable change
   notifications with revision tracking. This is critical for the distribution
   engine — we need to know the exact order of changes and guarantee no events
   are missed. Consul uses blocking queries (HTTP long-polling), which is less
   efficient and harder to get right.

2. **MVCC for Versioning**: etcd's built-in MVCC allows us to implement config
   versioning naturally. Each write creates a new revision, and we can read
   historical values by revision. With Consul, we'd need to implement versioning
   ourselves.

3. **Simpler Mental Model**: etcd is a focused, single-purpose distributed KV
   store. Consul includes service discovery, health checking, service mesh, and
   DNS — features we don't need and that add operational complexity.

4. **Kubernetes Ecosystem**: Since the target infrastructure likely runs on K8s,
   teams already have operational experience with etcd.

### Consul Advantages We're Giving Up

- **Multi-datacenter**: Consul has better built-in multi-DC support
- **Service Discovery**: Built-in service discovery (we don't need this)
- **Health Checks**: Built-in health checking for services
- **UI**: Built-in web UI for management

### Mitigations

- Multi-datacenter support will be handled at the ConfigWave application layer
  (regional aggregators connecting to regional etcd clusters)
- Health checking is implemented as a separate ConfigWave component
- A lightweight admin dashboard is built into ConfigWave

## Consequences

- ConfigWave requires an etcd cluster (3 or 5 nodes) for production
- The in-memory store is available for development/testing without etcd
- Future multi-datacenter support will need application-level federation
- Operators need etcd operational knowledge (backup, monitoring, upgrades)
