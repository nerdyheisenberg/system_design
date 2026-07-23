# Chapter 1: System Design Fundamentals (Part 3)

## 1.5 Availability & Reliability — The Math Behind SLAs

### The "Nines" of Availability

```
┌──────────────┬──────────────────┬─────────────────────────────────────┐
│ Availability │ Downtime/Year    │ Who Needs This?                     │
├──────────────┼──────────────────┼─────────────────────────────────────┤
│ 99% (2 nines)│ 3.65 days        │ Internal tools, dev environments    │
│ 99.9%        │ 8.77 hours       │ Business SaaS, content sites       │
│ 99.95%       │ 4.38 hours       │ E-commerce, B2B platforms          │
│ 99.99%       │ 52.6 minutes     │ Banking, healthcare, payments      │
│ 99.999%      │ 5.26 minutes     │ AWS core services, telecom          │
│ 99.9999%     │ 31.5 seconds     │ Military, avionics (near-impossible)│
└──────────────┴──────────────────┴─────────────────────────────────────┘

  FORMULAS:
  Availability = Uptime / (Uptime + Downtime)
  
  MTBF = Mean Time Between Failures
  MTTR = Mean Time To Recovery
  Availability = MTBF / (MTBF + MTTR)

  INTERVIEW INSIGHT: 
  "Going from 99.9% to 99.99% means 10x less downtime.
   But it costs WAY more than 10x to achieve.
   99.9% → single region, basic failover
   99.99% → multi-AZ, automated failover, chaos testing
   99.999% → multi-region, active-active, custom tooling
   Each additional nine roughly DOUBLES your infrastructure cost."
```

### Availability Math with Redundancy

```
  SERIAL COMPONENTS (ALL must work):
  ┌────┐     ┌────┐     ┌────┐
  │ LB │────▶│ App│────▶│ DB │     
  └────┘     └────┘     └────┘     
  
  Availability = A_lb × A_app × A_db
               = 0.999 × 0.999 × 0.999
               = 0.997 (99.7%)
               = ~26 hours downtime/year!

  Even though each component is 99.9%, the SYSTEM is only 99.7%!
  
  ⚡ THIS IS WHY serial dependencies are dangerous.
     Every component you add in series REDUCES total availability.

  ─────────────────────────────────────────────────────────

  PARALLEL COMPONENTS (ANY one works):
  ┌────┐
  │ DB │──┐
  │ R1 │  │
  └────┘  │
          ├──▶ OK if ANY works
  ┌────┐  │
  │ DB │──┘   Availability = 1 - (1 - A_1)(1 - A_2)
  │ R2 │                   = 1 - (0.001)(0.001)
  └────┘                   = 0.999999 (99.9999%)

  Two 99.9% servers in parallel = 99.9999%!
  Three 99.9% servers in parallel = 99.9999999% (theoretical)

  ⚡ THIS IS WHY we run multiple replicas of every service.
     Redundancy is the #1 tool for high availability.

  ─────────────────────────────────────────────────────────

  REAL SYSTEM CALCULATION:
  ┌──────┐    ┌──────────────┐    ┌──────────────┐
  │ 2×LB │───▶│ 3×App Server │───▶│ DB Primary   │
  │99.999│    │  each 99.9%  │    │   + Replica  │
  └──────┘    └──────────────┘    │  each 99.99% │
                                   └──────────────┘

  LB pair (parallel):   1 - (0.001)² = 0.999999
  App 3x (parallel):    1 - (0.001)³ = 0.999999999
  DB pair (parallel):   1 - (0.0001)² = 0.99999999

  System (serial):      0.999999 × 0.999999999 × 0.99999999
                       ≈ 0.999999 (99.9999%)

  ⚡ The weakest link determines system availability!
     In this case, the LB pair is the limiting factor.
```

### SLA vs SLO vs SLI — Know the Difference

