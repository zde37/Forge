package rules

import (
	"context"
	"testing"

	"github.com/zde37/forge/interfaces"
	"github.com/zde37/forge/mocks"
	"go.uber.org/mock/gomock"
)

func TestNewRuleRegistry(t *testing.T) {
	registry := NewRuleRegistry()

	if registry == nil {
		t.Fatal("NewRuleRegistry returned nil")
	}

	if registry.rules == nil {
		t.Error("Rules map should not be nil")
	}

	if registry.orderedRules == nil {
		t.Error("Ordered rules slice should not be nil")
	}

	if !registry.stopOnFirstFail {
		t.Error("StopOnFirstFail should be true by default")
	}

	if !registry.enabledByDefault {
		t.Error("EnabledByDefault should be true")
	}

	if registry.metrics == nil {
		t.Error("Metrics should not be nil")
	}
}

func TestRuleRegistryRegister(t *testing.T) {
	registry := NewRuleRegistry()

	rule := NewBaseRule("test-rule", "description", 10, nil)
	err := registry.Register(rule)

	if err != nil {
		t.Fatalf("Register failed: %v", err)
	}

	if registry.Count() != 1 {
		t.Errorf("Expected 1 rule, got %d", registry.Count())
	}

	retrieved, exists := registry.GetRule("test-rule")
	if !exists {
		t.Error("Registered rule should exist")
	}

	if retrieved != rule {
		t.Error("Retrieved rule should be the same as registered")
	}
}

func TestRuleRegistryRegisterNil(t *testing.T) {
	registry := NewRuleRegistry()

	err := registry.Register(nil)
	if err == nil {
		t.Error("Register should fail with nil rule")
	}
}

func TestRuleRegistryRegisterEmptyName(t *testing.T) {
	registry := NewRuleRegistry()

	rule := NewBaseRule("", "description", 10, nil)
	err := registry.Register(rule)

	if err == nil {
		t.Error("Register should fail with empty rule name")
	}
}

func TestRuleRegistryRegisterDuplicate(t *testing.T) {
	registry := NewRuleRegistry()

	rule1 := NewBaseRule("test-rule", "desc1", 10, nil)
	rule2 := NewBaseRule("test-rule", "desc2", 20, nil)

	registry.Register(rule1)
	err := registry.Register(rule2)

	if err == nil {
		t.Error("Register should fail with duplicate rule name")
	}

	if registry.Count() != 1 {
		t.Error("Should only have one rule after duplicate registration fails")
	}
}

func TestRuleRegistryUnregister(t *testing.T) {
	registry := NewRuleRegistry()

	rule := NewBaseRule("test-rule", "description", 10, nil)
	registry.Register(rule)

	err := registry.Unregister("test-rule")
	if err != nil {
		t.Fatalf("Unregister failed: %v", err)
	}

	if registry.Count() != 0 {
		t.Errorf("Expected 0 rules after unregister, got %d", registry.Count())
	}

	_, exists := registry.GetRule("test-rule")
	if exists {
		t.Error("Unregistered rule should not exist")
	}
}

func TestRuleRegistryUnregisterNotFound(t *testing.T) {
	registry := NewRuleRegistry()

	err := registry.Unregister("non-existent")
	if err == nil {
		t.Error("Unregister should fail for non-existent rule")
	}
}

func TestRuleRegistryGetAllRules(t *testing.T) {
	registry := NewRuleRegistry()

	rule1 := NewBaseRule("rule1", "desc1", 10, nil)
	rule2 := NewBaseRule("rule2", "desc2", 20, nil)
	rule3 := NewBaseRule("rule3", "desc3", 30, nil)

	registry.Register(rule1)
	registry.Register(rule2)
	registry.Register(rule3)

	rules := registry.GetAllRules()

	if len(rules) != 3 {
		t.Errorf("Expected 3 rules, got %d", len(rules))
	}

	// Ensure it returns a copy
	rules[0] = nil
	actualRules := registry.GetAllRules()
	if actualRules[0] == nil {
		t.Error("GetAllRules should return a copy, not the original slice")
	}
}

func TestRuleRegistryRulePrioritySorting(t *testing.T) {
	registry := NewRuleRegistry()

	// Register rules in random priority order
	rule1 := NewBaseRule("low-priority", "desc", 5, nil)
	rule2 := NewBaseRule("high-priority", "desc", 50, nil)
	rule3 := NewBaseRule("medium-priority", "desc", 20, nil)

	registry.Register(rule1)
	registry.Register(rule2)
	registry.Register(rule3)

	rules := registry.GetAllRules()

	// Rules should be sorted by priority (highest first)
	if rules[0].GetPriority() != 50 {
		t.Errorf("First rule should have priority 50, got %d", rules[0].GetPriority())
	}

	if rules[1].GetPriority() != 20 {
		t.Errorf("Second rule should have priority 20, got %d", rules[1].GetPriority())
	}

	if rules[2].GetPriority() != 5 {
		t.Errorf("Third rule should have priority 5, got %d", rules[2].GetPriority())
	}
}

