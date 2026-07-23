# Chapter 19: More System Designs — Quick References

> *Concise design overviews for rapid interview review. Each covers core architecture, key insight, and the "aha moment" interviewers look for.*

---

## 19.1 Notification System

```
  ARCHITECTURE:
  Events (order placed, friend request) → Kafka → Notification Service
  ├── Priority queue: Push (P0, < 1s) > SMS (P1, < 1min) > Email (P2, < 5min)
  ├── User preference store: "User 42 prefers email for promotions"
  ├── Channel workers: Push (APNs/FCM), SMS (Twilio), Email (SES)
  ├── Deduplication: Idempotency key per notification (prevent duplicates)
  └── Rate limiting: Max 3 push per hour per user (prevent spam)

  KEY INSIGHT: Template engine + personalization engine.
  Don't hardcode messages. Use: "Hi {{user.name}}, your order {{order.id}} shipped!"
  A/B test different templates for engagement optimization.
```

## 19.2 Search Autocomplete (Typeahead)

```
  ARCHITECTURE:
  User types "sys" → Frontend debounces (300ms) → Autocomplete API

  APPROACH 1: Trie (Prefix Tree)
  ├── Build trie from search queries + frequency
  ├── Each node stores top-K completions (pre-computed)
  ├── "sys" → traverse s→y→s → return ["system design", "system of a down"]
  ├── Update trie: Aggregate query logs (hourly batch) → rebuild
  └── Memory: ~10GB for 100M unique queries (fits in RAM)

  APPROACH 2: Elasticsearch prefix/completion suggester
  ├── completion field type with weighted suggestions
  ├── FST (Finite State Transducer) — very fast, in-memory
  └── Easier to implement than custom trie, but less control

  KEY INSIGHT: Two-tier approach.
  Browser cache: Cache recent user queries locally (instant).
  Server: Trie/ES for global popular queries.
  Personalization: Mix user's recent queries with global trending.
```

## 19.3 File Storage (Google Drive / Dropbox)

```
  ARCHITECTURE:
  ┌──────────────────────────────────────────────────────────┐
  │  Client App → Block Server → Object Storage (S3)        │
  │                     │                                     │
  │  File split into 4MB blocks (chunked upload)            │
  │  Only modified blocks re-uploaded (delta sync!)         │
  │                                                          │
  │  Metadata DB (PostgreSQL):                               │
  │  ├── file_id, user_id, filename, version                │
  │  ├── blocks: [{block_hash, s3_key, sequence}]           │
  │  └── Versioning: Keep last 30 versions of each file     │
  │                                                          │
  │  Sync: Long polling or WebSocket for real-time updates  │
  │  Conflict: If two users edit same file → create conflict│
  │            copy (like Dropbox does)                      │
  │                                                          │
  │  Deduplication: Same block hash = same content.         │
  │  If 100 users upload same PDF → store ONCE, 100 refs.  │
  └──────────────────────────────────────────────────────────┘

  KEY INSIGHT: Block-level dedup + delta sync saves 90%+ bandwidth.
```

## 19.4 Web Crawler

```
  ARCHITECTURE:
  Seed URLs → URL Frontier (priority queue) → Fetcher → Parser
                    ↑                                        │
                    └── Extract new URLs ← DNS resolver ←───┘
  
  CHALLENGES:
  ├── Politeness: robots.txt compliance, 1 request/sec per domain
  ├── Deduplication: Bloom filter for visited URLs (1 billion URLs, ~1GB)
  ├── Content dedup: SimHash/MinHash for near-duplicate pages
  ├── Trap detection: Infinite URL patterns (calendar? page=1,2,3...)
  ├── Distributed: Partition URLs by domain across crawler workers
  └── Freshness: Re-crawl important pages more frequently

  KEY INSIGHT: URL Frontier is the brain. Priority = PageRank-like score.
  Politeness = per-domain queue with rate limiter.
```

## 19.5 Ticket Booking (BookMyShow / Ticketmaster)

```
  THE CORE PROBLEM: 10,000 seats, 1M users trying to book simultaneously.

  ARCHITECTURE:
  ├── Seat map: Redis hash (seat_id → {status, reserved_by, timer})
  ├── Temporary lock: User selects seat → SETNX seat:A1 user:42 EX 600
  │   10 minutes to complete payment. Otherwise lock expires.
  ├── Payment: Saga pattern (reserve → pay → confirm → release hold)
  ├── Fairness: Virtual waiting room (queue users before seat selection)
  │   → Generate queue position → show ETA → allow in batches
  └── Hot sale: Pre-warm Redis with all seats. Reject when count = 0.

  KEY INSIGHT: Virtual waiting room + temporary seat locks.
  Without waiting room: 1M concurrent requests → system crashes.
  With waiting room: 1000 users at a time → controlled flow.
```

## 19.6 Parking Lot System

```
  FUNCTIONAL:
  ├── Vehicle enters → assign nearest available spot (by type: compact/large)
  ├── Vehicle exits → calculate fee (hourly rate × duration)
  ├── Real-time availability display at entrance

  ARCHITECTURE:
  ├── In-memory: HashMap<floor, HashMap<spot_type, PriorityQueue<SpotID>>>
  ├── Entry: Poll from PQ → O(log N), mark occupied
  ├── Exit: Look up entry time → calculate fee → return spot to PQ
  ├── Multi-floor: Each floor has its own PQ, prefer closest floor
  └── Scaling: Single parking lot = single server (no distributed needed!)

  KEY INSIGHT: This is an OOP design, not a distributed system design.
  Focus on classes: ParkingLot, Floor, Spot, Vehicle, Ticket, Payment.
  Use Strategy pattern for pricing (hourly, daily, monthly).
```

## 19.7 Search Engine (Google)

```
  CORE PIPELINE:
  1. CRAWL: Web crawler fetches pages → stores in document store
  2. INDEX: Build inverted index: word → [doc1, doc5, doc99]
     ├── Tokenization, stemming, stop word removal
     ├── TF-IDF or BM25 scoring
     └── Store in distributed index (Elasticsearch / custom)
  3. RANK: PageRank (link authority) + text relevance + freshness
     ├── ML-based ranking (Learning to Rank: LambdaMART)
     └── Personalization: User search history, location
  4. SERVE: Query → tokenize → lookup inverted index → score → rank → return

  KEY INSIGHT: Inverted index is the core data structure.
  Forward index: doc → [words]  (crawling creates this)
  Inverted index: word → [docs] (searching uses this)
```

---

**Next Chapter**: [Chapter 20: Interview Questions & Meta-Strategy →](chapter_20_interview_mastery.md)
