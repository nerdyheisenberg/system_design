# Chapter 6: Message Queues & Event Streaming

> *"Decoupling is the art of letting services fail independently."*

---

## 6.1 Why Message Queues?

```
  WITHOUT QUEUE (Synchronous):
  Order Service ──HTTP──▶ Payment Service ──HTTP──▶ Email Service
  If Email is down → Payment hangs → Order hangs → USER SEES ERROR!

  WITH QUEUE (Asynchronous):
  Order Service ──▶ [Kafka] ──▶ Payment Service
                              ──▶ Email Service (processes when ready)
  If Email is down → Orders and Payments continue working! ✅
```

## 6.2 Kafka vs RabbitMQ — The Real Decision

```
┌──────────────────────┬───────────────────────┬──────────────────────────┐
│                      │ Apache Kafka           │ RabbitMQ                  │
├──────────────────────┼───────────────────────┼──────────────────────────┤
│ Model                │ Distributed log        │ Message broker            │
│ Messages after read  │ KEPT (configurable)    │ DELETED after ACK        │
│ Throughput           │ Millions/sec           │ Thousands/sec            │
│ Ordering             │ Per partition          │ Per queue                │
│ Replay               │ ✅ Read from any offset│ ❌ Once consumed, gone  │
│ Consumer groups      │ ✅ Multiple groups     │ One consumer per queue   │
│ Routing              │ Topic-based only       │ Rich (topic, fanout,     │
│                      │                        │ headers, routing keys)   │
│ Best for             │ Event streaming, ETL,  │ Task queues, RPC,       │
│                      │ CDC, analytics         │ complex routing          │
│ Used by              │ LinkedIn, Uber, Netflix│ Many web apps, Celery   │
└──────────────────────┴───────────────────────┴──────────────────────────┘
```

## 6.3 Kafka Internals

```
  KAFKA ARCHITECTURE:
  ┌──────────────────────────────────────────────────────────────────────┐
  │  Producer ──▶ Topic: "orders" ──▶ Consumer Group A (order-processor)│
  │                    │               Consumer Group B (analytics)      │
  │                    │               Consumer Group C (search-indexer) │
  │                    │                                                  │
  │  Topic "orders" has 3 partitions:                                    │
  │  ┌─────────────────┐                                                │
  │  │ Partition 0:     │ [msg1][msg3][msg6][msg9]...                   │
  │  │ Partition 1:     │ [msg2][msg5][msg8]...                         │
  │  │ Partition 2:     │ [msg4][msg7][msg10]...                        │
  │  └─────────────────┘                                                │
  │                                                                       │
  │  KEY CONCEPTS:                                                       │
  │  Partition key: hash(order_id) % 3 → determines partition           │
  │                 Same key ALWAYS goes to same partition → ORDERING   │
  │  Consumer group: Each partition consumed by exactly ONE consumer    │
  │                  3 partitions, 3 consumers = perfect parallelism    │
  │  Offset: Each consumer tracks where it is in each partition        │
  │  ISR (In-Sync Replicas): Replicas caught up with leader            │
  │  acks=all: Wait for ALL ISR replicas before ACK (strongest)       │
  └──────────────────────────────────────────────────────────────────────┘

  DELIVERY GUARANTEES:
  ├── At-most-once:  acks=0, fire-and-forget. May lose messages.
  ├── At-least-once: acks=all + consumer commits AFTER processing.
  │                  May duplicate → make consumers IDEMPOTENT.
  └── Exactly-once:  Kafka transactions + idempotent producer.
                     enable.idempotence=true + transactional.id
```

## 6.4 Event Sourcing & CQRS

```
  EVENT SOURCING:
  Instead of storing CURRENT state, store every EVENT that happened.

  Traditional: users table: {id: 1, name: "Rohit", email: "r@mail.com"}
  Event sourced:
    Event 1: UserCreated {id: 1, name: "Rohit", email: "r@old.com"}
    Event 2: EmailChanged {id: 1, new_email: "r@mail.com"}
    Event 3: NameChanged  {id: 1, new_name: "Rohit S."}
  
  Current state = replay all events from beginning.
  ✅ Complete audit trail. ✅ Can rebuild state at any point in time.
  ❌ Complex queries. ❌ Event schema evolution is hard.
  Use: Financial systems, order tracking, audit-critical domains.

  CQRS (Command Query Responsibility Segregation):
  ┌──────────────────────────────────────────────────────────────────┐
  │  WRITES (Commands):          READS (Queries):                    │
  │  ┌────────┐                  ┌────────────────┐                 │
  │  │ Write  │──▶ Event Store   │ Read-optimized │                 │
  │  │ Model  │   (normalized)   │ Materialized   │ ◀── User reads │
  │  └────────┘        │         │ Views          │                 │
  │                    │         │ (denormalized)  │                 │
  │                    └────▶    │ (Elasticsearch, │                 │
  │              Events published│  Redis, etc.)  │                 │
  │                              └────────────────┘                 │
  │                                                                   │
  │  Write model: Normalized, optimized for consistency              │
  │  Read model: Denormalized, optimized for query patterns          │
  │  Connected by: Kafka events (eventual consistency between them) │
  └──────────────────────────────────────────────────────────────────┘
  
  Use: E-commerce catalog (write: normalized DB, read: Elasticsearch)
```

---

**Next Chapter**: [Chapter 7: Microservices Architecture Deep Dive →](chapter_07_microservices.md)