func TestRuleRegistryGetEnabledRules(t *testing.T) {
	registry := NewRuleRegistry()

	rule1 := NewBaseRule("enabled-rule", "desc", 10, nil)
	rule2 := NewBaseRule("disabled-rule", "desc", 20, nil)
	rule2.Disable()

	registry.Register(rule1)
	registry.Register(rule2)

	enabledRules := registry.GetEnabledRules()

	if len(enabledRules) != 1 {
		t.Errorf("Expected 1 enabled rule, got %d", len(enabledRules))
	}

	if enabledRules[0].GetName() != "enabled-rule" {
		t.Error("Wrong rule returned as enabled")
	}
}

func TestRuleRegistryEnableDisableRule(t *testing.T) {
	registry := NewRuleRegistry()

	rule := NewBaseRule("test-rule", "desc", 10, nil)
	registry.Register(rule)

	// Disable rule
	err := registry.DisableRule("test-rule")
	if err != nil {
		t.Fatalf("DisableRule failed: %v", err)
	}

	if rule.IsEnabled() {
		t.Error("Rule should be disabled")
	}

	// Enable rule
	err = registry.EnableRule("test-rule")
	if err != nil {
		t.Fatalf("EnableRule failed: %v", err)
	}

	if !rule.IsEnabled() {
		t.Error("Rule should be enabled")
	}
}

func TestRuleRegistryEnableDisableNotFound(t *testing.T) {
	registry := NewRuleRegistry()

	err := registry.EnableRule("non-existent")
	if err == nil {
		t.Error("EnableRule should fail for non-existent rule")
	}

	err = registry.DisableRule("non-existent")
	if err == nil {
		t.Error("DisableRule should fail for non-existent rule")
	}
}

func TestRuleRegistryEnableAll(t *testing.T) {
	registry := NewRuleRegistry()

	rule1 := NewBaseRule("rule1", "desc", 10, nil)
	rule2 := NewBaseRule("rule2", "desc", 20, nil)
	rule1.Disable()
	rule2.Disable()

	registry.Register(rule1)
	registry.Register(rule2)

	registry.EnableAll()

	if !rule1.IsEnabled() {
		t.Error("rule1 should be enabled")
	}

	if !rule2.IsEnabled() {
		t.Error("rule2 should be enabled")
	}
}

func TestRuleRegistryDisableAll(t *testing.T) {
	registry := NewRuleRegistry()

	rule1 := NewBaseRule("rule1", "desc", 10, nil)
	rule2 := NewBaseRule("rule2", "desc", 20, nil)

	registry.Register(rule1)
	registry.Register(rule2)

	registry.DisableAll()

	if rule1.IsEnabled() {
		t.Error("rule1 should be disabled")
	}

	if rule2.IsEnabled() {
		t.Error("rule2 should be disabled")
	}
}

func TestRuleRegistryValidateAllPass(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	registry := NewRuleRegistry()
	ctx := context.Background()
	block := mocks.NewMockBlock(ctrl)

	rule1 := NewBaseRule("rule1", "desc", 10, func(ctx context.Context, block interfaces.Block) RuleResult {
		return NewPassedResult("rule1")
	})

	rule2 := NewBaseRule("rule2", "desc", 20, func(ctx context.Context, block interfaces.Block) RuleResult {
		return NewPassedResult("rule2")
	})

	registry.Register(rule1)
	registry.Register(rule2)

	result := registry.Validate(ctx, block)

	if !result.Passed {
		t.Error("Expected validation to pass")
	}

	if result.ExecutedRuleCount != 2 {
		t.Errorf("Expected 2 rules executed, got %d", result.ExecutedRuleCount)
	}

	if len(result.RuleResults) != 2 {
		t.Errorf("Expected 2 rule results, got %d", len(result.RuleResults))
	}

	if len(result.Violations) != 0 {
		t.Error("Expected no violations")
	}
}

