package errors

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/zde37/forge/mocks"
	"go.uber.org/mock/gomock"
)

func TestDefaultRetryConfig(t *testing.T) {
	config := DefaultRetryConfig()

	require.NotNil(t, config, "DefaultRetryConfig returned nil")
	assert.Positive(t, config.MaxAttempts, "MaxAttempts should be positive")
	assert.Positive(t, config.InitialDelay, "InitialDelay should be positive")
	assert.Positive(t, config.MaxDelay, "MaxDelay should be positive")
	assert.Positive(t, config.BackoffFactor, "BackoffFactor should be positive")
	assert.NotEmpty(t, config.RetryableErrors, "RetryableErrors should not be empty")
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
	require.NoError(t, err, "Retry failed")
	assert.Equal(t, 1, attempts, "Expected 1 attempt")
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
	require.NoError(t, err, "Retry should succeed")
	assert.Equal(t, 3, attempts, "Expected 3 attempts")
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
	require.Error(t, err, "Retry should fail after max attempts")
	assert.Equal(t, 3, attempts, "Expected 3 attempts")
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
	require.Error(t, err, "Retry should fail immediately for non-retryable error")
	assert.Equal(t, 1, attempts, "Expected 1 attempt for non-retryable error")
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
	require.Error(t, err, "Retry should fail with context cancellation")
	assert.Equal(t, context.Canceled, err, "Expected context.Canceled")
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
		assert.Equal(t, tt.expect, delay, "Attempt %d delay mismatch", tt.attempt)
	}

	// Test max delay cap
	largeDelay := config.calculateDelay(100)
	assert.LessOrEqual(t, largeDelay, config.MaxDelay, "Delay should not exceed MaxDelay")
}

func TestRetryConfigIsRetryable(t *testing.T) {
	config := DefaultRetryConfig()

	// Test retryable worker error
	retryableErr := NewWorkerError(ErrCodeWorkerTimeout, "timeout").
		WithRetryable(true, 1*time.Second)
	assert.True(t, config.isRetryable(retryableErr), "Should be retryable")

	// Test configured retryable error code
	networkErr := NewNetworkError(ErrCodeNetworkFailure, "network failed")
	assert.True(t, config.isRetryable(networkErr), "Network errors should be retryable by default config")

	// Test non-retryable error
	validationErr := NewValidationError(ErrCodeInvalidBlock, "invalid")
	assert.False(t, config.isRetryable(validationErr), "Validation errors should not be retryable")
}

func TestNewDefaultErrorReporter(t *testing.T) {
	reporter := NewDefaultErrorReporter(nil)

	require.NotNil(t, reporter, "NewDefaultErrorReporter returned nil")
	assert.NotNil(t, reporter.errors, "Reporter errors slice is nil")
}

func TestErrorReporterReportError(t *testing.T) {
	reporter := NewDefaultErrorReporter(nil)
	err := NewConsensusError(ErrCodeInvalidBlock, "test")

	reporter.ReportError(err)

	assert.Equal(t, 1, reporter.GetErrorCount(), "Expected 1 error")
}

func TestErrorReporterGetErrors(t *testing.T) {
	reporter := NewDefaultErrorReporter(nil)
	err1 := NewConsensusError(ErrCodeInvalidBlock, "test1")
	err2 := NewConsensusError(ErrCodeWorkerFailed, "test2")

	reporter.ReportError(err1)
	reporter.ReportError(err2)

	errors := reporter.GetErrors()
	assert.Len(t, errors, 2, "Expected 2 errors")

	// Ensure it returns a copy
	errors[0] = NewConsensusError(ErrCodeStorageFailure, "modified")
	assert.Equal(t, 2, reporter.GetErrorCount(), "Modifying returned errors should not affect reporter")
}

func TestErrorReporterClear(t *testing.T) {
	reporter := NewDefaultErrorReporter(nil)
	reporter.ReportError(NewConsensusError(ErrCodeInvalidBlock, "test"))

	reporter.Clear()

	assert.Equal(t, 0, reporter.GetErrorCount(), "Expected 0 errors after clear")
}

func TestRecoverPanic(t *testing.T) {
	err := RecoverPanic(func() {
		panic("test panic")
	})

	require.Error(t, err, "RecoverPanic should return error on panic")

	ce, ok := err.(*ConsensusError)
	require.True(t, ok, "RecoverPanic should return ConsensusError")
	assert.True(t, ce.IsCritical(), "Recovered panic should be critical")
}

func TestRecoverPanicNoError(t *testing.T) {
	err := RecoverPanic(func() {
		// Normal execution
	})

	assert.NoError(t, err, "RecoverPanic should return nil on normal execution")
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

	require.Error(t, err, "RecoverPanicWithContext should return error on panic")
	assert.True(t, customHandlerCalled, "Custom panic handler should be called")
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
		assert.Fail(t, "Panic handler not called within timeout")
	}
}

func TestNewGracefulDegradation(t *testing.T) {
	primary := func() error { return nil }
	fallback := func() error { return nil }

	gd := NewGracefulDegradation(primary, fallback)

	require.NotNil(t, gd, "NewGracefulDegradation returned nil")
	assert.NotNil(t, gd.primaryFn, "Primary function is nil")
	assert.NotNil(t, gd.fallbackFn, "Fallback function is nil")
	assert.NotNil(t, gd.retryConfig, "Retry config is nil")
}

