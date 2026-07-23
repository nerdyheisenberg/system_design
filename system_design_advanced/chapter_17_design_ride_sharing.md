# Chapter 17: Design Ride-Sharing (Uber / Lyft)

> *Full interview walkthrough — 7-step format*

---

## STEP 1: Requirements

```
  FUNCTIONAL:
  ✅ Rider requests a ride (pickup + destination)
  ✅ System matches rider with nearest available driver
  ✅ Real-time driver location tracking
  ✅ ETA calculation
  ✅ Dynamic pricing (surge pricing)
  ✅ Trip tracking, payment, receipts

  NON-FUNCTIONAL:
  ✅ 20M daily rides, 5M concurrent drivers
  ✅ Driver location updates every 3 seconds
  ✅ Match rider to driver in < 10 seconds
  ✅ Location query: Find drivers within 3km in < 500ms
  ✅ 99.99% availability (ride in progress can't fail)
```

## STEP 2: Estimation

```
  Location updates: 5M drivers × 1 update / 3s = 1.67M writes/sec!
  Ride requests: 20M/day ÷ 86,400 ≈ 230 QPS (peak: ~1,000)
  Location storage: 5M × (8+8+8) bytes (lat+lng+timestamp) = ~120 MB
  → Fits in memory! Redis is perfect.
```

## STEP 3: Architecture

```
  ┌──────────────────────────────────────────────────────────────────────┐
  │                RIDE-SHARING ARCHITECTURE                              │
  │                                                                       │
  │  ┌─────────┐    ┌────────────┐    ┌───────────────────┐             │
  │  │ Rider   │───▶│ API Gateway│───▶│ Trip Service      │             │
  │  │ App     │    └────────────┘    │ (state machine)   │             │
  │  └─────────┘                      └─────────┬─────────┘             │
  │                                              │                       │
  │  ┌─────────┐    ┌────────────┐    ┌─────────▼─────────┐           │
  │  │ Driver  │───▶│ Location   │───▶│ Matching Service  │           │
  │  │ App     │    │ Service    │    │ (find nearest     │           │
  │  │ (GPS    │    │ (1.67M    │    │  available driver) │           │
  │  │ every 3s│    │  writes/s) │    └─────────┬─────────┘           │
  │  └─────────┘    └─────┬──────┘              │                      │
  │                       │              ┌──────▼──────┐               │
  │                ┌──────▼──────┐       │ ETA Service │               │
  │                │ Geospatial  │       │ (routing +  │               │
  │                │ Index       │       │  traffic)   │               │
  │                │ (QuadTree / │       └─────────────┘               │
  │                │  GeoHash in │                                      │
  │                │  Redis)     │       ┌─────────────┐               │
  │                └─────────────┘       │ Pricing Svc │               │
  │                                      │ (surge)     │               │
  │                                      └─────────────┘               │
  └──────────────────────────────────────────────────────────────────────┘
```

## STEP 4: Geospatial Indexing Deep Dive

```
  CHALLENGE: Find all available drivers within 3km of rider.
  Naïve: Compare rider location with ALL 5M drivers → O(N) → too slow!

  SOLUTION 1: GEOHASH (Redis GEO)
  ├── GEOADD drivers:available <lng> <lat> driver:42
  ├── GEORADIUS drivers:available <lng> <lat> 3 km COUNT 20
  ├── Returns nearest 20 drivers within 3km in O(log N + M)
  ├── ✅ Simple, Redis handles everything
  └── ❌ Edge effects at geohash boundaries (query adjacent cells)

  SOLUTION 2: QUADTREE (Uber's approach)
  ├── Divide city into grid cells
  ├── Dense area? → subdivide into 4 smaller cells
  ├── Each cell stores list of driver IDs
  ├── Search: Find cell for rider → check that cell + adjacent cells
  ├── ✅ Adapts to density (downtown vs suburbs)
  └── ❌ Complex to implement + maintain

  SOLUTION 3: H3 (Uber's Hexagonal Grid)
  ├── Divide world into hexagons (hierarchical resolution levels)
  ├── Hexagons have uniform adjacency (unlike squares)
  ├── ✅ Better than geohash for proximity (no edge bias)
  └── Used by: Uber in production

  DRIVER LOCATION UPDATE FLOW (1.67M writes/sec):
  Driver app → Location Service → 
    1. Update Redis GEO (current position)
    2. Publish to Kafka (for trip tracking, analytics)
    3. If driver on active trip → push location to rider app via WebSocket
```

## STEP 5: Matching Algorithm

```
  RIDER REQUESTS RIDE:
  1. Find N nearest available drivers (within 5km, sorted by distance)
  2. Calculate ETA for each driver (not just straight-line distance!)
  3. Score: ETA × driver_rating × acceptance_rate
  4. Send ride request to BEST driver
  5. Driver has 15 seconds to accept
  6. No accept? → Try next best driver
  7. After 3 rejections → expand radius, try again

  SURGE PRICING:
  ├── Monitor demand (ride requests) vs supply (available drivers) per zone
  ├── demand / supply > threshold → surge multiplier
  ├── Example: 100 requests, 20 drivers → 5:1 ratio → 2.5x surge
  ├── Show surge price to rider BEFORE booking
  ├── Purpose: Incentivize more drivers to come to that zone
  └── Implementation: Real-time aggregation in Kafka Streams + Redis

  TRIP STATE MACHINE:
  REQUESTED → MATCHED → DRIVER_EN_ROUTE → ARRIVED → IN_PROGRESS → COMPLETED
       ↓          ↓          ↓                                        ↓
   CANCELLED  CANCELLED  CANCELLED                               PAYMENT
```

## STEP 7: Follow-ups

```
  Q: "How to handle city partitioning?"
  A: "Each city/region is an independent deployment unit. Driver data
     for NYC is in US-East, Tokyo in AP-Northeast. No cross-region queries."

  Q: "What happens if the matching service goes down?"
  A: "Active trips continue (driver/rider apps maintain connection).
     New matches fail gracefully. Retry after service recovers.
     Trip state persisted in DB — no in-memory state loss."
```

---

**Next Chapter**: [Chapter 18: Design E-Commerce Platform →](chapter_18_design_ecommerce.md)
