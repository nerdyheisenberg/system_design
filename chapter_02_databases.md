# Chapter 2: Databases Deep Dive

> *"Show me your data structures and I'll tell you what your software does." — Linus Torvalds (paraphrased)*

---

## 🎯 What This Chapter Covers
- SQL vs NoSQL — the real decision framework
- ACID vs BASE semantics
- Index internals (B-Tree, LSM Tree)
- Replication strategies (leader-follower, multi-leader, leaderless)
- Sharding / Partitioning strategies
- Database selection flowchart
- Deep dive into key databases (PostgreSQL, Redis, Cassandra, DynamoDB, MongoDB)

---

## 2.1 SQL vs NoSQL — The Real Decision

```
┌─────────────────────────────────────────────────────────────────────────┐
│                    SQL vs NoSQL COMPARISON                               │
├─────────────────────┬───────────────────┬───────────────────────────────┤
│ Feature             │ SQL (Relational)  │ NoSQL                         │
├─────────────────────┼───────────────────┼───────────────────────────────┤
│ Data model          │ Tables, rows, cols│ Flexible (key-val, doc, etc.) │
│ Schema              │ Fixed, enforced   │ Schema-less or schema-on-read │
│ Relationships       │ JOINs, Foreign K  │ Embedded docs or denormalized │
│ Query language      │ SQL (standardized)│ Custom APIs, some have SQL    │
│ Transactions        │ Full ACID         │ Usually BASE, some ACID       │
│ Scaling             │ Vertical (mostly) │ Horizontal (built-in)         │
│ Consistency         │ Strong            │ Tunable (eventual → strong)   │
│ Examples            │ PostgreSQL, MySQL │ MongoDB, Cassandra, Redis     │
├─────────────────────┼───────────────────┼───────────────────────────────┤
│ BEST FOR            │ Complex queries   │ High write throughput         │
│                     │ Relationships     │ Flexible schema               │
│                     │ Transactions      │ Horizontal scaling            │
│                     │ Data integrity    │ Low latency reads             │
└─────────────────────┴───────────────────┴───────────────────────────────┘
```

### The Decision Framework

```
┌─────────────────────────────────────────────────────────────────────┐
│                DATABASE SELECTION FLOWCHART                           │
│                                                                      │
│  Do you need ACID transactions across multiple tables?               │
│  ├── YES → SQL (PostgreSQL, MySQL)                                  │
│  └── NO ──→ Is your data highly relational (many JOINs)?            │
│              ├── YES → SQL                                           │
│              └── NO ──→ What's your primary need?                    │
│                          │                                           │
│                          ├── Key-Value lookups → Redis, DynamoDB     │
│                          ├── Document storage → MongoDB              │
│                          ├── Time series → InfluxDB, TimescaleDB     │
│                          ├── Wide-column/analytics → Cassandra, HBase│
│                          ├── Graph relationships → Neo4j             │
│                          └── Full-text search → Elasticsearch        │
│                                                                      │
│  SCALING REQUIREMENT:                                                │
│  < 10K QPS, < 1TB → Single PostgreSQL (don't over-engineer!)       │
│  10K-100K QPS → Read replicas + caching                             │
│  > 100K QPS → Consider NoSQL or sharded SQL                        │
└─────────────────────────────────────────────────────────────────────┘
```

---

## 2.2 ACID vs BASE

### ACID Properties (SQL)

