package errors

import (
	"context"
	"fmt"
	"log"
	"math"
	"time"
)

// RetryConfig configures retry behavior
type RetryConfig struct {
	MaxAttempts     int
	InitialDelay    time.Duration
	MaxDelay        time.Duration
	BackoffFactor   float64
	RetryableErrors []ErrorCode
}

// DefaultRetryConfig returns a default retry configuration
func DefaultRetryConfig() *RetryConfig {
	return &RetryConfig{
		MaxAttempts:   3,
		InitialDelay:  100 * time.Millisecond,
		MaxDelay:      10 * time.Second,
		BackoffFactor: 2.0,
		RetryableErrors: []ErrorCode{
			ErrCodeWorkerTimeout,
			ErrCodeNetworkFailure,
			ErrCodePeerTimeout,
			ErrCodeConnectionLost,
		},
	}
}

// Retry executes a function with retry logic
func Retry(ctx context.Context, config *RetryConfig, fn func() error) error {
	var lastErr error

	for attempt := 0; attempt < config.MaxAttempts; attempt++ {
		// Execute the function
		err := fn()
		if err == nil {
			return nil
		}

		lastErr = err

		// Check if error is retryable
		if !config.isRetryable(err) {
			return err
		}

		// Check if we've exhausted attempts
		if attempt >= config.MaxAttempts-1 {
			break
		}

		// Calculate backoff delay
		delay := config.calculateDelay(attempt)

		// Wait with context cancellation support
		select {
		case <-time.After(delay):
			// Continue to next attempt
		case <-ctx.Done():
			return ctx.Err()
		}
	}

	return fmt.Errorf("max retry attempts (%d) exceeded: %w", config.MaxAttempts, lastErr)
}

// isRetryable checks if an error should be retried
func (c *RetryConfig) isRetryable(err error) bool {
	// Check if error implements IsRetryable
	if IsRetryable(err) {
		return true
	}

	// Check against configured retryable error codes
	code := GetCode(err)
	for _, retryableCode := range c.RetryableErrors {
		if code == retryableCode {
			return true
		}
	}

	return false
}

// calculateDelay calculates the delay for a retry attempt using exponential backoff
func (c *RetryConfig) calculateDelay(attempt int) time.Duration {
	delay := float64(c.InitialDelay) * math.Pow(c.BackoffFactor, float64(attempt))

	if delay > float64(c.MaxDelay) {
		return c.MaxDelay
	}

	return time.Duration(delay)
}

// ErrorReporter defines the interface for error reporting
type ErrorReporter interface {
	// ReportError reports an error
	ReportError(err error)

	// ReportErrorWithContext reports an error with additional context
	ReportErrorWithContext(err error, context map[string]any)

	// GetErrors returns all reported errors
	GetErrors() []error

	// GetErrorCount returns the number of reported errors
	GetErrorCount() int

	// Clear clears all reported errors
	Clear()
}

// DefaultErrorReporter implements a basic error reporter
type DefaultErrorReporter struct {
	errors []error
	logger Logger
}

// Logger defines a simple logging interface
type Logger interface {
	Error(msg string, args ...any)
	Warn(msg string, args ...any)
	Info(msg string, args ...any)
}

// NewDefaultErrorReporter creates a new default error reporter
func NewDefaultErrorReporter(logger Logger) *DefaultErrorReporter {
	return &DefaultErrorReporter{
		errors: []error{},
		logger: logger,
	}
}

// ReportError reports an error
func (r *DefaultErrorReporter) ReportError(err error) {
	r.errors = append(r.errors, err)

	if r.logger != nil {
		if IsCritical(err) {
			r.logger.Error("Critical error reported", "error", err)
		} else {
			r.logger.Warn("Error reported", "error", err)
		}
	}
}

// ReportErrorWithContext reports an error with additional context
func (r *DefaultErrorReporter) ReportErrorWithContext(err error, context map[string]any) {
	// Add context to error if it's a ConsensusError
	if ce, ok := err.(*ConsensusError); ok {
		for k, v := range context {
			ce.WithContext(k, v)
		}
	}

	r.ReportError(err)
}

// GetErrors returns all reported errors
func (r *DefaultErrorReporter) GetErrors() []error {
	// Return a copy
	errors := make([]error, len(r.errors))
	copy(errors, r.errors)
	return errors
}

// GetErrorCount returns the number of reported errors
func (r *DefaultErrorReporter) GetErrorCount() int {
	return len(r.errors)
}

// Clear clears all reported errors
func (r *DefaultErrorReporter) Clear() {
	r.errors = []error{}
}

// RecoverPanic recovers from a panic and converts it to an error
func RecoverPanic(fn func()) (err error) {
	defer func() {
		if r := recover(); r != nil {
			// Convert panic to error
			err = NewConsensusError(
				ErrCodeConsensusFailure,
				fmt.Sprintf("panic recovered: %v", r),
			).WithSeverity(SeverityCritical)
		}
	}()

	fn()
	return nil
}

