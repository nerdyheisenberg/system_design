# Chapter 1: System Design Fundamentals (Part 5)

## 1.9 Load Balancing — Complete Deep Dive

### Where Load Balancers Sit in the Stack

```
                        INTERNET
                           │
                    ┌──────┴──────┐
                    │   DNS LB    │  ← Layer: Geographic routing
                    │ (Route 53)  │     Returns nearest data center IP
                    └──────┬──────┘
                           │
                    ┌──────┴──────┐
                    │   CDN       │  ← Layer: Static content + edge cache
                    │(CloudFront) │     Serves cached content, no origin hit
                    └──────┬──────┘
                           │
                    ┌──────┴──────┐
                    │   L7 LB     │  ← Layer: Application (HTTP/HTTPS)
                    │ NGINX / ALB │     Can inspect URL, headers, cookies
                    └──────┬──────┘     SSL termination, path-based routing
                           │
              ┌────────────┼────────────┐
              │            │            │
         ┌────┴───┐   ┌───┴────┐  ┌───┴────┐
         │ App    │   │ App    │  │ App    │  ← Stateless app servers
         │Server 1│   │Server 2│  │Server 3│
         └────┬───┘   └───┬────┘  └───┬────┘
              │            │            │
              └────────────┼────────────┘
                           │
                    ┌──────┴──────┐
                    │   L4 LB     │  ← Layer: Transport (TCP/UDP)
                    │  (NLB)      │     For DB connection pooling
                    └──────┬──────┘
                           │
              ┌────────────┼────────────┐
              │            │            │
         ┌────┴───┐   ┌───┴────┐  ┌───┴────┐
         │  DB    │   │  DB    │  │  DB    │
         │Primary │   │Replica1│  │Replica2│
         └────────┘   └────────┘  └────────┘
```

### L4 vs L7 Load Balancing — Know the Difference

```
┌──────────────────────┬──────────────────────┬──────────────────────────┐
│                      │ L4 (Transport)       │ L7 (Application)         │
├──────────────────────┼──────────────────────┼──────────────────────────┤
│ Operates on          │ TCP/UDP packets      │ HTTP/HTTPS requests      │
│ Can inspect          │ IP address, port     │ URL path, headers,       │
│                      │                      │ cookies, request body    │
│ Speed                │ Very fast (no parse) │ Slower (parses HTTP)     │
│ Smart routing        │ No (port-based only) │ Yes: path, A/B, canary  │
│ SSL termination      │ No (pass-through)    │ Yes (offloads from app) │
│ WebSocket            │ Pass-through         │ Full protocol support    │
│ Health checks        │ TCP connect          │ HTTP GET /health         │
│ Connection pooling   │ Per-connection       │ Multiplexed (HTTP/2)     │
│ Sticky sessions      │ Source IP hash       │ Cookie-based (reliable)  │
│ AWS Service          │ NLB                  │ ALB                      │
│ OSS Options          │ HAProxy (L4 mode)    │ NGINX, HAProxy, Envoy   │
│ Best for             │ DB connections,      │ Web apps, APIs,          │
│                      │ gaming, IoT, gRPC    │ microservices, REST      │
├──────────────────────┼──────────────────────┼──────────────────────────┤
│ INTERVIEW TIP:       │ "L4 for raw TCP      │ "L7 for HTTP services    │
│                      │  where we need max   │  where we need routing   │
│                      │  throughput & lowest  │  intelligence and SSL    │
│                      │  latency"            │  termination"            │
└──────────────────────┴──────────────────────┴──────────────────────────┘
```

### Load Balancing Algorithms — Complete Guide

