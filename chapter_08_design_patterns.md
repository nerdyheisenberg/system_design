# Chapter 8: System Design Patterns & Building Blocks

> *"These are the Lego bricks of system design. Master them, and you can build anything."*

---

## 8.1 Consistent Hashing

```
  PROBLEM: hash(key) % N — when N changes, EVERYTHING rehashes!
  Adding 1 server to 100 means ~99% of keys move. Unacceptable for caches!

  CONSISTENT HASHING: Only K/N keys need to move (K=keys, N=nodes)

  ┌─────────────────────────────────────────────────────────────────┐
  │                  HASH RING                                       │
  │                                                                  │
  │                     0°                                           │
  │                     │                                            │
  │               Node A ●                                           │
  │              ╱       │                                           │
  │            ╱         │                                           │
  │     270° ─┤          │          ├─ 90°                           │
  │            ╲         │        ╱                                  │
  │   Node D ●  ╲       │     ● Node B                              │
  │               ╲     │   ╱                                        │
  │                 ╲   │ ╱                                          │
  │                   ● Node C                                       │
  │                   180°                                           │
  │                                                                  │
  │  Keys are placed on the ring (hashed to a position).            │
  │  Walk CLOCKWISE to find the responsible node.                    │
  │                                                                  │
  │  key1 (at 45°) → walks clockwise → hits Node B                 │
  │  key2 (at 200°) → walks clockwise → hits Node D                │
  │                                                                  │
  │  ADDING Node E at 135°:                                          │
  │  Only keys between Node B (90°) and Node E (135°) move!         │
  │  All other keys stay on their current nodes. ✅                 │
  │                                                                  │
  │  VIRTUAL NODES (solve uneven distribution):                     │
  │  Each physical node gets ~100-200 virtual positions on ring.    │
  │  Node A → A1, A2, A3... A150 (spread around the ring)          │
  │  This ensures even distribution of keys.                        │
  │                                                                  │
  │  Used by: Cassandra, DynamoDB, Memcached, CDNs, Load Balancers │
  └─────────────────────────────────────────────────────────────────┘
```

## 8.2 Rate Limiting Algorithms

### Token Bucket

```
  ┌────────────────────────────────────────────────────┐
  │            TOKEN BUCKET ALGORITHM                   │
  │                                                     │
  │  ┌─────────────────────┐                           │
  │  │     Bucket          │  Capacity: 10 tokens      │
  │  │  ● ● ● ● ● ● ●    │  Refill rate: 1 token/sec │
  │  │                     │                            │
  │  └──────────┬──────────┘                           │
  │             │                                       │
  │    ┌────────▼────────┐                              │
  │    │ Request arrives │                              │
  │    └────────┬────────┘                              │
  │             │                                       │
  │    Token available?                                 │
  │    ├── YES → Consume token, allow request          │
  │    └── NO  → Reject (HTTP 429 Too Many Requests)   │
  │                                                     │
  │  ✅ Allows bursts (up to bucket capacity)          │
  │  ✅ Simple to implement                            │
  │  ✅ Memory efficient (one counter + timestamp)     │
  │  Used by: AWS API Gateway, Stripe                  │
  └────────────────────────────────────────────────────┘
```

### Sliding Window Log

```
  Keep a LOG of timestamps for each request.
  Count requests in the sliding window.

  Window: 1 minute, Limit: 5 requests

  Timeline: ─────────────────────────────────────────▶
  
  Requests: [0:00] [0:15] [0:30] [0:45] [0:55] [1:10] 
  
  At 1:10, window is [0:10 to 1:10]:
  Requests in window: [0:15] [0:30] [0:45] [0:55] [1:10] = 5
  Next request at 1:11 → REJECTED (5 >= limit)

  ✅ Most accurate
  ❌ Memory-heavy (stores all timestamps)
```

### Sliding Window Counter (Hybrid — Best for Interviews)

```
  Combine fixed windows with interpolation:

  Previous window (0:00-1:00): 8 requests
  Current window  (1:00-2:00): 3 requests (so far)
  
  At 1:15 (25% into current window):
  Estimated count = prev × (1 - 0.25) + current
                  = 8 × 0.75 + 3
                  = 9

  If limit is 10 → ALLOW (9 < 10)
  
  ✅ Memory efficient (2 counters per window)
  ✅ Smooth rate limiting
  ✅ Good accuracy
```