```
┌─────────────────────────────────────────────────────────────────────┐
│                         ACID                                         │
│                                                                      │
│  A — Atomicity:    All or nothing. If any part fails, ALL rolls back│
│                    Like a C++ destructor: cleanup on failure!        │
│                                                                      │
│  C — Consistency:  Database moves from one valid state to another    │
│                    All constraints (FK, unique, NOT NULL) maintained │
│                                                                      │
│  I — Isolation:    Concurrent transactions don't interfere           │
│                    Each sees a "snapshot" of the database            │
│                                                                      │
│  D — Durability:   Once committed, data survives crashes             │
│                    Written to WAL (Write-Ahead Log) before confirm  │
└─────────────────────────────────────────────────────────────────────┘

  EXAMPLE: Bank Transfer ($100 from Account A to Account B)
  
  BEGIN TRANSACTION;
    UPDATE accounts SET balance = balance - 100 WHERE id = 'A';
    UPDATE accounts SET balance = balance + 100 WHERE id = 'B';
  COMMIT;
  
  Atomicity: If the 2nd UPDATE fails, the 1st is rolled back
  Consistency: Total money in system remains the same
  Isolation: Other transactions see either BEFORE or AFTER, not half
  Durability: After COMMIT, the transfer survives a crash
```

### Transaction Isolation Levels

```
┌──────────────────┬───────────────┬──────────────┬───────────────────┐
│ Level            │ Dirty Read    │ Non-Repeatable│ Phantom Read     │
│                  │               │ Read          │                  │
├──────────────────┼───────────────┼──────────────┼───────────────────┤
│ READ UNCOMMITTED │ Possible ❌   │ Possible ❌   │ Possible ❌      │
│ READ COMMITTED   │ Prevented ✅  │ Possible ❌   │ Possible ❌      │
│ REPEATABLE READ  │ Prevented ✅  │ Prevented ✅  │ Possible ❌      │
│ SERIALIZABLE     │ Prevented ✅  │ Prevented ✅  │ Prevented ✅     │
├──────────────────┼───────────────┴──────────────┴───────────────────┤
│ Performance      │ ◄── Fastest              Slowest ──►            │
│ Safety           │ ◄── Least safe           Most safe ──►          │
└──────────────────┴─────────────────────────────────────────────────┘

  Dirty Read:         Read uncommitted data from another transaction
  Non-Repeatable Read: Same query, different results (another txn modified)
  Phantom Read:       Same query, different number of rows (another txn inserted)

  PostgreSQL default: READ COMMITTED
  MySQL InnoDB default: REPEATABLE READ
  For interviews: Know these exist, default is usually fine
```

### BASE Properties (NoSQL)

```
  BASE = Basically Available, Soft state, Eventually consistent

  Basically Available: System is always available (may return stale data)
  Soft State:          State may change over time (due to replication)
  Eventually Consistent: Given enough time, all reads return latest write

  ACID vs BASE is a SPECTRUM, not a binary choice.
  Many modern databases offer tunable consistency.
```

---

## 2.3 Index Internals

### B-Tree / B+Tree (Used by PostgreSQL, MySQL)

```
  B+Tree Index — The Backbone of Relational Databases

  KEY INSIGHT: B+Trees keep data sorted, enabling efficient range queries.
  Like a phone book — sorted by name, quick to find any name.

  Structure (order=3, simplified):
                          ┌────────────┐
                          │   [30, 60] │  ← Root node (keys only)
                          └──┬───┬───┬─┘
                             │   │   │
                    ┌────────┘   │   └────────┐
                    │            │             │
              ┌─────┴──┐  ┌─────┴──┐  ┌──────┴──┐
              │[10, 20] │  │[40, 50]│  │ [70, 80]│  ← Internal nodes
              └─┬──┬──┬┘  └─┬──┬──┬┘  └──┬──┬──┬┘
                │  │  │     │  │  │      │  │  │
             ┌──┘  │  └──┐  ...         ┌──┘  │  └──┐
             ▼     ▼     ▼              ▼     ▼     ▼
  Leaf:   [5,10] [15,20] [25,30]     [65,70] [75,80] [85,90]
          ──▶──▶──▶──▶──▶──▶──▶ (linked list for range scans!)

  LOOKUP: O(log N) — Follow keys down from root
  INSERT: O(log N) — Find position, insert, split if full
  RANGE:  O(log N + K) — Find start, scan linked leaves

  WHY B+Tree (not Binary Tree)?
  - Disk reads are EXPENSIVE (10ms seek time!)
  - B+Trees have HIGH fan-out (~100-1000 keys per node)
  - A tree with 1000 fan-out and 3 levels can index 1 BILLION rows!
  - Every node ≈ one page (4KB-16KB) ≈ one disk read
  - 3 disk reads to find any row among a billion = AMAZING
```

