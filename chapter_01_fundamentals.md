# Chapter 1: System Design Fundamentals

> *"The key to system design is not finding the perfect solution — it's making the right trade-offs and communicating them clearly."*

---

## 🎯 What This Chapter Covers
- How to approach a system design interview
- Scalability (vertical vs horizontal)
- Back-of-envelope estimation
- Availability, reliability, and SLAs
- Latency, throughput, and performance
- CAP Theorem and consistency models
- Load balancing deep dive
- DNS and reverse proxies

---

## 1.1 The System Design Interview Framework

The #1 mistake candidates make: **jumping straight to drawing boxes**. Instead, use a structured approach:

```
┌─────────────────────────────────────────────────────────────────────┐
│              THE 5-STEP INTERVIEW FRAMEWORK                         │
│                                                                      │
│  STEP 1: REQUIREMENTS (5 min)                                       │
│  ├── Functional: What does the system DO?                           │
│  ├── Non-functional: Scale? Latency? Availability? Consistency?     │
│  └── Constraints: Users? QPS? Data size? Geography?                 │
│                                                                      │
│  STEP 2: ESTIMATION (5 min)                                         │
│  ├── Daily Active Users (DAU)                                       │
│  ├── Queries Per Second (QPS)                                       │
│  ├── Storage requirements                                           │
│  └── Bandwidth & network                                            │
│                                                                      │
│  STEP 3: HIGH-LEVEL DESIGN (10-15 min)                              │
│  ├── Core components (clients, servers, DBs, caches)                │
│  ├── API design (endpoints / RPC methods)                           │
│  ├── Data model (schema, entities)                                  │
│  └── Data flow arrows                                               │
│                                                                      │
│  STEP 4: DEEP DIVE (10-15 min)                                      │
│  ├── Bottleneck identification                                      │
│  ├── Scaling strategies                                             │
│  ├── Trade-off discussions                                          │
│  └── Failure scenarios                                              │
│                                                                      │
│  STEP 5: WRAP-UP (5 min)                                            │
│  ├── Summarize design decisions                                     │
│  ├── Identify operational concerns (monitoring, alerts)             │
│  └── Future improvements                                           │
└─────────────────────────────────────────────────────────────────────┘
```

### What Interviewers Actually Evaluate

```
┌────────────────────────────────────────────────────┐
│           INTERVIEW SCORING RUBRIC                  │
├──────────────────────┬─────────────────────────────┤
│ Criteria              │ What They Look For          │
├──────────────────────┼─────────────────────────────┤
│ Problem Exploration   │ Do you ask good questions?  │
│                       │ Clarify before designing    │
├──────────────────────┼─────────────────────────────┤
│ High-Level Design     │ Logical component layout    │
│                       │ Clean data flow             │
├──────────────────────┼─────────────────────────────┤
│ Technical Depth       │ Know WHY, not just WHAT     │
│                       │ Implementation details      │
├──────────────────────┼─────────────────────────────┤
│ Trade-off Analysis    │ Justify every decision      │
│                       │ "I chose X because..."      │
├──────────────────────┼─────────────────────────────┤
│ Communication         │ Drive the conversation      │
│                       │ Think out loud               │
└──────────────────────┴─────────────────────────────┘
```

> **🔴 RED FLAG**: Giving one solution without discussing alternatives.
> **🟢 GREEN FLAG**: "We could use X here, but Y is better because..."

---

## 1.2 Scalability

### Vertical Scaling (Scale Up) vs Horizontal Scaling (Scale Out)