### Distributed Rate Limiting

```
  Challenge: 10 API servers, each needs to enforce a GLOBAL limit

  ┌─────────┐ ┌─────────┐ ┌─────────┐
  │Server 1 │ │Server 2 │ │Server 3 │
  └────┬────┘ └────┬────┘ └────┬────┘
       │          │          │
       └──────────┼──────────┘
                  │
           ┌──────▼──────┐
           │   Redis     │  INCR key with TTL
           │  (central   │  if count > limit → reject
           │   counter)  │
           └─────────────┘

  Redis command:
    INCR "rate:user:42"        → increment counter
    EXPIRE "rate:user:42" 60   → expire after 60 seconds
    if result > limit → return 429
```

## 8.3 Bloom Filters

```
  Probabilistic data structure: "Might exist" or "Definitely doesn't exist"

  ┌──────────────────────────────────────────────────────────────┐
  │                   BLOOM FILTER                                │
  │                                                               │
  │  Bit array:  [0][1][0][1][1][0][0][1][0][1][0][0][1][0][1]  │
  │                                                               │
  │  To INSERT "rohit":                                          │
  │    hash1("rohit") = 3  → set bit 3                           │
  │    hash2("rohit") = 7  → set bit 7                           │
  │    hash3("rohit") = 14 → set bit 14                          │
  │                                                               │
  │  To CHECK "rohit":                                           │
  │    Check bits 3, 7, 14. All set? → "MIGHT exist"            │
  │    Any NOT set? → "DEFINITELY does NOT exist"                │
  │                                                               │
  │  FALSE POSITIVES: Yes (bits set by other elements)           │
  │  FALSE NEGATIVES: Never! If it says "no", it's 100% "no"    │
  │                                                               │
  │  Space: ~10 bits per element for 1% false positive rate      │
  │  vs HashSet: ~50+ bytes per element                          │
  │                                                               │
  │  USE CASES:                                                   │
  │  - Cache penetration: Don't query DB for non-existent keys   │
  │  - Spam filtering: Quick check if email is known spam        │
  │  - Web crawlers: Skip already-visited URLs                    │
  │  - Cassandra: Skip SSTables that don't contain a key         │
  └──────────────────────────────────────────────────────────────┘
```

## 8.4 Gossip Protocol

```
  How nodes share information in a decentralized way:
  Like rumor spreading — each node tells a few peers, who tell others.

  Time 0: Node A learns "Node X is down"
  ┌───┐ ┌───┐ ┌───┐ ┌───┐ ┌───┐
  │ A*│ │ B │ │ C │ │ D │ │ E │
  └───┘ └───┘ └───┘ └───┘ └───┘

  Time 1: A tells B and D (picks randomly)
  ┌───┐ ┌───┐ ┌───┐ ┌───┐ ┌───┐
  │ A*│→│ B*│ │ C │ │ D*│ │ E │
  └───┘ └───┘ └───┘ └───┘ └───┘

  Time 2: A, B, D each tell others
  ┌───┐ ┌───┐ ┌───┐ ┌───┐ ┌───┐
  │ A*│ │ B*│→│ C*│ │ D*│→│ E*│
  └───┘ └───┘ └───┘ └───┘ └───┘

  O(log N) rounds to reach ALL nodes!

  ✅ Decentralized — no single point of failure
  ✅ Fault tolerant — works even if some nodes fail
  ✅ Eventually consistent
  ❌ Not instant — takes several rounds to converge

  Used by: Cassandra (node membership), Consul, Redis Cluster
```

## 8.5 Write-Ahead Log (WAL)

```
  Durability pattern: Write to a LOG before writing to main storage.
  If crash happens, replay the log to recover.

  ┌──────────────────────────────────────────────────────┐
  │                WRITE-AHEAD LOG                        │
  │                                                       │
  │  1. Client: "INSERT user(name='Rohit')"               │
  │                                                       │
  │  2. Server writes to WAL (sequential, fast):          │
  │     WAL: [seq=42, INSERT, users, {name: "Rohit"}]     │
  │          → fsync() → Disk                             │
  │                                                       │
  │  3. Server ACKs client: "Success ✅"                  │
  │                                                       │
  │  4. Eventually: Apply changes to actual data files    │
  │     (in-memory data structures, B-Tree pages, etc.)   │
  │                                                       │
  │  ON CRASH RECOVERY:                                   │
  │  1. Read WAL from last checkpoint                     │
  │  2. Replay operations                                 │
  │  3. Data is recovered! No data loss.                  │
  │                                                       │
  │  Used by: PostgreSQL, MySQL, Redis (AOF), Kafka,     │
  │           every serious database!                      │
  └──────────────────────────────────────────────────────┘
```

