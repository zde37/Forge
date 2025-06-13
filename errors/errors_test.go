package errors

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewConsensusError(t *testing.T) {
	err := NewConsensusError(ErrCodeInvalidBlock, "test error")

	require.NotNil(t, err, "NewConsensusError returned nil")

	assert.Equal(t, ErrCodeInvalidBlock, err.Code, "Expected code %s, got %s", ErrCodeInvalidBlock, err.Code)

	assert.Equal(t, "test error", err.Message, "Expected message 'test error', got '%s'", err.Message)

	assert.Equal(t, SeverityError, err.Severity, "Expected severity %s, got %s", SeverityError, err.Severity)

	assert.NotNil(t, err.Context, "Context map is nil")

	assert.NotEmpty(t, err.StackTrace, "Stack trace is empty")
}

func TestConsensusErrorError(t *testing.T) {
	err := NewConsensusError(ErrCodeValidationFailed, "validation failed")
	errStr := err.Error()

	assert.NotEmpty(t, errStr, "Error string is empty")

	// Check that error string contains key information
	assert.True(t, containsString(errStr, string(ErrCodeValidationFailed)), "Error string should contain error code")

	assert.True(t, containsString(errStr, "validation failed"), "Error string should contain message")
}

func TestConsensusErrorWithSeverity(t *testing.T) {
	err := NewConsensusError(ErrCodeInvalidBlock, "test").
		WithSeverity(SeverityCritical)

	assert.Equal(t, SeverityCritical, err.Severity, "Expected severity %s, got %s", SeverityCritical, err.Severity)
}

func TestConsensusErrorWithContext(t *testing.T) {
	err := NewConsensusError(ErrCodeInvalidBlock, "test").
		WithContext("blockHeight", 100).
		WithContext("validator", "test-validator")

	assert.Equal(t, 100, err.Context["blockHeight"], "blockHeight context not set correctly")

	assert.Equal(t, "test-validator", err.Context["validator"], "validator context not set correctly")
}

func TestConsensusErrorWithCause(t *testing.T) {
	cause := errors.New("underlying cause")
	err := NewConsensusError(ErrCodeInvalidBlock, "test").
		WithCause(cause)

	assert.Equal(t, cause, err.Cause, "Cause not set correctly")

	assert.Equal(t, cause, err.Unwrap(), "Unwrap should return the cause")
}

func TestConsensusErrorIsCritical(t *testing.T) {
	criticalErr := NewConsensusError(ErrCodeInvalidBlock, "test").
		WithSeverity(SeverityCritical)

	assert.True(t, criticalErr.IsCritical(), "Error should be critical")

	normalErr := NewConsensusError(ErrCodeInvalidBlock, "test")
	assert.False(t, normalErr.IsCritical(), "Error should not be critical")
}

func TestNewValidationError(t *testing.T) {
	err := NewValidationError(ErrCodeInvalidBlock, "invalid block")

	require.NotNil(t, err, "NewValidationError returned nil")

	assert.Equal(t, ErrCodeInvalidBlock, err.Code, "Expected code %s, got %s", ErrCodeInvalidBlock, err.Code)
}

func TestValidationErrorWithValidator(t *testing.T) {
	err := NewValidationError(ErrCodeInvalidBlock, "test").
		WithValidator("test-validator")

	assert.Equal(t, "test-validator", err.ValidatorName, "Expected validator name 'test-validator', got '%s'", err.ValidatorName)
}

func TestValidationErrorWithBlockHash(t *testing.T) {
	hash := []byte("test-hash")
	err := NewValidationError(ErrCodeInvalidBlock, "test").
		WithBlockHash(hash)

	assert.Equal(t, string(hash), string(err.BlockHash), "Block hash not set correctly")
}

func TestValidationErrorWithRule(t *testing.T) {
	err := NewValidationError(ErrCodeInvalidBlock, "test").
		WithRule("timestamp-rule")

	assert.Equal(t, "timestamp-rule", err.Rule, "Expected rule 'timestamp-rule', got '%s'", err.Rule)
}

func TestNewWorkerError(t *testing.T) {
	err := NewWorkerError(ErrCodeWorkerFailed, "worker failed")

	require.NotNil(t, err, "NewWorkerError returned nil")

	assert.False(t, err.Retryable, "Worker error should not be retryable by default")
}

