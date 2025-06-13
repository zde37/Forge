package interfaces

import "context"

// ConsensusRule defines a rule that blocks must follow for a specific consensus mechanism
type ConsensusRule interface {
	// GetName returns the rule's unique identifier
	GetName() string

	// GetDescription returns a human-readable description of the rule
	GetDescription() string

	// GetPriority returns the execution priority (higher = executed first)
	GetPriority() int

	// Validate checks if a block satisfies this rule
	Validate(ctx context.Context, block Block) RuleResult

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
	// ViolationSeverityCritical means the block is completely invalid
	ViolationSeverityCritical ViolationSeverity = "critical"

	// ViolationSeverityError means the block has serious issues
	ViolationSeverityError ViolationSeverity = "error"

	// ViolationSeverityWarning means the block has minor issues
	ViolationSeverityWarning ViolationSeverity = "warning"

	// ViolationSeverityInfo is informational only
	ViolationSeverityInfo ViolationSeverity = "info"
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
