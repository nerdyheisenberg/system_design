# Chapter 11: Design an API Rate Limiter (Part 4)

## STEP 6 (continued): AWS Production Architecture

### The Hybrid AWS Architecture (Best Practice)

```
┌──────────────────────────────────────────────────────────────────────────┐
│              AWS RATE LIMITING ARCHITECTURE (HYBRID)                       │
│                                                                           │
│  LAYER 1: THE SHIELD (Edge Protection)                                   │
│  ┌─────────────────────────────────────────────────────────────────┐    │
│  │  Amazon Route 53 (DNS)                                           │    │
│  │  └── Latency-based routing to nearest region                    │    │
│  │                                                                   │    │
│  │  AWS WAF (Web Application Firewall)                              │    │
│  │  ├── Rate-based rules: Block IP > 2000 req / 5 min             │    │
│  │  ├── IP reputation lists (known bad actors)                     │    │
│  │  ├── Geo-blocking (block entire countries if needed)            │    │
│  │  └── SQL injection / XSS protection (bonus!)                    │    │
│  │                                                                   │    │
│  │  AWS Shield (DDoS protection)                                    │    │
│  │  └── Automatic volumetric attack mitigation                     │    │
│  └─────────────────────────────────────────────────────────────────┘    │
│                                │                                         │
│  LAYER 2: THE GATEWAY (Business Logic Limiting)                         │
│  ┌─────────────────────────────▼───────────────────────────────────┐    │
│  │  Amazon API Gateway                                               │    │
│  │  ├── Usage Plans + API Keys:                                     │    │
│  │  │   ├── Free tier:  100 req/day,  10 req/sec burst            │    │
│  │  │   ├── Pro tier:   10,000 req/day, 100 req/sec burst         │    │
│  │  │   └── Enterprise: 1M req/day, 1000 req/sec burst            │    │
│  │  │                                                                │    │
│  │  ├── Stage-level throttle: 5000 req/sec (all endpoints)         │    │
│  │  ├── Method-level throttle:                                      │    │
│  │  │   ├── POST /login: 10 req/sec (anti-brute-force)            │    │
│  │  │   ├── POST /upload: 5 req/sec (expensive)                   │    │
│  │  │   └── GET /search: 100 req/sec (lightweight)                │    │
│  │  └── Returns: HTTP 429 with standard headers                    │    │
│  └─────────────────────────────────────────────────────────────────┘    │
│                                │                                         │
│  LAYER 3: CUSTOM LOGIC (Lambda Authorizer + ElastiCache)                │
│  ┌─────────────────────────────▼───────────────────────────────────┐    │
│  │  Lambda Authorizer (for complex per-user logic)                  │    │
│  │  ├── Extracts JWT / API Key from request                        │    │
│  │  ├── Looks up user tier from DynamoDB (cached)                  │    │
│  │  ├── Checks counter in ElastiCache (Redis)                      │    │
│  │  │   └── Lua script: atomic INCR + TTL                         │    │
│  │  ├── If under limit → return Allow policy                      │    │
│  │  └── If over limit → return Deny (403/429)                     │    │
│  │                                                                   │    │
│  │  ElastiCache for Redis (State Store)                              │    │
│  │  ├── Multi-AZ deployment (automatic failover)                   │    │
│  │  ├── Instance: cache.r6g.large (13GB RAM)                       │    │
│  │  ├── Latency: < 0.5ms (same VPC)                               │    │
│  │  └── Throughput: 100K+ ops/sec                                  │    │
│  └─────────────────────────────────────────────────────────────────┘    │
│                                                                           │
│  THROTTLING PRIORITY ORDER (AWS applies in this order):                  │
│  1. AWS WAF rate rules (IP-based, coarsest)                              │
│  2. Usage Plan limits (per API key)                                      │
│  3. Method-level throttle (per endpoint)                                 │
│  4. Stage-level throttle (entire API)                                    │
│  5. Account-level limit (10,000 RPS per region, default)                │
│  → Request blocked if ANY limit exceeded                                 │
│                                                                           │
│  MONITORING:                                                              │
│  ├── CloudWatch: ThrottledRequests metric (alarm at > 1% throttled)    │
│  ├── CloudWatch: Latency P99 (alarm if > 200ms)                       │
│  ├── X-Ray: Distributed tracing through Gateway → Lambda → Redis       │
│  └── Dashboard: Real-time throttle rate by user tier / endpoint        │
└──────────────────────────────────────────────────────────────────────────┘
```

### Regional vs Global Rate Limiting

