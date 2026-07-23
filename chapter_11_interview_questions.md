# Chapter 11: System Design Interview Questions & Answers

> *"The interview isn't about getting the perfect answer. It's about showing how you think."*

---

## 📋 Format
Each question includes:
- **The Question** as an interviewer would ask it
- **Key Points** to hit in your answer
- **Detailed Answer** with diagrams where applicable
- **🚩 Red Flags** (what NOT to say)
- **🏆 What Makes an Excellent Answer**

---

## SECTION A: Fundamentals (10 Questions)

### Q1: How would you scale a system that's getting 10x more traffic?

**Key Points**: Don't jump to microservices. Follow a progression.

```
  SCALING PROGRESSION (follow this order!):

  Step 1: Optimize code & queries
    - Add database indexes
    - Fix N+1 queries
    - Profile and optimize hot paths
  
  Step 2: Add caching
    - Redis for frequent reads
    - CDN for static assets
    - HTTP cache headers
  
  Step 3: Vertical scaling
    - Bigger machine (more CPU/RAM)
    - Simple, no code changes
  
  Step 4: Read replicas
    - Route reads to replicas
    - Leader handles writes only
  
  Step 5: Horizontal scaling
    - Load balancer + multiple app servers
    - Stateless services
  
  Step 6: Database sharding
    - Only when single DB can't handle write volume
    - Choose partition key carefully
  
  Step 7: Microservices
    - Only when team/codebase needs to scale independently
    - Not a scaling solution — an organizational solution
```

🚩 **Red Flag**: "I'd immediately shard the database" — premature optimization.
🏆 **Excellent**: Shows the progression, explains trade-offs at each step.

---

### Q2: Explain the CAP theorem. Which would you choose and why?

**Answer:**
```
  CAP: During a network partition, you must choose:
  Consistency (all reads see latest write) OR
  Availability (every request gets a response)

  MY ANSWER:
  "It depends on the use case."

  For a BANKING system: CP
  "I'd choose consistency. A user must NEVER see a wrong balance.
   If a partition occurs, it's better to return an error than
   show stale data that leads to overdraft."

  For a SOCIAL MEDIA feed: AP
  "I'd choose availability. A user seeing a slightly out-of-date
   feed is acceptable. What's NOT acceptable is the app being down.
   We can use eventual consistency — the feed catches up in seconds."

  KEY INSIGHT: "In practice, partitions are rare. Most of the time,
  the real trade-off is latency vs consistency (PACELC theorem)."
```

🚩 **Red Flag**: "I'd choose all three" — impossible during partition.
🏆 **Excellent**: Gives different answers for different use cases, mentions PACELC.

---

### Q3: What's the difference between latency and throughput?

```
  Latency: Time for a single request (e.g., 50ms)
  Throughput: Requests per second the system can handle (e.g., 10,000 QPS)

  KEY INSIGHT: They're related but INDEPENDENT.
  - Batch processing: HIGH latency (hours), HIGH throughput (millions/hr)
  - Interactive API: LOW latency (10ms), variable throughput

  FOLLOW-UP: "What are percentile latencies?"
  P50 = median (50% of requests faster)
  P99 = 99th percentile (worst 1%)
  
  "Amazon found that every 100ms of latency costs 1% in revenue.
   That's why they optimize for P99, not just P50."
```

---

### Q4: How do you ensure high availability?

```
  ELIMINATE EVERY SINGLE POINT OF FAILURE:

  ┌──────────────────────────────────────────────────────────┐
  │  Component      │ Strategy                               │
  ├──────────────────┼──────────────────────────────────────┤
  │  App servers    │ Multiple instances + load balancer     │
  │  Load balancer  │ Active-passive pair (floating VIP)     │
  │  Database       │ Leader-follower replication, auto-fail │
  │  Cache          │ Redis Sentinel or Redis Cluster        │
  │  DNS            │ Multiple NS records, health checks     │
  │  Data center    │ Multi-region deployment                │
  │  Code deploys   │ Rolling updates, canary releases       │
  │  Monitoring     │ Alerting on symptoms, not just causes  │
  └──────────────────┴──────────────────────────────────────┘

  "For 99.99% availability (52 min/year downtime), I'd use:
   - Multi-AZ deployment in AWS
   - Auto-scaling groups for app servers
   - RDS Multi-AZ for database failover
   - Route 53 health checks for DNS failover
   - Circuit breakers between services"
```

