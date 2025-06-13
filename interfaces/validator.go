package interfaces

import (
	"context"
)

// Validator defines the interface for validation logic in the consensus mechanism.
// Validators can be chained and composed to create complex validation rules.
type Validator interface {
	// Validate performs validation on a block
	Validate(ctx context.Context, block Block) ValidationResult

	// ValidateChain validates a sequence of blocks
	ValidateChain(ctx context.Context, blocks []Block) ValidationResult

	// GetName returns the name of this validator
	GetName() string

	// GetPriority returns the execution priority (lower executes first)
	GetPriority() int

	// IsEnabled checks if this validator is currently enabled
	IsEnabled() bool

	// SetEnabled enables or disables this validator
	SetEnabled(enabled bool)

	// GetValidationRules returns the list of rules this validator enforces
	GetValidationRules() []ValidationRule

	// GetMetrics returns validation metrics
	GetMetrics() ValidatorMetrics
}

// ValidationResult represents the outcome of a validation
type ValidationResult struct {
	// Valid indicates if validation passed
	Valid bool `json:"valid"`

	// Errors contains any validation errors
	Errors []ValidationError `json:"errors,omitempty"`

	// Warnings contains non-critical validation warnings
	Warnings []ValidationWarning `json:"warnings,omitempty"`

	// Score represents a validation score (0-100, where 100 is perfect)
	Score float64 `json:"score"`

	// Details contains additional validation details
	Details map[string]any `json:"details,omitempty"`

	// ValidatorName identifies which validator produced this result
	ValidatorName string `json:"validator_name"`

	// Duration is how long validation took
	Duration int64 `json:"duration_ns"`
}

// ValidationError represents a validation failure
type ValidationError struct {
	// Code is a machine-readable error code
	Code string `json:"code"`

	// Message is a human-readable error message
	Message string `json:"message"`

	// Field identifies which field failed validation
	Field string `json:"field,omitempty"`

	// Severity indicates how critical this error is
	Severity ErrorSeverity `json:"severity"`

	// Context provides additional error context
	Context map[string]any `json:"context,omitempty"`
}

// ValidationWarning represents a non-critical validation issue
type ValidationWarning struct {
	// Code is a machine-readable warning code
	Code string `json:"code"`

	// Message is a human-readable warning message
	Message string `json:"message"`

	// Field identifies which field triggered the warning
	Field string `json:"field,omitempty"`

	// Recommendation suggests how to address the warning
	Recommendation string `json:"recommendation,omitempty"`
}

// ErrorSeverity indicates how critical a validation error is
type ErrorSeverity string

const (
	// SeverityCritical indicates a critical error that must be fixed
	SeverityCritical ErrorSeverity = "critical"

	// SeverityHigh indicates a high-priority error
	SeverityHigh ErrorSeverity = "high"

	// SeverityMedium indicates a medium-priority error
	SeverityMedium ErrorSeverity = "medium"

	// SeverityLow indicates a low-priority error
	SeverityLow ErrorSeverity = "low"
)

// ValidationRule represents a single validation rule
type ValidationRule struct {
	// ID uniquely identifies this rule
	ID string `json:"id"`

	// Name is the human-readable rule name
	Name string `json:"name"`

	// Description explains what this rule validates
	Description string `json:"description"`

	// Category groups related rules together
	Category string `json:"category"`

	// Enabled indicates if this rule is active
	Enabled bool `json:"enabled"`

	// Config contains rule-specific configuration
	Config map[string]any `json:"config,omitempty"`
}

// ValidatorMetrics contains metrics for a validator
type ValidatorMetrics struct {
	// TotalValidations is the total number of validations performed
	TotalValidations uint64 `json:"total_validations"`

	// PassedValidations is the number of successful validations
	PassedValidations uint64 `json:"passed_validations"`

	// FailedValidations is the number of failed validations
	FailedValidations uint64 `json:"failed_validations"`

	// AverageValidationTime is the average validation duration in nanoseconds
	AverageValidationTime int64 `json:"average_validation_time_ns"`

	// LastValidationTime is when the last validation occurred
	LastValidationTime int64 `json:"last_validation_time"`

	// RuleMetrics contains per-rule metrics
	RuleMetrics map[string]*RuleMetric `json:"rule_metrics,omitempty"`
}

// RuleMetric contains metrics for a specific validation rule
type RuleMetric struct {
	// Executions is how many times this rule was executed
	Executions uint64 `json:"executions"`

	// Failures is how many times this rule failed
	Failures uint64 `json:"failures"`

	// AverageTime is the average execution time in nanoseconds
	AverageTime int64 `json:"average_time_ns"`
}

// ValidationPipeline defines a pipeline of validators
type ValidationPipeline interface {
	// AddValidator adds a validator to the pipeline
	AddValidator(validator Validator) error

	// RemoveValidator removes a validator from the pipeline
	RemoveValidator(name string) error

	// GetValidators returns all validators in execution order
	GetValidators() []Validator

	// Execute runs the validation pipeline on a block
	Execute(ctx context.Context, block Block) ValidationResult

	// ExecuteParallel runs validators in parallel where possible
	ExecuteParallel(ctx context.Context, block Block) ValidationResult

	// SetStopOnFirstError configures whether to stop on first validation error
	SetStopOnFirstError(stop bool)

	// GetMetrics returns pipeline-wide metrics
	GetMetrics() ValidatorMetrics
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
