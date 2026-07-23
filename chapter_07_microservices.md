# Chapter 7: Microservices Architecture

> *"A microservice architecture is not a silver bullet. It's a trade-off: you exchange the simplicity of a monolith for the flexibility and scalability of distributed services."*

---

## 7.1 Monolith → SOA → Microservices Evolution

```
  MONOLITH:              SERVICE-ORIENTED (SOA):      MICROSERVICES:
  ┌──────────────┐       ┌──────────────────┐         ┌────┐ ┌────┐ ┌────┐
  │              │       │    ESB           │         │User│ │Cart│ │Pay │
  │  One big     │       │  (Enterprise     │         │Svc │ │Svc │ │Svc │
  │  codebase    │       │   Service Bus)   │         └──┬─┘ └──┬─┘ └──┬─┘
  │              │       │    ┌───┐ ┌───┐   │           │      │      │
  │  All features│       │    │Svc│ │Svc│   │         ┌─┴──┐ ┌─┴──┐ ┌┴───┐
  │  together    │       │    │ A │ │ B │   │         │ DB │ │ DB │ │ DB │
  │              │       │    └───┘ └───┘   │         └────┘ └────┘ └────┘
  │  Single DB   │       │  Single ESB      │
  └──────────────┘       └──────────────────┘         Each service owns
  Easy to start,         Shared middleware,            its data!
  hard to scale!         complex config               Independent deploy!

  ┌──────────────┬──────────────┬───────────────────────────────────┐
  │              │ Monolith     │ Microservices                     │
  ├──────────────┼──────────────┼───────────────────────────────────┤
  │ Deployment   │ All or nothing│ Independent per service          │
  │ Scaling      │ Entire app   │ Per service (scale chat not auth) │
  │ Technology   │ One stack    │ Polyglot (Go, Rust, Python, etc.) │
  │ Data         │ Shared DB    │ Database per service              │
  │ Failure      │ Total outage │ Graceful degradation             │
  │ Team size    │ One team     │ Small teams per service           │
  │ Complexity   │ LOW          │ HIGH (distributed system!)        │
  │ Debugging    │ Simple       │ Requires distributed tracing      │
  └──────────────┴──────────────┴───────────────────────────────────┘
```

## 7.2 Service Decomposition — How to Split

```
  DOMAIN-DRIVEN DESIGN (DDD) gives us the tools:

  BOUNDED CONTEXT: A service boundary where a specific domain model applies.
  
  Example: E-commerce System
  ┌──────────────────────────────────────────────────────────────────┐
  │                                                                   │
  │  ┌── User Context ──┐  ┌── Order Context ──┐  ┌── Inventory ──┐│
  │  │ User Service      │  │ Order Service      │  │ Inventory Svc ││
  │  │ - Registration    │  │ - Place order       │  │ - Stock levels││
  │  │ - Authentication  │  │ - Order history     │  │ - Warehouses  ││
  │  │ - Profile         │  │ - Order status      │  │ - Reservations││
  │  │ - Preferences     │  │ - Returns           │  │ - Suppliers   ││
  │  └──────────────────┘  └──────────────────────┘  └──────────────┘│
  │                                                                   │
  │  ┌── Payment Context ┐  ┌── Shipping Context ─┐  ┌── Catalog ──┐│
  │  │ Payment Service    │  │ Shipping Service     │  │ Catalog Svc ││
  │  │ - Process payment  │  │ - Calculate rates    │  │ - Products  ││
  │  │ - Refunds          │  │ - Track shipment     │  │ - Categories││
  │  │ - Payment methods  │  │ - Delivery status    │  │ - Search    ││
  │  └───────────────────┘  └──────────────────────┘  └─────────────┘│
  └──────────────────────────────────────────────────────────────────┘

  DECOMPOSITION HEURISTICS:
  ✅ Each service handles ONE business capability
  ✅ Each service can be deployed independently
  ✅ Each service owns its data (no shared databases!)
  ✅ Team can understand the entire service
  ✅ Services communicate via APIs, not shared state
  
  🚩 TOO SMALL? If services can't function without calling each other
     for every request, they should probably be merged.
  🚩 TOO BIG? If a service has multiple reasons to change (auth + orders),
     it should probably be split.
```

## 7.3 API Gateway Pattern