func TestGracefulDegradationPrimarySuccess(t *testing.T) {
	ctx := context.Background()
	primaryCalled := false

	primary := func() error {
		primaryCalled = true
		return nil
	}

	fallback := func() error {
		assert.Fail(t, "Fallback should not be called")
		return nil
	}

	gd := NewGracefulDegradation(primary, fallback)
	err := gd.Execute(ctx)

	require.NoError(t, err, "Execute should succeed")
	assert.True(t, primaryCalled, "Primary should be called")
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

	assert.Error(t, err, "Execute should return wrapped error even with successful fallback")
	assert.True(t, fallbackCalled, "Fallback should be called")
}

func TestNewCircuitBreaker(t *testing.T) {
	cb := NewCircuitBreaker(3, 1*time.Second)

	require.NotNil(t, cb, "NewCircuitBreaker returned nil")
	assert.Equal(t, StateClosed, cb.state, "Initial state should be closed")
	assert.Equal(t, 3, cb.maxFailures, "Expected max failures 3")
}

func TestCircuitBreakerSuccess(t *testing.T) {
	cb := NewCircuitBreaker(3, 100*time.Millisecond)

	err := cb.Execute(func() error {
		return nil
	})

	assert.NoError(t, err, "Execute should succeed")
	assert.Equal(t, StateClosed, cb.GetState(), "Circuit should remain closed")
}

func TestCircuitBreakerOpens(t *testing.T) {
	cb := NewCircuitBreaker(3, 100*time.Millisecond)

	// Cause failures to open circuit
	for i := 0; i < 3; i++ {
		err := cb.Execute(func() error {
			return errors.New("failure")
		})
		require.Error(t, err)
	}

	assert.Equal(t, StateOpen, cb.GetState(), "Circuit should be open after max failures")

	// Subsequent calls should fail immediately
	err := cb.Execute(func() error {
		assert.Fail(t, "Function should not be called when circuit is open")
		return nil
	})

	assert.Error(t, err, "Execute should fail when circuit is open")
}

func TestCircuitBreakerHalfOpen(t *testing.T) {
	cb := NewCircuitBreaker(2, 50*time.Millisecond)

	// Open the circuit
	for i := 0; i < 2; i++ {
		err := cb.Execute(func() error {
			return errors.New("failure")
		})
		require.Error(t, err)
	}

	assert.Equal(t, StateOpen, cb.GetState(), "Circuit should be open")

	// Wait for reset timeout
	time.Sleep(60 * time.Millisecond)

	// Next call should transition to half-open
	err := cb.Execute(func() error {
		// Function will be called in half-open state
		return nil
	})
	require.NoError(t, err)

	// After successful calls, should close
	assert.NotEqual(t, StateOpen, cb.GetState(), "Circuit should not remain open after successful half-open calls")
}

func TestCircuitBreakerHalfOpenToOpen(t *testing.T) {
	cb := NewCircuitBreaker(2, 50*time.Millisecond)

	// Open the circuit
	for i := 0; i < 2; i++ {
		err := cb.Execute(func() error {
			return errors.New("failure")
		})
		require.Error(t, err)
	}

	// Wait for reset timeout
	time.Sleep(60 * time.Millisecond)

	// Fail in half-open state
	err := cb.Execute(func() error {
		return errors.New("still failing")
	})
	require.Error(t, err)

	assert.Equal(t, StateOpen, cb.GetState(), "Circuit should be open after failing in half-open")
}

func TestCircuitStates(t *testing.T) {
	states := []CircuitState{StateClosed, StateOpen, StateHalfOpen}

	for _, state := range states {
		assert.NotEmpty(t, state, "Circuit state should not be empty")
	}
}

func TestErrorReporterWithLogger(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	logger := mocks.NewMockLogger(ctrl)
	reporter := NewDefaultErrorReporter(logger)

	// Report critical error
	criticalErr := NewConsensusError(ErrCodeConsensusFailure, "critical").
		WithSeverity(SeverityCritical)

	// Expect Error to be called once for critical error
	logger.EXPECT().Error(gomock.Any(), gomock.Any()).Times(1)
	reporter.ReportError(criticalErr)

	// Report normal error
	normalErr := NewConsensusError(ErrCodeValidationFailed, "normal")

	// Expect Warn to be called once for normal error
	logger.EXPECT().Warn(gomock.Any(), gomock.Any()).Times(1)
	reporter.ReportError(normalErr)
}

func TestErrorReporterWithContext(t *testing.T) {
	reporter := NewDefaultErrorReporter(nil)
	err := NewConsensusError(ErrCodeInvalidBlock, "test")

	context := map[string]any{
		"height": 100,
		"hash":   "abc123",
	}

	reporter.ReportErrorWithContext(err, context)

	assert.Equal(t, 100, err.Context["height"], "Context not added to error")
	assert.Equal(t, "abc123", err.Context["hash"], "Context not added to error")
}