### LSM Tree (Used by Cassandra, RocksDB, LevelDB)

```
  Log-Structured Merge Tree — Optimized for WRITES

  ┌─────────────────────────────────────────────────────────────────┐
  │                        WRITE PATH                                │
  │                                                                  │
  │  1. Write → MemTable (in-memory sorted tree, e.g., Red-Black)  │
  │  2. When MemTable full → Flush to disk as immutable SSTable     │
  │  3. Background: Compact & merge SSTables (merge sort)           │
  │                                                                  │
  │                                                                  │
  │  Client ──▶ WAL (Write-Ahead Log, for durability)               │
  │         ──▶ MemTable (in-memory, sorted)                        │
  │                   │                                              │
  │                   │ (when full, ~64MB)                           │
  │                   ▼                                              │
  │             ┌──────────┐                                         │
  │             │ SSTable  │  ← Level 0 (most recent)               │
  │             │ SSTable  │                                         │
  │             └──────────┘                                         │
  │                   │ (compaction merges)                           │
  │                   ▼                                              │
  │             ┌──────────┐                                         │
  │             │ SSTable  │  ← Level 1 (10x larger)                │
  │             └──────────┘                                         │
  │                   │                                              │
  │                   ▼                                              │
  │             ┌──────────┐                                         │
  │             │ SSTable  │  ← Level 2 (100x larger)               │
  │             └──────────┘                                         │
  └─────────────────────────────────────────────────────────────────┘

  READS: Check MemTable → Level 0 → Level 1 → ... (slower reads)
         Bloom filters used to skip SSTables that don't contain the key

  B-Tree vs LSM Tree:
  ┌──────────────┬──────────────┬──────────────┐
  │              │ B-Tree       │ LSM Tree     │
  ├──────────────┼──────────────┼──────────────┤
  │ Write speed  │ Moderate     │ Very fast    │
  │ Read speed   │ Fast         │ Moderate     │
  │ Space usage  │ Some waste   │ More compact │
  │ Range queries│ Excellent    │ Good         │
  │ Write amplif.│ High         │ High (compac)│
  │ Used by      │ PostgreSQL   │ Cassandra    │
  │              │ MySQL        │ RocksDB      │
  └──────────────┴──────────────┴──────────────┘
```

---

## 2.4 Replication

### Strategy 1: Leader-Follower (Master-Slave)

```
  ┌──────────────────────────────────────────────────────────────┐
  │            LEADER-FOLLOWER REPLICATION                        │
  │                                                               │
  │                    ┌─────────────┐                           │
  │    Writes ────────▶│   LEADER    │                           │
  │                    │  (Master)   │                           │
  │                    └──┬──────┬───┘                           │
  │                       │      │                               │
  │             Replication│      │Replication                    │
  │               (async) │      │ (async)                       │
  │                       ▼      ▼                               │
  │                ┌──────────┐ ┌──────────┐                     │
  │   Reads ──────▶│ FOLLOWER │ │ FOLLOWER │◀────── Reads        │
  │                │ (Slave)  │ │ (Slave)  │                     │
  │                └──────────┘ └──────────┘                     │
  │                                                               │
  │  ✅ Simple, well-understood                                   │
  │  ✅ Read scaling (add more followers)                         │
  │  ✅ No write conflicts                                        │
  │  ❌ Single write bottleneck                                   │
  │  ❌ Failover complexity (promote follower)                    │
  │  ❌ Replication lag → stale reads                             │
  │                                                               │
  │  Used by: PostgreSQL, MySQL, MongoDB                         │
  └──────────────────────────────────────────────────────────────┘
  
  SYNC vs ASYNC Replication:
  
  Synchronous: Leader waits for follower ACK before confirming write
    ✅ No data loss  ❌ Higher latency  ❌ One slow follower blocks all
  
  Asynchronous: Leader confirms immediately, replicates in background
    ✅ Low latency  ❌ Possible data loss if leader crashes
  
  Semi-synchronous: One follower is sync, rest are async (PostgreSQL)
    Best of both worlds!
```

