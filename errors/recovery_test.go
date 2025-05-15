package errors

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestDefaultRetryConfig(t *testing.T) {
	config := DefaultRetryConfig()

	if config == nil {
		t.Fatal("DefaultRetryConfig returned nil")
	}

	if config.MaxAttempts <= 0 {
		t.Error("MaxAttempts should be positive")
	}

	if config.InitialDelay <= 0 {
		t.Error("InitialDelay should be positive")
	}

	if config.MaxDelay <= 0 {
		t.Error("MaxDelay should be positive")
	}

	if config.BackoffFactor <= 0 {
		t.Error("BackoffFactor should be positive")
	}

	if len(config.RetryableErrors) == 0 {
		t.Error("RetryableErrors should not be empty")
	}
}

func TestRetrySuccess(t *testing.T) {
	ctx := context.Background()
	config := DefaultRetryConfig()

	attempts := 0
	fn := func() error {
		attempts++
		return nil
	}

	err := Retry(ctx, config, fn)
	if err != nil {
		t.Fatalf("Retry failed: %v", err)
	}

	if attempts != 1 {
		t.Errorf("Expected 1 attempt, got %d", attempts)
	}
}

func TestRetryEventualSuccess(t *testing.T) {
	ctx := context.Background()
	config := DefaultRetryConfig()
	config.InitialDelay = 1 * time.Millisecond
	config.MaxAttempts = 3

	attempts := 0
	fn := func() error {
		attempts++
		if attempts < 3 {
			return NewWorkerError(ErrCodeWorkerTimeout, "timeout").
				WithRetryable(true, 1*time.Millisecond)
		}
		return nil
	}

	err := Retry(ctx, config, fn)
	if err != nil {
		t.Fatalf("Retry should succeed: %v", err)
	}

	if attempts != 3 {
		t.Errorf("Expected 3 attempts, got %d", attempts)
	}
}

func TestRetryMaxAttemptsExceeded(t *testing.T) {
	ctx := context.Background()
	config := DefaultRetryConfig()
	config.InitialDelay = 1 * time.Millisecond
	config.MaxAttempts = 3

	attempts := 0
	fn := func() error {
		attempts++
		return NewWorkerError(ErrCodeWorkerTimeout, "timeout").
			WithRetryable(true, 1*time.Millisecond)
	}

	err := Retry(ctx, config, fn)
	if err == nil {
		t.Fatal("Retry should fail after max attempts")
	}

	if attempts != 3 {
		t.Errorf("Expected 3 attempts, got %d", attempts)
	}
}

func TestRetryNonRetryableError(t *testing.T) {
	ctx := context.Background()
	config := DefaultRetryConfig()

	attempts := 0
	fn := func() error {
		attempts++
		return NewConsensusError(ErrCodeInvalidBlock, "invalid block")
	}

	err := Retry(ctx, config, fn)
	if err == nil {
		t.Fatal("Retry should fail immediately for non-retryable error")
	}

	if attempts != 1 {
		t.Errorf("Expected 1 attempt for non-retryable error, got %d", attempts)
	}
}

func TestRetryContextCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	config := DefaultRetryConfig()
	config.InitialDelay = 100 * time.Millisecond

	attempts := 0
	fn := func() error {
		attempts++
		if attempts == 1 {
			// Cancel context after first attempt
			go func() {
				time.Sleep(10 * time.Millisecond)
				cancel()
			}()
		}
		return NewWorkerError(ErrCodeWorkerTimeout, "timeout").
			WithRetryable(true, 1*time.Second)
	}

	err := Retry(ctx, config, fn)
	if err == nil {
		t.Fatal("Retry should fail with context cancellation")
	}

	if err != context.Canceled {
		t.Errorf("Expected context.Canceled, got %v", err)
	}
}

func TestRetryConfigCalculateDelay(t *testing.T) {
	config := &RetryConfig{
		InitialDelay:  100 * time.Millisecond,
		MaxDelay:      10 * time.Second,
		BackoffFactor: 2.0,
	}

	tests := []struct {
		attempt int
		expect  time.Duration
	}{
		{0, 100 * time.Millisecond},
		{1, 200 * time.Millisecond},
		{2, 400 * time.Millisecond},
		{3, 800 * time.Millisecond},
	}

	for _, tt := range tests {
		delay := config.calculateDelay(tt.attempt)
		if delay != tt.expect {
			t.Errorf("Attempt %d: expected delay %v, got %v", tt.attempt, tt.expect, delay)
		}
	}

	// Test max delay cap
	largeDelay := config.calculateDelay(100)
	if largeDelay > config.MaxDelay {
		t.Errorf("Delay should not exceed MaxDelay: got %v, max %v", largeDelay, config.MaxDelay)
	}
}

