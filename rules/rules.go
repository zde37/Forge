package rules

import (
	"context"
	"fmt"

	"github.com/zde37/forge/interfaces"
)

// BaseRule provides a basic implementation of ConsensusRule
type BaseRule struct {
	name        string
	description string
	priority    int
	enabled     bool
	validator   func(ctx context.Context, block interfaces.Block) interfaces.RuleResult
}

// NewBaseRule creates a new base rule
func NewBaseRule(name, description string, priority int, validator func(ctx context.Context, block interfaces.Block) interfaces.RuleResult) *BaseRule {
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
func (r *BaseRule) Validate(ctx context.Context, block interfaces.Block) interfaces.RuleResult {
	if !r.enabled {
		return interfaces.RuleResult{
			Passed:   true,
			RuleName: r.name,
			Metadata: map[string]any{"skipped": true, "reason": "rule disabled"},
		}
	}

	if r.validator == nil {
		return interfaces.RuleResult{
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
func NewRuleViolation(ruleName, message, code string, severity interfaces.ViolationSeverity) *interfaces.RuleViolation {
	return &interfaces.RuleViolation{
		RuleName: ruleName,
		Severity: severity,
		Message:  message,
		Code:     code,
		Details:  make(map[string]any),
	}
}

// WithDetail adds a detail to the violation
func WithDetail(v *interfaces.RuleViolation, key string, value any) *interfaces.RuleViolation {
	v.Details[key] = value
	return v
}

// WithRemedy adds a remedy suggestion
func WithRemedy(v *interfaces.RuleViolation, remedy string) *interfaces.RuleViolation {
	v.Remedy = remedy
	return v
}

// ViolationError returns the violation as an error string
func ViolationError(v *interfaces.RuleViolation) string {
	return fmt.Sprintf("[%s] %s: %s (code: %s)", v.Severity, v.RuleName, v.Message, v.Code)
}

// ViolationToResponse converts a violation to a violation response
func ViolationToResponse(v *interfaces.RuleViolation) interfaces.ViolationResponse {
	response := interfaces.ViolationResponse{
		Message:  v.Message,
		Metadata: make(map[string]any),
	}

	switch v.Severity {
	case interfaces.ViolationSeverityCritical:
		response.Action = interfaces.ActionReject
		response.RejectBlock = true
		response.PenalizeProposer = true

	case interfaces.ViolationSeverityError:
		response.Action = interfaces.ActionReject
		response.RejectBlock = true
		response.PenalizeProposer = false

	case interfaces.ViolationSeverityWarning:
		response.Action = interfaces.ActionWarn
		response.RejectBlock = false
		response.PenalizeProposer = false

	case interfaces.ViolationSeverityInfo:
		response.Action = interfaces.ActionIgnore
		response.RejectBlock = false
		response.PenalizeProposer = false
	}

	return response
}

// NewPassedResult creates a result for a passed rule validation
func NewPassedResult(ruleName string) interfaces.RuleResult {
	return interfaces.RuleResult{
		Passed:   true,
		RuleName: ruleName,
		Metadata: make(map[string]any),
	}
}

// NewFailedResult creates a result for a failed rule validation
func NewFailedResult(ruleName string, violation *interfaces.RuleViolation) interfaces.RuleResult {
	return interfaces.RuleResult{
		Passed:    false,
		RuleName:  ruleName,
		Violation: violation,
		Metadata:  make(map[string]any),
	}
}

// WithMetadata adds metadata to a rule result
func WithMetadata(r interfaces.RuleResult, key string, value any) interfaces.RuleResult {
	if r.Metadata == nil {
		r.Metadata = make(map[string]any)
	}
	r.Metadata[key] = value
	return r
}