```
    VERTICAL SCALING                    HORIZONTAL SCALING
    (Scale Up)                          (Scale Out)

    ┌──────────────┐                   ┌────────┐ ┌────────┐ ┌────────┐
    │              │                   │ Server │ │ Server │ │ Server │
    │   BIGGER     │                   │   1    │ │   2    │ │   3    │
    │   SERVER     │                   └───┬────┘ └───┬────┘ └───┬────┘
    │              │                       │          │          │
    │  More CPU    │                   ┌───┴──────────┴──────────┴───┐
    │  More RAM    │                   │       LOAD BALANCER         │
    │  More Disk   │                   └─────────────┬───────────────┘
    │              │                                 │
    └──────────────┘                          ┌──────┴──────┐
                                              │   Clients   │
                                              └─────────────┘

    ✅ Simple                          ✅ No single point of failure
    ✅ No code changes                 ✅ Theoretically unlimited
    ❌ Hardware limits                  ✅ Cost-effective (commodity HW)
    ❌ Single point of failure          ❌ Complexity (distributed state)
    ❌ Expensive at high end            ❌ Data consistency challenges
```

### When to Use Which?

```
┌─────────────────────────────────────────────────────────────────────┐
│                    SCALING DECISION TREE                             │
│                                                                      │
│  Is your traffic < 10K QPS?                                         │
│  ├── YES → Start with vertical scaling (simpler)                    │
│  └── NO ──→ Do you need high availability?                          │
│              ├── YES → Horizontal scaling (multiple servers)         │
│              └── NO ──→ Can you afford downtime for upgrades?        │
│                          ├── YES → Vertical might still work        │
│                          └── NO ──→ Horizontal scaling               │
│                                                                      │
│  RULE OF THUMB: Start vertical, go horizontal when you hit limits   │
└─────────────────────────────────────────────────────────────────────┘
```

---

## 1.3 Back-of-Envelope Estimation

This is CRITICAL in interviews. You must estimate quickly and reasonably.

### Powers of 2 — Memorize These

```
┌───────────┬──────────────┬───────────────┐
│ Power     │ Exact Value  │ Approx        │
├───────────┼──────────────┼───────────────┤
│ 2^10      │ 1,024        │ ~1 Thousand   │
│ 2^20      │ 1,048,576    │ ~1 Million    │
│ 2^30      │ 1,073,741,824│ ~1 Billion    │
│ 2^40      │              │ ~1 Trillion   │
├───────────┼──────────────┼───────────────┤
│ 1 KB      │ 2^10 bytes   │ 1,000 bytes   │
│ 1 MB      │ 2^20 bytes   │ 1,000 KB      │
│ 1 GB      │ 2^30 bytes   │ 1,000 MB      │
│ 1 TB      │ 2^40 bytes   │ 1,000 GB      │
│ 1 PB      │ 2^50 bytes   │ 1,000 TB      │
└───────────┴──────────────┴───────────────┘
```

### Latency Numbers Every Developer Should Know

```
┌───────────────────────────────────────────┬──────────────┬──────────┐
│ Operation                                  │ Time         │ Analogy  │
├───────────────────────────────────────────┼──────────────┼──────────┤
│ L1 cache reference                         │ 0.5 ns       │ Blink    │
│ L2 cache reference                         │ 7 ns         │          │
│ Main memory reference (RAM)                │ 100 ns       │          │
│ SSD random read                            │ 16 μs        │          │
│ Read 1 MB sequentially from memory         │ 250 μs       │          │
│ Read 1 MB sequentially from SSD            │ 1 ms         │          │
│ Disk seek (HDD)                            │ 10 ms        │          │
│ Read 1 MB sequentially from HDD            │ 20 ms        │          │
│ Send packet CA→Netherlands→CA              │ 150 ms       │          │
├───────────────────────────────────────────┼──────────────┼──────────┤
│ KEY INSIGHT: Memory is 100x faster than    │              │          │
│ SSD, SSD is 100x faster than network       │              │          │
└───────────────────────────────────────────┴──────────────┴──────────┘
```

### Time Conversions for Quick Math

```
┌──────────────────────────────────────────────────────┐
│              SECONDS IN A DAY                         │
│                                                       │
│  1 day   = 86,400 seconds  ≈ ~100K seconds           │
│  1 month = 2.6 million seconds ≈ ~2.5M seconds       │
│  1 year  = 31.5 million seconds ≈ ~30M seconds       │
│                                                       │
│  QUICK QPS CALCULATION:                               │
│  DAU × avg_requests_per_user / 86,400 = avg QPS      │
│  Peak QPS ≈ 2x to 5x × avg QPS                       │
│                                                       │
│  EXAMPLE: Twitter-like system                         │
│  300M DAU × 5 requests/user/day = 1.5B requests/day  │
│  Avg QPS = 1.5B / 86,400 ≈ 17,361 QPS               │
│  Peak QPS ≈ 17,361 × 3 ≈ 52,000 QPS                 │
└──────────────────────────────────────────────────────┘
```

