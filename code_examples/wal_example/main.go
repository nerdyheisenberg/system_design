package main

// ============================================================
// Write-Ahead Log (WAL) — Go Implementation
// Ensures data durability by logging operations before applying
// Used by: PostgreSQL, MySQL, Redis AOF, Kafka, etcd
// ============================================================

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"
)

// Operation types
type OpType string

const (
	OpSet    OpType = "SET"
	OpDelete OpType = "DELETE"
)

// WALEntry represents a single log entry
type WALEntry struct {
	Sequence  uint64    `json:"seq"`
	Timestamp time.Time `json:"ts"`
	Op        OpType    `json:"op"`
	Key       string    `json:"key"`
	Value     string    `json:"value,omitempty"`
}

// WAL implements a Write-Ahead Log
type WAL struct {
	mu       sync.Mutex
	file     *os.File
	sequence uint64
	encoder  *json.Encoder
}

// NewWAL creates and opens a WAL file
func NewWAL(path string) (*WAL, error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return nil, fmt.Errorf("failed to open WAL: %w", err)
	}

	return &WAL{
		file:    file,
		encoder: json.NewEncoder(file),
	}, nil
}

// Append writes an entry to the WAL and fsyncs
func (w *WAL) Append(op OpType, key, value string) (uint64, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	w.sequence++
	entry := WALEntry{
		Sequence:  w.sequence,
		Timestamp: time.Now(),
		Op:        op,
		Key:       key,
		Value:     value,
	}

	// Write to WAL file
	if err := w.encoder.Encode(entry); err != nil {
		return 0, fmt.Errorf("failed to write WAL: %w", err)
	}

	// CRITICAL: fsync ensures data reaches disk
	// Without fsync, data might be in OS buffer only = DATA LOSS on crash!
	if err := w.file.Sync(); err != nil {
		return 0, fmt.Errorf("failed to fsync WAL: %w", err)
	}

	return w.sequence, nil
}

// Close closes the WAL file
func (w *WAL) Close() error {
	return w.file.Close()
}

// ============================================================
// KeyValueStore with WAL for durability
// ============================================================

// Store is a simple KV store backed by WAL
type Store struct {
	data map[string]string
	wal  *WAL
	mu   sync.RWMutex
}

func NewStore(walPath string) (*Store, error) {
	wal, err := NewWAL(walPath)
	if err != nil {
		return nil, err
	}

	return &Store{
		data: make(map[string]string),
		wal:  wal,
	}, nil
}

// Set writes a key-value pair (WAL first, then in-memory)
func (s *Store) Set(key, value string) error {
	// Step 1: Write to WAL FIRST (before modifying in-memory state)
	seq, err := s.wal.Append(OpSet, key, value)
	if err != nil {
		return err
	}

	// Step 2: Apply to in-memory state
	s.mu.Lock()
	s.data[key] = value
	s.mu.Unlock()

	fmt.Printf("  [WAL seq=%d] SET %s = %s ✓\n", seq, key, value)
	return nil
}

// Get retrieves a value (from in-memory state, no WAL needed)
func (s *Store) Get(key string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	val, ok := s.data[key]
	return val, ok
}

// Delete removes a key (WAL first, then in-memory)
func (s *Store) Delete(key string) error {
	seq, err := s.wal.Append(OpDelete, key, "")
	if err != nil {
		return err
	}

	s.mu.Lock()
	delete(s.data, key)
	s.mu.Unlock()

	fmt.Printf("  [WAL seq=%d] DELETE %s ✓\n", seq, key)
	return nil
}

// Close shuts down the store
func (s *Store) Close() error {
	return s.wal.Close()
}

// ============================================================
// Demo
// ============================================================

func main() {
	fmt.Println("╔══════════════════════════════════════════════════╗")
	fmt.Println("║    WRITE-AHEAD LOG (WAL) DEMO                    ║")
	fmt.Println("║    Ensures durability: Log first, apply second   ║")
	fmt.Println("╚══════════════════════════════════════════════════╝")
	fmt.Println()

	walPath := "/tmp/demo.wal"

	store, err := NewStore(walPath)
	if err != nil {
		fmt.Printf("Failed to create store: %v\n", err)
		return
	}
	defer store.Close()
	defer os.Remove(walPath)

	// Simulate backup metadata operations
	fmt.Println("--- Writing operations ---")
	store.Set("backup:001", `{"status":"running","size":"1.2TB"}`)
	store.Set("backup:002", `{"status":"queued","size":"500GB"}`)
	store.Set("backup:001", `{"status":"completed","size":"1.2TB"}`)
	store.Delete("backup:002")

	fmt.Println()

	// Read back
	fmt.Println("--- Reading state ---")
	if val, ok := store.Get("backup:001"); ok {
		fmt.Printf("  backup:001 = %s\n", val)
	}
	if _, ok := store.Get("backup:002"); !ok {
		fmt.Println("  backup:002 = (deleted) ✓")
	}

	fmt.Println()

	// Show the WAL file
	fmt.Println("--- WAL file contents ---")
	data, _ := os.ReadFile(walPath)
	fmt.Println(string(data))

	fmt.Println("HOW RECOVERY WORKS:")
	fmt.Println("  1. On crash, in-memory state is lost")
	fmt.Println("  2. On restart, read WAL from beginning")
	fmt.Println("  3. Replay each operation → rebuild in-memory state")
	fmt.Println("  4. Data is recovered! Zero data loss.")
	fmt.Println()
	fmt.Println("  Optimization: Periodic CHECKPOINTS create snapshots")
	fmt.Println("  → Only replay WAL entries AFTER last checkpoint")
}
