package store

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/configwave/configwave/pkg/config"
)

// newTestItem creates a config item for testing.
func newTestItem(namespace, key, value string) *config.Item {
	return &config.Item{
		Namespace:   namespace,
		Key:         key,
		Value:       []byte(value),
		ContentType: "application/json",
		Labels:      map[string]string{"env": "test"},
		ModifiedBy:  "test-user",
	}
}

func TestMemoryStore_Put_Create(t *testing.T) {
	s := NewMemoryStore()
	defer s.Close()
	ctx := context.Background()

	item := newTestItem("proxy", "upstream/backend-1", `{"host":"10.0.0.1"}`)
	result, err := s.Put(ctx, item)
	if err != nil {
		t.Fatalf("Put() error = %v", err)
	}

	if result.Version != 1 {
		t.Errorf("Version = %d, want 1", result.Version)
	}
	if result.Checksum == "" {
		t.Error("Checksum should be computed")
	}
	if result.CreatedAt.IsZero() {
		t.Error("CreatedAt should be set")
	}
}

func TestMemoryStore_Put_Update(t *testing.T) {
	s := NewMemoryStore()
	defer s.Close()
	ctx := context.Background()

	item := newTestItem("proxy", "upstream/backend-1", `{"host":"10.0.0.1"}`)
	_, err := s.Put(ctx, item)
	if err != nil {
		t.Fatalf("Put() first call error = %v", err)
	}

	// Update the value
	item.Value = []byte(`{"host":"10.0.0.2"}`)
	result, err := s.Put(ctx, item)
	if err != nil {
		t.Fatalf("Put() second call error = %v", err)
	}

	if result.Version != 2 {
		t.Errorf("Version = %d, want 2", result.Version)
	}
}

func TestMemoryStore_Get(t *testing.T) {
	s := NewMemoryStore()
	defer s.Close()
	ctx := context.Background()

	// Get non-existent item
	_, err := s.Get(ctx, "proxy", "nonexistent")
	if err != ErrNotFound {
		t.Errorf("Get() error = %v, want ErrNotFound", err)
	}

	// Create and get
	item := newTestItem("proxy", "upstream/backend-1", `{"host":"10.0.0.1"}`)
	_, err = s.Put(ctx, item)
	if err != nil {
		t.Fatalf("Put() error = %v", err)
	}

	result, err := s.Get(ctx, "proxy", "upstream/backend-1")
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if string(result.Value) != `{"host":"10.0.0.1"}` {
		t.Errorf("Value = %q, want %q", string(result.Value), `{"host":"10.0.0.1"}`)
	}
}

func TestMemoryStore_Delete(t *testing.T) {
	s := NewMemoryStore()
	defer s.Close()
	ctx := context.Background()

	// Delete non-existent
	err := s.Delete(ctx, "proxy", "nonexistent")
	if err != ErrNotFound {
		t.Errorf("Delete() error = %v, want ErrNotFound", err)
	}

	// Create then delete
	item := newTestItem("proxy", "upstream/backend-1", `{"host":"10.0.0.1"}`)
	_, err = s.Put(ctx, item)
	if err != nil {
		t.Fatalf("Put() error = %v", err)
	}

	err = s.Delete(ctx, "proxy", "upstream/backend-1")
	if err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	// Verify it's gone
	_, err = s.Get(ctx, "proxy", "upstream/backend-1")
	if err != ErrNotFound {
		t.Errorf("Get() after Delete() error = %v, want ErrNotFound", err)
	}
}

func TestMemoryStore_List(t *testing.T) {
	s := NewMemoryStore()
	defer s.Close()
	ctx := context.Background()

	// Create items in different namespaces
	items := []*config.Item{
		newTestItem("proxy", "upstream/backend-1", `{"host":"10.0.0.1"}`),
		newTestItem("proxy", "upstream/backend-2", `{"host":"10.0.0.2"}`),
		newTestItem("cache", "redis/pool-1", `{"host":"redis-1"}`),
	}
	for _, item := range items {
		if _, err := s.Put(ctx, item); err != nil {
			t.Fatalf("Put() error = %v", err)
		}
	}

	// List all
	all, err := s.List(ctx, nil)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(all) != 3 {
		t.Errorf("List(nil) returned %d items, want 3", len(all))
	}

	// List by namespace
	proxies, err := s.List(ctx, &config.Filter{Namespace: "proxy"})
	if err != nil {
		t.Fatalf("List(proxy) error = %v", err)
	}
	if len(proxies) != 2 {
		t.Errorf("List(proxy) returned %d items, want 2", len(proxies))
	}

	// List with limit
	limited, err := s.List(ctx, &config.Filter{Limit: 1})
	if err != nil {
		t.Fatalf("List(limit=1) error = %v", err)
	}
	if len(limited) != 1 {
		t.Errorf("List(limit=1) returned %d items, want 1", len(limited))
	}
}

func TestMemoryStore_Watch(t *testing.T) {
	s := NewMemoryStore()
	defer s.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Start watching
	ch, err := s.Watch(ctx, nil)
	if err != nil {
		t.Fatalf("Watch() error = %v", err)
	}

	// Create an item in a goroutine
	go func() {
		time.Sleep(50 * time.Millisecond)
		item := newTestItem("proxy", "upstream/backend-1", `{"host":"10.0.0.1"}`)
		if _, err := s.Put(context.Background(), item); err != nil {
			t.Errorf("Put() error = %v", err)
		}
	}()

	// Wait for the event
	select {
	case event := <-ch:
		if event.Type != config.EventTypeCreated {
			t.Errorf("Event type = %v, want CREATED", event.Type)
		}
		if event.Item.Key != "upstream/backend-1" {
			t.Errorf("Event item key = %q, want %q", event.Item.Key, "upstream/backend-1")
		}
	case <-ctx.Done():
		t.Fatal("Watch() timed out waiting for event")
	}
}

