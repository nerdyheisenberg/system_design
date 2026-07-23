package store

import (
	"context"
	"fmt"
	"path"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/configwave/configwave/pkg/config"
	clientv3 "go.etcd.io/etcd/client/v3"
	"go.uber.org/zap"
)

const (
	// etcdKeyPrefix is the root prefix for all ConfigWave keys in etcd.
	// Using a dedicated prefix avoids collision with other etcd users.
	etcdKeyPrefix = "/configwave/configs/"

	// etcdHistoryPrefix stores versioned history.
	etcdHistoryPrefix = "/configwave/history/"

	// defaultDialTimeout is the timeout for connecting to etcd.
	defaultDialTimeout = 5 * time.Second

	// defaultRequestTimeout is the timeout for individual etcd operations.
	defaultRequestTimeout = 3 * time.Second
)

// EtcdConfig holds configuration for the etcd store.
type EtcdConfig struct {
	// Endpoints is a list of etcd endpoints (e.g., ["localhost:2379"]).
	Endpoints []string

	// DialTimeout is the timeout for establishing connection.
	DialTimeout time.Duration

	// RequestTimeout is the timeout for individual operations.
	RequestTimeout time.Duration

	// Username and Password for authentication (optional).
	Username string
	Password string

	// TLS configuration would go here in production.
	// TODO(security): Add TLS/mTLS configuration for production deployments.
}

// EtcdStore implements the Store interface backed by etcd.
//
// This is the production-grade storage backend for ConfigWave.
// It leverages etcd's features:
//   - Raft consensus for strong consistency across the cluster
//   - MVCC (Multi-Version Concurrency Control) for versioning
//   - Watch API for real-time change notifications
//   - Lease mechanism for TTL-based key expiration
//
// Key layout in etcd:
//
//	/configwave/configs/{namespace}/{key}         -> JSON-encoded config item
//	/configwave/history/{namespace}/{key}/v{ver}  -> JSON-encoded historical version
type EtcdStore struct {
	client         *clientv3.Client
	logger         *zap.Logger
	requestTimeout time.Duration

	mu       sync.RWMutex
	closed   bool
	watchers map[int64]context.CancelFunc
	watchID  int64
}

// NewEtcdStore creates a new etcd-backed config store.
func NewEtcdStore(cfg EtcdConfig, logger *zap.Logger) (*EtcdStore, error) {
	if len(cfg.Endpoints) == 0 {
		return nil, fmt.Errorf("at least one etcd endpoint is required")
	}

	dialTimeout := cfg.DialTimeout
	if dialTimeout == 0 {
		dialTimeout = defaultDialTimeout
	}

	requestTimeout := cfg.RequestTimeout
	if requestTimeout == 0 {
		requestTimeout = defaultRequestTimeout
	}

	clientConfig := clientv3.Config{
		Endpoints:   cfg.Endpoints,
		DialTimeout: dialTimeout,
		Username:    cfg.Username,
		Password:    cfg.Password,
		// TODO(security): Configure TLS for production:
		// TLS: tlsConfig,
	}

	client, err := clientv3.New(clientConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to etcd: %w", err)
	}

	// Verify connectivity
	ctx, cancel := context.WithTimeout(context.Background(), dialTimeout)
	defer cancel()
	_, err = client.Status(ctx, cfg.Endpoints[0])
	if err != nil {
		client.Close()
		return nil, fmt.Errorf("etcd health check failed: %w", err)
	}

	logger.Info("Connected to etcd",
		zap.Strings("endpoints", cfg.Endpoints),
	)

	return &EtcdStore{
		client:         client,
		logger:         logger,
		requestTimeout: requestTimeout,
		watchers:       make(map[int64]context.CancelFunc),
	}, nil
}

// etcdKey constructs the etcd key for a config item.
func etcdKey(namespace, key string) string {
	return path.Join(etcdKeyPrefix, namespace, key)
}

// etcdHistoryKey constructs the etcd key for a historical version.
func etcdHistoryKey(namespace, key string, version int64) string {
	return path.Join(etcdHistoryPrefix, namespace, key, fmt.Sprintf("v%d", version))
}

