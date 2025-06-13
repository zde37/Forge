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

func TestNewBaseRule(t *testing.T) {
	validator := func(ctx context.Context, block interfaces.Block) interfaces.RuleResult {
		return NewPassedResult("test-rule")
	}

	rule := NewBaseRule("test-rule", "Test rule description", 10, validator)

	require.NotNil(t, rule, "NewBaseRule returned nil")
	assert.Equal(t, "test-rule", rule.GetName(), "Expected name 'test-rule'")
	assert.Equal(t, "Test rule description", rule.GetDescription(), "Expected description 'Test rule description'")
	assert.Equal(t, 10, rule.GetPriority(), "Expected priority 10")
	assert.True(t, rule.IsEnabled(), "Rule should be enabled by default")
}

func TestBaseRuleEnableDisable(t *testing.T) {
	rule := NewBaseRule("test-rule", "desc", 1, nil)

	rule.Disable()
	assert.False(t, rule.IsEnabled(), "Rule should be disabled")

	rule.Enable()
	assert.True(t, rule.IsEnabled(), "Rule should be enabled")
}

func TestBaseRuleValidateDisabled(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	block := mocks.NewMockBlock(ctrl)

	validatorCalled := false
	validator := func(ctx context.Context, block interfaces.Block) interfaces.RuleResult {
		validatorCalled = true
		return NewFailedResult("test-rule", NewRuleViolation("test-rule", "should not execute", "TEST", interfaces.ViolationSeverityError))
	}

	rule := NewBaseRule("test-rule", "desc", 1, validator)
	rule.Disable()

	result := rule.Validate(context.Background(), block)

	assert.True(t, result.Passed, "Disabled rule should pass without executing validator")
	assert.False(t, validatorCalled, "Validator should not be called when rule is disabled")
	assert.Equal(t, "test-rule", result.RuleName, "Expected rule name 'test-rule'")

	skipped, ok := result.Metadata["skipped"]
	require.True(t, ok, "Result should have 'skipped' metadata")
	assert.True(t, skipped.(bool), "Result should indicate rule was skipped")
}

func TestBaseRuleValidateNoValidator(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	block := mocks.NewMockBlock(ctrl)
	rule := NewBaseRule("test-rule", "desc", 1, nil)

	result := rule.Validate(context.Background(), block)

	assert.True(t, result.Passed, "Rule with no validator should pass")

	warning, ok := result.Metadata["warning"]
	require.True(t, ok, "Result should include warning about missing validator")
	assert.Equal(t, "no validator function defined", warning, "Expected warning about no validator")
}

func TestBaseRuleValidateWithValidator(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	block := mocks.NewMockBlock(ctrl)
	block.EXPECT().GetIndex().Return(uint64(100)).AnyTimes()

	validator := func(ctx context.Context, blk interfaces.Block) interfaces.RuleResult {
		result := NewPassedResult("test-rule")
		return WithMetadata(result, "validated", true)
	}

	rule := NewBaseRule("test-rule", "desc", 1, validator)
	result := rule.Validate(context.Background(), block)

	assert.True(t, result.Passed, "Validator returned passed result but rule failed")

	validated, ok := result.Metadata["validated"]
	require.True(t, ok, "Validator metadata should be present")
	assert.True(t, validated.(bool), "Validator metadata not preserved")
}

func TestNewRuleViolation(t *testing.T) {
	violation := NewRuleViolation("test-rule", "Test message", "TEST_CODE", interfaces.ViolationSeverityError)

	require.NotNil(t, violation, "NewRuleViolation returned nil")
	assert.Equal(t, "test-rule", violation.RuleName, "Expected rule name 'test-rule'")
	assert.Equal(t, "Test message", violation.Message, "Expected message 'Test message'")
	assert.Equal(t, "TEST_CODE", violation.Code, "Expected code 'TEST_CODE'")
	assert.Equal(t, interfaces.ViolationSeverityError, violation.Severity, "Expected severity Error")
	assert.NotNil(t, violation.Details, "Details map should not be nil")
}

func TestRuleViolationWithDetail(t *testing.T) {
	violation := NewRuleViolation("test-rule", "msg", "CODE", interfaces.ViolationSeverityError)
	WithDetail(violation, "height", 100)
	WithDetail(violation, "hash", "abc123")

	assert.Equal(t, 100, violation.Details["height"], "height detail not set")
	assert.Equal(t, "abc123", violation.Details["hash"], "hash detail not set")
}

func TestRuleViolationWithRemedy(t *testing.T) {
	remedy := "Increase the block timestamp"
	violation := NewRuleViolation("test-rule", "msg", "CODE", interfaces.ViolationSeverityError)
	WithRemedy(violation, remedy)

	assert.Equal(t, remedy, violation.Remedy, "Expected remedy not set")
}

