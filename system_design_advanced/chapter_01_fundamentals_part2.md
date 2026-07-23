# Chapter 1: System Design Fundamentals (Part 2)

## 1.4 Back-of-Envelope Estimation — The Skill That Impresses

This is the skill that separates senior engineers from juniors in interviews. You must estimate **quickly, confidently, and reasonably**.

### Powers of 2 — Memorize These Cold

```
┌───────────┬──────────────────┬───────────────────┐
│ Power     │ Exact Value      │ Approximation     │
├───────────┼──────────────────┼───────────────────┤
│ 2^10      │ 1,024            │ ~1 Thousand (1 KB)│
│ 2^20      │ 1,048,576        │ ~1 Million  (1 MB)│
│ 2^30      │ 1,073,741,824    │ ~1 Billion  (1 GB)│
│ 2^40      │                  │ ~1 Trillion (1 TB)│
│ 2^50      │                  │ ~1 Quadrillion(PB)│
├───────────┼──────────────────┼───────────────────┤
│ 1 char    │ 1 byte           │ (ASCII)           │
│ 1 char    │ 4 bytes          │ (UTF-8 max)       │
│ UUID      │ 16 bytes         │ 36 chars as string│
│ IPv4      │ 4 bytes          │                   │
│ IPv6      │ 16 bytes         │                   │
│ Timestamp │ 8 bytes          │ (int64)           │
│ Avg tweet │ ~140 bytes       │ (text only)       │
│ Avg URL   │ ~100 bytes       │                   │
│ Avg email │ ~50 KB           │ (with attachments)│
│ Avg photo │ ~200 KB - 2 MB   │ (compressed JPEG) │
│ Avg video │ ~50 MB/min       │ (compressed 720p) │
└───────────┴──────────────────┴───────────────────┘
```

### Latency Numbers Every Developer Must Know (2024)

```
┌────────────────────────────────────────────┬──────────────┬────────────┐
│ Operation                                   │ Time         │ Scale      │
├────────────────────────────────────────────┼──────────────┼────────────┤
│ L1 cache reference                          │ 0.5 ns       │            │
│ Branch mispredict                           │ 5 ns         │            │
│ L2 cache reference                          │ 7 ns         │            │
│ Mutex lock/unlock                           │ 25 ns        │            │
│ Main memory reference (RAM)                 │ 100 ns       │            │
│ Compress 1KB with Zippy                     │ 3 μs         │ 10x       │
│ Send 1KB over 1 Gbps network               │ 10 μs        │            │
│ Read 4KB randomly from SSD                  │ 16 μs        │            │
│ Read 1 MB sequentially from memory          │ 250 μs       │            │
│ Round trip within same datacenter           │ 500 μs       │ 100x      │
│ Read 1 MB sequentially from SSD             │ 1 ms         │            │
│ HDD disk seek                               │ 10 ms        │            │
│ Read 1 MB sequentially from HDD             │ 20 ms        │ 1000x     │
│ Send packet CA → Netherlands → CA           │ 150 ms       │            │
│ TLS handshake                               │ 250-500 ms   │            │
│ DNS lookup (uncached)                       │ 20-120 ms    │            │
│ Redis GET (same AZ)                         │ 0.1-0.5 ms   │            │
│ PostgreSQL simple query                     │ 1-5 ms       │            │
│ PostgreSQL complex JOIN                     │ 10-100 ms    │            │
├────────────────────────────────────────────┼──────────────┼────────────┤
│ KEY INSIGHT:                                │              │            │
│ Memory is ~100x faster than SSD             │              │            │
│ SSD is ~100x faster than network            │              │            │
│ Network is ~10x faster than HDD seek        │              │            │
│ → This is WHY we cache. This is WHY we      │              │            │
│   put data CLOSE to compute.                │              │            │
└────────────────────────────────────────────┴──────────────┴────────────┘
```

### Time Conversions for Quick Math

```
┌──────────────────────────────────────────────────────────┐
│              SECONDS CONVERSION TABLE                      │
│                                                           │
│  1 second    = 1,000 ms = 1,000,000 μs                   │
│  1 minute    = 60 seconds                                 │
│  1 hour      = 3,600 seconds                              │
│  1 day       = 86,400 seconds    ≈ ~100K seconds          │
│  1 month     = 2.6M seconds      ≈ ~2.5M seconds         │
│  1 year      = 31.5M seconds     ≈ ~30M seconds           │
│                                                           │
│  QPS FORMULA:                                             │
│  Average QPS = DAU × requests_per_user / 86,400           │
│  Peak QPS    = Average QPS × 2 to 5 (depends on app)     │
│                                                           │
│  SHORTCUT: To get QPS from daily count:                   │
│  daily_count / 100,000 ≈ QPS (since 86400 ≈ 100K)       │
│  Example: 500M requests/day → 500M/100K = 5,000 QPS     │
└──────────────────────────────────────────────────────────┘
```

### Complete Estimation Example 1: WhatsApp-Like Chat System