```
┌──────────────────────────────────────────────────────────────────────────┐
│              REGIONAL vs GLOBAL ARCHITECTURE                              │
│                                                                           │
│  REGIONAL (Recommended for most cases):                                  │
│  ┌─────────────────┐        ┌─────────────────┐                         │
│  │  US-EAST-1       │        │  EU-WEST-1       │                         │
│  │  ┌───────────┐  │        │  ┌───────────┐  │                         │
│  │  │ API GW    │  │        │  │ API GW    │  │                         │
│  │  │ + Lambda  │  │        │  │ + Lambda  │  │                         │
│  │  └─────┬─────┘  │        │  └─────┬─────┘  │                         │
│  │  ┌─────▼─────┐  │        │  ┌─────▼─────┐  │                         │
│  │  │  Redis    │  │        │  │  Redis    │  │                         │
│  │  │  (local)  │  │        │  │  (local)  │  │                         │
│  │  └───────────┘  │        │  └───────────┘  │                         │
│  └─────────────────┘        └─────────────────┘                         │
│  Each region enforces its OWN limits independently.                      │
│  ✅ Lowest latency (no cross-region calls)                              │
│  ✅ Simplest to operate                                                 │
│  ❌ User can get 100 req/min in EACH region = 200 total                │
│  → Acceptable for most APIs (users rarely switch regions)               │
│                                                                           │
│  GLOBAL (When single limit across all regions is required):              │
│  ┌─────────────────┐        ┌─────────────────┐                         │
│  │  US-EAST-1       │        │  EU-WEST-1       │                         │
│  │  ┌───────────┐  │        │  ┌───────────┐  │                         │
│  │  │ API GW    │  │        │  │ API GW    │  │                         │
│  │  │ + Lambda  │  │        │  │ + Lambda  │  │                         │
│  │  └─────┬─────┘  │        │  └─────┬─────┘  │                         │
│  └────────┼─────────┘        └────────┼─────────┘                         │
│           │                           │                                   │
│           └───────────┬───────────────┘                                   │
│                       │                                                   │
│                ┌──────▼──────┐                                            │
│                │ Redis Global│  (DynamoDB Global Tables alternative)     │
│                │ (single     │                                            │
│                │  region)    │  Cross-region latency: 50-150ms           │
│                └─────────────┘                                            │
│  ✅ Strict global enforcement                                            │
│  ❌ Cross-region latency added to every request (50-150ms!)              │
│  → Use only when global limit is business-critical                       │
│                                                                           │
│  HYBRID (Best of both worlds):                                           │
│  ├── AWS WAF at Edge: Global DDoS/IP blocking (no latency penalty)     │
│  ├── Regional Redis: Per-user business limits (fast, <1ms)             │
│  └── Async sync: Periodically share counters across regions (every 5s) │
│      Accuracy: ~95% of true global count (good enough for soft limits) │
└──────────────────────────────────────────────────────────────────────────┘
```

---

## STEP 7: Trade-offs & Interview Follow-up Questions

### Trade-off Analysis

```
┌──────────────────────┬──────────────────────┬──────────────────────────┐
│ Decision             │ Choice Made           │ Alternative & Why Not    │
├──────────────────────┼──────────────────────┼──────────────────────────┤
│ State Store          │ Redis (ElastiCache)   │ DynamoDB: higher latency │
│                      │                       │ (~5ms vs ~0.5ms). Redis  │
│                      │                       │ is 10x faster for this.  │
├──────────────────────┼──────────────────────┼──────────────────────────┤
│ Algorithm            │ Sliding Window Counter│ Token Bucket: good too,  │
│                      │                       │ but sliding window gives │
│                      │                       │ more predictable quotas. │
├──────────────────────┼──────────────────────┼──────────────────────────┤
│ Failure Mode         │ Fail-open             │ Fail-closed: would cause │
│                      │                       │ self-inflicted outage if │
│                      │                       │ Redis goes down.         │
├──────────────────────┼──────────────────────┼──────────────────────────┤
│ Placement            │ API Gateway middleware│ Application code: more   │
│                      │                       │ flexible but every svc   │
│                      │                       │ needs own implementation.│
├──────────────────────┼──────────────────────┼──────────────────────────┤
│ Scope                │ Regional limits       │ Global: adds 50-150ms   │
│                      │                       │ cross-region latency.    │
│                      │                       │ Not worth it for most.  │
├──────────────────────┼──────────────────────┼──────────────────────────┤
│ Atomicity            │ Redis Lua scripts     │ Redis transactions       │
│                      │                       │ (MULTI/EXEC): not truly  │
│                      │                       │ atomic for read-modify-  │
│                      │                       │ write. Lua is better.   │
└──────────────────────┴──────────────────────┴──────────────────────────┘
```

### Real Interview Follow-up Questions (With Answers)

