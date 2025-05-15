package errors

import (
	"errors"
	"testing"
	"time"
)

func TestNewConsensusError(t *testing.T) {
	err := NewConsensusError(ErrCodeInvalidBlock, "test error")

	if err == nil {
		t.Fatal("NewConsensusError returned nil")
	}

	if err.Code != ErrCodeInvalidBlock {
		t.Errorf("Expected code %s, got %s", ErrCodeInvalidBlock, err.Code)
	}

	if err.Message != "test error" {
		t.Errorf("Expected message 'test error', got '%s'", err.Message)
	}

	if err.Severity != SeverityError {
		t.Errorf("Expected severity %s, got %s", SeverityError, err.Severity)
	}

	if err.Context == nil {
		t.Error("Context map is nil")
	}

	if err.StackTrace == "" {
		t.Error("Stack trace is empty")
	}
}

func TestConsensusErrorError(t *testing.T) {
	err := NewConsensusError(ErrCodeValidationFailed, "validation failed")
	errStr := err.Error()

	if errStr == "" {
		t.Error("Error string is empty")
	}

	// Check that error string contains key information
	if !containsString(errStr, string(ErrCodeValidationFailed)) {
		t.Error("Error string should contain error code")
	}

	if !containsString(errStr, "validation failed") {
		t.Error("Error string should contain message")
	}
}

func TestConsensusErrorWithSeverity(t *testing.T) {
	err := NewConsensusError(ErrCodeInvalidBlock, "test").
		WithSeverity(SeverityCritical)

	if err.Severity != SeverityCritical {
		t.Errorf("Expected severity %s, got %s", SeverityCritical, err.Severity)
	}
}

func TestConsensusErrorWithContext(t *testing.T) {
	err := NewConsensusError(ErrCodeInvalidBlock, "test").
		WithContext("blockHeight", 100).
		WithContext("validator", "test-validator")

	if err.Context["blockHeight"] != 100 {
		t.Error("blockHeight context not set correctly")
	}

	if err.Context["validator"] != "test-validator" {
		t.Error("validator context not set correctly")
	}
}

func TestConsensusErrorWithCause(t *testing.T) {
	cause := errors.New("underlying cause")
	err := NewConsensusError(ErrCodeInvalidBlock, "test").
		WithCause(cause)

	if err.Cause != cause {
		t.Error("Cause not set correctly")
	}

	if err.Unwrap() != cause {
		t.Error("Unwrap should return the cause")
	}
}

func TestConsensusErrorIsCritical(t *testing.T) {
	criticalErr := NewConsensusError(ErrCodeInvalidBlock, "test").
		WithSeverity(SeverityCritical)

	if !criticalErr.IsCritical() {
		t.Error("Error should be critical")
	}

	normalErr := NewConsensusError(ErrCodeInvalidBlock, "test")
	if normalErr.IsCritical() {
		t.Error("Error should not be critical")
	}
}

func TestNewValidationError(t *testing.T) {
	err := NewValidationError(ErrCodeInvalidBlock, "invalid block")

	if err == nil {
		t.Fatal("NewValidationError returned nil")
	}

	if err.Code != ErrCodeInvalidBlock {
		t.Errorf("Expected code %s, got %s", ErrCodeInvalidBlock, err.Code)
	}
}

func TestValidationErrorWithValidator(t *testing.T) {
	err := NewValidationError(ErrCodeInvalidBlock, "test").
		WithValidator("test-validator")

	if err.ValidatorName != "test-validator" {
		t.Errorf("Expected validator name 'test-validator', got '%s'", err.ValidatorName)
	}
}

func TestValidationErrorWithBlockHash(t *testing.T) {
	hash := []byte("test-hash")
	err := NewValidationError(ErrCodeInvalidBlock, "test").
		WithBlockHash(hash)

	if string(err.BlockHash) != string(hash) {
		t.Error("Block hash not set correctly")
	}
}

func TestValidationErrorWithRule(t *testing.T) {
	err := NewValidationError(ErrCodeInvalidBlock, "test").
		WithRule("timestamp-rule")

	if err.Rule != "timestamp-rule" {
		t.Errorf("Expected rule 'timestamp-rule', got '%s'", err.Rule)
	}
}