func TestWorkerErrorWithWorkerID(t *testing.T) {
	err := NewWorkerError(ErrCodeWorkerFailed, "test").
		WithWorkerID("worker-1")

	assert.Equal(t, "worker-1", err.WorkerID, "Expected worker ID 'worker-1', got '%s'", err.WorkerID)
}

func TestWorkerErrorWithJobID(t *testing.T) {
	err := NewWorkerError(ErrCodeWorkerFailed, "test").
		WithJobID("job-123")

	assert.Equal(t, "job-123", err.JobID, "Expected job ID 'job-123', got '%s'", err.JobID)
}

func TestWorkerErrorWithRetryable(t *testing.T) {
	retryAfter := 5 * time.Second
	err := NewWorkerError(ErrCodeWorkerTimeout, "test").
		WithRetryable(true, retryAfter)

	assert.True(t, err.IsRetryable(), "Worker error should be retryable")

	assert.Equal(t, retryAfter, err.RetryAfter, "Expected retry after %v, got %v", retryAfter, err.RetryAfter)
}

func TestNewStorageError(t *testing.T) {
	err := NewStorageError(ErrCodeStorageFailure, "storage failed")

	require.NotNil(t, err, "NewStorageError returned nil")

	assert.Equal(t, ErrCodeStorageFailure, err.Code, "Expected code %s, got %s", ErrCodeStorageFailure, err.Code)
}

func TestStorageErrorWithKey(t *testing.T) {
	err := NewStorageError(ErrCodeKeyNotFound, "test").
		WithKey("test-key")

	assert.Equal(t, "test-key", err.Key, "Expected key 'test-key', got '%s'", err.Key)
}

func TestStorageErrorWithOperation(t *testing.T) {
	err := NewStorageError(ErrCodeStorageFailure, "test").
		WithOperation("GET")

	assert.Equal(t, "GET", err.Operation, "Expected operation 'GET', got '%s'", err.Operation)
}

func TestNewNetworkError(t *testing.T) {
	err := NewNetworkError(ErrCodeNetworkFailure, "network failed")

	require.NotNil(t, err, "NewNetworkError returned nil")

	assert.True(t, err.Retryable, "Network error should be retryable by default")
}

func TestNetworkErrorWithPeerID(t *testing.T) {
	err := NewNetworkError(ErrCodeNetworkFailure, "test").
		WithPeerID("peer-1")

	assert.Equal(t, "peer-1", err.PeerID, "Expected peer ID 'peer-1', got '%s'", err.PeerID)
}

func TestNetworkErrorWithAddress(t *testing.T) {
	err := NewNetworkError(ErrCodeNetworkFailure, "test").
		WithAddress("192.168.1.1:8080")

	assert.Equal(t, "192.168.1.1:8080", err.Address, "Expected address '192.168.1.1:8080', got '%s'", err.Address)
}

func TestNetworkErrorWithRetryable(t *testing.T) {
	err := NewNetworkError(ErrCodeNetworkFailure, "test").
		WithRetryable(false)

	assert.False(t, err.IsRetryable(), "Network error should not be retryable")
}

func TestWrap(t *testing.T) {
	cause := errors.New("underlying error")
	wrapped := Wrap(cause, ErrCodeValidationFailed, "validation failed")

	require.NotNil(t, wrapped, "Wrap returned nil")

	// Test nil wrapping
	nilWrapped := Wrap(nil, ErrCodeValidationFailed, "test")
	assert.Nil(t, nilWrapped, "Wrapping nil should return nil")
}

func TestWrapValidation(t *testing.T) {
	cause := errors.New("underlying error")
	wrapped := WrapValidation(cause, ErrCodeInvalidBlock, "invalid block")

	require.NotNil(t, wrapped, "WrapValidation returned nil")

	// The function signature returns error, not *ValidationError
	// Check that it has the validation error code
	assert.True(t, Is(wrapped, ErrCodeInvalidBlock), "Wrapped validation error should have correct error code")
}

func TestWrapWorker(t *testing.T) {
	cause := errors.New("underlying error")
	wrapped := WrapWorker(cause, ErrCodeWorkerFailed, "worker failed")

	require.NotNil(t, wrapped, "WrapWorker returned nil")

	// The function signature returns error, not *WorkerError
	// Check that it has the worker error code
	assert.True(t, Is(wrapped, ErrCodeWorkerFailed), "Wrapped worker error should have correct error code")
}

