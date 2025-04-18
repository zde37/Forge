package rules

import (
	"context"
	"fmt"

	"github.com/zde37/forge/interfaces"
)

// ConsensusRule defines a rule that blocks must follow for a specific consensus mechanism
type ConsensusRule interface {
	// GetName returns the rule's unique identifier
	GetName() string

	// GetDescription returns a human-readable description of the rule
	GetDescription() string

	// GetPriority returns the execution priority (higher = executed first)
	GetPriority() int

	// Validate checks if a block satisfies this rule
	Validate(ctx context.Context, block interfaces.Block) RuleResult

	// IsEnabled returns whether this rule is currently active
	IsEnabled() bool

	// Enable activates this rule
	Enable()

	// Disable deactivates this rule
	Disable()
}

// RuleResult represents the outcome of a rule validation
type RuleResult struct {
	// Passed indicates if the rule validation passed
	Passed bool

	// RuleName is the name of the rule that was validated
	RuleName string

	// Violation contains details if the rule was violated
	Violation *RuleViolation

	// Metadata contains additional context about the validation
	Metadata map[string]any
}

// RuleViolation represents a violation of a consensus rule
type RuleViolation struct {
	// RuleName is the name of the violated rule
	RuleName string

	// Severity indicates how severe the violation is
	Severity ViolationSeverity

	// Message is a human-readable description of the violation
	Message string

	// Code is a machine-readable violation code
	Code string

	// Details contains additional violation context
	Details map[string]any

	// Remedy suggests how to fix the violation (if applicable)
	Remedy string
}

// ViolationSeverity indicates the severity of a rule violation
type ViolationSeverity string

const (
	// SeverityCritical means the block is completely invalid
	SeverityCritical ViolationSeverity = "critical"

	// SeverityError means the block has serious issues
	SeverityError ViolationSeverity = "error"

	// SeverityWarning means the block has minor issues
	SeverityWarning ViolationSeverity = "warning"

	// SeverityInfo is informational only
	SeverityInfo ViolationSeverity = "info"
)

// ViolationResponse defines how to respond to a rule violation
type ViolationResponse struct {
	// Action specifies what action to take
	Action ViolationAction

	// RejectBlock indicates if the block should be rejected
	RejectBlock bool

	// PenalizeProposer indicates if the block proposer should be penalized
	PenalizeProposer bool

	// Message is a response message
	Message string

	// Metadata contains additional response context
	Metadata map[string]any
}

// ViolationAction defines actions to take on rule violations
type ViolationAction string

const (
	// ActionReject rejects the block entirely
	ActionReject ViolationAction = "reject"

	// ActionWarn logs a warning but accepts the block
	ActionWarn ViolationAction = "warn"

	// ActionIgnore ignores the violation
	ActionIgnore ViolationAction = "ignore"

	// ActionRetry allows retrying with different parameters
	ActionRetry ViolationAction = "retry"

	// ActionPenalize penalizes the block proposer
	ActionPenalize ViolationAction = "penalize"
)

// BaseRule provides a basic implementation of ConsensusRule
type BaseRule struct {
	name        string
	description string
	priority    int
	enabled     bool
	validator   func(ctx context.Context, block interfaces.Block) RuleResult
}

// NewBaseRule creates a new base rule
func NewBaseRule(name, description string, priority int, validator func(ctx context.Context, block interfaces.Block) RuleResult) *BaseRule {
	return &BaseRule{
		name:        name,
		description: description,
		priority:    priority,
		enabled:     true,
		validator:   validator,
	}
}

// GetName returns the rule's unique identifier
func (r *BaseRule) GetName() string {
	return r.name
}

// GetDescription returns a human-readable description of the rule
func (r *BaseRule) GetDescription() string {
	return r.description
}

// GetPriority returns the execution priority
func (r *BaseRule) GetPriority() int {
	return r.priority
}

// Validate checks if a block satisfies this rule
func (r *BaseRule) Validate(ctx context.Context, block interfaces.Block) RuleResult {
	if !r.enabled {
		return RuleResult{
			Passed:   true,
			RuleName: r.name,
			Metadata: map[string]any{"skipped": true, "reason": "rule disabled"},
		}
	}

	if r.validator == nil {
		return RuleResult{
			Passed:   true,
			RuleName: r.name,
			Metadata: map[string]any{"warning": "no validator function defined"},
		}
	}

	return r.validator(ctx, block)
}

// IsEnabled returns whether this rule is currently active
func (r *BaseRule) IsEnabled() bool {
	return r.enabled
}

// Enable activates this rule
func (r *BaseRule) Enable() {
	r.enabled = true
}

// Disable deactivates this rule
func (r *BaseRule) Disable() {
	r.enabled = false
}

// NewRuleViolation creates a new rule violation
func NewRuleViolation(ruleName, message, code string, severity ViolationSeverity) *RuleViolation {
	return &RuleViolation{
		RuleName: ruleName,
		Severity: severity,
		Message:  message,
		Code:     code,
		Details:  make(map[string]any),
	}
}

// WithDetail adds a detail to the violation
func (v *RuleViolation) WithDetail(key string, value any) *RuleViolation {
	v.Details[key] = value
	return v
}

// WithRemedy adds a remedy suggestion
func (v *RuleViolation) WithRemedy(remedy string) *RuleViolation {
	v.Remedy = remedy
	return v
}

// Error returns the violation as an error
func (v *RuleViolation) Error() string {
	return fmt.Sprintf("[%s] %s: %s (code: %s)", v.Severity, v.RuleName, v.Message, v.Code)
}

// ToResponse converts a violation to a violation response
func (v *RuleViolation) ToResponse() ViolationResponse {
	response := ViolationResponse{
		Message:  v.Message,
		Metadata: make(map[string]any),
	}

	switch v.Severity {
	case SeverityCritical:
		response.Action = ActionReject
		response.RejectBlock = true
		response.PenalizeProposer = true

	case SeverityError:
		response.Action = ActionReject
		response.RejectBlock = true
		response.PenalizeProposer = false

	case SeverityWarning:
		response.Action = ActionWarn
		response.RejectBlock = false
		response.PenalizeProposer = false

	case SeverityInfo:
		response.Action = ActionIgnore
		response.RejectBlock = false
		response.PenalizeProposer = false
	}

	return response
}

// NewPassedResult creates a result for a passed rule validation
func NewPassedResult(ruleName string) RuleResult {
	return RuleResult{
		Passed:   true,
		RuleName: ruleName,
		Metadata: make(map[string]any),
	}
}

// NewFailedResult creates a result for a failed rule validation
func NewFailedResult(ruleName string, violation *RuleViolation) RuleResult {
	return RuleResult{
		Passed:    false,
		RuleName:  ruleName,
		Violation: violation,
		Metadata:  make(map[string]any),
	}
}

// WithMetadata adds metadata to a rule result
func (r RuleResult) WithMetadata(key string, value any) RuleResult {
	if r.Metadata == nil {
		r.Metadata = make(map[string]any)
	}
	r.Metadata[key] = value
	return r
}
