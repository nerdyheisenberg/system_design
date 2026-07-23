# Chapter 11: Design an API Rate Limiter (Part 2)

## STEP 4: Rate Limiting Algorithms — Complete Deep Dive

### Algorithm 1: Token Bucket ⭐ (Industry Standard)

```
  Used by: AWS API Gateway, Stripe, GitHub, Google Cloud

  MECHANISM:
  ┌─────────────────────────────────────────────────────────────────┐
  │                    TOKEN BUCKET                                   │
  │                                                                   │
  │  ┌──────────────────────────────┐                                │
  │  │         Bucket               │  Capacity: 10 tokens           │
  │  │  ● ● ● ● ● ● ● ○ ○ ○      │  Refill rate: 1 token/sec     │
  │  │  (7 tokens available)        │                                │
  │  └──────────────┬───────────────┘                                │
  │                 │                                                 │
  │  Tokens added at constant rate ──────▶ 1 per second              │
  │  (even if bucket is full, extras are DISCARDED)                  │
  │                                                                   │
  │  Request arrives:                                                 │
  │  ├── Tokens ≥ 1? → Consume 1 token → ALLOW ✅                  │
  │  └── Tokens = 0? → REJECT (429) ❌                              │
  │                                                                   │
  │  TWO KEY PARAMETERS:                                              │
  │  ├── Rate (refill rate): steady-state throughput                 │
  │  │   "How fast the bucket refills" = long-term average RPS      │
  │  └── Burst (bucket capacity): maximum burst size                 │
  │      "How many tokens can accumulate" = max instantaneous burst  │
  └─────────────────────────────────────────────────────────────────┘

  BURST vs STEADY-STATE BEHAVIOR:
  ┌─────────────────────────────────────────────────────────────────┐
  │  Settings: Rate = 10 tokens/sec, Burst = 20 tokens              │
  │                                                                   │
  │  Scenario 1: User idle for 2 seconds, then bursts               │
  │  ├── After 2 sec idle: bucket = 20 tokens (capped at capacity) │
  │  ├── User sends 15 requests at once: ALL PASS (15 ≤ 20) ✅    │
  │  ├── Bucket now: 5 tokens remaining                             │
  │  ├── User sends 8 more immediately: 5 pass, 3 rejected         │
  │  └── User must wait for refill (10/sec) to continue            │
  │                                                                   │
  │  Scenario 2: Steady stream at rate                               │
  │  ├── User sends exactly 10 req/sec continuously                 │
  │  ├── Bucket stays at 0-1 tokens (refills as fast as consumed)  │
  │  └── Sustainable indefinitely ✅                                │
  │                                                                   │
  │  Scenario 3: Spike above rate                                    │
  │  ├── User sends 15 req/sec continuously                         │
  │  ├── Deficit: 5 tokens/sec more than refill                     │
  │  ├── Bucket drains in: 20 / 5 = 4 seconds                     │
  │  └── After 4 sec: throttled until rate drops below 10/sec      │
  │                                                                   │
  │  ⚡ WHY THIS MATTERS:                                            │
  │  Burst capacity handles legitimate spikes (page load, app open) │
  │  without penalizing users, while rate prevents sustained abuse. │
  └─────────────────────────────────────────────────────────────────┘

  IMPLEMENTATION (Python):
  
  import time
  
  class TokenBucket:
      def __init__(self, rate: float, capacity: int):
          self.rate = rate            # tokens per second
          self.capacity = capacity    # max tokens
          self.tokens = capacity      # start full
          self.last_refill = time.monotonic()
      
      def allow_request(self) -> bool:
          now = time.monotonic()
          elapsed = now - self.last_refill
          
          # Refill tokens based on elapsed time
          self.tokens = min(
              self.capacity,
              self.tokens + elapsed * self.rate
          )
          self.last_refill = now
          
          if self.tokens >= 1:
              self.tokens -= 1
              return True   # ALLOWED
          return False      # REJECTED (429)

  MEMORY: Only 2 values per bucket — tokens count + timestamp
  ⚡ O(1) per check, O(1) memory per client — IDEAL!
  
  ✅ PROS:
  ├── Allows controlled bursts (real-world traffic is bursty)
  ├── Memory efficient (just 2 numbers per user)
  ├── Industry standard (AWS, Stripe, GitHub all use this)
  └── Easy to understand and implement

  ❌ CONS:
  ├── Two parameters to tune (rate + burst) — can be confusing
  └── Race conditions in distributed setting (need atomic operations)
```

### Algorithm 2: Leaky Bucket

