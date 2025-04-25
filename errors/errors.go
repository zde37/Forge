package errors

import (
	"fmt"
	"runtime"
	"time"
)

// ErrorCode represents a specific error code
type ErrorCode string

const (
	// Consensus error codes
	ErrCodeConsensusFailure     ErrorCode = "CONSENSUS_FAILURE"
	ErrCodeInvalidConfiguration ErrorCode = "INVALID_CONFIGURATION"
	ErrCodeNotInitialized       ErrorCode = "NOT_INITIALIZED"
	ErrCodeAlreadyRunning       ErrorCode = "ALREADY_RUNNING"
	ErrCodeNotRunning           ErrorCode = "NOT_RUNNING"

	// Validation error codes
	ErrCodeValidationFailed   ErrorCode = "VALIDATION_FAILED"
	ErrCodeInvalidBlock       ErrorCode = "INVALID_BLOCK"
	ErrCodeInvalidTransaction ErrorCode = "INVALID_TRANSACTION"
	ErrCodeInvalidSignature   ErrorCode = "INVALID_SIGNATURE"
	ErrCodeInvalidTimestamp   ErrorCode = "INVALID_TIMESTAMP"
	ErrCodeInvalidDifficulty  ErrorCode = "INVALID_DIFFICULTY"

	// Worker error codes
	ErrCodeWorkerFailed       ErrorCode = "WORKER_FAILED"
	ErrCodeWorkerTimeout      ErrorCode = "WORKER_TIMEOUT"
	ErrCodeWorkerOverload     ErrorCode = "WORKER_OVERLOAD"
	ErrCodeNoWorkersAvailable ErrorCode = "NO_WORKERS_AVAILABLE"

	// Storage error codes
	ErrCodeStorageFailure ErrorCode = "STORAGE_FAILURE"
	ErrCodeKeyNotFound    ErrorCode = "KEY_NOT_FOUND"
	ErrCodeStateCorrupted ErrorCode = "STATE_CORRUPTED"

	// Network error codes
	ErrCodeNetworkFailure ErrorCode = "NETWORK_FAILURE"
	ErrCodePeerTimeout    ErrorCode = "PEER_TIMEOUT"
	ErrCodeConnectionLost ErrorCode = "CONNECTION_LOST"
)

// Severity indicates the severity of an error
type Severity string

const (
	SeverityCritical Severity = "critical"
	SeverityError    Severity = "error"
	SeverityWarning  Severity = "warning"
	SeverityInfo     Severity = "info"
)

// ConsensusError is the base error type for all consensus errors
type ConsensusError struct {
	Code       ErrorCode
	Message    string
	Severity   Severity
	Timestamp  time.Time
	Context    map[string]any
	Cause      error
	StackTrace string
}

// NewConsensusError creates a new consensus error
func NewConsensusError(code ErrorCode, message string) *ConsensusError {
	return &ConsensusError{
		Code:       code,
		Message:    message,
		Severity:   SeverityError,
		Timestamp:  time.Now(),
		Context:    make(map[string]any),
		StackTrace: captureStackTrace(),
	}
}

// Error implements the error interface
func (e *ConsensusError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("[%s] %s: %s (caused by: %v)", e.Code, e.Message, e.Severity, e.Cause)
	}
	return fmt.Sprintf("[%s] %s: %s", e.Code, e.Message, e.Severity)
}

// WithSeverity sets the error severity
func (e *ConsensusError) WithSeverity(severity Severity) *ConsensusError {
	e.Severity = severity
	return e
}

// WithContext adds context to the error
func (e *ConsensusError) WithContext(key string, value any) *ConsensusError {
	e.Context[key] = value
	return e
}

// WithCause sets the underlying cause
func (e *ConsensusError) WithCause(cause error) *ConsensusError {
	e.Cause = cause
	return e
}

// Unwrap returns the underlying cause
func (e *ConsensusError) Unwrap() error {
	return e.Cause
}

// IsCritical returns true if the error is critical
func (e *ConsensusError) IsCritical() bool {
	return e.Severity == SeverityCritical
}

// ValidationError represents validation-related errors
type ValidationError struct {
	*ConsensusError
	ValidatorName string
	BlockHash     []byte
	Rule          string
}

// NewValidationError creates a new validation error
func NewValidationError(code ErrorCode, message string) *ValidationError {
	return &ValidationError{
		ConsensusError: NewConsensusError(code, message),
	}
}

// WithValidator sets the validator name
func (e *ValidationError) WithValidator(name string) *ValidationError {
	e.ValidatorName = name
	return e
}

// WithBlockHash sets the block hash
func (e *ValidationError) WithBlockHash(hash []byte) *ValidationError {
	e.BlockHash = hash
	return e
}

// WithRule sets the validation rule
func (e *ValidationError) WithRule(rule string) *ValidationError {
	e.Rule = rule
	return e
}

