package rules

import (
	"context"
	"fmt"
	"sort"
	"sync"

	"github.com/zde37/forge/interfaces"
	"maps"
)

// RuleRegistry manages consensus rules with registration and execution
type RuleRegistry struct {
	mu               sync.RWMutex
	rules            map[string]interfaces.ConsensusRule
	orderedRules     []interfaces.ConsensusRule
	stopOnFirstFail  bool
	enabledByDefault bool
	metrics          *RegistryMetrics
}

// RegistryMetrics tracks rule execution statistics
type RegistryMetrics struct {
	mu                  sync.RWMutex
	totalValidations    uint64
	passedValidations   uint64
	failedValidations   uint64
	ruleExecutionCounts map[string]uint64
	ruleFailureCounts   map[string]uint64
}

// RegistryResult contains the results of validating against all rules
type RegistryResult struct {
	// Passed indicates if all rules passed
	Passed bool

	// RuleResults contains individual rule results
	RuleResults []interfaces.RuleResult

	// Violations contains all violations that occurred
	Violations []*interfaces.RuleViolation

	// Responses contains recommended responses for violations
	Responses []interfaces.ViolationResponse

	// ExecutedRuleCount is the number of rules that were executed
	ExecutedRuleCount int

	// SkippedRuleCount is the number of rules that were skipped
	SkippedRuleCount int
}

// NewRuleRegistry creates a new rule registry
func NewRuleRegistry() *RuleRegistry {
	return &RuleRegistry{
		rules:            make(map[string]interfaces.ConsensusRule),
		orderedRules:     []interfaces.ConsensusRule{},
		stopOnFirstFail:  true,
		enabledByDefault: true,
		metrics:          NewRegistryMetrics(),
	}
}

// Register adds a rule to the registry
func (r *RuleRegistry) Register(rule interfaces.ConsensusRule) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if rule == nil {
		return fmt.Errorf("rule cannot be nil")
	}

	name := rule.GetName()
	if name == "" {
		return fmt.Errorf("rule name cannot be empty")
	}

	// Check for duplicate
	if _, exists := r.rules[name]; exists {
		return fmt.Errorf("rule '%s' is already registered", name)
	}

	r.rules[name] = rule
	r.orderedRules = append(r.orderedRules, rule)

	// Re-sort rules by priority
	r.sortRules()

	// Initialize metrics
	r.metrics.mu.Lock()
	r.metrics.ruleExecutionCounts[name] = 0
	r.metrics.ruleFailureCounts[name] = 0
	r.metrics.mu.Unlock()

	return nil
}

// Unregister removes a rule from the registry
func (r *RuleRegistry) Unregister(name string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.rules[name]; !exists {
		return fmt.Errorf("rule '%s' not found", name)
	}

	delete(r.rules, name)

	// Remove from ordered list
	newOrdered := make([]interfaces.ConsensusRule, 0, len(r.orderedRules)-1)
	for _, rule := range r.orderedRules {
		if rule.GetName() != name {
			newOrdered = append(newOrdered, rule)
		}
	}
	r.orderedRules = newOrdered

	// Remove metrics
	r.metrics.mu.Lock()
	delete(r.metrics.ruleExecutionCounts, name)
	delete(r.metrics.ruleFailureCounts, name)
	r.metrics.mu.Unlock()

	return nil
}

// GetRule retrieves a rule by name
func (r *RuleRegistry) GetRule(name string) (interfaces.ConsensusRule, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	rule, exists := r.rules[name]
	return rule, exists
}

// GetAllRules returns all registered rules
func (r *RuleRegistry) GetAllRules() []interfaces.ConsensusRule {
	r.mu.RLock()
	defer r.mu.RUnlock()

	// Return a copy
	rules := make([]interfaces.ConsensusRule, len(r.orderedRules))
	copy(rules, r.orderedRules)
	return rules
}

// GetEnabledRules returns all enabled rules
func (r *RuleRegistry) GetEnabledRules() []interfaces.ConsensusRule {
	r.mu.RLock()
	defer r.mu.RUnlock()

	enabled := make([]interfaces.ConsensusRule, 0, len(r.orderedRules))
	for _, rule := range r.orderedRules {
		if rule.IsEnabled() {
			enabled = append(enabled, rule)
		}
	}
	return enabled
}

// EnableRule enables a specific rule
func (r *RuleRegistry) EnableRule(name string) error {
	r.mu.RLock()
	defer r.mu.RUnlock()

	rule, exists := r.rules[name]
	if !exists {
		return fmt.Errorf("rule '%s' not found", name)
	}

	rule.Enable()
	return nil
}

// DisableRule disables a specific rule
func (r *RuleRegistry) DisableRule(name string) error {
	r.mu.RLock()
	defer r.mu.RUnlock()

	rule, exists := r.rules[name]
	if !exists {
		return fmt.Errorf("rule '%s' not found", name)
	}

	rule.Disable()
	return nil
}