## 8.6 Idempotency

```
  An operation is IDEMPOTENT if calling it multiple times
  has the same effect as calling it once.

  IDEMPOTENT:
  GET /users/42     → Same result every time ✅
  PUT /users/42     → Sets to same state ✅
  DELETE /users/42  → User is deleted (already deleted = still deleted) ✅

  NOT IDEMPOTENT:
  POST /orders      → Creates new order each time! 
  POST /users/42/credits?amount=100  → Adds $100 each time!

  WHY IT MATTERS in distributed systems:
  ┌──────┐   request   ┌──────┐    timeout!    ┌──────┐
  │Client│────────────▶│Server│──── no ACK ────│Client│
  │      │             │ ✅   │                │      │
  │      │   retry!    │      │                │      │
  │      │────────────▶│ ???  │  Did it process│      │
  └──────┘             └──────┘  twice?!       └──────┘

  SOLUTION: Idempotency Key
  Client sends a unique key with each request:
  POST /payments
  Idempotency-Key: "uuid-abc-123-def"
  
  Server: "Have I seen this key before?"
  YES → Return cached result (don't process again)
  NO  → Process, store result with key, return result

  Used by: Stripe, PayPal, all payment APIs
```

## 8.7 Geospatial Indexing

```
  PROBLEM: "Find all restaurants within 5km of my location"
  A full table scan checking distance for every restaurant = O(N). Too slow!

  GEOHASH:
  Encode (latitude, longitude) into a STRING by recursively dividing earth:
  
  (37.7749, -122.4194) → "9q8yyk8y"

  Key insight: NEARBY locations share a COMMON PREFIX!
  "9q8yyk" is a 5km × 5km cell
  "9q8yy"  is a 25km × 25km cell
  
  To find nearby restaurants:
  1. Compute my geohash prefix (e.g., "9q8yyk")
  2. Query: WHERE geohash LIKE '9q8yyk%'  → instant!
  3. Also check adjacent cells (8 neighbors)

  QUADTREE:
  Recursively divide 2D space into 4 quadrants:
  
  ┌─────────┬─────────┐
  │         │   ┌──┬──┤
  │ NW      │ NE│  │  │  ← subdivide when too many points
  │(sparse) │   ├──┼──┤
  │         │   │● │  │
  ├─────────┼───┴──┴──┤
  │   ┌──┬──┤         │
  │ SW│● │  │   SE    │
  │   ├──┼──┤         │
  │   │  │● │         │
  └───┴──┴──┴─────────┘

  Quadtree adapts to data density — more splits where more data exists.

  Used by: Uber (finding nearby drivers), Yelp, Google Maps
```

## 8.8 Pattern Selection Guide

```
┌──────────────────────────────────┬─────────────────────────────────┐
│ REQUIREMENT                      │ PATTERN TO REACH FOR            │
├──────────────────────────────────┼─────────────────────────────────┤
│ Distribute data across servers   │ Consistent Hashing             │
│ Limit API request rates          │ Token Bucket / Sliding Window  │
│ Check if element exists (fast)   │ Bloom Filter                   │
│ Spread info in peer-to-peer      │ Gossip Protocol                │
│ Ensure data durability           │ Write-Ahead Log (WAL)          │
│ Handle retries safely            │ Idempotency Keys               │
│ Find nearby locations            │ Geohash / Quadtree             │
│ Prevent cascading failures       │ Circuit Breaker                │
│ Coordinate distributed services  │ Saga Pattern                   │
│ Detect data corruption           │ Checksums / Merkle Trees       │
│ Elect a leader                   │ Raft / Paxos Consensus         │
│ Synchronize replicas             │ Merkle Trees + Anti-Entropy    │
│ Handle hot keys / celebrities    │ Data partitioning + caching    │
│ Ensure ordering of events        │ Sequence numbers / Lamport     │
└──────────────────────────────────┴─────────────────────────────────┘
```

---

**Next Chapter**: [Chapter 9: Real-World System Designs →](chapter_09_real_designs.md)