```
  MECHANISM: Requests enter a FIFO queue (bucket). Processed at FIXED rate.

  ┌─────────────────────────────────────────────────────────────────┐
  │                    LEAKY BUCKET                                   │
  │                                                                   │
  │  Requests arrive (variable rate):                                │
  │  ──▶ ──▶ ──▶──▶──▶ ──▶                                         │
  │       │                                                          │
  │  ┌────▼────────────────────┐                                    │
  │  │  Queue (bucket)          │  Max queue size: 10               │
  │  │  [req][req][req][req]    │                                    │
  │  └────────────┬─────────────┘                                   │
  │               │                                                  │
  │          ┌────▼─────┐                                            │
  │          │ Process  │  Fixed outflow rate: 5 req/sec            │
  │          │ at fixed │  (constant, smooth output)                │
  │          │ rate     │                                             │
  │          └──────────┘                                            │
  │                                                                   │
  │  If queue is FULL → new request REJECTED (429)                  │
  │  Requests are processed FIFO at constant rate                   │
  │                                                                   │
  │  KEY DIFFERENCE FROM TOKEN BUCKET:                               │
  │  Token Bucket: Output rate can BURST up to capacity             │
  │  Leaky Bucket: Output rate is ALWAYS constant                   │
  └─────────────────────────────────────────────────────────────────┘

  ✅ PROS:
  ├── Smooths out traffic — no bursts hit your backend
  ├── Constant processing rate — easy capacity planning
  └── Simple to implement

  ❌ CONS:
  ├── Burst of requests must wait in queue — adds LATENCY
  ├── If queue fills during burst, new requests are dropped
  ├── Recent requests may be dropped while old ones process (unfair)
  └── Not ideal for bursty clients (web apps, mobile)

  BEST FOR: APIs where backend MUST process at fixed rate
  Example: Payment processing, database write pipeline
```

### Algorithm 3: Fixed Window Counter

```
  MECHANISM: Divide time into fixed windows. Count requests per window.

  ┌─────────────────────────────────────────────────────────────────┐
  │                 FIXED WINDOW COUNTER                              │
  │                                                                   │
  │  Window: 1 minute, Limit: 100 requests                          │
  │                                                                   │
  │  Timeline:                                                        │
  │  ├── 00:00-01:00 │ counter = 78  │ OK ✅                       │
  │  ├── 01:00-02:00 │ counter = 100 │ AT LIMIT ⚠️                │
  │  ├── 02:00-03:00 │ counter = 45  │ OK ✅                       │
  │  └── Each new window → counter resets to 0                      │
  │                                                                   │
  │  Redis implementation:                                            │
  │  INCR "rate:{user_id}:{window_start}"                           │
  │  EXPIRE "rate:{user_id}:{window_start}" 60                     │
  │  if result > limit → REJECT (429)                                │
  │                                                                   │
  │  ⚡ THE BOUNDARY PROBLEM:                                        │
  │                                                                   │
  │  Limit: 100 req/min                                              │
  │                                                                   │
  │  Window 1: 00:00─────────01:00  │  Window 2: 01:00─────────02:00│
  │                     ▲                 ▲                           │
  │                     │                 │                           │
  │              90 requests        90 requests                      │
  │              at 00:59           at 01:01                          │
  │                     └─── 2-second window: 180 requests! ───┘    │
  │                                                                   │
  │  User sent 180 requests in ~2 seconds while limit is 100/min!  │
  │  Both windows individually under 100, but the BOUNDARY allows   │
  │  nearly 2x the intended rate!                                    │
  └─────────────────────────────────────────────────────────────────┘

  ✅ PROS:
  ├── Simplest to implement (one counter + TTL in Redis)
  ├── Memory efficient (one counter per user per window)
  └── Easy to understand and explain

  ❌ CONS:
  ├── Boundary spike problem — can allow 2x limit at window edges
  └── Not suitable when strict accuracy is required

  BEST FOR: Simple quotas where boundary spikes are acceptable
  Example: "Max 1000 API calls per day" (daily window, boundary = midnight)
```

### Algorithm 4: Sliding Window Log

```
  MECHANISM: Keep a LOG of timestamps. Count entries in sliding window.

  ┌─────────────────────────────────────────────────────────────────┐
  │               SLIDING WINDOW LOG                                  │
  │                                                                   │
  │  Window: 1 minute, Limit: 5 requests                            │
  │                                                                   │
  │  Timeline ───────────────────────────────────────────▶           │
  │                                                                   │
  │  Stored timestamps (Redis Sorted Set):                           │
  │  ZADD rate:{user_id} {timestamp} {timestamp}                    │
  │                                                                   │
  │  At T=1:10, window is [0:10 to 1:10]:                           │
  │  Entries: [0:15, 0:30, 0:45, 0:55, 1:05] = 5 entries           │
  │                                                                   │
  │  New request at 1:10:                                            │
  │  1. ZREMRANGEBYSCORE — remove entries before 0:10 (outside win) │
  │  2. ZCARD — count remaining = 5                                 │
  │  3. 5 ≥ limit(5) → REJECT ❌                                   │
  │                                                                   │
  │  At T=1:16, window is [0:16 to 1:16]:                           │
  │  Entries: [0:30, 0:45, 0:55, 1:05] = 4 entries                 │
  │  4 < limit(5) → ALLOW ✅, add 1:16 to sorted set              │
  └─────────────────────────────────────────────────────────────────┘

  ✅ PROS:
  ├── Most ACCURATE — perfect sliding window, no boundary problem
  └── Exact count of requests in any rolling window

  ❌ CONS:
  ├── Memory HEAVY — stores every request timestamp
  │   At 100 req/min: 100 × 8 bytes = 800 bytes per user
  │   At 10K users: 8 MB → still OK
  │   At 1M users with 1000 req/min: 8 GB → gets expensive!
  └── More Redis operations per check (ZREMRANGEBYSCORE + ZCARD + ZADD)

  BEST FOR: When accuracy is critical and user count is moderate
  Example: Financial API rate limiting, premium tier enforcement
```

