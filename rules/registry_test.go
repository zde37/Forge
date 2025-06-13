package rules

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/zde37/forge/interfaces"
	"github.com/zde37/forge/mocks"
	"go.uber.org/mock/gomock"
)

func TestNewRuleRegistry(t *testing.T) {
	registry := NewRuleRegistry()

	require.NotNil(t, registry, "NewRuleRegistry returned nil")
	assert.NotNil(t, registry.rules, "Rules map should not be nil")
	assert.NotNil(t, registry.orderedRules, "Ordered rules slice should not be nil")
	assert.True(t, registry.stopOnFirstFail, "StopOnFirstFail should be true by default")

	assert.True(t, registry.enabledByDefault, "EnabledByDefault should be true")
	assert.NotNil(t, registry.metrics, "Metrics should not be nil")
}

func TestRuleRegistryRegister(t *testing.T) {
	registry := NewRuleRegistry()

	rule := NewBaseRule("test-rule", "description", 10, nil)
	err := registry.Register(rule)

	require.NoError(t, err, "Register failed")
	assert.Equal(t, 1, registry.Count(), "Expected 1 rule")

	retrieved, exists := registry.GetRule("test-rule")
	assert.True(t, exists, "Registered rule should exist")
	assert.Equal(t, rule, retrieved, "Retrieved rule should be the same as registered")
}

func TestRuleRegistryRegisterNil(t *testing.T) {
	registry := NewRuleRegistry()

	err := registry.Register(nil)
	assert.Error(t, err, "Register should fail with nil rule")
}

func TestRuleRegistryRegisterEmptyName(t *testing.T) {
	registry := NewRuleRegistry()

	rule := NewBaseRule("", "description", 10, nil)
	err := registry.Register(rule)

	assert.Error(t, err, "Register should fail with empty rule name")
}

func TestRuleRegistryRegisterDuplicate(t *testing.T) {
	registry := NewRuleRegistry()

	rule1 := NewBaseRule("test-rule", "desc1", 10, nil)
	rule2 := NewBaseRule("test-rule", "desc2", 20, nil)

	require.NoError(t, registry.Register(rule1))
	err := registry.Register(rule2)

	require.Error(t, err, "Register should fail with duplicate rule name")

	assert.Equal(t, 1, registry.Count(), "Should only have one rule after duplicate registration fails")
}

func TestRuleRegistryUnregister(t *testing.T) {
	registry := NewRuleRegistry()

	rule := NewBaseRule("test-rule", "description", 10, nil)
	require.NoError(t, registry.Register(rule))

	err := registry.Unregister("test-rule")
	require.NoError(t, err, "Unregister should not fail")

	assert.Equal(t, 0, registry.Count(), "Expected 0 rules after unregister")

	_, exists := registry.GetRule("test-rule")
	assert.False(t, exists, "Unregistered rule should not exist")
}

func TestRuleRegistryUnregisterNotFound(t *testing.T) {
	registry := NewRuleRegistry()

	err := registry.Unregister("non-existent")
	assert.Error(t, err, "Unregister should fail for non-existent rule")
}

func TestRuleRegistryGetAllRules(t *testing.T) {
	registry := NewRuleRegistry()

	rule1 := NewBaseRule("rule1", "desc1", 10, nil)
	rule2 := NewBaseRule("rule2", "desc2", 20, nil)
	rule3 := NewBaseRule("rule3", "desc3", 30, nil)

	require.NoError(t, registry.Register(rule1))
	require.NoError(t, registry.Register(rule2))
	require.NoError(t, registry.Register(rule3))

	rules := registry.GetAllRules()

	assert.Len(t, rules, 3, "Expected 3 rules")

	// Ensure it returns a copy
	rules[0] = nil
	actualRules := registry.GetAllRules()
	assert.NotNil(t, actualRules[0], "GetAllRules should return a copy, not the original slice")
}

func TestRuleRegistryRulePrioritySorting(t *testing.T) {
	registry := NewRuleRegistry()

	// Register rules in random priority order
	rule1 := NewBaseRule("low-priority", "desc", 5, nil)
	rule2 := NewBaseRule("high-priority", "desc", 50, nil)
	rule3 := NewBaseRule("medium-priority", "desc", 20, nil)

	require.NoError(t, registry.Register(rule1))
	require.NoError(t, registry.Register(rule2))
	require.NoError(t, registry.Register(rule3))

	rules := registry.GetAllRules()

	// Rules should be sorted by priority (highest first)
	assert.Equal(t, 50, rules[0].GetPriority(), "First rule should have priority 50")
	assert.Equal(t, 20, rules[1].GetPriority(), "Second rule should have priority 20")
	assert.Equal(t, 5, rules[2].GetPriority(), "Third rule should have priority 5")
}

