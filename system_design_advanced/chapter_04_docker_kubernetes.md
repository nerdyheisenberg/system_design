# Chapter 4: Docker & Kubernetes Production Deep Dive

> *"Containers changed how we deploy. Kubernetes changed how we think about infrastructure."*

---

## 4.1 Container Fundamentals

```
  WHAT A CONTAINER ACTUALLY IS:
  Not a VM! A container is a PROCESS with isolation via Linux kernel features:

  ┌──────────────────────────────────────────────────────────────────────┐
  │  NAMESPACE ISOLATION (what the process CAN SEE):                     │
  │  ├── PID namespace:  Container sees only its own processes          │
  │  ├── NET namespace:  Container has its own network stack + IP       │
  │  ├── MNT namespace:  Container has its own filesystem               │
  │  ├── UTS namespace:  Container has its own hostname                 │
  │  ├── IPC namespace:  Isolated inter-process communication          │
  │  └── USER namespace: Container can have its own root (rootless)    │
  │                                                                       │
  │  CGROUPS (what the process CAN USE):                                 │
  │  ├── CPU: Limit to 2 cores                                          │
  │  ├── Memory: Limit to 512MB (OOMKilled if exceeded!)               │
  │  ├── Disk I/O: Limit read/write bandwidth                          │
  │  └── Network: Bandwidth throttling                                  │
  │                                                                       │
  │  UNION FILESYSTEM (efficient layered storage):                       │
  │  ├── Base layer: Ubuntu 22.04 (shared across containers!)          │
  │  ├── Layer 2: Python 3.11 install                                   │
  │  ├── Layer 3: pip install requirements                              │
  │  ├── Layer 4: COPY app code                                         │
  │  └── Container layer: Writable (copy-on-write)                     │
  │      → 100 containers from same image share base layers = tiny!    │
  └──────────────────────────────────────────────────────────────────────┘

  DOCKERFILE BEST PRACTICES:
  ├── Multi-stage builds: Build in one stage, copy binary to minimal image
  ├── Order layers by change frequency (apt install before COPY code)
  ├── Use specific tags (python:3.11-slim NOT python:latest)
  ├── Run as non-root user (security)
  ├── Use .dockerignore (exclude node_modules, .git, __pycache__)
  └── Health checks: HEALTHCHECK CMD curl -f http://localhost:8080/health
```

## 4.2 Kubernetes Architecture

```
  ┌─────────────────────────────────────────────────────────────────────┐
  │                 KUBERNETES ARCHITECTURE                               │
  │                                                                       │
  │  CONTROL PLANE (Brain):                                              │
  │  ┌──────────────────────────────────────────────────────────────┐   │
  │  │ API Server ─── Scheduler ─── Controller Manager ─── etcd    │   │
  │  │ (REST API)    (place pods)   (reconciliation)     (state)   │   │
  │  └──────────────────────────────────────────────────────────────┘   │
  │                          │                                           │
  │  WORKER NODES (Muscle):  │                                           │
  │  ┌───────────────────────▼───────────────────────────────────────┐ │
  │  │  Node 1                    │  Node 2                          │ │
  │  │  ┌─────────────────────┐  │  ┌─────────────────────┐        │ │
  │  │  │ kubelet (agent)     │  │  │ kubelet (agent)     │        │ │
  │  │  │ kube-proxy (network)│  │  │ kube-proxy (network)│        │ │
  │  │  │ Container Runtime   │  │  │ Container Runtime   │        │ │
  │  │  │ ┌─────┐ ┌─────┐    │  │  │ ┌─────┐ ┌─────┐    │        │ │
  │  │  │ │Pod A│ │Pod B│    │  │  │ │Pod C│ │Pod D│    │        │ │
  │  │  │ └─────┘ └─────┘    │  │  │ └─────┘ └─────┘    │        │ │
  │  │  └─────────────────────┘  │  └─────────────────────┘        │ │
  │  └───────────────────────────┴──────────────────────────────────┘ │
  │                                                                       │
  │  KEY OBJECTS:                                                         │
  │  Pod:         Smallest unit. 1+ containers sharing network/storage  │
  │  Deployment:  Manages ReplicaSets. Rolling updates, rollbacks       │
  │  Service:     Stable network endpoint for a set of Pods (ClusterIP) │
  │  Ingress:     HTTP routing from outside cluster to Services         │
  │  ConfigMap:   Non-secret configuration (environment variables)       │
  │  Secret:      Sensitive data (passwords, API keys) — base64 encoded│
  │  HPA:         Horizontal Pod Autoscaler (CPU/memory/custom metrics) │
  └─────────────────────────────────────────────────────────────────────┘
```

## 4.3 Production K8s Patterns

```
  DEPLOYMENT STRATEGIES:
  ┌─────────────────────┬──────────────────────────────────────────────┐
  │ Strategy            │ How it works                                  │
  ├─────────────────────┼──────────────────────────────────────────────┤
  │ Rolling Update ⭐  │ Replace pods 1-by-1. Zero downtime.          │
  │ (default)           │ maxSurge=1, maxUnavailable=0                 │
  ├─────────────────────┼──────────────────────────────────────────────┤
  │ Blue-Green          │ Run v2 alongside v1, switch traffic at once. │
  │                     │ Instant rollback. 2x resources during deploy.│
  ├─────────────────────┼──────────────────────────────────────────────┤
  │ Canary              │ Send 5% traffic to v2, monitor, then 100%.  │
  │                     │ Best for risky changes. Use Istio/Argo.     │
  ├─────────────────────┼──────────────────────────────────────────────┤
  │ Recreate            │ Kill all v1 pods, start v2. Brief downtime. │
  │                     │ Only for stateful apps that can't run 2 ver.│
  └─────────────────────┴──────────────────────────────────────────────┘

  DEBUGGING CHEAT SHEET:
  ├── CrashLoopBackOff: kubectl logs <pod> --previous → check app logs
  ├── ImagePullBackOff: Wrong image name/tag or registry auth issue
  ├── OOMKilled: Increase memory limits or fix memory leak
  ├── Pending: Insufficient resources, check: kubectl describe pod
  ├── Evicted: Node ran out of resources, check node conditions
  └── Connection refused: Service selector doesn't match pod labels

  RESOURCE MANAGEMENT:
  requests: What K8s GUARANTEES (for scheduling)
  limits: What K8s CAPS AT (OOMKill if exceeded)
  
  resources:
    requests:
      cpu: "250m"      # 0.25 CPU cores guaranteed
      memory: "256Mi"  # 256MB guaranteed
    limits:
      cpu: "1000m"     # Max 1 CPU core
      memory: "512Mi"  # Max 512MB (OOMKill if exceeded!)
```

---

**Next Chapter**: [Chapter 5: Caching & CDN →](chapter_05_caching_cdn.md)