func TestRetryConfigIsRetryable(t *testing.T) {
	config := DefaultRetryConfig()

	// Test retryable worker error
	retryableErr := NewWorkerError(ErrCodeWorkerTimeout, "timeout").
		WithRetryable(true, 1*time.Second)
	if !config.isRetryable(retryableErr) {
		t.Error("Should be retryable")
	}

	// Test configured retryable error code
	networkErr := NewNetworkError(ErrCodeNetworkFailure, "network failed")
	if !config.isRetryable(networkErr) {
		t.Error("Network errors should be retryable by default config")
	}

	// Test non-retryable error
	validationErr := NewValidationError(ErrCodeInvalidBlock, "invalid")
	if config.isRetryable(validationErr) {
		t.Error("Validation errors should not be retryable")
	}
}

func TestNewDefaultErrorReporter(t *testing.T) {
	reporter := NewDefaultErrorReporter(nil)

	if reporter == nil {
		t.Fatal("NewDefaultErrorReporter returned nil")
	}

	if reporter.errors == nil {
		t.Error("Reporter errors slice is nil")
	}
}

func TestErrorReporterReportError(t *testing.T) {
	reporter := NewDefaultErrorReporter(nil)
	err := NewConsensusError(ErrCodeInvalidBlock, "test")

	reporter.ReportError(err)

	if reporter.GetErrorCount() != 1 {
		t.Errorf("Expected 1 error, got %d", reporter.GetErrorCount())
	}
}

func TestErrorReporterGetErrors(t *testing.T) {
	reporter := NewDefaultErrorReporter(nil)
	err1 := NewConsensusError(ErrCodeInvalidBlock, "test1")
	err2 := NewConsensusError(ErrCodeWorkerFailed, "test2")

	reporter.ReportError(err1)
	reporter.ReportError(err2)

	errors := reporter.GetErrors()
	if len(errors) != 2 {
		t.Errorf("Expected 2 errors, got %d", len(errors))
	}

	// Ensure it returns a copy
	errors[0] = NewConsensusError(ErrCodeStorageFailure, "modified")
	if reporter.GetErrorCount() != 2 {
		t.Error("Modifying returned errors should not affect reporter")
	}
}

func TestErrorReporterClear(t *testing.T) {
	reporter := NewDefaultErrorReporter(nil)
	reporter.ReportError(NewConsensusError(ErrCodeInvalidBlock, "test"))

	reporter.Clear()

	if reporter.GetErrorCount() != 0 {
		t.Errorf("Expected 0 errors after clear, got %d", reporter.GetErrorCount())
	}
}

func TestRecoverPanic(t *testing.T) {
	err := RecoverPanic(func() {
		panic("test panic")
	})

	if err == nil {
		t.Fatal("RecoverPanic should return error on panic")
	}

	ce, ok := err.(*ConsensusError)
	if !ok {
		t.Fatal("RecoverPanic should return ConsensusError")
	}

	if !ce.IsCritical() {
		t.Error("Recovered panic should be critical")
	}
}

func TestRecoverPanicNoError(t *testing.T) {
	err := RecoverPanic(func() {
		// Normal execution
	})

	if err != nil {
		t.Errorf("RecoverPanic should return nil on normal execution, got %v", err)
	}
}

func TestRecoverPanicWithContext(t *testing.T) {
	customHandlerCalled := false
	onPanic := func(r any) error {
		customHandlerCalled = true
		return errors.New("custom panic handler")
	}

	err := RecoverPanicWithContext(func() {
		panic("test panic")
	}, onPanic)

	if err == nil {
		t.Fatal("RecoverPanicWithContext should return error on panic")
	}

	if !customHandlerCalled {
		t.Error("Custom panic handler should be called")
	}
}

func TestSafeGo(t *testing.T) {
	panicHandled := make(chan bool, 1)

	onPanic := func(r any) {
		panicHandled <- true
	}

	SafeGo(func() {
		panic("test panic")
	}, onPanic)

	// Wait for panic to be handled
	select {
	case <-panicHandled:
		// Success
	case <-time.After(1 * time.Second):
		t.Error("Panic handler not called within timeout")
	}
}

func TestNewGracefulDegradation(t *testing.T) {
	primary := func() error { return nil }
	fallback := func() error { return nil }

	gd := NewGracefulDegradation(primary, fallback)

	if gd == nil {
		t.Fatal("NewGracefulDegradation returned nil")
	}

	if gd.primaryFn == nil {
		t.Error("Primary function is nil")
	}

	if gd.fallbackFn == nil {
		t.Error("Fallback function is nil")
	}

	if gd.retryConfig == nil {
		t.Error("Retry config is nil")
	}
}

func TestGracefulDegradationPrimarySuccess(t *testing.T) {
	ctx := context.Background()
	primaryCalled := false

	primary := func() error {
		primaryCalled = true
		return nil
	}

	fallback := func() error {
		t.Error("Fallback should not be called")
		return nil
	}

	gd := NewGracefulDegradation(primary, fallback)
	err := gd.Execute(ctx)

	if err != nil {
		t.Fatalf("Execute should succeed: %v", err)
	}

	if !primaryCalled {
		t.Error("Primary should be called")
	}
}

