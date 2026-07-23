# Chapter 3: Networking, APIs & Communication Protocols

> *"The wrong communication protocol between services is like shouting in a library or whispering at a concert — context matters."*

---

## 🎯 What This Chapter Covers
- HTTP/1.1 vs HTTP/2 vs HTTP/3
- REST API design best practices
- gRPC & Protocol Buffers deep dive with Go code
- GraphQL overview
- WebSockets, SSE, Long Polling
- Protocol selection decision tree

---

## 3.1 HTTP Evolution

```
┌─────────────────────────────────────────────────────────────────────┐
│                  HTTP VERSION COMPARISON                              │
├──────────────┬──────────────┬──────────────┬────────────────────────┤
│              │ HTTP/1.1     │ HTTP/2       │ HTTP/3 (QUIC)          │
├──────────────┼──────────────┼──────────────┼────────────────────────┤
│ Transport    │ TCP          │ TCP          │ UDP (QUIC)             │
│ Multiplexing │ No (1 req/  │ Yes (many    │ Yes (no head-of-line   │
│              │  connection) │ streams on 1 │ blocking!)             │
│              │              │ connection)  │                        │
│ Header       │ Text, repeat│ Binary,      │ Binary, compressed     │
│              │ every time   │ HPACK compr. │                        │
│ Connection   │ Keep-alive   │ Single conn  │ 0-RTT connection      │
│ setup        │ + pipelining │ for all      │ setup!                 │
│ Server Push  │ No           │ Yes          │ Yes                    │
│ TLS          │ Optional     │ Effectively  │ Built-in (always)      │
│              │              │ required     │                        │
├──────────────┼──────────────┼──────────────┼────────────────────────┤
│ Use case     │ Legacy APIs  │ Most modern  │ Mobile, lossy networks │
│              │              │ web/APIs     │ Gaming, streaming      │
└──────────────┴──────────────┴──────────────┴────────────────────────┘
```

### HTTP/2 Multiplexing Explained

```
  HTTP/1.1 — One request at a time per connection (or messy pipelining):
  
  Connection 1: ──[Req A]────[Resp A]──[Req B]────[Resp B]──
  Connection 2: ──[Req C]────[Resp C]──[Req D]────[Resp D]──
  Connection 3: ──[Req E]────[Resp E]──
  
  HTTP/2 — Multiple streams on ONE connection:
  
  Connection 1: ──[A]──[C]──[E]──[B]──[D]──[A]──[C]──[B]──
                  (all 5 requests interleaved on single TCP connection!)
  
  WHY THIS MATTERS FOR gRPC:
  gRPC uses HTTP/2 → can send MANY RPCs on a single connection
  → Massive efficiency for microservices with thousands of inter-service calls
```

---

## 3.2 REST API Design

### REST Principles

```
  REST = REpresentational State Transfer

  KEY CONSTRAINTS:
  1. Client-Server:     Separation of concerns
  2. Stateless:         Each request contains ALL necessary info
  3. Cacheable:         Responses can be cached
  4. Uniform Interface: Standard HTTP methods + resource URLs
  5. Layered System:    Client doesn't know about intermediaries

  THE UNIFORM INTERFACE:
  ┌───────────┬───────────────┬──────────────────────────────────────┐
  │ Method    │ CRUD          │ Example                              │
  ├───────────┼───────────────┼──────────────────────────────────────┤
  │ GET       │ Read          │ GET /api/v1/users/42                 │
  │ POST      │ Create        │ POST /api/v1/users                   │
  │ PUT       │ Update (full) │ PUT /api/v1/users/42                 │
  │ PATCH     │ Update(partial│ PATCH /api/v1/users/42               │
  │ DELETE    │ Delete        │ DELETE /api/v1/users/42              │
  └───────────┴───────────────┴──────────────────────────────────────┘

  URL DESIGN:
  ✅ /api/v1/users/42/orders     (noun-based, hierarchical)
  ❌ /api/v1/getUserOrders?id=42  (verb in URL — not RESTful)
  ❌ /api/v1/users/42/delete      (verb — use DELETE method instead)
```

