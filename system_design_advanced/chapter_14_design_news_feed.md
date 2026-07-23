# Chapter 14: Design a News Feed (Twitter / Instagram)

> *Full interview walkthrough — 7-step format*

---

## STEP 1: Requirements

```
  FUNCTIONAL:
  ✅ Create posts (text, images, videos)
  ✅ Follow/unfollow users
  ✅ News feed: chronological + ranked posts from followed users
  ✅ Like, comment, share posts

  NON-FUNCTIONAL:
  ✅ 300M DAU, each checks feed 5 times/day
  ✅ Feed load < 300ms p99
  ✅ New post visible in followers' feeds within 5 seconds
  ✅ High availability (99.99%)
```

## STEP 2: Estimation

```
  Feed reads: 300M × 5 = 1.5B/day → 17,400 QPS (peak: ~52K)
  Post writes: 300M × 0.5 = 150M/day → 1,740 QPS
  READ:WRITE = 10:1 → READ-HEAVY system → cache aggressively!
```

## STEP 3: The Core Design Problem — Fan-Out Strategy

```
  FAN-OUT ON WRITE (Push model):
  ┌──────────────────────────────────────────────────────────────────┐
  │  When user POSTS → immediately write to ALL followers' feeds   │
  │                                                                   │
  │  Alice posts → Alice has 200 followers                           │
  │  → Write post to 200 pre-computed feed caches (Redis lists)    │
  │  → Each follower's feed is ready INSTANTLY on load ⚡           │
  │                                                                   │
  │  ✅ Feed read is FAST (pre-computed, just fetch from cache)    │
  │  ❌ CELEBRITY PROBLEM: @taylorswift (95M followers)             │
  │     1 tweet × 95M caches = 95M writes!                         │
  │     At 1μs/write = 95 SECONDS to fan out one tweet!            │
  │  ❌ Wasted work for inactive users who never check their feed  │
  └──────────────────────────────────────────────────────────────────┘

  FAN-OUT ON READ (Pull model):
  ┌──────────────────────────────────────────────────────────────────┐
  │  When user READS feed → query all followed users' posts NOW    │
  │                                                                   │
  │  Bob opens app → Bob follows 500 people                         │
  │  → Query 500 users' posts → merge + sort by time → display    │
  │                                                                   │
  │  ✅ No write amplification (post once, done)                   │
  │  ✅ No wasted work (only compute for active users)             │
  │  ❌ Feed load is SLOW (aggregate 500 queries in real-time)    │
  │  ❌ Spikes when many users open app simultaneously            │
  └──────────────────────────────────────────────────────────────────┘

  HYBRID APPROACH ⭐ (What Twitter actually uses):
  ┌──────────────────────────────────────────────────────────────────┐
  │  Regular users (< 10K followers): Fan-out on WRITE              │
  │  → Their posts are pushed to followers' cached feeds            │
  │                                                                   │
  │  Celebrity users (> 10K followers): Fan-out on READ             │
  │  → Their posts are fetched at read time and merged             │
  │                                                                   │
  │  When Bob opens feed:                                           │
  │  1. Fetch pre-computed feed from Redis (regular users' posts)  │
  │  2. Fetch recent posts from celebrities Bob follows (on-read)  │
  │  3. Merge + rank → display                                      │
  │                                                                   │
  │  ⚡ Best of both worlds: Fast reads + no celebrity bottleneck  │
  └──────────────────────────────────────────────────────────────────┘
```

## STEP 4: Architecture

```
  ┌──────────────────────────────────────────────────────────────────────┐
  │                                                                       │
  │  POST WRITE PATH:                                                    │
  │  Client → Post Service → DB (store post) → Kafka → Fan-out Service │
  │                                                                       │
  │  Fan-out Service:                                                    │
  │  ├── Fetch follower list from Graph DB / Social Graph Service       │
  │  ├── Filter celebrities (> 10K followers → skip fan-out)           │
  │  ├── For each non-celebrity follower: LPUSH feed:{user_id} post_id │
  │  └── Trim feed cache to 800 posts (LTRIM)                          │
  │                                                                       │
  │  FEED READ PATH:                                                     │
  │  Client → Feed Service → Redis (pre-computed feed) + Celebrity DB  │
  │  ├── Merge pre-computed + celebrity posts                           │
  │  ├── Apply ranking algorithm (time decay + engagement score)        │
  │  └── Return top 20 posts with cursor for pagination                │
  │                                                                       │
  │  RANKING:                                                            │
  │  Simple: Reverse chronological (newest first)                       │
  │  Advanced: score = likes×0.3 + comments×0.5 + time_decay×0.2       │
  │  ML-based: Feature extraction → trained model → personalized rank  │
  │                                                                       │
  │  STORAGE:                                                            │
  │  ├── Posts: PostgreSQL (sharded by user_id)                         │
  │  ├── Social graph: Neo4j or adjacency list in Redis                │
  │  ├── Feed cache: Redis (sorted set by timestamp/score)             │
  │  ├── Media: S3 + CloudFront CDN                                    │
  │  └── Analytics: Kafka → ClickHouse                                 │
  └──────────────────────────────────────────────────────────────────────┘
```

## STEP 7: Follow-ups

```
  Q: "How to handle a viral post?"
  A: "Cache the post content aggressively. If a single post gets
     100K+ reads/sec, serve from Redis/CDN. Don't re-query DB."

  Q: "How do you handle delete post?"
  A: "Soft delete in DB. For fan-out-on-write: async remove from all
     followers' caches (eventual consistency — may take seconds)."

  Q: "How to show 'new posts available' real-time?"
  A: "Server-Sent Events (SSE) or long polling. When fan-out writes to
     feed cache, also publish to user's notification channel."
```

---

**Next Chapter**: [Chapter 15: Design Video Streaming →](chapter_15_design_video_streaming.md)
