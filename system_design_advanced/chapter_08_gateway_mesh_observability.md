# Chapter 8: API Gateway, Service Mesh & Observability

> *"If microservices are the instruments, the service mesh is the orchestra conductor."*

---

## 8.1 API Gateway Deep Dive

```
  POPULAR API GATEWAYS:
  ┌────────────────┬──────────────────────────────────────────────────┐
  │ Gateway        │ Strengths                                        │
  ├────────────────┼──────────────────────────────────────────────────┤
  │ AWS API GW     │ Fully managed, Usage Plans, Lambda integration  │
  │ Kong           │ Open source, plugin ecosystem, Lua extensible   │
  │ NGINX Plus     │ Performance king, proven at scale               │
  │ Envoy          │ gRPC-native, built for service mesh (Istio)     │
  │ Traefik        │ Kubernetes-native, auto-discovery              │
  │ Apigee         │ Enterprise API management, analytics           │
  └────────────────┴──────────────────────────────────────────────────┘

  GATEWAY RESPONSIBILITIES:
  ├── Authentication/Authorization (JWT validation, OAuth2 flow)
  ├── Rate Limiting (Usage Plans, per-API-key quotas)
  ├── Request/Response Transformation (add headers, transform body)
  ├── Load Balancing (route to healthy backend instances)
  ├── Circuit Breaking (stop sending to failing backends)
  ├── Caching (cache GET responses at the gateway level)
  ├── Logging/Monitoring (access logs, latency metrics)
  ├── SSL/TLS Termination (handle HTTPS, backends use HTTP)
  └── Protocol Translation (REST↔gRPC, HTTP↔WebSocket)
```

## 8.2 Service Mesh — Istio/Envoy

```
  SERVICE MESH ARCHITECTURE:
  ┌──────────────────────────────────────────────────────────────────┐
  │                                                                   │
  │  ┌──────────────────────┐    ┌──────────────────────┐           │
  │  │ Pod A                │    │ Pod B                │           │
  │  │ ┌──────┐ ┌────────┐ │    │ ┌──────┐ ┌────────┐ │           │
  │  │ │ App  │→│ Envoy  │←┼────┼→│ Envoy │→│ App    │ │           │
  │  │ │      │ │ Sidecar│ │    │ │ Sidecar│ │        │ │           │
  │  │ └──────┘ └────────┘ │    │ └────────┘ └──────┘ │           │
  │  └──────────────────────┘    └──────────────────────┘           │
  │                                                                   │
  │  App knows NOTHING about: TLS, retries, circuit breaking,       │
  │  tracing, rate limiting — the sidecar proxy handles ALL of it!  │
  │                                                                   │
  │  Control Plane (Istiod):                                         │
  │  ├── Manages proxy configuration for ALL sidecars               │
  │  ├── Certificate management (mTLS between services)             │
  │  ├── Service discovery (which pods are healthy?)                 │
  │  └── Traffic policy (canary routing, fault injection)           │
  └──────────────────────────────────────────────────────────────────┘

  WHEN TO USE:
  ├── > 10 microservices with complex cross-service communication
  ├── Need mTLS everywhere (zero-trust network)
  ├── Need canary deployments at infrastructure level
  └── DON'T use for < 5 services (massive complexity overhead!)
```

## 8.3 SRE Golden Signals & Monitoring Stack

```
  THE FOUR GOLDEN SIGNALS (Google SRE):
  ┌──────────────┬──────────────────────────────────────────────────┐
  │ Signal       │ What to measure                                  │
  ├──────────────┼──────────────────────────────────────────────────┤
  │ Latency      │ P50, P90, P99 response time                    │
  │              │ Distinguish success vs error latency            │
  ├──────────────┼──────────────────────────────────────────────────┤
  │ Traffic      │ HTTP requests/sec, messages/sec                 │
  │              │ Segment by endpoint, status code                │
  ├──────────────┼──────────────────────────────────────────────────┤
  │ Errors       │ % of requests that fail (5xx, timeout, retry)   │
  │              │ Include retries as failures for accuracy        │
  ├──────────────┼──────────────────────────────────────────────────┤
  │ Saturation   │ CPU %, memory %, queue depth, thread pool usage │
  │              │ Predict capacity issues BEFORE they happen      │
  └──────────────┴──────────────────────────────────────────────────┘

  PRODUCTION MONITORING STACK:
  Metrics:  Prometheus → Grafana dashboards
  Logs:     Fluentd/Fluent Bit → OpenSearch/Loki
  Traces:   OpenTelemetry SDK → Jaeger/Tempo
  Alerts:   Prometheus AlertManager → PagerDuty/OpsGenie
  
  ALERT DESIGN RULES:
  ├── Alert on SYMPTOMS not CAUSES (alert on "error rate > 1%", not "CPU > 80%")
  ├── Every alert must have a RUNBOOK link
  ├── Page only for user-impacting issues (error rate, latency SLO breach)
  ├── Dashboard everything else (CPU, memory, queue depth)
  └── Reduce alert fatigue: If > 50% alerts are non-actionable, fix thresholds
```

## 8.4 Distributed Tracing with OpenTelemetry

```
  TRACE LIFECYCLE:
  Request hits API GW (trace_id = abc123)
    → span: api-gw (2ms)
      → span: auth-svc (5ms)
      → span: order-svc (300ms)   ← BOTTLENECK!
          → span: db-query (280ms) ← ROOT CAUSE!
      → span: notification-svc (10ms)

  Total request time: ~320ms (p99 target: 200ms — SLO VIOLATED!)
  Without traces, you'd never know it was a DB query in order-svc.

  OPENTELEMETRY PROPAGATION:
  Each service passes trace context via headers:
  traceparent: 00-abc123-parentid-01
  This links all spans into a single trace tree.
```

---

**Next Chapter**: [Chapter 9: System Design Patterns & Building Blocks →](chapter_09_design_patterns.md)