### Storage Estimation Example

```
EXAMPLE: Design a chat system (like WhatsApp)

Given:
  - 500M DAU
  - Each user sends 40 messages/day
  - Average message = 100 bytes
  - Store for 5 years

Calculation:
  Messages/day   = 500M × 40 = 20 billion messages/day
  Storage/day    = 20B × 100 bytes = 2 TB/day
  Storage/year   = 2 TB × 365 = 730 TB/year
  Storage/5 years = 730 TB × 5 = 3.65 PB

  With replication (3x) = 3.65 PB × 3 ≈ 11 PB

  ⚡ This tells us: We NEED a distributed storage system.
     A single server cannot hold 11 PB.
```

---

## 1.4 Availability & Reliability

### The "Nines" of Availability

```
┌──────────────┬──────────────────┬─────────────────────────┐
│ Availability │ Downtime/Year    │ Used By                 │
├──────────────┼──────────────────┼─────────────────────────┤
│ 99%          │ 3.65 days        │ Internal tools          │
│ 99.9%        │ 8.77 hours       │ Business SaaS           │
│ 99.95%       │ 4.38 hours       │ E-commerce              │
│ 99.99%       │ 52.6 minutes     │ Banking, healthcare     │
│ 99.999%      │ 5.26 minutes     │ AWS, Google, telecom    │
│ 99.9999%     │ 31.5 seconds     │ Military, avionics      │
└──────────────┴──────────────────┴─────────────────────────┘

  Formula: Availability = Uptime / (Uptime + Downtime)
  
  MTBF = Mean Time Between Failures
  MTTR = Mean Time To Recovery
  Availability = MTBF / (MTBF + MTTR)
```

### Availability with Redundancy

```
  SERIAL COMPONENTS (both must work):
  ┌────┐     ┌────┐
  │ A  │────▶│ B  │     Availability = A × B
  └────┘     └────┘     = 0.999 × 0.999 = 0.998 (99.8%)

  PARALLEL COMPONENTS (either works):
  ┌────┐
  │ A  │──┐
  └────┘  │
          ├──▶ OK     Availability = 1 - (1-A)(1-B)
  ┌────┐  │           = 1 - (0.001)(0.001) = 0.999999
  │ B  │──┘
  └────┘              Two 99.9% servers in parallel = 99.9999%!

  KEY INSIGHT: Redundancy dramatically improves availability.
  This is WHY we run multiple replicas of every service.
```

---

## 1.5 Latency vs Throughput

```
┌─────────────────────────────────────────────────────────────────┐
│                                                                  │
│  LATENCY = How long a single request takes (milliseconds)        │
│  THROUGHPUT = How many requests per second the system handles    │
│                                                                  │
│  ANALOGY: A highway                                              │
│  - Latency = How long it takes ONE car to drive from A to B     │
│  - Throughput = How many cars pass a point per hour               │
│                                                                  │
│  A 6-lane highway has HIGH throughput but same latency           │
│  as a 1-lane road (same speed limit)                             │
│                                                                  │
│  You can have HIGH throughput with HIGH latency                  │
│  (batch processing: process 1M records in 1 hour)               │
│                                                                  │
│  You can have LOW latency with LOW throughput                    │
│  (single-threaded game server: 1ms response, 1000 QPS max)      │
│                                                                  │
└─────────────────────────────────────────────────────────────────┘
```

### Percentile Latencies (P50, P95, P99)