### Strategy 2: Multi-Leader

```
  ┌───────────────────────────────────────────────────────────────┐
  │           MULTI-LEADER REPLICATION                             │
  │                                                                │
  │  Datacenter A          Datacenter B          Datacenter C      │
  │  ┌──────────┐          ┌──────────┐          ┌──────────┐    │
  │  │ Leader A │◄────────▶│ Leader B │◄────────▶│ Leader C │    │
  │  │(reads +  │  async   │(reads +  │  async   │(reads +  │    │
  │  │ writes)  │  repl.   │ writes)  │  repl.   │ writes)  │    │
  │  └────┬─────┘          └────┬─────┘          └────┬─────┘    │
  │       │                     │                     │           │
  │  ┌────┴────┐           ┌────┴────┐           ┌────┴────┐     │
  │  │Follower │           │Follower │           │Follower │     │
  │  └─────────┘           └─────────┘           └─────────┘     │
  │                                                                │
  │  ✅ Write in any datacenter (low latency for global users)    │
  │  ✅ Datacenter independence                                   │
  │  ❌ WRITE CONFLICTS (two leaders modify same record)          │
  │  ❌ Complex conflict resolution                                │
  │                                                                │
  │  Conflict Resolution Strategies:                               │
  │  1. Last Write Wins (LWW) — Timestamp-based, may lose data   │
  │  2. Custom merge logic — Application-specific                 │
  │  3. CRDTs — Conflict-free data types (see Ch. 10)            │
  │                                                                │
  │  Used by: CouchDB, MySQL Group Replication                    │
  │  Use case: Multi-region deployments                            │
  └───────────────────────────────────────────────────────────────┘
```

### Strategy 3: Leaderless (Dynamo-style)

```
  ┌───────────────────────────────────────────────────────────────┐
  │           LEADERLESS REPLICATION (Dynamo-style)                 │
  │                                                                │
  │  Client writes to MULTIPLE nodes simultaneously:              │
  │                                                                │
  │  Client ──┬──▶ Node A  ✅ ACK                                │
  │           ├──▶ Node B  ✅ ACK   (2 out of 3 = success!)      │
  │           └──▶ Node C  ❌ Down                                │
  │                                                                │
  │  Client reads from MULTIPLE nodes:                            │
  │                                                                │
  │  Client ──┬──▶ Node A → value = 42 (latest)                  │
  │           ├──▶ Node B → value = 42 (latest)                   │
  │           └──▶ Node C → value = 37 (stale!)                   │
  │                                                                │
  │  Client picks highest version → 42 ✅                        │
  │  Client repairs Node C (read repair)                          │
  │                                                                │
  │  QUORUM FORMULA:                                               │
  │  N = total replicas                                            │
  │  W = write quorum (nodes that must ACK a write)               │
  │  R = read quorum (nodes that must respond to a read)          │
  │                                                                │
  │  RULE: W + R > N  →  guarantees reading latest write          │
  │                                                                │
  │  Common configs:                                               │
  │  N=3, W=2, R=2 → Balanced (good consistency + availability)  │
  │  N=3, W=3, R=1 → Strong consistency (slow writes)            │
  │  N=3, W=1, R=1 → High availability (weak consistency)        │
  │                                                                │
  │  Used by: Cassandra, DynamoDB, Riak                           │
  └───────────────────────────────────────────────────────────────┘
```

---

## 2.5 Sharding (Partitioning)

