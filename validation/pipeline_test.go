package validation

import (
	"context"
	"testing"
	"time"

	"github.com/zde37/forge/interfaces"
	"github.com/zde37/forge/mocks"
	"go.uber.org/mock/gomock"
)

func TestNewPipeline(t *testing.T) {
	pipeline := NewPipeline(ModeSequential)

	if pipeline == nil {
		t.Fatal("NewPipeline returned nil")
	}

	if pipeline.mode != ModeSequential {
		t.Errorf("Expected mode %s, got %s", ModeSequential, pipeline.mode)
	}

	if !pipeline.stopOnFirstError {
		t.Error("Expected stopOnFirstError to be true by default")
	}

	if pipeline.metrics == nil {
		t.Error("Metrics should not be nil")
	}
}

func TestNewSequentialPipeline(t *testing.T) {
	pipeline := NewSequentialPipeline()

	if pipeline.mode != ModeSequential {
		t.Errorf("Expected sequential mode, got %s", pipeline.mode)
	}
}

func TestNewParallelPipeline(t *testing.T) {
	pipeline := NewParallelPipeline()

	if pipeline.mode != ModeParallel {
		t.Errorf("Expected parallel mode, got %s", pipeline.mode)
	}
}

func TestAddValidator(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	pipeline := NewPipeline(ModeSequential)
	validator := mocks.NewMockValidator(ctrl)
	validator.EXPECT().GetName().Return("test-validator").AnyTimes()

	err := pipeline.AddValidator(validator)
	if err != nil {
		t.Fatalf("AddValidator failed: %v", err)
	}

	validators := pipeline.GetValidators()
	if len(validators) != 1 {
		t.Errorf("Expected 1 validator, got %d", len(validators))
	}
}

func TestAddValidatorNil(t *testing.T) {
	pipeline := NewPipeline(ModeSequential)

	err := pipeline.AddValidator(nil)
	if err == nil {
		t.Error("AddValidator should fail with nil validator")
	}
}

func TestAddValidatorDuplicate(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	pipeline := NewPipeline(ModeSequential)
	validator1 := mocks.NewMockValidator(ctrl)
	validator1.EXPECT().GetName().Return("test-validator").AnyTimes()

	validator2 := mocks.NewMockValidator(ctrl)
	validator2.EXPECT().GetName().Return("test-validator").AnyTimes()

	pipeline.AddValidator(validator1)
	err := pipeline.AddValidator(validator2)

	if err == nil {
		t.Error("AddValidator should fail with duplicate validator name")
	}
}

func TestRemoveValidator(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	pipeline := NewPipeline(ModeSequential)
	validator := mocks.NewMockValidator(ctrl)
	validator.EXPECT().GetName().Return("test-validator").AnyTimes()

	pipeline.AddValidator(validator)

	err := pipeline.RemoveValidator("test-validator")
	if err != nil {
		t.Fatalf("RemoveValidator failed: %v", err)
	}

	validators := pipeline.GetValidators()
	if len(validators) != 0 {
		t.Errorf("Expected 0 validators after removal, got %d", len(validators))
	}
}

func TestRemoveValidatorNotFound(t *testing.T) {
	pipeline := NewPipeline(ModeSequential)

	err := pipeline.RemoveValidator("non-existent")
	if err == nil {
		t.Error("RemoveValidator should fail for non-existent validator")
	}
}

func TestGetValidators(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	pipeline := NewPipeline(ModeSequential)
	validator1 := mocks.NewMockValidator(ctrl)
	validator1.EXPECT().GetName().Return("validator1").AnyTimes()

	validator2 := mocks.NewMockValidator(ctrl)
	validator2.EXPECT().GetName().Return("validator2").AnyTimes()

	pipeline.AddValidator(validator1)
	pipeline.AddValidator(validator2)

	validators := pipeline.GetValidators()
	if len(validators) != 2 {
		t.Errorf("Expected 2 validators, got %d", len(validators))
	}

	// Ensure it returns a copy
	validators[0] = nil
	actualValidators := pipeline.GetValidators()
	if actualValidators[0] == nil {
		t.Error("GetValidators should return a copy, not the original slice")
	}
}

func TestExecuteSequentialSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	ctx := context.Background()
	block := mocks.NewMockBlock(ctrl)

	validator := mocks.NewMockValidator(ctrl)
	validator.EXPECT().GetName().Return("test-validator").AnyTimes()
	validator.EXPECT().IsEnabled().Return(true).AnyTimes()
	validator.EXPECT().Validate(gomock.Any(), gomock.Any()).Return(interfaces.ValidationResult{
		Valid: true,
		Score: 100.0,
	})

	pipeline := NewSequentialPipeline()
	pipeline.AddValidator(validator)

	result := pipeline.Execute(ctx, block)

	if !result.Valid {
		t.Error("Expected validation to pass")
	}

	if result.Score != 100.0 {
		t.Errorf("Expected score 100.0, got %f", result.Score)
	}
}

func TestExecuteSequentialFailure(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	ctx := context.Background()
	block := mocks.NewMockBlock(ctrl)

	validator := mocks.NewMockValidator(ctrl)
	validator.EXPECT().GetName().Return("test-validator").AnyTimes()
	validator.EXPECT().IsEnabled().Return(true).AnyTimes()
	validator.EXPECT().Validate(gomock.Any(), gomock.Any()).Return(interfaces.ValidationResult{
		Valid: false,
		Score: 50.0,
		Errors: []interfaces.ValidationError{
			{Code: "TEST_ERROR", Message: "test error"},
		},
	})

	pipeline := NewSequentialPipeline()
	pipeline.AddValidator(validator)

	result := pipeline.Execute(ctx, block)

	if result.Valid {
		t.Error("Expected validation to fail")
	}

	if len(result.Errors) == 0 {
		t.Error("Expected validation errors")
	}
}

func TestExecuteSequentialStopOnFirstError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	ctx := context.Background()
	block := mocks.NewMockBlock(ctrl)

	validator1 := mocks.NewMockValidator(ctrl)
	validator1.EXPECT().GetName().Return("validator1").AnyTimes()
	validator1.EXPECT().IsEnabled().Return(true).AnyTimes()
	validator1.EXPECT().Validate(gomock.Any(), gomock.Any()).Return(interfaces.ValidationResult{
		Valid: false,
		Score: 50.0,
	})

	validator2 := mocks.NewMockValidator(ctrl)
	validator2.EXPECT().GetName().Return("validator2").AnyTimes()
	validator2.EXPECT().IsEnabled().Return(true).AnyTimes()
	// validator2.Validate should NOT be called due to stopOnFirstError

	pipeline := NewSequentialPipeline()
	pipeline.SetStopOnFirstError(true)
	pipeline.AddValidator(validator1)
	pipeline.AddValidator(validator2)

	result := pipeline.Execute(ctx, block)

	if result.Valid {
		t.Error("Expected validation to fail")
	}

	// Only validator1 should have executed
	if len(result.Details) > 1 {
		t.Error("Should have stopped after first error")
	}
}

func TestExecuteSequentialContinueOnError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	ctx := context.Background()
	block := mocks.NewMockBlock(ctrl)

	validator1 := mocks.NewMockValidator(ctrl)
	validator1.EXPECT().GetName().Return("validator1").AnyTimes()
	validator1.EXPECT().IsEnabled().Return(true).AnyTimes()
	validator1.EXPECT().Validate(gomock.Any(), gomock.Any()).Return(interfaces.ValidationResult{
		Valid: false,
		Score: 50.0,
	})

	validator2 := mocks.NewMockValidator(ctrl)
	validator2.EXPECT().GetName().Return("validator2").AnyTimes()
	validator2.EXPECT().IsEnabled().Return(true).AnyTimes()
	validator2.EXPECT().Validate(gomock.Any(), gomock.Any()).Return(interfaces.ValidationResult{
		Valid: true,
		Score: 100.0,
	})

	pipeline := NewSequentialPipeline()
	pipeline.SetStopOnFirstError(false)
	pipeline.AddValidator(validator1)
	pipeline.AddValidator(validator2)

	result := pipeline.Execute(ctx, block)

	// Both validators should have executed
	if len(result.Details) != 2 {
		t.Errorf("Expected 2 validator results, got %d", len(result.Details))
	}
}

func TestExecuteParallelSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	ctx := context.Background()
	block := mocks.NewMockBlock(ctrl)

	validator1 := mocks.NewMockValidator(ctrl)
	validator1.EXPECT().GetName().Return("validator1").AnyTimes()
	validator1.EXPECT().IsEnabled().Return(true).AnyTimes()
	validator1.EXPECT().Validate(gomock.Any(), gomock.Any()).Return(interfaces.ValidationResult{
		Valid: true,
		Score: 100.0,
	})

	validator2 := mocks.NewMockValidator(ctrl)
	validator2.EXPECT().GetName().Return("validator2").AnyTimes()
	validator2.EXPECT().IsEnabled().Return(true).AnyTimes()
	validator2.EXPECT().Validate(gomock.Any(), gomock.Any()).Return(interfaces.ValidationResult{
		Valid: true,
		Score: 100.0,
	})

	pipeline := NewParallelPipeline()
	pipeline.AddValidator(validator1)
	pipeline.AddValidator(validator2)

	result := pipeline.ExecuteParallel(ctx, block)

	if !result.Valid {
		t.Error("Expected validation to pass")
	}

	if len(result.Details) != 2 {
		t.Errorf("Expected 2 validator results, got %d", len(result.Details))
	}
}

func TestExecuteParallelFailure(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	ctx := context.Background()
	block := mocks.NewMockBlock(ctrl)

	validator1 := mocks.NewMockValidator(ctrl)
	validator1.EXPECT().GetName().Return("validator1").AnyTimes()
	validator1.EXPECT().IsEnabled().Return(true).AnyTimes()
	validator1.EXPECT().Validate(gomock.Any(), gomock.Any()).Return(interfaces.ValidationResult{
		Valid: false,
		Score: 50.0,
	})

	validator2 := mocks.NewMockValidator(ctrl)
	validator2.EXPECT().GetName().Return("validator2").AnyTimes()
	validator2.EXPECT().IsEnabled().Return(true).AnyTimes()
	validator2.EXPECT().Validate(gomock.Any(), gomock.Any()).Return(interfaces.ValidationResult{
		Valid: true,
		Score: 100.0,
	})

	pipeline := NewParallelPipeline()
	pipeline.AddValidator(validator1)
	pipeline.AddValidator(validator2)

	result := pipeline.ExecuteParallel(ctx, block)

	if result.Valid {
		t.Error("Expected validation to fail")
	}
}

func TestExecuteSkipsDisabledValidators(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	ctx := context.Background()
	block := mocks.NewMockBlock(ctrl)

	validator := mocks.NewMockValidator(ctrl)
	validator.EXPECT().GetName().Return("disabled-validator").AnyTimes()
	validator.EXPECT().IsEnabled().Return(false).AnyTimes()
	// Validate should NOT be called

	pipeline := NewSequentialPipeline()
	pipeline.AddValidator(validator)

	result := pipeline.Execute(ctx, block)

	if !result.Valid {
		t.Error("Expected validation to pass (no validators executed)")
	}

	if len(result.Details) != 0 {
		t.Error("Disabled validator should not have been executed")
	}
}

func TestExecuteContextCancellation(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	ctx, cancel := context.WithCancel(context.Background())
	block := mocks.NewMockBlock(ctrl)

	validator := mocks.NewMockValidator(ctrl)
	validator.EXPECT().GetName().Return("test-validator").AnyTimes()
	validator.EXPECT().IsEnabled().Return(true).AnyTimes()
	validator.EXPECT().Validate(gomock.Any(), gomock.Any()).DoAndReturn(
		func(ctx context.Context, block interfaces.Block) interfaces.ValidationResult {
			// Cancel context during validation
			cancel()
			time.Sleep(10 * time.Millisecond)
			return interfaces.ValidationResult{Valid: true, Score: 100.0}
		},
	)

	pipeline := NewSequentialPipeline()
	pipeline.AddValidator(validator)

	// Add another validator that should not be called
	validator2 := mocks.NewMockValidator(ctrl)
	validator2.EXPECT().GetName().Return("validator2").AnyTimes()
	validator2.EXPECT().IsEnabled().Return(true).AnyTimes()
	// Validate should NOT be called due to context cancellation

	pipeline.AddValidator(validator2)

	result := pipeline.Execute(ctx, block)

	if result.Valid {
		t.Error("Expected validation to fail due to context cancellation")
	}
}

