# Chapter 10: Distributed Systems Deep Dive

> *"A distributed system is one in which the failure of a computer you didn't even know existed can render your own computer unusable." — Leslie Lamport*

---

## 10.1 The 8 Fallacies of Distributed Computing

```
  Peter Deutsch's 8 Fallacies — assumptions developers WRONGLY make:

  ┌──────────────────────────────────────────────────────────────┐
  │ 1. The network is reliable         → Packets get lost!      │
  │ 2. Latency is zero                 → Network calls ≠ local  │
  │ 3. Bandwidth is infinite           → Large payloads matter  │
  │ 4. The network is secure           → Always encrypt!        │
  │ 5. Topology doesn't change         → Servers come and go    │
  │ 6. There is one administrator      → Multiple teams/orgs    │
  │ 7. Transport cost is zero          → Serialization has cost │
  │ 8. The network is homogeneous      → Different HW/SW/OS    │
  └──────────────────────────────────────────────────────────────┘

  IMPLICATION FOR SYSTEM DESIGN:
  Every network call can: fail, be slow, be duplicated, arrive out of order.
  Design for failure, not for success!
```

## 10.2 Clocks and Time

```
  PROBLEM: In distributed systems, "what happened first?" is HARD.

  Physical Clocks:
  ┌──────────────────────────────────────────────────────────────┐
  │ Node A clock: 10:00:00.000                                   │
  │ Node B clock: 10:00:00.003  (3ms ahead!)                    │
  │ Node C clock: 09:59:59.998  (2ms behind!)                   │
  │                                                               │
  │ NTP (Network Time Protocol) synchronizes clocks              │
  │ but can only get within ~1ms-50ms accuracy.                  │
  │                                                               │
  │ DANGER: Using timestamps for ordering:                       │
  │ Node A writes x=1 at 10:00:00.000                           │
  │ Node B writes x=2 at 09:59:59.999 (actually AFTER, but      │
  │   B's clock is slow → looks like BEFORE!)                    │
  │ Last Write Wins → picks x=1 (WRONG! x=2 was actually last)  │
  └──────────────────────────────────────────────────────────────┘

  LAMPORT CLOCKS (Logical ordering):
  ┌──────────────────────────────────────────────────────────────┐
  │ Each node maintains a counter.                               │
  │ Rules:                                                        │
  │ 1. Before local event: counter++                             │
  │ 2. Before sending message: counter++, attach counter         │
  │ 3. On receiving message: counter = max(local, received) + 1  │
  │                                                               │
  │ Node A:  [1]──send(1)──▶ [2]────────────────── [3]          │
  │ Node B:  [1]──── [2]──── [3]──receive(1)──[4]── [5]        │
  │                                                               │
  │ Lamport timestamp 4 > 1, so we KNOW the receive happened    │
  │ after the send. Causal ordering preserved!                   │
  │                                                               │
  │ LIMITATION: If A=5 and B=5, we can't tell which came first  │
  │ (concurrent events). Need VECTOR CLOCKS for that.           │
  └──────────────────────────────────────────────────────────────┘

  VECTOR CLOCKS (Used by DynamoDB):
  ┌──────────────────────────────────────────────────────────────┐
  │ Each node maintains a vector [A_count, B_count, C_count]     │
  │                                                               │
  │ Node A writes x=1:    [A:1, B:0, C:0]                       │
  │ Node B reads, writes:  [A:1, B:1, C:0]                      │
  │ Node C writes x=3:    [A:0, B:0, C:1]  ← CONCURRENT!       │
  │                                                               │
  │ Comparing vectors:                                            │
  │ [A:1, B:1] vs [A:0, C:1]                                    │
  │ Neither dominates the other → CONFLICT detected!             │
  │ Return BOTH versions → client/app resolves                   │
  │                                                               │
  │ Used by: Amazon DynamoDB for conflict detection              │
  └──────────────────────────────────────────────────────────────┘

  GOOGLE TRUETIME (Google Spanner):
  ┌──────────────────────────────────────────────────────────────┐
  │ Instead of a timestamp, returns an INTERVAL:                 │
  │ TrueTime.now() = [earliest, latest]                         │
  │                                                               │
  │ Uses atomic clocks + GPS receivers in every datacenter       │
  │ Error bound: ~1-7 milliseconds                              │
  │                                                               │
  │ For strict ordering:                                          │
  │ Wait until: my_commit_timestamp.earliest > other.latest     │
  │ Then we KNOW our commit came after. External consistency!    │
  │                                                               │
  │ This is what makes Spanner globally consistent AND fast.     │
  │ No other database has hardware-assisted time like this.      │
  └──────────────────────────────────────────────────────────────┘
```