```
  P50 (median)  = 50% of requests are faster than this
  P95           = 95% of requests are faster than this
  P99           = 99% of requests are faster than this

  EXAMPLE:
  ┌──────────────────────────────────────────────────────────┐
  │                                                           │
  │  Response Time Distribution                               │
  │                                                           │
  │  ████████████████████████░░░░░░  P50 = 50ms              │
  │  ████████████████████████████░░  P95 = 200ms             │
  │  █████████████████████████████░  P99 = 1200ms            │
  │                                                           │
  │  ← faster                            slower →            │
  │                                                           │
  └──────────────────────────────────────────────────────────┘

  WHY P99 MATTERS:
  If you have 100 requests, 1 will be slower than P99.
  For Amazon: 1% of millions of requests = thousands of users
  having a bad experience. That's why Amazon targets P99.9!

  TAIL LATENCY AMPLIFICATION:
  If a single page makes 10 parallel backend calls:
  P(all fast) = (0.99)^10 = 0.904 → 10% chance of being slow!
  At 100 calls: (0.99)^100 = 0.366 → 63% chance of being slow!
```

---

## 1.6 CAP Theorem — The Most Important Concept

```
┌─────────────────────────────────────────────────────────────────────┐
│                     CAP THEOREM                                      │
│                                                                      │
│  In a distributed system, during a NETWORK PARTITION,                │
│  you can guarantee only TWO of three properties:                     │
│                                                                      │
│                    Consistency (C)                                    │
│                        ╱╲                                            │
│                       ╱  ╲                                           │
│                      ╱    ╲                                          │
│                     ╱  ??  ╲                                         │
│                    ╱        ╲                                        │
│     Availability (A) ──────── Partition Tolerance (P)                │
│                                                                      │
│  C = Every read gets the MOST RECENT write (or an error)            │
│  A = Every request gets a response (no errors, no timeouts)         │
│  P = System works despite network failures between nodes            │
│                                                                      │
│  CRITICAL INSIGHT:                                                   │
│  P is NOT optional in distributed systems (networks WILL fail).      │
│  So the REAL choice is: CP or AP?                                   │
│                                                                      │
│  CP = Consistency + Partition Tolerance                              │
│       → Sacrifice availability during partition                      │
│       → Examples: ZooKeeper, HBase, MongoDB (default)               │
│       → Use for: Banking, inventory, leader election                 │
│                                                                      │
│  AP = Availability + Partition Tolerance                             │
│       → Sacrifice consistency during partition                       │
│       → Examples: Cassandra, DynamoDB, CouchDB                      │
│       → Use for: Social media feeds, shopping carts, DNS            │
│                                                                      │
└─────────────────────────────────────────────────────────────────────┘
```

### CAP Decision Tree

```
  Is your data financial / involves money / inventory?
  ├── YES → CP (You CANNOT show stale data)
  │         Examples: Bank balance, stock trading, seat booking
  └── NO ──→ Can users tolerate seeing slightly stale data?
              ├── YES → AP (Eventual consistency is fine)
              │         Examples: Social feed, user profile, likes count
              └── NO ──→ CP with high availability target
                          Examples: User authentication, permissions
```

### CAP in Practice — Real-World Examples

```
┌────────────────────┬─────┬──────────────────────────────────────────┐
│ System             │ Type│ Why?                                      │
├────────────────────┼─────┼──────────────────────────────────────────┤
│ PostgreSQL (single)│ CA  │ No partitions (single node)              │
│ MongoDB (replica)  │ CP  │ During partition, rejects writes         │
│ Cassandra          │ AP  │ Always writable, eventual consistency    │
│ DynamoDB           │ AP  │ "Always on" — high availability          │
│ Redis Cluster      │ AP  │ Async replication, may lose writes       │
│ ZooKeeper          │ CP  │ Quorum reads/writes, may block           │
│ Google Spanner     │ CP  │ TrueTime — external consistency          │
│ CockroachDB        │ CP  │ Serializable, may increase latency       │
└────────────────────┴─────┴──────────────────────────────────────────┘
```

### PACELC Theorem — Extension of CAP

