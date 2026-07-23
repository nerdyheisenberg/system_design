# Chapter 12: Design a URL Shortener (TinyURL / Bit.ly)

> *Full interview walkthrough — 7-step format*

---

## STEP 1: Requirements

```
  FUNCTIONAL:
  ✅ Given a long URL → generate short URL (https://tiny.url/abc123)
  ✅ Redirect: short URL → original long URL (HTTP 301/302)
  ✅ Optional: custom aliases (/my-promo), expiration, analytics
  
  NON-FUNCTIONAL:
  ✅ 100M URLs created/day, 10:1 read:write ratio → 1B reads/day
  ✅ Short URL as SHORT as possible (7 chars ideal)
  ✅ Low latency redirect (< 50ms p99)
  ✅ High availability (99.99% — URL redirect should never fail)
  ✅ URLs not guessable (security)
```

## STEP 2: Estimation

```
  Write: 100M/day ÷ 86,400 ≈ 1,160 QPS (peak: ~3,500)
  Read:  1B/day ÷ 86,400 ≈ 11,600 QPS (peak: ~35,000)
  
  Storage (5 years):
  100M/day × 365 × 5 = 182.5 billion URLs
  Each record: ~500 bytes → 182.5B × 500 = ~91 TB
  
  URL space: 7 chars of [a-zA-Z0-9] = 62^7 = 3.5 trillion combinations
  182.5B URLs << 3.5T → 7 chars is MORE than enough ✅
  
  Cache (80/20 rule): 20% of URLs get 80% of reads
  Hot URLs per day: 1B × 20% = 200M URLs × 500 bytes = ~100 GB Redis
```

## STEP 3: API Design

```
  POST /api/v1/shorten
  Body: {"long_url": "https://...", "custom_alias": "my-link", "ttl_days": 30}
  Response: {"short_url": "https://tiny.url/abc123", "expires_at": "..."}

  GET /{short_code}  →  HTTP 301/302 redirect to original URL

  301 vs 302 TRADE-OFF:
  ├── 301 (Permanent): Browser caches redirect. Fewer server hits. ❌ No analytics!
  └── 302 (Temporary): Browser always hits server. ✅ Analytics tracking per click!
  → Use 302 if you need click analytics (most do). 301 if pure redirect.
```

## STEP 4: Data Model

```
  TABLE: urls
  ├── id:          BIGINT (primary key, auto-increment)
  ├── short_code:  VARCHAR(7), UNIQUE INDEX ← main lookup key
  ├── long_url:    VARCHAR(2048)
  ├── user_id:     BIGINT (nullable, for registered users)
  ├── created_at:  TIMESTAMP
  ├── expires_at:  TIMESTAMP (nullable)
  └── click_count: BIGINT DEFAULT 0 (or separate analytics table)

  Why SQL? Simple schema, strong consistency for uniqueness.
  Alternative: DynamoDB with short_code as partition key (infinite scale).
```

## STEP 5: High-Level Architecture

```
  ┌────────┐   ┌──────────┐   ┌─────────────┐   ┌──────────┐
  │ Client │──▶│ API GW   │──▶│ URL Service │──▶│ DB       │
  │        │   │ (Rate    │   │ (create +   │   │(Postgres/│
  │        │   │  Limit)  │   │  redirect)  │   │ DynamoDB)│
  └────────┘   └──────────┘   └──────┬──────┘   └──────────┘
                                      │
                               ┌──────▼──────┐
                               │    Redis    │
                               │  (read      │
                               │   cache)    │
                               └─────────────┘
```

## STEP 6: Deep Dive — ID Generation

```
  APPROACH 1: Base62 Encoding of Auto-Increment ID
  ID = 123456789 → Base62 → "8m0Kx" (5 chars)
  ✅ Simple, guaranteed unique
  ❌ Sequential → predictable/guessable
  ❌ Single point of failure (auto-increment source)

  APPROACH 2: MD5/SHA256 Hash → Take first 7 chars
  hash("https://google.com") → "d4c3b2a" (first 7 of MD5)
  ✅ Same URL → same short code (dedup built-in)
  ❌ Collision risk! Must handle collisions (check + retry)

  APPROACH 3: Pre-generated IDs (ID Service) ⭐
  ┌─────────────────────────────────────────────────────────┐
  │  ID Generation Service (Snowflake-like or UUID)         │
  │  Pre-generates batches of unique 7-char codes           │
  │  ├── Service 1 gets batch: [abc0001 to abc1000]        │
  │  ├── Service 2 gets batch: [abc1001 to abc2000]        │
  │  └── No coordination needed! Each server has own range │
  └─────────────────────────────────────────────────────────┘
  ✅ No collisions, no coordination, horizontally scalable
  
  APPROACH 4: Snowflake ID → Base62
  41-bit timestamp + 10-bit worker ID + 12-bit sequence
  → Unique 64-bit integer → Base62 → 7 char string
  ✅ Time-sortable, distributed, unique
  Used by: Twitter, Discord (Snowflake IDs)
```

## STEP 7: Trade-offs & Follow-ups

```
  Q: "How do you handle abuse?" (spam URLs, phishing)
  A: URL safety check via Google Safe Browsing API before shortening.
     Rate limit creation. Flag suspicious patterns. Manual review queue.

  Q: "How do you handle expiration?"
  A: Background job (every 5 min) scans expired URLs → soft delete.
     Or: TTL on Redis cache + lazy check on redirect.

  Q: "Analytics at scale?"
  A: Log each click to Kafka → batch process to ClickHouse.
     Real-time: Redis HyperLogLog for unique visitor count (12KB per URL!).
```

---

**Next Chapter**: [Chapter 13: Design a Chat System →](chapter_13_design_chat_system.md)
