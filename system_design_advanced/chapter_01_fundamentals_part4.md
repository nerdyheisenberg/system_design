# Chapter 1: System Design Fundamentals (Part 4)

## 1.7 CAP Theorem — The Most Important Concept

```
┌─────────────────────────────────────────────────────────────────────────┐
│                         CAP THEOREM                                      │
│                                                                          │
│  In a distributed system, during a NETWORK PARTITION,                   │
│  you can guarantee only TWO of three properties:                        │
│                                                                          │
│                      Consistency (C)                                     │
│                          ╱╲                                              │
│                         ╱  ╲                                             │
│                        ╱    ╲                                            │
│                       ╱ PICK ╲                                           │
│                      ╱  TWO   ╲                                          │
│                     ╱          ╲                                          │
│      Availability (A) ────────── Partition Tolerance (P)                │
│                                                                          │
│  C = Every read gets the MOST RECENT write (or an error)                │
│  A = Every request gets a non-error response (no timeouts)              │
│  P = System works despite network failures between nodes                │
│                                                                          │
│  ⚡ CRITICAL INSIGHT:                                                    │
│  P is NOT optional in distributed systems. Networks WILL fail.          │
│  So the REAL choice is always: CP or AP?                                │
│                                                                          │
│  CP = Consistency + Partition Tolerance                                  │
│       → During partition: REJECT requests rather than serve stale data  │
│       → Examples: ZooKeeper, HBase, MongoDB (default), Google Spanner  │
│       → Use for: Banking, inventory, leader election, seat booking     │
│                                                                          │
│  AP = Availability + Partition Tolerance                                 │
│       → During partition: SERVE requests even with stale data           │
│       → Examples: Cassandra, DynamoDB, CouchDB, DNS                    │
│       → Use for: Social media feeds, shopping carts, view counts       │
└─────────────────────────────────────────────────────────────────────────┘
```

### CAP Decision Tree for Interviews

```
  "What would you choose?" — Here's a framework:

  Is the data FINANCIAL or involves MONEY?
  ├── YES → CP (You CANNOT show wrong balance or double-charge)
  │         Examples: Bank balance, stock trading, payment status
  │         "Better to show an error than a wrong balance."
  └── NO ──→ Does STALE data cause REAL HARM?
              ├── YES → CP with high availability engineering
              │         Examples: Auth/permissions, inventory count,
              │         medical records, seat reservation
              │         "Showing 5 seats when there are 0 is harmful."
              └── NO ──→ AP (Eventual consistency is fine)
                          Examples: Social feed, likes count, user 
                          profile updates, product reviews, DNS
                          "A 2-second delay in seeing a 'like' is fine."

  REAL-WORLD APPLICATION:
  ┌─────────────────────────────────────────────────────────────────┐
  │  IN THE SAME APPLICATION, you use BOTH CP and AP:              │
  │                                                                  │
  │  Amazon.com:                                                    │
  │  ├── Shopping Cart → AP (Dynamo paper: "always writable")      │
  │  │   "Better to have a stale cart than a broken one"           │
  │  ├── Checkout/Payment → CP (MUST be consistent)                │
  │  │   "Never charge twice, never lose a charge"                 │
  │  ├── Product Reviews → AP (eventual consistency fine)          │
  │  │   "Seeing a review 5 seconds late is OK"                    │
  │  └── Inventory Count → CP (prevent overselling)                │
  │      "Showing 'in stock' when sold out causes refund costs"   │
  └─────────────────────────────────────────────────────────────────┘
```

### CAP In Practice — Real-World Database Classification

```
┌────────────────────┬─────┬─────────────────────────────────────────────┐
│ System             │ Type│ Why?                                         │
├────────────────────┼─────┼─────────────────────────────────────────────┤
│ PostgreSQL (single)│ CA  │ No partitions possible (single node)        │
│ PostgreSQL (repl)  │ CP  │ Sync replication: rejects writes if replica │
│                    │     │ unreachable                                  │
│ MongoDB (default)  │ CP  │ During partition, minority rejects writes   │
│ MongoDB (w:1)      │ AP  │ With write concern 1, accepts writes even  │
│                    │     │ if replicas unreachable                      │
│ Cassandra          │ AP  │ Always writable, tunable consistency        │
│ Cassandra (QUORUM) │ CP  │ With QUORUM reads+writes, becomes CP       │
│ DynamoDB           │ AP  │ "Always on" — high availability default    │
│ DynamoDB (strong)  │ CP  │ Strongly consistent reads available        │
│ Redis Cluster      │ AP  │ Async replication, may lose recent writes  │
│ ZooKeeper          │ CP  │ Quorum reads/writes, blocks during split   │
│ Google Spanner     │ CP  │ TrueTime — external consistency            │
│ CockroachDB        │ CP  │ Serializable, may increase latency         │
│ etcd               │ CP  │ Raft consensus, majority required          │
└────────────────────┴─────┴─────────────────────────────────────────────┘

  ⚡ KEY INSIGHT: Many databases are TUNABLE!
     Cassandra and DynamoDB can be CP or AP depending on your 
     consistency level settings. This is a great interview point.
```

### PACELC Theorem — The Real-World Extension of CAP

