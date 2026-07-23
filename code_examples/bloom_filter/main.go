package main

// ============================================================
// Bloom Filter — Go Implementation
// Probabilistic data structure: "Might exist" or "Definitely no"
// Used in: Cassandra SSTables, cache penetration prevention,
//          HBase, LevelDB, Bitcoin SPV nodes
// ============================================================

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
)

// BloomFilter is a space-efficient probabilistic set
type BloomFilter struct {
	bits     []bool // Bit array
	size     uint   // Size of bit array
	numHash  uint   // Number of hash functions
	count    int    // Number of elements added
}

// NewBloomFilter creates a bloom filter sized for expected elements and false-positive rate
// Example: NewBloomFilter(1000000, 0.01) → 1M items, 1% false positive rate
func NewBloomFilter(expectedItems int, falsePositiveRate float64) *BloomFilter {
	// Optimal bit array size: m = -n*ln(p) / (ln(2))^2
	m := -float64(expectedItems) * math.Log(falsePositiveRate) / (math.Ln2 * math.Ln2)
	size := uint(math.Ceil(m))

	// Optimal number of hash functions: k = (m/n) * ln(2)
	k := float64(size) / float64(expectedItems) * math.Ln2
	numHash := uint(math.Ceil(k))

	fmt.Printf("[Bloom] Created: %d bits (%.1f KB), %d hash functions\n",
		size, float64(size)/8/1024, numHash)
	fmt.Printf("[Bloom] Expected items: %d, False positive rate: %.2f%%\n",
		expectedItems, falsePositiveRate*100)

	return &BloomFilter{
		bits:    make([]bool, size),
		size:    size,
		numHash: numHash,
	}
}

// getHashes returns numHash different hash values for a key
// Uses double hashing: h(i) = h1 + i*h2
func (bf *BloomFilter) getHashes(key string) []uint {
	h := sha256.Sum256([]byte(key))

	// Use first 8 bytes for two independent hash values
	h1 := binary.BigEndian.Uint64(h[:8])
	h2 := binary.BigEndian.Uint64(h[8:16])

	hashes := make([]uint, bf.numHash)
	for i := uint(0); i < bf.numHash; i++ {
		hashes[i] = uint((h1 + uint64(i)*h2) % uint64(bf.size))
	}
	return hashes
}

// Add inserts an element into the bloom filter
func (bf *BloomFilter) Add(key string) {
	for _, hash := range bf.getHashes(key) {
		bf.bits[hash] = true
	}
	bf.count++
}

// Contains checks if an element MIGHT be in the set
// Returns:
//   true  = "MIGHT exist" (could be false positive!)
//   false = "DEFINITELY does NOT exist" (100% certain)
func (bf *BloomFilter) Contains(key string) bool {
	for _, hash := range bf.getHashes(key) {
		if !bf.bits[hash] {
			return false // Definitely NOT in set
		}
	}
	return true // Might be in set (or false positive)
}

// FillRatio returns the percentage of bits that are set
func (bf *BloomFilter) FillRatio() float64 {
	set := 0
	for _, bit := range bf.bits {
		if bit {
			set++
		}
	}
	return float64(set) / float64(bf.size) * 100
}

// EstimatedFalsePositiveRate returns the current estimated FP rate
func (bf *BloomFilter) EstimatedFalsePositiveRate() float64 {
	// p = (1 - e^(-kn/m))^k
	m := float64(bf.size)
	k := float64(bf.numHash)
	n := float64(bf.count)
	return math.Pow(1-math.Exp(-k*n/m), k)
}

// ============================================================
// Demo: Using Bloom Filter for cache penetration prevention
// ============================================================

func main() {
	fmt.Println("=== Bloom Filter Demo ===")
	fmt.Println("Scenario: Prevent cache penetration attacks on backup catalog")
	fmt.Println()

	// Create bloom filter for 1 million backup file entries, 1% FP rate
	bf := NewBloomFilter(1_000_000, 0.01)
	fmt.Println()

	// Simulate adding known backup files to the bloom filter
	knownFiles := []string{
		"backup-2024-01-15-full.tar.gz",
		"backup-2024-01-16-incr.tar.gz",
		"backup-2024-01-17-incr.tar.gz",
		"database-snapshot-20240115.sql",
		"vm-image-prod-01.qcow2",
		"config-backup-v4.2.1.zip",
		"user-data-export-2024.json",
		"certificate-bundle-2024.pem",
	}

	fmt.Println("--- Adding known files ---")
	for _, file := range knownFiles {
		bf.Add(file)
		fmt.Printf("  Added: %s\n", file)
	}
	fmt.Println()

	// Check for known files (should all return true)
	fmt.Println("--- Checking known files (expect: ALL positive) ---")
	for _, file := range knownFiles {
		result := bf.Contains(file)
		fmt.Printf("  %-45s → %v ✅\n", file, result)
	}
	fmt.Println()

	// Check for NON-EXISTENT files (should mostly return false)
	fmt.Println("--- Checking NON-EXISTENT files (expect: ALL negative) ---")
	nonExistent := []string{
		"backup-2024-01-99-full.tar.gz",
		"totally-fake-file.dat",
		"hacker-trying-to-access.exe",
		"nonexistent-database.sql",
		"random-key-12345",
	}
	for _, file := range nonExistent {
		result := bf.Contains(file)
		status := "✅ Correctly rejected"
		if result {
			status = "⚠️ FALSE POSITIVE (would query DB unnecessarily)"
		}
		fmt.Printf("  %-45s → %v %s\n", file, result, status)
	}
	fmt.Println()

	// Statistics
	fmt.Println("--- Statistics ---")
	fmt.Printf("  Elements added: %d\n", bf.count)
	fmt.Printf("  Bit array fill ratio: %.4f%%\n", bf.FillRatio())
	fmt.Printf("  Estimated FP rate: %.6f%%\n", bf.EstimatedFalsePositiveRate()*100)
	fmt.Println()

	// False positive rate test with more data
	fmt.Println("--- False Positive Rate Test (adding 10,000 items) ---")
	bf2 := NewBloomFilter(10_000, 0.01)
	fmt.Println()

	// Add 10,000 items
	for i := 0; i < 10_000; i++ {
		bf2.Add(fmt.Sprintf("backup-file-%d", i))
	}

	// Test 10,000 items that were NOT added
	falsePositives := 0
	testCount := 10_000
	for i := 10_000; i < 10_000+testCount; i++ {
		if bf2.Contains(fmt.Sprintf("backup-file-%d", i)) {
			falsePositives++
		}
	}

	fmt.Printf("  Items in filter: 10,000\n")
	fmt.Printf("  Test queries: %d (all non-existent)\n", testCount)
	fmt.Printf("  False positives: %d (%.2f%%)\n", falsePositives,
		float64(falsePositives)/float64(testCount)*100)
	fmt.Printf("  Expected FP rate: ~1.00%%\n")
	fmt.Printf("  Fill ratio: %.1f%%\n", bf2.FillRatio())
	fmt.Println()

	fmt.Println("=== HOW THIS PREVENTS CACHE PENETRATION ===")
	fmt.Println(`
  Without Bloom Filter:
    Request for "nonexistent-key"
    → Cache MISS → Query Database → Not found → Repeat forever!
    Attacker sends 1M requests for non-existent keys → DB overwhelmed!

  With Bloom Filter:
    Request for "nonexistent-key"
    → Check Bloom Filter → DEFINITELY NOT in DB → Return 404 immediately!
    No database query needed. Attack prevented!

  Memory: 1M items × 10 bits = 1.2 MB (vs 50+ MB for a HashSet)`)
}