func TestRuleRegistryValidateWithFailure(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	registry := NewRuleRegistry()
	ctx := context.Background()
	block := mocks.NewMockBlock(ctrl)

	violation := NewRuleViolation("rule1", "Test violation", "TEST", SeverityError)

	rule1 := NewBaseRule("rule1", "desc", 10, func(ctx context.Context, block interfaces.Block) RuleResult {
		return NewFailedResult("rule1", violation)
	})

	registry.Register(rule1)

	result := registry.Validate(ctx, block)

	if result.Passed {
		t.Error("Expected validation to fail")
	}

	if len(result.Violations) != 1 {
		t.Errorf("Expected 1 violation, got %d", len(result.Violations))
	}

	if len(result.Responses) != 1 {
		t.Errorf("Expected 1 response, got %d", len(result.Responses))
	}
}

func TestRuleRegistryValidateStopOnFirstFail(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	registry := NewRuleRegistry()
	registry.SetStopOnFirstFail(true)

	ctx := context.Background()
	block := mocks.NewMockBlock(ctrl)

	violation := NewRuleViolation("rule1", "Test violation", "TEST", SeverityError)

	rule1 := NewBaseRule("rule1", "desc", 20, func(ctx context.Context, block interfaces.Block) RuleResult {
		return NewFailedResult("rule1", violation)
	})

	rule2Called := false
	rule2 := NewBaseRule("rule2", "desc", 10, func(ctx context.Context, block interfaces.Block) RuleResult {
		rule2Called = true
		return NewPassedResult("rule2")
	})

	registry.Register(rule1)
	registry.Register(rule2)

	result := registry.Validate(ctx, block)

	if result.Passed {
		t.Error("Expected validation to fail")
	}

	if rule2Called {
		t.Error("rule2 should not be called when stopOnFirstFail is true")
	}

	if result.ExecutedRuleCount > 1 {
		t.Error("Should have stopped after first failure")
	}
}

func TestRuleRegistryValidateContinueOnFail(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	registry := NewRuleRegistry()
	registry.SetStopOnFirstFail(false)

	ctx := context.Background()
	block := mocks.NewMockBlock(ctrl)

	violation1 := NewRuleViolation("rule1", "Violation 1", "TEST1", SeverityError)
	violation2 := NewRuleViolation("rule2", "Violation 2", "TEST2", SeverityError)

	rule1 := NewBaseRule("rule1", "desc", 20, func(ctx context.Context, block interfaces.Block) RuleResult {
		return NewFailedResult("rule1", violation1)
	})

	rule2 := NewBaseRule("rule2", "desc", 10, func(ctx context.Context, block interfaces.Block) RuleResult {
		return NewFailedResult("rule2", violation2)
	})

	registry.Register(rule1)
	registry.Register(rule2)

	result := registry.Validate(ctx, block)

	if result.Passed {
		t.Error("Expected validation to fail")
	}

	if result.ExecutedRuleCount != 2 {
		t.Errorf("Expected 2 rules executed, got %d", result.ExecutedRuleCount)
	}

	if len(result.Violations) != 2 {
		t.Errorf("Expected 2 violations, got %d", len(result.Violations))
	}
}

func TestRuleRegistryValidateSkipsDisabled(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	registry := NewRuleRegistry()
	ctx := context.Background()
	block := mocks.NewMockBlock(ctrl)

	rule1 := NewBaseRule("enabled-rule", "desc", 20, func(ctx context.Context, block interfaces.Block) RuleResult {
		return NewPassedResult("enabled-rule")
	})

	rule2Called := false
	rule2 := NewBaseRule("disabled-rule", "desc", 10, func(ctx context.Context, block interfaces.Block) RuleResult {
		rule2Called = true
		return NewPassedResult("disabled-rule")
	})
	rule2.Disable()

	registry.Register(rule1)
	registry.Register(rule2)

	result := registry.Validate(ctx, block)

	if !result.Passed {
		t.Error("Expected validation to pass")
	}

	if rule2Called {
		t.Error("Disabled rule should not be called")
	}

	if result.ExecutedRuleCount != 1 {
		t.Errorf("Expected 1 rule executed, got %d", result.ExecutedRuleCount)
	}

	if result.SkippedRuleCount != 1 {
		t.Errorf("Expected 1 rule skipped, got %d", result.SkippedRuleCount)
	}
}

func TestRuleRegistryValidateContextCancellation(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	registry := NewRuleRegistry()
	ctx, cancel := context.WithCancel(context.Background())
	block := mocks.NewMockBlock(ctrl)

	rule1 := NewBaseRule("rule1", "desc", 20, func(ctx context.Context, block interfaces.Block) RuleResult {
		cancel() // Cancel context during validation
		return NewPassedResult("rule1")
	})

	rule2Called := false
	rule2 := NewBaseRule("rule2", "desc", 10, func(ctx context.Context, block interfaces.Block) RuleResult {
		rule2Called = true
		return NewPassedResult("rule2")
	})

	registry.Register(rule1)
	registry.Register(rule2)

	_ = registry.Validate(ctx, block)

	if rule2Called {
		t.Error("rule2 should not be called after context cancellation")
	}

	// Note: The exact behavior depends on when cancellation is detected
}

