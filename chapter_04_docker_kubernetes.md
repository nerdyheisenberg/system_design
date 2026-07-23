# Chapter 4: Containers, Docker & Kubernetes — From Zero

> *"Containers are to servers what apps are to your phone — isolated, portable, and easy to manage."*

---

## 🎯 What This Chapter Covers
Starting from absolute zero, we'll build up to production Kubernetes:
- Why containers exist (the problem they solve)
- Containers vs VMs
- Docker fundamentals (images, containers, Dockerfile, compose)
- Kubernetes architecture (every component explained)
- Pods, Deployments, Services, Ingress
- Scaling, health checks, rolling updates
- Complete YAML manifests for deploying a Go service

---

## 4.1 The Problem: "It Works On My Machine"

```
  BEFORE CONTAINERS:

  Developer's Laptop              Production Server
  ┌─────────────────────┐        ┌─────────────────────┐
  │ Ubuntu 22.04        │        │ CentOS 7            │ ← Different OS!
  │ Python 3.11         │        │ Python 3.6          │ ← Different version!
  │ libssl 3.0          │        │ libssl 1.1          │ ← Different libs!
  │ My App ✅ Works!    │        │ My App ❌ CRASHES!  │
  └─────────────────────┘        └─────────────────────┘

  WITH CONTAINERS:

  Developer's Laptop              Production Server
  ┌─────────────────────┐        ┌─────────────────────┐
  │ ┌─────────────────┐ │        │ ┌─────────────────┐ │
  │ │ Container:      │ │        │ │ SAME Container: │ │
  │ │ Ubuntu 22.04    │ │        │ │ Ubuntu 22.04    │ │
  │ │ Python 3.11     │ │   =    │ │ Python 3.11     │ │
  │ │ libssl 3.0      │ │   =    │ │ libssl 3.0      │ │
  │ │ My App ✅       │ │        │ │ My App ✅       │ │
  │ └─────────────────┘ │        │ └─────────────────┘ │
  │ Host OS (anything)  │        │ Host OS (anything)  │
  └─────────────────────┘        └─────────────────────┘

  The container IS the deployment unit. Package once, run anywhere.
```

---

## 4.2 Containers vs Virtual Machines

```
  VIRTUAL MACHINES                        CONTAINERS

  ┌──────────────────────────┐           ┌──────────────────────────┐
  │ ┌────┐ ┌────┐ ┌────┐    │           │ ┌────┐ ┌────┐ ┌────┐    │
  │ │App1│ │App2│ │App3│    │           │ │App1│ │App2│ │App3│    │
  │ ├────┤ ├────┤ ├────┤    │           │ ├────┤ ├────┤ ├────┤    │
  │ │Bins│ │Bins│ │Bins│    │           │ │Bins│ │Bins│ │Bins│    │
  │ │Libs│ │Libs│ │Libs│    │           │ │Libs│ │Libs│ │Libs│    │
  │ ├────┤ ├────┤ ├────┤    │           │ └────┘ └────┘ └────┘    │
  │ │OS  │ │OS  │ │OS  │    │           │ ┌──────────────────────┐ │
  │ │    │ │    │ │    │    │           │ │  Container Runtime   │ │
  │ └────┘ └────┘ └────┘    │           │ │  (Docker/containerd) │ │
  │ ┌──────────────────────┐ │           │ └──────────────────────┘ │
  │ │     Hypervisor       │ │           │ ┌──────────────────────┐ │
  │ │  (VMware/KVM/Hyper-V)│ │           │ │    Host OS Kernel    │ │
  │ └──────────────────────┘ │           │ │    (shared!)         │ │
  │ ┌──────────────────────┐ │           │ └──────────────────────┘ │
  │ │    Host OS           │ │           │ ┌──────────────────────┐ │
  │ └──────────────────────┘ │           │ │    Hardware           │ │
  │ ┌──────────────────────┐ │           │ └──────────────────────┘ │
  │ │    Hardware           │ │           └──────────────────────────┘
  │ └──────────────────────┘ │
  └──────────────────────────┘

  ┌──────────────┬──────────────┬──────────────────────┐
  │              │ VM           │ Container             │
  ├──────────────┼──────────────┼──────────────────────┤
  │ Isolation    │ Full (own OS)│ Process-level         │
  │ Size         │ GBs          │ MBs                   │
  │ Startup      │ Minutes      │ Seconds (< 1s often)  │
  │ Overhead     │ High (full OS│ Minimal               │
  │ Density      │ ~10 per host │ ~100s per host        │
  │ Portability  │ VM images    │ OCI images            │
  │ Security     │ Stronger     │ Good (with best pracs)│
  └──────────────┴──────────────┴──────────────────────┘

  HOW CONTAINERS ACHIEVE ISOLATION (Linux features):
  - Namespaces: Isolate PIDs, network, filesystem, users
  - cgroups: Limit CPU, memory, I/O resources
  - Union filesystems: Layer filesystem images efficiently
```

