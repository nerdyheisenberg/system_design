# Chapter 20: Interview Questions & Meta-Strategy

> *"The system design interview is not about the perfect answer — it's about showing HOW you think."*

---

## 20.1 The Meta-Strategy — How to WIN the Interview

```
┌──────────────────────────────────────────────────────────────────────────┐
│              BEFORE THE INTERVIEW                                         │
│                                                                           │
│  ✅ Practice 3-5 designs on whiteboard/paper (45 min each)              │
│  ✅ Know estimation numbers COLD (QPS table, storage sizes)             │
│  ✅ Have your "default stack": PostgreSQL + Redis + Kafka + S3          │
│  ✅ Prepare 2-3 "deep dive" topics you can talk about for 10 min       │
│     (e.g., "I know Redis internals deeply" or "I've built rate limiters")│
│  ✅ Practice explaining trade-offs out loud (not in your head!)        │
└──────────────────────────────────────────────────────────────────────────┘

┌──────────────────────────────────────────────────────────────────────────┐
│              DURING THE INTERVIEW (45 min)                                │
│                                                                           │
│  Minutes 0-5:  REQUIREMENTS (ask 5-7 clarifying questions)              │
│  Minutes 5-8:  ESTIMATION (show you can do napkin math)                 │
│  Minutes 8-15: HIGH-LEVEL DESIGN (draw components, API, data model)    │
│  Minutes 15-35: DEEP DIVE (this is where you WIN or LOSE!)             │
│  Minutes 35-40: TRADE-OFFS (justify decisions with alternatives)        │
│  Minutes 40-45: WRAP-UP (monitoring, future improvements)               │
│                                                                           │
│  KEY BEHAVIORS:                                                          │
│  ├── DRIVE the conversation. Don't wait for interviewer to ask.        │
│  │   "Let me now deep dive into the most critical component..."        │
│  ├── THINK OUT LOUD. Silence is your enemy.                            │
│  │   "I'm considering two options here: A and B. A is better because..."│
│  ├── CHECK IN with interviewer every 10 minutes.                       │
│  │   "Would you like me to go deeper here, or move to another area?"  │
│  └── ACKNOWLEDGE trade-offs. Never claim your design is perfect.       │
│      "The weakness of this approach is X. I'd mitigate with Y."       │
└──────────────────────────────────────────────────────────────────────────┘
```

## 20.2 Top 50 Interview Questions with Quick Answers

### Category: Fundamentals

```
Q1: "What happens when you type google.com in a browser?"
A: DNS lookup (browser cache → OS → ISP → recursive) → TCP handshake →
   TLS handshake → HTTP GET → server processes → response → browser renders.
   Mention: DNS caching, CDN intercept, keep-alive connections.

Q2: "How would you design a system to handle 1 million QPS?"
A: Horizontal scaling: LB → stateless servers → read replicas → cache
   (Redis: 100K+ QPS per instance) → CDN for static → sharding for write.
   "At 1M QPS, the answer is: cache everything, shard writes, serve from edge."

Q3: "SQL vs NoSQL — when to use each?"
A: SQL: ACID needed, complex queries, relationships (orders, payments).
   NoSQL: Flexible schema, massive write throughput, simple access patterns (logs, chat).
   "In practice, I use both: PostgreSQL for core data, Redis for cache, 
   Elasticsearch for search."

Q4: "Explain CAP theorem with a real example."
A: During network partition, choose Consistency or Availability.
   "Amazon's shopping cart: AP (always writable, stale OK).
    Amazon's checkout: CP (must be consistent, reject if uncertain)."

Q5: "How do you ensure exactly-once processing?"
A: "True exactly-once is impossible in distributed systems. We approximate:
   At-least-once delivery (Kafka acks=all) + idempotent consumer 
   (check if message_id already processed in DB before acting)."
```

### Category: Database & Storage

