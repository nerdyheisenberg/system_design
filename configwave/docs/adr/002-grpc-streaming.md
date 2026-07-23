# ADR-002: gRPC Bidirectional Streaming for Config Distribution

## Status
**Accepted**

## Context

ConfigWave needs to distribute configuration updates from the control plane
to potentially thousands of data plane agents. The distribution mechanism
must support:

1. **Low latency**: Config changes should reach agents in <100ms
2. **Scalability**: Support 1000+ concurrent agent connections
3. **Reliability**: No config updates should be silently lost
4. **Bidirectionality**: Agents need to send ACKs and heartbeats back
5. **Efficiency**: Minimize bandwidth and CPU overhead per connection

The alternatives considered:
- **HTTP polling** (agents poll the server every N seconds)
- **HTTP long-polling** (agents hold open HTTP connections)
- **WebSocket** (full-duplex over HTTP upgrade)
- **gRPC bidirectional streaming** (persistent HTTP/2 streams)
- **Message queue** (Kafka, NATS, RabbitMQ)

## Decision

We chose **gRPC bidirectional streaming** for agent-to-server communication.

## Rationale

### Comparison

| Criteria | HTTP Poll | Long-Poll | WebSocket | gRPC Stream | Message Queue |
|---|---|---|---|---|---|
| Latency | High (poll interval) | Medium | Low | **Lowest** | Low |
| Scalability | Poor (N req/s) | Medium | Good | **Excellent** | Excellent |
| Bidirectional | No | No | Yes | **Yes** | Separate channels |
| Type safety | No | No | No | **Yes (Protobuf)** | Depends |
| Backpressure | N/A | N/A | Manual | **Built-in** | Built-in |
| Connection cost | New conn per poll | 1 conn held | 1 conn | **1 conn (HTTP/2)** | Broker overhead |
| Go ecosystem | Standard | Standard | gorilla/ws | **google.golang.org/grpc** | Various |
| Operational | Simple | Simple | Simple | **Simple** | Complex (broker) |

### Key Factors

1. **gRPC streaming is purpose-built for this**: A long-lived bidirectional
   stream is exactly the right abstraction for "server pushes configs, agent
   sends ACKs." No polling delay, no wasted connections.

2. **HTTP/2 multiplexing**: gRPC uses HTTP/2, which multiplexes multiple
   streams over a single TCP connection. This is more efficient than
   WebSocket (one stream per connection).

3. **Protobuf type safety**: All messages are strongly typed via Protobuf.
   No JSON parsing errors, no schema mismatches. The compiler catches
   breaking changes.

4. **Built-in flow control**: gRPC has HTTP/2 flow control for backpressure.
   If an agent can't keep up, the server naturally slows down rather than
   buffering unboundedly.

5. **No extra infrastructure**: Unlike a message queue, gRPC streaming
   doesn't require deploying and operating additional infrastructure
   (Kafka cluster, NATS server, etc.).

6. **Same protocol for API**: The Config API is already gRPC-based, so
   using gRPC for distribution means one protocol, one set of interceptors,
   one TLS configuration.

### Why Not a Message Queue?

A message queue (Kafka, NATS) would work but adds operational complexity:
- Another system to deploy, monitor, and maintain
- Agents need queue client libraries in addition to gRPC
- Message ordering guarantees vary by queue
- For our use case (direct push to known agents), a broker is unnecessary
  middleware — the server already knows exactly which agents need which configs

### Tradeoffs

- **Server statefulness**: The server maintains per-agent state (goroutine,
  send buffer). This means agent connections are "sticky" to a server instance.
  Mitigated by: agents can reconnect to any server; state is reconstructed
  from etcd.

- **Connection limits**: Each server has a practical limit of ~10K concurrent
  gRPC streams. For >10K agents, multiple server instances behind a
  gRPC-aware load balancer are needed.

## Consequences

- The distribution engine must manage goroutine lifecycle carefully
  (one goroutine per agent for the send loop)
- Agent reconnection logic must handle server restarts gracefully
- Load balancing must be gRPC-aware (L7) for proper stream distribution
- Monitoring must track per-stream health (not just per-connection)