## 10.3 Consensus Algorithms

### Raft — Understandable Consensus

```
  PROBLEM: N nodes need to AGREE on a value, even if some nodes crash.

  RAFT has 3 roles:
  ┌──────────────────────────────────────────────────────────────┐
  │ LEADER:    Handles all client requests, replicates to others│
  │ FOLLOWER:  Passive, just replicates what leader says        │
  │ CANDIDATE: Trying to become leader (during election)        │
  └──────────────────────────────────────────────────────────────┘

  LEADER ELECTION:
  ┌──────────────────────────────────────────────────────────────┐
  │                                                               │
  │  Normal Operation:                                           │
  │  Leader sends heartbeats every 150ms to all followers.       │
  │                                                               │
  │  Leader crashes:                                              │
  │  1. Followers stop receiving heartbeats                      │
  │  2. After timeout (150-300ms), a follower becomes candidate  │
  │  3. Candidate increments term, votes for itself              │
  │  4. Requests votes from other nodes                          │
  │  5. If majority votes YES → becomes new leader              │
  │  6. If multiple candidates → split vote → retry with random │
  │     timeout (prevents livelock)                              │
  │                                                               │
  │  KEY: Only ONE leader per term. Majority (N/2 + 1) required.│
  │  With 5 nodes, can tolerate 2 failures.                     │
  └──────────────────────────────────────────────────────────────┘

  LOG REPLICATION:
  ┌──────────────────────────────────────────────────────────────┐
  │                                                               │
  │  Client → Leader: "Set x = 5"                                │
  │                                                               │
  │  1. Leader appends to its log: [term:3, set x=5]            │
  │  2. Leader sends to ALL followers (AppendEntries RPC)        │
  │  3. Followers append to their logs, respond ACK              │
  │  4. When MAJORITY (3/5) ACK → Leader commits                │
  │  5. Leader responds to client: "Success"                     │
  │  6. Next heartbeat tells followers: "commit up to index N"  │
  │                                                               │
  │  Leader log:   [set x=1] [set y=2] [set x=5] ←committed    │
  │  Follower 1:   [set x=1] [set y=2] [set x=5] ✅           │
  │  Follower 2:   [set x=1] [set y=2] [set x=5] ✅           │
  │  Follower 3:   [set x=1] [set y=2]            (slow, but OK)│
  │  Follower 4:   [set x=1]                      (crashed)     │
  │                                                               │
  │  3 out of 5 have it → COMMITTED. Even if 3,4 crash, data safe│
  └──────────────────────────────────────────────────────────────┘

  Used by: etcd, CockroachDB, TiDB, HashiCorp Consul & Vault
```

## 10.4 Key Papers Distilled

### Amazon Dynamo Paper (2007)

```
  KEY INNOVATIONS:
  ┌──────────────────────────────────────────────────────────────┐
  │ 1. Consistent Hashing:    Distribute data across nodes      │
  │    with virtual nodes for balance                           │
  │                                                               │
  │ 2. Quorum (N, R, W):     Tunable consistency                │
  │    N=3, R=2, W=2 → strong  |  N=3, R=1, W=1 → fast       │
  │                                                               │
  │ 3. Vector Clocks:        Detect and resolve conflicts       │
  │                                                               │
  │ 4. Sloppy Quorum:        When preferred node is down,      │
  │    write to next healthy node (hinted handoff)              │
  │                                                               │
  │ 5. Anti-Entropy:         Merkle trees compare data across   │
  │    replicas and sync differences                            │
  │                                                               │
  │ 6. Gossip Protocol:      Decentralized failure detection    │
  │                                                               │
  │ DESIGN PHILOSOPHY:                                           │
  │ "Always writable" — availability over consistency            │
  │ Shopping cart must ALWAYS work, even during failures.        │
  │ Better to have a slightly stale cart than a broken one.     │
  │                                                               │
  │ Legacy: Influenced DynamoDB, Cassandra, Riak, Voldemort     │
  └──────────────────────────────────────────────────────────────┘
```

