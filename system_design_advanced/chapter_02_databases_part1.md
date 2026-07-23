# Chapter 2: Databases Deep Dive (Part 1)

> *"Choose the wrong database and you'll rewrite your system in 2 years. Choose the right one and you won't think about it for 10."*

---

## 2.1 SQL vs NoSQL — The Real Decision Framework

### When to Use SQL (Relational Databases)

```
  USE SQL WHEN:
  ✅ Data has strong relationships (users → orders → items)
  ✅ ACID transactions required (financial, inventory)
  ✅ Complex queries: JOINs, GROUP BY, aggregations, subqueries
  ✅ Schema is well-defined and relatively stable
  ✅ Data integrity is CRITICAL (foreign keys, constraints)
  ✅ Reporting and analytics queries needed
  ✅ You need mature tooling (ORMs, migrations, backups)

  EXAMPLES: PostgreSQL, MySQL, Aurora, CockroachDB, Google Spanner

  USE NoSQL WHEN:
  ✅ Schema changes frequently (rapid iteration, startup phase)
  ✅ Massive write throughput (100K+ writes/sec)
  ✅ Horizontal scaling from day one (global distribution)
  ✅ Data is naturally hierarchical (JSON documents, nested objects)
  ✅ Simple access patterns (key-value, get by ID)
  ✅ Low-latency reads at extreme scale
  ✅ You DON'T need JOINs (denormalized data is fine)

  EXAMPLES: DynamoDB, MongoDB, Cassandra, Redis, Elasticsearch
```

### The Real Answer: Use BOTH (Polyglot Persistence)

```
┌──────────────────────────────────────────────────────────────────────────┐
│  REAL PRODUCTION SYSTEMS USE MULTIPLE DATABASES:                          │
│                                                                           │
│  ┌──────────────────────┬────────────────┬──────────────────────────┐    │
│  │ Data Type             │ Database       │ Why This One?             │    │
│  ├──────────────────────┼────────────────┼──────────────────────────┤    │
│  │ Users, Orders,       │ PostgreSQL     │ ACID, relationships,     │    │
│  │ Payments             │                │ complex queries          │    │
│  ├──────────────────────┼────────────────┼──────────────────────────┤    │
│  │ Sessions, Cache,     │ Redis          │ Sub-ms latency,          │    │
│  │ Rate Limit Counters  │                │ TTL, atomic ops          │    │
│  ├──────────────────────┼────────────────┼──────────────────────────┤    │
│  │ Product Catalog      │ MongoDB or     │ Flexible schema,         │    │
│  │ (variable attributes)│ DynamoDB       │ nested attributes        │    │
│  ├──────────────────────┼────────────────┼──────────────────────────┤    │
│  │ Full-text Search     │ Elasticsearch  │ Inverted index,          │    │
│  │                      │                │ fuzzy matching           │    │
│  ├──────────────────────┼────────────────┼──────────────────────────┤    │
│  │ Chat Messages,       │ Cassandra      │ Write-optimized,         │    │
│  │ IoT Time Series      │                │ partition by time        │    │
│  ├──────────────────────┼────────────────┼──────────────────────────┤    │
│  │ Analytics, Logs      │ ClickHouse /   │ Columnar, fast           │    │
│  │                      │ BigQuery       │ aggregations             │    │
│  ├──────────────────────┼────────────────┼──────────────────────────┤    │
│  │ Graph relationships  │ Neo4j          │ Friend-of-friend,        │    │
│  │ (social network)     │                │ recommendation paths    │    │
│  └──────────────────────┴────────────────┴──────────────────────────┘    │
│                                                                           │
│  INTERVIEW TIP: "I'd use PostgreSQL for core transactional data,        │
│   Redis for caching and rate limiting, and Elasticsearch for search.    │
│   This covers 90% of typical web application needs."                    │
└──────────────────────────────────────────────────────────────────────────┘
```

## 2.2 ACID vs BASE — Transaction Guarantees