```
Q1: "What if a client needs to make legitimate burst requests?"
A:  "Token Bucket naturally handles this — the bucket accumulates tokens
     during idle periods. For example, with rate=10/sec and burst=50,
     a client who was idle for 5 seconds has 50 tokens available for
     an instant burst. This is perfect for web pages that load multiple
     resources simultaneously. In AWS API Gateway, this is the 'Burst'
     setting in Usage Plans."

Q2: "How do you handle rate limiting for a multi-tenant SaaS?"
A:  "I'd implement tiered rate limiting:
     - Each tenant gets a different limit based on their plan
     - Limits stored in DynamoDB: tenant_id → {tier, rate, burst}
     - Lambda Authorizer extracts tenant from JWT, looks up tier
     - Redis key includes tenant: 'rate:{tenant_id}:{endpoint}:{window}'
     - Enterprise tenants get dedicated Redis keys with higher limits
     - Usage dashboards show each tenant their consumption"

Q3: "What happens at exactly 100x the current scale?"
A:  "At 100x (290K QPS), a single Redis won't handle it.
     I'd add:
     1. Redis Cluster with 6+ shards (key-based sharding)
     2. Local cache on each gateway (sync with Redis every 100ms)
     3. Move DDoS protection to AWS WAF (handle volumetric at edge)
     4. Consider approximate algorithms (e.g., probabilistic counting)
     5. Rate limit by broader categories first (IP block) then specific"

Q4: "How do you prevent a sophisticated attacker who uses many IPs?"
A:  "Layer the defenses:
     1. WAF rate rules on IP (catches naive attacks)
     2. Per-account limits (catches authenticated abuse)
     3. Behavioral analysis: Flag accounts that hit limits repeatedly
     4. CAPTCHA after N throttles (prove you're human)
     5. Device fingerprinting (harder to forge than IP)
     6. Ultimately: AWS Shield Advanced for sophisticated DDoS"

Q5: "How would you test this system?"
A:  "Multi-layer testing:
     1. Unit tests: Algorithm correctness (verify exact counts)
     2. Load tests: k6/Locust — send 10K RPS, verify 429s appear
     3. Chaos testing: Kill Redis, verify fail-open behavior
     4. Clock skew testing: Simulate time jumps
     5. Concurrency testing: 100 threads hitting same key simultaneously
     6. Monitoring: Verify CloudWatch metrics and alarms fire correctly"

Q6: "Your interviewer asks: Walk me through the HTTP request lifecycle"
A:  "Sure. A client sends:
     curl -X GET https://api.example.com/search?q=hello
          -H 'Authorization: Bearer eyJhbG...'
     
     1. DNS resolves api.example.com → CloudFront/ALB IP
     2. TLS handshake, request hits AWS WAF
     3. WAF checks: IP not blocked, rate under 2000/5min → PASS
     4. Request reaches API Gateway
     5. API Gateway triggers Lambda Authorizer
     6. Lambda:
        a. Decode JWT → extract user_id=42
        b. Look up rate rule for GET /search → limit=100/min
        c. Redis: EVALSHA lua_script 'rate:42:search:current'...
        d. Redis returns: {allowed=1, remaining=57, retry_after=0}
     7. Lambda returns Allow policy with context
     8. API Gateway forwards to backend Lambda/ECS
     9. Response includes headers:
        X-RateLimit-Limit: 100
        X-RateLimit-Remaining: 57
        X-RateLimit-Reset: 1714348800
     10. Client processes response, respects headers for future calls"

Q7: "What metrics would you monitor?"
A:  "Dashboard with these key metrics:
     ├── Throttle Rate: % of requests returning 429 (alert > 5%)
     ├── Rate Limiter Latency: P99 of Redis check (alert > 5ms)
     ├── Redis Health: CPU, memory, connections, hit rate
     ├── Error Rate: Rate limiter errors / total checks (alert > 0.1%)
     ├── Top Throttled Users: Identify who's hitting limits most
     ├── Rule Effectiveness: How many blocks per rule
     └── Fail-Open Events: How often Redis was unreachable"
```

### Summary Architecture Diagram

```
  ┌───────────────────────────────────────────────────────────────────┐
  │ Component          │ AWS Service          │ Purpose               │
  ├────────────────────┼──────────────────────┼───────────────────────┤
  │ DNS                │ Route 53             │ Latency-based routing │
  │ Edge Protection    │ AWS WAF + Shield     │ IP rate limiting, DDoS│
  │ API Interface      │ API Gateway          │ Usage plans, throttles│
  │ Auth + Rate Logic  │ Lambda Authorizer    │ Custom per-user logic │
  │ State Store        │ ElastiCache (Redis)  │ Atomic counters, Lua  │
  │ Rules Config       │ DynamoDB             │ Rate limit rules      │
  │ Monitoring         │ CloudWatch + X-Ray   │ Metrics, tracing      │
  │ Alerting           │ SNS + PagerDuty      │ On-call notifications │
  └────────────────────┴──────────────────────┴───────────────────────┘
```

---

**Next Chapter**: [Chapter 12: Design a URL Shortener →](chapter_12_design_url_shortener_part1.md)
