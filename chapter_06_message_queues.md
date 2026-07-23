# Chapter 6: Message Queues, Event Streaming & Async Processing

> *"If a service can't handle the traffic, put a queue in front of it."*

---

## 6.1 Synchronous vs Asynchronous Communication

```
  SYNCHRONOUS (REST/gRPC):
  ┌────────┐   request    ┌────────┐   request    ┌────────┐
  │Service │─────────────▶│Service │─────────────▶│Service │
  │   A    │◀─────────────│   B    │◀─────────────│   C    │
  └────────┘   response   └────────┘   response   └────────┘
  
  A WAITS for B, B WAITS for C. If C is slow, everything is slow.
  If C is down, everything fails. Tight coupling!

  ASYNCHRONOUS (Message Queue):
  ┌────────┐   publish    ┌────────────┐   consume   ┌────────┐
  │Service │─────────────▶│  Message   │─────────────▶│Service │
  │   A    │              │   Queue    │              │   B    │
  └────────┘              │ (Kafka/RMQ)│              └────────┘
  A continues immediately. └────────────┘ B processes when ready.

  ✅ Decoupled: A doesn't know about B
  ✅ Resilient: If B is down, messages wait in queue
  ✅ Buffering: Queue absorbs traffic spikes
  ✅ Scalability: Add more consumers as needed
  ❌ Complexity: Harder to debug, trace, test
  ❌ Eventual consistency: B processes later
  ❌ Message ordering challenges
```

## 6.2 Message Queue Patterns

```
  1. POINT-TO-POINT (Queue):
     One message → ONE consumer
     ┌──────┐    ┌──────────┐    ┌──────────┐
     │Sender│───▶│  Queue   │───▶│Consumer A│  ← Only A or B gets it
     └──────┘    └──────────┘    └──────────┘
                                 ┌──────────┐
                                 │Consumer B│  ← competing consumers
                                 └──────────┘
     USE: Task queues, job processing, order fulfillment

  2. PUBLISH-SUBSCRIBE (Topic):
     One message → ALL subscribers
     ┌──────┐    ┌──────────┐    ┌──────────┐
     │Sender│───▶│  Topic   │───▶│Consumer A│  ← A gets it
     └──────┘    └──────────┘───▶┌──────────┐
                                 │Consumer B│  ← B also gets it
                                 └──────────┘
     USE: Event broadcasting, notifications, data sync

  3. FAN-OUT:
     One event triggers multiple independent actions
     ┌──────┐    ┌────────┐    ┌───────────────┐
     │Order │───▶│"order  │───▶│ Email Service │
     │Service│   │created"│───▶│ Inventory Svc │
     └──────┘    │ event  │───▶│ Analytics Svc │
                 └────────┘    └───────────────┘

  4. DEAD LETTER QUEUE:
     Messages that fail processing go to a separate queue
     ┌──────┐    ┌──────────┐    ┌──────────┐    Fail x3    ┌──────────┐
     │Sender│───▶│  Queue   │───▶│Consumer  │──────────────▶│  DLQ     │
     └──────┘    └──────────┘    └──────────┘               └──────────┘
                                                             ↓
                                                    Manual investigation
```

## 6.3 Apache Kafka — Deep Dive

```
┌─────────────────────────────────────────────────────────────────────┐
│                    KAFKA ARCHITECTURE                                 │
│                                                                      │
│  ┌──────────┐    ┌──────────┐    ┌──────────┐                      │
│  │Producer 1│    │Producer 2│    │Producer 3│                      │
│  └────┬─────┘    └────┬─────┘    └────┬─────┘                      │
│       │               │               │                             │
│       └───────────────┬┴───────────────┘                            │
│                       │                                              │
│  ┌────────────────────▼─────────────────────────────┐               │
│  │              KAFKA CLUSTER                         │               │
│  │                                                    │               │
│  │  Topic: "orders"                                   │               │
│  │  ┌─────────────────────────────────────────────┐  │               │
│  │  │  Partition 0 │ [msg0][msg3][msg6][msg9]     │  │               │
│  │  │  Partition 1 │ [msg1][msg4][msg7][msg10]    │  │               │
│  │  │  Partition 2 │ [msg2][msg5][msg8][msg11]    │  │               │
│  │  └─────────────────────────────────────────────┘  │               │
│  │                                                    │               │
│  │  Each partition is an ORDERED, IMMUTABLE sequence  │               │
│  │  of messages (append-only log)                     │               │
│  │                                                    │               │
│  │  Broker 1: Partition 0 (leader), Partition 1 (replica)           │
│  │  Broker 2: Partition 1 (leader), Partition 2 (replica)           │
│  │  Broker 3: Partition 2 (leader), Partition 0 (replica)           │
│  └──────────────────────────────────────────────────────────────┘    │
│                       │                                              │
│       ┌───────────────┼────────────────┐                            │
│       │               │                │                             │
│  ┌────▼─────┐    ┌───▼──────┐    ┌───▼──────┐                     │
│  │Consumer 1│    │Consumer 2│    │Consumer 3│                     │
│  │(Group:   │    │(Group:   │    │(Group:   │                     │
│  │ "order-  │    │ "order-  │    │ "order-  │                     │
│  │ process")│    │ process")│    │ process")│                     │
│  └──────────┘    └──────────┘    └──────────┘                     │
│                                                                      │
│  Each consumer in a GROUP reads from DIFFERENT partitions            │
│  (parallel processing, no duplication within a group)                │
└─────────────────────────────────────────────────────────────────────┘
```

