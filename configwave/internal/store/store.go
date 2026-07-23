// Package store defines the storage interface and implementations for
// ConfigWave's configuration backend.
//
// The Store interface abstracts the underlying storage mechanism, allowing
// ConfigWave to work with different backends (in-memory for testing, etcd
// for production). This is a critical design pattern in distributed systems:
// separating the storage concern from the business logic.
//
// Key design decisions:
//   - All operations are context-aware for cancellation and timeout support
//   - Watch returns a channel for event-driven config propagation
//   - History support enables config rollback and auditing
//   - The interface is kept intentionally minimal — complex operations
//     are composed from these primitives
package store

import (
	"context"
	"errors"

	"github.com/configwave/configwave/pkg/config"
)

// Common errors returned by Store implementations.
var (
	// ErrNotFound is returned when a config item doesn't exist.
	ErrNotFound = errors.New("config not found")

	// ErrAlreadyExists is returned when trying to create a config that already exists.
	ErrAlreadyExists = errors.New("config already exists")

	// ErrVersionConflict is returned when an optimistic concurrency check fails.
	// This happens when the expected version doesn't match the current version.
	ErrVersionConflict = errors.New("version conflict: config was modified concurrently")

	// ErrInvalidConfig is returned when a config item fails validation.
	ErrInvalidConfig = errors.New("invalid config item")

	// ErrStoreClosed is returned when operations are attempted on a closed store.
	ErrStoreClosed = errors.New("store is closed")
)

// Store defines the interface for config storage backends.
//
// Implementations must be safe for concurrent use from multiple goroutines.
// All methods should respect context cancellation and deadlines.
//
// This is the core abstraction that enables ConfigWave to be storage-agnostic:
//   - MemoryStore: For development and testing
//   - EtcdStore: For production use with Raft consensus
//   - (Future) ConsulStore, PostgresStore, etc.
type Store interface {
	// Put creates or updates a config item.
	// If the item doesn't exist, it creates it with version 1.
	// If it exists, it increments the version.
	// The returned item contains the assigned version and timestamps.
	Put(ctx context.Context, item *config.Item) (*config.Item, error)

	// Get retrieves a config item by namespace and key.
	// Returns ErrNotFound if the item doesn't exist.
	Get(ctx context.Context, namespace, key string) (*config.Item, error)

	// GetVersion retrieves a specific version of a config item.
	// Returns ErrNotFound if the version doesn't exist.
	GetVersion(ctx context.Context, namespace, key string, version int64) (*config.Item, error)

	// Delete removes a config item by namespace and key.
	// Returns ErrNotFound if the item doesn't exist.
	Delete(ctx context.Context, namespace, key string) error

	// List returns all config items matching the given filter.
	List(ctx context.Context, filter *config.Filter) ([]*config.Item, error)

	// Watch subscribes to config change events matching the filter.
	// Returns a channel that receives WatchEvents.
	// The channel is closed when the context is cancelled.
	// Callers must consume events promptly to avoid blocking.
	Watch(ctx context.Context, filter *config.Filter) (<-chan config.WatchEvent, error)

	// History returns the version history of a config item (newest first).
	// The limit parameter controls the maximum number of versions returned.
	History(ctx context.Context, namespace, key string, limit int) ([]*config.Item, error)

	// CompareAndSwap atomically updates a config item only if the current
	// version matches the expected version. This provides optimistic
	// concurrency control — essential for distributed systems.
	// Returns ErrVersionConflict if the versions don't match.
	CompareAndSwap(ctx context.Context, item *config.Item, expectedVersion int64) (*config.Item, error)

	// Close releases any resources held by the store (connections, goroutines, etc.).
	Close() error
}