```
┌───────────────────────┬──────────────────────────────────────────────────┐
│ Algorithm             │ How it works & when to use                        │
├───────────────────────┼──────────────────────────────────────────────────┤
│ Round Robin           │ 1→2→3→1→2→3... Simple rotation                  │
│                       │ ✅ Simplest, zero state needed                   │
│                       │ ❌ Ignores server load & capacity                │
│                       │ Use: Identical servers, stateless services       │
├───────────────────────┼──────────────────────────────────────────────────┤
│ Weighted Round Robin  │ Server with weight 3 gets 3x traffic            │
│                       │ ✅ Handles different server capacities          │
│                       │ Use: Mixed hardware (old + new servers)         │
├───────────────────────┼──────────────────────────────────────────────────┤
│ Least Connections     │ Routes to server with fewest active connections  │
│                       │ ✅ Adapts to real-time load automatically       │
│                       │ ❌ Requires tracking connection count           │
│                       │ Use: Long-lived connections (WebSocket, gRPC)   │
├───────────────────────┼──────────────────────────────────────────────────┤
│ Least Response Time   │ Routes to fastest responding server             │
│                       │ ✅ Best user experience                         │
│                       │ ❌ Complex — needs response time tracking       │
│                       │ Use: Latency-sensitive APIs                     │
├───────────────────────┼──────────────────────────────────────────────────┤
│ IP Hash               │ hash(client_IP) % N → consistent server        │
│                       │ ✅ Session persistence without cookies          │
│                       │ ❌ Uneven distribution if IPs cluster           │
│                       │ Use: Gaming, legacy apps needing stickiness     │
├───────────────────────┼──────────────────────────────────────────────────┤
│ Consistent Hashing    │ Hash ring — minimal redistribution on change    │
│                       │ ✅ Only K/N keys move when nodes change         │
│                       │ ❌ Complex to implement correctly               │
│                       │ Use: Cache distribution (Memcached, CDN)        │
├───────────────────────┼──────────────────────────────────────────────────┤
│ Random                │ Pick a random server                             │
│                       │ ✅ Dead simple, no state                        │
│                       │ ✅ Surprisingly good distribution at scale      │
│                       │ Use: When simplicity matters, large server pool │
├───────────────────────┼──────────────────────────────────────────────────┤
│ Power of Two Choices  │ Pick 2 random servers, send to less loaded one  │
│                       │ ✅ Near-optimal with minimal state              │
│                       │ ✅ Used by NGINX and Envoy                      │
│                       │ Use: Modern microservices (best default!)       │
└───────────────────────┴──────────────────────────────────────────────────┘
```

### High Availability Load Balancing

```
                      INTERNET
                         │
                ┌────────┴────────┐
                │   Virtual IP    │  ← Shared floating IP (VIP)
                │   (Elastic IP)  │     Clients always connect to this
                └───┬─────────┬───┘
                    │         │
              ┌─────┴───┐┌───┴─────┐
              │ Active   ││ Passive │
              │   LB     ││   LB    │
              │ (Master) ││(Standby)│
              └─────┬───┘└────┬────┘
                    │    Heartbeat
                    │    ◄──────►  (every 1-3 seconds)
                    │
           ┌───────┼───────┐
           │       │       │
        Server  Server  Server

  FAILOVER PROCESS:
  1. Active LB sends heartbeat every 1 second
  2. Passive monitors heartbeats
  3. Active LB crashes → heartbeat stops
  4. Passive detects failure (< 3 seconds)
  5. Passive takes over the Virtual IP (ARP gratuitous)
  6. Clients don't notice — they still connect to same IP
  7. Total downtime: 1-5 seconds (invisible to most users)

  AWS EQUIVALENT:
  ├── ALB/NLB: Fully managed, AWS handles HA automatically
  ├── Multi-AZ: LB nodes in multiple availability zones
  └── No need for manual active-passive (AWS does it for you)

  ON-PREM EQUIVALENT:
  ├── keepalived + VRRP protocol
  ├── HAProxy + floating IP
  └── F5 BIG-IP with active-passive pair
```

---

## 1.10 DNS — The Internet's Phone Book (Deep Dive)

```
  WHAT HAPPENS WHEN YOU TYPE "www.google.com":

  ┌────────┐     ┌──────────────┐     ┌──────────────┐
  │Browser │────▶│ Local DNS    │────▶│ Root DNS     │
  │        │     │ Resolver     │     │ Server       │
  └────────┘     │(ISP/8.8.8.8)│     │ (13 globally)│
                 └──────┬───────┘     └──────┬───────┘
                        │                     │
                        │    "Ask .com NS"    │
                        │◀────────────────────┘
                        │
                        │     ┌──────────────┐
                        │────▶│ .com TLD     │
                        │     │ Name Server  │
                        │     └──────┬───────┘
                        │            │
                        │ "Ask google.com NS"
                        │◀───────────┘
                        │
                        │     ┌──────────────┐
                        │────▶│ google.com   │
                        │     │ Authoritative│
                        │     │ Name Server  │
                        │     └──────┬───────┘
                        │            │
                        │  "IP: 142.250.80.46"
                        │◀───────────┘
                        │
                 ┌──────┴───────┐
                 │ Cache result │ (TTL: e.g., 300 seconds)
                 └──────────────┘

  DNS CACHING HIERARCHY (checked in order):
  1. Browser cache (~1 minute TTL)
  2. OS cache (getaddrinfo / systemd-resolved)
  3. Router cache
  4. ISP DNS resolver cache
  5. Recursive lookup (only if ALL caches miss)

  DNS RECORD TYPES:
  ┌──────┬──────────────────────────────────────────────────────┐
  │ Type │ Purpose & Example                                     │
  ├──────┼──────────────────────────────────────────────────────┤
  │ A    │ Domain → IPv4:  google.com → 142.250.80.46          │
  │ AAAA │ Domain → IPv6:  google.com → 2607:f8b0:4004:...     │
  │ CNAME│ Alias:  www.example.com → example.com               │
  │ MX   │ Mail server:  example.com → mail.example.com        │
  │ NS   │ Name server:  example.com → ns1.example.com         │
  │ TXT  │ Verification:  "v=spf1 include:_spf.google.com"     │
  │ SRV  │ Service discovery:  _http._tcp.example.com → ...    │
  │      │ Used in microservices (K8s, Consul)                  │
  └──────┴──────────────────────────────────────────────────────┘

  DNS-BASED LOAD BALANCING:
  Route 53 can return different IPs based on:
  ├── Latency: Route to nearest region (lowest ping)
  ├── Geolocation: Route US users to US servers
  ├── Weighted: 90% to primary, 10% to canary
  ├── Failover: Primary IP if healthy, backup if not
  └── Multi-value: Return multiple IPs, client picks one

  ⚡ DNS is NOT a replacement for LB — it's a COMPLEMENT.
     DNS handles geographic routing; LB handles server-level routing.
```