```
┌──────────────────────────────────────────────────────────────────────┐
│                    SLA / SLO / SLI HIERARCHY                          │
│                                                                       │
│  SLI (Service Level Indicator):                                      │
│  ├── The METRIC you measure                                          │
│  ├── Example: "P99 latency of GET /api/orders"                      │
│  ├── Example: "Error rate of POST /api/checkout"                     │
│  └── Example: "Percentage of successful health checks"               │
│                                                                       │
│  SLO (Service Level Objective):                                      │
│  ├── The TARGET for that metric (internal goal)                      │
│  ├── Example: "P99 latency < 200ms for 99.9% of requests"          │
│  ├── Example: "Error rate < 0.1% over 30-day window"                │
│  └── You set this based on user experience goals                     │
│                                                                       │
│  SLA (Service Level Agreement):                                      │
│  ├── The CONTRACT with customers (legal obligation)                  │
│  ├── Example: "99.99% uptime or we refund 10% of bill"             │
│  ├── SLAs are LOOSER than SLOs (buffer for safety)                  │
│  └── AWS S3 SLA: 99.9% availability (SLO is likely 99.99%+)        │
│                                                                       │
│  RELATIONSHIP:                                                        │
│  SLI (what you measure) → SLO (internal target) → SLA (contract)   │
│  SLO should be STRICTER than SLA.                                    │
│  If SLO = 99.99%, SLA might promise 99.9% (safety margin).         │
│                                                                       │
│  ERROR BUDGET:                                                        │
│  If SLO = 99.9% monthly → allowed 43.2 minutes downtime/month      │
│  Used: 20 minutes this month → 23.2 minutes remaining               │
│  → Can push risky deployments! Budget allows it.                     │
│  Used: 40 minutes → 3.2 minutes remaining                           │
│  → FREEZE deployments. Focus on stability.                           │
└──────────────────────────────────────────────────────────────────────┘
```

### Failure Modes — What Breaks and How

```
┌──────────────────────────────────────────────────────────────────────┐
│                    FAILURE TAXONOMY                                    │
│                                                                       │
│  1. CRASH FAILURE                                                    │
│     Server dies completely. Easiest to handle.                       │
│     Detection: Health checks, heartbeats                             │
│     Recovery: Restart, failover to replica                           │
│                                                                       │
│  2. OMISSION FAILURE                                                 │
│     Server doesn't respond to some requests (network drop).         │
│     Detection: Timeouts                                              │
│     Recovery: Retry with exponential backoff                         │
│                                                                       │
│  3. TIMING FAILURE                                                   │
│     Response comes TOO LATE (outside SLA).                           │
│     Detection: Latency monitoring, P99 alerts                       │
│     Recovery: Circuit breaker, fallback response                     │
│                                                                       │
│  4. RESPONSE FAILURE                                                 │
│     Server responds, but with WRONG data.                            │
│     Detection: Checksums, validation, testing                        │
│     Recovery: Rollback, fix bug, replay from WAL                    │
│                                                                       │
│  5. BYZANTINE FAILURE (Worst case)                                   │
│     Server behaves arbitrarily — sends conflicting info to          │
│     different nodes. Could be compromised.                           │
│     Detection: Extremely hard                                        │
│     Recovery: Byzantine fault tolerant consensus (BFT)              │
│     Used in: Blockchain, aerospace                                   │
│                                                                       │
│  DESIGN PRINCIPLE:                                                    │
│  "Design for crash failures (common), plan for omission failures    │
│   (occasional), and architect to degrade gracefully for all others."│
└──────────────────────────────────────────────────────────────────────┘
```

### Cascading Failure — The Silent Killer

```
  HOW A SINGLE SLOW SERVICE KILLS EVERYTHING:

  Time 0:  DB starts getting slow (disk issue)
           ┌─────┐ ─── 5ms ──▶ ┌────┐ ─── 100ms ──▶ ┌────┐
           │ Web │              │ App│                 │ DB │ ← slow
           └─────┘              └────┘                 └────┘

  Time 1:  App server threads block waiting for DB
           Threads: [busy][busy][busy][busy][idle]
           
  Time 2:  All App threads consumed. New requests QUEUE.
           Threads: [busy][busy][busy][busy][busy]  Queue: ████████
           
  Time 3:  Web server times out. Retries make it WORSE.
           Web → App (timeout) → Retry → App (timeout) → Retry
           Each retry DOUBLES the load on the already-dying system!
           
  Time 4:  Web server exhausts connections. User sees 502/503.
           Everything is DOWN because ONE database was slow.

  PREVENTION TOOLKIT:
  ┌────────────────────┬──────────────────────────────────────────┐
  │ Pattern            │ How It Helps                              │
  ├────────────────────┼──────────────────────────────────────────┤
  │ Circuit Breaker    │ Stop calling failed service immediately  │
  │ Timeout            │ Don't wait forever (set 1-3 second max) │
  │ Retry Budget       │ Max 3 retries, not infinite             │
  │ Bulkhead           │ Isolate thread pools per downstream     │
  │ Rate Limiting      │ Cap incoming requests during overload   │
  │ Graceful Degrade   │ Return cached/default data if service   │
  │                    │ is down (show cached price, not error)  │
  │ Load Shedding      │ Reject low-priority traffic first       │
  │ Backpressure       │ Tell upstream to SLOW DOWN              │
  └────────────────────┴──────────────────────────────────────────┘

  INTERVIEW TIP: "In my design, every inter-service call has:
  1. A timeout (2 seconds max)
  2. A circuit breaker (open after 5 failures)
  3. A fallback (cached response or graceful error)
  This prevents ANY single failure from cascading."
```

