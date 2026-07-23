# Chapter 1: System Design Fundamentals (Part 1)

> *"The key to system design is not finding the perfect solution — it's making the right trade-offs and communicating them clearly."*

---

## 🎯 What This Chapter Covers (Full Chapter across Parts 1-5)
- Part 1: Interview framework + Scalability deep dive
- Part 2: Back-of-envelope estimation with real case studies
- Part 3: Availability, reliability, SLAs, and failure math
- Part 4: CAP theorem, PACELC, consistency models
- Part 5: Load balancing, DNS, reverse proxies deep dive

---

## 1.1 The System Design Interview Framework

The #1 mistake candidates make: **jumping straight to drawing boxes**. Instead, use a structured approach.

### The 5-Step Framework (45-Minute Interview)

```
┌─────────────────────────────────────────────────────────────────────────┐
│              THE 5-STEP INTERVIEW FRAMEWORK                              │
│                                                                          │
│  STEP 1: REQUIREMENTS (5 min)                                           │
│  ├── Functional: What does the system DO?                               │
│  │   → "Should users be able to X? Do we need Y?"                      │
│  ├── Non-functional: Scale? Latency? Availability? Consistency?         │
│  │   → "How many users? What's acceptable latency?"                    │
│  └── Constraints: Users? QPS? Data size? Geography?                     │
│      → "Is this US-only or global? Mobile + Web?"                      │
│                                                                          │
│  STEP 2: ESTIMATION (5 min)                                             │
│  ├── Daily Active Users (DAU)                                           │
│  ├── Queries Per Second (QPS) — avg and peak                           │
│  ├── Storage requirements (daily, yearly, 5-year)                      │
│  └── Bandwidth & network                                                │
│                                                                          │
│  STEP 3: HIGH-LEVEL DESIGN (10-15 min)                                  │
│  ├── Core components (clients, servers, DBs, caches)                    │
│  ├── API design (endpoints / RPC methods)                               │
│  ├── Data model (schema, entities, relationships)                      │
│  └── Data flow arrows — show how data moves through system             │
│                                                                          │
│  STEP 4: DEEP DIVE (10-15 min)                                          │
│  ├── Bottleneck identification — "Where will this break first?"        │
│  ├── Scaling strategies — horizontal, sharding, caching                │
│  ├── Trade-off discussions — "I chose X over Y because..."             │
│  └── Failure scenarios — "What happens when this component dies?"      │
│                                                                          │
│  STEP 5: WRAP-UP (5 min)                                                │
│  ├── Summarize your key design decisions                               │
│  ├── Identify operational concerns (monitoring, alerts, on-call)       │
│  └── Future improvements — "With more time, I'd add..."               │
└─────────────────────────────────────────────────────────────────────────┘
```

### What Interviewers Actually Evaluate

This is what the scoring rubric looks like at FAANG companies:

```
┌────────────────────────────────────────────────────────────────────┐
│              INTERVIEW SCORING RUBRIC (Internal)                    │
├──────────────────────┬─────────────────────────────────────────────┤
│ Criteria              │ What They Look For                          │
├──────────────────────┼─────────────────────────────────────────────┤
│ Problem Exploration   │ Do you ask GOOD questions before designing? │
│ (15%)                │ "What's the read:write ratio?"              │
│                       │ "Do we need strong consistency?"            │
├──────────────────────┼─────────────────────────────────────────────┤
│ High-Level Design     │ Logical component layout, clean data flow  │
│ (25%)                │ Appropriate technology choices              │
│                       │ Clear API contracts between components     │
├──────────────────────┼─────────────────────────────────────────────┤
│ Technical Depth       │ Know WHY, not just WHAT                    │
│ (30%)                │ Implementation details of key components   │
│                       │ Algorithm choices with complexity analysis │
├──────────────────────┼─────────────────────────────────────────────┤
│ Trade-off Analysis    │ Justify EVERY decision with alternatives   │
│ (20%)                │ "I chose X because... but Y would work if" │
│                       │ Acknowledge weaknesses in your design      │
├──────────────────────┼─────────────────────────────────────────────┤
│ Communication         │ Drive the conversation proactively         │
│ (10%)                │ Think out loud, structured thought process │
│                       │ Time management across 45 minutes          │
└──────────────────────┴─────────────────────────────────────────────┘
```

### 🔴 Red Flags vs 🟢 Green Flags