### Google Bigtable Paper (2006)

```
  KEY INNOVATIONS:
  ┌──────────────────────────────────────────────────────────────┐
  │ SPARSE, DISTRIBUTED, SORTED MAP                              │
  │                                                               │
  │ Data Model: (row_key, column_family:column, timestamp) → value│
  │                                                               │
  │  Row Key    │ cf:name  │ cf:email       │ cf:age │           │
  │  ───────────┼──────────┼────────────────┼────────│           │
  │  user#001   │ "Rohit"  │ "r@mail.com"   │ "30"   │           │
  │  user#002   │ "Alice"  │ NULL           │ "25"   │  ← sparse │
  │                                                               │
  │ Rows sorted by key → efficient range scans                  │
  │ Column families group related columns (stored together)     │
  │ Each cell has multiple timestamped versions                  │
  │                                                               │
  │ Storage: SSTables (Sorted String Tables) + MemTable          │
  │ → This is the LSM Tree architecture (see Chapter 2)         │
  │                                                               │
  │ Legacy: Inspired HBase, Cassandra's data model              │
  └──────────────────────────────────────────────────────────────┘
```

### Google Spanner Paper (2012)

```
  THE IMPOSSIBLE DATABASE:
  ┌──────────────────────────────────────────────────────────────┐
  │ Globally distributed SQL database with:                      │
  │ ✅ ACID transactions across continents                      │
  │ ✅ External consistency (strongest possible!)                │
  │ ✅ Automatic sharding and replication                       │
  │ ✅ SQL queries                                               │
  │                                                               │
  │ SECRET SAUCE: TrueTime API                                   │
  │ Hardware: Atomic clocks + GPS in every datacenter            │
  │ API: TT.now() → [earliest, latest] (bounded uncertainty)    │
  │                                                               │
  │ Commit wait: After assigning timestamp, Spanner WAITS       │
  │ until the uncertainty interval passes.                       │
  │ This guarantees that no other transaction can have a later   │
  │ timestamp but actually occurred before!                      │
  │                                                               │
  │ Wait time: ~1-7ms (because atomic clocks are very precise)  │
  │                                                               │
  │ Legacy: CockroachDB recreates this WITHOUT atomic clocks    │
  │ (uses NTP + causal timestamps, slightly higher latency)     │
  └──────────────────────────────────────────────────────────────┘
```

### Google Borg Paper (2015 — Predecessor to Kubernetes)

```
  ┌──────────────────────────────────────────────────────────────┐
  │ Borg manages Google's entire compute infrastructure:         │
  │                                                               │
  │ - Runs ~100K+ jobs across millions of machines              │
  │ - Cell = cluster = ~10K machines                             │
  │ - BorgMaster (≈ K8s Control Plane):                         │
  │   Schedules tasks, monitors health, handles failures        │
  │ - Borglet (≈ kubelet): Agent on each machine                │
  │                                                               │
  │ KEY CONCEPTS THAT BECAME KUBERNETES:                         │
  │ Borg Jobs → Kubernetes Deployments                          │
  │ Borg Tasks → Kubernetes Pods                                │
  │ Borg Alloc → Resource requests/limits                       │
  │ Borg Cell → Kubernetes Cluster                              │
  │ BorgMaster → Control Plane (API Server + Scheduler)         │
  │                                                               │
  │ What Borg taught Google:                                      │
  │ 1. Declarative > Imperative ("I want 3 replicas" not "start │
  │    process on server X")                                     │
  │ 2. Containers are better than VMs for packing efficiency    │
  │ 3. Labels > fixed hierarchies for organizing                │
  │ 4. Each service should have a unique DNS name               │
  └──────────────────────────────────────────────────────────────┘
```

## 10.5 Linearizability vs Serializability