// RecoverPanicWithContext recovers from a panic with a custom error handler
func RecoverPanicWithContext(fn func(), onPanic func(any) error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			if onPanic != nil {
				err = onPanic(r)
			} else {
				err = NewConsensusError(
					ErrCodeConsensusFailure,
					fmt.Sprintf("panic recovered: %v", r),
				).WithSeverity(SeverityCritical)
			}
		}
	}()

	fn()
	return nil
}

// SafeGo runs a goroutine with panic recovery
func SafeGo(fn func(), onPanic func(any)) {
	go func() {
		defer func() {
			if r := recover(); r != nil {
				if onPanic != nil {
					onPanic(r)
				} else {
					log.Printf("Panic in goroutine: %v\n%s", r, captureStackTrace())
				}
			}
		}()

		fn()
	}()
}

// GracefulDegradation provides graceful degradation for operations
type GracefulDegradation struct {
	primaryFn   func() error
	fallbackFn  func() error
	shouldRetry func(error) bool
	retryConfig *RetryConfig
}

// NewGracefulDegradation creates a new graceful degradation handler
func NewGracefulDegradation(primary, fallback func() error) *GracefulDegradation {
	return &GracefulDegradation{
		primaryFn:  primary,
		fallbackFn: fallback,
		shouldRetry: func(err error) bool {
			return IsRetryable(err)
		},
		retryConfig: DefaultRetryConfig(),
	}
}

// WithRetryConfig sets the retry configuration
func (g *GracefulDegradation) WithRetryConfig(config *RetryConfig) *GracefulDegradation {
	g.retryConfig = config
	return g
}

// WithShouldRetry sets a custom retry condition
func (g *GracefulDegradation) WithShouldRetry(fn func(error) bool) *GracefulDegradation {
	g.shouldRetry = fn
	return g
}

// Execute attempts the primary function with retry, falling back if necessary
func (g *GracefulDegradation) Execute(ctx context.Context) error {
	// Try primary function with retry
	err := Retry(ctx, g.retryConfig, g.primaryFn)
	if err == nil {
		return nil
	}

	// If primary failed and we have a fallback, try it
	if g.fallbackFn != nil {
		fallbackErr := g.fallbackFn()
		if fallbackErr == nil {
			// Fallback succeeded, but return the original error wrapped
			return Wrap(err, ErrCodeConsensusFailure, "primary operation failed, fallback succeeded")
		}

		// Both failed
		return fmt.Errorf("primary and fallback failed - primary: %w, fallback: %v", err, fallbackErr)
	}

	return err
}

// CircuitBreaker implements the circuit breaker pattern
type CircuitBreaker struct {
	maxFailures   int
	resetTimeout  time.Duration
	failures      int
	lastFailTime  time.Time
	state         CircuitState
	halfOpenCalls int
	maxHalfOpen   int
}

// CircuitState represents the state of a circuit breaker
type CircuitState string

const (
	StateClosed   CircuitState = "closed"
	StateOpen     CircuitState = "open"
	StateHalfOpen CircuitState = "half_open"
)

// NewCircuitBreaker creates a new circuit breaker
func NewCircuitBreaker(maxFailures int, resetTimeout time.Duration) *CircuitBreaker {
	return &CircuitBreaker{
		maxFailures:  maxFailures,
		resetTimeout: resetTimeout,
		state:        StateClosed,
		maxHalfOpen:  3,
	}
}

// Execute executes a function with circuit breaker protection
func (cb *CircuitBreaker) Execute(fn func() error) error {
	// Check if circuit is open
	if cb.state == StateOpen {
		// Check if we should transition to half-open
		if time.Since(cb.lastFailTime) >= cb.resetTimeout {
			cb.state = StateHalfOpen
			cb.halfOpenCalls = 0
		} else {
			return NewConsensusError(
				ErrCodeConsensusFailure,
				"circuit breaker is open",
			).WithSeverity(SeverityWarning)
		}
	}

	// Execute function
	err := fn()

	// Update state based on result
	if err != nil {
		cb.onFailure()
		return err
	}

	cb.onSuccess()
	return nil
}

// onFailure handles a failed execution
func (cb *CircuitBreaker) onFailure() {
	cb.failures++
	cb.lastFailTime = time.Now()

	if cb.state == StateHalfOpen {
		// Failed in half-open state, go back to open
		cb.state = StateOpen
	} else if cb.failures >= cb.maxFailures {
		// Too many failures, open the circuit
		cb.state = StateOpen
	}
}

// onSuccess handles a successful execution
func (cb *CircuitBreaker) onSuccess() {
	if cb.state == StateHalfOpen {
		cb.halfOpenCalls++
		if cb.halfOpenCalls >= cb.maxHalfOpen {
			// Enough successful calls in half-open, close the circuit
			cb.state = StateClosed
			cb.failures = 0
		}
	} else if cb.state == StateClosed {
		// Reset failure count on success
		cb.failures = 0
	}
}

// GetState returns the current circuit breaker state
func (cb *CircuitBreaker) GetState() CircuitState {
	return cb.state
}