```
🔴 RED FLAGS (instant negative signal):
  ✗ Jumping to database schema without asking requirements
  ✗ Giving one solution without discussing alternatives
  ✗ "I'd use MongoDB because I've used it before"
  ✗ Ignoring failure scenarios entirely
  ✗ Over-engineering for 1000 users (sharding a 10MB database)
  ✗ Under-engineering for 100M users (single server for Twitter)

🟢 GREEN FLAGS (what gets you hired):
  ✓ "Before I design, let me clarify the requirements..."
  ✓ "We could use X here, but Y is better because..."
  ✓ "At this scale, the bottleneck would be... so I'd add..."
  ✓ "The trade-off is between latency and consistency here"
  ✓ "In production, I'd add monitoring for..."
  ✓ "If the service goes down, we gracefully degrade by..."
```

### Real Example: How Requirements Change Everything

```
EXAMPLE: "Design a notification system"

WRONG WAY: Immediately draw boxes for Kafka + workers + push service

RIGHT WAY: Ask questions first!

Q: "Who sends notifications?"
A: "Multiple internal services — orders, chat, promotions"
   → Need: Event-driven architecture, Kafka as message bus

Q: "What channels?"
A: "Push (iOS/Android), Email, SMS, In-app"
   → Need: Channel-specific workers, user preference store

Q: "What's the scale?"
A: "50M users, 500M notifications/day"
   → QPS: 500M / 86400 ≈ 5,800/sec avg, ~15K peak
   → Need: Horizontal scaling, async processing

Q: "Latency requirements?"
A: "Push within 1 second, email within 5 minutes is fine"
   → Need: Priority queue (push = high, email = low)

Q: "Can we send duplicates?"
A: "Absolutely not — charging notification costs money"
   → Need: Idempotency keys, deduplication layer

See how FIVE questions completely shaped the architecture?
```

---

## 1.2 Scalability — The Complete Picture

### Vertical vs Horizontal Scaling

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

    ✅ Simple — no code changes         ✅ No single point of failure
    ✅ No distributed complexity        ✅ Theoretically unlimited scale
    ❌ Hardware ceiling (~96 cores,     ✅ Cost-effective (commodity HW)
       ~24TB RAM for AWS u-24tb1)      ❌ Distributed state complexity
    ❌ Single point of failure          ❌ Data consistency challenges
    ❌ Expensive at high end            ❌ Network overhead between nodes
```

### The Scaling Decision Tree (Production Reality)

```
┌─────────────────────────────────────────────────────────────────────────┐
│                    SCALING DECISION TREE                                  │
│                                                                          │
│  Is your traffic < 1K QPS?                                              │
│  ├── YES → Single server is fine. Focus on code quality.               │
│  └── NO ──→ Is it < 10K QPS?                                           │
│              ├── YES → Vertical scaling + read replicas + cache         │
│              │         (This handles most startups!)                    │
│              └── NO ──→ Is it < 100K QPS?                              │
│                          ├── YES → Horizontal app servers + cache      │
│                          │         + read replicas + CDN               │
│                          └── NO ──→ Is it < 1M QPS?                    │
│                                      ├── YES → All above + sharding   │
│                                      │         + microservices         │
│                                      └── NO ──→ You're building       │
│                                                  Google/Facebook.      │
│                                                  Multi-region + custom │
│                                                  infrastructure.       │
│                                                                          │
│  ⚡ GOLDEN RULE: Scale INCREMENTALLY. Don't shard for 1000 users.     │
│     Instagram ran on a SINGLE Django server for months after launch.   │
└─────────────────────────────────────────────────────────────────────────┘
```

### Real-World Scaling Stories

```
┌─────────────────────────────────────────────────────────────────────────┐
│                    HOW COMPANIES ACTUALLY SCALED                          │
│                                                                          │
│  INSTAGRAM (2010-2012):                                                 │
│  ├── Started: 1 Django app server + 1 PostgreSQL                       │
│  ├── 1M users: Added Redis cache + CDN for images                      │
│  ├── 10M users: Multiple app servers + read replicas                   │
│  ├── 30M users: Sharded PostgreSQL by user_id                          │
│  └── Acquired by Facebook with 13 engineers for $1B                    │
│      KEY LESSON: They scaled ONLY when they hit limits.                │
│                                                                          │
│  TWITTER (2006-2013):                                                   │
│  ├── Started: Ruby on Rails monolith + MySQL                           │
│  ├── Problem: "Fail Whale" — couldn't handle tweet spikes              │
│  ├── Solution 1: Moved to JVM (Scala/Java) for performance            │
│  ├── Solution 2: Broke into microservices (timeline, tweet, user)      │
│  ├── Solution 3: Fan-out on write for regular users                    │
│  ├── Solution 4: Fan-out on read for celebrities (>10K followers)      │
│  └── KEY LESSON: The write fanout problem required a HYBRID approach.  │
│                                                                          │
│  UBER (2014-2017):                                                      │
│  ├── Started: Python monolith + PostgreSQL                             │
│  ├── Problem: Real-time matching needs sub-second latency              │
│  ├── Solution 1: Moved dispatch to Go (10x faster)                     │
│  ├── Solution 2: Custom geospatial index (not PostGIS)                 │
│  ├── Solution 3: Ring-based architecture by city                       │
│  └── KEY LESSON: Some components need custom solutions at scale.       │
└─────────────────────────────────────────────────────────────────────────┘
```

### Scaling Dimensions Most People Forget

```
  SCALING IS NOT JUST "ADD MORE SERVERS":

  1. COMPUTE SCALING     → More app servers behind load balancer
  2. STORAGE SCALING     → Sharding, partitioning, tiered storage
  3. NETWORK SCALING     → CDN, edge computing, connection pooling
  4. TEAM SCALING        → Microservices allow independent team velocity
  5. OPERATIONAL SCALING → Automation, CI/CD, infrastructure as code
  6. DATA SCALING        → Read replicas, CQRS, data warehousing

  INTERVIEW TIP: When asked "how would you scale this?", don't just
  say "add more servers." Address at least 3 of these dimensions.