func TestNewWorkerError(t *testing.T) {
	err := NewWorkerError(ErrCodeWorkerFailed, "worker failed")

	if err == nil {
		t.Fatal("NewWorkerError returned nil")
	}

	if err.Retryable {
		t.Error("Worker error should not be retryable by default")
	}
}

func TestWorkerErrorWithWorkerID(t *testing.T) {
	err := NewWorkerError(ErrCodeWorkerFailed, "test").
		WithWorkerID("worker-1")

	if err.WorkerID != "worker-1" {
		t.Errorf("Expected worker ID 'worker-1', got '%s'", err.WorkerID)
	}
}

func TestWorkerErrorWithJobID(t *testing.T) {
	err := NewWorkerError(ErrCodeWorkerFailed, "test").
		WithJobID("job-123")

	if err.JobID != "job-123" {
		t.Errorf("Expected job ID 'job-123', got '%s'", err.JobID)
	}
}

func TestWorkerErrorWithRetryable(t *testing.T) {
	retryAfter := 5 * time.Second
	err := NewWorkerError(ErrCodeWorkerTimeout, "test").
		WithRetryable(true, retryAfter)

	if !err.IsRetryable() {
		t.Error("Worker error should be retryable")
	}

	if err.RetryAfter != retryAfter {
		t.Errorf("Expected retry after %v, got %v", retryAfter, err.RetryAfter)
	}
}

func TestNewStorageError(t *testing.T) {
	err := NewStorageError(ErrCodeStorageFailure, "storage failed")

	if err == nil {
		t.Fatal("NewStorageError returned nil")
	}

	if err.Code != ErrCodeStorageFailure {
		t.Errorf("Expected code %s, got %s", ErrCodeStorageFailure, err.Code)
	}
}

func TestStorageErrorWithKey(t *testing.T) {
	err := NewStorageError(ErrCodeKeyNotFound, "test").
		WithKey("test-key")

	if err.Key != "test-key" {
		t.Errorf("Expected key 'test-key', got '%s'", err.Key)
	}
}

func TestStorageErrorWithOperation(t *testing.T) {
	err := NewStorageError(ErrCodeStorageFailure, "test").
		WithOperation("GET")

	if err.Operation != "GET" {
		t.Errorf("Expected operation 'GET', got '%s'", err.Operation)
	}
}

func TestNewNetworkError(t *testing.T) {
	err := NewNetworkError(ErrCodeNetworkFailure, "network failed")

	if err == nil {
		t.Fatal("NewNetworkError returned nil")
	}

	if !err.Retryable {
		t.Error("Network error should be retryable by default")
	}
}

func TestNetworkErrorWithPeerID(t *testing.T) {
	err := NewNetworkError(ErrCodeNetworkFailure, "test").
		WithPeerID("peer-1")

	if err.PeerID != "peer-1" {
		t.Errorf("Expected peer ID 'peer-1', got '%s'", err.PeerID)
	}
}

func TestNetworkErrorWithAddress(t *testing.T) {
	err := NewNetworkError(ErrCodeNetworkFailure, "test").
		WithAddress("192.168.1.1:8080")

	if err.Address != "192.168.1.1:8080" {
		t.Errorf("Expected address '192.168.1.1:8080', got '%s'", err.Address)
	}
}

func TestNetworkErrorWithRetryable(t *testing.T) {
	err := NewNetworkError(ErrCodeNetworkFailure, "test").
		WithRetryable(false)

	if err.IsRetryable() {
		t.Error("Network error should not be retryable")
	}
}

func TestWrap(t *testing.T) {
	cause := errors.New("underlying error")
	wrapped := Wrap(cause, ErrCodeValidationFailed, "validation failed")

	if wrapped == nil {
		t.Fatal("Wrap returned nil")
	}

	// Test nil wrapping
	nilWrapped := Wrap(nil, ErrCodeValidationFailed, "test")
	if nilWrapped != nil {
		t.Error("Wrapping nil should return nil")
	}
}

func TestWrapValidation(t *testing.T) {
	cause := errors.New("underlying error")
	wrapped := WrapValidation(cause, ErrCodeInvalidBlock, "invalid block")

	if wrapped == nil {
		t.Fatal("WrapValidation returned nil")
	}

	// The function signature returns error, not *ValidationError
	// Check that it has the validation error code
	if !Is(wrapped, ErrCodeInvalidBlock) {
		t.Error("Wrapped validation error should have correct error code")
	}
}