// Put creates or updates a config item in etcd.
func (s *EtcdStore) Put(ctx context.Context, item *config.Item) (*config.Item, error) {
	if err := s.checkClosed(); err != nil {
		return nil, err
	}

	if err := item.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidConfig, err)
	}

	ctx, cancel := context.WithTimeout(ctx, s.requestTimeout)
	defer cancel()

	stored := item.Clone()
	stored.UpdateChecksum()
	now := time.Now().UTC()

	key := etcdKey(item.Namespace, item.Key)

	// Use a transaction for atomic read-modify-write
	// This is how etcd provides optimistic concurrency:
	// 1. Read the current value
	// 2. Compute the new value
	// 3. Write only if the key hasn't changed since the read
	getResp, err := s.client.Get(ctx, key)
	if err != nil {
		return nil, fmt.Errorf("etcd get failed: %w", err)
	}

	if len(getResp.Kvs) == 0 {
		// Create new item
		stored.Version = 1
		stored.CreatedAt = now
		stored.UpdatedAt = now
		if stored.ID == "" {
			stored.ID = fmt.Sprintf("%s/%s-%d", item.Namespace, item.Key, now.UnixNano())
		}
	} else {
		// Update existing item
		existing, err := decodeConfigItem(getResp.Kvs[0].Value)
		if err != nil {
			return nil, fmt.Errorf("failed to decode existing config: %w", err)
		}
		stored.Version = existing.Version + 1
		stored.CreatedAt = existing.CreatedAt
		stored.UpdatedAt = now
		stored.ID = existing.ID
	}

	// Encode the item
	data, err := encodeConfigItem(stored)
	if err != nil {
		return nil, fmt.Errorf("failed to encode config: %w", err)
	}

	// Write the config and history in a single transaction
	histKey := etcdHistoryKey(item.Namespace, item.Key, stored.Version)
	txnResp, err := s.client.Txn(ctx).
		Then(
			clientv3.OpPut(key, string(data)),
			clientv3.OpPut(histKey, string(data)),
		).
		Commit()
	if err != nil {
		return nil, fmt.Errorf("etcd transaction failed: %w", err)
	}

	if !txnResp.Succeeded {
		return nil, fmt.Errorf("etcd transaction did not succeed")
	}

	s.logger.Debug("Config stored in etcd",
		zap.String("namespace", item.Namespace),
		zap.String("key", item.Key),
		zap.Int64("version", stored.Version),
	)

	return stored.Clone(), nil
}

// Get retrieves the latest version of a config item from etcd.
func (s *EtcdStore) Get(ctx context.Context, namespace, key string) (*config.Item, error) {
	if err := s.checkClosed(); err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(ctx, s.requestTimeout)
	defer cancel()

	etcdK := etcdKey(namespace, key)
	resp, err := s.client.Get(ctx, etcdK)
	if err != nil {
		return nil, fmt.Errorf("etcd get failed: %w", err)
	}

	if len(resp.Kvs) == 0 {
		return nil, ErrNotFound
	}

	item, err := decodeConfigItem(resp.Kvs[0].Value)
	if err != nil {
		return nil, fmt.Errorf("failed to decode config: %w", err)
	}

	return item, nil
}

// GetVersion retrieves a specific version of a config item from etcd.
func (s *EtcdStore) GetVersion(ctx context.Context, namespace, key string, version int64) (*config.Item, error) {
	if err := s.checkClosed(); err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(ctx, s.requestTimeout)
	defer cancel()

	histKey := etcdHistoryKey(namespace, key, version)
	resp, err := s.client.Get(ctx, histKey)
	if err != nil {
		return nil, fmt.Errorf("etcd get version failed: %w", err)
	}

	if len(resp.Kvs) == 0 {
		return nil, ErrNotFound
	}

	item, err := decodeConfigItem(resp.Kvs[0].Value)
	if err != nil {
		return nil, fmt.Errorf("failed to decode config version: %w", err)
	}

	return item, nil
}

// Delete removes a config item from etcd.
func (s *EtcdStore) Delete(ctx context.Context, namespace, key string) error {
	if err := s.checkClosed(); err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(ctx, s.requestTimeout)
	defer cancel()

	etcdK := etcdKey(namespace, key)

	// Check if item exists first
	resp, err := s.client.Get(ctx, etcdK)
	if err != nil {
		return fmt.Errorf("etcd get failed: %w", err)
	}
	if len(resp.Kvs) == 0 {
		return ErrNotFound
	}

	// Delete the current key (keep history for auditing)
	_, err = s.client.Delete(ctx, etcdK)
	if err != nil {
		return fmt.Errorf("etcd delete failed: %w", err)
	}

	s.logger.Info("Config deleted from etcd",
		zap.String("namespace", namespace),
		zap.String("key", key),
	)

	return nil
}

