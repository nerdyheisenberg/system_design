# Chapter 7: Microservices Architecture Deep Dive

> *"A microservice architecture is not a silver bullet. It's a trade-off: you exchange the simplicity of a monolith for the flexibility and scalability of distributed services."*

---

## 7.1 Monolith → Microservices Evolution

```
  MONOLITH:                    MICROSERVICES:
  ┌──────────────────┐        ┌────┐ ┌────┐ ┌────┐ ┌─────┐
  │ One big codebase │        │User│ │Cart│ │Pay │ │Ship │
  │ All features     │        │Svc │ │Svc │ │Svc │ │ Svc │
  │ Single DB        │        └──┬─┘ └──┬─┘ └──┬─┘ └──┬──┘
  │ Single deploy    │          │      │      │      │
  └──────────────────┘        ┌─┴──┐ ┌─┴──┐ ┌┴───┐ ┌┴───┐
                              │ DB │ │ DB │ │ DB │ │ DB │
  Easy to start,              └────┘ └────┘ └────┘ └────┘
  hard to scale!              Each service owns its data!

  WHEN TO USE MONOLITH (Don't split too early!):
  ├── < 10 engineers
  ├── Product-market fit not proven
  ├── Rapid iteration needed
  └── Instagram was a monolith with 13 engineers at $1B acquisition!

  WHEN TO SPLIT:
  ├── Teams stepping on each other (merge conflicts, deploy fears)
  ├── Different scaling needs (auth: 100K QPS, reports: 10 QPS)
  ├── Different tech needs (ML in Python, API in Go)
  └── Deployment speed: 1 change shouldn't redeploy everything
```

## 7.2 Service Decomposition with DDD

```
  DOMAIN-DRIVEN DESIGN gives us the tools:

  BOUNDED CONTEXT: Each service has a clear business domain.
  
  E-commerce Example:
  ┌───────────────────────────────────────────────────────────────────┐
  │  ┌── User Context ──┐  ┌── Order Context ──┐  ┌─ Inventory ──┐ │
  │  │ Registration      │  │ Place order        │  │ Stock levels │ │
  │  │ Authentication    │  │ Order history      │  │ Reservations │ │
  │  │ Profile           │  │ Returns            │  │ Suppliers    │ │
  │  └──────────────────┘  └──────────────────┘  └──────────────┘ │
  │  ┌── Payment ────────┐  ┌── Shipping ────────┐  ┌── Catalog ─┐ │
  │  │ Process payment   │  │ Calculate rates    │  │ Products   │ │
  │  │ Refunds           │  │ Track shipment     │  │ Search     │ │
  │  └──────────────────┘  └──────────────────┘  └────────────┘ │
  └───────────────────────────────────────────────────────────────────┘

  DECOMPOSITION RULES:
  ✅ Each service handles ONE business capability
  ✅ Each service can be deployed independently
  ✅ Each service owns its data (NO shared databases!)
  ✅ Services communicate via APIs, not shared state
  🚩 TOO SMALL? If services can't function without calling each other
     for every request → merge them.
  🚩 TOO BIG? If a service has multiple reasons to change → split it.
```

## 7.3 API Gateway & BFF Pattern

```
  ┌───────────────────────────────────────────────────────────────────┐
  │  Mobile App ──┐     ┌──────────────────┐    ┌──────────────┐    │
  │  Web App ─────┼────▶│   API GATEWAY    │───▶│ User Service │    │
  │  3rd Party ───┘     │ - Authentication │───▶│ Order Service│    │
  │                     │ - Rate Limiting  │───▶│ Catalog Svc  │    │
  │                     │ - Request Routing│    └──────────────┘    │
  │                     │ - SSL Termination│                        │
  │                     │ - Protocol Trans │                        │
  │                     │   (REST→gRPC)    │                        │
  │                     └──────────────────┘                        │
  │                                                                  │
  │  BFF (Backend for Frontend):                                    │
  │  Mobile BFF: Returns minimal data, optimized for bandwidth     │
  │  Web BFF:    Returns full data with rich metadata              │
  │  Each BFF aggregates calls to internal services for its client │
  └───────────────────────────────────────────────────────────────────┘
```

## 7.4 Resilience Patterns

```
  CIRCUIT BREAKER:
  CLOSED (normal) ──failures > threshold──▶ OPEN (fail fast all calls)
       ▲                                         │
       │                                    timeout expires
       │                                         │
       └─── success ◀── HALF-OPEN (test one request) ──failure──▶ OPEN

  SAGA PATTERN (Distributed Transactions):
  Order needs: reserve inventory → charge payment → schedule delivery.
  Each service has its own DB. No global ACID transaction!

  CHOREOGRAPHY (event-driven, 2-3 services):
  order.created → inventory.reserved → payment.charged → done
  If payment fails → payment.failed → inventory.unreserved → order.cancelled

  ORCHESTRATION (coordinator, 4+ services):
  Saga Orchestrator calls each service in sequence.
  On failure: calls compensating actions in reverse order.

  BULKHEAD PATTERN:
  Isolate resources per downstream service.
  Thread pool for Service A (10 threads) | Thread pool for B (10 threads)
  If A is slow, only A's pool fills up. B's pool keeps working!

  RETRY WITH BACKOFF:
  Attempt 1: immediate
  Attempt 2: wait 1s + random jitter
  Attempt 3: wait 2s + random jitter
  Attempt 4: wait 4s + random jitter
  Max 3-5 retries, then circuit breaker opens.
  ALWAYS add jitter to prevent thundering herd on retry!
```

## 7.5 Observability — Three Pillars

```
  1. LOGS: What happened? (ELK Stack, Loki + Grafana)
     {"level":"error","service":"order","msg":"payment failed",
      "order_id":"123","trace_id":"abc-def-ghi"}

  2. METRICS: How much/How fast? (Prometheus + Grafana)
     RED method: Rate, Errors, Duration (for services)
     USE method: Utilization, Saturation, Errors (for resources)

  3. TRACES: Where is the bottleneck? (Jaeger, OpenTelemetry)
     Request → [API GW: 2ms] → [Auth: 5ms] → [Order: 300ms!]
                                                  └── DB: 280ms
     "The /orders endpoint is slow because of a bad DB query!"
```

---

**Next Chapter**: [Chapter 8: API Gateway, Service Mesh & Observability →](chapter_08_gateway_mesh_observability.md)