---

### Q5: What happens when you type google.com in your browser?

```
  This classic question tests breadth of knowledge:

  1. DNS Resolution: Browser cache → OS cache → Router → ISP DNS
     → Root DNS → .com TLD → google.com authoritative NS → IP

  2. TCP Connection: 3-way handshake (SYN → SYN-ACK → ACK)

  3. TLS Handshake: Client Hello → Server Hello + Certificate
     → Key Exchange → Encrypted connection established

  4. HTTP Request: GET / HTTP/2 with headers (cookies, user-agent)

  5. Load Balancer: Routes to nearest healthy server (Anycast IP)

  6. Server Processing: Parse request → route → execute handler
     → query database/cache → render response

  7. Response: HTTP 200 + HTML content + headers (Cache-Control)

  8. Browser Rendering: Parse HTML → Build DOM → Parse CSS → CSSOM
     → Render tree → Layout → Paint → Composite
     → Fetch additional resources (JS, images, fonts)
```

---

## SECTION B: Databases (8 Questions)

### Q6: When would you use SQL vs NoSQL?

```
  SQL WHEN:
  ✅ Data has strong relationships (JOINs needed)
  ✅ ACID transactions required (financial data)
  ✅ Complex queries and reporting
  ✅ Schema is well-defined and stable
  ✅ Data integrity is critical

  NoSQL WHEN:
  ✅ Schema changes frequently
  ✅ Massive write throughput needed
  ✅ Horizontal scaling required from day one
  ✅ Data is naturally hierarchical (JSON documents)
  ✅ Simple key-value access patterns

  REAL ANSWER: "Most systems use BOTH.
   PostgreSQL for users, orders, payments (transactional data)
   Redis for sessions, cache, leaderboards (fast access)
   Elasticsearch for search (full-text)
   Cassandra for logs, metrics (write-heavy)"
```

### Q7: How does database sharding work? What are the challenges?

```
  Sharding = splitting data across multiple databases

  Hash-based: shard = hash(user_id) % num_shards
    ✅ Even distribution
    ❌ Adding shards requires rehashing (use consistent hashing!)

  CHALLENGES:
  1. Cross-shard JOINs: Expensive or impossible
  2. Resharding: Adding shards = data migration
  3. Hotspots: One shard gets more traffic
  4. Distributed transactions: No simple ACID
  5. Increased operational complexity

  "I'd avoid sharding until absolutely necessary.
   Read replicas + caching handle most scaling needs."
```

### Q8: Explain database indexing. When would you NOT use an index?

```
  Index = separate data structure for fast lookups
  B+Tree index: O(log N) lookup, great for range queries
  Hash index: O(1) exact lookups, no range support

  DON'T index when:
  - Table is very small (full scan is fast enough)
  - Column has low cardinality (boolean: only 2 values)
  - Write-heavy table (indexes slow down writes)
  - Column rarely appears in WHERE/JOIN clauses

  "For our users table, I'd create:
   PRIMARY KEY on id (auto-indexed)
   INDEX on email (for login lookups)
   INDEX on (created_at, status) for admin dashboard queries
   I would NOT index the bio column — it's rarely queried."
```

---

## SECTION C: Caching (6 Questions)

### Q9: How would you design a caching strategy for a high-traffic website?