func TestRuleViolationError(t *testing.T) {
	violation := NewRuleViolation("test-rule", "Test message", "TEST_CODE", interfaces.ViolationSeverityError)
	errorMsg := ViolationError(violation)

	assert.NotEmpty(t, errorMsg, "Error string should not be empty")

	// Check that error string contains key components
	assert.Contains(t, errorMsg, "test-rule", "Error should contain rule name")
	assert.Contains(t, errorMsg, "Test message", "Error should contain message")
	assert.Contains(t, errorMsg, "TEST_CODE", "Error should contain code")
}

func TestRuleViolationToResponse(t *testing.T) {
	tests := []struct {
		name             string
		severity         interfaces.ViolationSeverity
		expectedAction   interfaces.ViolationAction
		expectedReject   bool
		expectedPenalize bool
	}{
		{"critical", interfaces.ViolationSeverityCritical, interfaces.ActionReject, true, true},
		{"error", interfaces.ViolationSeverityError, interfaces.ActionReject, true, false},
		{"warning", interfaces.ViolationSeverityWarning, interfaces.ActionWarn, false, false},
		{"info", interfaces.ViolationSeverityInfo, interfaces.ActionIgnore, false, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			violation := NewRuleViolation("test-rule", "msg", "CODE", tt.severity)
			response := ViolationToResponse(violation)

			assert.Equal(t, tt.expectedAction, response.Action, "Expected action mismatch")
			assert.Equal(t, tt.expectedReject, response.RejectBlock, "Expected RejectBlock mismatch")
			assert.Equal(t, tt.expectedPenalize, response.PenalizeProposer, "Expected PenalizeProposer mismatch")

			assert.NotNil(t, response.Metadata, "Response metadata should not be nil")
		})
	}
}

func TestNewPassedResult(t *testing.T) {
	result := NewPassedResult("test-rule")

	assert.True(t, result.Passed, "Expected result to be passed")
	assert.Equal(t, "test-rule", result.RuleName, "Expected rule name 'test-rule'")
	assert.NotNil(t, result.Metadata, "Metadata should not be nil")
	assert.Nil(t, result.Violation, "Passed result should not have violation")
}

func TestNewFailedResult(t *testing.T) {
	violation := NewRuleViolation("test-rule", "msg", "CODE", interfaces.ViolationSeverityError)
	result := NewFailedResult("test-rule", violation)

	assert.False(t, result.Passed, "Expected result to be failed")
	assert.Equal(t, "test-rule", result.RuleName, "Expected rule name 'test-rule'")
	require.NotNil(t, result.Violation, "Failed result should have violation")
	assert.Equal(t, violation, result.Violation, "Violation not properly set")
}

func TestRuleResultWithMetadata(t *testing.T) {
	result := NewPassedResult("test-rule")
	result = WithMetadata(result, "key1", "value1")
	result = WithMetadata(result, "key2", 42)

	assert.Equal(t, "value1", result.Metadata["key1"], "key1 metadata not set")
	assert.Equal(t, 42, result.Metadata["key2"], "key2 metadata not set")
}

func TestRuleResultWithMetadataNilMap(t *testing.T) {
	result := interfaces.RuleResult{
		Passed:   true,
		RuleName: "test",
		Metadata: nil,
	}

	result = WithMetadata(result, "key", "value")

	require.NotNil(t, result.Metadata, "Metadata should be initialized")
	assert.Equal(t, "value", result.Metadata["key"], "Metadata not properly set")
}

func TestViolationSeverities(t *testing.T) {
	severities := []interfaces.ViolationSeverity{
		interfaces.ViolationSeverityCritical,
		interfaces.ViolationSeverityError,
		interfaces.ViolationSeverityWarning,
		interfaces.ViolationSeverityInfo,
	}

	for _, severity := range severities {
		assert.NotEmpty(t, severity, "Severity should not be empty")
	}
}

func TestViolationActions(t *testing.T) {
	actions := []interfaces.ViolationAction{
		interfaces.ActionReject,
		interfaces.ActionWarn,
		interfaces.ActionIgnore,
		interfaces.ActionRetry,
		interfaces.ActionPenalize,
	}

	for _, action := range actions {
		assert.NotEmpty(t, action, "Action should not be empty")
	}
}

func TestHelperFunctions(t *testing.T) {
	violation := NewRuleViolation("test-rule", "msg", "CODE", interfaces.ViolationSeverityError)
	WithDetail(violation, "height", 100)
	WithDetail(violation, "timestamp", 1234567890)
	WithRemedy(violation, "Fix the timestamp")

	assert.Equal(t, 100, violation.Details["height"], "WithDetail didn't set height")
	assert.Equal(t, 1234567890, violation.Details["timestamp"], "WithDetail didn't set timestamp")
	assert.Equal(t, "Fix the timestamp", violation.Remedy, "WithRemedy didn't set remedy")
}