func TestRuleRegistrySetGetStopOnFirstFail(t *testing.T) {
	registry := NewRuleRegistry()

	registry.SetStopOnFirstFail(false)
	if registry.GetStopOnFirstFail() {
		t.Error("StopOnFirstFail should be false")
	}

	registry.SetStopOnFirstFail(true)
	if !registry.GetStopOnFirstFail() {
		t.Error("StopOnFirstFail should be true")
	}
}

func TestRuleRegistryGetMetrics(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	registry := NewRuleRegistry()
	ctx := context.Background()
	block := mocks.NewMockBlock(ctrl)

	rule := NewBaseRule("rule1", "desc", 10, func(ctx context.Context, block interfaces.Block) RuleResult {
		return NewPassedResult("rule1")
	})

	registry.Register(rule)

	// Execute validation twice
	registry.Validate(ctx, block)
	registry.Validate(ctx, block)

	metrics := registry.GetMetrics()

	if metrics.totalValidations != 2 {
		t.Errorf("Expected 2 total validations, got %d", metrics.totalValidations)
	}

	if metrics.passedValidations != 2 {
		t.Errorf("Expected 2 passed validations, got %d", metrics.passedValidations)
	}

	if metrics.failedValidations != 0 {
		t.Errorf("Expected 0 failed validations, got %d", metrics.failedValidations)
	}
}

func TestRuleRegistryGetRuleExecutionCount(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	registry := NewRuleRegistry()
	ctx := context.Background()
	block := mocks.NewMockBlock(ctrl)

	rule := NewBaseRule("rule1", "desc", 10, func(ctx context.Context, block interfaces.Block) RuleResult {
		return NewPassedResult("rule1")
	})

	registry.Register(rule)

	// Execute validation three times
	registry.Validate(ctx, block)
	registry.Validate(ctx, block)
	registry.Validate(ctx, block)

	count := registry.GetRuleExecutionCount("rule1")
	if count != 3 {
		t.Errorf("Expected 3 executions, got %d", count)
	}
}

func TestRuleRegistryGetRuleFailureCount(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	registry := NewRuleRegistry()
	ctx := context.Background()
	block := mocks.NewMockBlock(ctrl)

	violation := NewRuleViolation("rule1", "Test violation", "TEST", SeverityError)

	rule := NewBaseRule("rule1", "desc", 10, func(ctx context.Context, block interfaces.Block) RuleResult {
		return NewFailedResult("rule1", violation)
	})

	registry.Register(rule)

	// Execute validation twice
	registry.Validate(ctx, block)
	registry.Validate(ctx, block)

	count := registry.GetRuleFailureCount("rule1")
	if count != 2 {
		t.Errorf("Expected 2 failures, got %d", count)
	}
}

func TestRuleRegistryClear(t *testing.T) {
	registry := NewRuleRegistry()

	rule1 := NewBaseRule("rule1", "desc", 10, nil)
	rule2 := NewBaseRule("rule2", "desc", 20, nil)

	registry.Register(rule1)
	registry.Register(rule2)

	registry.Clear()

	if registry.Count() != 0 {
		t.Errorf("Expected 0 rules after clear, got %d", registry.Count())
	}

	rules := registry.GetAllRules()
	if len(rules) != 0 {
		t.Error("GetAllRules should return empty slice after clear")
	}
}

func TestRuleRegistryCount(t *testing.T) {
	registry := NewRuleRegistry()

	if registry.Count() != 0 {
		t.Error("Initial count should be 0")
	}

	rule1 := NewBaseRule("rule1", "desc", 10, nil)
	rule2 := NewBaseRule("rule2", "desc", 20, nil)

	registry.Register(rule1)
	if registry.Count() != 1 {
		t.Errorf("Expected count 1, got %d", registry.Count())
	}

	registry.Register(rule2)
	if registry.Count() != 2 {
		t.Errorf("Expected count 2, got %d", registry.Count())
	}

	registry.Unregister("rule1")
	if registry.Count() != 1 {
		t.Errorf("Expected count 1 after unregister, got %d", registry.Count())
	}
}

func TestNewRegistryMetrics(t *testing.T) {
	metrics := NewRegistryMetrics()

	if metrics == nil {
		t.Fatal("NewRegistryMetrics returned nil")
	}

	if metrics.ruleExecutionCounts == nil {
		t.Error("ruleExecutionCounts should not be nil")
	}

	if metrics.ruleFailureCounts == nil {
		t.Error("ruleFailureCounts should not be nil")
	}
}