func TestWrapWorker(t *testing.T) {
	cause := errors.New("underlying error")
	wrapped := WrapWorker(cause, ErrCodeWorkerFailed, "worker failed")

	if wrapped == nil {
		t.Fatal("WrapWorker returned nil")
	}

	// The function signature returns error, not *WorkerError
	// Check that it has the worker error code
	if !Is(wrapped, ErrCodeWorkerFailed) {
		t.Error("Wrapped worker error should have correct error code")
	}
}

func TestIs(t *testing.T) {
	err := NewConsensusError(ErrCodeInvalidBlock, "test")

	if !Is(err, ErrCodeInvalidBlock) {
		t.Error("Is should return true for matching error code")
	}

	if Is(err, ErrCodeWorkerFailed) {
		t.Error("Is should return false for non-matching error code")
	}

	if Is(nil, ErrCodeInvalidBlock) {
		t.Error("Is should return false for nil error")
	}

	// Test with different error types
	valErr := NewValidationError(ErrCodeValidationFailed, "test")
	if !Is(valErr, ErrCodeValidationFailed) {
		t.Error("Is should work with ValidationError")
	}

	workerErr := NewWorkerError(ErrCodeWorkerTimeout, "test")
	if !Is(workerErr, ErrCodeWorkerTimeout) {
		t.Error("Is should work with WorkerError")
	}
}

func TestGetCode(t *testing.T) {
	err := NewConsensusError(ErrCodeInvalidBlock, "test")
	code := GetCode(err)

	if code != ErrCodeInvalidBlock {
		t.Errorf("Expected code %s, got %s", ErrCodeInvalidBlock, code)
	}

	if GetCode(nil) != "" {
		t.Error("GetCode should return empty string for nil error")
	}

	// Test with standard error
	stdErr := errors.New("standard error")
	if GetCode(stdErr) != "" {
		t.Error("GetCode should return empty string for standard error")
	}
}

func TestIsRetryableFunction(t *testing.T) {
	retryableErr := NewWorkerError(ErrCodeWorkerTimeout, "test").
		WithRetryable(true, 1*time.Second)

	if !IsRetryable(retryableErr) {
		t.Error("IsRetryable should return true for retryable worker error")
	}

	networkErr := NewNetworkError(ErrCodeNetworkFailure, "test")
	if !IsRetryable(networkErr) {
		t.Error("IsRetryable should return true for network error")
	}

	nonRetryableErr := NewConsensusError(ErrCodeInvalidBlock, "test")
	if IsRetryable(nonRetryableErr) {
		t.Error("IsRetryable should return false for non-retryable error")
	}

	if IsRetryable(nil) {
		t.Error("IsRetryable should return false for nil error")
	}
}

func TestIsCriticalFunction(t *testing.T) {
	criticalErr := NewConsensusError(ErrCodeInvalidBlock, "test").
		WithSeverity(SeverityCritical)

	if !IsCritical(criticalErr) {
		t.Error("IsCritical should return true for critical error")
	}

	normalErr := NewConsensusError(ErrCodeInvalidBlock, "test")
	if IsCritical(normalErr) {
		t.Error("IsCritical should return false for normal error")
	}

	if IsCritical(nil) {
		t.Error("IsCritical should return false for nil error")
	}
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
		if code == "" {
			t.Error("Error code should not be empty")
		}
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
		if severity == "" {
			t.Error("Severity should not be empty")
		}
	}
}

func TestFluentAPI(t *testing.T) {
	// Test chaining of methods
	err := NewConsensusError(ErrCodeInvalidBlock, "test").
		WithSeverity(SeverityCritical).
		WithContext("height", 100).
		WithContext("hash", "abc123").
		WithCause(errors.New("underlying"))

	if err.Severity != SeverityCritical {
		t.Error("Fluent API didn't set severity")
	}

	if len(err.Context) != 2 {
		t.Error("Fluent API didn't set all context")
	}

	if err.Cause == nil {
		t.Error("Fluent API didn't set cause")
	}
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