---

## 4.3 Docker Fundamentals

### Core Concepts

```
  IMAGE:     A read-only template with instructions for creating a container.
             Think of it as a CLASS in OOP.
             Built from a Dockerfile, stored in a registry.

  CONTAINER: A running INSTANCE of an image.
             Think of it as an OBJECT instantiated from a class.
             Has its own filesystem, network, and process space.

  REGISTRY:  A storage/distribution service for images.
             Docker Hub (public), ECR (AWS), GCR (Google), self-hosted.

  ┌────────────┐    docker build    ┌────────────┐
  │ Dockerfile │───────────────────▶│   Image    │
  └────────────┘                    └─────┬──────┘
                                          │ docker run
                                    ┌─────┴──────┐
                                    │ Container  │ (running instance)
                                    └────────────┘
                                          │ docker push
                                    ┌─────┴──────┐
                                    │  Registry  │ (Docker Hub, ECR)
                                    └────────────┘
```

### Dockerfile — Anatomy & Best Practices

```dockerfile
# ==============================================================
# Dockerfile for a Go Microservice
# ==============================================================

# Stage 1: Build stage (compiles the Go binary)
# Using a multi-stage build to keep final image small
FROM golang:1.22-alpine AS builder

# Set working directory inside container
WORKDIR /app

# Copy go.mod and go.sum first (for dependency caching)
# Docker caches layers — if these files haven't changed,
# it won't re-download dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the binary
# CGO_ENABLED=0 = static binary (no C dependencies)
# -ldflags="-s -w" = strip debug info (smaller binary)
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /server ./cmd/server

# Stage 2: Runtime stage (minimal image)
# Using scratch or distroless for minimal attack surface
FROM alpine:3.19

# Add non-root user (security best practice)
RUN addgroup -S appgroup && adduser -S appuser -G appgroup

# Copy ONLY the binary from builder stage
COPY --from=builder /server /server

# Copy config if needed
COPY config.yaml /config.yaml

# Switch to non-root user
USER appuser

# Expose the port the app listens on
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=3s --retries=3 \
  CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

# Command to run
ENTRYPOINT ["/server"]
```

```
  LAYER CACHING EXPLAINED:

  Each instruction in Dockerfile = one LAYER
  Docker caches layers and only rebuilds changed layers + layers after

  ┌──────────────────────────────────────┐
  │ FROM golang:1.22-alpine  (Layer 1)  │ ← Cached (rarely changes)
  ├──────────────────────────────────────┤
  │ COPY go.mod go.sum       (Layer 2)  │ ← Cached (deps rarely change)
  ├──────────────────────────────────────┤
  │ RUN go mod download      (Layer 3)  │ ← Cached (deps rarely change)
  ├──────────────────────────────────────┤
  │ COPY . .                 (Layer 4)  │ ← INVALIDATED (code changed!)
  ├──────────────────────────────────────┤
  │ RUN go build             (Layer 5)  │ ← Rebuilds (after invalidated)
  └──────────────────────────────────────┘

  KEY: Copy dependency files BEFORE source code for faster builds!

  MULTI-STAGE BUILD RESULT:
  Builder image: ~800MB (Go compiler, source code, deps)
  Final image:   ~15MB  (just the binary + minimal OS)
```

### Docker Commands Cheat Sheet

```bash
# Build an image
docker build -t myapp:v1.0 .

# Run a container
docker run -d -p 8080:8080 --name myapp myapp:v1.0
#  -d        = detached (background)
#  -p 8080:8080 = map host port 8080 → container port 8080
#  --name    = name the container

# See running containers
docker ps

# See logs
docker logs myapp -f   # -f = follow (like tail -f)

# Execute a command inside running container
docker exec -it myapp /bin/sh   # Open a shell inside container

# Stop and remove
docker stop myapp
docker rm myapp

# List images
docker images

# Remove image
docker rmi myapp:v1.0

# Push to registry
docker tag myapp:v1.0 myregistry.com/myapp:v1.0
docker push myregistry.com/myapp:v1.0
```

