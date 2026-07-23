# Chapter 9: Real-World System Designs

> *"The best way to learn system design is to design systems."*

Each design follows the interview framework:
1. Requirements → 2. Estimation → 3. API → 4. Data Model → 5. Architecture → 6. Deep Dive → 7. Trade-offs

---

## Design 1: URL Shortener (TinyURL)

### Requirements
```
  Functional:
  - Given a long URL, generate a short unique URL
  - Redirect short URL → original long URL
  - Optional: custom aliases, expiration, analytics

  Non-functional:
  - 100M URLs created per day
  - 10:1 read:write ratio → 1B redirects/day
  - Low latency redirects (< 50ms)
  - High availability (99.99%)
```

### Estimation
```
  Write QPS: 100M / 86400 ≈ 1,200 QPS
  Read QPS: 1,200 × 10 = 12,000 QPS
  Storage (5 years): 100M × 365 × 5 × 500 bytes ≈ 90 TB
  Short URL length: 62^7 = 3.5 trillion combinations (more than enough)
```

### Architecture
```
  ┌────────┐    ┌──────────────┐    ┌───────────────────┐
  │ Client │───▶│ API Gateway  │───▶│  URL Service      │
  │        │    │ (Rate Limit) │    │                   │
  └────────┘    └──────────────┘    │ POST /shorten     │
                                    │ GET  /{shortcode} │
                                    └─────┬───────┬─────┘
                                          │       │
                                    ┌─────▼──┐ ┌──▼─────┐
                                    │ Cache  │ │  DB    │
                                    │(Redis) │ │(NoSQL) │
                                    │        │ │        │
                                    │short→  │ │short→  │
                                    │ long   │ │ long   │
                                    └────────┘ └────────┘

  SHORT URL GENERATION:
  Option A: Hash (MD5/SHA256) → Take first 7 chars → Base62 encode
            Problem: Collisions! Need to check and retry.
  
  Option B: Counter-based → Global incrementing ID → Base62 encode
            Problem: Predictable. Use distributed ID generator (Snowflake).
  
  Option C: Pre-generated keys → Generate keys offline, assign on request
            Best! No collision checks needed. ✅

  REDIRECT FLOW:
  GET /abc1234
  1. Check Redis cache → HIT → 301 Redirect
  2. Cache MISS → Query DB → Store in cache → 301 Redirect
  
  301 (Permanent) vs 302 (Temporary):
  301: Browser caches, fewer requests to our server
  302: Every click hits our server (better for analytics!)
```

---

## Design 2: Rate Limiter

### Architecture
```
  ┌──────┐    ┌──────────────┐    ┌─────────────┐    ┌──────────┐
  │Client│───▶│Load Balancer │───▶│Rate Limiter │───▶│ Backend  │
  └──────┘    └──────────────┘    │ Middleware   │    │ Services │
                                  └──────┬──────┘    └──────────┘
                                         │
                                  ┌──────▼──────┐
                                  │   Redis     │
                                  │ (counters)  │
                                  └─────────────┘

  RULES ENGINE:
  ┌──────────────────────────────────────────────────────┐
  │ Rule 1: User API: 100 requests/minute per user_id   │
  │ Rule 2: IP-based: 50 requests/minute per IP          │
  │ Rule 3: Global: 10,000 requests/second total         │
  │ Rule 4: POST /login: 5 requests/minute per IP        │
  └──────────────────────────────────────────────────────┘

  Response headers:
  X-RateLimit-Remaining: 42
  X-RateLimit-Limit: 100
  X-RateLimit-Reset: 1609459200  (Unix timestamp)
  
  If exceeded: HTTP 429 Too Many Requests
  Retry-After: 30  (seconds)
```

---

## Design 3: Chat System (WhatsApp)

### Architecture
```
  ┌──────────────────────────────────────────────────────────────────┐
  │                    CHAT SYSTEM                                    │
  │                                                                   │
  │  ┌──────┐  WebSocket  ┌────────────┐  gRPC  ┌────────────────┐ │
  │  │User A│◄═══════════▶│  Chat      │◄══════▶│  Message       │ │
  │  └──────┘             │  Server    │        │  Service       │ │
  │                       │  (stateful)│        │  (stateless)   │ │
  │  ┌──────┐  WebSocket  │            │        └───────┬────────┘ │
  │  │User B│◄═══════════▶│ Maintains  │                │          │
  │  └──────┘             │ connections│         ┌──────▼──────┐  │
  │                       │ in memory  │         │  Cassandra   │  │
  │                       └─────┬──────┘         │  (messages)  │  │
  │                             │                │              │  │
  │                       ┌─────▼──────┐         │  Partition:  │  │
  │                       │   Redis    │         │  (chat_id,   │  │
  │                       │ (presence, │         │   timestamp) │  │
  │                       │  sessions) │         └──────────────┘  │
  │                       └────────────┘                           │
  │                                                                   │
  │  MESSAGE FLOW:                                                   │
  │  1. User A sends message via WebSocket to Chat Server           │
  │  2. Chat Server looks up User B's connection                    │
  │     - Same server? Deliver directly                             │
  │     - Different server? Route via Redis Pub/Sub                 │
  │  3. Message stored in Cassandra (write-optimized)               │
  │  4. If User B offline → Push notification (FCM/APNs)           │
  │                                                                   │
  │  MESSAGE DELIVERY GUARANTEES:                                    │
  │  Sent ✓  : Server received and stored                           │
  │  Delivered ✓✓ : Recipient's device received                     │
  │  Read ✓✓ (blue): Recipient opened the chat                     │
  └──────────────────────────────────────────────────────────────────┘
```