func TestRuleRegistryGetEnabledRules(t *testing.T) {
	registry := NewRuleRegistry()

	rule1 := NewBaseRule("enabled-rule", "desc", 10, nil)
	rule2 := NewBaseRule("disabled-rule", "desc", 20, nil)
	rule2.Disable()

	require.NoError(t, registry.Register(rule1))
	require.NoError(t, registry.Register(rule2))

	enabledRules := registry.GetEnabledRules()

	assert.Len(t, enabledRules, 1, "Expected 1 enabled rule")
	assert.Equal(t, "enabled-rule", enabledRules[0].GetName(), "Wrong rule returned as enabled")
}

func TestRuleRegistryEnableDisableRule(t *testing.T) {
	registry := NewRuleRegistry()

	rule := NewBaseRule("test-rule", "desc", 10, nil)
	require.NoError(t, registry.Register(rule))

	// Disable rule
	err := registry.DisableRule("test-rule")
	require.NoError(t, err, "DisableRule failed")

	assert.False(t, rule.IsEnabled(), "Rule should be disabled")

	// Enable rule
	err = registry.EnableRule("test-rule")
	require.NoError(t, err, "EnableRule failed")

	assert.True(t, rule.IsEnabled(), "Rule should be enabled")
}

func TestRuleRegistryEnableDisableNotFound(t *testing.T) {
	registry := NewRuleRegistry()

	err := registry.EnableRule("non-existent")
	assert.Error(t, err, "EnableRule should fail for non-existent rule")

	err = registry.DisableRule("non-existent")
	assert.Error(t, err, "DisableRule should fail for non-existent rule")
}

func TestRuleRegistryEnableAll(t *testing.T) {
	registry := NewRuleRegistry()

	rule1 := NewBaseRule("rule1", "desc", 10, nil)
	rule2 := NewBaseRule("rule2", "desc", 20, nil)
	rule1.Disable()
	rule2.Disable()

	require.NoError(t, registry.Register(rule1))
	require.NoError(t, registry.Register(rule2))

	registry.EnableAll()

	assert.True(t, rule1.IsEnabled(), "rule1 should be enabled")
	assert.True(t, rule2.IsEnabled(), "rule2 should be enabled")
}

func TestRuleRegistryDisableAll(t *testing.T) {
	registry := NewRuleRegistry()

	rule1 := NewBaseRule("rule1", "desc", 10, nil)
	rule2 := NewBaseRule("rule2", "desc", 20, nil)

	require.NoError(t, registry.Register(rule1))
	require.NoError(t, registry.Register(rule2))

	registry.DisableAll()

	assert.False(t, rule1.IsEnabled(), "rule1 should be disabled")
	assert.False(t, rule2.IsEnabled(), "rule2 should be disabled")
}

func TestRuleRegistryValidateAllPass(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	registry := NewRuleRegistry()
	ctx := context.Background()
	block := mocks.NewMockBlock(ctrl)

	rule1 := NewBaseRule("rule1", "desc", 10, func(ctx context.Context, block interfaces.Block) interfaces.RuleResult {
		return NewPassedResult("rule1")
	})

	rule2 := NewBaseRule("rule2", "desc", 20, func(ctx context.Context, block interfaces.Block) interfaces.RuleResult {
		return NewPassedResult("rule2")
	})

	require.NoError(t, registry.Register(rule1))
	require.NoError(t, registry.Register(rule2))

	result := registry.Validate(ctx, block)

	assert.True(t, result.Passed, "Expected validation to pass")
	assert.Equal(t, 2, result.ExecutedRuleCount, "Expected 2 rules executed")
	assert.Len(t, result.RuleResults, 2, "Expected 2 rule results")
	assert.Empty(t, result.Violations, "Expected no violations")
}

func TestRuleRegistryValidateWithFailure(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	registry := NewRuleRegistry()
	ctx := context.Background()
	block := mocks.NewMockBlock(ctrl)

	violation := NewRuleViolation("rule1", "Test violation", "TEST", interfaces.ViolationSeverityError)

	rule1 := NewBaseRule("rule1", "desc", 10, func(ctx context.Context, block interfaces.Block) interfaces.RuleResult {
		return NewFailedResult("rule1", violation)
	})

	require.NoError(t, registry.Register(rule1))

	result := registry.Validate(ctx, block)

	assert.False(t, result.Passed, "Expected validation to fail")
	assert.Len(t, result.Violations, 1, "Expected 1 violation")
	assert.Len(t, result.Responses, 1, "Expected 1 response")
}