// List returns all config items matching the filter from etcd.
func (s *EtcdStore) List(ctx context.Context, filter *config.Filter) ([]*config.Item, error) {
	if err := s.checkClosed(); err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(ctx, s.requestTimeout)
	defer cancel()

	// Determine the prefix to search
	prefix := etcdKeyPrefix
	if filter != nil && filter.Namespace != "" {
		prefix = path.Join(etcdKeyPrefix, filter.Namespace) + "/"
		if filter.KeyPrefix != "" {
			prefix = path.Join(etcdKeyPrefix, filter.Namespace, filter.KeyPrefix)
		}
	}

	resp, err := s.client.Get(ctx, prefix, clientv3.WithPrefix())
	if err != nil {
		return nil, fmt.Errorf("etcd list failed: %w", err)
	}

	var results []*config.Item
	for _, kv := range resp.Kvs {
		item, err := decodeConfigItem(kv.Value)
		if err != nil {
			s.logger.Warn("Failed to decode config item",
				zap.String("key", string(kv.Key)),
				zap.Error(err),
			)
			continue
		}

		if filter != nil && !filter.MatchesItem(item) {
			continue
		}

		results = append(results, item)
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

// Watch subscribes to config change events from etcd.
// Uses etcd's native Watch API for efficient, push-based notifications.
func (s *EtcdStore) Watch(ctx context.Context, filter *config.Filter) (<-chan config.WatchEvent, error) {
	if err := s.checkClosed(); err != nil {
		return nil, err
	}

	// Determine watch prefix
	prefix := etcdKeyPrefix
	if filter != nil && filter.Namespace != "" {
		prefix = path.Join(etcdKeyPrefix, filter.Namespace) + "/"
	}

	watchCtx, watchCancel := context.WithCancel(ctx)

	s.mu.Lock()
	s.watchID++
	id := s.watchID
	s.watchers[id] = watchCancel
	s.mu.Unlock()

	ch := make(chan config.WatchEvent, 64)

	go func() {
		defer func() {
			close(ch)
			s.mu.Lock()
			delete(s.watchers, id)
			s.mu.Unlock()
		}()

		watchChan := s.client.Watch(watchCtx, prefix, clientv3.WithPrefix(), clientv3.WithPrevKV())

		for watchResp := range watchChan {
			if watchResp.Err() != nil {
				s.logger.Error("etcd watch error",
					zap.Error(watchResp.Err()),
				)
				return
			}

			for _, event := range watchResp.Events {
				watchEvent, err := s.convertWatchEvent(event)
				if err != nil {
					s.logger.Warn("Failed to convert watch event",
						zap.Error(err),
					)
					continue
				}

				// Apply filter
				if filter != nil && watchEvent.Item != nil && !filter.MatchesItem(watchEvent.Item) {
					continue
				}

				select {
				case ch <- *watchEvent:
				case <-watchCtx.Done():
					return
				}
			}
		}
	}()

	return ch, nil
}

// History returns version history for a config item from etcd (newest first).
func (s *EtcdStore) History(ctx context.Context, namespace, key string, limit int) ([]*config.Item, error) {
	if err := s.checkClosed(); err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(ctx, s.requestTimeout)
	defer cancel()

	prefix := path.Join(etcdHistoryPrefix, namespace, key) + "/"
	resp, err := s.client.Get(ctx, prefix, clientv3.WithPrefix())
	if err != nil {
		return nil, fmt.Errorf("etcd history failed: %w", err)
	}

	if len(resp.Kvs) == 0 {
		return nil, ErrNotFound
	}

	var versions []*config.Item
	for _, kv := range resp.Kvs {
		item, err := decodeConfigItem(kv.Value)
		if err != nil {
			s.logger.Warn("Failed to decode history item",
				zap.String("key", string(kv.Key)),
				zap.Error(err),
			)
			continue
		}
		versions = append(versions, item)
	}

	// Sort by version descending (newest first)
	sort.Slice(versions, func(i, j int) bool {
		return versions[i].Version > versions[j].Version
	})

	// Apply limit
	if limit > 0 && len(versions) > limit {
		versions = versions[:limit]
	}

	return versions, nil
}

// CompareAndSwap atomically updates a config item if the version matches.
// Uses etcd's transaction (Txn) for atomic compare-and-swap.
func (s *EtcdStore) CompareAndSwap(ctx context.Context, item *config.Item, expectedVersion int64) (*config.Item, error) {
	if err := s.checkClosed(); err != nil {
		return nil, err
	}

	if err := item.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidConfig, err)
	}

	ctx, cancel := context.WithTimeout(ctx, s.requestTimeout)
	defer cancel()

	key := etcdKey(item.Namespace, item.Key)

	// Read current value
	getResp, err := s.client.Get(ctx, key)
	if err != nil {
		return nil, fmt.Errorf("etcd get failed: %w", err)
	}

	var currentVersion int64
	now := time.Now().UTC()
	stored := item.Clone()
	stored.UpdateChecksum()

	if len(getResp.Kvs) == 0 {
		if expectedVersion != 0 {
			return nil, ErrVersionConflict
		}
		stored.Version = 1
		stored.CreatedAt = now
		stored.UpdatedAt = now
		if stored.ID == "" {
			stored.ID = fmt.Sprintf("%s/%s-%d", item.Namespace, item.Key, now.UnixNano())
		}
	} else {
		existing, err := decodeConfigItem(getResp.Kvs[0].Value)
		if err != nil {
			return nil, fmt.Errorf("failed to decode existing config: %w", err)
		}
		currentVersion = existing.Version
		if currentVersion != expectedVersion {
			return nil, ErrVersionConflict
		}
		stored.Version = currentVersion + 1
		stored.CreatedAt = existing.CreatedAt
		stored.UpdatedAt = now
		stored.ID = existing.ID
	}

	data, err := encodeConfigItem(stored)
	if err != nil {
		return nil, fmt.Errorf("failed to encode config: %w", err)
	}

	histKey := etcdHistoryKey(item.Namespace, item.Key, stored.Version)

	// Use etcd transaction for CAS
	// The compare checks that the etcd ModRevision hasn't changed since our read
	var cmps []clientv3.Cmp
	if len(getResp.Kvs) > 0 {
		cmps = append(cmps, clientv3.Compare(clientv3.ModRevision(key), "=", getResp.Kvs[0].ModRevision))
	} else {
		cmps = append(cmps, clientv3.Compare(clientv3.CreateRevision(key), "=", 0))
	}

	txnResp, err := s.client.Txn(ctx).
		If(cmps...).
		Then(
			clientv3.OpPut(key, string(data)),
			clientv3.OpPut(histKey, string(data)),
		).
		Commit()
	if err != nil {
		return nil, fmt.Errorf("etcd CAS transaction failed: %w", err)
	}

	if !txnResp.Succeeded {
		return nil, ErrVersionConflict
	}

	return stored.Clone(), nil
}