---

## Design 4: News Feed (Twitter / Facebook)

### The Fan-Out Problem
```
  APPROACH 1: Fan-Out on Write (Push Model)
  When user posts, IMMEDIATELY write to all followers' feeds.

  User A posts "Hello!"
  A has 1000 followers → Write to 1000 feed caches immediately.
  
  ✅ Read is instant (feed is pre-computed)
  ❌ Write is expensive for users with millions of followers
  ❌ "Celebrity problem": Taylor Swift posts → 400M writes!

  APPROACH 2: Fan-Out on Read (Pull Model)
  When user opens feed, QUERY all followed users' posts.

  User B opens feed → Query: "Get latest posts from all 500 people I follow"
  
  ✅ Write is instant (just store the post)
  ❌ Read is slow (500 queries + merge + sort)
  ❌ High latency for feed loads

  HYBRID APPROACH (What Twitter/Facebook actually do):
  ┌─────────────────────────────────────────────────────────────┐
  │                                                              │
  │  Regular users (< 10K followers) → Fan-out on WRITE        │
  │  Celebrities (> 10K followers)   → Fan-out on READ         │
  │                                                              │
  │  When loading feed:                                         │
  │  1. Get pre-computed feed from cache (regular user posts)   │
  │  2. For each celebrity you follow, fetch their latest posts │
  │  3. Merge and sort by timestamp                             │
  │  4. Return top N items                                      │
  └─────────────────────────────────────────────────────────────┘

  ARCHITECTURE:
  ┌──────┐   POST   ┌──────────┐   ┌──────────┐   ┌─────────────┐
  │ User │─────────▶│ Post     │──▶│ Fan-out  │──▶│ Feed Cache  │
  │      │          │ Service  │   │ Service  │   │ (per user)  │
  └──────┘          └──────────┘   └──────────┘   └─────────────┘
                         │                              │
                    ┌────▼─────┐                   ┌────▼──────┐
                    │ Post DB  │                   │   Redis   │
                    │(Postgres)│                   │(user feeds)│
                    └──────────┘                   └───────────┘
```

---

## Design 5: Video Streaming (YouTube/Netflix)

```
  KEY COMPONENTS:
  
  ┌──────┐  Upload  ┌────────────┐  ┌──────────────┐  ┌─────────┐
  │Creator│────────▶│ Upload     │──│ Transcoding  │──│ Object  │
  │       │         │ Service    │  │ Pipeline     │  │ Storage │
  └──────┘         └────────────┘  │              │  │ (S3)    │
                                    │ 4K, 1080p,  │  └────┬────┘
                                    │ 720p, 480p, │       │
                                    │ 360p        │       │
                                    └──────────────┘       │
                                                           │
  ┌──────┐  Watch   ┌────────────┐  ┌──────┐     ┌───────▼────┐
  │Viewer│◀────────│ CDN Edge   │◀─│ CDN  │◀────│ Origin     │
  │      │         │ Server     │  │      │     │ Storage    │
  └──────┘         │(cached     │  │      │     └────────────┘
                    │ video)     │  │      │
                    └────────────┘  └──────┘

  ADAPTIVE BITRATE STREAMING:
  Client measures bandwidth → requests appropriate quality
  
  Bandwidth 10 Mbps → Stream 1080p
  Bandwidth drops to 2 Mbps → Switch to 480p (seamless!)
  
  Protocols: HLS (Apple), DASH (Standard)
  Video is split into 2-10 second chunks, each in multiple qualities.
  Client picks the right quality chunk by chunk.
```

---

## Design 6: Distributed Key-Value Store

```
  Inspired by Amazon DynamoDB / Dynamo paper

  ┌──────────────────────────────────────────────────────────────┐
  │              DISTRIBUTED KV STORE                             │
  │                                                               │
  │  Client                                                       │
  │    │                                                          │
  │    ▼                                                          │
  │  Coordinator Node (any node can be coordinator)              │
  │    │                                                          │
  │    ├── hash(key) → position on consistent hash ring          │
  │    ├── Find N replica nodes (walk clockwise)                 │
  │    │                                                          │
  │    │   Write: Send to N nodes, wait for W ACKs              │
  │    │   Read:  Query N nodes, wait for R responses           │
  │    │                                                          │
  │    │   N=3, W=2, R=2: Strong consistency (W+R > N)          │
  │    │   N=3, W=1, R=1: High availability (eventual)          │
  │                                                               │
  │  CONFLICT RESOLUTION:                                         │
  │  - Vector clocks track causality                             │
  │  - If conflict → return all versions to client               │
  │  - Client/application resolves (e.g., merge shopping carts)  │
  │                                                               │
  │  FAILURE HANDLING:                                            │
  │  - Sloppy quorum: If preferred node is down, write to next  │
  │    healthy node (hinted handoff)                             │
  │  - Anti-entropy: Background Merkle tree comparison to        │
  │    detect and repair inconsistencies                         │
  │  - Gossip protocol: Detect node failures                    │
  └──────────────────────────────────────────────────────────────┘
```