```
GIVEN ASSUMPTIONS:
  - 500M DAU (Daily Active Users)
  - Each user sends 40 messages/day
  - Average message: 100 bytes text
  - 10% of messages include an image (200 KB avg)
  - 1% of messages include a video (2 MB avg)
  - Store messages for 5 years
  - 3x replication for durability

─── QPS CALCULATION ───
  Messages/day    = 500M × 40 = 20 billion/day
  Average QPS     = 20B / 86,400 ≈ 231,000 QPS
  Peak QPS        = 231K × 3 ≈ 700,000 QPS  (during peak hours)

  ⚡ 700K QPS is MASSIVE. Single server handles ~10K QPS.
     We need ~70+ application servers + Redis cluster.

─── STORAGE CALCULATION ───
  Text per day    = 20B × 100 bytes = 2 TB/day
  Images per day  = 20B × 10% × 200 KB = 400 TB/day
  Videos per day  = 20B × 1% × 2 MB = 400 TB/day

  Total per day   = 2 + 400 + 400 = ~802 TB/day
  Per year        = 802 TB × 365 = ~293 PB/year
  5 years         = 293 × 5 = ~1.46 EB (Exabytes!)
  With 3x repl    = ~4.4 EB

  ⚡ INSIGHT: Text is NEGLIGIBLE (2 TB) vs media (800 TB).
     → Store text in DB, media in object storage (S3).
     → This is why WhatsApp limits video size!

─── BANDWIDTH CALCULATION ───
  Incoming (write) = 802 TB/day / 86,400 = ~9.3 GB/s
  Outgoing (read)  = 9.3 GB/s × 2 (reads > writes) = ~18.6 GB/s

  ⚡ INSIGHT: Need multiple data centers + CDN for media delivery.

─── CACHE ESTIMATION ───
  80/20 rule: 20% of messages generate 80% of reads
  Cache hot messages from last 24 hours:
  Text: 2 TB × 20% = 400 GB → fits in Redis cluster easily
  Metadata: User sessions, presence → ~50 GB
  Total cache: ~450 GB → 5-10 Redis nodes with 64GB RAM each
```

### Complete Estimation Example 2: Twitter-Like Feed System

```
GIVEN ASSUMPTIONS:
  - 300M DAU
  - Each user reads feed 5 times/day
  - Each user tweets 0.5 times/day (avg)
  - Each tweet: 280 chars + metadata = ~500 bytes
  - 20% of tweets include image (500 KB)
  - Average user follows 200 people
  - Store tweets for 5 years

─── QPS CALCULATION ───
  Read QPS:
  Feed reads/day = 300M × 5 = 1.5B/day
  Read QPS = 1.5B / 86,400 ≈ 17,400 QPS
  Peak Read QPS ≈ 52,000 QPS

  Write QPS:
  Tweets/day = 300M × 0.5 = 150M/day
  Write QPS = 150M / 86,400 ≈ 1,740 QPS
  Peak Write QPS ≈ 5,200 QPS

  READ:WRITE RATIO = 10:1
  ⚡ This is a READ-HEAVY system → Caching is critical!

─── STORAGE ───
  Tweet text/day = 150M × 500 bytes = 75 GB/day
  Tweet images   = 150M × 20% × 500 KB = 15 TB/day
  Per year text  = 75 GB × 365 = 27 TB/year
  Per year total = 27 TB + 5.5 PB = ~5.5 PB/year

─── FAN-OUT ESTIMATION (the critical insight!) ───
  When a user tweets, fan-out to all followers' timelines:
  Average followers = 200
  Fan-out writes/day = 150M tweets × 200 followers = 30B writes/day
  Fan-out QPS = 30B / 86,400 ≈ 347,000 QPS to Redis!

  But wait — celebrities!
  If @taylorswift (95M followers) tweets once:
  1 tweet × 95M followers = 95M cache writes!
  At 1μs per write = 95 seconds to fan out ONE tweet!

  ⚡ THIS is why Twitter uses HYBRID fan-out:
     Regular users (<10K followers) → Fan-out on WRITE
     Celebrities (>10K followers) → Fan-out on READ
```

### Estimation Cheat Sheet for Interviews

```
┌──────────────────────────────────────────────────────────────────┐
│              QUICK ESTIMATION REFERENCE                           │
│                                                                   │
│  TYPICAL SYSTEM NUMBERS:                                         │
│  ├── Web server: 1K-10K QPS (single instance)                   │
│  ├── Redis: 100K-200K QPS (single instance)                     │
│  ├── PostgreSQL: 5K-20K QPS (depends on query complexity)       │
│  ├── MySQL: 5K-30K QPS (similar to PostgreSQL)                  │
│  ├── Cassandra: 10K-50K writes/sec (per node)                   │
│  ├── Kafka: 100K-1M messages/sec (per partition)                │
│  ├── S3: Unlimited (but 5,500 GET/3,500 PUT per prefix)         │
│  └── CDN: Millions of QPS (globally distributed)                │
│                                                                   │
│  COST ROUGH ESTIMATES (AWS, 2024):                               │
│  ├── EC2 (8 vCPU, 32GB): ~$0.20/hr = ~$150/month               │
│  ├── RDS PostgreSQL (4 vCPU, 16GB): ~$200/month                 │
│  ├── ElastiCache Redis (6GB): ~$100/month                       │
│  ├── S3 storage: $0.023/GB/month                                │
│  ├── S3 requests: $0.0004 per 1000 GETs                        │
│  ├── Data transfer out: $0.09/GB                                │
│  └── NAT Gateway: $0.045/hr + $0.045/GB (surprisingly expensive)│
│                                                                   │
│  "GOOD ENOUGH" THRESHOLDS:                                       │
│  ├── < 500 QPS: Single server + DB + cache                      │
│  ├── < 5K QPS: Multiple servers + read replicas                 │
│  ├── < 50K QPS: Sharded DB + distributed cache                  │
│  ├── < 500K QPS: Microservices + message queues                 │
│  └── > 500K QPS: Custom infrastructure (you're FAANG-scale)     │
└──────────────────────────────────────────────────────────────────┘
```

---

*Continue to [Part 3: Availability, Reliability & SLAs →](chapter_01_fundamentals_part3.md)*