### REST Best Practices

```
  1. VERSIONING:
     /api/v1/users   ← URL path versioning (recommended)
     Accept: application/vnd.myapi.v1+json  ← Header versioning

  2. PAGINATION:
     GET /api/v1/users?page=2&limit=20
     GET /api/v1/users?cursor=eyJpZCI6MTB9&limit=20  ← cursor-based (better!)

  3. FILTERING & SORTING:
     GET /api/v1/users?status=active&sort=created_at&order=desc

  4. STATUS CODES:
     ┌──────┬──────────────────────────────────────┐
     │ Code │ Meaning                               │
     ├──────┼──────────────────────────────────────┤
     │ 200  │ OK                                    │
     │ 201  │ Created                               │
     │ 204  │ No Content (successful delete)         │
     │ 400  │ Bad Request (validation error)         │
     │ 401  │ Unauthorized (no/invalid auth)         │
     │ 403  │ Forbidden (authenticated, no access)  │
     │ 404  │ Not Found                              │
     │ 409  │ Conflict (duplicate resource)          │
     │ 429  │ Too Many Requests (rate limited)       │
     │ 500  │ Internal Server Error                  │
     │ 502  │ Bad Gateway                            │
     │ 503  │ Service Unavailable                    │
     └──────┴──────────────────────────────────────┘

  5. ERROR RESPONSE FORMAT:
     {
       "error": {
         "code": "VALIDATION_ERROR",
         "message": "Email is required",
         "details": [
           { "field": "email", "reason": "must not be empty" }
         ]
       }
     }
```

---

## 3.3 gRPC & Protocol Buffers — Deep Dive

### Why gRPC?

```
┌─────────────────────────────────────────────────────────────────────┐
│                    REST vs gRPC COMPARISON                           │
├──────────────────────┬──────────────────┬───────────────────────────┤
│                      │ REST             │ gRPC                      │
├──────────────────────┼──────────────────┼───────────────────────────┤
│ Protocol             │ HTTP/1.1 (usual) │ HTTP/2                    │
│ Format               │ JSON (text)      │ Protobuf (binary)         │
│ Contract             │ OpenAPI/Swagger  │ .proto file (strict)      │
│ Serialization speed  │ Slow (text parse)│ Very fast (binary)        │
│ Payload size         │ Large            │ 3-10x smaller             │
│ Streaming            │ Limited          │ Native (4 types)          │
│ Code generation      │ Optional         │ Built-in (13+ languages)  │
│ Browser support      │ Native           │ Via gRPC-Web proxy        │
│ Human readable       │ Yes              │ No (binary)               │
│ Caching              │ HTTP caching     │ Not built-in              │
├──────────────────────┼──────────────────┼───────────────────────────┤
│ Use case             │ Public APIs,     │ Microservice-to-service,  │
│                      │ web/mobile       │ high-performance internal │
└──────────────────────┴──────────────────┴───────────────────────────┘

  RULE OF THUMB:
  • External API (web/mobile clients) → REST (human readable, browser-native)
  • Internal service-to-service       → gRPC (fast, type-safe, streaming)
  • Hybrid: API Gateway translates REST → gRPC for internal services
```

### Protocol Buffers (.proto file)