```
  CAP only talks about PARTITION scenarios. But partitions are RARE!
  Most of the time, your system is running NORMALLY.

  PACELC: What happens during NORMAL operation?

  if (Partition) → choose Availability or Consistency
  else (Normal)  → choose Latency or Consistency

  ┌──────────────┬──────────────┬────────────────────────────────┐
  │ System       │ P → A or C  │ E (Normal) → L or C            │
  ├──────────────┼──────────────┼────────────────────────────────┤
  │ DynamoDB     │ PA           │ EL (low latency, async repl)   │
  │ Cassandra    │ PA           │ EL (tunable per query)         │
  │ MongoDB      │ PC           │ EC (waits for replication)     │
  │ Spanner      │ PC           │ EC (TrueTime commit wait)      │
  │ CockroachDB  │ PC           │ EL (optimized, but still CP)  │
  │ Redis Cluster│ PA           │ EL (async, sub-ms latency)     │
  └──────────────┴──────────────┴────────────────────────────────┘

  INTERVIEW POWER MOVE:
  "CAP tells us what happens during partitions, but PACELC gives us
   the full picture. For our feed service, I'd choose PA/EL — we want
   low latency during normal operation AND availability during failures.
   For checkout, I'd choose PC/EC — consistency is non-negotiable."
```

## 1.8 Consistency Models — The Complete Spectrum

```
┌─────────────────────────────────────────────────────────────────────────┐
│                    CONSISTENCY SPECTRUM                                   │
│                                                                          │
│  STRONG ◄──────────────────────────────────────────────────► WEAK       │
│                                                                          │
│  ┌────────────┐ ┌──────────────┐ ┌───────────┐ ┌───────────────────┐  │
│  │Lineariz-   │ │Sequential    │ │ Causal    │ │ Eventual          │  │
│  │able        │ │Consistency   │ │Consistency│ │ Consistency       │  │
│  ├────────────┤ ├──────────────┤ ├───────────┤ ├───────────────────┤  │
│  │Real-time   │ │Ops appear in │ │Causally   │ │If no new writes,  │  │
│  │ordering.   │ │SOME total    │ │related    │ │eventually all     │  │
│  │All nodes   │ │order that    │ │ops appear │ │reads return last  │  │
│  │see same    │ │matches each  │ │in order.  │ │written value.     │  │
│  │data at     │ │node's local  │ │Concurrent │ │No ordering        │  │
│  │same time.  │ │order.        │ │ops: any   │ │guarantees.        │  │
│  │            │ │              │ │order OK.  │ │                   │  │
│  ├────────────┤ ├──────────────┤ ├───────────┤ ├───────────────────┤  │
│  │Spanner,    │ │ZooKeeper     │ │DynamoDB   │ │Cassandra, DNS,    │  │
│  │CockroachDB │ │              │ │(sessions) │ │S3, ElastiCache    │  │
│  ├────────────┤ ├──────────────┤ ├───────────┤ ├───────────────────┤  │
│  │Slowest     │ │Moderate      │ │Fast       │ │Fastest            │  │
│  │Highest cost│ │              │ │           │ │Lowest cost        │  │
│  └────────────┘ └──────────────┘ └───────────┘ └───────────────────┘  │
└─────────────────────────────────────────────────────────────────────────┘
```

### Eventual Consistency — What It Really Looks Like

```
  Client A writes: x = 42 to Node 1 (primary)

  Time ──────────────────────────────────────────────────▶

  Node 1: [x=42] ────────────────────────────────────────  ← immediate
  Node 2: [x=0 ] ───── [x=0] ───── [x=42] ──────────────  ← 50ms lag
  Node 3: [x=0 ] ───── [x=0] ─────── [x=0] ── [x=42] ──  ← 150ms lag

  Client B reads from Node 3 at different times:
    T=10ms  → gets x=0   (STALE! But "correct" in eventual consistency)
    T=200ms → gets x=42  (caught up)

  WHEN THIS IS ACCEPTABLE:
  ├── Social media likes count (off by 1 for 100ms? Who cares)
  ├── View count on YouTube (approximate is fine)
  ├── User profile updates (name change propagates in seconds)
  ├── Recommendation feed (slightly stale is OK)
  └── DNS records (TTL-based, minutes of staleness accepted)

  WHEN THIS IS DANGEROUS:
  ├── Bank balance (showing wrong amount → overdraft)
  ├── Inventory count (showing "in stock" when sold out → angry customers)
  ├── Authentication (revoking permissions must be immediate)
  ├── Seat booking (two people book same seat)
  └── Leader election (two leaders = split-brain catastrophe)
```

### Read-Your-Own-Writes Consistency

```
  PROBLEM: User updates profile name, refreshes, sees OLD name!

  ┌──────┐  WRITE name="Rohit"  ┌──────────┐
  │ User │─────────────────────▶│ Primary  │──▶ replication lag
  │      │                      └──────────┘
  │      │  READ name=???       ┌──────────┐
  │      │◀─────────────────────│ Replica  │  ← still has old data!
  └──────┘                      └──────────┘

  SOLUTIONS:
  1. Read from primary for "own" data (user's own profile)
  2. Read from primary for T seconds after a write
  3. Client remembers last write timestamp, requests data >= that timestamp
  4. "Sticky sessions" — route same user to same replica (fragile)

  INTERVIEW ANSWER: "For user-facing reads of data the user just wrote,
   I'd read from the primary for 5 seconds after the write. For reads
   of OTHER users' data, replicas are fine — eventual consistency."
```

---

*Continue to [Part 5: Load Balancing, DNS & Reverse Proxies →](chapter_01_fundamentals_part5.md)*
