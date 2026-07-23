package main

// ============================================================
// Consistent Hashing — Go Implementation
// Core building block for distributed storage systems
// Used by: Cassandra, DynamoDB, Memcached, CDNs
// ============================================================

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"sort"
	"sync"
)

// ConsistentHash implements consistent hashing with virtual nodes
type ConsistentHash struct {
	ring         map[uint32]string // hash → node name
	sortedHashes []uint32          // sorted hash positions on ring
	nodes        map[string]bool   // set of real node names
	virtualNodes int               // virtual nodes per real node
	mu           sync.RWMutex
}

// NewConsistentHash creates a new consistent hash ring
// virtualNodes: more virtual nodes = better distribution (100-200 recommended)
func NewConsistentHash(virtualNodes int) *ConsistentHash {
	return &ConsistentHash{
		ring:         make(map[uint32]string),
		sortedHashes: []uint32{},
		nodes:        make(map[string]bool),
		virtualNodes: virtualNodes,
	}
}

// hashKey returns a uint32 hash for a given key
func hashKey(key string) uint32 {
	h := sha256.Sum256([]byte(key))
	return binary.BigEndian.Uint32(h[:4])
}

// AddNode adds a node to the hash ring with virtual nodes
func (ch *ConsistentHash) AddNode(node string) {
	ch.mu.Lock()
	defer ch.mu.Unlock()

	if ch.nodes[node] {
		return // Already exists
	}

	ch.nodes[node] = true

	// Create virtual nodes spread around the ring
	for i := 0; i < ch.virtualNodes; i++ {
		virtualKey := fmt.Sprintf("%s#vn%d", node, i)
		hash := hashKey(virtualKey)
		ch.ring[hash] = node
		ch.sortedHashes = append(ch.sortedHashes, hash)
	}

	// Keep sorted for binary search
	sort.Slice(ch.sortedHashes, func(i, j int) bool {
		return ch.sortedHashes[i] < ch.sortedHashes[j]
	})

	fmt.Printf("[Ring] Added node '%s' with %d virtual nodes\n", node, ch.virtualNodes)
}

// RemoveNode removes a node and its virtual nodes from the ring
func (ch *ConsistentHash) RemoveNode(node string) {
	ch.mu.Lock()
	defer ch.mu.Unlock()

	if !ch.nodes[node] {
		return
	}

	delete(ch.nodes, node)

	// Remove all virtual nodes for this real node
	for i := 0; i < ch.virtualNodes; i++ {
		virtualKey := fmt.Sprintf("%s#vn%d", node, i)
		hash := hashKey(virtualKey)
		delete(ch.ring, hash)
	}

	// Rebuild sorted hashes
	ch.sortedHashes = ch.sortedHashes[:0]
	for hash := range ch.ring {
		ch.sortedHashes = append(ch.sortedHashes, hash)
	}
	sort.Slice(ch.sortedHashes, func(i, j int) bool {
		return ch.sortedHashes[i] < ch.sortedHashes[j]
	})

	fmt.Printf("[Ring] Removed node '%s'\n", node)
}

// GetNode returns the node responsible for the given key
// Walks clockwise on the ring to find the first node
func (ch *ConsistentHash) GetNode(key string) string {
	ch.mu.RLock()
	defer ch.mu.RUnlock()

	if len(ch.sortedHashes) == 0 {
		return ""
	}

	hash := hashKey(key)

	// Binary search for the first hash >= our key's hash
	// This is "walking clockwise" on the ring
	idx := sort.Search(len(ch.sortedHashes), func(i int) bool {
		return ch.sortedHashes[i] >= hash
	})

	// Wrap around to the first node if we went past the end
	if idx >= len(ch.sortedHashes) {
		idx = 0
	}

	return ch.ring[ch.sortedHashes[idx]]
}