```protobuf
// user_service.proto
syntax = "proto3";

package userservice;
option go_package = "github.com/rohit/user-service/pb";

// Message definitions (like C++ structs)
message User {
  int64 id = 1;            // Field number 1 (used in binary encoding)
  string name = 2;
  string email = 3;
  UserRole role = 4;
  repeated string tags = 5; // repeated = array/slice
  Address address = 6;      // Nested message
  
  // Timestamp
  google.protobuf.Timestamp created_at = 7;
}

// Enum
enum UserRole {
  USER_ROLE_UNSPECIFIED = 0; // Proto3 requires 0 as default
  USER_ROLE_ADMIN = 1;
  USER_ROLE_MEMBER = 2;
  USER_ROLE_VIEWER = 3;
}

// Nested message
message Address {
  string street = 1;
  string city = 2;
  string country = 3;
  string zip_code = 4;
}

// Request/Response messages
message GetUserRequest {
  int64 id = 1;
}

message GetUserResponse {
  User user = 1;
}

message ListUsersRequest {
  int32 page_size = 1;
  string page_token = 2;
}

message ListUsersResponse {
  repeated User users = 1;
  string next_page_token = 2;
}

message CreateUserRequest {
  string name = 1;
  string email = 2;
  UserRole role = 3;
}

// Service definition (defines RPC methods)
service UserService {
  // Unary RPC (single request → single response, like REST)
  rpc GetUser(GetUserRequest) returns (GetUserResponse);
  
  // Server streaming (single request → stream of responses)
  rpc ListUsers(ListUsersRequest) returns (stream GetUserResponse);
  
  // Client streaming (stream of requests → single response)
  rpc UploadUsers(stream CreateUserRequest) returns (ListUsersResponse);
  
  // Bi-directional streaming
  rpc Chat(stream ChatMessage) returns (stream ChatMessage);
}

message ChatMessage {
  string user = 1;
  string text = 2;
}
```

### gRPC Communication Patterns

```
  1. UNARY (like REST):
     Client ──[Request]──▶ Server
     Client ◀──[Response]── Server

  2. SERVER STREAMING:
     Client ──[Request]──▶ Server
     Client ◀──[Response 1]── Server
     Client ◀──[Response 2]── Server
     Client ◀──[Response 3]── Server
     Use: Real-time feeds, search results, notifications

  3. CLIENT STREAMING:
     Client ──[Request 1]──▶ Server
     Client ──[Request 2]──▶ Server
     Client ──[Request 3]──▶ Server
     Client ◀──[Response]── Server
     Use: File upload, telemetry, batch insert

  4. BIDIRECTIONAL STREAMING:
     Client ──[Msg 1]──▶──[Msg 1]──▶ Server
     Client ◀──[Msg 2]──◀──[Msg 2]── Server
     Client ──[Msg 3]──▶              Server
     Client ◀──────────◀──[Msg 3]── Server
     Use: Chat, multiplayer games, collaborative editing
```

### Go gRPC Server Implementation

```go
// server/main.go
package main

import (
    "context"
    "fmt"
    "log"
    "net"

    pb "github.com/rohit/user-service/pb" // generated from .proto
    "google.golang.org/grpc"
    "google.golang.org/grpc/codes"
    "google.golang.org/grpc/status"
)

// Server implements the UserService interface
type server struct {
    pb.UnimplementedUserServiceServer
    users map[int64]*pb.User
}

// Unary RPC implementation
func (s *server) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.GetUserResponse, error) {
    // Check if user exists
    user, ok := s.users[req.Id]
    if !ok {
        // Return gRPC error with proper status code
        return nil, status.Errorf(codes.NotFound, "user %d not found", req.Id)
    }
    return &pb.GetUserResponse{User: user}, nil
}

// Server streaming RPC
func (s *server) ListUsers(req *pb.ListUsersRequest, stream pb.UserService_ListUsersServer) error {
    for _, user := range s.users {
        // Send each user as a separate message in the stream
        if err := stream.Send(&pb.GetUserResponse{User: user}); err != nil {
            return err
        }
    }
    return nil // Close the stream
}

func main() {
    lis, err := net.Listen("tcp", ":50051")
    if err != nil {
        log.Fatalf("failed to listen: %v", err)
    }

    // Create gRPC server with interceptors (middleware)
    grpcServer := grpc.NewServer(
        grpc.UnaryInterceptor(loggingInterceptor),
    )
    
    // Register service
    pb.RegisterUserServiceServer(grpcServer, &server{
        users: make(map[int64]*pb.User),
    })

    log.Printf("gRPC server listening on :50051")
    if err := grpcServer.Serve(lis); err != nil {
        log.Fatalf("failed to serve: %v", err)
    }
}

// Interceptor (middleware) — like HTTP middleware
func loggingInterceptor(
    ctx context.Context,
    req interface{},
    info *grpc.UnaryServerInfo,
    handler grpc.UnaryHandler,
) (interface{}, error) {
    log.Printf("gRPC call: %s", info.FullMethod)
    resp, err := handler(ctx, req) // Call actual handler
    if err != nil {
        log.Printf("gRPC error: %v", err)
    }
    return resp, err
}
```