### Docker Compose — Multi-Service Local Development

```yaml
# docker-compose.yml
# Defines and runs multi-container applications
version: '3.8'

services:
  # Our Go API service
  api:
    build: .
    ports:
      - "8080:8080"
    environment:
      - DATABASE_URL=postgres://postgres:secret@db:5432/myapp?sslmode=disable
      - REDIS_URL=redis://cache:6379
    depends_on:
      db:
        condition: service_healthy
      cache:
        condition: service_started
    restart: unless-stopped

  # PostgreSQL database
  db:
    image: postgres:16-alpine
    environment:
      POSTGRES_DB: myapp
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: secret
    volumes:
      - postgres_data:/var/lib/postgresql/data   # Persist data!
    ports:
      - "5432:5432"
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U postgres"]
      interval: 5s
      timeout: 5s
      retries: 5

  # Redis cache
  cache:
    image: redis:7-alpine
    ports:
      - "6379:6379"
    volumes:
      - redis_data:/data

  # Kafka (for event streaming)
  kafka:
    image: confluentinc/cp-kafka:7.5.0
    environment:
      KAFKA_BROKER_ID: 1
      KAFKA_ZOOKEEPER_CONNECT: zookeeper:2181
      KAFKA_ADVERTISED_LISTENERS: PLAINTEXT://kafka:9092
    depends_on:
      - zookeeper

  zookeeper:
    image: confluentinc/cp-zookeeper:7.5.0
    environment:
      ZOOKEEPER_CLIENT_PORT: 2181

volumes:
  postgres_data:
  redis_data:
```

```bash
# Run everything:
docker compose up -d

# See all services:
docker compose ps

# View logs for a specific service:
docker compose logs api -f

# Tear everything down:
docker compose down

# Tear down AND remove volumes (deletes data!):
docker compose down -v
```

---

## 4.4 Docker Networking

```
  Docker creates virtual networks for containers:

  ┌─────────────────────────────────────────────────────────┐
  │                    Docker Host                           │
  │                                                          │
  │  ┌──────────────── bridge network ────────────────────┐ │
  │  │                                                     │ │
  │  │  ┌────────┐    ┌────────┐    ┌────────┐           │ │
  │  │  │  api   │    │   db   │    │ cache  │           │ │
  │  │  │:8080   │────│:5432   │    │:6379   │           │ │
  │  │  └────────┘    └────────┘    └────────┘           │ │
  │  │                                                     │ │
  │  │  Containers resolve each other BY NAME:            │ │
  │  │  api can reach db at: postgres://db:5432           │ │
  │  │  api can reach cache at: redis://cache:6379        │ │
  │  └─────────────────────────────────────────────────────┘ │
  │                                                          │
  │  Port mapping: Host:8080 → Container(api):8080          │
  │  External clients access via host:8080                   │
  └─────────────────────────────────────────────────────────┘

  NETWORK TYPES:
  bridge:  Default. Containers on same network can communicate.
  host:    Container shares host's network (no isolation).
  overlay: For Docker Swarm / multi-host networking.
  none:    No networking (fully isolated).
```

---

## 4.5 Kubernetes — From Zero to Production

### Why Kubernetes?

```
  Docker runs containers. Kubernetes ORCHESTRATES them.

  PROBLEM: You have 100 services, each needs multiple replicas:
  - How many replicas of each service?
  - Which server runs which container?
  - What happens when a container crashes?
  - How do services find each other?
  - How do you do zero-downtime deployments?
  - How do you scale up during Black Friday?

  KUBERNETES ANSWERS ALL OF THESE. Automatically.

  ┌──────────────────────────────────────────────────────────────┐
  │ Without Kubernetes:        With Kubernetes:                   │
  │                                                               │
  │ "Server 3 is down,        "Kubernetes detected the failure,  │
  │  which services were       restarted the affected pods on    │
  │  on it? SSH in,            healthy nodes, and traffic was    │
  │  check docker ps,          rerouted automatically.           │
  │  manually restart them     No human intervention required."  │
  │  on server 5..."                                             │
  └──────────────────────────────────────────────────────────────┘
```

### Kubernetes Architecture