### Why Kafka Is So Fast

```
  1. SEQUENTIAL I/O:
     Kafka appends to end of log file (sequential disk writes)
     Sequential disk I/O ≈ 600MB/s (nearly as fast as memory!)
     Random disk I/O ≈ 100KB/s (6000x slower!)

  2. ZERO-COPY:
     Data goes: Disk → Kernel buffer → Network buffer → Client
     Traditional: Disk → Kernel → User space → Kernel → Network
     Kafka skips the user-space copy using sendfile() syscall

  3. BATCHING:
     Producers batch messages before sending (reduce network calls)
     Consumers receive batches (fewer round trips)

  4. COMPRESSION:
     Batches can be compressed (gzip, snappy, lz4, zstd)
     Compressed ONCE, decompressed by consumer

  5. PAGE CACHE:
     Relies on OS page cache for reads (no separate cache layer)
     Warm data is served from memory without Kafka doing anything

  RESULT: A single Kafka broker can handle 1 MILLION messages/second!
```

### Kafka vs RabbitMQ

```
┌──────────────────┬──────────────────────┬──────────────────────────┐
│                  │ Kafka                │ RabbitMQ                  │
├──────────────────┼──────────────────────┼──────────────────────────┤
│ Model            │ Distributed log      │ Message broker            │
│ Messages         │ Persisted on disk    │ Deleted after consumption │
│ Consumers        │ Pull (consumers poll)│ Push (broker pushes)      │
│ Ordering         │ Per partition        │ Per queue                 │
│ Throughput       │ Millions/sec         │ Thousands/sec             │
│ Replay           │ Yes (re-read old)    │ No (once consumed, gone) │
│ Routing          │ Simple (topics)      │ Complex (exchanges, keys) │
│ Protocol         │ Custom binary        │ AMQP (standardized)       │
├──────────────────┼──────────────────────┼──────────────────────────┤
│ Best for         │ Event streaming,     │ Task queues, RPC,         │
│                  │ data pipelines,      │ complex routing,          │
│                  │ event sourcing,      │ request/reply pattern,   │
│                  │ real-time analytics  │ background jobs           │
└──────────────────┴──────────────────────┴──────────────────────────┘

  DECISION:
  - Need event replay / audit log? → KAFKA
  - Need complex routing rules? → RABBITMQ
  - Need very high throughput? → KAFKA
  - Need request/reply pattern? → RABBITMQ
  - Need both? → Use both! Kafka for events, RabbitMQ for tasks
```

## 6.4 Event-Driven Architecture Patterns

### Event Sourcing

```
  Traditional: Store CURRENT state
  Event Sourcing: Store all EVENTS that led to current state

  Traditional Bank Account:
  ┌──────────────────┐
  │ account_id: 123  │
  │ balance: $150    │  ← Only the final state
  └──────────────────┘

  Event-Sourced Bank Account:
  ┌──────────────────────────────────────────────┐
  │ Event 1: AccountCreated(id=123, amount=$0)   │
  │ Event 2: Deposited(id=123, amount=$200)      │
  │ Event 3: Withdrawn(id=123, amount=$50)       │
  │ → Current state: $150 (replay events to get) │
  └──────────────────────────────────────────────┘

  ✅ Complete audit trail
  ✅ Can rebuild state at any point in time
  ✅ Natural fit for Kafka (immutable, append-only log)
  ❌ Query current state requires projection (materialized view)
  ❌ Storage grows over time (compaction helps)
```

### CQRS (Command Query Responsibility Segregation)

```
  Separate the WRITE model from the READ model:

  ┌──────────────┐         ┌──────────────────────────────────┐
  │   COMMANDS   │         │             QUERIES               │
  │   (Writes)   │         │             (Reads)               │
  │              │         │                                   │
  │  ┌────────┐  │  Event  │  ┌─────────────┐  ┌───────────┐ │
  │  │ API    │──┼────────▶│  │ Event       │──│ Read      │ │
  │  │        │  │  Stream │  │ Processor   │  │ Database  │ │
  │  └───┬────┘  │         │  └─────────────┘  │(optimized │ │
  │      │       │         │                    │ for reads)│ │
  │  ┌───┴────┐  │         │         ┌─────────┴───────────┘ │
  │  │Write DB│  │         │         │                         │
  │  │(events)│  │         │    ┌────┴────┐                   │
  │  └────────┘  │         │    │Read API │                   │
  └──────────────┘         │    └─────────┘                   │
                           └──────────────────────────────────┘

  Write DB: Optimized for writes (event store, normalized)
  Read DB: Optimized for reads (denormalized, materialized views)

  USE WHEN: Read patterns differ significantly from write patterns
  EXAMPLE: E-commerce — writes go to normalized DB,
           reads come from denormalized product catalog
```

---

**Next Chapter**: [Chapter 7: Microservices Architecture →](chapter_07_microservices.md)