### gRPC Error Handling

```
  gRPC has standardized status codes (like HTTP but more specific):

  ┌──────────────────┬──────┬─────────────────────────────────────┐
  │ gRPC Code        │ HTTP │ When to Use                         │
  ├──────────────────┼──────┼─────────────────────────────────────┤
  │ OK               │ 200  │ Success                             │
  │ CANCELLED         │ 499  │ Client cancelled request            │
  │ INVALID_ARGUMENT  │ 400  │ Bad request parameters              │
  │ NOT_FOUND         │ 404  │ Resource doesn't exist              │
  │ ALREADY_EXISTS    │ 409  │ Duplicate resource                  │
  │ PERMISSION_DENIED │ 403  │ No permission                       │
  │ UNAUTHENTICATED   │ 401  │ Not authenticated                   │
  │ RESOURCE_EXHAUSTED│ 429  │ Rate limited / quota exceeded       │
  │ UNAVAILABLE       │ 503  │ Service temporarily unavailable     │
  │ DEADLINE_EXCEEDED │ 504  │ Timeout                             │
  │ INTERNAL          │ 500  │ Server bug                          │
  │ UNIMPLEMENTED     │ 501  │ Method not implemented              │
  └──────────────────┴──────┴─────────────────────────────────────┘
```

---

## 3.4 WebSockets, SSE & Long Polling

```
┌─────────────────────────────────────────────────────────────────────┐
│           REAL-TIME COMMUNICATION COMPARISON                         │
├──────────────────┬───────────────┬───────────────┬──────────────────┤
│                  │ Short Polling │ Long Polling  │ WebSocket        │
├──────────────────┼───────────────┼───────────────┼──────────────────┤
│ Direction        │ Client→Server │ Client→Server │ Bidirectional    │
│ Connection       │ New each time │ Held open     │ Persistent       │
│ Latency          │ High (poll    │ Medium        │ Very low         │
│                  │ interval)     │               │                  │
│ Server overhead  │ High          │ Medium        │ Low              │
│ Complexity       │ Simple        │ Moderate      │ Complex          │
├──────────────────┼───────────────┼───────────────┼──────────────────┤
│ Example          │ Dashboard     │ Notifications │ Chat, gaming,    │
│                  │ refresh       │               │ live trading     │
└──────────────────┴───────────────┴───────────────┴──────────────────┘
```

### How WebSocket Works

```
  1. HANDSHAKE (HTTP Upgrade):
  
  Client                              Server
    │                                    │
    │ GET /chat HTTP/1.1                │
    │ Upgrade: websocket                │
    │ Connection: Upgrade               │
    │──────────────────────────────────▶│
    │                                    │
    │ HTTP/1.1 101 Switching Protocols  │
    │ Upgrade: websocket                │
    │◀──────────────────────────────────│
    │                                    │
    │  ═══ Full-duplex connection ═══   │
    │                                    │
    │ {"msg": "hello"}                  │
    │──────────────────────────────────▶│
    │                                    │
    │ {"msg": "hi back!"}               │
    │◀──────────────────────────────────│
    │                                    │
    │ {"msg": "typing..."}              │
    │◀──────────────────────────────────│
    │                                    │

  2. After handshake, both sides can send messages AT ANY TIME
  3. Connection stays open until explicitly closed
  4. Binary or text frames
```

### Server-Sent Events (SSE)

```
  ONE-WAY: Server → Client only (simpler than WebSocket)

  Client ──GET /events──▶ Server
  Client ◀───event: update──── Server   (text/event-stream)
  Client ◀───event: update──── Server
  Client ◀───event: update──── Server
  ...

  ✅ Simpler than WebSocket (just HTTP)
  ✅ Automatic reconnection
  ✅ Works with HTTP/2 naturally
  ❌ One-way only (server → client)
  ❌ Text only (no binary)

  USE FOR: Live dashboards, stock prices, notifications, build logs
  DON'T USE FOR: Chat (need bidirectional), gaming (need low latency)
```

