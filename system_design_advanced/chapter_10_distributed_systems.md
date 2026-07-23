# Chapter 10: Distributed Systems Deep Dive

> *"A distributed system is one in which the failure of a computer you didn't even know existed can render your own computer unusable." — Leslie Lamport*

---

## 10.1 Consensus — Raft vs Paxos

```
  WHY CONSENSUS?
  Multiple nodes need to agree on a value even when some nodes fail.
  Use: Leader election, distributed locks, replicated state machines.

  RAFT (Understandable Consensus) ⭐ Know this one:
  ┌──────────────────────────────────────────────────────────────────┐
  │  THREE ROLES: Leader, Follower, Candidate                       │
  │                                                                   │
  │  NORMAL OPERATION:                                                │
  │  Client → Leader → Append to log → Replicate to majority       │
  │  → Commit → Apply to state machine → Response to client        │
  │                                                                   │
  │  LEADER ELECTION:                                                 │
  │  1. Follower doesn't hear from leader (election timeout: 150ms) │
  │  2. Becomes Candidate, increments term, votes for self          │
  │  3. Requests votes from all nodes                               │
  │  4. Majority votes? → Becomes Leader!                           │
  │  5. Sends heartbeats to prevent new elections                   │
  │                                                                   │
  │  SAFETY: Candidate must have ALL committed entries to win vote  │
  │  → Guarantees new leader has complete committed log             │
  │                                                                   │
  │  Used by: etcd, CockroachDB, TiDB, Consul, RethinkDB          │
  └──────────────────────────────────────────────────────────────────┘

  PAXOS vs RAFT:
  ├── Paxos: Theoretical, more general, harder to understand and implement
  ├── Raft: Designed for understandability, equivalent safety guarantees
  └── Interview: "I'd use Raft-based systems like etcd because it's proven
      and easier to reason about than Paxos for our use case."
```

## 10.2 Clocks & Ordering in Distributed Systems

```
  PROBLEM: No global clock. Node A's clock may differ from Node B's.

  SOLUTIONS:
  ┌──────────────┬──────────────────────────────────────────────────┐
  │ Approach     │ How it works                                      │
  ├──────────────┼──────────────────────────────────────────────────┤
  │ Lamport      │ Logical counter. Incremented on send/receive.   │
  │ Clocks       │ Only gives "happens-before" ordering.            │
  │              │ Can't detect concurrent events.                  │
  ├──────────────┼──────────────────────────────────────────────────┤
  │ Vector       │ Array of counters, one per node.                │
  │ Clocks       │ V[i] = events seen by node i.                   │
  │              │ CAN detect concurrent events!                    │
  │              │ Used by: DynamoDB, Riak for conflict detection  │
  ├──────────────┼──────────────────────────────────────────────────┤
  │ Google       │ GPS + atomic clocks → bounded clock uncertainty │
  │ TrueTime     │ Interval [earliest, latest] instead of point   │
  │              │ Wait out uncertainty before commit               │
  │              │ Enables: External consistency (like serial exec) │
  │              │ Used by: Google Spanner (globally consistent!)  │
  ├──────────────┼──────────────────────────────────────────────────┤
  │ HLC (Hybrid  │ Combines physical clock + logical counter.      │
  │ Logical)     │ Used by: CockroachDB, YugabyteDB               │
  └──────────────┴──────────────────────────────────────────────────┘
```

## 10.3 CRDTs — Conflict-Free Replicated Data Types

```
  PROBLEM: Two users edit the same document on different nodes offline.
  When they reconnect — how to MERGE without conflicts?

  CRDTs: Data structures that automatically merge without coordination.

  TYPES:
  ├── G-Counter (Grow-only): Each node has its own counter.
  │   Merge = take MAX of each node's counter. Total = sum.
  │   Use: View counts, like counts.
  │
  ├── PN-Counter: Two G-Counters (positive + negative).
  │   Value = positive - negative.
  │   Use: Inventory count, cart quantity.
  │
  ├── LWW-Register (Last-Writer-Wins): Value + timestamp.
  │   Merge = keep value with highest timestamp.
  │   Use: User profile fields (name, email).
  │
  ├── OR-Set (Observed-Remove Set): Add/remove with unique tags.
  │   Use: Shopping cart items, collaborative set editing.
  │
  └── RGA (Replicated Growable Array): Ordered list with unique IDs.
      Use: Collaborative text editing (Google Docs approach).

  Used by: Redis CRDT module, Riak, Figma (real-time collaboration)
```

## 10.4 Split-Brain & Quorum

```
  SPLIT-BRAIN: Network partition creates TWO leaders!
  ┌─────────────┐     ╳ NETWORK DOWN ╳     ┌─────────────┐
  │ Node A      │                           │ Node C      │
  │ (thinks it's│                           │ (thinks it's│
  │  leader!)   │                           │  leader!)   │
  │ Node B      │                           │ Node D      │
  └─────────────┘                           │ Node E      │
  Both accept writes → DATA DIVERGENCE!     └─────────────┘

  PREVENTION:
  1. QUORUM: Need majority (N/2 + 1) to operate.
     5 nodes: need 3 to agree → only ONE partition can have majority.
  2. FENCING: Old leader's requests include a stale fence token.
     New leader has higher token → old leader's writes rejected.
  3. STONITH (Shoot The Other Node In The Head): Kill the other leader.
     AWS: Remove the other node from the security group.
```

## 10.5 Byzantine Fault Tolerance

```
  CRASH FAULT: Node stops responding (detectable).
  BYZANTINE FAULT: Node sends WRONG or CONFLICTING information (sneaky!).

  BFT needs 3f+1 nodes to tolerate f faulty nodes.
  3 faulty → need 10 nodes minimum!

  WHERE NEEDED:
  ├── Blockchain (untrusted nodes): Bitcoin, Ethereum
  ├── Aerospace systems (radiation can flip bits)
  ├── Financial systems in adversarial environments
  └── Most distributed systems assume crash faults only (CFT).

  INTERVIEW TIP: "For our internal services, crash fault tolerance via
   Raft (2f+1 nodes) is sufficient. BFT is overkill for trusted networks."
```

---

**Next Chapter**: [Chapter 12: Design a URL Shortener →](chapter_12_design_url_shortener.md)