---

## Design 7: Notification System

```
  ┌──────────────────────────────────────────────────────────────┐
  │               NOTIFICATION SYSTEM                             │
  │                                                               │
  │  Trigger Sources:                                             │
  │  ┌─────────┐ ┌─────────┐ ┌─────────┐                       │
  │  │Order Svc│ │Chat Svc │ │Promo Svc│                       │
  │  └────┬────┘ └────┬────┘ └────┬────┘                       │
  │       │           │           │                              │
  │       └───────────┼───────────┘                              │
  │                   ▼                                           │
  │          ┌────────────────┐                                  │
  │          │ Kafka Topic    │  "notification-events"           │
  │          │ (buffer)       │                                  │
  │          └───────┬────────┘                                  │
  │                  │                                            │
  │          ┌───────▼────────┐                                  │
  │          │ Notification   │  - Check user preferences        │
  │          │ Service        │  - Rate limiting (no spam!)       │
  │          │                │  - Template rendering             │
  │          │                │  - Priority routing               │
  │          └──┬─────┬────┬─┘                                  │
  │             │     │    │                                      │
  │        ┌────▼┐ ┌──▼──┐ ┌▼────┐                              │
  │        │Push │ │Email│ │ SMS │                               │
  │        │FCM/ │ │SES/ │ │Twilio│                              │
  │        │APNs │ │SMTP │ │     │                               │
  │        └─────┘ └─────┘ └─────┘                              │
  │                                                               │
  │  KEY DECISIONS:                                               │
  │  - Kafka decouples producers from notification service       │
  │  - User preferences: "email only, no SMS before 9am"        │
  │  - Deduplication: Don't send same notification twice         │
  │  - Retry with exponential backoff for failed deliveries     │
  │  - DLQ for permanently failed notifications                 │
  └──────────────────────────────────────────────────────────────┘
```

---

## Design 8: Ride-Sharing (Uber)

```
  ┌──────────────────────────────────────────────────────────────┐
  │               RIDE-SHARING ARCHITECTURE                       │
  │                                                               │
  │  ┌─────────┐              ┌──────────────┐                  │
  │  │ Rider   │──── Request ─│  Trip Service │                  │
  │  │  App    │              │  (orchestrate)│                  │
  │  └─────────┘              └──────┬───────┘                  │
  │                                   │                           │
  │                            ┌──────▼───────┐                  │
  │                            │   Matching   │                  │
  │                            │   Service    │                  │
  │                            │ "Find nearest│                  │
  │                            │  available   │                  │
  │  ┌─────────┐              │  driver"     │                  │
  │  │ Driver  │──── GPS ─────│              │                  │
  │  │  App    │  every 4 sec └──────┬───────┘                  │
  │  └─────────┘                     │                           │
  │                            ┌─────▼────────┐                  │
  │                            │   Location   │                  │
  │                            │   Service    │                  │
  │                            │  (Geospatial │                  │
  │                            │   Index)     │                  │
  │                            │  QuadTree/   │                  │
  │                            │  GeoHash     │                  │
  │                            └──────────────┘                  │
  │                                                               │
  │  KEY CHALLENGES:                                              │
  │  1. Driver location updates: 1M drivers × every 4s = 250K/s │
  │     → In-memory geospatial index (Redis GEO or custom)      │
  │  2. Matching: Find drivers within 5km, rank by ETA           │
  │  3. ETA calculation: Graph algorithms on road network        │
  │  4. Surge pricing: Supply/demand analysis per geohash cell   │
  └──────────────────────────────────────────────────────────────┘
```

---

## Designs 9 & 10: Quick Reference

### Design 9: Search Engine
```
  Web Crawler → URL Frontier (BFS queue)
  → Fetch pages → Parse HTML → Extract text + links
  → Build Inverted Index (word → [doc_ids with positions])
  → Ranking (PageRank, TF-IDF, ML models)
  → Query: tokenize → lookup index → rank results → return top 10
```

### Design 10: E-Commerce (Amazon)
```
  Services: Catalog, Cart, Order, Payment, Inventory, Shipping, Search
  Key patterns: 
  - Saga for order flow (reserve inventory → charge → ship)
  - CQRS: Write to normalized DB, read from denormalized catalog
  - Event sourcing for order state tracking
  - Inventory: Optimistic locking + "reserved" state to prevent oversell
```

---

**Next Chapter**: [Chapter 10: Distributed Systems Deep Dive →](chapter_10_distributed_systems.md)