```
  LAYERED APPROACH:
  
  1. Browser: Cache-Control headers for static assets (CSS, JS, images)
     Cache-Control: public, max-age=31536000 (1 year for versioned files)

  2. CDN: Cloudflare/CloudFront for static + some dynamic content
     Edge cache: User-specific? Cache at CDN with Vary header

  3. API Gateway: Response cache for common queries (product listings)
     TTL: 60 seconds for catalog, 0 for user-specific data

  4. Application: Redis cache-aside
     Cache key: "product:{id}" → product JSON
     TTL: 5 minutes
     Invalidate on write

  CACHE INVALIDATION: "The hardest problem!"
  Option 1: TTL-based (simple, some staleness)
  Option 2: Event-driven (Kafka event on DB change → invalidate cache)
  Option 3: Write-through (update cache on every write)

  "I'd start with TTL-based (simple) and add event-driven
   for data where freshness is critical (inventory count)."
```

### Q10: What is cache stampede? How do you prevent it?

```
  SCENARIO: Popular cache key expires →
  Thousands of requests simultaneously hit the database →
  Database overwhelmed → Cascading failure

  PREVENTION:
  1. LOCKING: First request acquires lock, others wait for result
     if cache_miss:
       if acquire_lock(key):
         result = query_db()
         set_cache(key, result)
         release_lock(key)
       else:
         wait_for_cache(key)  # Another request is filling it

  2. JITTERED TTL: TTL = 300s + random(0, 60)
     Keys don't all expire at the same time

  3. EARLY REFRESH: Refresh cache when TTL < 20% remaining
     (probabilistic early expiration)

  4. REQUEST COALESCING (singleflight in Go):
     Multiple concurrent requests for same key →
     Only one actually hits DB, others get the same result
```

---

## SECTION D: Message Queues (5 Questions)

### Q11: When would you use Kafka vs RabbitMQ?

```
  KAFKA when:
  - Event streaming / event sourcing
  - Need to replay messages (audit log)
  - Very high throughput (millions/sec)
  - Multiple consumer groups read same data
  - Data pipeline (ETL, analytics)

  RABBITMQ when:
  - Task queue / job processing
  - Complex routing (topic, fanout, headers)
  - Request/reply pattern
  - Lower throughput, simpler operations
  - Message acknowledgment per-message

  "For our order system, I'd use BOTH:
   Kafka for the event stream (order.created, order.shipped)
   — analytics, data warehouse, and audit all consume this
   RabbitMQ for specific tasks (send email, generate invoice)
   — these are fire-and-forget background jobs"
```

### Q12: How do you ensure messages are processed exactly once?

```
  THIS IS EXTREMELY HARD in distributed systems!

  At-most-once: Fire and forget. May lose messages.
  At-least-once: Retry on failure. May duplicate.
  Exactly-once: Each message processed exactly once.

  PRACTICAL APPROACH (at-least-once + idempotency):
  1. Producer: Send message with unique ID
  2. Consumer: Process message
  3. Consumer: Record message ID as "processed"
  4. If retry: Check if ID already processed → skip
  
  "True exactly-once is a theoretical ideal. In practice,
   I implement at-least-once delivery with idempotent consumers.
   Each consumer maintains a processed_ids set (in Redis or DB)
   and skips duplicates."
```

---

## SECTION E: Docker & Kubernetes (8 Questions)

### Q13: What's the difference between a container and a VM?

```
  VM: Full OS on top of hypervisor (heavy, minutes to start)
  Container: Shares host kernel, isolated via namespaces (light, seconds)

  "Containers are like apartments in a building (shared foundation),
   VMs are like individual houses (each has its own foundation).
   Apartments are faster to build and use resources more efficiently."

  When to use VMs: Strong isolation needed, different OS required
  When to use containers: Microservices, CI/CD, development environments
```

### Q14: Explain how a Kubernetes Deployment works