func TestSetStopOnFirstError(t *testing.T) {
	pipeline := NewPipeline(ModeSequential)

	pipeline.SetStopOnFirstError(false)
	if pipeline.stopOnFirstError {
		t.Error("SetStopOnFirstError(false) failed")
	}

	pipeline.SetStopOnFirstError(true)
	if !pipeline.stopOnFirstError {
		t.Error("SetStopOnFirstError(true) failed")
	}
}

func TestSetMode(t *testing.T) {
	pipeline := NewPipeline(ModeSequential)

	pipeline.SetMode(ModeParallel)
	if pipeline.mode != ModeParallel {
		t.Error("SetMode(ModeParallel) failed")
	}

	pipeline.SetMode(ModeSequential)
	if pipeline.mode != ModeSequential {
		t.Error("SetMode(ModeSequential) failed")
	}
}

func TestGetMetrics(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	ctx := context.Background()
	block := mocks.NewMockBlock(ctrl)

	validator := mocks.NewMockValidator(ctrl)
	validator.EXPECT().GetName().Return("test-validator").AnyTimes()
	validator.EXPECT().IsEnabled().Return(true).AnyTimes()
	validator.EXPECT().Validate(gomock.Any(), gomock.Any()).Return(interfaces.ValidationResult{
		Valid: true,
		Score: 100.0,
	}).Times(2)

	pipeline := NewSequentialPipeline()
	pipeline.AddValidator(validator)

	// Execute twice
	pipeline.Execute(ctx, block)
	pipeline.Execute(ctx, block)

	metrics := pipeline.GetMetrics()

	if metrics.TotalValidations != 2 {
		t.Errorf("Expected 2 total validations, got %d", metrics.TotalValidations)
	}

	if metrics.PassedValidations != 2 {
		t.Errorf("Expected 2 passed validations, got %d", metrics.PassedValidations)
	}

	if metrics.FailedValidations != 0 {
		t.Errorf("Expected 0 failed validations, got %d", metrics.FailedValidations)
	}
}

func TestGetValidatorStats(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	ctx := context.Background()
	block := mocks.NewMockBlock(ctrl)

	validator := mocks.NewMockValidator(ctrl)
	validator.EXPECT().GetName().Return("test-validator").AnyTimes()
	validator.EXPECT().IsEnabled().Return(true).AnyTimes()
	validator.EXPECT().Validate(gomock.Any(), gomock.Any()).Return(interfaces.ValidationResult{
		Valid: true,
		Score: 100.0,
	}).Times(3)

	pipeline := NewSequentialPipeline()
	pipeline.AddValidator(validator)

	// Execute three times
	for i := 0; i < 3; i++ {
		pipeline.Execute(ctx, block)
	}

	stats, err := pipeline.GetValidatorStats("test-validator")
	if err != nil {
		t.Fatalf("GetValidatorStats failed: %v", err)
	}

	if stats.Executions != 3 {
		t.Errorf("Expected 3 executions, got %d", stats.Executions)
	}

	if stats.Successes != 3 {
		t.Errorf("Expected 3 successes, got %d", stats.Successes)
	}

	if stats.Failures != 0 {
		t.Errorf("Expected 0 failures, got %d", stats.Failures)
	}
}

func TestGetValidatorStatsNotFound(t *testing.T) {
	pipeline := NewPipeline(ModeSequential)

	_, err := pipeline.GetValidatorStats("non-existent")
	if err == nil {
		t.Error("GetValidatorStats should fail for non-existent validator")
	}
}

func TestExecutionModes(t *testing.T) {
	modes := []ExecutionMode{ModeSequential, ModeParallel}

	for _, mode := range modes {
		if mode == "" {
			t.Error("Execution mode should not be empty")
		}
	}
}

func TestMinFunction(t *testing.T) {
	tests := []struct {
		a, b, expected float64
	}{
		{10.0, 5.0, 5.0},
		{5.0, 10.0, 5.0},
		{7.5, 7.5, 7.5},
	}

	for _, tt := range tests {
		result := min(tt.a, tt.b)
		if result != tt.expected {
			t.Errorf("min(%f, %f) = %f, expected %f", tt.a, tt.b, result, tt.expected)
		}
	}
}

func TestNewPipelineMetrics(t *testing.T) {
	metrics := NewPipelineMetrics()

	if metrics == nil {
		t.Fatal("NewPipelineMetrics returned nil")
	}

	if metrics.validatorMetrics == nil {
		t.Error("Validator metrics map should not be nil")
	}
}
