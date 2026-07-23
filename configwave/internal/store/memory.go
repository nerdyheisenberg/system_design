package store

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/configwave/configwave/pkg/config"
)

// MemoryStore is an in-memory implementation of the Store interface.
//
// This is used for:
//   - Unit and integration testing (no external dependencies needed)
//   - Local development (quick startup, no etcd required)
//   - Benchmarking storage-independent logic
//
// It is NOT suitable for production use because:
//   - Data is lost on restart (no persistence)
//   - No replication or high availability
//   - Single-node only
//
// However, it faithfully implements the full Store contract, including:
//   - Version management
//   - Watch notifications
//   - History tracking
//   - CompareAndSwap (optimistic concurrency)
type MemoryStore struct {
	mu       sync.RWMutex
	items    map[string]*config.Item           // "namespace/key" -> latest item
	history  map[string][]*config.Item          // "namespace/key" -> all versions (newest first)
	watchers map[int64]chan config.WatchEvent    // watcher ID -> event channel
	watchID  int64
	closed   bool
}

// NewMemoryStore creates a new in-memory config store.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		items:    make(map[string]*config.Item),
		history:  make(map[string][]*config.Item),
		watchers: make(map[int64]chan config.WatchEvent),
	}
}

// Put creates or updates a config item in memory.
func (s *MemoryStore) Put(ctx context.Context, item *config.Item) (*config.Item, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if err := item.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidConfig, err)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return nil, ErrStoreClosed
	}

	fullKey := item.FullKey()
	now := time.Now().UTC()

	// Clone the item to avoid external mutations
	stored := item.Clone()
	stored.UpdateChecksum()

	existing, exists := s.items[fullKey]
	if exists {
		// Update: increment version
		stored.Version = existing.Version + 1
		stored.CreatedAt = existing.CreatedAt
		stored.UpdatedAt = now

		// Notify watchers of update
		s.notifyWatchers(config.WatchEvent{
			Type:         config.EventTypeUpdated,
			Item:         stored.Clone(),
			PreviousItem: existing.Clone(),
			Timestamp:    now,
		})
	} else {
		// Create: version 1
		stored.Version = 1
		stored.CreatedAt = now
		stored.UpdatedAt = now

		// Generate ID if not provided
		if stored.ID == "" {
			stored.ID = fmt.Sprintf("%s-%d", fullKey, now.UnixNano())
		}

		// Notify watchers of creation
		s.notifyWatchers(config.WatchEvent{
			Type:      config.EventTypeCreated,
			Item:      stored.Clone(),
			Timestamp: now,
		})
	}

	s.items[fullKey] = stored

	// Prepend to history (newest first)
	historyEntry := stored.Clone()
	s.history[fullKey] = append([]*config.Item{historyEntry}, s.history[fullKey]...)

	return stored.Clone(), nil
}

// Get retrieves the latest version of a config item.
func (s *MemoryStore) Get(ctx context.Context, namespace, key string) (*config.Item, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.closed {
		return nil, ErrStoreClosed
	}

	fullKey := namespace + "/" + key
	item, exists := s.items[fullKey]
	if !exists {
		return nil, ErrNotFound
	}

	return item.Clone(), nil
}

// GetVersion retrieves a specific version of a config item.
func (s *MemoryStore) GetVersion(ctx context.Context, namespace, key string, version int64) (*config.Item, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.closed {
		return nil, ErrStoreClosed
	}

	fullKey := namespace + "/" + key
	versions, exists := s.history[fullKey]
	if !exists {
		return nil, ErrNotFound
	}

	for _, item := range versions {
		if item.Version == version {
			return item.Clone(), nil
		}
	}

	return nil, ErrNotFound
}

// Delete removes a config item from the store.
func (s *MemoryStore) Delete(ctx context.Context, namespace, key string) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return ErrStoreClosed
	}

	fullKey := namespace + "/" + key
	item, exists := s.items[fullKey]
	if !exists {
		return ErrNotFound
	}

	// Remove from current items (keep history for auditing)
	delete(s.items, fullKey)

	// Notify watchers
	s.notifyWatchers(config.WatchEvent{
		Type:      config.EventTypeDeleted,
		Item:      item.Clone(),
		Timestamp: time.Now().UTC(),
	})

	return nil
}

// List returns all config items matching the filter.
func (s *MemoryStore) List(ctx context.Context, filter *config.Filter) ([]*config.Item, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.closed {
		return nil, ErrStoreClosed
	}

	var results []*config.Item
	for _, item := range s.items {
		if filter == nil || filter.MatchesItem(item) {
			results = append(results, item.Clone())
		}
	}

	// Sort by full key for deterministic output
	sort.Slice(results, func(i, j int) bool {
		return results[i].FullKey() < results[j].FullKey()
	})

	// Apply pagination limit
	if filter != nil && filter.Limit > 0 && len(results) > filter.Limit {
		results = results[:filter.Limit]
	}

	return results, nil
}