```
  WHY SHARD?
  When a single database can't handle the data volume or query load.

  ┌──────────────────┐         ┌──────────────────┐
  │  SINGLE DATABASE │         │  SHARDED DATABASE │
  │                  │         │                   │
  │  Users: 1-1000   │         │  Shard 1: Users 1-333    │
  │  All data here   │  ──▶    │  Shard 2: Users 334-666  │
  │  All queries here│         │  Shard 3: Users 667-1000 │
  │                  │         │                          │
  │  ❌ Bottleneck   │         │  ✅ Distributed          │
  └──────────────────┘         └──────────────────────────┘
```

### Sharding Strategies

```
  1. HASH-BASED SHARDING
  ───────────────────────
  shard_id = hash(key) % num_shards

  Key "user_42"  → hash = 7582   → 7582 % 4 = shard 2
  Key "user_100" → hash = 3291   → 3291 % 4 = shard 3

  ✅ Even distribution
  ❌ Range queries impossible (sequential keys scatter)
  ❌ Adding shards = rehash EVERYTHING (use consistent hashing!)


  2. RANGE-BASED SHARDING
  ───────────────────────
  shard_id based on key RANGE

  Shard 1: users A-H     (alphabetical by last name)
  Shard 2: users I-P
  Shard 3: users Q-Z

  ✅ Range queries work (find all users A-C)
  ❌ Hotspots (letter 'S' has way more names than 'X')


  3. GEOGRAPHIC SHARDING
  ───────────────────────
  Shard by user's region

  Shard US:     Users in United States
  Shard EU:     Users in Europe
  Shard APAC:   Users in Asia-Pacific

  ✅ Data locality (low latency for regional users)
  ✅ Data sovereignty compliance (GDPR)
  ❌ Cross-region queries are expensive


  4. DIRECTORY-BASED SHARDING
  ───────────────────────────
  A lookup table maps each key to its shard

  ┌────────────┬─────────┐
  │ User ID    │ Shard   │
  ├────────────┼─────────┤
  │ 1-1000     │ Shard A │
  │ 1001-3000  │ Shard B │
  │ 3001-5000  │ Shard C │
  └────────────┴─────────┘

  ✅ Flexible mapping
  ❌ Lookup table is a single point of failure
```

### Sharding Challenges

```
┌──────────────────────────────────────────────────────────────┐
│  SHARDING CHALLENGES (Know these for interviews!)            │
│                                                               │
│  1. JOINS ACROSS SHARDS                                      │
│     Cross-shard joins are expensive or impossible             │
│     Solution: Denormalize data, or use application-level joins│
│                                                               │
│  2. RESHARDING / REBALANCING                                 │
│     Adding/removing shards requires data migration            │
│     Solution: Consistent hashing (see Chapter 8)             │
│                                                               │
│  3. HOTSPOTS                                                  │
│     Some shards get more traffic (celebrity user problem)    │
│     Solution: Additional splitting, caching                  │
│                                                               │
│  4. REFERENTIAL INTEGRITY                                    │
│     Foreign keys don't work across shards                    │
│     Solution: Application-level enforcement                  │
│                                                               │
│  5. DISTRIBUTED TRANSACTIONS                                 │
│     ACID across shards is VERY expensive                     │
│     Solution: Saga pattern, eventual consistency             │
│                                                               │
│  GOLDEN RULE: Don't shard until you absolutely have to!      │
│  Read replicas + caching solve 90% of scaling problems.      │
└──────────────────────────────────────────────────────────────┘
```

---

## 2.6 NoSQL Database Taxonomy

