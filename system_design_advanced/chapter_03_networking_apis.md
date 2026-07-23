# Chapter 3: Networking & APIs Deep Dive

> *"APIs are contracts. Break the contract and you break your clients."*

---

## 3.1 REST — The Dominant API Paradigm

```
  REST MATURITY MODEL (Richardson):
  ┌───────┬────────────────────────────────────────────────────────────┐
  │ Level │ Description                                                │
  ├───────┼────────────────────────────────────────────────────────────┤
  │ 0     │ One URL, one method (POST /api). Basically RPC over HTTP │
  │ 1     │ Multiple resources (/users, /orders) but only POST       │
  │ 2     │ HTTP verbs (GET, POST, PUT, DELETE) + status codes ⭐   │
  │ 3     │ HATEOAS: Responses include links to related resources    │
  └───────┘ Most production APIs are Level 2. Level 3 is rare.       │
  
  BEST PRACTICES:
  ├── Nouns for resources: /users, /orders (NOT /getUsers, /createOrder)
  ├── HTTP methods for actions: GET=read, POST=create, PUT=replace, 
  │   PATCH=partial update, DELETE=remove
  ├── Plural nouns: /users/42 (NOT /user/42)
  ├── Nesting for relationships: /users/42/orders
  ├── Query params for filtering: /orders?status=shipped&limit=20
  ├── Versioning: /v1/users or Accept: application/vnd.api.v1+json
  └── Pagination: /users?cursor=abc&limit=20 (cursor > offset for large datasets)

  STATUS CODES:
  ├── 200 OK (success), 201 Created (POST success)
  ├── 204 No Content (DELETE success)
  ├── 400 Bad Request (client error), 401 Unauthorized, 403 Forbidden
  ├── 404 Not Found, 409 Conflict, 429 Too Many Requests
  └── 500 Internal Server Error, 502 Bad Gateway, 503 Service Unavailable
```

## 3.2 gRPC & Protocol Buffers

```
  WHY gRPC FOR MICROSERVICES:
  ┌─────────────────────┬──────────────────┬──────────────────────────┐
  │                     │ REST + JSON      │ gRPC + Protobuf          │
  ├─────────────────────┼──────────────────┼──────────────────────────┤
  │ Payload size        │ Large (text JSON)│ 3-10x smaller (binary)   │
  │ Speed               │ Moderate         │ 5-10x faster             │
  │ Streaming           │ Workarounds      │ Native bidirectional     │
  │ Code generation     │ Manual/OpenAPI   │ Auto-generated clients   │
  │ Type safety         │ Weak             │ Strong (compiled schema) │
  │ Browser support     │ Native           │ Needs grpc-web proxy     │
  │ Human readability   │ ✅ curl-friendly │ ❌ Binary, needs tooling │
  │ Best for            │ Public APIs      │ Internal service-to-svc  │
  └─────────────────────┴──────────────────┴──────────────────────────┘

  STREAMING PATTERNS:
  1. Unary:            Client sends 1 request, gets 1 response
  2. Server streaming: Client sends 1 request, gets stream of responses
     Use case: Stock price feed, log tailing
  3. Client streaming: Client sends stream, gets 1 response
     Use case: File upload, sensor data batch
  4. Bidirectional:    Both sides stream simultaneously
     Use case: Chat, real-time collaboration

  ARCHITECTURE PATTERN:
  Browser ──REST──▶ API Gateway ──gRPC──▶ Microservices
  (public, JSON)      (translates)        (fast, binary)
```

## 3.3 WebSockets, SSE & Long Polling

```
  REAL-TIME COMMUNICATION OPTIONS:
  ┌─────────────────┬──────────────────────────────────────────────────┐
  │ Method          │ How it works                                      │
  ├─────────────────┼──────────────────────────────────────────────────┤
  │ Short Polling   │ Client repeatedly asks: "Any updates?" every Ns │
  │                 │ ❌ Wastes bandwidth, high latency                │
  ├─────────────────┼──────────────────────────────────────────────────┤
  │ Long Polling    │ Client asks, server HOLDS connection until data  │
  │                 │ ✅ Low latency, works everywhere                 │
  │                 │ ❌ Server holds connections, header overhead      │
  ├─────────────────┼──────────────────────────────────────────────────┤
  │ SSE (Server-    │ Server pushes events over single HTTP connection│
  │ Sent Events)    │ ✅ Auto-reconnect, simple, HTTP-based           │
  │                 │ ❌ Server→client only (one-directional)          │
  │                 │ Use: Live scores, notifications, feeds           │
  ├─────────────────┼──────────────────────────────────────────────────┤
  │ WebSocket ⭐   │ Full-duplex persistent TCP connection            │
  │                 │ ✅ Bidirectional, lowest latency, efficient     │
  │                 │ ❌ Stateful (needs connection registry)          │
  │                 │ Use: Chat, gaming, real-time collaboration      │
  └─────────────────┴──────────────────────────────────────────────────┘

  WEBSOCKET CONNECTION LIFECYCLE:
  Client                          Server
    │  HTTP Upgrade: websocket       │
    │──────────────────────────────▶│
    │  101 Switching Protocols       │
    │◀──────────────────────────────│
    │                                │
    │  ══════ Full duplex ══════    │  ← Both can send anytime
    │  msg: "hello"                  │
    │──────────────────────────────▶│
    │  msg: "world"                  │
    │◀──────────────────────────────│
    │  msg: "typing..."              │
    │◀──────────────────────────────│
```

## 3.4 API Versioning & Webhook Design

```
  VERSIONING STRATEGIES:
  ├── URL path:    /v1/users, /v2/users (most common, clearest)
  ├── Query param: /users?version=2 (easy but less clean)
  ├── Header:      Accept: application/vnd.api.v2+json (most RESTful)
  └── No version:  Evolve carefully, never break (GraphQL approach)

  WEBHOOK DESIGN (Server-to-Server push notifications):
  ┌──────────────────────────────────────────────────────────────────┐
  │  Instead of polling: "Did payment succeed?"                      │
  │  Webhook: Server TELLS you when payment succeeds.               │
  │                                                                   │
  │  Best practices:                                                  │
  │  ├── HMAC signature verification (prevent spoofing)              │
  │  ├── Idempotency key in payload (handle duplicate deliveries)   │
  │  ├── Retry with exponential backoff (1s, 2s, 4s, 8s...)        │
  │  ├── Dead letter queue after N failures                          │
  │  ├── Timeout: 5-30 seconds max                                  │
  │  └── Return 2xx quickly, process async                          │
  └──────────────────────────────────────────────────────────────────┘
```

---

**Next Chapter**: [Chapter 4: Docker & Kubernetes Production →](chapter_04_docker_kubernetes.md)