```
  "A Deployment is a declarative way to manage a set of identical Pods.
   
   I declare: 'I want 3 replicas of my-api:v2.0 running'
   
   Kubernetes ensures:
   1. Creates a ReplicaSet that manages 3 Pods
   2. Each Pod runs on a suitable Node (decided by Scheduler)
   3. If a Pod crashes, ReplicaSet creates a new one
   4. If I update the image to v2.1, it does a rolling update:
      - Creates 1 new v2.1 Pod
      - Waits for it to be healthy (readiness probe)
      - Terminates 1 v2.0 Pod
      - Repeats until all Pods are v2.1
   5. If v2.1 is buggy:
      kubectl rollout undo deployment/my-api → instant rollback to v2.0"
```

### Q15: How does service discovery work in Kubernetes?

```
  "Every Service gets a stable DNS name within the cluster.
   
   If I create a Service called 'order-service' in namespace
   'production', any Pod can reach it at:
   
   order-service.production.svc.cluster.local
   
   Or just 'order-service' if in the same namespace.
   
   Behind the scenes:
   1. CoreDNS (cluster DNS) resolves service names to ClusterIP
   2. kube-proxy maintains iptables/IPVS rules on each node
   3. Traffic to ClusterIP is load-balanced across healthy Pods
   4. Health is determined by readiness probes
   
   For external service discovery (outside cluster):
   Use Ingress controller (NGINX) to route HTTP traffic by hostname/path"
```

### Q16: How would you debug a Pod stuck in CrashLoopBackOff?

```
  SYSTEMATIC APPROACH:

  1. kubectl get pods → See status, restart count
  2. kubectl describe pod <name> → Events section shows WHY
     - OOMKilled? → Increase memory limits
     - ImagePullBackOff? → Wrong image name/tag, registry auth
     - CrashLoopBackOff? → App is crashing on startup
  
  3. kubectl logs <name> → App logs (if it started at all)
     kubectl logs <name> --previous → Logs from LAST crash
  
  4. Common causes:
     - Missing environment variables (DB_URL not set)
     - Database not reachable (wrong service name or not deployed)
     - Port mismatch (container expects 8080, config says 3000)
     - Insufficient resources (OOMKilled)
     - Liveness probe too aggressive (kills before app starts)
       → Add startupProbe or increase initialDelaySeconds
```

---

## SECTION F: Microservices (7 Questions)

### Q17: How do you handle distributed transactions across microservices?

```
  "Two-phase commit (2PC) is the textbook answer, but it's
   impractical for microservices because:
   - It blocks all participants during the protocol
   - Coordinator is a single point of failure
   - Doesn't work well with heterogeneous databases

  Instead, I'd use the SAGA pattern:

  For an order that includes: reserve inventory, charge payment, ship.

  CHOREOGRAPHY (event-driven):
  order.created → inventory reserves → payment charges → shipping starts
  
  If payment fails:
  payment.failed → inventory compensates (unreserve)
  
  ORCHESTRATION (central coordinator):
  A Saga orchestrator calls each service in sequence,
  and if any step fails, calls compensating actions in reverse.

  'I prefer orchestration for complex flows (5+ steps)
   because the logic is centralized and easier to debug.
   For simple flows (2-3 steps), choreography is simpler.'"
```

### Q18: What is a circuit breaker pattern?

```
  "It's like an electrical circuit breaker — protects the system
   from cascading failures by stopping calls to a failing service.

  Three states:
  CLOSED: Normal. All requests pass through. Count failures.
  OPEN: Too many failures → immediately return error/fallback
        (don't even try to call the downstream service)
  HALF-OPEN: After timeout, try ONE request.
             If success → CLOSED. If fail → OPEN again.

  WHY IT MATTERS:
  Without it: Service A → calls Service B (which is down)
  → A's threads block on timeout (30s each)
  → A's thread pool exhausted → A becomes unresponsive
  → A's callers are affected → CASCADING FAILURE

  With it: After 5 failures, circuit OPENS
  → Returns cached/default response instantly
  → Service B has time to recover
  → When B recovers, circuit CLOSES automatically

  Implementation: Hystrix (Java), gobreaker (Go), resilience4j (Java)"
```

### Q19: How do you choose between REST and gRPC for microservices?