func TestGracefulDegradationFallback(t *testing.T) {
	ctx := context.Background()
	fallbackCalled := false

	primary := func() error {
		return NewConsensusError(ErrCodeConsensusFailure, "primary failed")
	}

	fallback := func() error {
		fallbackCalled = true
		return nil
	}

	config := DefaultRetryConfig()
	config.MaxAttempts = 1
	config.InitialDelay = 1 * time.Millisecond

	gd := NewGracefulDegradation(primary, fallback).WithRetryConfig(config)
	err := gd.Execute(ctx)

	if err == nil {
		t.Error("Execute should return wrapped error even with successful fallback")
	}

	if !fallbackCalled {
		t.Error("Fallback should be called")
	}
}

func TestNewCircuitBreaker(t *testing.T) {
	cb := NewCircuitBreaker(3, 1*time.Second)

	if cb == nil {
		t.Fatal("NewCircuitBreaker returned nil")
	}

	if cb.state != StateClosed {
		t.Errorf("Initial state should be closed, got %s", cb.state)
	}

	if cb.maxFailures != 3 {
		t.Errorf("Expected max failures 3, got %d", cb.maxFailures)
	}
}

func TestCircuitBreakerSuccess(t *testing.T) {
	cb := NewCircuitBreaker(3, 100*time.Millisecond)

	err := cb.Execute(func() error {
		return nil
	})

	if err != nil {
		t.Errorf("Execute should succeed: %v", err)
	}

	if cb.GetState() != StateClosed {
		t.Errorf("Circuit should remain closed, got %s", cb.GetState())
	}
}

func TestCircuitBreakerOpens(t *testing.T) {
	cb := NewCircuitBreaker(3, 100*time.Millisecond)

	// Cause failures to open circuit
	for i := 0; i < 3; i++ {
		cb.Execute(func() error {
			return errors.New("failure")
		})
	}

	if cb.GetState() != StateOpen {
		t.Errorf("Circuit should be open after max failures, got %s", cb.GetState())
	}

	// Subsequent calls should fail immediately
	err := cb.Execute(func() error {
		t.Error("Function should not be called when circuit is open")
		return nil
	})

	if err == nil {
		t.Error("Execute should fail when circuit is open")
	}
}

func TestCircuitBreakerHalfOpen(t *testing.T) {
	cb := NewCircuitBreaker(2, 50*time.Millisecond)

	// Open the circuit
	for i := 0; i < 2; i++ {
		cb.Execute(func() error {
			return errors.New("failure")
		})
	}

	if cb.GetState() != StateOpen {
		t.Error("Circuit should be open")
	}

	// Wait for reset timeout
	time.Sleep(60 * time.Millisecond)

	// Next call should transition to half-open
	cb.Execute(func() error {
		// Function will be called in half-open state
		return nil
	})

	// After successful calls, should close
	if cb.GetState() == StateOpen {
		t.Error("Circuit should not remain open after successful half-open calls")
	}
}

func TestCircuitBreakerHalfOpenToOpen(t *testing.T) {
	cb := NewCircuitBreaker(2, 50*time.Millisecond)

	// Open the circuit
	for i := 0; i < 2; i++ {
		cb.Execute(func() error {
			return errors.New("failure")
		})
	}

	// Wait for reset timeout
	time.Sleep(60 * time.Millisecond)

	// Fail in half-open state
	cb.Execute(func() error {
		return errors.New("still failing")
	})

	if cb.GetState() != StateOpen {
		t.Errorf("Circuit should be open after failing in half-open, got %s", cb.GetState())
	}
}

func TestCircuitStates(t *testing.T) {
	states := []CircuitState{StateClosed, StateOpen, StateHalfOpen}

	for _, state := range states {
		if state == "" {
			t.Error("Circuit state should not be empty")
		}
	}
}

// Mock logger for testing
type mockLogger struct {
	errorCalls int
	warnCalls  int
	infoCalls  int
}

func (l *mockLogger) Error(msg string, args ...any) {
	l.errorCalls++
}

func (l *mockLogger) Warn(msg string, args ...any) {
	l.warnCalls++
}

func (l *mockLogger) Info(msg string, args ...any) {
	l.infoCalls++
}

func TestErrorReporterWithLogger(t *testing.T) {
	logger := &mockLogger{}
	reporter := NewDefaultErrorReporter(logger)

	// Report critical error
	criticalErr := NewConsensusError(ErrCodeConsensusFailure, "critical").
		WithSeverity(SeverityCritical)
	reporter.ReportError(criticalErr)

	if logger.errorCalls != 1 {
		t.Errorf("Expected 1 error call, got %d", logger.errorCalls)
	}

	// Report normal error
	normalErr := NewConsensusError(ErrCodeValidationFailed, "normal")
	reporter.ReportError(normalErr)

	if logger.warnCalls != 1 {
		t.Errorf("Expected 1 warn call, got %d", logger.warnCalls)
	}
}

func TestErrorReporterWithContext(t *testing.T) {
	reporter := NewDefaultErrorReporter(nil)
	err := NewConsensusError(ErrCodeInvalidBlock, "test")

	context := map[string]any{
		"height": 100,
		"hash":   "abc123",
	}

	reporter.ReportErrorWithContext(err, context)

	if err.Context["height"] != 100 {
		t.Error("Context not added to error")
	}

	if err.Context["hash"] != "abc123" {
		t.Error("Context not added to error")
	}
}