```
┌─────────────────────────────────────────────────────────────────────┐
│                    KUBERNETES CLUSTER                                 │
│                                                                      │
│  ┌───────────────────── CONTROL PLANE ──────────────────────────┐   │
│  │                      (The "Brain")                            │   │
│  │                                                               │   │
│  │  ┌─────────────┐   ┌──────────────┐   ┌───────────────┐    │   │
│  │  │ API Server  │   │  Scheduler   │   │  Controller   │    │   │
│  │  │             │   │              │   │  Manager      │    │   │
│  │  │ The ONLY    │   │ Decides WHICH│   │ Ensures       │    │   │
│  │  │ entry point │   │ node runs    │   │ desired state │    │   │
│  │  │ for ALL ops │   │ each new pod │   │ = actual state│    │   │
│  │  └──────┬──────┘   └──────────────┘   └───────────────┘    │   │
│  │         │                                                     │   │
│  │  ┌──────┴──────┐                                              │   │
│  │  │    etcd     │   Distributed key-value store.               │   │
│  │  │             │   Stores ALL cluster state.                  │   │
│  │  │ (Source of  │   If etcd is lost, cluster is lost.         │   │
│  │  │  truth)     │   Always run 3+ replicas!                   │   │
│  │  └─────────────┘                                              │   │
│  └───────────────────────────────────────────────────────────────┘   │
│                              │                                       │
│                         kubectl API                                  │
│                              │                                       │
│  ┌───────────────────── WORKER NODES ───────────────────────────┐   │
│  │                                                               │   │
│  │  ┌─────────────── Worker Node 1 ──────────────────────┐     │   │
│  │  │                                                      │     │   │
│  │  │  ┌───────────┐   Kubelet: Agent that ensures        │     │   │
│  │  │  │  kubelet  │   containers are running in pods     │     │   │
│  │  │  └───────────┘                                       │     │   │
│  │  │  ┌───────────┐   Kube-proxy: Handles networking     │     │   │
│  │  │  │kube-proxy │   and load balancing for services    │     │   │
│  │  │  └───────────┘                                       │     │   │
│  │  │  ┌───────────┐   Container runtime: Actually runs   │     │   │
│  │  │  │containerd │   containers (containerd or CRI-O)   │     │   │
│  │  │  └───────────┘                                       │     │   │
│  │  │                                                      │     │   │
│  │  │  ┌─── Pod ─────┐  ┌─── Pod ─────┐                  │     │   │
│  │  │  │ ┌─────────┐ │  │ ┌─────────┐ │                  │     │   │
│  │  │  │ │Container│ │  │ │Container│ │                  │     │   │
│  │  │  │ │ (app)   │ │  │ │ (app)   │ │                  │     │   │
│  │  │  │ └─────────┘ │  │ ├─────────┤ │                  │     │   │
│  │  │  └─────────────┘  │ │ Sidecar │ │ ← sidecar       │     │   │
│  │  │                    │ └─────────┘ │   pattern        │     │   │
│  │  │                    └─────────────┘                   │     │   │
│  │  └──────────────────────────────────────────────────────┘     │   │
│  │                                                               │   │
│  │  ┌─────────────── Worker Node 2 ──────────────────────┐     │   │
│  │  │  ... (same structure)                                │     │   │
│  │  └──────────────────────────────────────────────────────┘     │   │
│  └───────────────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────────────┘
```

### Core Kubernetes Objects

```
  POD:         Smallest deployable unit. Contains 1+ containers.
               Containers in a pod share network (localhost) and storage.
               Usually 1 app container per pod.

  DEPLOYMENT:  Manages a set of identical pods (replicas).
               Handles scaling, rolling updates, rollbacks.
               "I want 3 replicas of my-api running at all times."

  SERVICE:     Stable network endpoint for a set of pods.
               Pods come and go (IP changes), Service IP is stable.
               Acts as an internal load balancer.

  INGRESS:     Routes external HTTP/HTTPS traffic to services.
               Like a reverse proxy with routing rules.

  CONFIGMAP:   Store non-sensitive configuration (key-value pairs).
  SECRET:      Store sensitive data (passwords, API keys). Encoded.
  
  NAMESPACE:   Virtual cluster for organizing resources.
               "dev", "staging", "production" namespaces.
```

### Complete Kubernetes YAML — Deploying a Go Service

