# Chapter 5: Caching, CDNs & Performance

> *"There are only two hard things in Computer Science: cache invalidation and naming things." — Phil Karlton*

---

## 5.1 The Caching Hierarchy

```
  Where to cache — from closest to user to farthest:

  ┌─────────────────────────────────────────────────────────────────────┐
  │  1. BROWSER CACHE       ~0ms    HTTP Cache-Control headers         │
  │     ↓                                                              │
  │  2. CDN CACHE           ~10ms   Cloudflare, CloudFront (edge nodes)│
  │     ↓                                                              │
  │  3. API GATEWAY CACHE   ~5ms    NGINX, Kong response cache         │
  │     ↓                                                              │
  │  4. APPLICATION CACHE   ~1-5ms  Redis, Memcached (in-memory)       │
  │     ↓                                                              │
  │  5. DATABASE CACHE      ~10ms   Query cache, buffer pool           │
  │     ↓                                                              │
  │  6. DISK (no cache)     ~10ms+  Actual database query              │
  └─────────────────────────────────────────────────────────────────────┘

  RULE: Cache as CLOSE to the user as possible.
  Each hop you eliminate saves latency.
```

## 5.2 Caching Strategies

### Cache-Aside (Lazy Loading) — Most Common

```
  Application manages the cache explicitly:

  READ:
  ┌────────┐   1. Get from cache    ┌────────┐
  │  App   │───────────────────────▶│ Cache  │
  │        │◀──── 2. Cache HIT ─────│(Redis) │  → Return data ✅
  └────────┘     or Cache MISS      └────────┘
       │
       │ 3. On MISS: query database
       ▼
  ┌────────┐
  │   DB   │
  │        │──── 4. Return data
  └────────┘
       │
  App: 5. Store result in cache (with TTL)
       6. Return data to client

  WRITE:
  App → Write to DB → Invalidate/delete cache entry
  (Next read fills cache again)

  ✅ Only cache what's actually read (no wasted space)
  ✅ Cache failure doesn't break the system (falls back to DB)
  ❌ Cache miss = slower (DB query + cache write)
  ❌ Stale data possible (between DB write and cache invalidation)
  ❌ Cache stampede on popular keys expiring simultaneously
```

### Read-Through

```
  Cache manages DB reads automatically:

  ┌────────┐   1. Request   ┌────────┐   2. On MISS  ┌────────┐
  │  App   │───────────────▶│ Cache  │───────────────▶│   DB   │
  │        │◀── 4. Data ────│(Redis) │◀── 3. Data ───│        │
  └────────┘                └────────┘                └────────┘

  Cache transparently loads from DB on misses.
  App never talks to DB directly for reads.

  ✅ Simpler application code
  ❌ First request always slow (cache miss)
  ❌ Requires cache library that supports DB integration
```

### Write-Through

```
  Every write goes through cache:

  ┌────────┐  1. Write  ┌────────┐  2. Write  ┌────────┐
  │  App   │───────────▶│ Cache  │───────────▶│   DB   │
  │        │◀── ACK ────│        │◀── ACK ────│        │
  └────────┘            └────────┘            └────────┘

  Cache and DB are ALWAYS in sync (for writes).

  ✅ Strong consistency between cache and DB
  ✅ Reads are always fast (cache is up-to-date)
  ❌ Higher write latency (2 writes: cache + DB)
  ❌ Caches data that may never be read
```

### Write-Behind (Write-Back)

```
  Writes go to cache first, DB is updated asynchronously:

  ┌────────┐  1. Write  ┌────────┐
  │  App   │───────────▶│ Cache  │──── ACK immediately!
  │        │◀── ACK ────│        │
  └────────┘            └────┬───┘
                             │  2. Async flush to DB
                             │  (batch, after delay)
                             ▼
                        ┌────────┐
                        │   DB   │
                        └────────┘

  ✅ Very fast writes (just memory)
  ✅ Can batch DB writes (fewer I/O operations)
  ❌ DATA LOSS RISK if cache crashes before flushing to DB!
  ❌ Complex implementation
  
  USE: Write-heavy workloads where some data loss is acceptable
       (analytics, logging, metrics)
```

## 5.3 Cache Eviction Policies