```
  ┌─────────────────────────────────────────────────────────────────┐
  │                    API GATEWAY PATTERN                           │
  │                                                                  │
  │  Mobile App ──┐                                                 │
  │               │     ┌──────────────────┐    ┌──────────────┐   │
  │  Web App ─────┼────▶│   API GATEWAY    │───▶│ User Service │   │
  │               │     │                  │───▶│ Order Service│   │
  │  3rd Party ───┘     │ - Authentication │───▶│ Catalog Svc  │   │
  │                     │ - Rate Limiting  │───▶│ Payment Svc  │   │
  │                     │ - Request Routing│    └──────────────┘   │
  │                     │ - Response Cache │                        │
  │                     │ - SSL Termination│                        │
  │                     │ - Protocol Trans │                        │
  │                     │   (REST→gRPC)   │                        │
  │                     │ - Request/Response│                       │
  │                     │   Transformation │                        │
  │                     │ - Monitoring/Log │                        │
  │                     └──────────────────┘                        │
  │                                                                  │
  │  Backend for Frontend (BFF):                                    │
  │  ┌──────────┐   ┌───────────────┐   ┌─────────────────────┐   │
  │  │Mobile App│──▶│ Mobile BFF    │──▶│                     │   │
  │  └──────────┘   │(optimized for │   │ Internal Services   │   │
  │  ┌──────────┐   │ mobile data)  │   │ (shared backend)    │   │
  │  │ Web App  │──▶│ Web BFF       │──▶│                     │   │
  │  └──────────┘   │(full responses)│   │                     │   │
  │                  └───────────────┘   └─────────────────────┘   │
  └─────────────────────────────────────────────────────────────────┘
```

## 7.4 Service Mesh (Istio / Envoy)

```
  Service mesh handles all INTERNAL service-to-service communication:

  WITHOUT Service Mesh:
  ┌─── Service A ───┐     ┌─── Service B ───┐
  │ Business Logic  │     │ Business Logic  │
  │ + Retry logic   │────▶│ + Retry logic   │
  │ + Auth logic    │     │ + Auth logic    │
  │ + Tracing       │     │ + Tracing       │
  │ + Circuit break │     │ + Circuit break │
  └─────────────────┘     └─────────────────┘
  Every service implements networking concerns! 😩

  WITH Service Mesh (Sidecar Pattern):
  ┌─── Pod A ──────────────────┐     ┌─── Pod B ──────────────────┐
  │ ┌─────────────┐            │     │ ┌─────────────┐            │
  │ │Service A    │            │     │ │Service B    │            │
  │ │(pure biz    │            │     │ │(pure biz    │            │
  │ │ logic only!)│            │     │ │ logic only!)│            │
  │ └──────┬──────┘            │     │ └──────▲──────┘            │
  │        │ localhost          │     │        │ localhost          │
  │ ┌──────▼──────┐            │     │ ┌──────┴──────┐            │
  │ │ Envoy Proxy │◀═══════════╪═════╪═│ Envoy Proxy │            │
  │ │ (Sidecar)   │  mTLS,     │     │ │ (Sidecar)   │            │
  │ │ - mTLS      │  retries,  │     │ │ - mTLS      │            │
  │ │ - Retries   │  circuit   │     │ │ - Retries   │            │
  │ │ - Tracing   │  breaking  │     │ │ - Tracing   │            │
  │ │ - Metrics   │            │     │ │ - Metrics   │            │
  │ └─────────────┘            │     │ └─────────────┘            │
  └────────────────────────────┘     └────────────────────────────┘

  The Envoy sidecar handles ALL networking concerns:
  ✅ mTLS (mutual TLS) encryption between services automatically
  ✅ Retries with exponential backoff
  ✅ Circuit breaking (stop calling failing services)
  ✅ Load balancing (L7, gRPC-aware)
  ✅ Distributed tracing (auto-propagate trace headers)
  ✅ Traffic shifting (canary: 1% traffic to v2)
  ✅ Rate limiting per service
  ✅ Service-level access control (RBAC)
```

## 7.5 Resilience Patterns

### Circuit Breaker

```
  Prevents cascading failures when a downstream service is failing:

  ┌──────────────────────────────────────────────────────────┐
  │            CIRCUIT BREAKER STATE MACHINE                  │
  │                                                           │
  │  ┌──────────┐    failures >    ┌──────────┐              │
  │  │  CLOSED  │────threshold────▶│   OPEN   │              │
  │  │(normal)  │                  │(fail fast│              │
  │  │          │                  │ all calls│              │
  │  │ Pass all │                  │ rejected)│              │
  │  │ requests │                  │          │              │
  │  └──────────┘                  └────┬─────┘              │
  │       ▲                             │                     │
  │       │                        timeout                    │
  │       │                        expires                    │
  │       │                             │                     │
  │       │                        ┌────▼─────┐              │
  │       │    success ◀───────────│HALF-OPEN │              │
  │       └────────────            │(test one │              │
  │                                │ request) │              │
  │                 failure ──────▶│          │──back to OPEN │
  │                                └──────────┘              │
  └──────────────────────────────────────────────────────────┘

  CLOSED: All requests pass through. Count failures.
  OPEN:   All requests fail immediately (don't even try downstream).
          Return cached response or error.
  HALF-OPEN: Allow ONE test request through.
             If success → CLOSED. If failure → OPEN.

  Without circuit breaker:
  Service A → Service B (down) → timeout 30s → A hangs → A's clients hang → CASCADE!

  With circuit breaker:
  Service A → Circuit breaker → OPEN → instant error → A degrades gracefully
```