```
┌─────────────────────────────────────────────────────────────────────┐
│                      NoSQL TYPES                                     │
├──────────────┬──────────────┬───────────────┬──────────────────────┤
│ Key-Value    │ Document     │ Wide-Column    │ Graph               │
├──────────────┼──────────────┼───────────────┼──────────────────────┤
│ Redis        │ MongoDB      │ Cassandra      │ Neo4j               │
│ DynamoDB     │ CouchDB      │ HBase          │ Amazon Neptune      │
│ Memcached    │ Firestore    │ ScyllaDB       │ DGraph              │
├──────────────┼──────────────┼───────────────┼──────────────────────┤
│ Simple get/  │ JSON-like    │ Rows with      │ Nodes + Edges       │
│ set by key   │ documents    │ flexible cols  │ + Properties        │
│              │ with nesting │ Column families│                     │
├──────────────┼──────────────┼───────────────┼──────────────────────┤
│ Caching      │ CMS, catalog │ IoT, time      │ Social graphs       │
│ Session store│ User profiles│ series, logs   │ Recommendations     │
│ Leaderboards │ E-commerce   │ Analytics      │ Knowledge graphs    │
└──────────────┴──────────────┴───────────────┴──────────────────────┘
```

### Redis — Key-Value Store (In-Memory)

```
  ┌──────────────────────────────────────────────────────────────┐
  │                      REDIS ARCHITECTURE                       │
  │                                                               │
  │  Client ──▶ [Redis Server] ──▶ Memory (primary storage)     │
  │                    │                                          │
  │                    ├── RDB Snapshot (periodic dump to disk)   │
  │                    └── AOF (Append-Only File, every write)   │
  │                                                               │
  │  Data Structures:                                             │
  │  ┌──────────┬─────────────────────────────────────────────┐  │
  │  │ String   │ SET key "hello"  — simple cache             │  │
  │  │ Hash     │ HSET user:1 name "Rohit" age 30             │  │
  │  │ List     │ LPUSH queue "job1" — message queue           │  │
  │  │ Set      │ SADD tags "rust" "go" — unique values        │  │
  │  │ Sorted   │ ZADD leaderboard 100 "player1" — rankings    │  │
  │  │ Set      │                                              │  │
  │  │ Streams  │ XADD events * sensor "temp" value "22.5"    │  │
  │  └──────────┴─────────────────────────────────────────────┘  │
  │                                                               │
  │  Performance: 100K+ operations/second on single node         │
  │  Latency: < 1ms for most operations                          │
  │                                                               │
  │  Persistence:                                                 │
  │  RDB: Point-in-time snapshots (fast recovery, may lose data) │
  │  AOF: Log every write (slower recovery, less data loss)      │
  │  Both: Use RDB for backup + AOF for minimal data loss        │
  └──────────────────────────────────────────────────────────────┘
```

### Cassandra — Wide-Column Store

```
  ┌──────────────────────────────────────────────────────────────┐
  │                  CASSANDRA ARCHITECTURE                        │
  │                                                               │
  │  Key Design: NO single point of failure (all nodes equal)    │
  │              Ring topology + consistent hashing               │
  │              Inspired by Amazon Dynamo + Google Bigtable      │
  │                                                               │
  │              ┌──────┐                                         │
  │         ┌────┤Node A├────┐                                    │
  │    ┌────┤    └──────┘    ├────┐                               │
  │  ┌─┴──┐                    ┌─┴──┐                            │
  │  │ F  │    Token Ring      │ B  │                            │
  │  └─┬──┘                    └─┬──┘                            │
  │    └────┐    ┌──────┐    ┌────┘                               │
  │         └────┤Node D├────┘                                    │
  │              └──────┘                                         │
  │                                                               │
  │  Data Model:                                                  │
  │  ┌─────────────────────────────────────────────────────────┐ │
  │  │ Partition Key │ Clustering Column │ Column1 │ Column2   │ │
  │  ├───────────────┼──────────────────┼─────────┼───────────┤ │
  │  │ user_123      │ 2024-01-01       │ "msg1"  │ "data1"   │ │
  │  │ user_123      │ 2024-01-02       │ "msg2"  │ "data2"   │ │
  │  │ user_456      │ 2024-01-01       │ "msg3"  │ NULL      │ │
  │  └───────────────┴──────────────────┴─────────┴───────────┘ │
  │                                                               │
  │  Partition Key: Determines which node stores the data         │
  │  Clustering Column: Orders data WITHIN a partition            │
  │                                                               │
  │  ✅ Massive write throughput (100K+ writes/sec)              │
  │  ✅ Linear horizontal scaling                                 │
  │  ✅ No single point of failure                                │
  │  ❌ No JOINs, limited query flexibility                      │
  │  ❌ Must design tables around query patterns                  │
  │                                                               │
  │  Used by: Instagram (messages), Netflix (viewing history),   │
  │           Discord (messages), Apple (10PB+ of data)          │
  └──────────────────────────────────────────────────────────────┘
```

