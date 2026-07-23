# Chapter 11: Design an API Rate Limiter (Part 1)

> *"This was asked in my interview on 29 April 2026. I could explain the basics but couldn't go deep enough on requirements, algorithms, and distributed implementation. Never again."*

---

## 🎯 Why This Design Matters

Rate limiters are asked in **over 60% of system design interviews** because they test:
- Algorithm knowledge (Token Bucket, Sliding Window, etc.)
- Distributed systems thinking (shared state across servers)
- Trade-off analysis (accuracy vs latency vs memory)
- Production awareness (failure modes, monitoring, graceful degradation)

Companies that ask this: **Amazon, Google, Stripe, Uber, Meta, Cloudflare, Netflix**

---

## STEP 1: Requirements Gathering (The Part Most People Skip)

### Questions YOU Must Ask the Interviewer

```
┌──────────────────────────────────────────────────────────────────────────┐
│             REQUIREMENTS CLARIFICATION CHECKLIST                          │
│                                                                           │
│  Q1: "What are we rate limiting?"                                        │
│  ├── API requests to a REST/gRPC service?                                │
│  ├── Login attempts? (anti-brute-force)                                  │
│  ├── Resource-intensive operations? (file uploads, AI inference)         │
│  └── Third-party API calls? (prevent us from exceeding their limits)    │
│      → ANSWER MATTERS: Different targets need different algorithms!      │
│                                                                           │
│  Q2: "How do we identify the client?"                                    │
│  ├── By IP address → Anonymous users, DDoS protection                   │
│  ├── By User ID → Authenticated users, per-user quotas                  │
│  ├── By API Key → Third-party developers, tiered plans                  │
│  ├── By combination → IP + endpoint for login, UserID for API calls     │
│  └── → THIS determines your Redis key structure!                         │
│                                                                           │
│  Q3: "What's the scale?"                                                 │
│  ├── Hundreds of RPS → Single server + local memory is fine             │
│  ├── Thousands of RPS → Need Redis or distributed counter               │
│  ├── Millions of RPS → Edge/CDN rate limiting (Cloudflare, AWS WAF)    │
│  └── → Scale determines WHERE the limiter lives                          │
│                                                                           │
│  Q4: "Should the limiter be soft or hard?"                               │
│  ├── Hard: Strictly enforce. Never allow over-limit. (Banking, billing) │
│  ├── Soft: Best-effort. Small overages OK. (Social media, search)       │
│  └── → Hard limiting needs atomic operations, soft can use local cache  │
│                                                                           │
│  Q5: "Regional or global limits?"                                        │
│  ├── Regional: Each region has its own limit (simpler)                  │
│  ├── Global: One limit shared across ALL regions (need cross-region     │
│  │   synchronization — adds latency)                                     │
│  └── → Most systems use regional with a separate global abuse layer     │
│                                                                           │
│  Q6: "What response should throttled clients get?"                       │
│  ├── HTTP 429 with Retry-After header? (standard)                       │
│  ├── Queued and processed later? (message queue approach)               │
│  └── Silently dropped? (DDoS scenarios)                                  │
│                                                                           │
│  Q7: "Do we need different limits for different endpoints?"              │
│  ├── /api/search: 100 req/min (cheap query)                             │
│  ├── /api/upload: 10 req/min (expensive operation)                      │
│  ├── /api/login: 5 req/min per IP (anti-brute-force)                   │
│  └── → Need a RULES ENGINE that maps endpoint → limit                   │
└──────────────────────────────────────────────────────────────────────────┘
```

### Final Requirements (After Clarification)

```
FUNCTIONAL REQUIREMENTS:
  ✅ Limit number of requests a client can make in a time window
  ✅ Support multiple limit rules (per user, per IP, per endpoint)
  ✅ Return appropriate HTTP 429 response with rate limit headers
  ✅ Rules should be configurable without code deployment
  ✅ Support both "burst" and "steady-state" traffic patterns

NON-FUNCTIONAL REQUIREMENTS:
  ✅ Low latency: Rate check must add < 5ms to request latency
  ✅ High availability: If rate limiter fails, requests should PASS (fail-open)
  ✅ Distributed: Must work across multiple API gateway instances
  ✅ Scale: Handle 10,000+ RPS across all clients
  ✅ Accuracy: Soft limiting OK (small overages acceptable, <5% error)
  ✅ Memory efficient: Can't store unlimited data per client
```

---

## STEP 2: Back-of-Envelope Estimation

