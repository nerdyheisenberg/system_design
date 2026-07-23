# Chapter 9: System Design Patterns & Building Blocks

> *"Great designs are not invented from scratch — they are assembled from proven building blocks."*

---

## 9.1 Consistent Hashing

```
  PROBLEM: hash(key) % N → Adding/removing server rehashes EVERYTHING.

  CONSISTENT HASHING:
  Arrange servers on a hash ring (0 to 2^32):

  ┌──────────────────────────────────────────────────────┐
  │                   Hash Ring                           │
  │              A (hash=50)                             │
  │            ╱                ╲                         │
  │          ╱                    ╲                       │
  │      D (hash=300)         B (hash=120)              │
  │          ╲                    ╱                       │
  │            ╲                ╱                         │
  │              C (hash=230)                            │
  │                                                       │
  │  Key "user:42" hashes to 75 → walk clockwise → B    │
  │  Key "user:99" hashes to 250 → walk clockwise → D   │
  └──────────────────────────────────────────────────────┘

  Add server E (hash=160):
  Only keys between B(120) and E(160) move! NOT all keys!
  
  VIRTUAL NODES: Each server gets 100-200 positions on the ring.
  Ensures even distribution even with few servers.
  
  Used by: Cassandra, DynamoDB, Memcached, Akamai CDN
```

## 9.2 Bloom Filter

```
  "Is this element IN the set?" — Space-efficient probabilistic answer.

  False positives possible: "Maybe yes" (might be wrong)
  False negatives NEVER:   "Definitely no" (always correct)

  Use cases:
  ├── "Has this URL been crawled before?" (web crawler dedup)
  ├── "Does this key exist in the database?" (avoid disk lookup)
  ├── "Is this username taken?" (quick check before DB query)
  └── "Has this email been sent?" (notification dedup)

  Implementation: Bit array + K hash functions.
  k=7 hash functions, m=10M bits → 1.22 MB for 1M items, 0.1% FP rate!
```

## 9.3 Write-Ahead Log (WAL)

```
  Every database change → FIRST write to append-only log, THEN apply.

  If server crashes mid-write:
  ├── WAL survived on disk (sequential write = fast + durable)
  ├── On restart: replay WAL to recover incomplete operations
  └── Data is NEVER corrupted or partially written

  Used by: PostgreSQL (pg_wal), MySQL (redo log), RocksDB, Kafka
```

## 9.4 Idempotency

```
  Making the same request N times has the SAME effect as making it once.

  WHY CRITICAL: Networks are unreliable. Clients retry. Without 
  idempotency, user gets charged twice!

  IMPLEMENTATION:
  Client: POST /payment {idempotency_key: "uuid-abc-123", amount: 100}
  Server:
    1. Check Redis: "Is idempotency_key uuid-abc-123 already processed?"
    2. YES → return previous result (don't process again!)
    3. NO → process payment, store result with key, TTL 24 hours
  
  Used by: Stripe (Idempotency-Key header), Amazon, all payment APIs
```

## 9.5 Geospatial Indexing

```
  PROBLEM: "Find all restaurants within 5km of my location"

  GEOHASH: Encode lat/lng into a string (e.g., "9q8yyk8...")
  ├── Longer prefix = more precision
  ├── Nearby locations share same prefix
  ├── Store as string index, range query on prefix
  └── Used by: Redis GEO, Elasticsearch, DynamoDB

  QUADTREE: Recursively divide 2D space into 4 quadrants.
  ├── Each node: either 4 children or leaf (contains points)
  ├── Split when leaf has > K points
  ├── Great for non-uniform distribution (dense cities, sparse rural)
  └── Used by: Uber (modified quadtree for driver locations)

  ┌──────────────┬──────────────────────┬──────────────────────────┐
  │ Method       │ Best for             │ Weakness                  │
  ├──────────────┼──────────────────────┼──────────────────────────┤
  │ GeoHash      │ Proximity search     │ Edge effects at borders  │
  │ QuadTree     │ Non-uniform density  │ Complex to implement     │
  │ R-Tree       │ Overlap/containment  │ Complex updates          │
  │ H3 (Uber)    │ Hexagonal grid       │ Uber-specific, newer     │
  └──────────────┴──────────────────────┴──────────────────────────┘
```

## 9.6 Leader Election

```
  PROBLEM: Only ONE node should perform a task (process payments, run cron).

  MECHANISMS:
  1. ZooKeeper/etcd: Ephemeral node. First to create = leader. Node dies → lock released.
  2. Redis SETNX: SET leader_key my_id NX EX 30 (acquire with TTL)
     Renew every 10s. If node dies → TTL expires → new election.
  3. Raft/Paxos: Consensus algorithm. Majority vote. Used by etcd, CockroachDB.

  FENCING TOKEN: Leader gets monotonically increasing token.
  Stale leader (network partition) can't override new leader's decisions.
```

## 9.7 More Essential Patterns

```
  BACKPRESSURE: When consumer can't keep up, tell producer to SLOW DOWN.
  ├── TCP flow control does this automatically
  ├── Kafka: Consumer lag metric → scale consumers or slow producers
  └── Alternative to dropping messages (which loses data)

  SIDECAR PATTERN: Deploy helper process alongside main container.
  ├── Logging agent (Fluent Bit) sidecar collects app logs
  ├── Proxy sidecar (Envoy) handles networking
  └── Used extensively in Kubernetes + service mesh

  STRANGLER FIG PATTERN: Migrate monolith to microservices incrementally.
  ├── New requests → new microservice
  ├── Old requests → still go to monolith
  ├── Gradually move features until monolith is empty
  └── Named after strangler fig vine that grows around a host tree

  OUTBOX PATTERN: Reliably publish events with database changes.
  ├── Write to DB + write to "outbox" table in SAME transaction
  ├── Background worker polls outbox → publishes to Kafka
  ├── Guarantees: DB change + event ALWAYS happen together
  └── Solves: "DB committed but Kafka publish failed" problem
```

---

**Next Chapter**: [Chapter 10: Distributed Systems Deep Dive →](chapter_10_distributed_systems.md)