```
  "I use BOTH in most architectures:

  REST for:
  - Public-facing APIs (browser/mobile compatibility)
  - CRUD operations on resources
  - When human readability matters (debugging with curl)

  gRPC for:
  - Internal service-to-service communication
  - High-performance requirements (3-10x smaller payloads)
  - Streaming use cases (real-time data feeds)
  - Polyglot services (auto-generated clients in any language)

  TYPICAL ARCHITECTURE:
  Browser → REST → API Gateway → gRPC → Internal Services

  The API Gateway handles REST↔gRPC translation,
  authentication, rate limiting, and request routing."
```

---

## SECTION G: System Design (6 Questions)

### Q20: Design a URL shortener

*See Chapter 9, Design 1 for the full answer.*

**Key talking points:**
- Hash vs counter-based ID generation
- Base62 encoding
- Cache-aside with Redis
- 301 vs 302 redirect trade-off
- Analytics: Track clicks, referrers, geography

---

### Q21: Design a chat system like WhatsApp

**Key talking points:**
- WebSocket for persistent connections (not polling)
- Connection registry: which server holds which user's WebSocket
- Redis Pub/Sub for cross-server message routing
- Cassandra for message storage (partition by chat_id + timestamp)
- Push notifications for offline users (FCM/APNs)
- Message delivery status: sent ✓, delivered ✓✓, read ✓✓

---

### Q22: Design a rate limiter

**Key talking points:**
- Token bucket algorithm (simple, allows bursts)
- Redis-based distributed counter (INCR + EXPIRE)
- Rate limit by: user ID, API key, IP address
- HTTP headers: X-RateLimit-Remaining, Retry-After
- Sliding window counter for smoother limiting

---

### Q23: Design a news feed (Twitter)

**Key talking points:**
- Fan-out on write for regular users (< 10K followers)
- Fan-out on read for celebrities (> 10K followers)
- Hybrid approach combining both
- Redis sorted sets for feed cache (score = timestamp)
- Ranking: chronological vs algorithmic (ML model)

---

### Q24: Design a distributed key-value store

**Key talking points:**
- Consistent hashing with virtual nodes
- Quorum reads/writes (N=3, W=2, R=2)
- Vector clocks for conflict detection
- Anti-entropy with Merkle trees
- Gossip protocol for failure detection
- Hinted handoff for temporary node failures

---

### Q25: Design a notification system

