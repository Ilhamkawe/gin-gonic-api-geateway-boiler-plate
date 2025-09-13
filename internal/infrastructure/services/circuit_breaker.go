package services

import (
	"context"
	"errors"
	"sync"
	"time"
)

// CircuitState represents the state of a circuit breaker
type CircuitState int

const (
	StateClosed CircuitState = iota
	StateHalfOpen
	StateOpen
)

// CircuitBreaker implements the circuit breaker pattern
type CircuitBreaker struct {
	maxFailures  int
	resetTimeout time.Duration
	timeout      time.Duration

	mutex        sync.RWMutex
	failures     int
	lastFailTime time.Time
	state        CircuitState
}

// NewCircuitBreaker creates a new circuit breaker
func NewCircuitBreaker(maxFailures int, resetTimeout, timeout time.Duration) *CircuitBreaker {
	return &CircuitBreaker{
		maxFailures:  maxFailures,
		resetTimeout: resetTimeout,
		timeout:      timeout,
		state:        StateClosed,
	}
}

// Execute executes a function with circuit breaker protection
func (cb *CircuitBreaker) Execute(ctx context.Context, fn func() error) error {
	cb.mutex.RLock()
	state := cb.state
	failures := cb.failures
	lastFailTime := cb.lastFailTime
	cb.mutex.RUnlock()

	// Check if circuit should be reset
	if state == StateOpen && time.Since(lastFailTime) > cb.resetTimeout {
		cb.mutex.Lock()
		cb.state = StateHalfOpen
		cb.mutex.Unlock()
		state = StateHalfOpen
	}

	// Circuit is open, return error immediately
	if state == StateOpen {
		return errors.New("circuit breaker is open")
	}

	// Circuit is half-open, only allow one request
	if state == StateHalfOpen {
		return cb.executeHalfOpen(ctx, fn)
	}

	// Circuit is closed, execute normally
	return cb.executeClosed(ctx, fn)
}

// executeClosed executes function when circuit is closed
func (cb *CircuitBreaker) executeClosed(ctx context.Context, fn func() error) error {
	// Create timeout context
	timeoutCtx, cancel := context.WithTimeout(ctx, cb.timeout)
	defer cancel()

	// Execute function in goroutine with timeout
	errChan := make(chan error, 1)
	go func() {
		errChan <- fn()
	}()

	select {
	case err := <-errChan:
		if err != nil {
			cb.recordFailure()
		} else {
			cb.recordSuccess()
		}
		return err
	case <-timeoutCtx.Done():
		cb.recordFailure()
		return errors.New("request timeout")
	}
}

// executeHalfOpen executes function when circuit is half-open
func (cb *CircuitBreaker) executeHalfOpen(ctx context.Context, fn func() error) error {
	// Create timeout context
	timeoutCtx, cancel := context.WithTimeout(ctx, cb.timeout)
	defer cancel()

	// Execute function in goroutine with timeout
	errChan := make(chan error, 1)
	go func() {
		errChan <- fn()
	}()

	select {
	case err := <-errChan:
		if err != nil {
			cb.recordFailure()
		} else {
			cb.recordSuccess()
		}
		return err
	case <-timeoutCtx.Done():
		cb.recordFailure()
		return errors.New("request timeout")
	}
}

// recordFailure records a failure and potentially opens the circuit
func (cb *CircuitBreaker) recordFailure() {
	cb.mutex.Lock()
	defer cb.mutex.Unlock()

	cb.failures++
	cb.lastFailTime = time.Now()

	if cb.failures >= cb.maxFailures {
		cb.state = StateOpen
	}
}

// recordSuccess records a success and potentially closes the circuit
func (cb *CircuitBreaker) recordSuccess() {
	cb.mutex.Lock()
	defer cb.mutex.Unlock()

	cb.failures = 0
	cb.state = StateClosed
}

// GetState returns the current state of the circuit breaker
func (cb *CircuitBreaker) GetState() CircuitState {
	cb.mutex.RLock()
	defer cb.mutex.RUnlock()
	return cb.state
}

// GetFailures returns the current failure count
func (cb *CircuitBreaker) GetFailures() int {
	cb.mutex.RLock()
	defer cb.mutex.RUnlock()
	return cb.failures
}