```

---

## 1.3 Stateless vs Stateful Services

This concept is FUNDAMENTAL to horizontal scaling:

```
  STATEFUL SERVICE:
  ┌─────────────────────────────┐
  │  Server holds user session  │
  │  in local memory            │
  │                             │
  │  User A → Server 1 ✅      │
  │  User A → Server 2 ❌      │  ← User's session is on Server 1!
  │                             │
  │  PROBLEMS:                  │
  │  - Sticky sessions needed   │
  │  - Can't freely scale       │
  │  - Server death = data loss │
  └─────────────────────────────┘

  STATELESS SERVICE:
  ┌─────────────────────────────┐
  │  Server holds NO user state │
  │  All state in external      │
  │  store (Redis, DB)          │
  │                             │
  │  User A → Server 1 ✅      │
  │  User A → Server 2 ✅      │  ← Any server can handle any request
  │  User A → Server 3 ✅      │
  │                             │
  │  BENEFITS:                  │
  │  - Free horizontal scaling  │
  │  - Any server can die       │
  │  - Load balancer is simple  │
  └─────────────────────────────┘

  HOW TO MAKE SERVICES STATELESS:
  ┌──────────────────────────────────────────────────────────────────┐
  │  Move TO external store:        │  Keep IN the service:         │
  │  ├── User sessions → Redis      │  ├── App configuration       │
  │  ├── Shopping carts → Redis/DB   │  ├── Static assets           │
  │  ├── Upload progress → Redis     │  ├── Code/business logic     │
  │  ├── Auth tokens → JWT (client)  │  └── Health check endpoints  │
  │  └── File uploads → S3/MinIO    │                               │
  └──────────────────────────────────────────────────────────────────┘

  REAL-WORLD PATTERN — JWT vs Server-Side Sessions:

  SERVER-SIDE SESSIONS (Stateful):
  Client → Cookie: session_id=abc123
  Server → Redis: GET session:abc123 → {user_id: 42, role: "admin"}
  ✅ Can revoke instantly (delete from Redis)
  ❌ Extra Redis call on every request
  ❌ Session store is a dependency

  JWT TOKENS (Stateless):
  Client → Header: Authorization: Bearer eyJhbGci...
  Server → Decode JWT → {user_id: 42, role: "admin", exp: 1609459200}
  ✅ No external store needed — token IS the session
  ✅ Zero latency for auth check
  ❌ Can't revoke until expiry (use short TTL + refresh tokens)
  ❌ Token size grows with claims

  INTERVIEW ANSWER: "I'd use JWT with short expiry (15 min) + 
  refresh tokens stored in Redis. This gives us stateless auth for 
  99% of requests, with the ability to revoke via refresh token."
```

---

*Continue to [Part 2: Back-of-Envelope Estimation →](chapter_01_fundamentals_part2.md)*