---

## 3.5 Protocol Selection Decision Tree

```
┌─────────────────────────────────────────────────────────────────────┐
│              WHICH PROTOCOL SHOULD I USE?                            │
│                                                                      │
│  Is it a public API for external clients (web/mobile)?              │
│  ├── YES → REST + JSON over HTTPS                                  │
│  └── NO (internal service-to-service)                                │
│       │                                                              │
│       ├── Need high performance + strict types?                     │
│       │   └── YES → gRPC + Protobuf                                │
│       │                                                              │
│       ├── Need real-time bidirectional communication?               │
│       │   └── YES → WebSocket (chat, gaming, collaboration)        │
│       │                                                              │
│       ├── Need server-push for live updates?                        │
│       │   └── YES → SSE (dashboards, notifications)                │
│       │                                                              │
│       ├── Need flexible querying of deeply nested data?             │
│       │   └── YES → GraphQL (mobile apps with varied data needs)   │
│       │                                                              │
│       └── Need fire-and-forget async messaging?                     │
│           └── YES → Message Queue (Kafka, RabbitMQ — see Ch. 6)    │
│                                                                      │
│  HYBRID PATTERN (Most Common):                                      │
│  ┌──────────┐      ┌───────────┐      ┌──────────┐                │
│  │ Client   │─REST─│API Gateway│─gRPC─│ Service  │                │
│  │(Browser) │      │  (Envoy)  │      │ (Go/Rust)│                │
│  └──────────┘      └───────────┘      └──────────┘                │
│                                                                      │
│  The API Gateway translates REST ↔ gRPC, giving you the best of   │
│  both worlds: browser compatibility + internal performance.         │
└─────────────────────────────────────────────────────────────────────┘
```

---

## 3.6 GraphQL — When REST Gets Too Chatty

```
  PROBLEM: Mobile app needs user + recent orders + friend count
  
  REST approach (3 HTTP calls):
    GET /api/users/42
    GET /api/users/42/orders?limit=5
    GET /api/users/42/friends/count
  
  GraphQL approach (1 call):
    query {
      user(id: 42) {
        name
        email
        orders(limit: 5) {
          id
          total
          status
        }
        friendCount
      }
    }

  ✅ One request for exactly the data you need (no over-fetching)
  ✅ Strongly typed schema
  ✅ Great for mobile (save bandwidth)
  ❌ Complexity (learning curve, tooling)
  ❌ Caching is harder (all requests go to single endpoint)
  ❌ N+1 query problem (use DataLoader to batch)
  ❌ File uploads are awkward

  USE: Mobile apps, BFF (Backend for Frontend), diverse client needs
  DON'T USE: Simple CRUD APIs, internal services (use gRPC instead)
```

---

## 📝 Interview Tips for Chapter 3

```
┌─────────────────────────────────────────────────────────────────────┐
│  COMMUNICATION PROTOCOL — INTERVIEW TALKING POINTS:                 │
│                                                                      │
│  "For client-facing APIs, I'd use REST because it's universally     │
│   supported by browsers and mobile SDKs. For internal service       │
│   communication, I'd switch to gRPC for better performance and     │
│   type safety."                                                      │
│                                                                      │
│  "For the real-time chat feature, WebSockets are the right choice   │
│   because we need bidirectional, low-latency communication.         │
│   For the notification system, SSE would be sufficient since it's   │
│   server-to-client only."                                           │
│                                                                      │
│  "gRPC gives us 3-10x smaller payloads compared to JSON, native    │
│   streaming support, and auto-generated client libraries in any     │
│   language — critical for our polyglot microservices architecture." │
└─────────────────────────────────────────────────────────────────────┘
```

---

**Next Chapter**: [Chapter 4: Containers, Docker & Kubernetes →](chapter_04_docker_kubernetes.md)
