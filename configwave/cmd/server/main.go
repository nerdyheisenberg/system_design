// Package main is the entry point for the ConfigWave control plane server.
//
// The server is the central component of ConfigWave. It:
//   - Serves the Config API (gRPC + REST) for managing configurations
//   - Runs the Distribution Engine that pushes configs to agents
//   - Connects to the config store (etcd or in-memory)
//   - Exposes health checks and Prometheus metrics
//
// Configuration is loaded from environment variables, config file, and CLI flags
// (in order of increasing precedence).
//
// Usage:
//
//	configwave-server --config /etc/configwave/server.yaml
//	configwave-server --store-type memory  # For development
//	configwave-server --store-type etcd --etcd-endpoints localhost:2379
package main

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/configwave/configwave/internal/store"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
)

// Version is set at build time via ldflags.
var Version = "dev"

// ServerConfig holds all configuration for the ConfigWave server.
type ServerConfig struct {
	// GRPCAddr is the address the gRPC server listens on (default: "127.0.0.1:9090").
	// Binds to localhost only for security — use a reverse proxy for external access.
	GRPCAddr string

	// HTTPAddr is the address the REST gateway listens on (default: "127.0.0.1:8080").
	HTTPAddr string

	// StoreType selects the storage backend ("memory" or "etcd").
	StoreType string

	// EtcdEndpoints is a comma-separated list of etcd endpoints.
	EtcdEndpoints []string

	// LogLevel controls the logging verbosity ("debug", "info", "warn", "error").
	LogLevel string

	// GracefulShutdownTimeout is how long to wait for in-flight requests during shutdown.
	GracefulShutdownTimeout time.Duration
}

// DefaultServerConfig returns the default server configuration.
func DefaultServerConfig() *ServerConfig {
	return &ServerConfig{
		GRPCAddr:                "127.0.0.1:9090",
		HTTPAddr:                "127.0.0.1:8080",
		StoreType:               "memory",
		EtcdEndpoints:           []string{"localhost:2379"},
		LogLevel:                "info",
		GracefulShutdownTimeout: 30 * time.Second,
	}
}

// loadConfigFromEnv overrides defaults with environment variables.
func loadConfigFromEnv(cfg *ServerConfig) {
	if v := os.Getenv("CONFIGWAVE_GRPC_ADDR"); v != "" {
		cfg.GRPCAddr = v
	}
	if v := os.Getenv("CONFIGWAVE_HTTP_ADDR"); v != "" {
		cfg.HTTPAddr = v
	}
	if v := os.Getenv("CONFIGWAVE_STORE_TYPE"); v != "" {
		cfg.StoreType = v
	}
	if v := os.Getenv("CONFIGWAVE_LOG_LEVEL"); v != "" {
		cfg.LogLevel = v
	}
	// TODO: Parse CONFIGWAVE_ETCD_ENDPOINTS as comma-separated list
}

func main() {
	cfg := DefaultServerConfig()
	loadConfigFromEnv(cfg)

	// Initialize structured logger
	logger := initLogger(cfg.LogLevel)
	defer logger.Sync()

	logger.Info("Starting ConfigWave server",
		zap.String("version", Version),
		zap.String("grpc_addr", cfg.GRPCAddr),
		zap.String("http_addr", cfg.HTTPAddr),
		zap.String("store_type", cfg.StoreType),
	)

	// Initialize the config store
	configStore, err := initStore(cfg, logger)
	if err != nil {
		logger.Fatal("Failed to initialize config store", zap.Error(err))
	}
	defer configStore.Close()

	// Create gRPC server with interceptors
	grpcServer := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			loggingUnaryInterceptor(logger),
			recoveryUnaryInterceptor(logger),
		),
		grpc.ChainStreamInterceptor(
			loggingStreamInterceptor(logger),
			recoveryStreamInterceptor(logger),
		),
	)

	// Register health check service
	healthServer := health.NewServer()
	healthpb.RegisterHealthServer(grpcServer, healthServer)
	healthServer.SetServingStatus("configwave", healthpb.HealthCheckResponse_SERVING)

	// Enable gRPC reflection for debugging with tools like grpcurl
	reflection.Register(grpcServer)

	// TODO: Register ConfigService implementation
	// TODO: Register DistributionService implementation
	// configpb.RegisterConfigServiceServer(grpcServer, configServiceImpl)
	// distpb.RegisterDistributionServiceServer(grpcServer, distributionServiceImpl)

	// Start gRPC listener
	listener, err := net.Listen("tcp", cfg.GRPCAddr)
	if err != nil {
		logger.Fatal("Failed to listen", zap.String("addr", cfg.GRPCAddr), zap.Error(err))
	}

	// Graceful shutdown handling
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Start serving in a goroutine
	go func() {
		logger.Info("gRPC server listening", zap.String("addr", cfg.GRPCAddr))
		if err := grpcServer.Serve(listener); err != nil {
			logger.Fatal("gRPC server failed", zap.Error(err))
		}
	}()

	// Wait for shutdown signal
	<-ctx.Done()
	logger.Info("Shutdown signal received, gracefully stopping...")

	// Graceful shutdown with timeout
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), cfg.GracefulShutdownTimeout)
	defer shutdownCancel()

	// Mark health as not serving
	healthServer.SetServingStatus("configwave", healthpb.HealthCheckResponse_NOT_SERVING)

	// Stop accepting new connections and wait for in-flight requests
	stopped := make(chan struct{})
	go func() {
		grpcServer.GracefulStop()
		close(stopped)
	}()

	select {
	case <-stopped:
		logger.Info("Server stopped gracefully")
	case <-shutdownCtx.Done():
		logger.Warn("Graceful shutdown timed out, forcing stop")
		grpcServer.Stop()
	}

	logger.Info("ConfigWave server shutdown complete")
}

