# Chapter 18: Design E-Commerce Platform (Amazon)

> *Full interview walkthrough — 7-step format*

---

## STEP 1: Requirements

```
  FUNCTIONAL:
  ✅ Product catalog (browse, search, filter)
  ✅ Shopping cart
  ✅ Checkout with payment processing
  ✅ Order tracking
  ✅ Inventory management
  ✅ Reviews & ratings

  NON-FUNCTIONAL:
  ✅ 100M DAU, 10M orders/day
  ✅ Search latency < 200ms
  ✅ Checkout must be consistent (no double-charge, no overselling)
  ✅ Cart availability > 99.99% (Dynamo paper: "always writable")
  ✅ Product pages can be eventually consistent (stale price for 5s OK)
```

## STEP 2: Architecture — Microservices

```
  ┌──────────────────────────────────────────────────────────────────────┐
  │                E-COMMERCE MICROSERVICES                               │
  │                                                                       │
  │  ┌─────────┐   ┌──────────┐   ┌───────────┐   ┌──────────────┐    │
  │  │ Product │   │ Search   │   │ Cart      │   │ Order        │    │
  │  │ Catalog │   │ Service  │   │ Service   │   │ Service      │    │
  │  │ Service │   │(Elastic- │   │ (Redis/   │   │ (PostgreSQL) │    │
  │  │(MongoDB)│   │ search)  │   │  DynamoDB)│   │              │    │
  │  └─────────┘   └──────────┘   └───────────┘   └──────┬───────┘    │
  │                                                        │            │
  │  ┌───────────┐  ┌───────────┐  ┌───────────┐  ┌──────▼───────┐   │
  │  │ Inventory │  │ Payment   │  │ Shipping  │  │ Notification │   │
  │  │ Service   │  │ Service   │  │ Service   │  │ Service      │   │
  │  │(PostgreSQL│  │ (Stripe/  │  │ (3PL API) │  │ (Email/SMS)  │   │
  │  │ + Redis)  │  │  custom)  │  │           │  │              │   │
  │  └───────────┘  └───────────┘  └───────────┘  └──────────────┘   │
  └──────────────────────────────────────────────────────────────────────┘

  WHY EACH DB CHOICE:
  ├── Product Catalog → MongoDB: Flexible schema (electronics have different
  │   attributes than clothing), nested data (variants, images)
  ├── Cart → Redis/DynamoDB: Ultra-low latency, AP (always writable),
  │   session-like data that tolerates eventual consistency
  ├── Orders → PostgreSQL: ACID transactions are CRITICAL for checkout
  ├── Inventory → PostgreSQL: Needs strong consistency (prevent overselling)
  ├── Search → Elasticsearch: Full-text, faceted search, autocomplete
  └── Analytics → ClickHouse: Columnar store for fast aggregations
```

## STEP 3: Checkout Flow — The Saga

```
  CHECKOUT REQUIRES 4 SERVICES TO COORDINATE:
  No single database owns all the data → can't use ACID transaction!
  → Use SAGA pattern (orchestration):

  ┌──────────────────────────────────────────────────────────────────┐
  │  CHECKOUT SAGA (Orchestrated):                                   │
  │                                                                   │
  │  Step 1: Reserve Inventory → inventory.reserve(items)           │
  │          ├── Success → continue                                 │
  │          └── Fail → return "Out of stock" to user              │
  │                                                                   │
  │  Step 2: Process Payment → payment.charge(user, amount)         │
  │          ├── Success → continue                                 │
  │          └── Fail → COMPENSATE: inventory.unreserve(items) ←   │
  │                                                                   │
  │  Step 3: Create Order → order.create(user, items, payment_ref) │
  │          ├── Success → continue                                 │
  │          └── Fail → COMPENSATE: payment.refund() +             │
  │                      inventory.unreserve()                      │
  │                                                                   │
  │  Step 4: Notify → notification.send(user, order_confirmation)  │
  │          ├── Success → DONE ✅                                  │
  │          └── Fail → Log error (non-critical, retry async)      │
  │                                                                   │
  │  KEY INSIGHT: Each step has a COMPENSATING action.              │
  │  If step 3 fails, we undo steps 2 and 1 in reverse order.     │
  └──────────────────────────────────────────────────────────────────┘

  INVENTORY RESERVATION:
  ├── Hard reserve: Decrement stock immediately (may lose if user abandons)
  ├── Soft reserve: Hold for 15 minutes (timer-based), release if not purchased
  ├── Redis DECR for real-time count + PostgreSQL for durable record
  └── Flash sale: Pre-warm Redis with exact stock count. All checks go to Redis.
```

## STEP 4: Product Search

```
  SEARCH ARCHITECTURE:
  Product DB (MongoDB) ──CDC──▶ Kafka ──▶ Elasticsearch indexer

  ELASTICSEARCH INDEX:
  ├── title: analyzed (full-text search, stemming, synonyms)
  ├── description: analyzed
  ├── category: keyword (exact match for filters)
  ├── price: numeric (range queries)
  ├── brand: keyword
  ├── attributes: nested (color, size, material)
  ├── rating_avg: numeric (sort by rating)
  └── search_boost: computed (sales velocity, conversion rate)

  AUTOCOMPLETE:
  ├── Edge n-gram tokenizer: "laptop" → "l", "la", "lap", "lapt"...
  ├── Completion suggester with weighted suggestions
  └── Debounce on client (300ms) to reduce QPS

  FACETED SEARCH (filters):
  Query: "laptop" → Results + aggregations:
  ├── Brand: Dell (142), HP (98), Apple (76)
  ├── Price: $500-1000 (180), $1000-2000 (90)
  ├── RAM: 8GB (120), 16GB (100), 32GB (40)
  └── Click filter → adds to query → re-aggregates
```

## STEP 5: Key Trade-offs

```
  CART: AP (DynamoDB) vs CP (PostgreSQL)?
  → AP! Amazon's Dynamo paper literally says: "Customers should always
     be able to add to their cart, even during server failures."
     A stale cart (showing item from 2 seconds ago) is better than
     a broken cart (showing error).

  PRODUCT PRICE: Eventual consistency acceptable?
  → YES for display. Customer sees price cached 5 seconds ago → OK.
  → NO for checkout. At checkout time, re-validate price from source.
     "Price changed" warning if different from cart display price.

  FLASH SALES (1000 items, 1M requests in 1 second):
  ├── Pre-load exact stock count into Redis
  ├── Atomic DECR: if result >= 0 → allow purchase
  ├── Queue overflow requests → return "sold out" instantly
  ├── Rate limit: Max 1 purchase per user per flash sale
  └── CDN: Cache product page, only checkout hits backend
```

---

**Next Chapter**: [Chapter 19: More System Designs (Quick References) →](chapter_19_more_designs.md)