```
Q6: "How does database sharding work? What are the challenges?"
A: Split data by shard key (hash or range). Challenges: cross-shard
   joins, transactions, resharding, hotspots. "I'd avoid sharding until
   a single node can't handle the write throughput."

Q7: "Explain database indexing. When NOT to use an index?"
A: B-tree sorted structure → O(log N) lookups. Don't index: low
   cardinality columns, write-heavy tables, rarely queried columns.

Q8: "How do you handle database migrations with zero downtime?"
A: Expand-contract pattern: 1) Add new column (nullable), 2) Dual-write
   to old+new, 3) Backfill old data, 4) Switch reads to new, 5) Drop old.

Q9: "Redis vs Memcached?"
A: Redis: Data structures (lists, sets, sorted sets), persistence, pub/sub,
   Lua scripting. Memcached: Simpler, multi-threaded, slightly faster for
   pure key-value cache. "I almost always choose Redis for versatility."

Q10: "How does Cassandra handle writes so fast?"
A: LSM-tree: Writes go to MemTable (RAM) → flush to SSTables (disk, sequential).
   No random I/O. Compaction merges SSTables in background.
```

### Category: Distributed Systems

```
Q11: "How does consistent hashing work?"
A: Hash ring. Keys and nodes on same ring. Key → nearest clockwise node.
   Adding node → only K/N keys move (not all). Virtual nodes for balance.

Q12: "What is a distributed lock? How to implement?"
A: Redis: SET lock_key unique_id NX EX 30. Check unique_id before release.
   Better: Redlock (lock across multiple Redis masters).
   Best: etcd/ZooKeeper lease-based locks with fencing tokens.

Q13: "Explain the Raft consensus algorithm."
A: Leader election + log replication. Leader sends entries to followers.
   Commit when majority ACK. Leader dies → election timeout → new leader
   must have all committed entries.

Q14: "What is a Bloom filter?"
A: Probabilistic set membership. Can say "definitely not in set" or
   "probably in set" (false positives). k hash functions, m-bit array.
   10M items, 1% FP → ~12MB. Used in DB (avoid disk reads), crawlers.

Q15: "How do you handle clock skew in distributed systems?"
A: Lamport/Vector clocks for ordering. Google TrueTime for bounded uncertainty.
   NTP for physical clock sync (< 1ms in same DC). "Use server timestamps,
   not client timestamps, for ordering."
```

### Category: Architecture

```
Q16: "Microservices vs Monolith — when to choose each?"
A: Monolith: < 10 engineers, early product, rapid iteration.
   Microservices: Multiple teams, different scaling needs, independent deploys.
   "Start monolith, split when team or scaling forces you to."

Q17: "How does an API Gateway work?"
A: Single entry point: auth, rate limiting, routing, SSL termination,
   protocol translation (REST→gRPC), request aggregation.

Q18: "Explain the Circuit Breaker pattern."
A: Closed → Open (after N failures, fast-fail all calls) → Half-Open
   (test one request) → Closed (if success). Prevents cascading failures.

Q19: "What is event sourcing?"
A: Store events instead of current state. Replay events to rebuild state.
   Complete audit trail. Used in financial systems, order tracking.

Q20: "How do you design for failure?"
A: Redundancy (multi-AZ), circuit breakers, timeouts (< 3s), retries
   with backoff, graceful degradation (cached fallback), load shedding,
   chaos testing (Chaos Monkey).
```

### Category: Real-World Scenarios

```
Q21: "A service is slow. How do you debug?"
A: 1. Check metrics (P99 latency, error rate) 2. Distributed traces (Jaeger)
   3. Check downstream dependencies 4. DB slow query log 5. Resource
   saturation (CPU, memory, disk I/O) 6. Recent deployments?

Q22: "Your database is running out of space. What do you do?"
A: Short term: Add disk, archive old data (S3 Glacier), drop unused indexes.
   Medium term: Read replicas for read offload, vertical scaling.
   Long term: Shard, CQRS (separate read/write stores), data retention policies.

Q23: "How would you migrate from monolith to microservices?"
A: Strangler Fig pattern. 1. Identify bounded contexts. 2. Extract one
   service at a time (start with least coupled). 3. Dual write during
   migration. 4. Gradually route traffic to new service.

Q24: "How do you handle a DDoS attack?"
A: Layer 1: AWS Shield (volumetric). Layer 2: WAF (rate limiting, IP blocking).
   Layer 3: CDN absorbs traffic. Layer 4: API rate limiting (per user/IP).
   Layer 5: Auto-scaling to handle legitimate traffic spikes.

Q25: "Design a global leader election."
A: etcd with Raft consensus. Lease-based leadership. Leader renews lease
   every 10s. If lease expires → new election. Fencing token prevents
   stale leader from acting.
```

