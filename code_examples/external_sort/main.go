package main

// ============================================================
// External Merge Sort — Go Implementation
// Sort a file larger than RAM using limited memory
// THIS IS A FREQUENTLY ASKED COHESITY CODING QUESTION!
// ============================================================
//
// Problem: Sort a 100GB file with only 2GB of RAM
//
// Algorithm:
// 1. Read 2GB chunks → sort in memory → write to temp files
// 2. Merge all sorted temp files using a min-heap
//    (priority queue of size = number of chunks)
//
// Time:  O(N log N) total
// Space: O(chunk_size + num_chunks) for the merge phase

import (
	"container/heap"
	"fmt"
	"math/rand"
	"sort"
	"time"
)

// ============================================================
// Min-Heap for K-Way Merge
// ============================================================

// HeapItem represents an element from a sorted chunk
type HeapItem struct {
	Value    int // The actual value
	ChunkIdx int // Which chunk this came from
}

// MinHeap implements heap.Interface for HeapItem
type MinHeap []HeapItem

func (h MinHeap) Len() int            { return len(h) }
func (h MinHeap) Less(i, j int) bool  { return h[i].Value < h[j].Value }
func (h MinHeap) Swap(i, j int)       { h[i], h[j] = h[j], h[i] }

func (h *MinHeap) Push(x interface{}) {
	*h = append(*h, x.(HeapItem))
}

func (h *MinHeap) Pop() interface{} {
	old := *h
	n := len(old)
	item := old[n-1]
	*h = old[:n-1]
	return item
}

// ============================================================
// External Merge Sort Implementation
// ============================================================

// ExternalSort sorts data that doesn't fit in memory
// chunkSize = how many elements fit in RAM at once
func ExternalSort(data []int, chunkSize int) []int {
	n := len(data)
	fmt.Printf("Total elements: %d\n", n)
	fmt.Printf("Chunk size (RAM limit): %d elements\n", chunkSize)
	fmt.Println()

	// ---- Phase 1: Create sorted chunks ----
	fmt.Println("=== Phase 1: Create Sorted Chunks ===")
	var chunks [][]int

	for i := 0; i < n; i += chunkSize {
		end := i + chunkSize
		if end > n {
			end = n
		}

		// Read a chunk into "memory"
		chunk := make([]int, end-i)
		copy(chunk, data[i:end])

		// Sort in memory
		sort.Ints(chunk)

		// "Write sorted chunk to temp file" (we keep in memory for demo)
		chunks = append(chunks, chunk)
		fmt.Printf("  Chunk %d: sorted %d elements [%d...%d]\n",
			len(chunks), len(chunk), chunk[0], chunk[len(chunk)-1])
	}

	fmt.Printf("\nCreated %d sorted chunks\n\n", len(chunks))

	// ---- Phase 2: K-Way Merge using Min-Heap ----
	fmt.Println("=== Phase 2: K-Way Merge ===")

	// Initialize heap with first element from each chunk
	h := &MinHeap{}
	heap.Init(h)

	// Track current position in each chunk
	positions := make([]int, len(chunks))

	// Push first element of each chunk
	for i, chunk := range chunks {
		heap.Push(h, HeapItem{Value: chunk[0], ChunkIdx: i})
		positions[i] = 1 // Next position to read
	}

	// Merge
	result := make([]int, 0, n)

	for h.Len() > 0 {
		// Pop the smallest element
		smallest := heap.Pop(h).(HeapItem)
		result = append(result, smallest.Value)

		// Push next element from the same chunk
		chunkIdx := smallest.ChunkIdx
		pos := positions[chunkIdx]

		if pos < len(chunks[chunkIdx]) {
			heap.Push(h, HeapItem{
				Value:    chunks[chunkIdx][pos],
				ChunkIdx: chunkIdx,
			})
			positions[chunkIdx]++
		}
		// If chunk is exhausted, don't push anything
	}

	fmt.Printf("  Merged %d elements from %d chunks\n", len(result), len(chunks))

	return result
}

// ============================================================
// Verification
// ============================================================

func isSorted(data []int) bool {
	for i := 1; i < len(data); i++ {
		if data[i] < data[i-1] {
			return false
		}
	}
	return true
}

// ============================================================
// Demo
// ============================================================

func main() {
	fmt.Println("╔══════════════════════════════════════════════════╗")
	fmt.Println("║       EXTERNAL MERGE SORT                        ║")
	fmt.Println("║       Sort large data with limited RAM            ║")
	fmt.Println("╚══════════════════════════════════════════════════╝")
	fmt.Println()

	// Simulate: 1000 elements with only 200 elements fitting in "RAM"
	// In real life: 100GB data with 2GB RAM
	totalElements := 1000
	chunkSize := 200 // "RAM limit"

	fmt.Printf("Scenario: %d elements, RAM fits only %d at a time\n", totalElements, chunkSize)
	fmt.Printf("(Real world: 100GB file, 2GB RAM → 50 chunks)\n\n")

	// Generate random data
	data := make([]int, totalElements)
	for i := range data {
		data[i] = rand.Intn(100000)
	}

	start := time.Now()
	sorted := ExternalSort(data, chunkSize)
	elapsed := time.Since(start)

	fmt.Printf("\n=== Verification ===\n")
	fmt.Printf("  Is sorted: %v ✓\n", isSorted(sorted))
	fmt.Printf("  Elements: %d\n", len(sorted))
	fmt.Printf("  Time: %v\n", elapsed)
	fmt.Printf("  First 10: %v\n", sorted[:10])
	fmt.Printf("  Last 10:  %v\n", sorted[len(sorted)-10:])

	fmt.Println()
	fmt.Println("INTERVIEW NOTES:")
	fmt.Println("  1. Phase 1: O(N log C) where C = chunk size — sort each chunk")
	fmt.Println("  2. Phase 2: O(N log K) where K = number of chunks — heap merge")
	fmt.Println("  3. Total: O(N log N) — same as in-memory sort!")
	fmt.Println("  4. Disk I/O: Sequential reads/writes (efficient for HDD)")
	fmt.Println("  5. Memory: O(chunk_size + K) — one chunk in RAM + heap of size K")
	fmt.Println()
	fmt.Println("  FOLLOW-UP: What if data doesn't fit on a single disk?")
	fmt.Println("  → Distributed sort: MapReduce/Spark (sort per node, merge across nodes)")
}
