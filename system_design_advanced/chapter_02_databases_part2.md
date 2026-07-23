# Chapter 2: Databases Deep Dive (Part 2)

## 2.5 Replication — How Data Survives Failures

### Leader-Follower (Master-Slave) Replication

```
┌──────────────────────────────────────────────────────────────────────────┐
│                LEADER-FOLLOWER REPLICATION                                │
│                                                                           │
│  ┌──────────┐     Writes (ALL)                                           │
│  │  Client   │───────────────────▶┌──────────┐                           │
│  │  (Write)  │                    │  LEADER  │                           │
│  └──────────┘                    │ (Primary) │                           │
│                                   └─────┬────┘                           │
│                                    WAL stream │                           │
│                           ┌────────────┼────────────┐                    │
│                           │            │            │                    │
│                    ┌──────▼───┐  ┌─────▼────┐ ┌────▼─────┐             │
│  ┌──────────┐     │ FOLLOWER │  │ FOLLOWER │ │ FOLLOWER │             │
│  │  Client   │◀───│  (Read   │  │  (Read   │ │  (Read   │             │
│  │  (Read)   │    │  Replica)│  │  Replica)│ │  Replica)│             │
│  └──────────┘     └──────────┘  └──────────┘ └──────────┘             │
│                                                                           │
│  SYNC vs ASYNC REPLICATION:                                              │
│  ┌──────────────┬───────────────────┬───────────────────────────────┐   │
│  │              │ Synchronous       │ Asynchronous                   │   │
│  ├──────────────┼───────────────────┼───────────────────────────────┤   │
│  │ Write flow   │ Leader waits for  │ Leader writes, returns        │   │
│  │              │ ALL replicas ACK  │ immediately. Replicas catch up│   │
│  │ Consistency  │ Strong            │ Eventual                       │   │
│  │ Latency      │ Higher (wait for  │ Lower (no waiting)            │   │
│  │              │ slowest replica)  │                                │   │
│  │ Durability   │ No data loss on   │ May lose recent writes if     │   │
│  │              │ leader failure    │ leader dies before replication │   │
│  │ Used by      │ PostgreSQL (sync  │ MySQL (default), MongoDB,     │   │
│  │              │ standby), Spanner │ most NoSQL databases          │   │
│  └──────────────┴───────────────────┴───────────────────────────────┘   │
│                                                                           │
│  SEMI-SYNCHRONOUS (Best practice):                                       │
│  Wait for ONE replica ACK + async to others.                             │
│  PostgreSQL: synchronous_commit = on, synchronous_standby_names = 1     │
│  Trade-off: Slightly higher latency, but no data loss on failover.     │
└──────────────────────────────────────────────────────────────────────────┘
```

### Multi-Leader & Leaderless Replication

```
  MULTI-LEADER (Active-Active):
  ┌──────────────────────────────────────────────────────────────────┐
  │  ┌──────────┐         ┌──────────┐                              │
  │  │ Leader 1 │◄═══════▶│ Leader 2 │  Bi-directional replication │
  │  │ (US-East)│         │ (EU-West)│                              │
  │  └──────────┘         └──────────┘                              │
  │       ▲                     ▲                                    │
  │       │                     │                                    │
  │  US clients            EU clients                               │
  │                                                                   │
  │  Use case: Multi-region write availability                       │
  │  Problem: WRITE CONFLICTS (both update same row)                │
  │  Resolution: Last-write-wins (LWW), merge, app-level resolve   │
  │  Used by: CouchDB, DynamoDB Global Tables                      │
  └──────────────────────────────────────────────────────────────────┘

  LEADERLESS (Dynamo-style):
  ┌──────────────────────────────────────────────────────────────────┐
  │  Client writes to N nodes simultaneously (no single leader)     │
  │                                                                   │
  │  Write: Send to 3 nodes, wait for W=2 ACKs                     │
  │  Read:  Query 3 nodes, wait for R=2 responses, pick latest     │
  │                                                                   │
  │  W + R > N → guaranteed to read latest write (quorum)          │
  │  N=3, W=2, R=2: Strong consistency (overlap guaranteed)        │
  │  N=3, W=1, R=1: Fast but eventual (no overlap guaranteed)     │
  │                                                                   │
  │  Used by: Cassandra, DynamoDB, Riak, Voldemort                 │
  └──────────────────────────────────────────────────────────────────┘
```

## 2.6 Sharding (Partitioning) — Splitting Data Across Machines