```yaml
# =====================================================
# 1. NAMESPACE — Organize resources
# =====================================================
apiVersion: v1
kind: Namespace
metadata:
  name: production

---
# =====================================================
# 2. CONFIGMAP — Non-sensitive configuration
# =====================================================
apiVersion: v1
kind: ConfigMap
metadata:
  name: api-config
  namespace: production
data:
  LOG_LEVEL: "info"
  DB_HOST: "postgres-service"
  DB_PORT: "5432"
  DB_NAME: "myapp"
  CACHE_HOST: "redis-service"

---
# =====================================================
# 3. SECRET — Sensitive configuration
# =====================================================
apiVersion: v1
kind: Secret
metadata:
  name: api-secrets
  namespace: production
type: Opaque
data:
  DB_PASSWORD: cGFzc3dvcmQxMjM=    # base64 encoded "password123"
  API_KEY: bXktc2VjcmV0LWtleQ==    # base64 encoded "my-secret-key"

---
# =====================================================
# 4. DEPLOYMENT — The main application
# =====================================================
apiVersion: apps/v1
kind: Deployment
metadata:
  name: api-deployment
  namespace: production
  labels:
    app: api
    version: v1
spec:
  replicas: 3                     # Run 3 instances!
  selector:
    matchLabels:
      app: api
  
  strategy:
    type: RollingUpdate           # Zero-downtime deployments
    rollingUpdate:
      maxUnavailable: 1           # At most 1 pod down during update
      maxSurge: 1                 # At most 1 extra pod during update
  
  template:
    metadata:
      labels:
        app: api
        version: v1
    spec:
      containers:
        - name: api
          image: myregistry.com/myapp:v1.2.3
          ports:
            - containerPort: 8080
          
          # Environment variables from ConfigMap and Secret
          envFrom:
            - configMapRef:
                name: api-config
            - secretRef:
                name: api-secrets
          
          # Resource limits (CRITICAL for production!)
          resources:
            requests:              # Minimum resources guaranteed
              cpu: "100m"          # 100 millicores = 0.1 CPU
              memory: "128Mi"      # 128 MB
            limits:                # Maximum resources allowed
              cpu: "500m"          # 0.5 CPU
              memory: "512Mi"      # 512 MB
          
          # Liveness probe — Is the container alive?
          # If it fails, K8s RESTARTS the container
          livenessProbe:
            httpGet:
              path: /health
              port: 8080
            initialDelaySeconds: 10
            periodSeconds: 30
            failureThreshold: 3
          
          # Readiness probe — Is the container ready to serve traffic?
          # If it fails, K8s REMOVES it from service endpoints
          readinessProbe:
            httpGet:
              path: /ready
              port: 8080
            initialDelaySeconds: 5
            periodSeconds: 10
          
          # Startup probe — For slow-starting containers
          startupProbe:
            httpGet:
              path: /health
              port: 8080
            failureThreshold: 30
            periodSeconds: 10

---
# =====================================================
# 5. SERVICE — Internal load balancer
# =====================================================
apiVersion: v1
kind: Service
metadata:
  name: api-service
  namespace: production
spec:
  selector:
    app: api               # Route to pods with label app=api
  ports:
    - port: 80             # Service port (what other services use)
      targetPort: 8080     # Container port
      protocol: TCP
  type: ClusterIP          # Internal only (default)

---
# =====================================================
# 6. INGRESS — External HTTP routing
# =====================================================
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: api-ingress
  namespace: production
  annotations:
    nginx.ingress.kubernetes.io/rate-limit: "100"
    nginx.ingress.kubernetes.io/ssl-redirect: "true"
spec:
  ingressClassName: nginx
  tls:
    - hosts:
        - api.myapp.com
      secretName: tls-secret
  rules:
    - host: api.myapp.com
      http:
        paths:
          - path: /api/v1
            pathType: Prefix
            backend:
              service:
                name: api-service
                port:
                  number: 80

---
# =====================================================
# 7. HORIZONTAL POD AUTOSCALER — Auto-scaling
# =====================================================
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: api-hpa
  namespace: production
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: api-deployment
  minReplicas: 3            # Minimum 3 pods
  maxReplicas: 20           # Scale up to 20 pods
  metrics:
    - type: Resource
      resource:
        name: cpu
        target:
          type: Utilization
          averageUtilization: 70   # Scale when CPU > 70%
    - type: Resource
      resource:
        name: memory
        target:
          type: Utilization
          averageUtilization: 80   # Scale when memory > 80%
```

### How Traffic Flows Through Kubernetes

