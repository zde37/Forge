package rules

import (
	"context"
	"testing"

	"github.com/zde37/forge/interfaces"
	"github.com/zde37/forge/mocks"
	"go.uber.org/mock/gomock"
)

func TestNewBaseRule(t *testing.T) {
	validator := func(ctx context.Context, block interfaces.Block) RuleResult {
		return NewPassedResult("test-rule")
	}

	rule := NewBaseRule("test-rule", "Test rule description", 10, validator)

	if rule == nil {
		t.Fatal("NewBaseRule returned nil")
	}

	if rule.GetName() != "test-rule" {
		t.Errorf("Expected name 'test-rule', got '%s'", rule.GetName())
	}

	if rule.GetDescription() != "Test rule description" {
		t.Errorf("Expected description 'Test rule description', got '%s'", rule.GetDescription())
	}

	if rule.GetPriority() != 10 {
		t.Errorf("Expected priority 10, got %d", rule.GetPriority())
	}

	if !rule.IsEnabled() {
		t.Error("Rule should be enabled by default")
	}
}

func TestBaseRuleEnableDisable(t *testing.T) {
	rule := NewBaseRule("test-rule", "desc", 1, nil)

	rule.Disable()
	if rule.IsEnabled() {
		t.Error("Rule should be disabled")
	}

	rule.Enable()
	if !rule.IsEnabled() {
		t.Error("Rule should be enabled")
	}
}

func TestBaseRuleValidateDisabled(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	block := mocks.NewMockBlock(ctrl)

	validatorCalled := false
	validator := func(ctx context.Context, block interfaces.Block) RuleResult {
		validatorCalled = true
		return NewFailedResult("test-rule", NewRuleViolation("test-rule", "should not execute", "TEST", SeverityError))
	}

	rule := NewBaseRule("test-rule", "desc", 1, validator)
	rule.Disable()

	result := rule.Validate(context.Background(), block)

	if !result.Passed {
		t.Error("Disabled rule should pass without executing validator")
	}

	if validatorCalled {
		t.Error("Validator should not be called when rule is disabled")
	}

	if result.RuleName != "test-rule" {
		t.Errorf("Expected rule name 'test-rule', got '%s'", result.RuleName)
	}

	skipped, ok := result.Metadata["skipped"]
	if !ok || !skipped.(bool) {
		t.Error("Result should indicate rule was skipped")
	}
}

func TestBaseRuleValidateNoValidator(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	block := mocks.NewMockBlock(ctrl)
	rule := NewBaseRule("test-rule", "desc", 1, nil)

	result := rule.Validate(context.Background(), block)

	if !result.Passed {
		t.Error("Rule with no validator should pass")
	}

	warning, ok := result.Metadata["warning"]
	if !ok {
		t.Error("Result should include warning about missing validator")
	}

	if warning != "no validator function defined" {
		t.Errorf("Expected warning about no validator, got '%v'", warning)
	}
}

func TestBaseRuleValidateWithValidator(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	block := mocks.NewMockBlock(ctrl)
	block.EXPECT().GetIndex().Return(uint64(100)).AnyTimes()

	validator := func(ctx context.Context, blk interfaces.Block) RuleResult {
		return NewPassedResult("test-rule").WithMetadata("validated", true)
	}

	rule := NewBaseRule("test-rule", "desc", 1, validator)
	result := rule.Validate(context.Background(), block)

	if !result.Passed {
		t.Error("Validator returned passed result but rule failed")
	}

	validated, ok := result.Metadata["validated"]
	if !ok || !validated.(bool) {
		t.Error("Validator metadata not preserved")
	}
}

func TestNewRuleViolation(t *testing.T) {
	violation := NewRuleViolation("test-rule", "Test message", "TEST_CODE", SeverityError)

	if violation == nil {
		t.Fatal("NewRuleViolation returned nil")
	}

	if violation.RuleName != "test-rule" {
		t.Errorf("Expected rule name 'test-rule', got '%s'", violation.RuleName)
	}

	if violation.Message != "Test message" {
		t.Errorf("Expected message 'Test message', got '%s'", violation.Message)
	}

	if violation.Code != "TEST_CODE" {
		t.Errorf("Expected code 'TEST_CODE', got '%s'", violation.Code)
	}

	if violation.Severity != SeverityError {
		t.Errorf("Expected severity %s, got %s", SeverityError, violation.Severity)
	}

	if violation.Details == nil {
		t.Error("Details map should not be nil")
	}
}

func TestRuleViolationWithDetail(t *testing.T) {
	violation := NewRuleViolation("test-rule", "msg", "CODE", SeverityError).
		WithDetail("height", 100).
		WithDetail("hash", "abc123")

	if violation.Details["height"] != 100 {
		t.Error("height detail not set")
	}

	if violation.Details["hash"] != "abc123" {
		t.Error("hash detail not set")
	}
}