// EnableAll enables all rules
func (r *RuleRegistry) EnableAll() {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, rule := range r.orderedRules {
		rule.Enable()
	}
}

// DisableAll disables all rules
func (r *RuleRegistry) DisableAll() {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, rule := range r.orderedRules {
		rule.Disable()
	}
}

// Validate validates a block against all registered rules
func (r *RuleRegistry) Validate(ctx context.Context, block interfaces.Block) RegistryResult {
	r.mu.RLock()
	rules := make([]interfaces.ConsensusRule, len(r.orderedRules))
	copy(rules, r.orderedRules)
	stopOnFirstFail := r.stopOnFirstFail
	r.mu.RUnlock()

	result := RegistryResult{
		Passed:      true,
		RuleResults: []interfaces.RuleResult{},
		Violations:  []*interfaces.RuleViolation{},
		Responses:   []interfaces.ViolationResponse{},
	}

	for _, rule := range rules {
		// Skip disabled rules
		if !rule.IsEnabled() {
			result.SkippedRuleCount++
			continue
		}

		// Check context cancellation
		select {
		case <-ctx.Done():
			return result
		default:
		}

		// Execute rule
		ruleResult := rule.Validate(ctx, block)
		result.RuleResults = append(result.RuleResults, ruleResult)
		result.ExecutedRuleCount++

		// Update metrics
		r.updateMetrics(rule.GetName(), ruleResult.Passed)

		// Handle failures
		if !ruleResult.Passed {
			result.Passed = false

			if ruleResult.Violation != nil {
				result.Violations = append(result.Violations, ruleResult.Violation)
				result.Responses = append(result.Responses, ViolationToResponse(ruleResult.Violation))
			}

			if stopOnFirstFail {
				break
			}
		}
	}

	// Update overall metrics
	r.metrics.mu.Lock()
	r.metrics.totalValidations++
	if result.Passed {
		r.metrics.passedValidations++
	} else {
		r.metrics.failedValidations++
	}
	r.metrics.mu.Unlock()

	return result
}

// SetStopOnFirstFail sets whether to stop validation on first failure
func (r *RuleRegistry) SetStopOnFirstFail(stop bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.stopOnFirstFail = stop
}

// GetStopOnFirstFail returns whether validation stops on first failure
func (r *RuleRegistry) GetStopOnFirstFail() bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.stopOnFirstFail
}

// GetMetrics returns registry metrics
func (r *RuleRegistry) GetMetrics() *RegistryMetrics {
	r.metrics.mu.RLock()
	defer r.metrics.mu.RUnlock()

	// Return a copy
	return &RegistryMetrics{
		totalValidations:    r.metrics.totalValidations,
		passedValidations:   r.metrics.passedValidations,
		failedValidations:   r.metrics.failedValidations,
		ruleExecutionCounts: copyUint64Map(r.metrics.ruleExecutionCounts),
		ruleFailureCounts:   copyUint64Map(r.metrics.ruleFailureCounts),
	}
}

// GetRuleExecutionCount returns the execution count for a specific rule
func (r *RuleRegistry) GetRuleExecutionCount(name string) uint64 {
	r.metrics.mu.RLock()
	defer r.metrics.mu.RUnlock()

	return r.metrics.ruleExecutionCounts[name]
}

// GetRuleFailureCount returns the failure count for a specific rule
func (r *RuleRegistry) GetRuleFailureCount(name string) uint64 {
	r.metrics.mu.RLock()
	defer r.metrics.mu.RUnlock()

	return r.metrics.ruleFailureCounts[name]
}

// Clear removes all rules from the registry
func (r *RuleRegistry) Clear() {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.rules = make(map[string]interfaces.ConsensusRule)
	r.orderedRules = []interfaces.ConsensusRule{}
}

// Count returns the number of registered rules
func (r *RuleRegistry) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return len(r.rules)
}

// sortRules sorts rules by priority (highest first)
func (r *RuleRegistry) sortRules() {
	sort.Slice(r.orderedRules, func(i, j int) bool {
		return r.orderedRules[i].GetPriority() > r.orderedRules[j].GetPriority()
	})
}

// updateMetrics updates execution metrics for a rule
func (r *RuleRegistry) updateMetrics(name string, passed bool) {
	r.metrics.mu.Lock()
	defer r.metrics.mu.Unlock()

	r.metrics.ruleExecutionCounts[name]++
	if !passed {
		r.metrics.ruleFailureCounts[name]++
	}
}

// NewRegistryMetrics creates new registry metrics
func NewRegistryMetrics() *RegistryMetrics {
	return &RegistryMetrics{
		ruleExecutionCounts: make(map[string]uint64),
		ruleFailureCounts:   make(map[string]uint64),
	}
}

// copyUint64Map creates a copy of a uint64 map
func copyUint64Map(m map[string]uint64) map[string]uint64 {
	copy := make(map[string]uint64, len(m))
	maps.Copy(copy, m)
	return copy
}