### MongoDB — Document Store

```
  Data stored as BSON (Binary JSON) documents:

  {
    "_id": ObjectId("507f1f77bcf86cd799439011"),
    "name": "Rohit",
    "email": "rohit@example.com",
    "addresses": [                      ← Embedded array
      {
        "type": "home",
        "city": "Bangalore",
        "country": "IN"
      }
    ],
    "orders": [                         ← Can embed related data
      { "item": "keyboard", "price": 50 },
      { "item": "monitor", "price": 300 }
    ]
  }

  ✅ Flexible schema (add fields anytime!)
  ✅ Embed related data (fewer queries)
  ✅ Rich query language
  ✅ Horizontal scaling via sharding
  ❌ No multi-document ACID until v4.0 (now supported)
  ❌ Large documents impact performance (16MB limit)
  ❌ JOINs via $lookup are expensive

  WHEN TO USE: Content management, user profiles, catalogs,
               rapid prototyping, schema evolution needed
```

---

## 2.7 Database Selection Quick Reference

```
┌───────────────────────────┬──────────────────────────────────────┐
│ USE CASE                  │ RECOMMENDED DATABASE                 │
├───────────────────────────┼──────────────────────────────────────┤
│ E-commerce (orders, ACID) │ PostgreSQL                           │
│ User sessions / cache     │ Redis                                │
│ User profiles (flexible)  │ MongoDB or DynamoDB                  │
│ Chat messages             │ Cassandra (write-heavy)              │
│ Social graph              │ Neo4j (graph)                        │
│ Search / autocomplete     │ Elasticsearch                       │
│ IoT sensor data           │ InfluxDB / TimescaleDB               │
│ Log aggregation           │ Elasticsearch + Cassandra            │
│ Gaming leaderboard        │ Redis (Sorted Sets)                  │
│ File metadata             │ MongoDB or PostgreSQL                │
│ Analytics / OLAP          │ ClickHouse, BigQuery                 │
│ Global low-latency        │ DynamoDB / CockroachDB / Spanner     │
└───────────────────────────┴──────────────────────────────────────┘
```

---

## 📝 Interview Tips for Chapter 2

```
┌─────────────────────────────────────────────────────────────────────┐
│  KEY INTERVIEW PHRASES FOR DATABASE QUESTIONS:                      │
│                                                                      │
│  "I'd start with PostgreSQL because it provides ACID transactions   │
│   and our data has strong relationships. If we need to scale reads, │
│   we'd add read replicas first, then consider sharding only if      │
│   we exceed [X] QPS."                                               │
│                                                                      │
│  "For the chat messages, I'd use Cassandra because:                 │
│   1. Write-heavy workload (millions of messages/sec)                │
│   2. We can partition by (chat_id, timestamp)                       │
│   3. We don't need JOINs — just retrieve messages in order         │
│   4. Eventual consistency is acceptable for chat"                   │
│                                                                      │
│  "I'd add Redis as a caching layer between the API and database    │
│   to handle the hot data. Cache-aside pattern: check cache first,  │
│   fall back to DB on miss, populate cache for next request."        │
│                                                                      │
│  NEVER SAY: "I'd use MongoDB because it's NoSQL" (too vague)       │
│  ALWAYS JUSTIFY your choice with specific requirements!             │
└─────────────────────────────────────────────────────────────────────┘
```

---

**Next Chapter**: [Chapter 3: Networking, APIs & Communication Protocols →](chapter_03_networking_apis.md)