func TestRuleViolationWithRemedy(t *testing.T) {
	remedy := "Increase the block timestamp"
	violation := NewRuleViolation("test-rule", "msg", "CODE", SeverityError).
		WithRemedy(remedy)

	if violation.Remedy != remedy {
		t.Errorf("Expected remedy '%s', got '%s'", remedy, violation.Remedy)
	}
}

func TestRuleViolationError(t *testing.T) {
	violation := NewRuleViolation("test-rule", "Test message", "TEST_CODE", SeverityError)
	errorMsg := violation.Error()

	if errorMsg == "" {
		t.Error("Error string should not be empty")
	}

	// Check that error string contains key components
	if !contains(errorMsg, "test-rule") {
		t.Error("Error should contain rule name")
	}

	if !contains(errorMsg, "Test message") {
		t.Error("Error should contain message")
	}

	if !contains(errorMsg, "TEST_CODE") {
		t.Error("Error should contain code")
	}
}

func TestRuleViolationToResponse(t *testing.T) {
	tests := []struct {
		name              string
		severity          ViolationSeverity
		expectedAction    ViolationAction
		expectedReject    bool
		expectedPenalize  bool
	}{
		{"critical", SeverityCritical, ActionReject, true, true},
		{"error", SeverityError, ActionReject, true, false},
		{"warning", SeverityWarning, ActionWarn, false, false},
		{"info", SeverityInfo, ActionIgnore, false, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			violation := NewRuleViolation("test-rule", "msg", "CODE", tt.severity)
			response := violation.ToResponse()

			if response.Action != tt.expectedAction {
				t.Errorf("Expected action %s, got %s", tt.expectedAction, response.Action)
			}

			if response.RejectBlock != tt.expectedReject {
				t.Errorf("Expected RejectBlock %v, got %v", tt.expectedReject, response.RejectBlock)
			}

			if response.PenalizeProposer != tt.expectedPenalize {
				t.Errorf("Expected PenalizeProposer %v, got %v", tt.expectedPenalize, response.PenalizeProposer)
			}

			if response.Metadata == nil {
				t.Error("Response metadata should not be nil")
			}
		})
	}
}

func TestNewPassedResult(t *testing.T) {
	result := NewPassedResult("test-rule")

	if !result.Passed {
		t.Error("Expected result to be passed")
	}

	if result.RuleName != "test-rule" {
		t.Errorf("Expected rule name 'test-rule', got '%s'", result.RuleName)
	}

	if result.Metadata == nil {
		t.Error("Metadata should not be nil")
	}

	if result.Violation != nil {
		t.Error("Passed result should not have violation")
	}
}

func TestNewFailedResult(t *testing.T) {
	violation := NewRuleViolation("test-rule", "msg", "CODE", SeverityError)
	result := NewFailedResult("test-rule", violation)

	if result.Passed {
		t.Error("Expected result to be failed")
	}

	if result.RuleName != "test-rule" {
		t.Errorf("Expected rule name 'test-rule', got '%s'", result.RuleName)
	}

	if result.Violation == nil {
		t.Error("Failed result should have violation")
	}

	if result.Violation != violation {
		t.Error("Violation not properly set")
	}
}

func TestRuleResultWithMetadata(t *testing.T) {
	result := NewPassedResult("test-rule").
		WithMetadata("key1", "value1").
		WithMetadata("key2", 42)

	if result.Metadata["key1"] != "value1" {
		t.Error("key1 metadata not set")
	}

	if result.Metadata["key2"] != 42 {
		t.Error("key2 metadata not set")
	}
}

func TestRuleResultWithMetadataNilMap(t *testing.T) {
	result := RuleResult{
		Passed:   true,
		RuleName: "test",
		Metadata: nil,
	}

	result = result.WithMetadata("key", "value")

	if result.Metadata == nil {
		t.Error("Metadata should be initialized")
	}

	if result.Metadata["key"] != "value" {
		t.Error("Metadata not properly set")
	}
}

func TestViolationSeverities(t *testing.T) {
	severities := []ViolationSeverity{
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

func TestViolationActions(t *testing.T) {
	actions := []ViolationAction{
		ActionReject,
		ActionWarn,
		ActionIgnore,
		ActionRetry,
		ActionPenalize,
	}

	for _, action := range actions {
		if action == "" {
			t.Error("Action should not be empty")
		}
	}
}

func TestFluentAPIChaining(t *testing.T) {
	violation := NewRuleViolation("test-rule", "msg", "CODE", SeverityError).
		WithDetail("height", 100).
		WithDetail("timestamp", 1234567890).
		WithRemedy("Fix the timestamp")

	if violation.Details["height"] != 100 {
		t.Error("Fluent API didn't set height")
	}

	if violation.Details["timestamp"] != 1234567890 {
		t.Error("Fluent API didn't set timestamp")
	}

	if violation.Remedy != "Fix the timestamp" {
		t.Error("Fluent API didn't set remedy")
	}
}

// Helper function
func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