```
┌──────────────────────────────────────────────────────────────────────────┐
│                    ACID (SQL Databases)                                    │
│                                                                           │
│  A — Atomicity:   All operations succeed or ALL fail (no partial state) │
│      "Transfer $100: debit AND credit both happen, or neither does"     │
│                                                                           │
│  C — Consistency: Data moves from one valid state to another            │
│      "Account balance never goes negative (constraint enforced)"        │
│                                                                           │
│  I — Isolation:   Concurrent transactions don't interfere               │
│      "Two people buying the last item: only ONE succeeds"              │
│                                                                           │
│  D — Durability:  Once committed, data survives crashes                 │
│      "After 'success' response, data is on disk (WAL + fsync)"        │
│                                                                           │
│  ISOLATION LEVELS (from weakest to strongest):                           │
│  ┌──────────────────┬──────────┬──────────┬────────────┬─────────┐     │
│  │ Level            │ Dirty    │ Non-     │ Phantom    │ Perf    │     │
│  │                  │ Read?    │ Repeat?  │ Read?      │         │     │
│  ├──────────────────┼──────────┼──────────┼────────────┼─────────┤     │
│  │ Read Uncommitted │ Yes ❌   │ Yes ❌   │ Yes ❌     │ Fastest │     │
│  │ Read Committed   │ No ✅    │ Yes ❌   │ Yes ❌     │ Fast    │     │
│  │ Repeatable Read  │ No ✅    │ No ✅    │ Yes ❌     │ Medium  │     │
│  │ Serializable     │ No ✅    │ No ✅    │ No ✅      │ Slowest │     │
│  └──────────────────┴──────────┴──────────┴────────────┴─────────┘     │
│  PostgreSQL default: Read Committed                                      │
│  MySQL InnoDB default: Repeatable Read                                   │
│  For financial: Serializable (or optimistic locking)                    │
└──────────────────────────────────────────────────────────────────────────┘

┌──────────────────────────────────────────────────────────────────────────┐
│                    BASE (NoSQL Databases)                                  │
│                                                                           │
│  BA — Basically Available: System guarantees availability               │
│  S  — Soft state: State may change over time (without input)           │
│  E  — Eventually consistent: System will become consistent eventually  │
│                                                                           │
│  Not a strict set of properties — more of a PHILOSOPHY:                 │
│  "Favor availability and partition tolerance over immediate consistency"│
│                                                                           │
│  Trade-off: Your application code must handle stale data.               │
│  Example: "Show cached product price, update async"                     │
└──────────────────────────────────────────────────────────────────────────┘
```

## 2.3 Storage Engine Internals — B-Tree vs LSM-Tree

```
┌──────────────────────────────────────────────────────────────────────────┐
│                    B-TREE (Used by: PostgreSQL, MySQL, SQLite)            │
│                                                                           │
│  Structure: Balanced tree of sorted key-value pages (4-16 KB each)      │
│                                                                           │
│                    ┌──────────────┐                                       │
│                    │  [30, 70]    │  ← Root node                         │
│                    └──┬──────┬───┘                                       │
│                   ╱        │         ╲                                    │
│         ┌────────┐  ┌──────┴───┐  ┌────────┐                            │
│         │[10, 20]│  │[40,50,60]│  │[80, 90]│  ← Internal nodes         │
│         └──┬──┬──┘  └┬──┬──┬──┘  └──┬──┬──┘                            │
│           ╱   ╲     ╱   │   ╲      ╱    ╲                               │
│        Leaf  Leaf  Leaf Leaf Leaf  Leaf  Leaf  ← Data pages             │
│                                                                           │
│  READ:  O(log N) — traverse tree from root to leaf                      │
│  WRITE: O(log N) — find page, update IN-PLACE, write page to disk      │
│                                                                           │
│  ✅ Fast reads (predictable O(log N))                                    │
│  ✅ Great for range queries (leaves are linked)                          │
│  ✅ Mature, well-understood                                              │
│  ❌ Random I/O on writes (update page anywhere on disk)                 │
│  ❌ Write amplification: write one row → rewrite entire 4KB page       │
│  ❌ Fragmentation over time (needs VACUUM in PostgreSQL)                │
└──────────────────────────────────────────────────────────────────────────┘

┌──────────────────────────────────────────────────────────────────────────┐
│              LSM-TREE (Used by: Cassandra, RocksDB, LevelDB, HBase)      │
│                                                                           │
│  Structure: Write to memory first → flush sorted files to disk          │
│                                                                           │
│  ┌─────────────────────────────┐                                         │
│  │       MemTable (RAM)        │  ← Writes go here first (sorted)      │
│  │  [key1=val, key5=val, ...]  │     Red-black tree or skip list       │
│  └──────────────┬──────────────┘                                         │
│                 │  flush when full (e.g., 64MB)                          │
│                 ▼                                                         │
│  ┌─────────────────────────────┐                                         │
│  │   Level 0 SSTables (Disk)   │  ← Immutable sorted files             │
│  │   [SST1] [SST2] [SST3]     │     Written sequentially (fast!)       │
│  └──────────────┬──────────────┘                                         │
│                 │  compaction (merge + sort)                              │
│                 ▼                                                         │
│  ┌─────────────────────────────┐                                         │
│  │   Level 1 SSTables          │  ← Larger, fewer files                 │
│  │   [SST_merged_1]            │     Non-overlapping key ranges         │
│  └──────────────┬──────────────┘                                         │
│                 ▼                                                         │
│  ┌─────────────────────────────┐                                         │
│  │   Level 2+ SSTables         │  ← Even larger                         │
│  └─────────────────────────────┘                                         │
│                                                                           │
│  WRITE: O(1) amortized — append to MemTable (RAM), sequential flush    │
│  READ:  O(N) worst case — check MemTable → L0 → L1 → L2...           │
│         Optimized with: Bloom filters (skip SSTables), block cache      │
│                                                                           │
│  ✅ AMAZING write throughput (sequential I/O, no random writes)         │
│  ✅ Space efficient (compaction removes old versions)                    │
│  ❌ Read amplification (may check multiple levels)                      │
│  ❌ Write amplification from compaction (data rewritten multiple times) │
│  ❌ Compaction spikes can cause latency jitter                          │
└──────────────────────────────────────────────────────────────────────────┘

  COMPARISON TABLE:
  ┌───────────────────┬──────────────┬──────────────────────────────┐
  │                   │ B-Tree       │ LSM-Tree                      │
  ├───────────────────┼──────────────┼──────────────────────────────┤
  │ Write speed       │ Moderate     │ Very fast (sequential I/O)   │
  │ Read speed        │ Fast         │ Moderate (multi-level lookup)│
  │ Space efficiency  │ ~50-70% full │ Very compact after compaction│
  │ Write amplification│ Low-moderate│ High (compaction rewrites)   │
  │ Best for          │ Read-heavy   │ Write-heavy                  │
  │ Examples          │ PostgreSQL,  │ Cassandra, RocksDB,          │
  │                   │ MySQL, SQLite│ LevelDB, HBase, ScyllaDB    │
  └───────────────────┴──────────────┴──────────────────────────────┘

  INTERVIEW TIP: "For our chat message store with 100K writes/sec,
   I'd use Cassandra (LSM-tree) because writes are append-only and
   sequential. For the user profile store with mostly reads, I'd use
   PostgreSQL (B-tree) for fast indexed lookups."
```