func TestIs(t *testing.T) {
	err := NewConsensusError(ErrCodeInvalidBlock, "test")

	assert.True(t, Is(err, ErrCodeInvalidBlock), "Is should return true for matching error code")

	assert.False(t, Is(err, ErrCodeWorkerFailed), "Is should return false for non-matching error code")

	assert.False(t, Is(nil, ErrCodeInvalidBlock), "Is should return false for nil error")

	// Test with different error types
	valErr := NewValidationError(ErrCodeValidationFailed, "test")
	assert.True(t, Is(valErr, ErrCodeValidationFailed), "Is should work with ValidationError")

	workerErr := NewWorkerError(ErrCodeWorkerTimeout, "test")
	assert.True(t, Is(workerErr, ErrCodeWorkerTimeout), "Is should work with WorkerError")
}

func TestGetCode(t *testing.T) {
	err := NewConsensusError(ErrCodeInvalidBlock, "test")
	code := GetCode(err)

	assert.Equal(t, ErrCodeInvalidBlock, code, "Expected code %s, got %s", ErrCodeInvalidBlock, code)

	assert.Empty(t, GetCode(nil), "GetCode should return empty string for nil error")

	// Test with standard error
	stdErr := errors.New("standard error")
	assert.Empty(t, GetCode(stdErr), "GetCode should return empty string for standard error")
}

func TestIsRetryableFunction(t *testing.T) {
	retryableErr := NewWorkerError(ErrCodeWorkerTimeout, "test").
		WithRetryable(true, 1*time.Second)

	assert.True(t, IsRetryable(retryableErr), "IsRetryable should return true for retryable worker error")

	networkErr := NewNetworkError(ErrCodeNetworkFailure, "test")
	assert.True(t, IsRetryable(networkErr), "IsRetryable should return true for network error")

	nonRetryableErr := NewConsensusError(ErrCodeInvalidBlock, "test")
	assert.False(t, IsRetryable(nonRetryableErr), "IsRetryable should return false for non-retryable error")

	assert.False(t, IsRetryable(nil), "IsRetryable should return false for nil error")
}

func TestIsCriticalFunction(t *testing.T) {
	criticalErr := NewConsensusError(ErrCodeInvalidBlock, "test").
		WithSeverity(SeverityCritical)

	assert.True(t, IsCritical(criticalErr), "IsCritical should return true for critical error")

	normalErr := NewConsensusError(ErrCodeInvalidBlock, "test")
	assert.False(t, IsCritical(normalErr), "IsCritical should return false for normal error")

	assert.False(t, IsCritical(nil), "IsCritical should return false for nil error")
}

func TestErrorCodes(t *testing.T) {
	// Test that all error codes are defined
	codes := []ErrorCode{
		ErrCodeConsensusFailure,
		ErrCodeInvalidConfiguration,
		ErrCodeNotInitialized,
		ErrCodeAlreadyRunning,
		ErrCodeNotRunning,
		ErrCodeValidationFailed,
		ErrCodeInvalidBlock,
		ErrCodeInvalidTransaction,
		ErrCodeInvalidSignature,
		ErrCodeInvalidTimestamp,
		ErrCodeInvalidDifficulty,
		ErrCodeWorkerFailed,
		ErrCodeWorkerTimeout,
		ErrCodeWorkerOverload,
		ErrCodeNoWorkersAvailable,
		ErrCodeStorageFailure,
		ErrCodeKeyNotFound,
		ErrCodeStateCorrupted,
		ErrCodeNetworkFailure,
		ErrCodePeerTimeout,
		ErrCodeConnectionLost,
	}

	for _, code := range codes {
		assert.NotEmpty(t, code, "Error code should not be empty")
	}
}

func TestSeverityLevels(t *testing.T) {
	severities := []Severity{
		SeverityCritical,
		SeverityError,
		SeverityWarning,
		SeverityInfo,
	}

	for _, severity := range severities {
		assert.NotEmpty(t, severity, "Severity should not be empty")
	}
}

func TestFluentAPI(t *testing.T) {
	// Test chaining of methods
	err := NewConsensusError(ErrCodeInvalidBlock, "test").
		WithSeverity(SeverityCritical).
		WithContext("height", 100).
		WithContext("hash", "abc123").
		WithCause(errors.New("underlying"))

	assert.Equal(t, SeverityCritical, err.Severity, "Fluent API didn't set severity")

	assert.Len(t, err.Context, 2, "Fluent API didn't set all context")

	assert.NotNil(t, err.Cause, "Fluent API didn't set cause")
}

// Helper function
func containsString(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && contains(s, substr))
}

func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