// WorkerError represents worker-related errors
type WorkerError struct {
	*ConsensusError
	WorkerID   string
	JobID      string
	Retryable  bool
	RetryAfter time.Duration
}

// NewWorkerError creates a new worker error
func NewWorkerError(code ErrorCode, message string) *WorkerError {
	return &WorkerError{
		ConsensusError: NewConsensusError(code, message),
		Retryable:      false,
	}
}

// WithWorkerID sets the worker ID
func (e *WorkerError) WithWorkerID(id string) *WorkerError {
	e.WorkerID = id
	return e
}

// WithJobID sets the job ID
func (e *WorkerError) WithJobID(id string) *WorkerError {
	e.JobID = id
	return e
}

// WithRetryable marks the error as retryable
func (e *WorkerError) WithRetryable(retryable bool, retryAfter time.Duration) *WorkerError {
	e.Retryable = retryable
	e.RetryAfter = retryAfter
	return e
}

// IsRetryable returns true if the operation can be retried
func (e *WorkerError) IsRetryable() bool {
	return e.Retryable
}

// StorageError represents storage-related errors
type StorageError struct {
	*ConsensusError
	Key       string
	Operation string
}

// NewStorageError creates a new storage error
func NewStorageError(code ErrorCode, message string) *StorageError {
	return &StorageError{
		ConsensusError: NewConsensusError(code, message),
	}
}

// WithKey sets the storage key
func (e *StorageError) WithKey(key string) *StorageError {
	e.Key = key
	return e
}

// WithOperation sets the operation that failed
func (e *StorageError) WithOperation(op string) *StorageError {
	e.Operation = op
	return e
}

// NetworkError represents network-related errors
type NetworkError struct {
	*ConsensusError
	PeerID    string
	Address   string
	Retryable bool
}

// NewNetworkError creates a new network error
func NewNetworkError(code ErrorCode, message string) *NetworkError {
	return &NetworkError{
		ConsensusError: NewConsensusError(code, message),
		Retryable:      true,
	}
}

// WithPeerID sets the peer ID
func (e *NetworkError) WithPeerID(id string) *NetworkError {
	e.PeerID = id
	return e
}

// WithAddress sets the network address
func (e *NetworkError) WithAddress(addr string) *NetworkError {
	e.Address = addr
	return e
}

// WithRetryable marks the error as retryable
func (e *NetworkError) WithRetryable(retryable bool) *NetworkError {
	e.Retryable = retryable
	return e
}

// IsRetryable returns true if the operation can be retried
func (e *NetworkError) IsRetryable() bool {
	return e.Retryable
}

// Wrap wraps an error with additional context
func Wrap(err error, code ErrorCode, message string) error {
	if err == nil {
		return nil
	}

	return NewConsensusError(code, message).WithCause(err)
}

// WrapValidation wraps an error as a validation error
func WrapValidation(err error, code ErrorCode, message string) error {
	if err == nil {
		return nil
	}

	return NewValidationError(code, message).WithCause(err)
}

// WrapWorker wraps an error as a worker error
func WrapWorker(err error, code ErrorCode, message string) error {
	if err == nil {
		return nil
	}

	return NewWorkerError(code, message).WithCause(err)
}

// Is checks if an error matches a specific error code
func Is(err error, code ErrorCode) bool {
	if err == nil {
		return false
	}

	if ce, ok := err.(*ConsensusError); ok {
		return ce.Code == code
	}

	if ve, ok := err.(*ValidationError); ok {
		return ve.Code == code
	}

	if we, ok := err.(*WorkerError); ok {
		return we.Code == code
	}

	return false
}

// GetCode extracts the error code from an error
func GetCode(err error) ErrorCode {
	if err == nil {
		return ""
	}

	if ce, ok := err.(*ConsensusError); ok {
		return ce.Code
	}

	if ve, ok := err.(*ValidationError); ok {
		return ve.Code
	}

	if we, ok := err.(*WorkerError); ok {
		return we.Code
	}

	return ""
}

// captureStackTrace captures the current stack trace
func captureStackTrace() string {
	buf := make([]byte, 4096)
	n := runtime.Stack(buf, false)
	return string(buf[:n])
}

// IsRetryable checks if an error is retryable
func IsRetryable(err error) bool {
	if err == nil {
		return false
	}

	if we, ok := err.(*WorkerError); ok {
		return we.IsRetryable()
	}

	if ne, ok := err.(*NetworkError); ok {
		return ne.IsRetryable()
	}

	return false
}

// IsCritical checks if an error is critical
func IsCritical(err error) bool {
	if err == nil {
		return false
	}

	if ce, ok := err.(*ConsensusError); ok {
		return ce.IsCritical()
	}

	if ve, ok := err.(*ValidationError); ok {
		return ve.IsCritical()
	}

	if we, ok := err.(*WorkerError); ok {
		return we.IsCritical()
	}

	return false
}