```
  External Request → api.myapp.com/api/v1/users

  ┌──────────┐     ┌──────────────┐     ┌──────────────┐
  │  Client  │────▶│ Ingress      │────▶│ api-service  │
  │ (Browser)│     │ Controller   │     │ (ClusterIP)  │
  └──────────┘     │ (NGINX)      │     └──────┬───────┘
                   └──────────────┘            │
                                          Load balances
                                          across pods:
                                   ┌───────────┼───────────┐
                                   │           │           │
                              ┌────┴───┐  ┌───┴────┐ ┌───┴────┐
                              │ Pod 1  │  │ Pod 2  │ │ Pod 3  │
                              │(api)   │  │(api)   │ │(api)   │
                              └────┬───┘  └───┬────┘ └───┬────┘
                                   │          │          │
                                   └──────────┼──────────┘
                                              │
                                    ┌─────────┴─────────┐
                                    │   db-service       │
                                    │   (PostgreSQL)     │
                                    └───────────────────┘
```

### Service Types Explained

```
┌──────────────────┬───────────────────────────────────────────────────┐
│ Service Type     │ Description                                       │
├──────────────────┼───────────────────────────────────────────────────┤
│ ClusterIP        │ Internal only. Other pods access via service name │
│ (default)        │ Example: http://api-service:80                    │
│                  │ USE FOR: Internal microservice communication      │
├──────────────────┼───────────────────────────────────────────────────┤
│ NodePort         │ Exposes on each node's IP at a static port        │
│                  │ Example: http://<node-ip>:30080                   │
│                  │ USE FOR: Development, testing                     │
├──────────────────┼───────────────────────────────────────────────────┤
│ LoadBalancer     │ Creates an external cloud load balancer            │
│                  │ Example: http://<external-ip>:80                  │
│                  │ USE FOR: Production external access               │
├──────────────────┼───────────────────────────────────────────────────┤
│ ExternalName     │ Maps service to external DNS name                  │
│                  │ Example: Maps to external.database.com            │
│                  │ USE FOR: External services                        │
└──────────────────┴───────────────────────────────────────────────────┘
```

### Rolling Update — Zero Downtime

```
  Current state: 3 pods running v1
  Goal: Update to v2 (maxUnavailable=1, maxSurge=1)

  Step 1: Create 1 new v2 pod
  [v1] [v1] [v1] [v2 starting...]   (surge: 1 extra)

  Step 2: v2 passes readiness check, terminate 1 v1
  [v1] [v1] [v2 ✅] [v1 terminating...]

  Step 3: Create another v2, terminate another v1
  [v1] [v2 ✅] [v2 starting...] [v1 terminating...]

  Step 4: Repeat until all are v2
  [v2 ✅] [v2 ✅] [v2 ✅]

  ROLLBACK if something goes wrong:
  kubectl rollout undo deployment/api-deployment
  → Instantly reverts to v1!
```

### kubectl Commands Cheat Sheet

```bash
# View resources
kubectl get pods -n production
kubectl get services -n production
kubectl get deployments -n production

# Detailed info about a specific pod
kubectl describe pod api-deployment-abc123 -n production

# View pod logs
kubectl logs api-deployment-abc123 -n production -f

# Scale deployment
kubectl scale deployment api-deployment --replicas=5 -n production

# Execute command in pod (debug)
kubectl exec -it api-deployment-abc123 -n production -- /bin/sh

# Apply configuration
kubectl apply -f deployment.yaml

# Rollback deployment
kubectl rollout undo deployment/api-deployment -n production

# View rollout history
kubectl rollout history deployment/api-deployment -n production
```

---

## 📝 Interview Tips for Chapter 4

```
┌─────────────────────────────────────────────────────────────────────┐
│  DOCKER & KUBERNETES — INTERVIEW TALKING POINTS:                    │
│                                                                      │
│  "Each microservice is containerized using Docker with multi-stage  │
│   builds to keep images small (~15MB for Go services). We deploy    │
│   to Kubernetes with Deployments managing replica sets."            │
│                                                                      │
│  "For scaling, we use HPA (Horizontal Pod Autoscaler) targeting     │
│   70% CPU utilization. Services communicate via ClusterIP services, │
│   and external traffic enters through an Ingress controller."       │
│                                                                      │
│  "We use liveness probes for automatic restart of crashed           │
│   containers, and readiness probes to avoid sending traffic to      │
│   pods that aren't ready. Rolling updates ensure zero downtime."    │
│                                                                      │
│  "For stateful services like databases, we use StatefulSets with    │
│   Persistent Volume Claims to ensure data survives pod restarts."   │
└─────────────────────────────────────────────────────────────────────┘
```

---

**Next Chapter**: [Chapter 5: Caching, CDNs & Performance →](chapter_05_caching_performance.md)