**Key talking points:**
- Kafka for event ingestion (decouple from source services)
- User preferences (channels, quiet hours, frequency)
- Priority levels (urgent → push, normal → email batch)
- Deduplication with idempotency keys
- Dead letter queue for failed deliveries
- Rate limiting per user (don't spam!)

---

## SECTION H: Distributed Systems (5 Questions)

### Q26: Explain the Raft consensus algorithm

```
  "Raft ensures a cluster of nodes agrees on a sequence of commands,
   even if some nodes crash.

  Three key mechanisms:
  1. LEADER ELECTION: Nodes timeout, become candidates, request votes.
     Majority wins. Only one leader per term.

  2. LOG REPLICATION: Leader appends command to log, sends to followers.
     When majority ACK → committed. Safe even if minority crashes.

  3. SAFETY: A candidate can't win election unless its log is at least
     as up-to-date as the majority. Prevents data loss.

  Used by etcd (Kubernetes' brain), CockroachDB, HashiCorp tools."
```

### Q27: What are vector clocks and why are they needed?

```
  "Physical clocks are unreliable in distributed systems (clock skew).
   Vector clocks let us determine causal ordering of events.

  Each node maintains a vector [A_count, B_count, C_count]:
  - Increment your own counter on local events
  - Send your full vector with messages
  - On receive: take element-wise max, then increment

  Comparing two vectors tells us:
  [3,2,1] vs [3,1,2]:
  Neither dominates → CONCURRENT (conflict!)
  
  [3,2,1] vs [3,2,0]:
  First ≥ second in all positions → First happened AFTER

  DynamoDB uses this to detect conflicts in shopping carts."
```

### Q28: How does Google Spanner achieve global consistency?

```
  "TrueTime API: Returns a time interval [earliest, latest]
   powered by atomic clocks and GPS in every datacenter.

  Commit protocol:
  1. Assign timestamp s to transaction
  2. WAIT until TrueTime.now().earliest > s
     (this 'commit wait' is only ~1-7ms thanks to atomic clocks)
  3. Now we KNOW no future transaction can get an earlier timestamp

  This gives Spanner 'external consistency' — the strongest
  guarantee possible. It looks like a single-machine database
  to clients, but scales globally."
```

### Q29: What is the split-brain problem and how do you prevent it?

```
  "When a network partition splits a cluster, both halves might
   think THEY are the active cluster and accept writes.
   This causes data divergence — disaster!

  Prevention:
  1. QUORUM: Only the partition with majority can operate.
     5 nodes split 2|3: only the 3-node partition continues.
  
  2. FENCING TOKENS: Each leader gets an incrementing token.
     Storage rejects requests with old tokens.
  
  3. Witness/Tiebreaker: An odd-numbered arbiter in a third location.

  In practice: etcd/ZooKeeper use Raft with quorum.
  PostgreSQL HA uses watchdog + STONITH (forcibly power off old leader)."
```

### Q30: What are the trade-offs of strong vs eventual consistency?

```
  STRONG CONSISTENCY:
  ✅ Simple programming model (reads always return latest write)
  ❌ Higher latency (wait for replication quorum)
  ❌ Lower availability (reject requests during partitions)
  Use for: Banking, inventory, authentication

  EVENTUAL CONSISTENCY:
  ✅ Low latency (respond immediately, replicate in background)
  ✅ High availability (always respond, even with stale data)
  ❌ Complex programming model (handle stale reads, conflicts)
  Use for: Social media feeds, view counts, recommendations

  "In practice, I use BOTH in the same system:
   Strong consistency for the shopping cart and checkout
   Eventual consistency for product reviews and recommendations"
```

---

## 🎯 Interview Meta-Tips

```
┌─────────────────────────────────────────────────────────────────────┐
│  BEFORE THE INTERVIEW:                                              │
│  ✅ Practice 3-5 designs end-to-end (45 min each)                  │
│  ✅ Know back-of-envelope math cold                                │
│  ✅ Prepare for "how would you scale this?" follow-ups             │
│                                                                      │
│  DURING THE INTERVIEW:                                              │
│  ✅ Ask clarifying questions before designing (shows maturity)      │
│  ✅ State your assumptions explicitly                               │
│  ✅ Draw clear diagrams with labeled arrows                        │
│  ✅ Discuss trade-offs for EVERY decision                          │
│  ✅ Drive the conversation (don't wait for prompts)                │
│  ✅ Start simple, add complexity when needed                       │
│                                                                      │
│  PHRASES THAT IMPRESS:                                              │
│  "Given the requirements, I'd choose X over Y because..."          │
│  "The trade-off here is between A and B. For our use case..."      │
│  "At this scale, the bottleneck would be... so I'd add..."        │
│  "In production, I'd also add monitoring for..."                   │
│                                                                      │
│  PHRASES THAT HURT:                                                 │
│  "I'd use [technology] because I've used it before"               │
│  "This is the only way to do it"                                   │
│  "I don't think we need to worry about failure"                    │
│  "We can always add that later" (for fundamental requirements)     │
└─────────────────────────────────────────────────────────────────────┘
```

---

## 🎉 Congratulations!

You've completed the entire System Design curriculum. To solidify:

1. **Re-read** Chapters 1, 4, 7, 9 (most commonly tested)
2. **Practice** designing 2-3 systems on a whiteboard
3. **Time yourself** — 45 minutes per design
4. **Speak out loud** — communication is 50% of the score

Good luck with your interviews! 🚀
