# ConfigWave Architecture

## 1. Overview

ConfigWave is a distributed configuration distribution platform designed for traffic infrastructure at scale. It solves the fundamental challenge of pushing configuration updates to thousands of servers in real-time, reliably, and consistently.

### Problem Statement

In a large-scale infrastructure environment (like Walmart's with 1000+ servers), configuration management faces these challenges:

1. **Latency**: Configuration changes must propagate in <100ms to minimize stale state windows
2. **Reliability**: Changes must reach all target servers, even through network partitions
3. **Consistency**: All servers in a group must converge to the same configuration state
4. **Targeting**: Different configurations must reach different server groups
5. **Auditability**: Every change must be tracked for debugging and compliance
6. **Safety**: Bad configurations must be caught before distribution

### Design Principles

- **Push over Pull**: Agents receive configs immediately via gRPC streaming (no polling delay)
- **Eventual Consistency**: Agents will converge to the correct state through reconciliation
- **At-Least-Once Delivery**: Config updates are delivered at least once; agents handle idempotency
- **Fail Safe**: Agents keep their last known good config on any failure
- **Separation of Concerns**: Control plane (management) vs. Data plane (execution)

---

## 2. High-Level Architecture

```
┌─────────────────────────────────────────────────────────────────────────┐
│                           CONTROL PLANE                                  │
│                                                                          │
│  ┌──────────────┐   ┌──────────────┐   ┌────────────────────────────┐  │
│  │   API Server  │   │   Config     │   │   Distribution Engine      │  │
│  │              │──▶│   Pipeline   │──▶│                            │  │
│  │ • gRPC       │   │              │   │ • Subscriber Registry      │  │
│  │ • REST       │   │ • Validate   │   │ • Fan-out Manager          │  │
│  │ • Auth       │   │ • Transform  │   │ • Label-based Targeting    │  │
│  │ • Rate Limit │   │ • Notify     │   │ • Reconciliation Loop      │  │
│  └──────┬───────┘   └──────┬───────┘   └──────┬─────────────────────┘  │
│         │                  │                   │                         │
│         │           ┌──────▼───────┐           │                         │
│         │           │  Config Store │           │                         │
│         │           │  (etcd)      │           │                         │
│         │           │              │           │                         │
│         │           │ • Raft       │◀──watch───┘                         │
│         │           │ • MVCC       │                                     │
│         │           │ • Versioning │                                     │
│         │           └──────────────┘                                     │
└─────────┼───────────────────────────────────────────────────────────────┘
          │                                        gRPC Bidirectional
          │                                            Streams
          │         ┌──────────────────────────────────────────────┐
          │         │              DATA PLANE                       │
          │         │                                               │
          │         │  ┌─────────┐  ┌─────────┐     ┌─────────┐  │
          │         │  │ Agent 1 │  │ Agent 2 │ ... │ Agent N │  │
          │         │  │(Proxy)  │  │(LB)     │     │(Cache)  │  │
          │         │  │         │  │         │     │         │  │
          │         │  │ Labels: │  │ Labels: │     │ Labels: │  │
          │         │  │ role:   │  │ role:   │     │ role:   │  │
          │         │  │  proxy  │  │  lb     │     │  cache  │  │
          │         │  │ region: │  │ region: │     │ region: │  │
          │         │  │  us-e   │  │  us-w   │     │  eu-w   │  │
          │         │  └────┬────┘  └────┬────┘     └────┬────┘  │
          │         │       │            │               │        │
          │         │  ┌────▼────┐  ┌────▼────┐    ┌────▼────┐  │
          │         │  │ nginx   │  │ haproxy │    │ redis   │  │
          │         │  │ config  │  │ config  │    │ config  │  │
          │         │  └─────────┘  └─────────┘    └─────────┘  │
          │         └──────────────────────────────────────────────┘
```

---

## 3. Component Deep Dives

### 3.1 API Server

The API Server is the entry point for all config management operations.

**Responsibilities:**
- Accept config CRUD operations via gRPC and REST (gRPC-Gateway)
- Authenticate and authorize requests
- Rate limit to protect the system from abuse
- Route requests to the Config Pipeline

**Design Decisions:**
- **gRPC as primary protocol**: Enables efficient binary serialization, streaming, and
  strong typing via Protobuf. Used by agents and SDK.
- **REST via gRPC-Gateway**: Auto-generated REST endpoints for the web dashboard,
  webhooks, and curl-based debugging.
- **Bind to localhost**: The server binds to `127.0.0.1` by default. External access
  goes through a reverse proxy (nginx/envoy) that handles TLS termination.

**Request Flow:**
```
Client ──▶ TLS Termination ──▶ API Server ──▶ Auth Interceptor
                                    │              │
                                    │         ┌────▼────┐
                                    │         │ Rate    │
                                    │         │ Limiter │
                                    │         └────┬────┘
                                    │              │
                                    │         ┌────▼────┐
                                    │         │ Logging │
                                    │         │ Tracing │
                                    │         └────┬────┘
                                    │              │
                                    └──────────────▼──▶ Config Pipeline
```

---

### 3.2 Config Store (etcd)

The config store provides persistent, consistent storage for all configuration data.

**Why etcd:**
- **Raft consensus**: Guarantees consistency across a 3-5 node cluster
- **Watch API**: Efficient push-based change notifications (no polling)
- **MVCC**: Built-in multi-version concurrency control for versioning
- **Proven at scale**: Powers Kubernetes — battle-tested at massive scale
- **Go native**: First-class Go client library

**Key Layout:**
```
/configwave/
├── configs/                          # Current (latest) config values
│   ├── proxy/
│   │   ├── upstream/backend-1       → {"host":"10.0.0.1","port":8080}
│   │   ├── upstream/backend-2       → {"host":"10.0.0.2","port":8080}
│   │   └── ratelimit/global         → {"rps":10000,"burst":15000}
│   ├── cache/
│   │   └── redis/pool-1             → {"host":"redis-1","port":6379}
│   └── loadbalancer/
│       └── weights/us-east          → {"backend-1":70,"backend-2":30}
│
├── history/                          # Versioned history for rollback
│   ├── proxy/upstream/backend-1/
│   │   ├── v1                       → (first version)
│   │   ├── v2                       → (second version)
│   │   └── v3                       → (current version)
│   └── ...
│
└── agents/                           # Agent registry (future)
    ├── agent-proxy-001/status       → {"health":"HEALTHY","configs":5}
    └── agent-lb-002/status          → {"health":"HEALTHY","configs":3}
```

**Consistency Guarantees:**
- **Config Writes**: Linearizable (goes through Raft leader)
- **Config Reads (by default)**: Serializable (can read from any node)
- **Config Reads (strong)**: Linearizable (can force read from leader)
- **Watch**: Ordered and reliable (no missed events)

---

### 3.3 Distribution Engine

The Distribution Engine is the **heart of ConfigWave** — it pushes configs from the
store to the agents in real-time.

**Design:**
```
                    etcd Watch
                        │
                        ▼
              ┌─────────────────┐
              │  Watch Listener │  Receives config change events
              └────────┬────────┘
                       │
              ┌────────▼────────┐
              │  Target Matcher │  Determines which agents need this config
              │  (Label-based)  │  based on agent labels and config labels
              └────────┬────────┘
                       │
              ┌────────▼────────┐
              │  Fan-out Manager│  Distributes to matched agents
              └──┬──┬──┬──┬────┘
                 │  │  │  │
        ┌────────┘  │  │  └────────┐
        ▼           ▼  ▼           ▼
   ┌─────────┐ ┌─────────┐  ┌─────────┐
   │ Agent 1  │ │ Agent 2  │  │ Agent N  │
   │ Send Q   │ │ Send Q   │  │ Send Q   │
   │ (bounded)│ │ (bounded)│  │ (bounded)│
   └─────────┘ └─────────┘  └─────────┘
```

**Key Mechanisms:**

1. **Fan-out**: One config change → N agent notifications
   - Each agent has a per-connection send queue (bounded buffer)
   - Non-blocking sends: slow consumers don't block other agents

2. **Label-based Targeting**:
   ```
   Config: labels={region:us-east, role:proxy}
   Agent A: labels={region:us-east, role:proxy}  ✅ MATCH
   Agent B: labels={region:us-west, role:proxy}  ❌ NO MATCH
   Agent C: labels={region:us-east, role:cache}  ❌ NO MATCH
   ```

3. **Reconciliation Loop**:
   - Every 60s, the engine asks each agent to report its full state
   - Compares agent state with desired state in the store
   - Pushes any missing configs (handles drift from network issues)

4. **Slow Consumer Handling**:
   - If an agent's send queue is full, the oldest update is dropped
   - The reconciliation loop will catch up any missed updates
   - This prevents a single slow agent from blocking the entire system

---

### 3.4 Data Plane Agent

Agents are lightweight processes that run on each server that needs configuration.

**Lifecycle:**
```
┌──────────┐     ┌──────────┐     ┌──────────┐     ┌──────────┐
│  Start   │────▶│ Register │────▶│ Initial  │────▶│ Steady   │
│          │     │ (labels) │     │  Sync    │     │  State   │
└──────────┘     └──────────┘     └──────────┘     └──────────┘
                                                         │
                                                    ┌────▼────┐
                                                    │ Receive │◀──── gRPC Stream
                                                    │ Config  │
                                                    └────┬────┘
                                                         │
                                                    ┌────▼────┐
                                                    │ Apply   │
                                                    │ Config  │
                                                    └────┬────┘
                                                         │
                                                    ┌────▼────┐
                                                    │  ACK    │────▶ Control Plane
                                                    └─────────┘
```

**Config Application Strategies:**
| Strategy | Use Case | Example |
|---|---|---|
| **File** | Write config to disk | nginx.conf, haproxy.cfg |
| **Signal** | Send SIGHUP to reload | Nginx reload |
| **API** | Call local HTTP/gRPC API | Feature flag service |
| **Template** | Render Go template | Dynamic upstream configs |

**Resilience Features:**
- Reconnection with exponential backoff (1s → 2s → 4s → ... → 60s max)
- Local config cache (survives agent restart)
- Heartbeat-based health monitoring
- Graceful shutdown (finish applying current config)

---

### 3.5 Config Pipeline

The pipeline processes configs before they reach the store and distribution engine.

```
   Raw Input ──▶ Stage 1 ──▶ Stage 2 ──▶ Stage 3 ──▶ Stage 4 ──▶ Processed
                   │           │           │           │
                Validate    Transform   Resolve     Audit
                Schema      Env Vars    Secrets     Log
```

**Pipeline Stages:**
1. **Schema Validation**: JSON Schema validation, type checks, range validation
2. **Environment Substitution**: Replace `${ENV_VAR}` references
3. **Secret Resolution**: Resolve `vault://path/to/secret` references
4. **Cross-Reference Validation**: Check for conflicts (e.g., duplicate ports)
5. **Audit Logging**: Record who changed what and when

---

## 4. Data Flow Scenarios

### 4.1 Config Update Flow (Happy Path)

```
Operator                 API          Pipeline        etcd         Engine         Agent
   │                      │              │              │              │              │
   │── PUT /config ──────▶│              │              │              │              │
   │                      │── validate ─▶│              │              │              │
   │                      │              │── transform ─▶│              │              │
   │                      │              │              │── write ─────▶│              │
   │                      │              │              │              │── watch ──────▶
   │                      │              │              │              │              │
   │                      │              │              │              │──── target ───▶
   │                      │              │              │              │    match      │
   │                      │              │              │              │              │
   │                      │              │              │              │◀── push ──────│
   │                      │              │              │              │   (stream)    │
   │                      │              │              │              │              │
   │                      │              │              │              │              │── apply
   │                      │              │              │              │              │   config
   │                      │              │              │              │              │
   │                      │              │              │              │◀───── ACK ────│
   │                      │              │              │              │              │
   │◀── 200 OK ──────────│              │              │              │              │
   │                      │              │              │              │              │
```

### 4.2 Agent Reconnection Flow

```
Agent                    Engine                  etcd
  │                         │                      │
  │ (network partition)     │                      │
  │ ✕ ✕ ✕ ✕ ✕ ✕ ✕ ✕ ✕     │                      │
  │                         │                      │
  │ (partition heals)       │                      │
  │                         │                      │
  │── reconnect ──────────▶│                      │
  │   (with labels +       │                      │
  │    current state)       │                      │
  │                         │── compare state ────▶│
  │                         │   with desired       │
  │                         │◀── diff ────────────│
  │                         │                      │
  │◀── snapshot ───────────│  (missing configs)    │
  │   (batch push)         │                      │
  │                         │                      │
  │── ACK all ────────────▶│                      │
  │                         │                      │
  │◀── resume stream ─────│  (new changes)        │
  │                         │                      │
```

### 4.3 Config Rollback Flow

```
Operator                 API          Store (etcd)     Engine         Agent
   │                      │              │              │              │
   │── GET history ──────▶│              │              │              │
   │◀── [v1, v2, v3] ────│              │              │              │
   │                      │              │              │              │
   │── rollback to v2 ──▶│              │              │              │
   │                      │── get v2 ───▶│              │              │
   │                      │◀── v2 data ──│              │              │
   │                      │── write v4 ─▶│ (copy of v2) │              │
   │                      │              │── watch ─────▶│              │
   │                      │              │              │── push v4 ──▶│
   │                      │              │              │◀── ACK ─────│
   │◀── 200 OK ──────────│              │              │              │
```

---

## 5. Scalability Considerations

### Connection Model
- Each agent maintains **ONE** long-lived gRPC stream
- The server uses **goroutine-per-agent** for send loops
- Memory per agent: ~2-5 KB (metadata + send buffer)
- **1000 agents ≈ 2-5 MB** server memory for connections

### Fan-out Performance
- Config change → label matching: O(N) where N = connected agents
- With label indexing: O(M) where M = matching agents
- Target: < 100ms distribution latency for 1000 agents

### etcd Considerations
- Recommended cluster size: 3 or 5 nodes
- Max recommended KV size: 1.5 MB per value
- Max recommended total data: 8 GB
- Watch channels are memory-efficient (delta-based)

### Horizontal Scaling Strategy
```
┌──────────────────────────────────────────────┐
│              Load Balancer                    │
│         (gRPC-aware / L7)                    │
└───┬──────────┬──────────┬────────────────────┘
    │          │          │
┌───▼───┐  ┌──▼────┐  ┌──▼────┐
│Server │  │Server │  │Server │    ◀── Stateless API
│  1    │  │  2    │  │  3    │       (share etcd)
└───┬───┘  └──┬────┘  └──┬────┘
    │         │          │
    └─────────┼──────────┘
              │
      ┌───────▼────────┐
      │   etcd Cluster  │    ◀── Single source of truth
      │  (3-5 nodes)    │
      └────────────────┘
```

---

## 6. Failure Modes & Recovery

| Failure | Impact | Recovery |
|---|---|---|
| Single etcd node down | No impact (Raft majority) | Auto-recovery |
| etcd leader election | Brief write pause (~100ms) | Automatic |
| etcd cluster loss | Config writes fail; reads from cache | Manual intervention |
| Server crash | Connected agents disconnect | Agents reconnect to another server |
| Agent crash | Local configs stale | Agent restarts and resyncs |
| Network partition | Agents can't receive updates | Local cache + reconciliation on heal |
| Slow consumer agent | Events dropped for that agent | Reconciliation catches up |
| Bad config pushed | Applied to targeted agents | Rollback via API + reconcile |

---

## 7. Security Architecture

- **Transport**: All gRPC connections use TLS; mTLS for agent-to-server
- **Authentication**: Agent identity verified via mTLS certificate CN
- **Authorization**: Namespace-based RBAC (agents can only subscribe to allowed namespaces)
- **Secrets**: Never stored in config values; use `vault://` references resolved at apply-time
- **Audit**: All config mutations logged with who/what/when
- **Network**: Server binds to localhost; external access through reverse proxy only

---

## 8. Observability

### Metrics (Prometheus)
| Metric | Type | Description |
|---|---|---|
| `configwave_configs_total` | Gauge | Total config items |
| `configwave_distribution_latency_seconds` | Histogram | Config write → agent receipt |
| `configwave_agents_connected` | Gauge | Connected agent count |
| `configwave_stream_errors_total` | Counter | gRPC stream errors |
| `configwave_config_changes_total` | Counter | Config mutations per namespace |
| `configwave_reconciliation_drift_total` | Counter | Drift events detected |
| `configwave_agent_ack_latency_seconds` | Histogram | Agent acknowledgement latency |

### Tracing (OpenTelemetry)
- Full trace from API request → Pipeline → Store → Engine → Agent
- Span annotations for each pipeline stage
- Context propagation across gRPC streams

### Health Checks
- `/health/ready`: Server ready to serve traffic
- `/health/live`: Server process is alive
- Component-level checks: etcd connectivity, distribution engine status
