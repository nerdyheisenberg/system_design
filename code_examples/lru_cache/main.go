package main

// ============================================================
// LRU Cache Implementation in Go
// Commonly asked in Cohesity interviews!
// ============================================================
//
// Data Structure: HashMap + Doubly Linked List
// Time Complexity: O(1) for Get and Put
// Space Complexity: O(capacity)

import (
	"fmt"
	"sync"
)

// DLLNode represents a node in the doubly linked list
type DLLNode struct {
	key   string
	value interface{}
	prev  *DLLNode
	next  *DLLNode
}

// LRUCache is a thread-safe LRU cache
type LRUCache struct {
	capacity int
	cache    map[string]*DLLNode
	head     *DLLNode // Most recently used (dummy)
	tail     *DLLNode // Least recently used (dummy)
	mu       sync.RWMutex
}

// NewLRUCache creates a new LRU cache with given capacity
func NewLRUCache(capacity int) *LRUCache {
	head := &DLLNode{}
	tail := &DLLNode{}
	head.next = tail
	tail.prev = head

	return &LRUCache{
		capacity: capacity,
		cache:    make(map[string]*DLLNode),
		head:     head,
		tail:     tail,
	}
}

// Get retrieves a value from the cache. Returns value and found status.
func (c *LRUCache) Get(key string) (interface{}, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	node, exists := c.cache[key]
	if !exists {
		return nil, false
	}

	// Move to front (most recently used)
	c.removeNode(node)
	c.addToFront(node)

	return node.value, true
}

// Put adds or updates a key-value pair in the cache
func (c *LRUCache) Put(key string, value interface{}) (evictedKey string, evicted bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	// If key exists, update and move to front
	if node, exists := c.cache[key]; exists {
		node.value = value
		c.removeNode(node)
		c.addToFront(node)
		return "", false
	}

	// If at capacity, evict LRU (the node before tail)
	if len(c.cache) >= c.capacity {
		lru := c.tail.prev
		c.removeNode(lru)
		delete(c.cache, lru.key)
		evictedKey = lru.key
		evicted = true
	}

	// Add new node to front
	newNode := &DLLNode{key: key, value: value}
	c.addToFront(newNode)
	c.cache[key] = newNode

	return evictedKey, evicted
}

// Len returns the current number of items in the cache
func (c *LRUCache) Len() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.cache)
}

// --- Internal helpers ---

func (c *LRUCache) addToFront(node *DLLNode) {
	node.prev = c.head
	node.next = c.head.next
	c.head.next.prev = node
	c.head.next = node
}

func (c *LRUCache) removeNode(node *DLLNode) {
	node.prev.next = node.next
	node.next.prev = node.prev
}

// ============================================================
// Multi-Tier Cache (L1: Memory, L2: SSD, L3: HDD)
// THE most commonly asked Cohesity LLD question
// ============================================================

// TierStorage simulates a storage tier (SSD or HDD)
type TierStorage struct {
	name     string
	data     map[string]interface{}
	capacity int
	lruOrder []string // Simple LRU tracking
}

func NewTierStorage(name string, capacity int) *TierStorage {
	return &TierStorage{
		name:     name,
		data:     make(map[string]interface{}),
		capacity: capacity,
	}
}

func (t *TierStorage) Get(key string) (interface{}, bool) {
	val, ok := t.data[key]
	return val, ok
}

func (t *TierStorage) Put(key string, value interface{}) (string, interface{}, bool) {
	var evictedKey string
	var evictedVal interface{}
	var evicted bool

	if len(t.data) >= t.capacity {
		// Evict oldest
		evictedKey = t.lruOrder[0]
		evictedVal = t.data[evictedKey]
		delete(t.data, evictedKey)
		t.lruOrder = t.lruOrder[1:]
		evicted = true
	}

	t.data[key] = value
	t.lruOrder = append(t.lruOrder, key)
	return evictedKey, evictedVal, evicted
}

// MultiTierCache implements L1 (memory) → L2 (SSD) → L3 (HDD)
type MultiTierCache struct {
	l1 *LRUCache     // In-memory, fastest
	l2 *TierStorage  // SSD-backed, medium
	l3 *TierStorage  // HDD-backed, slowest
	mu sync.Mutex
}

func NewMultiTierCache(l1Cap, l2Cap, l3Cap int) *MultiTierCache {
	return &MultiTierCache{
		l1: NewLRUCache(l1Cap),
		l2: NewTierStorage("SSD", l2Cap),
		l3: NewTierStorage("HDD", l3Cap),
	}
}

// Get looks up a key across all tiers, promoting hot data upward
func (m *MultiTierCache) Get(key string) (interface{}, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Check L1 (memory)
	if val, ok := m.l1.Get(key); ok {
		fmt.Printf("  [HIT L1/Memory] key=%s\n", key)
		return val, true
	}

	// Check L2 (SSD)
	if val, ok := m.l2.Get(key); ok {
		fmt.Printf("  [HIT L2/SSD] key=%s → promoting to L1\n", key)
		m.promote(key, val) // Promote hot data to L1
		return val, true
	}

	// Check L3 (HDD)
	if val, ok := m.l3.Get(key); ok {
		fmt.Printf("  [HIT L3/HDD] key=%s → promoting to L2\n", key)
		m.l2.Put(key, val) // Promote to L2
		return val, true
	}

	fmt.Printf("  [MISS] key=%s not in any tier\n", key)
	return nil, false
}

// Put writes to L1, cascading evictions down the tiers
func (m *MultiTierCache) Put(key string, value interface{}) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.promote(key, value)
}

func (m *MultiTierCache) promote(key string, value interface{}) {
	evictedKey, evicted := m.l1.Put(key, value)
	if evicted {
		// L1 eviction → demote to L2
		fmt.Printf("  [DEMOTE L1→L2] key=%s\n", evictedKey)
		l2Key, l2Val, l2Evicted := m.l2.Put(evictedKey, value)
		if l2Evicted {
			// L2 eviction → demote to L3
			fmt.Printf("  [DEMOTE L2→L3] key=%s\n", l2Key)
			m.l3.Put(l2Key, l2Val)
		}
	}
}

// ============================================================
// Demo
// ============================================================

func main() {
	fmt.Println("=== LRU Cache Demo ===")
	cache := NewLRUCache(3)

	cache.Put("user:1", "Alice")
	cache.Put("user:2", "Bob")
	cache.Put("user:3", "Charlie")
	fmt.Printf("Cache size: %d\n", cache.Len())

	if val, ok := cache.Get("user:1"); ok {
		fmt.Printf("Got user:1 = %s\n", val)
	}

	// This evicts user:2 (LRU, since user:1 was just accessed)
	cache.Put("user:4", "Diana")
	if _, ok := cache.Get("user:2"); !ok {
		fmt.Println("user:2 was evicted (LRU) ✓")
	}

	fmt.Println("\n=== Multi-Tier Cache Demo ===")
	multiCache := NewMultiTierCache(2, 3, 5)

	// Fill L1
	multiCache.Put("file:a", "content_A")
	multiCache.Put("file:b", "content_B")

	// This triggers L1 eviction → file:a demoted to L2
	multiCache.Put("file:c", "content_C")

	// Look up from different tiers
	multiCache.Get("file:a") // Should find in L2
	multiCache.Get("file:b") // Should find in L1
	multiCache.Get("file:z") // Miss everywhere
}