```
  CAP only talks about PARTITION scenarios.
  PACELC extends this to NORMAL operation:

  if (Partition) → choose A or C
  else (Normal)  → choose L (Latency) or C (Consistency)

  ┌──────────────┬──────────────┬──────────────────────┐
  │ System       │ P → A or C  │ E → L or C           │
  ├──────────────┼──────────────┼──────────────────────┤
  │ DynamoDB     │ PA           │ EL (low latency)     │
  │ Cassandra    │ PA           │ EL (tunable)         │
  │ MongoDB      │ PC           │ EC (consistent)      │
  │ Spanner      │ PC           │ EC (TrueTime)        │
  │ CockroachDB  │ PC           │ EL (optimized)       │
  └──────────────┴──────────────┴──────────────────────┘

  This gives you a more nuanced view for interview discussions!
```

---

## 1.7 Consistency Models

```
┌─────────────────────────────────────────────────────────────────────┐
│                  CONSISTENCY SPECTRUM                                 │
│                                                                      │
│  STRONG ◄──────────────────────────────────────────────► WEAK       │
│                                                                      │
│  ┌──────────┐ ┌──────────────┐ ┌──────────┐ ┌───────────────────┐  │
│  │Linearize │ │Sequential    │ │ Causal   │ │ Eventual          │  │
│  │-able     │ │Consistency   │ │Consistency│ │ Consistency       │  │
│  ├──────────┤ ├──────────────┤ ├──────────┤ ├───────────────────┤  │
│  │All nodes │ │Ops appear in │ │Causally  │ │If no new writes,  │  │
│  │see same  │ │SOME total    │ │related   │ │eventually all     │  │
│  │data at   │ │order         │ │ops in    │ │reads return the   │  │
│  │same time │ │              │ │order     │ │last written value │  │
│  ├──────────┤ ├──────────────┤ ├──────────┤ ├───────────────────┤  │
│  │Spanner   │ │ZooKeeper     │ │DynamoDB  │ │Cassandra, DNS     │  │
│  │CockroachDB│ │              │ │          │ │S3, DNS            │  │
│  ├──────────┤ ├──────────────┤ ├──────────┤ ├───────────────────┤  │
│  │Slowest   │ │Moderate      │ │Fast      │ │Fastest            │  │
│  └──────────┘ └──────────────┘ └──────────┘ └───────────────────┘  │
└─────────────────────────────────────────────────────────────────────┘
```

### Eventual Consistency — Timeline Example

```
  Client A writes: x = 42
  
  Time ──────────────────────────────────────────────────▶

  Node 1: [x=42] ────────────────────────────────────────
  Node 2: [x=0 ] ───── [x=0] ───── [x=42] ──────────────  ← replication lag
  Node 3: [x=0 ] ───── [x=0] ─────── [x=0] ── [x=42] ──  ← even more lag

  Client B reads from Node 2 at time T:
    If T is early → gets x=0 (STALE! But allowed in eventual consistency)
    If T is later → gets x=42 (caught up)

  WHEN THIS IS OK: Social media likes count, view count, recommendations
  WHEN THIS IS NOT OK: Bank balance, inventory count, authentication
```

---

## 1.8 Load Balancing Deep Dive

### Where Load Balancers Sit

```
                        INTERNET
                           │
                    ┌──────┴──────┐
                    │   DNS LB    │  ← Geographic routing
                    └──────┬──────┘
                           │
                    ┌──────┴──────┐
                    │   L7 LB     │  ← NGINX, HAProxy, ALB
                    │  (HTTP)     │     Can inspect URL, headers
                    └──────┬──────┘
                           │
              ┌────────────┼────────────┐
              │            │            │
         ┌────┴───┐   ┌───┴────┐  ┌───┴────┐
         │ App    │   │ App    │  │ App    │
         │Server 1│   │Server 2│  │Server 3│
         └────┬───┘   └───┬────┘  └───┬────┘
              │            │            │
              └────────────┼────────────┘
                           │
                    ┌──────┴──────┐
                    │   L4 LB     │  ← TCP-level, for DB connections
                    │  (TCP)      │
                    └──────┬──────┘
                           │
              ┌────────────┼────────────┐
              │            │            │
         ┌────┴───┐   ┌───┴────┐  ┌───┴────┐
         │  DB    │   │  DB    │  │  DB    │
         │ Node 1 │   │ Node 2 │  │ Node 3 │
         └────────┘   └────────┘  └────────┘
```

