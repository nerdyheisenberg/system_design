# Chapter 11: Design an API Rate Limiter (Part 3)

## STEP 5: High-Level Architecture

```
┌─────────────────────────────────────────────────────────────────────────┐
│                  RATE LIMITER ARCHITECTURE                                │
│                                                                          │
│  ┌──────┐    ┌──────────────┐    ┌────────────────┐    ┌────────────┐  │
│  │Client│───▶│   L7 Load    │───▶│   API Gateway  │───▶│  Backend   │  │
│  │      │    │  Balancer    │    │  (Rate Limiter │    │  Services  │  │
│  │      │    │  (ALB/NGINX) │    │   Middleware)  │    │            │  │
│  └──────┘    └──────────────┘    └───────┬────────┘    └────────────┘  │
│                                          │                              │
│                    ┌─────────────────────┼─────────────────────┐       │
│                    │                     │                     │        │
│             ┌──────▼──────┐    ┌────────▼────────┐   ┌───────▼──────┐│
│             │ Rules Cache │    │   Redis Cluster  │   │ Rate Limit  ││
│             │ (local mem) │    │  (State Store)   │   │ Rules DB    ││
│             │             │    │                  │   │ (DynamoDB/  ││
│             │ Cached rules│    │ Key: rate:{id}   │   │  Config)    ││
│             │ TTL: 30s    │    │ Val: counter     │   │             ││
│             └─────────────┘    │ TTL: window_sec  │   └─────────────┘│
│                                └──────────────────┘                   │
│                                                                          │
│  REQUEST FLOW:                                                          │
│  1. Request arrives at API Gateway                                      │
│  2. Rate Limiter middleware extracts client identity (API key/user ID) │
│  3. Look up applicable rules (from local cache, refreshed every 30s)  │
│  4. Check counter in Redis (INCR + TTL check — atomic Lua script)    │
│  5. If under limit: PASS request to backend, set response headers     │
│  6. If over limit: RETURN 429 with Retry-After header                 │
│  7. If Redis unreachable: FAIL-OPEN (allow request through)           │
└─────────────────────────────────────────────────────────────────────────┘
```

### Where Should the Rate Limiter Live?

```
┌────────────────────┬─────────────────────────────────────────────────────┐
│ Location           │ When to use                                         │
├────────────────────┼─────────────────────────────────────────────────────┤
│ CLIENT-SIDE        │ Polite self-throttling (axios-rate-limit)          │
│                    │ ❌ Can be bypassed! Never rely on this alone.      │
├────────────────────┼─────────────────────────────────────────────────────┤
│ EDGE / CDN         │ DDoS protection, IP-based blocking                │
│ (AWS WAF,          │ ✅ Stops bad traffic BEFORE it hits your servers  │
│  Cloudflare)       │ ❌ Limited to simple rules (IP, path)             │
├────────────────────┼─────────────────────────────────────────────────────┤
│ API GATEWAY        │ Per-user/per-API-key business logic limiting      │
│ (Kong, API GW,     │ ✅ Most common placement for business rules      │
│  custom middleware) │ ✅ Can inspect JWT, headers, request body        │
├────────────────────┼─────────────────────────────────────────────────────┤
│ APPLICATION CODE   │ Fine-grained per-endpoint or per-operation limits │
│ (in the service)   │ ✅ Most flexible, application-aware              │
│                    │ ❌ Each service needs its own implementation      │
├────────────────────┼─────────────────────────────────────────────────────┤
│ HYBRID ⭐         │ RECOMMENDED: Layer multiple levels                │
│ (Edge + Gateway)   │ Edge: Block DDoS (IP-based, coarse)              │
│                    │ Gateway: Enforce user quotas (fine-grained)       │
└────────────────────┴─────────────────────────────────────────────────────┘
```

## STEP 6: Distributed Implementation Deep Dive

### The Race Condition Problem