```
  These terms are FREQUENTLY confused in interviews!

  LINEARIZABILITY (Single-object consistency):
  ┌──────────────────────────────────────────────────────────────┐
  │ Once a write completes, ALL subsequent reads return the     │
  │ new value. No "going back in time."                         │
  │                                                               │
  │ Time ──────────────────────────────────────────────▶        │
  │                                                               │
  │ Write(x=1) ──[start]────[end]──                             │
  │                   Read(x) → must return 1, not 0!           │
  │                                                               │
  │ Like a single-machine atomic variable in C++:               │
  │ std::atomic<int> x;  // always see latest write            │
  └──────────────────────────────────────────────────────────────┘

  SERIALIZABILITY (Multi-object transaction ordering):
  ┌──────────────────────────────────────────────────────────────┐
  │ The RESULT of concurrent transactions is equivalent to      │
  │ SOME serial execution (one after another).                  │
  │                                                               │
  │ T1: Transfer $100 from A to B                               │
  │ T2: Calculate total balance (A + B)                         │
  │                                                               │
  │ Serializable: T2 sees either BEFORE or AFTER T1, never     │
  │ in the middle (where A is debited but B not yet credited)   │
  └──────────────────────────────────────────────────────────────┘

  STRICT SERIALIZABILITY (Both!):
  Transactions appear to execute in a serial order that
  respects real-time ordering. The GOLD STANDARD.
  Provided by: Google Spanner, CockroachDB

  ┌─────────────────┬────────────────┬─────────────────────────┐
  │                 │ Linearizable   │ Serializable             │
  ├─────────────────┼────────────────┼─────────────────────────┤
  │ Scope           │ Single object  │ Multi-object transactions│
  │ Guarantees      │ Recency        │ Isolation                │
  │ Example         │ Atomic register│ Database transactions    │
  └─────────────────┴────────────────┴─────────────────────────┘
```

## 10.6 CRDTs (Conflict-Free Replicated Data Types)

```
  Data structures that can be merged WITHOUT conflicts!
  Perfect for multi-leader / leaderless systems.

  G-COUNTER (Grow-only Counter):
  ┌──────────────────────────────────────────────────────────────┐
  │  Each node increments its OWN counter:                      │
  │                                                               │
  │  Node A: {A: 5, B: 0, C: 0}                                │
  │  Node B: {A: 0, B: 3, C: 0}                                │
  │  Node C: {A: 0, B: 0, C: 7}                                │
  │                                                               │
  │  MERGE: Take max of each entry:                             │
  │  Result: {A: 5, B: 3, C: 7}  → Total = 15                 │
  │                                                               │
  │  No conflicts possible! ✅                                  │
  └──────────────────────────────────────────────────────────────┘

  G-SET (Grow-only Set):
  Add elements, never remove. Merge = union of all elements.

  OR-SET (Observed-Remove Set):
  Can add AND remove. Each add gets unique tag.
  Remove only removes tags seen locally.

  Used by: Redis CRDT, Riak, collaborative editing (Google Docs)
```

## 10.7 Split-Brain Problem

```
  ┌──────────────────────────────────────────────────────────────┐
  │                    SPLIT-BRAIN                                │
  │                                                               │
  │  Network partition divides cluster into two groups:          │
  │                                                               │
  │  ┌─── Partition A ───┐    ╳    ┌─── Partition B ───┐       │
  │  │ Node 1 (leader!)  │  WALL  │ Node 3 (leader!)  │       │
  │  │ Node 2            │  (net  │ Node 4            │       │
  │  └───────────────────┘  down) │ Node 5            │       │
  │                               └───────────────────┘        │
  │                                                               │
  │  BOTH partitions think THEY are the real cluster!           │
  │  Both accept writes → DATA DIVERGES → CHAOS!               │
  │                                                               │
  │  SOLUTIONS:                                                   │
  │                                                               │
  │  1. QUORUM: Only partition with MAJORITY (3/5) can operate  │
  │     Partition A (2 nodes) → read-only or offline            │
  │     Partition B (3 nodes) → continues operating ✅         │
  │                                                               │
  │  2. FENCING TOKENS: Old leader's requests are rejected      │
  │     when presenting an outdated fencing token               │
  │                                                               │
  │  3. STONITH: "Shoot The Other Node In The Head"             │
  │     Forcefully power off the node you suspect is rogue       │
  │     (used in PostgreSQL HA clusters)                        │
  └──────────────────────────────────────────────────────────────┘
```

---

**Next Chapter**: [Chapter 11: Interview Questions →](chapter_11_interview_questions.md)