// GetNodes returns N nodes for replication (walking clockwise, skipping duplicates)
func (ch *ConsistentHash) GetNodes(key string, replicas int) []string {
	ch.mu.RLock()
	defer ch.mu.RUnlock()

	if len(ch.sortedHashes) == 0 {
		return nil
	}

	hash := hashKey(key)
	idx := sort.Search(len(ch.sortedHashes), func(i int) bool {
		return ch.sortedHashes[i] >= hash
	})

	seen := make(map[string]bool)
	var result []string

	for i := 0; i < len(ch.sortedHashes) && len(result) < replicas; i++ {
		nodeIdx := (idx + i) % len(ch.sortedHashes)
		node := ch.ring[ch.sortedHashes[nodeIdx]]

		if !seen[node] {
			seen[node] = true
			result = append(result, node)
		}
	}

	return result
}

// ============================================================
// Demo: Distributed storage scenario
// ============================================================

func main() {
	fmt.Println("=== Consistent Hashing Demo ===")
	fmt.Println("Simulating a distributed backup storage cluster")
	fmt.Println()

	ring := NewConsistentHash(150) // 150 virtual nodes per real node

	// Add storage nodes
	fmt.Println("--- Adding nodes ---")
	ring.AddNode("storage-node-1")
	ring.AddNode("storage-node-2")
	ring.AddNode("storage-node-3")
	fmt.Println()

	// Distribute some backup files
	files := []string{
		"backup-2024-01-01.tar.gz",
		"backup-2024-01-02.tar.gz",
		"database-snapshot-v1.sql",
		"vm-image-webserver.qcow2",
		"config-management.zip",
		"user-data-export.json",
		"application-logs-jan.gz",
		"certificate-bundle.pem",
	}

	fmt.Println("--- File Distribution (3 nodes) ---")
	distribution := make(map[string][]string) // node → files
	for _, file := range files {
		node := ring.GetNode(file)
		distribution[node] = append(distribution[node], file)
		fmt.Printf("  %-35s → %s\n", file, node)
	}

	fmt.Println()
	fmt.Println("--- Distribution Summary ---")
	for node, nodeFiles := range distribution {
		fmt.Printf("  %s: %d files\n", node, len(nodeFiles))
	}

	// Show replication (3 replicas per file)
	fmt.Println()
	fmt.Println("--- Replication (3 replicas per file) ---")
	for _, file := range files[:3] {
		replicas := ring.GetNodes(file, 3)
		fmt.Printf("  %s → %v\n", file, replicas)
	}

	// Now add a 4th node — see how few keys move!
	fmt.Println()
	fmt.Println("--- Adding storage-node-4 ---")
	ring.AddNode("storage-node-4")
	fmt.Println()

	fmt.Println("--- File Distribution (4 nodes, after adding node) ---")
	moved := 0
	newDistribution := make(map[string][]string)
	for _, file := range files {
		oldNode := ""
		for node, nodeFiles := range distribution {
			for _, f := range nodeFiles {
				if f == file {
					oldNode = node
				}
			}
		}
		newNode := ring.GetNode(file)
		newDistribution[newNode] = append(newDistribution[newNode], file)
		
		marker := ""
		if oldNode != newNode {
			marker = " ← MOVED!"
			moved++
		}
		fmt.Printf("  %-35s → %s%s\n", file, newNode, marker)
	}

	fmt.Println()
	fmt.Printf("--- Result: Only %d out of %d files moved (%.0f%%) ---\n",
		moved, len(files), float64(moved)/float64(len(files))*100)
	fmt.Println("   Without consistent hashing, ~75% would have moved!")

	fmt.Println()
	fmt.Println("--- Distribution Summary (4 nodes) ---")
	for node, nodeFiles := range newDistribution {
		fmt.Printf("  %s: %d files\n", node, len(nodeFiles))
	}

	// Remove a node — simulate failure
	fmt.Println()
	fmt.Println("--- Simulating node failure: removing storage-node-2 ---")
	ring.RemoveNode("storage-node-2")
	fmt.Println("--- Remaining files redistributed automatically ---")
	for _, file := range files {
		node := ring.GetNode(file)
		fmt.Printf("  %-35s → %s\n", file, node)
	}
}