### Saga Pattern (Distributed Transactions)

```
  PROBLEM: Order needs to reserve inventory, charge payment, schedule delivery.
  Each service has its own database. No global ACID transaction!

  CHOREOGRAPHY SAGA (Event-based):
  ┌─────────┐   OrderCreated   ┌───────────┐   InventoryReserved  ┌─────────┐
  │ Order   │──────────────────▶│ Inventory │──────────────────────▶│ Payment │
  │ Service │                   │  Service  │                      │ Service │
  └─────────┘                   └───────────┘                      └────┬────┘
       ▲                                                                │
       │                                                                │
       └───────────────── PaymentProcessed ─────────────────────────────┘

  If Payment fails:
       ┌─────────┐   PaymentFailed   ┌───────────┐   CompensationEvent ┌─────────┐
       │ Order   │◀──────────────────│ Inventory │◀─────────────────────│ Payment │
       │ CANCEL  │                   │ UNRESERVE │                      │ REFUND  │
       └─────────┘                   └───────────┘                      └─────────┘

  ORCHESTRATION SAGA (Central coordinator):
                    ┌──────────────────┐
              ┌─────│  Saga            │─────┐
              │     │  Orchestrator    │     │
              │     └────────┬─────────┘     │
              │              │               │
         step 1         step 2          step 3
              │              │               │
        ┌─────▼─────┐ ┌─────▼─────┐ ┌──────▼────┐
        │  Order    │ │ Inventory │ │  Payment  │
        │  Service  │ │  Service  │ │  Service  │
        └───────────┘ └───────────┘ └───────────┘

  Orchestrator knows the full workflow and handles compensation.

  CHOREOGRAPHY vs ORCHESTRATION:
  ┌──────────────────┬──────────────────┬──────────────────────┐
  │                  │ Choreography     │ Orchestration         │
  ├──────────────────┼──────────────────┼──────────────────────┤
  │ Coupling         │ Low              │ Higher (coordinator) │
  │ Complexity       │ Distributed logic│ Central logic         │
  │ Debugging        │ Hard (follow     │ Easier (one place)   │
  │                  │  events)         │                       │
  │ Single Point     │ No               │ Orchestrator (but    │
  │ of Failure       │                  │  can be replicated)  │
  │ Best for         │ Simple flows     │ Complex flows        │
  │                  │ (2-3 services)   │ (4+ services)        │
  └──────────────────┴──────────────────┴──────────────────────┘
```

## 7.6 Observability — The Three Pillars

```
  You CANNOT debug a distributed system without observability:

  ┌─────────────────────────────────────────────────────────────────┐
  │                THREE PILLARS OF OBSERVABILITY                    │
  │                                                                  │
  │  1. LOGS (What happened)                                        │
  │     Structured JSON logs → ELK Stack (Elasticsearch/Logstash/   │
  │     Kibana) or Loki + Grafana                                   │
  │     {"level":"error","service":"order","msg":"payment failed",  │
  │      "order_id":"123","trace_id":"abc-def-ghi"}                 │
  │                                                                  │
  │  2. METRICS (How much/How fast)                                 │
  │     Prometheus: Scrapes metrics from services                   │
  │     Grafana: Visualizes dashboards                              │
  │     Key metrics: QPS, latency (p50/p95/p99), error rate,        │
  │                  saturation (CPU/memory)                         │
  │     → RED: Rate, Errors, Duration                               │
  │     → USE: Utilization, Saturation, Errors                      │
  │                                                                  │
  │  3. TRACES (Where is the bottleneck)                            │
  │     Distributed tracing: Follow a request across services       │
  │     Jaeger / Zipkin / OpenTelemetry                             │
  │                                                                  │
  │     Request → [API GW: 2ms] → [Auth: 5ms] → [Order: 300ms!]   │
  │                                                  └── DB: 280ms  │
  │     "The /orders endpoint is slow because of a bad DB query!"  │
  └─────────────────────────────────────────────────────────────────┘
```

---

**Next Chapter**: [Chapter 8: System Design Patterns & Building Blocks →](chapter_08_design_patterns.md)