```
GIVEN:
  - 10M registered users, 1M DAU
  - Average user makes 50 API calls/day
  - Rate limit: 100 requests/minute per user
  - Rate limit: 1000 requests/minute per IP (for anonymous users)
  - Store rate limit data for active window only (1-60 seconds)

─── QPS CALCULATION ───
  Total requests/day = 1M DAU × 50 = 50M requests/day
  Average QPS = 50M / 86,400 ≈ 580 QPS
  Peak QPS = 580 × 5 ≈ 2,900 QPS

  Each request needs ONE rate limit check:
  Rate limiter QPS = 2,900 (must respond in < 1ms)

─── MEMORY CALCULATION (Redis) ───
  Key format: "rate:{user_id}:{window}" 
  Key size: ~40 bytes
  Value size: ~8 bytes (counter) + ~8 bytes (TTL metadata)
  Overhead per key: ~56 bytes (Redis hash overhead)
  Total per entry: ~112 bytes

  Active users in any minute: ~100K (10% of DAU)
  Memory = 100K × 112 bytes = ~11 MB

  ⚡ INSIGHT: Rate limiting needs VERY LITTLE memory!
     Even 1M active users = 112 MB. A single Redis instance handles this.

─── BANDWIDTH ───
  Request to Redis: ~100 bytes (INCR command)
  Response from Redis: ~50 bytes (counter value)
  Bandwidth = 2,900 QPS × 150 bytes = ~435 KB/s = ~3.5 Mbps

  ⚡ TRIVIAL. Standard networking handles this easily.

─── LATENCY BUDGET ───
  Total request latency target: < 200ms
  Rate limiter budget: < 5ms (2.5% of total)
  Redis round-trip (same AZ): 0.1-0.5ms ✅
  Even with Lua script: < 1ms ✅
  
  ⚡ Redis is PERFECT for this — sub-millisecond latency.
```

---

## STEP 3: API Design

### Rate Limiter Headers (RFC 6585 + Draft Standards)

```
  EVERY rate-limited API response should include these headers:

  ┌────────────────────────────┬──────────────────────────────────────┐
  │ Header                     │ Purpose                               │
  ├────────────────────────────┼──────────────────────────────────────┤
  │ X-RateLimit-Limit          │ Max requests allowed in window       │
  │                            │ Example: 100                          │
  ├────────────────────────────┼──────────────────────────────────────┤
  │ X-RateLimit-Remaining      │ Requests remaining in current window │
  │                            │ Example: 42                           │
  ├────────────────────────────┼──────────────────────────────────────┤
  │ X-RateLimit-Reset          │ Unix timestamp when window resets    │
  │                            │ Example: 1714348800                  │
  ├────────────────────────────┼──────────────────────────────────────┤
  │ Retry-After                │ Seconds to wait before retrying      │
  │                            │ Example: 30                           │
  │                            │ (Only sent with 429 responses)       │
  └────────────────────────────┴──────────────────────────────────────┘

  SUCCESSFUL REQUEST (under limit):
  HTTP/1.1 200 OK
  X-RateLimit-Limit: 100
  X-RateLimit-Remaining: 57
  X-RateLimit-Reset: 1714348800
  Content-Type: application/json
  {"data": "..."}

  THROTTLED REQUEST (over limit):
  HTTP/1.1 429 Too Many Requests
  X-RateLimit-Limit: 100
  X-RateLimit-Remaining: 0
  X-RateLimit-Reset: 1714348800
  Retry-After: 30
  Content-Type: application/json
  {
    "error": "rate_limit_exceeded",
    "message": "Too many requests. Please retry after 30 seconds.",
    "retry_after": 30
  }
```

### Rules Engine API (Internal)

```
  The rate limiter needs configurable rules:

  POST /internal/rate-limit-rules
  {
    "rules": [
      {
        "id": "api-general",
        "match": {"path": "/api/*", "method": "*"},
        "limit_by": "user_id",
        "limit": 100,
        "window_seconds": 60,
        "algorithm": "sliding_window_counter"
      },
      {
        "id": "login-brute-force",
        "match": {"path": "/api/login", "method": "POST"},
        "limit_by": "ip_address",
        "limit": 5,
        "window_seconds": 60,
        "algorithm": "fixed_window"
      },
      {
        "id": "upload-heavy",
        "match": {"path": "/api/upload", "method": "POST"},
        "limit_by": "user_id",
        "limit": 10,
        "window_seconds": 3600,
        "algorithm": "token_bucket",
        "burst": 5
      }
    ]
  }

  Rules stored in: Redis hash or DynamoDB table
  Loaded: At gateway startup + periodic refresh (every 30s)
  Changed: Via admin API or config file (no redeploy needed)
```

---

*Continue to [Part 2: Rate Limiting Algorithms Deep Dive →](chapter_11_design_rate_limiter_part2.md)*