func TestRuleRegistryValidateStopOnFirstFail(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	registry := NewRuleRegistry()
	registry.SetStopOnFirstFail(true)

	ctx := context.Background()
	block := mocks.NewMockBlock(ctrl)

	violation := NewRuleViolation("rule1", "Test violation", "TEST", interfaces.ViolationSeverityError)

	rule1 := NewBaseRule("rule1", "desc", 20, func(ctx context.Context, block interfaces.Block) interfaces.RuleResult {
		return NewFailedResult("rule1", violation)
	})

	rule2Called := false
	rule2 := NewBaseRule("rule2", "desc", 10, func(ctx context.Context, block interfaces.Block) interfaces.RuleResult {
		rule2Called = true
		return NewPassedResult("rule2")
	})

	require.NoError(t, registry.Register(rule1))
	require.NoError(t, registry.Register(rule2))

	result := registry.Validate(ctx, block)

	assert.False(t, result.Passed, "Expected validation to fail")
	assert.False(t, rule2Called, "rule2 should not be called when stopOnFirstFail is true")
	assert.LessOrEqual(t, result.ExecutedRuleCount, 1, "Should have stopped after first failure")
}

func TestRuleRegistryValidateContinueOnFail(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	registry := NewRuleRegistry()
	registry.SetStopOnFirstFail(false)

	ctx := context.Background()
	block := mocks.NewMockBlock(ctrl)

	violation1 := NewRuleViolation("rule1", "Violation 1", "TEST1", interfaces.ViolationSeverityError)
	violation2 := NewRuleViolation("rule2", "Violation 2", "TEST2", interfaces.ViolationSeverityError)

	rule1 := NewBaseRule("rule1", "desc", 20, func(ctx context.Context, block interfaces.Block) interfaces.RuleResult {
		return NewFailedResult("rule1", violation1)
	})

	rule2 := NewBaseRule("rule2", "desc", 10, func(ctx context.Context, block interfaces.Block) interfaces.RuleResult {
		return NewFailedResult("rule2", violation2)
	})

	require.NoError(t, registry.Register(rule1))
	require.NoError(t, registry.Register(rule2))

	result := registry.Validate(ctx, block)

	assert.False(t, result.Passed, "Expected validation to fail")
	assert.Equal(t, 2, result.ExecutedRuleCount, "Expected 2 rules executed")
	assert.Len(t, result.Violations, 2, "Expected 2 violations")
}

func TestRuleRegistryValidateSkipsDisabled(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	registry := NewRuleRegistry()
	ctx := context.Background()
	block := mocks.NewMockBlock(ctrl)

	rule1 := NewBaseRule("enabled-rule", "desc", 20, func(ctx context.Context, block interfaces.Block) interfaces.RuleResult {
		return NewPassedResult("enabled-rule")
	})

	rule2Called := false
	rule2 := NewBaseRule("disabled-rule", "desc", 10, func(ctx context.Context, block interfaces.Block) interfaces.RuleResult {
		rule2Called = true
		return NewPassedResult("disabled-rule")
	})
	rule2.Disable()

	require.NoError(t, registry.Register(rule1))
	require.NoError(t, registry.Register(rule2))

	result := registry.Validate(ctx, block)

	assert.True(t, result.Passed, "Expected validation to pass")
	assert.False(t, rule2Called, "Disabled rule should not be called")
	assert.Equal(t, 1, result.ExecutedRuleCount, "Expected 1 rule executed")
	assert.Equal(t, 1, result.SkippedRuleCount, "Expected 1 rule skipped")
}

func TestRuleRegistryValidateContextCancellation(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	registry := NewRuleRegistry()
	ctx, cancel := context.WithCancel(context.Background())
	block := mocks.NewMockBlock(ctrl)

	rule1 := NewBaseRule("rule1", "desc", 20, func(ctx context.Context, block interfaces.Block) interfaces.RuleResult {
		cancel() // Cancel context during validation
		return NewPassedResult("rule1")
	})

	rule2Called := false
	rule2 := NewBaseRule("rule2", "desc", 10, func(ctx context.Context, block interfaces.Block) interfaces.RuleResult {
		rule2Called = true
		return NewPassedResult("rule2")
	})

	require.NoError(t, registry.Register(rule1))
	require.NoError(t, registry.Register(rule2))

	_ = registry.Validate(ctx, block)

	require.False(t, rule2Called,"rule2 should not be called after context cancellation")

	// Note: The exact behavior depends on when cancellation is detected
}