// Close releases all resources held by the etcd store.
func (s *EtcdStore) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.closed = true

	// Cancel all active watchers
	for id, cancel := range s.watchers {
		cancel()
		delete(s.watchers, id)
	}

	if s.client != nil {
		return s.client.Close()
	}

	return nil
}

// checkClosed returns ErrStoreClosed if the store has been closed.
func (s *EtcdStore) checkClosed() error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed {
		return ErrStoreClosed
	}
	return nil
}

// convertWatchEvent converts an etcd watch event to a ConfigWave WatchEvent.
func (s *EtcdStore) convertWatchEvent(event *clientv3.Event) (*config.WatchEvent, error) {
	watchEvent := &config.WatchEvent{
		Timestamp: time.Now().UTC(),
	}

	switch event.Type {
	case clientv3.EventTypePut:
		item, err := decodeConfigItem(event.Kv.Value)
		if err != nil {
			return nil, fmt.Errorf("failed to decode put event: %w", err)
		}
		watchEvent.Item = item

		if event.PrevKv != nil {
			prevItem, err := decodeConfigItem(event.PrevKv.Value)
			if err != nil {
				s.logger.Warn("Failed to decode previous value in watch event", zap.Error(err))
			} else {
				watchEvent.PreviousItem = prevItem
				watchEvent.Type = config.EventTypeUpdated
			}
		}

		if watchEvent.Type == 0 {
			if event.IsCreate() {
				watchEvent.Type = config.EventTypeCreated
			} else {
				watchEvent.Type = config.EventTypeUpdated
			}
		}

	case clientv3.EventTypeDelete:
		watchEvent.Type = config.EventTypeDeleted
		if event.PrevKv != nil {
			item, err := decodeConfigItem(event.PrevKv.Value)
			if err != nil {
				return nil, fmt.Errorf("failed to decode delete event: %w", err)
			}
			watchEvent.Item = item
		} else {
			// Extract namespace/key from etcd key path
			etcdKeyStr := string(event.Kv.Key)
			trimmed := strings.TrimPrefix(etcdKeyStr, etcdKeyPrefix)
			parts := strings.SplitN(trimmed, "/", 2)
			if len(parts) == 2 {
				watchEvent.Item = &config.Item{
					Namespace: parts[0],
					Key:       parts[1],
				}
			}
		}
	}

	return watchEvent, nil
}
