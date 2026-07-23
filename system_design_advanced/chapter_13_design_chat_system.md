# Chapter 13: Design a Chat System (WhatsApp / Slack)

> *Full interview walkthrough — 7-step format*

---

## STEP 1: Requirements

```
  FUNCTIONAL:
  ✅ 1:1 messaging (text, images, videos)
  ✅ Group chat (up to 500 members)
  ✅ Online/offline presence indicator
  ✅ Message delivery indicators (sent ✓, delivered ✓✓, read ✓✓)
  ✅ Message history (persistent)
  ✅ Push notifications for offline users

  NON-FUNCTIONAL:
  ✅ 500M DAU, each sends 40 messages/day → 20B messages/day
  ✅ Real-time delivery < 500ms (same region)
  ✅ Message ordering guaranteed per conversation
  ✅ At-least-once delivery (no lost messages)
  ✅ E2E encryption for 1:1 chats
```

## STEP 2: Estimation

```
  Messages/day: 20B → QPS: 231K (peak: ~700K)
  Text storage: 20B × 100 bytes = 2 TB/day
  Media storage: ~800 TB/day (→ object storage S3)
  Connections: 500M concurrent WebSocket connections!
  → Each server handles ~50K connections → need 10,000 servers
```

## STEP 3: Architecture

```
  ┌────────────────────────────────────────────────────────────────────┐
  │                   CHAT ARCHITECTURE                                 │
  │                                                                     │
  │  ┌────────┐   WebSocket   ┌──────────────┐                        │
  │  │ User A │◄════════════▶│ Chat Server  │                        │
  │  └────────┘               │ (stateful,   │                        │
  │                           │  holds conn) │                        │
  │  ┌────────┐               └──────┬───────┘                        │
  │  │ User B │◄═══════════▶ Chat Server 2                            │
  │  └────────┘                  │                                     │
  │                              │                                     │
  │  ┌───────────────────────────▼──────────────────────────┐         │
  │  │                   Kafka                                │         │
  │  │  Topic: chat.messages (partitioned by chat_id)        │         │
  │  └───────────────────────────┬──────────────────────────┘         │
  │                              │                                     │
  │          ┌───────────────────┼───────────────────────┐            │
  │          │                   │                       │            │
  │  ┌───────▼──────┐   ┌──────▼───────┐   ┌──────────▼──────┐     │
  │  │ Message      │   │ Presence     │   │ Push             │     │
  │  │ Store        │   │ Service      │   │ Notification     │     │
  │  │ (Cassandra)  │   │ (Redis)      │   │ Service          │     │
  │  └──────────────┘   └──────────────┘   └─────────────────┘     │
  └────────────────────────────────────────────────────────────────────┘

  CONNECTION REGISTRY:
  How does Chat Server 1 know User B is on Chat Server 2?
  ├── Redis hash: user_id → {server_id, websocket_id}
  ├── User A sends message to B → look up B's server → route there
  └── If B is offline → store in DB + push notification
```

## STEP 4: Message Delivery Flow

```
  1:1 MESSAGE FLOW:
  Alice → Chat Server 1: {to: "bob", msg: "hello", msg_id: "uuid"}
  
  Chat Server 1:
  ├── Generate server timestamp + sequence number
  ├── Write to Kafka topic (partition = hash(chat_id))
  ├── ACK to Alice: ✓ (sent)
  
  Kafka Consumer:
  ├── Persist to Cassandra (partition key: chat_id, clustering: timestamp)
  ├── Lookup Bob's connection in Redis
  ├── Bob ONLINE? → Forward to Bob's Chat Server → WebSocket push → ✓✓
  ├── Bob OFFLINE? → Queue push notification (APNs/FCM)
  └── Bob comes online → fetch undelivered messages from Cassandra

  GROUP MESSAGE (Fan-out):
  Alice sends to group (100 members):
  ├── SMALL GROUPS (< 500): Write once to Kafka, fan-out to each member's inbox
  ├── Each online member gets real-time push via their Chat Server
  └── Each member's chat server checks Redis for connection info
```

## STEP 5: Key Deep Dives

```
  MESSAGE ORDERING:
  ├── Per-chat ordering via Kafka partition (partition key = chat_id)
  ├── Server timestamp + Snowflake sequence number per message
  ├── Client-side: Display in order of message sequence number
  └── Clock skew? Server generates timestamp, not client.

  E2E ENCRYPTION (Signal Protocol):
  ├── Each user has a key pair (public + private)
  ├── Sender encrypts with recipient's public key
  ├── Server CANNOT read message content (only stores ciphertext)
  ├── Key exchange: X3DH protocol (prekey bundles)
  └── Group chat: Each member gets their own encrypted copy (or MLS protocol)

  PRESENCE SYSTEM:
  ├── User connects → SET user:42:online TRUE EX 60 (Redis)
  ├── Heartbeat every 30s → EXPIRE user:42:online 60
  ├── Disconnect → DELETE user:42:online (or TTL expires)
  ├── Query: GET user:42:online → exists = online, absent = offline
  └── Fanout: Only push presence to users with open conversations
      (DON'T push to all 200 friends — too expensive at 500M users!)

  WHY CASSANDRA FOR MESSAGES:
  ├── Write-optimized (LSM-tree, sequential I/O)
  ├── Partition by chat_id → all messages for a chat on same node
  ├── Time-range queries: "Get last 50 messages" → efficient scan
  ├── TTL: Auto-delete messages after 30 days (WhatsApp-like)
  └── Horizontal scaling: Add nodes, data rebalances automatically
```

## STEP 7: Trade-offs

```
  Q: "How to handle 500 concurrent WebSocket connections?"
  A: "500M connections ÷ 50K per server = 10K servers. Each server uses
     epoll/kqueue for event-driven I/O (not thread-per-connection).
     Go or Erlang are popular choices (WhatsApp used Erlang — 2M connections/server)."

  Q: "What if a Chat Server crashes?"
  A: "Connection registry in Redis is the source of truth.
     Clients auto-reconnect (with exponential backoff).
     New Chat Server picks up the connection.
     Undelivered messages fetched from Cassandra on reconnect."
```

---

**Next Chapter**: [Chapter 14: Design a News Feed →](chapter_14_design_news_feed.md)
