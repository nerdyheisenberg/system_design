# ConfigWave 🌊

**A distributed configuration distribution platform for traffic infrastructure.**

[![Go Version](https://img.shields.io/badge/Go-1.22+-00ADD8?style=flat&logo=go)](https://go.dev)
[![License](https://img.shields.io/badge/License-Apache_2.0-blue.svg)](LICENSE)

ConfigWave enables you to manage, version, and distribute configuration to thousands of servers in real-time. It's designed for infrastructure teams that need to push configuration updates to proxies, load balancers, caches, and microservices — reliably and at scale.

## 🎯 Key Features

- **Real-time distribution** — Push config changes to 1000+ agents via gRPC streaming in <100ms
- **Label-based targeting** — Route configs to specific clusters, regions, or service groups
- **Version history** — Full audit trail with rollback support
- **Optimistic concurrency** — CompareAndSwap for safe concurrent updates
- **Config pipeline** — Validation, transformation, and secret resolution before distribution
- **Multiple backends** — In-memory (dev) or etcd (production) storage
- **Observability** — Prometheus metrics, distributed tracing, health checks
- **Operator CLI** — `cwctl` for managing configs from the command line

## 🏗️ Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                    Control Plane                             │
│  ┌──────────┐   ┌────────────┐   ┌──────────────────────┐  │
│  │ API      │──▶│  Config    │──▶│  Distribution        │  │
│  │ Server   │   │  Pipeline  │   │  Engine (Fan-out)     │  │
│  │(gRPC+REST)│  │(Validate/  │   │                      │  │
│  └──────────┘   │ Transform) │   └──────┬──┬──┬──┬──────┘  │
│                 └──────┬─────┘          │  │  │  │         │
│                        │                │  │  │  │         │
│                 ┌──────▼─────┐          │  │  │  │         │
│                 │  Config    │          │  │  │  │         │
│                 │  Store     │          │  │  │  │         │
│                 │(etcd/mem)  │          │  │  │  │         │
│                 └────────────┘          │  │  │  │         │
└─────────────────────────────────────────┼──┼──┼──┼─────────┘
                                gRPC Streams  │  │  │
                    ┌─────────────────────────┘  │  │
                    │              ┌──────────────┘  │
                    ▼              ▼                 ▼
             ┌──────────┐  ┌──────────┐      ┌──────────┐
             │  Agent   │  │  Agent   │ ...  │  Agent   │
             │ (Proxy)  │  │  (LB)   │      │ (Cache)  │
             └──────────┘  └──────────┘      └──────────┘
```

## 🚀 Quick Start

### Prerequisites
- Go 1.22 or later
- Make

### Build & Run (Development)

```bash
# Clone the repository
git clone https://github.com/configwave/configwave.git
cd configwave

# Download dependencies
go mod tidy

# Run tests
make test

# Build all binaries
make build

# Start the server with in-memory store
make run-server
```

### Using the CLI

```bash
# Set a config
./bin/cwctl config set proxy/upstream/backend-1 '{"host":"10.0.0.1","port":8080}'

# Get a config
./bin/cwctl config get proxy/upstream/backend-1

# List configs in a namespace
./bin/cwctl config list proxy/

# View config history
./bin/cwctl config history proxy/upstream/backend-1

# Rollback to a previous version
./bin/cwctl config rollback proxy/upstream/backend-1 --to v2
```

## 📁 Project Structure

```
configwave/
├── cmd/                  # Binary entry points
│   ├── server/           # Control plane server
│   ├── agent/            # Data plane agent
│   └── cwctl/            # CLI tool
├── api/proto/            # Protobuf definitions
├── internal/             # Private implementation
│   ├── server/           # gRPC/REST server
│   ├── store/            # Storage backends (memory, etcd)
│   ├── engine/           # Distribution engine
│   ├── pipeline/         # Config validation & transforms
│   ├── agent/            # Agent implementation
│   ├── health/           # Health checking
│   └── observability/    # Metrics & tracing
├── pkg/                  # Public API packages
│   ├── client/           # Go SDK
│   ├── config/           # Config types
│   └── transport/        # Shared transport utilities
├── deploy/               # Docker & Kubernetes
├── docs/                 # Documentation & ADRs
└── test/                 # Integration & chaos tests
```

## 🧪 Testing

```bash
make test           # Run all tests with race detector
make test-cover     # Generate coverage report
make bench          # Run benchmarks
```

## 📖 Documentation

- [Architecture Overview](docs/architecture.md)
- [API Reference](docs/api-reference.md)
- [Getting Started Guide](docs/getting-started.md)
- [Operational Runbook](docs/runbook.md)
- [Architecture Decision Records](docs/adr/)

## 🤝 Contributing

Contributions are welcome! Please see [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.

## 📄 License

This project is licensed under the Apache License 2.0 — see the [LICENSE](LICENSE) file for details.