---

## 1.11 Reverse Proxy — The Gateway to Your Backend

```
  FORWARD PROXY vs REVERSE PROXY:

  FORWARD PROXY (Client-side):          REVERSE PROXY (Server-side):
  ┌────────┐   ┌───────┐               ┌───────────┐   ┌────────┐
  │Client A│──▶│       │               │           │──▶│Server 1│
  └────────┘   │Forward│──▶ Internet   │  Reverse  │   └────────┘
  ┌────────┐──▶│Proxy  │               │   Proxy   │──▶┌────────┐
  │Client B│   │       │               │  (NGINX)  │   │Server 2│
  └────────┘   └───────┘               │           │──▶└────────┐
                                        └───────────┘   │Server 3│
  Hides: CLIENT identity               Hides: SERVER    └────────┘
  Use: VPN, content filter,            identity
       bypass restrictions             Use: LB, SSL, cache, security
  Ex: Corporate proxy, Tor             Ex: NGINX, Cloudflare, Envoy
```

### Why Every Production System Needs a Reverse Proxy

```
  ┌──────────────────────────────────────────────────────────────────┐
  │  THE 8 JOBS OF A REVERSE PROXY                                   │
  │                                                                   │
  │  1. LOAD BALANCING       → Distribute across backend servers    │
  │     "Route /api/* to app servers, /static/* to CDN"             │
  │                                                                   │
  │  2. SSL/TLS TERMINATION  → Handle HTTPS, backends speak HTTP    │
  │     Certificate management in ONE place, not every server       │
  │                                                                   │
  │  3. CACHING              → Cache responses for identical        │
  │     requests (static files, API responses with Cache-Control)   │
  │                                                                   │
  │  4. COMPRESSION          → gzip/brotli responses before        │
  │     sending to client (reduces bandwidth 60-80%)                │
  │                                                                   │
  │  5. SECURITY             → Hide backend topology from attacks   │
  │     WAF rules, IP blocking, request validation                  │
  │                                                                   │
  │  6. RATE LIMITING        → Protect backends from abuse          │
  │     "Max 100 requests/min per IP for /api/login"                │
  │                                                                   │
  │  7. A/B TESTING          → Route % of traffic to new version   │
  │     "Send 5% of users to v2.0, rest to v1.0"                   │
  │                                                                   │
  │  8. PROTOCOL TRANSLATION → Accept REST from clients,            │
  │     forward as gRPC to internal microservices                   │
  └──────────────────────────────────────────────────────────────────┘
```

---

## 📝 Chapter 1 Interview Tips Summary

```
┌─────────────────────────────────────────────────────────────────────────┐
│  DO:                                                                     │
│  ✅ Always start by clarifying requirements (5 min minimum)             │
│  ✅ Do back-of-envelope math EARLY (shows engineering maturity)         │
│  ✅ Discuss trade-offs: "If we choose X, we sacrifice Y"               │
│  ✅ Know CAP theorem AND PACELC — apply both to your design            │
│  ✅ Mention availability targets (99.99% = ~52 min/year downtime)      │
│  ✅ Design for failure — "What happens when this dies?"                 │
│  ✅ Mention cascading failure prevention (circuit breaker, timeout)     │
│                                                                          │
│  DON'T:                                                                  │
│  ❌ Jump straight into database schema or API design                    │
│  ❌ Over-engineer (don't shard a DB for 1000 users)                    │
│  ❌ Give one answer without discussing alternatives                     │
│  ❌ Forget about failure scenarios                                      │
│  ❌ Use buzzwords without understanding them                            │
│  ❌ Say "I'd use X because I've used it before"                        │
└─────────────────────────────────────────────────────────────────────────┘
```

---

**Next Chapter**: [Chapter 2: Databases Deep Dive →](chapter_02_databases_part1.md)