### L4 vs L7 Load Balancing

```
┌────────────────────┬────────────────────┬────────────────────────────┐
│                    │ L4 (Transport)     │ L7 (Application)           │
├────────────────────┼────────────────────┼────────────────────────────┤
│ Operates on        │ TCP/UDP packets    │ HTTP/HTTPS requests        │
│ Can inspect        │ IP, port           │ URL, headers, cookies,     │
│                    │                    │ request body               │
│ Speed              │ Very fast          │ Slower (more processing)   │
│ Smart routing      │ No (port-based)    │ Yes (path-based, A/B test) │
│ SSL termination    │ No                 │ Yes                        │
│ WebSocket support  │ Pass-through       │ Full support               │
│ Examples           │ AWS NLB, LVS       │ NGINX, HAProxy, AWS ALB    │
│ Use case           │ DB connections,    │ Web apps, APIs,            │
│                    │ raw TCP services   │ microservices              │
└────────────────────┴────────────────────┴────────────────────────────┘
```

### Load Balancing Algorithms

```
┌──────────────────────┬───────────────────────────────────────────────┐
│ Algorithm            │ How it works                                  │
├──────────────────────┼───────────────────────────────────────────────┤
│ Round Robin          │ 1→2→3→1→2→3... Simple rotation               │
│                      │ ✅ Simple  ❌ Ignores server load             │
├──────────────────────┼───────────────────────────────────────────────┤
│ Weighted Round Robin │ Server with weight 3 gets 3x requests         │
│                      │ ✅ Handles different capacities               │
├──────────────────────┼───────────────────────────────────────────────┤
│ Least Connections    │ Routes to server with fewest active conns     │
│                      │ ✅ Adapts to load  ❌ Needs state tracking    │
├──────────────────────┼───────────────────────────────────────────────┤
│ Least Response Time  │ Routes to fastest responding server           │
│                      │ ✅ Best UX  ❌ Complex implementation         │
├──────────────────────┼───────────────────────────────────────────────┤
│ IP Hash              │ hash(client_IP) % N → consistent server      │
│                      │ ✅ Session stickiness  ❌ Uneven distribution │
├──────────────────────┼───────────────────────────────────────────────┤
│ Consistent Hashing   │ Hash ring — minimal redistribution on change │
│                      │ ✅ Great for caches  ❌ Complex to implement  │
│                      │ (See Chapter 8 for deep dive)                │
└──────────────────────┴───────────────────────────────────────────────┘
```

### High Availability Load Balancing (Active-Passive)

```
                      INTERNET
                         │
                ┌────────┴────────┐
                │   Virtual IP    │  ← Shared IP (VIP)
                │   (Floating)    │
                └───┬─────────┬───┘
                    │         │
              ┌─────┴───┐┌───┴─────┐
              │ Active   ││ Passive │
              │   LB     ││   LB   │
              │ (Master) ││(Standby)│
              └─────┬───┘└────┬────┘
                    │    Heartbeat
                    │    ◄──────►
                    │
           ┌───────┼───────┐
           │       │       │
        Server  Server  Server

  If Active LB fails:
  1. Heartbeat detects failure (< 3 seconds)
  2. Passive LB takes over the Virtual IP
  3. Clients don't notice (same IP)
  
  This is identical to C++ RAII: resource (VIP) ownership transfers!
```

---

## 1.9 DNS — The Internet's Phone Book