// Watch subscribes to config change events.
func (s *MemoryStore) Watch(ctx context.Context, filter *config.Filter) (<-chan config.WatchEvent, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return nil, ErrStoreClosed
	}

	// Buffered channel to avoid blocking the writer on slow consumers
	ch := make(chan config.WatchEvent, 64)
	s.watchID++
	id := s.watchID
	s.watchers[id] = ch
	s.mu.Unlock()

	// Goroutine to clean up when context is cancelled
	go func() {
		<-ctx.Done()
		s.mu.Lock()
		delete(s.watchers, id)
		close(ch)
		s.mu.Unlock()
	}()

	// If a filter is provided, wrap the channel to only deliver matching events
	if filter != nil && (filter.Namespace != "" || filter.KeyPrefix != "" || len(filter.Labels) > 0) {
		filtered := make(chan config.WatchEvent, 64)
		go func() {
			defer close(filtered)
			for event := range ch {
				if filter.MatchesItem(event.Item) {
					select {
					case filtered <- event:
					case <-ctx.Done():
						return
					}
				}
			}
		}()
		return filtered, nil
	}

	return ch, nil
}

// History returns version history for a config item (newest first).
func (s *MemoryStore) History(ctx context.Context, namespace, key string, limit int) ([]*config.Item, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.closed {
		return nil, ErrStoreClosed
	}

	fullKey := namespace + "/" + key
	versions, exists := s.history[fullKey]
	if !exists {
		return nil, ErrNotFound
	}

	// Apply limit
	result := make([]*config.Item, 0, len(versions))
	for i, v := range versions {
		if limit > 0 && i >= limit {
			break
		}
		result = append(result, v.Clone())
	}

	return result, nil
}

// CompareAndSwap atomically updates a config item if the version matches.
func (s *MemoryStore) CompareAndSwap(ctx context.Context, item *config.Item, expectedVersion int64) (*config.Item, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if err := item.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidConfig, err)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return nil, ErrStoreClosed
	}

	fullKey := item.FullKey()
	existing, exists := s.items[fullKey]

	if !exists {
		if expectedVersion != 0 {
			return nil, ErrVersionConflict
		}
		// Item doesn't exist and expected version is 0 — treat as create
	} else if existing.Version != expectedVersion {
		return nil, ErrVersionConflict
	}

	now := time.Now().UTC()
	stored := item.Clone()
	stored.UpdateChecksum()

	if exists {
		stored.Version = existing.Version + 1
		stored.CreatedAt = existing.CreatedAt
	} else {
		stored.Version = 1
		stored.CreatedAt = now
		if stored.ID == "" {
			stored.ID = fmt.Sprintf("%s-%d", fullKey, now.UnixNano())
		}
	}
	stored.UpdatedAt = now

	s.items[fullKey] = stored
	s.history[fullKey] = append([]*config.Item{stored.Clone()}, s.history[fullKey]...)

	eventType := config.EventTypeUpdated
	if !exists {
		eventType = config.EventTypeCreated
	}
	s.notifyWatchers(config.WatchEvent{
		Type:      eventType,
		Item:      stored.Clone(),
		Timestamp: now,
	})

	return stored.Clone(), nil
}

// Close marks the store as closed and cleans up watchers.
func (s *MemoryStore) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.closed = true
	for id, ch := range s.watchers {
		close(ch)
		delete(s.watchers, id)
	}

	return nil
}

// notifyWatchers sends an event to all active watchers.
// Must be called with s.mu held (at least read lock).
func (s *MemoryStore) notifyWatchers(event config.WatchEvent) {
	for _, ch := range s.watchers {
		// Non-blocking send — if the channel is full, skip this watcher.
		// This prevents a slow consumer from blocking all config operations.
		select {
		case ch <- event:
		default:
			// Watcher is slow — event dropped.
			// In production, this would increment a metric.
		}
	}
}

// Stats returns basic statistics about the store for debugging.
func (s *MemoryStore) Stats() map[string]int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	namespaces := make(map[string]bool)
	for _, item := range s.items {
		namespaces[item.Namespace] = true
	}

	return map[string]int{
		"items":      len(s.items),
		"watchers":   len(s.watchers),
		"namespaces": len(namespaces),
	}
}

// itemsByPrefix returns all items matching a key prefix (for internal use).
func (s *MemoryStore) itemsByPrefix(prefix string) []*config.Item {
	var results []*config.Item
	for key, item := range s.items {
		if strings.HasPrefix(key, prefix) {
			results = append(results, item.Clone())
		}
	}
	return results
}