## 2.4 Indexing Deep Dive

```
  WITHOUT INDEX:
  SELECT * FROM users WHERE email = 'rohit@mail.com';
  → Full table scan: Check EVERY row. O(N). 1M rows = 1M checks!

  WITH INDEX on email:
  → B-Tree lookup: O(log N). 1M rows = ~20 comparisons!

  INDEX TYPES:
  ┌────────────────────┬──────────────────────────────────────────────┐
  │ Type               │ How it works & when to use                    │
  ├────────────────────┼──────────────────────────────────────────────┤
  │ B-Tree (default)   │ Sorted tree. Great for =, <, >, BETWEEN,    │
  │                    │ ORDER BY, LIKE 'prefix%'                     │
  │                    │ Use: Most queries. Default choice.           │
  ├────────────────────┼──────────────────────────────────────────────┤
  │ Hash Index         │ hash(key) → bucket. O(1) exact lookup.      │
  │                    │ ❌ No range queries, no ORDER BY             │
  │                    │ Use: Exact match only (session lookup)       │
  ├────────────────────┼──────────────────────────────────────────────┤
  │ GIN (Inverted)     │ Maps values → rows containing them.         │
  │                    │ Use: Full-text search, JSONB, arrays         │
  ├────────────────────┼──────────────────────────────────────────────┤
  │ GiST               │ Generalized search tree for geometric data. │
  │                    │ Use: PostGIS geospatial queries              │
  ├────────────────────┼──────────────────────────────────────────────┤
  │ BRIN               │ Block Range Index — stores min/max per block│
  │                    │ Tiny index for naturally ordered data.       │
  │                    │ Use: Timestamps, auto-increment IDs         │
  ├────────────────────┼──────────────────────────────────────────────┤
  │ Covering Index     │ Index INCLUDES all columns needed for query.│
  │                    │ → Index-only scan (never touches table!)    │
  │                    │ Use: Hot queries that need speed             │
  └────────────────────┴──────────────────────────────────────────────┘

  WHEN NOT TO INDEX:
  ├── Very small tables (<1000 rows) — full scan is fast enough
  ├── Low cardinality columns (boolean, gender) — index won't help
  ├── Write-heavy tables — each index slows INSERT/UPDATE/DELETE
  ├── Columns rarely in WHERE/JOIN/ORDER BY
  └── Wide text columns (bio, description) — use full-text search

  COMPOSITE INDEX COLUMN ORDER MATTERS:
  CREATE INDEX idx_orders ON orders(user_id, created_at, status);
  
  ✅ WHERE user_id = 42                          (uses index)
  ✅ WHERE user_id = 42 AND created_at > '2024'  (uses index)
  ✅ WHERE user_id = 42 ORDER BY created_at      (uses index)
  ❌ WHERE created_at > '2024'                   (can't use! wrong order)
  ❌ WHERE status = 'shipped'                    (can't skip columns!)
  
  RULE: Follow the "leftmost prefix" rule. Index (A,B,C) helps
  queries on (A), (A,B), and (A,B,C) — NOT (B), (C), or (B,C).
```

---

*Continue to [Part 2: Replication, Sharding & Real-World Patterns →](chapter_02_databases_part2.md)*