```
  WHY you can't use a simple GET-then-SET in distributed systems:

  Time ──────────────────────────────────────────▶

  Gateway 1:                    Gateway 2:
  │ GET counter → 99           │ GET counter → 99
  │ 99 < 100? YES → allow     │ 99 < 100? YES → allow
  │ SET counter → 100          │ SET counter → 100  ← SHOULD BE 101!
  │                             │
  └── BOTH allowed! But limit was 100. We let 101 through!

  AT HIGH CONCURRENCY: This happens CONSTANTLY.
  100 concurrent requests could ALL read "99" and ALL pass.

  SOLUTION: Use ATOMIC operations in Redis.
```

### Redis Lua Script — Atomic Rate Limiting

```lua
  -- Sliding Window Counter (Lua script for Redis)
  -- Runs atomically — NO race conditions!
  
  -- KEYS[1] = rate limit key (e.g., "rate:user:42:current")
  -- KEYS[2] = previous window key (e.g., "rate:user:42:prev")
  -- ARGV[1] = limit (e.g., 100)
  -- ARGV[2] = window size in seconds (e.g., 60)
  -- ARGV[3] = current timestamp
  
  local current_key = KEYS[1]
  local prev_key = KEYS[2]
  local limit = tonumber(ARGV[1])
  local window = tonumber(ARGV[2])
  local now = tonumber(ARGV[3])
  
  -- Get current and previous window counts
  local current_count = tonumber(redis.call("GET", current_key) or "0")
  local prev_count = tonumber(redis.call("GET", prev_key) or "0")
  
  -- Calculate position in current window (0.0 to 1.0)
  local current_window_start = math.floor(now / window) * window
  local position = (now - current_window_start) / window
  
  -- Weighted count (sliding window approximation)
  local weighted_count = prev_count * (1 - position) + current_count
  
  if weighted_count >= limit then
      -- OVER LIMIT: Return remaining = 0
      return {0, limit, math.ceil(current_window_start + window - now)}
  end
  
  -- UNDER LIMIT: Increment and allow
  redis.call("INCR", current_key)
  redis.call("EXPIRE", current_key, window * 2)  -- keep for overlap
  
  local remaining = limit - weighted_count - 1
  return {1, remaining, 0}  -- {allowed, remaining, retry_after}
```

```
  Token Bucket — Simpler Lua Script:

  local key = KEYS[1]
  local rate = tonumber(ARGV[1])       -- tokens per second
  local capacity = tonumber(ARGV[2])   -- max tokens
  local now = tonumber(ARGV[3])        -- current timestamp (ms)
  
  local data = redis.call("HMGET", key, "tokens", "last_refill")
  local tokens = tonumber(data[1]) or capacity
  local last_refill = tonumber(data[2]) or now
  
  -- Refill tokens based on elapsed time
  local elapsed = (now - last_refill) / 1000  -- convert ms to sec
  tokens = math.min(capacity, tokens + elapsed * rate)
  
  if tokens >= 1 then
      tokens = tokens - 1
      redis.call("HMSET", key, "tokens", tokens, "last_refill", now)
      redis.call("EXPIRE", key, capacity / rate * 2)
      return {1, math.floor(tokens)}  -- {allowed, remaining}
  else
      redis.call("HMSET", key, "tokens", tokens, "last_refill", now)
      redis.call("EXPIRE", key, capacity / rate * 2)
      return {0, 0}  -- {rejected, remaining=0}
  end
```

### Horizontal Scaling — Making It Work Across Multiple Servers