```
┌──────────────┬─────────────────────────────────────────────────────┐
│ Policy       │ Description                                         │
├──────────────┼─────────────────────────────────────────────────────┤
│ LRU          │ Least Recently Used — evict oldest accessed item    │
│              │ ✅ Most common, works well for most workloads       │
├──────────────┼─────────────────────────────────────────────────────┤
│ LFU          │ Least Frequently Used — evict least-access-count   │
│              │ ✅ Better for skewed access patterns               │
├──────────────┼─────────────────────────────────────────────────────┤
│ FIFO         │ First In First Out — evict oldest inserted item    │
│              │ ✅ Simplest, fair, predictable                      │
├──────────────┼─────────────────────────────────────────────────────┤
│ TTL          │ Time To Live — expire after X seconds              │
│              │ ✅ Guarantees freshness, simple                     │
├──────────────┼─────────────────────────────────────────────────────┤
│ Random       │ Evict random entry                                  │
│              │ ✅ O(1), surprisingly effective                     │
└──────────────┴─────────────────────────────────────────────────────┘
```

## 5.4 Cache Problems & Solutions

```
  CACHE STAMPEDE / THUNDERING HERD:
  ┌─────────────────────────────────────────────────────────────┐
  │ Scenario: A popular cache key expires.                      │
  │ 10,000 requests simultaneously find cache MISS.            │
  │ All 10,000 hit the database → DB overwhelmed → crash!     │
  │                                                             │
  │ Solutions:                                                   │
  │ 1. Locking: First request acquires lock, others wait       │
  │ 2. Early refresh: Refresh cache BEFORE TTL expires         │
  │ 3. Jittered TTL: Add random offset to TTL (TTL ± 30s)     │
  │ 4. Request coalescing: Deduplicate identical concurrent    │
  │    requests (singleflight pattern in Go)                   │
  └─────────────────────────────────────────────────────────────┘

  CACHE PENETRATION:
  ┌─────────────────────────────────────────────────────────────┐
  │ Scenario: Requests for keys that DON'T EXIST in DB.        │
  │ Every request = cache miss → DB query → no data → repeat  │
  │ Attacker can exploit this with non-existent IDs.           │
  │                                                             │
  │ Solutions:                                                   │
  │ 1. Cache "null" values (with short TTL)                    │
  │ 2. Bloom filter: Check if key MIGHT exist before querying  │
  │    (false positives OK, no false negatives)                │
  └─────────────────────────────────────────────────────────────┘

  CACHE INVALIDATION (The Hard Problem):
  ┌─────────────────────────────────────────────────────────────┐
  │ When data changes, how do you update the cache?            │
  │                                                             │
  │ Strategies:                                                 │
  │ 1. TTL-based: Let cache expire naturally                   │
  │    ✅ Simple  ❌ Stale for TTL duration                    │
  │                                                             │
  │ 2. Event-driven: Publish event on DB change, invalidate    │
  │    ✅ Near real-time  ❌ Complex infrastructure             │
  │                                                             │
  │ 3. Write-through: Update cache on every write              │
  │    ✅ Always fresh  ❌ Higher write latency                 │
  └─────────────────────────────────────────────────────────────┘
```

## 5.5 CDN Architecture

```
  Content Delivery Network: Cache content at EDGE servers worldwide.

  Without CDN:
  User (Tokyo) ──── 200ms ────▶ Origin Server (US-East) ──── 200ms ────▶ Response
  Total: ~400ms round-trip

  With CDN:
  User (Tokyo) ──── 10ms ────▶ CDN Edge (Tokyo) ──── 10ms ────▶ Response (cached!)
  Total: ~20ms round-trip  (20x faster!)

  ┌─────────────────────────────────────────────────────────────────┐
  │                  CDN ARCHITECTURE                                │
  │                                                                  │
  │            ┌──── Edge (Tokyo)                                   │
  │            │     User requests → Edge has cached copy? → Return │
  │            │     No? → Fetch from origin → Cache → Return       │
  │            │                                                     │
  │  Origin ───┼──── Edge (London)                                  │
  │  Server    │                                                     │
  │  (US-East) ├──── Edge (Mumbai)                                  │
  │            │                                                     │
  │            └──── Edge (São Paulo)                                │
  │                                                                  │
  │  WHAT TO CACHE ON CDN:                                          │
  │  ✅ Static assets (JS, CSS, images, fonts, videos)             │
  │  ✅ API responses that rarely change (product catalog)          │
  │  ❌ User-specific data (my_profile, my_orders)                 │
  │  ❌ Real-time data (stock prices, live scores)                 │
  │                                                                  │
  │  Popular CDNs: Cloudflare, AWS CloudFront, Akamai, Fastly      │
  └─────────────────────────────────────────────────────────────────┘
```

---

**Next Chapter**: [Chapter 6: Message Queues & Event Streaming →](chapter_06_message_queues.md)
