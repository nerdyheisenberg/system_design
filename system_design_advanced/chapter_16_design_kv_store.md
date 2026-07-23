# Chapter 16: Design a Distributed Key-Value Store (Dynamo)

> *Based on Amazon's Dynamo paper — the foundation of DynamoDB, Cassandra, Riak*

---

## STEP 1: Requirements

```
  FUNCTIONAL:
  ✅ put(key, value) — store a key-value pair
  ✅ get(key) → value — retrieve by key
  ✅ delete(key) — remove a key-value pair

  NON-FUNCTIONAL:
  ✅ Highly available (AP in CAP — always writable)
  ✅ Horizontally scalable (add nodes without downtime)
  ✅ Low latency (< 10ms p99 reads and writes)
  ✅ Tunable consistency (strong or eventual per operation)
  ✅ Automatic failure detection and recovery
```

## STEP 2: Core Architecture

```
  ┌──────────────────────────────────────────────────────────────────┐
  │              DISTRIBUTED KV STORE ARCHITECTURE                    │
  │                                                                   │
  │  1. DATA DISTRIBUTION — Consistent Hashing:                      │
  │     Hash ring with virtual nodes (150+ vnodes per physical node)│
  │     key → hash(key) → walk ring clockwise → find N replicas    │
  │                                                                   │
  │  2. REPLICATION — Copy to N nodes:                               │
  │     N=3 (default): Data stored on 3 consecutive nodes on ring   │
  │     Replicas placed in different racks/AZs for fault tolerance  │
  │                                                                   │
  │  3. CONSISTENCY — Quorum:                                        │
  │     W = write ACKs needed, R = read ACKs needed                 │
  │     W + R > N → strong consistency (overlap guaranteed)        │
  │     N=3, W=2, R=2: Strong ⭐ (recommended default)             │
  │     N=3, W=1, R=1: Eventual (fastest, may read stale)          │
  │     N=3, W=3, R=1: Strong reads, slow writes                   │
  │                                                                   │
  │  4. CONFLICT RESOLUTION — Vector Clocks:                         │
  │     Each write carries a vector clock: {A:2, B:1, C:3}         │
  │     Concurrent writes detected when neither clock dominates     │
  │     Resolution: Last-write-wins OR application-level merge     │
  │                                                                   │
  │  5. FAILURE DETECTION — Gossip Protocol:                        │
  │     Every node pings random peers every 1 second               │
  │     If node doesn't respond after T seconds → suspected dead   │
  │     Gossip spreads failure info: O(log N) rounds to reach all  │
  │                                                                   │
  │  6. ANTI-ENTROPY — Merkle Trees:                                │
  │     Each node maintains Merkle tree of its data                 │
  │     Compare tree roots with replica → if different → sync      │
  │     Only transfer differing branches (efficient!)               │
  │     Runs in background continuously                             │
  └──────────────────────────────────────────────────────────────────┘
```

## STEP 3: Handling Failures

```
  SLOPPY QUORUM + HINTED HANDOFF:
  Node C is down → write to next available node D (hint stored)
  When C recovers → D forwards the hinted data to C → D deletes hint

  This ensures writes ALWAYS succeed even during failures.
  Trade-off: Temporarily breaks quorum guarantee (sloppy, not strict).

  PERMANENT FAILURE — ANTI-ENTROPY:
  ├── Compare Merkle trees between replicas
  ├── If root hashes differ → descend tree to find differing keys
  ├── Sync only the differing keys (not entire dataset!)
  └── Merkle tree comparison: O(log N) instead of O(N) full scan
```

## STEP 4: Read/Write Path

```
  WRITE PATH (Dynamo-style):
  Client → Coordinator node (any node can be coordinator)
    → Coordinator sends write to N replica nodes
    → Wait for W ACKs → return success to client
    → Remaining replicas get the write async

  READ PATH:
  Client → Coordinator → send read to N replicas
    → Wait for R responses → compare versions (vector clocks)
    → Return latest version (or all conflicting versions for app resolution)
    → If versions differ: trigger read-repair (update stale replicas)

  READ REPAIR: If during a read, one replica has stale data:
  Coordinator writes the latest version back to the stale replica.
  "Self-healing" — reads fix inconsistencies automatically!
```

## STEP 5: Follow-ups

```
  Q: "How is this different from Redis?"
  A: "Redis is primarily in-memory with optional persistence.
     This KV store is disk-based with replication for durability.
     Redis: sub-ms latency, limited by RAM, best for cache.
     This store: <10ms latency, unlimited storage, best for primary data."

  Q: "How to handle hot keys?"
  A: "A single key getting millions of reads (e.g., celebrity profile):
     1. Read replicas for hot keys
     2. Local cache on coordinator nodes
     3. Key splitting: shard hot key into sub-keys (key:0, key:1, key:2)
        Client reads from random sub-key and merges."
```

---

**Next Chapter**: [Chapter 17: Design Ride-Sharing →](chapter_17_design_ride_sharing.md)