func TestRuleRegistrySetGetStopOnFirstFail(t *testing.T) {
	registry := NewRuleRegistry()

	registry.SetStopOnFirstFail(false)
	assert.False(t, registry.GetStopOnFirstFail(), "StopOnFirstFail should be false")

	registry.SetStopOnFirstFail(true)
	assert.True(t, registry.GetStopOnFirstFail(), "StopOnFirstFail should be true")
}

func TestRuleRegistryGetMetrics(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	registry := NewRuleRegistry()
	ctx := context.Background()
	block := mocks.NewMockBlock(ctrl)

	rule := NewBaseRule("rule1", "desc", 10, func(ctx context.Context, block interfaces.Block) interfaces.RuleResult {
		return NewPassedResult("rule1")
	})

	require.NoError(t, registry.Register(rule))

	// Execute validation twice
	registry.Validate(ctx, block)
	registry.Validate(ctx, block)

	metrics := registry.GetMetrics()

	assert.Equal(t, uint64(2), metrics.totalValidations, "Expected 2 total validations")
	assert.Equal(t, uint64(2), metrics.passedValidations, "Expected 2 passed validations")
	assert.Equal(t, uint64(0), metrics.failedValidations, "Expected 0 failed validations")
}

func TestRuleRegistryGetRuleExecutionCount(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	registry := NewRuleRegistry()
	ctx := context.Background()
	block := mocks.NewMockBlock(ctrl)

	rule := NewBaseRule("rule1", "desc", 10, func(ctx context.Context, block interfaces.Block) interfaces.RuleResult {
		return NewPassedResult("rule1")
	})

	require.NoError(t, registry.Register(rule))

	// Execute validation three times
	registry.Validate(ctx, block)
	registry.Validate(ctx, block)
	registry.Validate(ctx, block)

	count := registry.GetRuleExecutionCount("rule1")
	assert.Equal(t, uint64(3), count, "Expected 3 executions")
}

func TestRuleRegistryGetRuleFailureCount(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	registry := NewRuleRegistry()
	ctx := context.Background()
	block := mocks.NewMockBlock(ctrl)

	violation := NewRuleViolation("rule1", "Test violation", "TEST", interfaces.ViolationSeverityError)

	rule := NewBaseRule("rule1", "desc", 10, func(ctx context.Context, block interfaces.Block) interfaces.RuleResult {
		return NewFailedResult("rule1", violation)
	})

	require.NoError(t, registry.Register(rule))

	// Execute validation twice
	registry.Validate(ctx, block)
	registry.Validate(ctx, block)

	count := registry.GetRuleFailureCount("rule1")
	assert.Equal(t, uint64(2), count, "Expected 2 failures")
}

func TestRuleRegistryClear(t *testing.T) {
	registry := NewRuleRegistry()

	rule1 := NewBaseRule("rule1", "desc", 10, nil)
	rule2 := NewBaseRule("rule2", "desc", 20, nil)

	require.NoError(t, registry.Register(rule1))
	require.NoError(t, registry.Register(rule2))

	registry.Clear()

	assert.Equal(t, 0, registry.Count(), "Expected 0 rules after clear")

	rules := registry.GetAllRules()
	assert.Empty(t, rules, "GetAllRules should return empty slice after clear")
}

func TestRuleRegistryCount(t *testing.T) {
	registry := NewRuleRegistry()

	assert.Equal(t, 0, registry.Count(), "Initial count should be 0")

	rule1 := NewBaseRule("rule1", "desc", 10, nil)
	rule2 := NewBaseRule("rule2", "desc", 20, nil)

	require.NoError(t, registry.Register(rule1))
	assert.Equal(t, 1, registry.Count(), "Count should be 1 after first registration")

	require.NoError(t, registry.Register(rule2))
	assert.Equal(t, 2, registry.Count(), "Count should be 2 after second registration")

	require.NoError(t, registry.Unregister("rule1"))
	assert.Equal(t, 1, registry.Count(), "Count should be 1 after unregister")
}

func TestNewRegistryMetrics(t *testing.T) {
	metrics := NewRegistryMetrics()

	require.NotNil(t, metrics, "NewRegistryMetrics returned nil")
	assert.NotNil(t, metrics.ruleExecutionCounts, "ruleExecutionCounts should not be nil")
	assert.NotNil(t, metrics.ruleFailureCounts, "ruleFailureCounts should not be nil")
}