## 1.6 Latency vs Throughput — Deep Understanding

```
┌──────────────────────────────────────────────────────────────────┐
│                                                                   │
│  LATENCY = How long a single request takes (milliseconds)        │
│  THROUGHPUT = How many requests per second the system handles    │
│                                                                   │
│  ANALOGY: A highway                                               │
│  - Latency = How long ONE car takes to drive from A to B         │
│  - Throughput = How many cars pass a point per hour               │
│                                                                   │
│  A 6-lane highway has HIGH throughput but SAME latency           │
│  as a 1-lane road (same speed limit)                             │
│                                                                   │
│  THEY ARE INDEPENDENT:                                            │
│  ├── Batch processing: HIGH latency (hours), HIGH throughput     │
│  ├── Interactive API: LOW latency (10ms), variable throughput    │
│  └── Video transcode: HIGH latency (minutes), LOW throughput    │
│                                                                   │
│  BUT they interact under LOAD:                                   │
│  As load increases → throughput increases... UNTIL a point       │
│  Then: latency SPIKES and throughput DROPS (saturation)          │
│                                                                   │
│  Throughput ▲                                                     │
│             │          ┌──── Saturation point                     │
│             │         ╱│╲                                         │
│             │       ╱  │  ╲ ← throughput drops!                  │
│             │     ╱    │                                          │
│             │   ╱      │                                          │
│             │ ╱        │                                          │
│             └──────────┴──────▶ Load                              │
│                                                                   │
│  Latency    ▲                                                     │
│             │                  ╱ ← latency explodes!             │
│             │                ╱                                     │
│             │              ╱                                       │
│             │     ────────╱ ← stable until saturation             │
│             └──────────────────▶ Load                              │
└──────────────────────────────────────────────────────────────────┘
```

### Percentile Latencies — What P99 Really Means

```
  P50 (median)  = 50% of requests are faster than this
  P90           = 90% of requests are faster than this  
  P95           = 95% of requests are faster than this
  P99           = 99% of requests are faster than this
  P99.9         = 99.9% of requests are faster (the "long tail")

  EXAMPLE — Real production service:
  ┌──────────────────────────────────────────────────────────┐
  │  Response Time Distribution                               │
  │                                                           │
  │  ████████████████████████░░░░░░  P50 = 50ms              │
  │  ████████████████████████████░░  P95 = 200ms             │
  │  █████████████████████████████░  P99 = 1,200ms           │
  │  ██████████████████████████████  P99.9 = 5,000ms         │
  │                                                           │
  │  ← faster                            slower →            │
  └──────────────────────────────────────────────────────────┘

  WHY P99 MATTERS MORE THAN AVERAGE:
  Average can be misleading!
  If 99 requests take 10ms and 1 takes 10,000ms:
  Average = (99×10 + 10,000)/100 = 109ms ← looks fine!
  But that 1 user waited 10 SECONDS.

  AMAZON'S INSIGHT: 
  "Customers with the slowest requests are often the ones who 
   have the most data — they're the most valuable customers.
   That's why we optimize for P99.9, not P50."

  TAIL LATENCY AMPLIFICATION:
  If a single page makes 10 parallel backend calls:
  P(all calls < P99) = (0.99)^10 = 0.904
  → 10% chance at least ONE call is slow!

  At 100 parallel calls:
  P(all fast) = (0.99)^100 = 0.366
  → 63% chance of being slow!

  ⚡ This is why microservices need AGGRESSIVE timeouts.
     More services = more chances for tail latency.
```

---

*Continue to [Part 4: CAP Theorem & Consistency Models →](chapter_01_fundamentals_part4.md)*