// initStore creates the appropriate store implementation based on config.
func initStore(cfg *ServerConfig, logger *zap.Logger) (store.Store, error) {
	switch cfg.StoreType {
	case "memory":
		logger.Info("Using in-memory config store (data will not persist across restarts)")
		return store.NewMemoryStore(), nil

	case "etcd":
		logger.Info("Connecting to etcd config store",
			zap.Strings("endpoints", cfg.EtcdEndpoints),
		)
		return store.NewEtcdStore(store.EtcdConfig{
			Endpoints: cfg.EtcdEndpoints,
		}, logger)

	default:
		return nil, fmt.Errorf("unknown store type: %q (supported: memory, etcd)", cfg.StoreType)
	}
}

// initLogger creates a structured zap logger.
func initLogger(level string) *zap.Logger {
	var zapLevel zapcore.Level
	switch level {
	case "debug":
		zapLevel = zap.DebugLevel
	case "info":
		zapLevel = zap.InfoLevel
	case "warn":
		zapLevel = zap.WarnLevel
	case "error":
		zapLevel = zap.ErrorLevel
	default:
		zapLevel = zap.InfoLevel
	}

	config := zap.Config{
		Level:       zap.NewAtomicLevelAt(zapLevel),
		Development: zapLevel == zap.DebugLevel,
		Encoding:    "json",
		EncoderConfig: zapcore.EncoderConfig{
			TimeKey:        "ts",
			LevelKey:       "level",
			NameKey:        "logger",
			CallerKey:      "caller",
			MessageKey:     "msg",
			StacktraceKey:  "stacktrace",
			LineEnding:     zapcore.DefaultLineEnding,
			EncodeLevel:    zapcore.LowercaseLevelEncoder,
			EncodeTime:     zapcore.ISO8601TimeEncoder,
			EncodeDuration: zapcore.SecondsDurationEncoder,
			EncodeCaller:   zapcore.ShortCallerEncoder,
		},
		OutputPaths:      []string{"stdout"},
		ErrorOutputPaths: []string{"stderr"},
	}

	logger, err := config.Build()
	if err != nil {
		// Fallback to a basic logger if config fails
		logger, _ = zap.NewProduction()
	}

	return logger
}

// --- gRPC Interceptors ---

// loggingUnaryInterceptor logs unary RPC calls.
func loggingUnaryInterceptor(logger *zap.Logger) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		start := time.Now()
		resp, err := handler(ctx, req)
		duration := time.Since(start)

		if err != nil {
			logger.Warn("gRPC unary call failed",
				zap.String("method", info.FullMethod),
				zap.Duration("duration", duration),
				zap.Error(err),
			)
		} else {
			logger.Debug("gRPC unary call",
				zap.String("method", info.FullMethod),
				zap.Duration("duration", duration),
			)
		}

		return resp, err
	}
}

// recoveryUnaryInterceptor recovers from panics in unary handlers.
func recoveryUnaryInterceptor(logger *zap.Logger) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (resp interface{}, err error) {
		defer func() {
			if r := recover(); r != nil {
				logger.Error("Panic recovered in gRPC handler",
					zap.String("method", info.FullMethod),
					zap.Any("panic", r),
				)
				err = fmt.Errorf("internal server error")
			}
		}()
		return handler(ctx, req)
	}
}

// loggingStreamInterceptor logs streaming RPC calls.
func loggingStreamInterceptor(logger *zap.Logger) grpc.StreamServerInterceptor {
	return func(
		srv interface{},
		ss grpc.ServerStream,
		info *grpc.StreamServerInfo,
		handler grpc.StreamHandler,
	) error {
		start := time.Now()
		err := handler(srv, ss)
		duration := time.Since(start)

		if err != nil {
			logger.Warn("gRPC stream ended with error",
				zap.String("method", info.FullMethod),
				zap.Duration("duration", duration),
				zap.Error(err),
			)
		} else {
			logger.Debug("gRPC stream ended",
				zap.String("method", info.FullMethod),
				zap.Duration("duration", duration),
			)
		}

		return err
	}
}

// recoveryStreamInterceptor recovers from panics in stream handlers.
func recoveryStreamInterceptor(logger *zap.Logger) grpc.StreamServerInterceptor {
	return func(
		srv interface{},
		ss grpc.ServerStream,
		info *grpc.StreamServerInfo,
		handler grpc.StreamHandler,
	) (err error) {
		defer func() {
			if r := recover(); r != nil {
				logger.Error("Panic recovered in gRPC stream handler",
					zap.String("method", info.FullMethod),
					zap.Any("panic", r),
				)
				err = fmt.Errorf("internal server error")
			}
		}()
		return handler(srv, ss)
	}
}