```
┌──────────────────────────────────────────────────────────────────────────┐
│              HORIZONTAL SCALING ARCHITECTURE                              │
│                                                                           │
│  THE PROBLEM:                                                            │
│  3 API Gateway instances, each with local counter = BAD!                │
│  User hits Gateway 1: count=33                                           │
│  User hits Gateway 2: count=33                                           │
│  User hits Gateway 3: count=34                                           │
│  Total: 100 requests, but each gateway thinks only 33-34!               │
│                                                                           │
│  THE SOLUTION: Centralized state in Redis                                │
│                                                                           │
│  ┌────────────┐  ┌────────────┐  ┌────────────┐                        │
│  │ Gateway 1  │  │ Gateway 2  │  │ Gateway 3  │                        │
│  │ (stateless)│  │ (stateless)│  │ (stateless)│                        │
│  └──────┬─────┘  └──────┬─────┘  └──────┬─────┘                        │
│         │               │               │                                │
│         └───────────────┼───────────────┘                                │
│                         │                                                 │
│                  ┌──────▼──────┐                                         │
│                  │Redis Cluster│  ← Single source of truth              │
│                  │ (3 nodes,   │     Lua scripts = atomic               │
│                  │  Multi-AZ)  │     Sub-ms latency                     │
│                  └─────────────┘                                         │
│                                                                           │
│  SCALING THE REDIS LAYER:                                                │
│  ├── < 100K QPS: Single Redis primary + replica                         │
│  ├── < 500K QPS: Redis Cluster (3-6 shards)                            │
│  ├── < 2M QPS: Redis Cluster + local cache (write-behind)              │
│  └── > 2M QPS: Edge rate limiting (CDN/WAF) + Redis for user-level    │
│                                                                           │
│  LOCAL CACHE OPTIMIZATION (for extreme scale):                           │
│  Each gateway keeps a LOCAL token count:                                 │
│  ├── Locally allow up to 10% of limit without Redis call               │
│  ├── Periodically sync with Redis (every 100ms)                         │
│  ├── Reduces Redis calls by 90%                                         │
│  └── Trade-off: ~10% accuracy reduction (acceptable for soft limits)   │
└──────────────────────────────────────────────────────────────────────────┘
```

### Failure Modes — What Happens When Things Break

```
┌──────────────────────────────────────────────────────────────────────────┐
│              FAILURE MODE ANALYSIS                                         │
│                                                                           │
│  SCENARIO 1: Redis is DOWN                                               │
│  ├── Option A: FAIL-OPEN (allow all requests through) ⭐               │
│  │   ✅ Service stays available                                          │
│  │   ❌ No rate limiting for duration of outage                         │
│  │   → RECOMMENDED for most services                                    │
│  ├── Option B: FAIL-CLOSED (reject all requests)                        │
│  │   ✅ Strict enforcement maintained                                    │
│  │   ❌ Service becomes unavailable — self-inflicted outage!            │
│  │   → Only for security-critical endpoints (login brute force)        │
│  └── Option C: FALL BACK to local in-memory counter                     │
│      ✅ Approximate limiting continues                                   │
│      ❌ Per-server limits, not global (can be bypassed)                 │
│      → Good middle ground                                               │
│                                                                           │
│  SCENARIO 2: Redis is SLOW (degraded)                                    │
│  ├── Set aggressive timeout (50ms max for rate limit check)             │
│  ├── If timeout → treat as FAIL-OPEN                                    │
│  └── Monitor: Alert on Redis p99 > 5ms                                  │
│                                                                           │
│  SCENARIO 3: One gateway instance is overloaded                          │
│  ├── Rate limiter protects backend, but gateway itself may OOM          │
│  ├── Solution: Auto-scaling group + health checks                       │
│  └── Load shedding: Drop connections when CPU > 80%                     │
│                                                                           │
│  SCENARIO 4: Clock skew between gateways                                │
│  ├── Different servers have slightly different clocks                    │
│  ├── Window boundaries may differ by milliseconds                       │
│  ├── Solution: Use REDIS time (Redis TIME command) not local time      │
│  └── Or: Use NTP-synced servers (< 1ms skew in same region)           │
└──────────────────────────────────────────────────────────────────────────┘
```

---

*Continue to [Part 4: AWS Architecture & Interview Follow-ups →](chapter_11_design_rate_limiter_part4.md)*