```
  WHY SHARD?
  Single PostgreSQL server maxes out at ~50K QPS write, ~50TB storage.
  Beyond that → split data across multiple database servers.

  SHARDING STRATEGIES:
  ┌──────────────────────────────────────────────────────────────────────┐
  │                                                                       │
  │  1. HASH-BASED: shard = hash(key) % num_shards                      │
  │     ✅ Even distribution                                              │
  │     ❌ Adding shards → rehash ALL data! (use consistent hashing)    │
  │     Used by: MongoDB, Cassandra (with vnodes)                        │
  │                                                                       │
  │  2. RANGE-BASED: shard by key range                                  │
  │     Shard 1: user_id 1-1M, Shard 2: 1M-2M, Shard 3: 2M-3M        │
  │     ✅ Range queries within one shard are fast                      │
  │     ❌ Hotspots! New users all go to latest shard                   │
  │     Used by: HBase, Google Bigtable                                  │
  │                                                                       │
  │  3. DIRECTORY-BASED: lookup table maps key → shard                  │
  │     ✅ Flexible, can move individual keys                           │
  │     ❌ Lookup table is single point of failure and bottleneck       │
  │     Used by: Custom implementations                                  │
  │                                                                       │
  │  4. GEOGRAPHIC: shard by region                                       │
  │     US users → US shard, EU users → EU shard                        │
  │     ✅ Data locality (low latency for users)                        │
  │     ✅ Compliance (GDPR: EU data stays in EU)                       │
  │     ❌ Cross-region queries are expensive                           │
  │     Used by: CockroachDB, Spanner                                   │
  └──────────────────────────────────────────────────────────────────────┘

  CHOOSING A SHARD KEY — The Most Important Decision:
  ┌──────────────────────────────────────────────────────────────────────┐
  │  GOOD SHARD KEY:                                                      │
  │  ├── High cardinality (many distinct values)                         │
  │  ├── Even distribution (no hotspots)                                 │
  │  ├── Query-aligned (most queries include the shard key)             │
  │  └── Immutable (value doesn't change after creation)                │
  │                                                                       │
  │  EXAMPLES:                                                            │
  │  ├── E-commerce orders → shard by user_id ✅                        │
  │  │   (queries: "get my orders" always include user_id)              │
  │  ├── Chat messages → shard by chat_id ✅                            │
  │  │   (all messages for a chat on same shard = fast)                 │
  │  ├── Social media → shard by user_id ✅                             │
  │  │   (user's posts, profile, connections on same shard)             │
  │  ├── IoT sensor data → shard by device_id + date range ✅          │
  │  │   (compound key prevents single-device hotspot)                  │
  │                                                                       │
  │  BAD SHARD KEYS:                                                      │
  │  ├── shard by created_at → all writes go to latest shard! ❌       │
  │  ├── shard by country → US shard gets 60% of traffic ❌            │
  │  ├── shard by category → "electronics" shard overloaded ❌         │
  │  └── shard by boolean → only 2 shards possible! ❌                 │
  └──────────────────────────────────────────────────────────────────────┘

  SHARDING CHALLENGES:
  1. Cross-shard JOINs:    Expensive or impossible (denormalize instead)
  2. Cross-shard transactions: Need 2PC or Saga pattern
  3. Resharding:            Adding shards requires data migration
  4. Hotspots:              Celebrity user overwhelms one shard
  5. Referential integrity: No foreign keys across shards
  6. Schema changes:        Must apply to ALL shards simultaneously
  7. Operational complexity: Backups, monitoring, failover per shard

  INTERVIEW ANSWER: "I'd avoid sharding until absolutely necessary.
   The progression is: optimize queries → add indexes → cache with Redis
   → read replicas → THEN shard only when write throughput or storage
   exceeds what a single node can handle."
```

### Real-World Sharding Stories

```
  INSTAGRAM's SHARDING:
  ├── Shard by user_id (hash-based, consistent hashing)
  ├── Thousands of PostgreSQL shards on EC2
  ├── Each shard: Primary + 1 sync replica + 1 async replica
  ├── ID generation: Modified Snowflake (41-bit timestamp + 13-bit shard + 10-bit sequence)
  └── KEY INSIGHT: Shard key = user_id means "get user's photos" never crosses shards

  UBER's SCHEMALESS:
  ├── Custom MySQL sharding layer ("Schemaless")
  ├── Data stored as JSON blobs (schema-on-read)
  ├── Shard by UUID (row key) using consistent hashing
  ├── Append-only (immutable cells, no updates, only new versions)
  └── KEY INSIGHT: Treating MySQL as a KV store for horizontal scale

  NOTION's MIGRATION:
  ├── Started: Single PostgreSQL (monolith)
  ├── Hit: 500GB database, query performance degrading
  ├── Solution: Partitioned by workspace_id (hash-based)
  ├── Tool: Custom online migration tool (dual-writes during transition)
  └── KEY INSIGHT: They waited until they HAD to shard (right approach)
```

---

**Next Chapter**: [Chapter 3: Networking & APIs →](chapter_03_networking_apis_part1.md)