```
  WHAT HAPPENS WHEN YOU TYPE "www.google.com":

  ┌────────┐     ┌──────────────┐     ┌──────────────┐
  │Browser │────▶│ Local DNS    │────▶│ Root DNS     │
  │        │     │ Resolver     │     │ Server       │
  └────────┘     │ (ISP/8.8.8.8)│     │ (13 globally)│
                 └──────┬───────┘     └──────┬───────┘
                        │                     │
                        │    "Ask .com NS"    │
                        │◄────────────────────┘
                        │
                        │     ┌──────────────┐
                        │────▶│ .com TLD     │
                        │     │ Name Server  │
                        │     └──────┬───────┘
                        │            │
                        │ "Ask google.com NS"
                        │◄───────────┘
                        │
                        │     ┌──────────────┐
                        │────▶│ google.com   │
                        │     │ Authoritative│
                        │     │ Name Server  │
                        │     └──────┬───────┘
                        │            │
                        │  "IP: 142.250.80.46"
                        │◄───────────┘
                        │
                 ┌──────┴───────┐
                 │ Cache result │ (TTL: e.g., 300 seconds)
                 └──────────────┘

  DNS Record Types:
  A     → Maps domain to IPv4 address
  AAAA  → Maps domain to IPv6 address
  CNAME → Maps domain to another domain (alias)
  MX    → Mail server records
  NS    → Name server records
  SRV   → Service discovery (used in microservices)
```

### DNS-Based Load Balancing

```
  google.com has MULTIPLE A records:
  
  $ dig google.com
  google.com.  300  IN  A  142.250.80.46
  google.com.  300  IN  A  142.250.80.47
  google.com.  300  IN  A  142.250.80.48
  
  DNS returns records in different order → distributed traffic
  
  ✅ Simple, no extra infrastructure
  ❌ No health checking (DNS doesn't know if server is down)
  ❌ TTL means stale entries are cached
  ❌ No session stickiness
  
  USE: Geographic load balancing (Route 53, CloudFlare)
  DON'T USE: As your only load balancing strategy
```

---

## 1.10 Reverse Proxy

```
  FORWARD PROXY                        REVERSE PROXY
  (Client-side)                        (Server-side)

  ┌────────┐   ┌───────┐              ┌───────────┐   ┌────────┐
  │Client A│──▶│       │              │           │──▶│Server 1│
  └────────┘   │Forward│──▶ Internet  │  Reverse  │   └────────┘
  ┌────────┐──▶│Proxy  │              │   Proxy   │──▶┌────────┐
  │Client B│   │       │              │  (NGINX)  │   │Server 2│
  └────────┘   └───────┘              │           │──▶└────────┐
                                      └───────────┘   │Server 3│
  Identity: Hides CLIENT               Identity:      └────────┘
  Use: VPN, content filter             Hides SERVERS
  Example: Corporate proxy             Use: LB, SSL, cache, security
                                       Example: NGINX, Cloudflare
```

### Why Use a Reverse Proxy?

```
  1. LOAD BALANCING     — Distribute across backend servers
  2. SSL TERMINATION    — Handle HTTPS, backends speak HTTP
  3. CACHING            — Cache static content
  4. COMPRESSION        — gzip responses
  5. SECURITY           — Hide backend topology, WAF
  6. RATE LIMITING      — Protect backends from abuse
  7. A/B TESTING        — Route % of traffic to new version
```

---

## 📝 Interview Tips for Chapter 1

```
┌─────────────────────────────────────────────────────────────────────┐
│  DO:                                                                 │
│  ✅ Always start by clarifying requirements                         │
│  ✅ Do back-of-envelope math EARLY (shows engineering maturity)     │
│  ✅ Discuss trade-offs: "If we choose X, we sacrifice Y"           │
│  ✅ Know CAP theorem and apply it to your design                    │
│  ✅ Mention availability targets (99.99% means ~52 min/year down)  │
│                                                                      │
│  DON'T:                                                              │
│  ❌ Jump straight into database schema or API design                │
│  ❌ Over-engineer (don't shard a DB for 1000 users)                │
│  ❌ Give one answer without alternatives                            │
│  ❌ Forget about failure scenarios                                  │
│  ❌ Use buzzwords without understanding them                        │
└─────────────────────────────────────────────────────────────────────┘
```

---

**Next Chapter**: [Chapter 2: Databases Deep Dive →](chapter_02_databases.md)
