# Chapter 5: Caching & CDN Deep Dive

> *"There are only two hard things in CS: cache invalidation and naming things." — Phil Karlton*

---

## 5.1 Caching Strategies

```
  CACHE-ASIDE (Lazy Loading) ⭐ Most Common:
  ┌──────────────────────────────────────────────────────────────────┐
  │  READ:                                                           │
  │  1. App checks cache → HIT? Return cached data                 │
  │  2. MISS? → Query database → Store in cache → Return           │
  │                                                                   │
  │  WRITE:                                                           │
  │  1. Write to database                                            │
  │  2. INVALIDATE cache (delete the key)                           │
  │  3. Next read will repopulate cache                             │
  │                                                                   │
  │  ✅ Only caches data that's actually requested                  │
  │  ✅ Cache failure doesn't break reads (falls back to DB)       │
  │  ❌ Cache miss = slow (DB query + cache write)                 │
  │  ❌ Stale data if DB updated without cache invalidation        │
  └──────────────────────────────────────────────────────────────────┘

  WRITE-THROUGH:
  ┌──────────────────────────────────────────────────────────────────┐
  │  WRITE: Update cache AND database simultaneously                │
  │  READ:  Always read from cache (always fresh!)                  │
  │                                                                   │
  │  ✅ Cache is always consistent with DB                          │
  │  ❌ Write latency doubled (cache + DB write)                   │
  │  ❌ Caches data that may never be read (waste)                 │
  │  Use: Session store, user profile cache                         │
  └──────────────────────────────────────────────────────────────────┘

  WRITE-BEHIND (Write-Back):
  ┌──────────────────────────────────────────────────────────────────┐
  │  WRITE: Update cache immediately. Async write to DB later.      │
  │  READ:  Read from cache (always fast!)                          │
  │                                                                   │
  │  ✅ Fastest write latency (return before DB write)             │
  │  ✅ Can batch multiple writes into one DB call                 │
  │  ❌ DATA LOSS RISK if cache dies before DB write!              │
  │  Use: Write-heavy with acceptable loss (view counts, analytics)│
  └──────────────────────────────────────────────────────────────────┘
```

## 5.2 Cache Problems & Solutions

```
  CACHE STAMPEDE (Thundering Herd):
  Popular key expires → 10,000 requests simultaneously hit DB → DB dies

  SOLUTIONS:
  1. Mutex lock: First request acquires lock, rebuilds cache. Others wait.
  2. Jittered TTL: TTL = 300s + random(0, 60s). Keys expire at different times.
  3. Early refresh: Refresh when TTL < 20% remaining (probabilistic).
  4. Request coalescing (singleflight): Deduplicate concurrent requests.

  CACHE PENETRATION:
  Querying keys that DON'T EXIST → every request hits DB (cache always misses)
  Attack: Query random UUIDs → bypass cache entirely → overload DB

  SOLUTIONS:
  1. Bloom filter: Check "does this key potentially exist?" before DB query.
  2. Cache null values: Store "key → NULL" with short TTL (30s).
  3. Input validation: Reject invalid key formats before checking cache.

  CACHE AVALANCHE:
  Many keys expire at SAME TIME → massive DB load

  SOLUTIONS:
  1. Jittered TTL: Never set same TTL for bulk-loaded data
  2. Redis Cluster: Distribute load across shards
  3. Circuit breaker: Protect DB when cache is rebuilding
```

## 5.3 Multi-Tier Caching & CDN Architecture

```
  CACHING LAYERS (from closest to farthest from user):
  ┌──────────────────────────────────────────────────────────────────┐
  │  L1: Browser Cache                                               │
  │      Cache-Control: public, max-age=31536000, immutable         │
  │      For: Versioned static files (app.abc123.js)                │
  │                                                                   │
  │  L2: CDN Edge (CloudFront / Cloudflare)                         │
  │      Caches static + some dynamic content at 200+ global PoPs  │
  │      For: Images, CSS, JS, API responses with cache headers    │
  │                                                                   │
  │  L3: Application Cache (Redis / Memcached)                      │
  │      Shared across app servers, sub-ms latency                  │
  │      For: DB query results, computed data, sessions             │
  │                                                                   │
  │  L4: Database Query Cache / Buffer Pool                         │
  │      PostgreSQL shared_buffers, MySQL buffer pool               │
  │      For: Hot pages, frequently accessed rows                   │
  │                                                                   │
  │  L5: OS Page Cache                                               │
  │      Linux kernel caches disk reads in RAM                      │
  │      For: Everything — transparent to application               │
  └──────────────────────────────────────────────────────────────────┘

  CDN ARCHITECTURE:
  User in Tokyo → CloudFront edge in Tokyo (10ms) ✅
  vs
  User in Tokyo → Origin server in US-East (200ms) ❌

  CDN serves: Static files, images, videos, even API responses
  Cache key: URL + headers (Vary: Accept-Encoding, Accept-Language)
  Invalidation: TTL expiry or explicit purge via API

  REDIS EVICTION POLICIES:
  ├── allkeys-lru: Evict least recently used (most common) ⭐
  ├── volatile-lru: LRU only on keys with TTL set
  ├── allkeys-lfu: Evict least frequently used (better for skewed access)
  ├── volatile-ttl: Evict keys with shortest TTL first
  └── noeviction: Return error when memory full (for critical data)
```

---

**Next Chapter**: [Chapter 6: Message Queues & Event Streaming →](chapter_06_message_queues.md)