### Category: Design Deep Dives

```
Q26-30: Rate Limiter, URL Shortener, Chat — See Chapters 11-13
Q31-35: News Feed, Video, KV Store — See Chapters 14-16
Q36-40: Ride-Share, E-Commerce — See Chapters 17-18
Q41-45: Notification, Autocomplete, File Storage — See Chapter 19

Q46: "How would you design a metrics/monitoring system?"
A: Agents → time-series DB (Prometheus/InfluxDB) → Grafana dashboards.
   Pull model (Prometheus scrapes) vs Push model (agents push).
   Retention: 15s resolution for 2 weeks, downsample to 1min for 1 year.

Q47: "Design a distributed task scheduler."
A: Task queue (Redis/SQS) + worker pool. Cron → scheduler creates tasks →
   queue → workers pull. Retry failed tasks. Dead letter queue after N fails.
   Exactly-once: Idempotency key per task.

Q48: "Design a Content Delivery Network."
A: Edge servers in 200+ PoPs. User → DNS → nearest edge → cache hit?
   Return. Miss? Fetch from origin, cache, return. Cache key: URL + headers.
   Purge: API to invalidate cached content globally.

Q49: "Design a real-time analytics dashboard."
A: Event stream (Kafka) → Stream processor (Flink/Kafka Streams) →
   Pre-aggregate into Redis (counters, HyperLogLog for uniques) →
   Dashboard reads from Redis (sub-ms). Historical: Kafka → ClickHouse.

Q50: "Design a payment system."
A: Idempotency key per payment (prevent double charge).
   State machine: PENDING → AUTHORIZED → CAPTURED → SETTLED.
   Retry with exponential backoff. Reconciliation job compares with
   payment provider. PCI-DSS compliance (tokenize card numbers).
```

## 20.3 Common Mistakes to Avoid

```
┌──────────────────────────────────────────────────────────────────────────┐
│  MISTAKES THAT COST OFFERS:                                              │
│                                                                           │
│  ❌ Jumping to solution without clarifying requirements                  │
│  ❌ Designing for 1000 users with infrastructure for 1B                 │
│  ❌ Not discussing trade-offs ("This is the best approach")             │
│  ❌ Naming technologies without explaining WHY                          │
│  ❌ Ignoring failure scenarios                                           │
│  ❌ Not managing time (spending 20 min on requirements)                 │
│  ❌ Drawing a diagram and stopping (no deep dive)                       │
│  ❌ Being defensive when interviewer challenges your design             │
│  ❌ Using buzzwords you can't explain (blockchain, GraphQL, k8s)       │
│  ❌ Forgetting about security, monitoring, and operations              │
│                                                                           │
│  ✅ WHAT GETS YOU HIRED:                                                 │
│  "I chose X because of these trade-offs..."                             │
│  "At this scale, the bottleneck would be..."                            │
│  "If this component fails, we handle it by..."                          │
│  "An alternative approach would be... but I prefer... because..."       │
│  "Let me check — should I go deeper here or move to another area?"     │
└──────────────────────────────────────────────────────────────────────────┘
```

---

## 🎯 Final Checklist Before Your Interview

```
  □ Can I do back-of-envelope estimation in 2 minutes?
  □ Can I explain CAP/PACELC and apply it to my design?
  □ Can I design 5 different systems end-to-end in 45 min each?
  □ Do I know trade-offs for: SQL vs NoSQL, REST vs gRPC, push vs pull?
  □ Can I explain at least 3 caching strategies and when to use each?
  □ Do I know how Kafka, Redis, and PostgreSQL work internally?
  □ Can I handle "what if" follow-ups: "What at 100x scale?"
  □ Can I explain failure modes and how I handle them?
  □ Can I draw a clear architecture diagram with data flow?
  □ Have I practiced explaining my design OUT LOUD?
```

---

**Congratulations! 🎉 You've completed the Advanced System Design Mastery curriculum.**

*Go build systems that scale, and ace those interviews!*
