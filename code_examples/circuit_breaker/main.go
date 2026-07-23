package main

// ============================================================
// Circuit Breaker Pattern — Go Implementation
// Prevents cascading failures in distributed systems
// Commonly discussed in Cohesity/Veritas system design interviews
// ============================================================

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

// State represents the circuit breaker state
type State int

const (
	StateClosed   State = iota // Normal operation
	StateOpen                  // Failing, reject all calls
	StateHalfOpen              // Testing with one request
)

func (s State) String() string {
	switch s {
	case StateClosed:
		return "CLOSED"
	case StateOpen:
		return "OPEN"
	case StateHalfOpen:
		return "HALF-OPEN"
	default:
		return "UNKNOWN"
	}
}

var (
	ErrCircuitOpen = errors.New("circuit breaker is OPEN — request rejected")
	ErrTooManyFailures = errors.New("too many failures")
)

// CircuitBreaker implements the circuit breaker pattern
type CircuitBreaker struct {
	name             string
	maxFailures      int           // Failures before opening
	timeout          time.Duration // How long to stay open
	halfOpenMaxCalls int           // Max calls in half-open state

	mu               sync.Mutex
	state            State
	failureCount     int
	successCount     int
	lastFailureTime  time.Time
	halfOpenCalls    int
}

// NewCircuitBreaker creates a new circuit breaker
func NewCircuitBreaker(name string, maxFailures int, timeout time.Duration) *CircuitBreaker {
	return &CircuitBreaker{
		name:             name,
		maxFailures:      maxFailures,
		timeout:          timeout,
		halfOpenMaxCalls: 1,
		state:            StateClosed,
	}
}

// Execute runs the given function through the circuit breaker
func (cb *CircuitBreaker) Execute(fn func() error) error {
	cb.mu.Lock()

	// Check if we should transition from OPEN → HALF-OPEN
	if cb.state == StateOpen {
		if time.Since(cb.lastFailureTime) > cb.timeout {
			cb.state = StateHalfOpen
			cb.halfOpenCalls = 0
			fmt.Printf("  [%s] ⚡ OPEN → HALF-OPEN (timeout expired, testing...)\n", cb.name)
		} else {
			cb.mu.Unlock()
			fmt.Printf("  [%s] ❌ OPEN — rejecting request\n", cb.name)
			return ErrCircuitOpen
		}
	}

	// In HALF-OPEN, limit concurrent test calls
	if cb.state == StateHalfOpen {
		if cb.halfOpenCalls >= cb.halfOpenMaxCalls {
			cb.mu.Unlock()
			return ErrCircuitOpen
		}
		cb.halfOpenCalls++
	}

	cb.mu.Unlock()

	// Execute the actual function
	err := fn()

	cb.mu.Lock()
	defer cb.mu.Unlock()

	if err != nil {
		cb.onFailure()
		return err
	}

	cb.onSuccess()
	return nil
}

func (cb *CircuitBreaker) onSuccess() {
	cb.failureCount = 0
	cb.successCount++

	if cb.state == StateHalfOpen {
		cb.state = StateClosed
		fmt.Printf("  [%s] ✅ HALF-OPEN → CLOSED (test request succeeded)\n", cb.name)
	}
}

func (cb *CircuitBreaker) onFailure() {
	cb.failureCount++
	cb.lastFailureTime = time.Now()

	switch cb.state {
	case StateClosed:
		if cb.failureCount >= cb.maxFailures {
			cb.state = StateOpen
			fmt.Printf("  [%s] 🔴 CLOSED → OPEN (failures: %d/%d)\n",
				cb.name, cb.failureCount, cb.maxFailures)
		}
	case StateHalfOpen:
		cb.state = StateOpen
		fmt.Printf("  [%s] 🔴 HALF-OPEN → OPEN (test request failed)\n", cb.name)
	}
}

// State returns the current state of the circuit breaker
func (cb *CircuitBreaker) CurrentState() State {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	return cb.state
}

// ============================================================
// Demo: Simulating a backup service calling a storage backend
// ============================================================

func main() {
	fmt.Println("=== Circuit Breaker Demo ===")
	fmt.Println("Simulating backup service → storage backend calls")
	fmt.Println()

	// Create circuit breaker: open after 3 failures, reset after 2 seconds
	cb := NewCircuitBreaker("storage-backend", 3, 2*time.Second)

	callCount := 0

	// Simulate a flaky storage backend
	callStorageBackend := func() error {
		callCount++
		if callCount <= 5 {
			// First 5 calls fail (simulating storage outage)
			return fmt.Errorf("storage connection refused")
		}
		// After that, backend recovers
		fmt.Printf("  [storage] ✅ Request succeeded (call #%d)\n", callCount)
		return nil
	}

	// Make calls through the circuit breaker
	for i := 1; i <= 12; i++ {
		fmt.Printf("\n--- Call %d (state: %s) ---\n", i, cb.CurrentState())
		
		err := cb.Execute(callStorageBackend)
		if err != nil {
			fmt.Printf("  Error: %v\n", err)
		}

		// Simulate time passing
		if i == 7 {
			fmt.Println("\n  ⏰ Waiting 3 seconds for timeout...")
			time.Sleep(3 * time.Second)
		} else {
			time.Sleep(200 * time.Millisecond)
		}
	}

	fmt.Println("\n=== Final state:", cb.CurrentState(), "===")
}
