package main

// ============================================================
// Rate Limiter — Token Bucket + Sliding Window in Go
// Essential system design building block
// ============================================================

import (
	"fmt"
	"sync"
	"time"
)

// ============================================================
// 1. TOKEN BUCKET ALGORITHM
// ============================================================
// Allows bursts up to bucket capacity
// Refills at a constant rate

type TokenBucket struct {
	capacity   float64       // Maximum tokens
	rate       float64       // Tokens added per second
	tokens     float64       // Current tokens
	lastRefill time.Time     // Last refill timestamp
	mu         sync.Mutex
}

func NewTokenBucket(capacity int, ratePerSecond float64) *TokenBucket {
	return &TokenBucket{
		capacity:   float64(capacity),
		rate:       ratePerSecond,
		tokens:     float64(capacity), // Start full
		lastRefill: time.Now(),
	}
}

// Allow checks if a request is allowed (consumes one token)
func (tb *TokenBucket) Allow() bool {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	// Refill tokens based on elapsed time
	now := time.Now()
	elapsed := now.Sub(tb.lastRefill).Seconds()
	tb.tokens += elapsed * tb.rate
	if tb.tokens > tb.capacity {
		tb.tokens = tb.capacity
	}
	tb.lastRefill = now

	// Check if we have a token
	if tb.tokens >= 1 {
		tb.tokens--
		return true
	}

	return false // Rate limited!
}

// ============================================================
// 2. SLIDING WINDOW COUNTER
// ============================================================
// More accurate than fixed window, memory efficient

type SlidingWindowCounter struct {
	windowSize   time.Duration
	limit        int
	prevCount    int       // Requests in previous window
	currCount    int       // Requests in current window
	windowStart  time.Time // Start of current window
	mu           sync.Mutex
}

func NewSlidingWindowCounter(windowSize time.Duration, limit int) *SlidingWindowCounter {
	return &SlidingWindowCounter{
		windowSize:  windowSize,
		limit:       limit,
		windowStart: time.Now(),
	}
}

func (sw *SlidingWindowCounter) Allow() bool {
	sw.mu.Lock()
	defer sw.mu.Unlock()

	now := time.Now()

	// Check if we've moved to a new window
	elapsed := now.Sub(sw.windowStart)
	if elapsed >= sw.windowSize*2 {
		// More than 2 windows passed — reset everything
		sw.prevCount = 0
		sw.currCount = 0
		sw.windowStart = now
	} else if elapsed >= sw.windowSize {
		// Moved to next window
		sw.prevCount = sw.currCount
		sw.currCount = 0
		sw.windowStart = sw.windowStart.Add(sw.windowSize)
	}

	// Calculate weighted estimate
	windowProgress := now.Sub(sw.windowStart).Seconds() / sw.windowSize.Seconds()
	estimatedCount := float64(sw.prevCount)*(1-windowProgress) + float64(sw.currCount)

	if estimatedCount >= float64(sw.limit) {
		return false // Rate limited!
	}

	sw.currCount++
	return true
}

// ============================================================
// Demo
// ============================================================

func main() {
	fmt.Println("=== Token Bucket Rate Limiter ===")
	fmt.Println("Capacity: 5 tokens, Refill: 2 tokens/sec")
	fmt.Println()

	tb := NewTokenBucket(5, 2.0)

	// Burst: Use all 5 tokens quickly
	for i := 1; i <= 8; i++ {
		allowed := tb.Allow()
		status := "✅ ALLOWED"
		if !allowed {
			status = "❌ REJECTED (rate limited)"
		}
		fmt.Printf("  Request %d: %s\n", i, status)
	}

	// Wait for refill
	fmt.Println("\n  ⏰ Waiting 2 seconds for refill...")
	time.Sleep(2 * time.Second)

	for i := 9; i <= 13; i++ {
		allowed := tb.Allow()
		status := "✅ ALLOWED"
		if !allowed {
			status = "❌ REJECTED"
		}
		fmt.Printf("  Request %d: %s\n", i, status)
	}

	fmt.Println("\n=== Sliding Window Counter ===")
	fmt.Println("Window: 1 second, Limit: 3 requests/window")
	fmt.Println()

	sw := NewSlidingWindowCounter(1*time.Second, 3)

	for i := 1; i <= 6; i++ {
		allowed := sw.Allow()
		status := "✅ ALLOWED"
		if !allowed {
			status = "❌ REJECTED"
		}
		fmt.Printf("  Request %d: %s\n", i, status)
		time.Sleep(200 * time.Millisecond)
	}
}
