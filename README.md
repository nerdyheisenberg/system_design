# 🏗️ System Design Mastery: Beginner to Expert

A comprehensive 11-chapter guide to system design + 100 targeted interview questions for Senior SWE (Cohesity/Veritas). Built for C++/Go developers preparing for technical interviews.

---

## 📚 Chapters

| # | Chapter | Key Topics |
|---|---------|------------|
| 1 | [Fundamentals](chapter_01_fundamentals.md) | Scalability, CAP, estimation, load balancing, DNS |
| 2 | [Databases](chapter_02_databases.md) | SQL vs NoSQL, ACID, indexing, replication, sharding |
| 3 | [Networking & APIs](chapter_03_networking_apis.md) | REST, gRPC/Protobuf, WebSockets, HTTP/2 |
| 4 | [Docker & Kubernetes](chapter_04_docker_kubernetes.md) | Containers, Dockerfile, K8s architecture, YAML |
| 5 | [Caching & CDN](chapter_05_caching_performance.md) | Redis, cache strategies, eviction, CDN |
| 6 | [Message Queues](chapter_06_message_queues.md) | Kafka, RabbitMQ, event sourcing, CQRS |
| 7 | [Microservices](chapter_07_microservices.md) | API gateway, service mesh, saga, circuit breaker |
| 8 | [Design Patterns](chapter_08_design_patterns.md) | Consistent hashing, bloom filters, rate limiting |
| 9 | [Real-World Designs](chapter_09_real_designs.md) | 10 complete system designs (URL shortener → Uber) |
| 10 | [Distributed Systems](chapter_10_distributed_systems.md) | Raft, vector clocks, Dynamo/Spanner papers |
| 11 | [Interview Questions](chapter_11_interview_questions.md) | 30+ Q&As with diagrams and trade-offs |

## 🎯 Interview Preparation

| Resource | Topics |
|----------|--------|
| [**Top 100 Questions (Cohesity/Veritas)**](top_100_interview_questions.md) | C++, Go, DSA, System Design, Distributed Systems, Data Protection, Cloud, Behavioral |

## 💻 Code Examples

Runnable Go implementations of key system design building blocks:

| Example | File | Description |
|---------|------|-------------|
| LRU Cache + Multi-Tier Cache | [code_examples/lru_cache/](code_examples/lru_cache/main.go) | Most asked Cohesity LLD question |
| Circuit Breaker | [code_examples/circuit_breaker/](code_examples/circuit_breaker/main.go) | Prevents cascading failures |
| Rate Limiter | [code_examples/rate_limiter/](code_examples/rate_limiter/main.go) | Token Bucket + Sliding Window |
| Consistent Hashing | [code_examples/consistent_hashing/](code_examples/consistent_hashing/main.go) | Ring with virtual nodes |
| Bloom Filter | [code_examples/bloom_filter/](code_examples/bloom_filter/main.go) | Probabilistic set membership |
| External Merge Sort | [code_examples/external_sort/](code_examples/external_sort/main.go) | Sort 100GB with 2GB RAM |
| Pipeline Pattern | [code_examples/pipeline_pattern/](code_examples/pipeline_pattern/main.go) | Go goroutines + channels |
| Write-Ahead Log | [code_examples/wal_example/](code_examples/wal_example/main.go) | Durability guarantee pattern |
| gRPC Service | [code_examples/grpc_example/](code_examples/grpc_example/) | Protobuf + Go server |
| Docker | [code_examples/docker_example/](code_examples/docker_example/) | Multi-stage Dockerfile + Compose |
| Kubernetes | [code_examples/k8s_example/](code_examples/k8s_example/) | Complete deployment manifests |

## 🗺️ Learning Path

```
Beginner:     Ch 1 → Ch 2 → Ch 3
Intermediate: Ch 4 → Ch 5 → Ch 6
Advanced:     Ch 7 → Ch 8 → Ch 9
Expert:       Ch 10 → Ch 11 → Top 100 Questions
```

## 📖 Sources

- *Designing Data-Intensive Applications* — Martin Kleppmann
- *Systems Performance* — Brendan Gregg
- *Database Internals* — Alex Petrov
- System Design Primer (GitHub)
- Grokking the System Design Interview
- Whitepapers: Dynamo, Bigtable, Spanner, Borg, MapReduce
- Official docs: Kafka, Cassandra, Redis, Docker, Kubernetes, gRPC
- Glassdoor, LeetCode Discuss, Reddit (Cohesity/Veritas interview reports)
# system_design