func TestMemoryStore_Watch_WithFilter(t *testing.T) {
	s := NewMemoryStore()
	defer s.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Watch only "proxy" namespace
	ch, err := s.Watch(ctx, &config.Filter{Namespace: "proxy"})
	if err != nil {
		t.Fatalf("Watch() error = %v", err)
	}

	// Create items in different namespaces
	go func() {
		time.Sleep(50 * time.Millisecond)
		// This should NOT trigger the watch
		cacheItem := newTestItem("cache", "redis/pool-1", `{"host":"redis-1"}`)
		if _, err := s.Put(context.Background(), cacheItem); err != nil {
			t.Errorf("Put(cache) error = %v", err)
		}

		time.Sleep(50 * time.Millisecond)
		// This SHOULD trigger the watch
		proxyItem := newTestItem("proxy", "upstream/backend-1", `{"host":"10.0.0.1"}`)
		if _, err := s.Put(context.Background(), proxyItem); err != nil {
			t.Errorf("Put(proxy) error = %v", err)
		}
	}()

	// Should receive only the proxy event
	select {
	case event := <-ch:
		if event.Item.Namespace != "proxy" {
			t.Errorf("Event namespace = %q, want %q", event.Item.Namespace, "proxy")
		}
	case <-ctx.Done():
		t.Fatal("Watch() timed out waiting for event")
	}
}

func TestMemoryStore_History(t *testing.T) {
	s := NewMemoryStore()
	defer s.Close()
	ctx := context.Background()

	item := newTestItem("proxy", "upstream/backend-1", `{"host":"10.0.0.1"}`)

	// Create 3 versions
	for i := 0; i < 3; i++ {
		item.Value = []byte(fmt.Sprintf(`{"host":"10.0.0.%d"}`, i+1))
		if _, err := s.Put(ctx, item); err != nil {
			t.Fatalf("Put() error = %v", err)
		}
	}

	// Get full history
	history, err := s.History(ctx, "proxy", "upstream/backend-1", 0)
	if err != nil {
		t.Fatalf("History() error = %v", err)
	}
	if len(history) != 3 {
		t.Errorf("History() returned %d versions, want 3", len(history))
	}

	// Verify newest first
	if history[0].Version != 3 {
		t.Errorf("First history item version = %d, want 3", history[0].Version)
	}

	// Get limited history
	limited, err := s.History(ctx, "proxy", "upstream/backend-1", 2)
	if err != nil {
		t.Fatalf("History(limit=2) error = %v", err)
	}
	if len(limited) != 2 {
		t.Errorf("History(limit=2) returned %d versions, want 2", len(limited))
	}
}

func TestMemoryStore_CompareAndSwap(t *testing.T) {
	s := NewMemoryStore()
	defer s.Close()
	ctx := context.Background()

	item := newTestItem("proxy", "upstream/backend-1", `{"host":"10.0.0.1"}`)

	// Create initial version
	result, err := s.Put(ctx, item)
	if err != nil {
		t.Fatalf("Put() error = %v", err)
	}

	// CAS with correct version
	item.Value = []byte(`{"host":"10.0.0.2"}`)
	result, err = s.CompareAndSwap(ctx, item, result.Version)
	if err != nil {
		t.Fatalf("CompareAndSwap() error = %v", err)
	}
	if result.Version != 2 {
		t.Errorf("Version = %d, want 2", result.Version)
	}

	// CAS with wrong version
	item.Value = []byte(`{"host":"10.0.0.3"}`)
	_, err = s.CompareAndSwap(ctx, item, 999)
	if err != ErrVersionConflict {
		t.Errorf("CompareAndSwap() error = %v, want ErrVersionConflict", err)
	}
}

func TestMemoryStore_ClosedStore(t *testing.T) {
	s := NewMemoryStore()
	ctx := context.Background()

	s.Close()

	item := newTestItem("proxy", "upstream/backend-1", `{"host":"10.0.0.1"}`)
	_, err := s.Put(ctx, item)
	if err != ErrStoreClosed {
		t.Errorf("Put() on closed store error = %v, want ErrStoreClosed", err)
	}

	_, err = s.Get(ctx, "proxy", "upstream/backend-1")
	if err != ErrStoreClosed {
		t.Errorf("Get() on closed store error = %v, want ErrStoreClosed", err)
	}
}

func TestMemoryStore_ContextCancellation(t *testing.T) {
	s := NewMemoryStore()
	defer s.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	item := newTestItem("proxy", "upstream/backend-1", `{"host":"10.0.0.1"}`)
	_, err := s.Put(ctx, item)
	if err == nil {
		t.Error("Put() with cancelled context should return error")
	}
}

func TestMemoryStore_ConcurrentAccess(t *testing.T) {
	s := NewMemoryStore()
	defer s.Close()
	ctx := context.Background()

	// Run 100 concurrent writes to the same key
	const goroutines = 100
	done := make(chan error, goroutines)

	for i := 0; i < goroutines; i++ {
		go func(i int) {
			item := newTestItem("proxy", "upstream/backend-1", fmt.Sprintf(`{"id":%d}`, i))
			_, err := s.Put(ctx, item)
			done <- err
		}(i)
	}

	for i := 0; i < goroutines; i++ {
		if err := <-done; err != nil {
			t.Errorf("Concurrent Put() error = %v", err)
		}
	}

	// Verify the item exists and has a version >= 1
	result, err := s.Get(ctx, "proxy", "upstream/backend-1")
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if result.Version < 1 {
		t.Errorf("Version = %d, want >= 1", result.Version)
	}
}