### Algorithm 5: Sliding Window Counter ⭐ (Best for Interviews)

```
  MECHANISM: Hybrid of Fixed Window + Sliding Window. Best of both worlds!

  ┌─────────────────────────────────────────────────────────────────┐
  │             SLIDING WINDOW COUNTER                                │
  │                                                                   │
  │  Combine TWO fixed windows with weighted average:                │
  │                                                                   │
  │  Previous window (0:00-1:00): 84 requests                       │
  │  Current window  (1:00-2:00): 36 requests (so far)              │
  │                                                                   │
  │  At time 1:15 (25% into current window):                        │
  │                                                                   │
  │  ├── prev_window_weight = 1 - 0.25 = 0.75 (75% overlap)       │
  │  ├── curr_window_weight = 1.0 (full current window)            │
  │  │                                                               │
  │  │  Estimated count = prev_count × prev_weight + curr_count    │
  │  │                  = 84 × 0.75 + 36                            │
  │  │                  = 63 + 36 = 99                               │
  │  │                                                               │
  │  │  If limit = 100 → 99 < 100 → ALLOW ✅                      │
  │  └── Next request: 100 ≥ 100 → REJECT ❌                       │
  │                                                                   │
  │  WHY IT WORKS:                                                    │
  │  As time progresses through the current window,                  │
  │  the previous window's influence DECREASES linearly.             │
  │  This approximates a true sliding window!                        │
  │                                                                   │
  │  At 1:00 → prev weight = 100%, curr weight = 100%               │
  │  At 1:15 → prev weight = 75%,  curr weight = 100%               │
  │  At 1:30 → prev weight = 50%,  curr weight = 100%               │
  │  At 1:45 → prev weight = 25%,  curr weight = 100%               │
  │  At 2:00 → prev weight = 0%,   curr weight = 100% (new window) │
  └─────────────────────────────────────────────────────────────────┘

  MEMORY: Only 2 counters per user (previous + current window)
  ACCURACY: Within 0.003% of true sliding window (Cloudflare's data)

  ✅ PROS:
  ├── Near-perfect accuracy (eliminates boundary spike problem)
  ├── Memory efficient (just 2 counters — 16 bytes per user)
  ├── Fast (O(1) computation per check)
  └── Used by Cloudflare for billions of requests/day

  ❌ CONS:
  └── Assumes uniform request distribution in previous window
      (in practice, this approximation is excellent)

  ⚡ INTERVIEW TIP: This is the algorithm to recommend!
     "I'd use the sliding window counter because it gives near-perfect
      accuracy with O(1) memory and computation. It's what Cloudflare
      uses in production for billions of requests."
```

### Algorithm Comparison Table (Interview Quick Reference)

```
┌──────────────────────┬────────────┬──────────┬───────────┬──────────────┐
│ Algorithm            │ Memory     │ Accuracy │ Burst OK? │ Best For     │
├──────────────────────┼────────────┼──────────┼───────────┼──────────────┤
│ Token Bucket         │ O(1)       │ N/A*     │ ✅ Yes   │ API Gateway  │
│                      │ 16 bytes   │          │           │ (AWS, Stripe)│
├──────────────────────┼────────────┼──────────┼───────────┼──────────────┤
│ Leaky Bucket         │ O(N) queue │ Perfect  │ ❌ No    │ Smoothing    │
│                      │            │          │ (queued)  │ (payments)   │
├──────────────────────┼────────────┼──────────┼───────────┼──────────────┤
│ Fixed Window         │ O(1)       │ ~2x edge │ ✅ Yes   │ Simple daily │
│                      │ 8 bytes    │          │           │ quotas       │
├──────────────────────┼────────────┼──────────┼───────────┼──────────────┤
│ Sliding Window Log   │ O(N) per   │ Perfect  │ ✅ Yes   │ Financial    │
│                      │ user       │          │           │ APIs         │
├──────────────────────┼────────────┼──────────┼───────────┼──────────────┤
│ Sliding Window       │ O(1)       │ ~99.997% │ ✅ Yes   │ Production   │
│ Counter ⭐           │ 16 bytes   │          │           │ (Cloudflare) │
└──────────────────────┴────────────┴──────────┴───────────┴──────────────┘

  * Token Bucket doesn't have "accuracy" — it controls RATE, not COUNT.
    The others control request COUNT within a time window.
```

---

*Continue to [Part 3: Architecture & Distributed Implementation →](chapter_11_design_rate_limiter_part3.md)*
