# ==============================================================
# Dockerfile — Multi-stage Build for Go Backup Service
# Production-grade example for a Cohesity/Veritas-style service
# ==============================================================

# ---- Stage 1: Build ----
FROM golang:1.22-alpine AS builder

# Install git (needed for private module downloads) and ca-certs
RUN apk add --no-cache git ca-certificates tzdata

# Create non-root user for the final image
RUN adduser -D -g '' appuser

WORKDIR /app

# Copy dependency files first (layer caching!)
COPY go.mod go.sum ./
RUN go mod download && go mod verify

# Copy source code
COPY . .

# Build static binary
# CGO_ENABLED=0: Pure Go binary, no C dependencies
# -ldflags: Strip debug info + embed version
# -trimpath: Remove file system paths from binary
ARG VERSION=dev
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build \
    -ldflags="-s -w -X main.version=${VERSION}" \
    -trimpath \
    -o /backup-service \
    ./cmd/server

# ---- Stage 2: Runtime ----
# Using distroless for minimal attack surface (no shell!)
# Alternative: FROM scratch (even smaller, but no debugging)
FROM alpine:3.19

# Import from builder
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /etc/passwd /etc/passwd
COPY --from=builder /backup-service /backup-service

# Use non-root user
USER appuser

# Expose ports
EXPOSE 8080  
EXPOSE 50051 

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

# Run the binary
ENTRYPOINT ["/backup-service"]
CMD ["--config", "/etc/backup/config.yaml"]

# ==============================================================
# BUILD:
#   docker build --build-arg VERSION=v1.2.3 -t backup-service:v1.2.3 .
#
# RUN:
#   docker run -d -p 8080:8080 -p 50051:50051 \
#     -e DB_HOST=postgres -e REDIS_HOST=redis \
#     --name backup-service backup-service:v1.2.3
#
# RESULT:
#   Builder image: ~800MB (Go compiler + deps)
#   Final image:   ~15MB  (just binary + ca-certs)
# ==============================================================
