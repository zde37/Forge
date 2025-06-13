package validation

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/zde37/forge/interfaces"
	"github.com/zde37/forge/mocks"
	"go.uber.org/mock/gomock"
)

func TestNewPipeline(t *testing.T) {
	pipeline := NewPipeline(ModeSequential)

	require.NotNil(t, pipeline, "NewPipeline returned nil")
	assert.Equalf(t, ModeSequential, pipeline.mode, "Expected mode %s, got %s", ModeSequential, pipeline.mode)
	assert.True(t, pipeline.stopOnFirstError, "Expected stopOnFirstError to be true by default")
	assert.NotNil(t, pipeline.metrics, "Metrics should not be nil")
}

func TestNewSequentialPipeline(t *testing.T) {
	pipeline := NewSequentialPipeline()

	assert.Equalf(t, ModeSequential, pipeline.mode, "Expected sequential mode, got %s", pipeline.mode)
}

func TestNewParallelPipeline(t *testing.T) {
	pipeline := NewParallelPipeline()

	assert.Equalf(t, ModeParallel, pipeline.mode, "Expected parallel mode, got %s", pipeline.mode)
}

func TestAddValidator(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	pipeline := NewPipeline(ModeSequential)
	validator := mocks.NewMockValidator(ctrl)
	validator.EXPECT().GetName().Return("test-validator").AnyTimes()

	err := pipeline.AddValidator(validator)
	require.NoErrorf(t, err, "AddValidator failed: %v", err)

	validators := pipeline.GetValidators()
	assert.Equalf(t, 1, len(validators), "Expected 1 validator, got %d", len(validators))
}

func TestAddValidatorNil(t *testing.T) {
	pipeline := NewPipeline(ModeSequential)

	err := pipeline.AddValidator(nil)
	assert.Error(t, err, "AddValidator should fail with nil validator")
}

func TestAddValidatorDuplicate(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	pipeline := NewPipeline(ModeSequential)
	validator1 := mocks.NewMockValidator(ctrl)
	validator1.EXPECT().GetName().Return("test-validator").AnyTimes()

	validator2 := mocks.NewMockValidator(ctrl)
	validator2.EXPECT().GetName().Return("test-validator").AnyTimes()

	require.NoError(t, pipeline.AddValidator(validator1))
	err := pipeline.AddValidator(validator2)

	require.Error(t, err, "AddValidator should fail with duplicate validator name")
}

func TestRemoveValidator(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	pipeline := NewPipeline(ModeSequential)
	validator := mocks.NewMockValidator(ctrl)
	validator.EXPECT().GetName().Return("test-validator").AnyTimes()

	require.NoError(t, pipeline.AddValidator(validator))

	err := pipeline.RemoveValidator("test-validator")
	require.NoError(t, err, "RemoveValidator should not fail")

	validators := pipeline.GetValidators()
	assert.Equalf(t, 0, len(validators), "Expected 0 validators after removal, got %d", len(validators))
}

func TestRemoveValidatorNotFound(t *testing.T) {
	pipeline := NewPipeline(ModeSequential)

	err := pipeline.RemoveValidator("non-existent")
	assert.Error(t, err, "RemoveValidator should fail for non-existent validator")
}

func TestGetValidators(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	pipeline := NewPipeline(ModeSequential)
	validator1 := mocks.NewMockValidator(ctrl)
	validator1.EXPECT().GetName().Return("validator1").AnyTimes()

	validator2 := mocks.NewMockValidator(ctrl)
	validator2.EXPECT().GetName().Return("validator2").AnyTimes()

	require.NoError(t, pipeline.AddValidator(validator1))
	require.NoError(t, pipeline.AddValidator(validator2))

	validators := pipeline.GetValidators()
	assert.Equalf(t, 2, len(validators), "Expected 2 validators, got %d", len(validators))

	// Ensure it returns a copy
	validators[0] = nil
	actualValidators := pipeline.GetValidators()
	assert.NotNil(t, actualValidators[0], "GetValidators should return a copy, not the original slice")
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
	require.NoError(t, pipeline.AddValidator(validator))

	result := pipeline.Execute(ctx, block)

	assert.True(t, result.Valid, "Expected validation to pass")
	assert.Equalf(t, 100.0, result.Score, "Expected score 100.0, got %f", result.Score)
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
	require.NoError(t, pipeline.AddValidator(validator))

	result := pipeline.Execute(ctx, block)

	assert.False(t, result.Valid, "Expected validation to fail")
	assert.NotEmpty(t, result.Errors, "Expected validation errors")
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
	require.NoError(t, pipeline.AddValidator(validator1))
	require.NoError(t, pipeline.AddValidator(validator2))

	result := pipeline.Execute(ctx, block)

	assert.False(t, result.Valid, "Expected validation to fail")

	// Only validator1 should have executed
	assert.LessOrEqual(t, len(result.Details), 1, "Should have stopped after first error")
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
	require.NoError(t, pipeline.AddValidator(validator1))
	require.NoError(t, pipeline.AddValidator(validator2))

	result := pipeline.Execute(ctx, block)

	// Both validators should have executed
	assert.Equalf(t, 2, len(result.Details), "Expected 2 validator results, got %d", len(result.Details))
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
	require.NoError(t, pipeline.AddValidator(validator1))
	require.NoError(t, pipeline.AddValidator(validator2))

	result := pipeline.ExecuteParallel(ctx, block)

	assert.True(t, result.Valid, "Expected validation to pass")
	assert.Equalf(t, 2, len(result.Details), "Expected 2 validator results, got %d", len(result.Details))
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
	require.NoError(t, pipeline.AddValidator(validator1))
	require.NoError(t, pipeline.AddValidator(validator2))

	result := pipeline.ExecuteParallel(ctx, block)

	assert.False(t, result.Valid, "Expected validation to fail")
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
	require.NoError(t, pipeline.AddValidator(validator))

	result := pipeline.Execute(ctx, block)

	assert.True(t, result.Valid, "Expected validation to pass (no validators executed)")
	assert.Empty(t, result.Details, "Disabled validator should not have been executed")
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
	require.NoError(t, pipeline.AddValidator(validator))

	// Add another validator that should not be called
	validator2 := mocks.NewMockValidator(ctrl)
	validator2.EXPECT().GetName().Return("validator2").AnyTimes()
	validator2.EXPECT().IsEnabled().Return(true).AnyTimes()
	// Validate should NOT be called due to context cancellation

	require.NoError(t, pipeline.AddValidator(validator2))

	result := pipeline.Execute(ctx, block)

	assert.False(t, result.Valid, "Expected validation to fail due to context cancellation")
}

func TestSetStopOnFirstError(t *testing.T) {
	pipeline := NewPipeline(ModeSequential)

	pipeline.SetStopOnFirstError(false)
	assert.False(t, pipeline.stopOnFirstError, "SetStopOnFirstError(false) failed")

	pipeline.SetStopOnFirstError(true)
	assert.True(t, pipeline.stopOnFirstError, "SetStopOnFirstError(true) failed")
}

func TestSetMode(t *testing.T) {
	pipeline := NewPipeline(ModeSequential)

	pipeline.SetMode(ModeParallel)
	assert.Equal(t, ModeParallel, pipeline.mode, "SetMode(ModeParallel) failed")

	pipeline.SetMode(ModeSequential)
	assert.Equal(t, ModeSequential, pipeline.mode, "SetMode(ModeSequential) failed")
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
	require.NoError(t, pipeline.AddValidator(validator))

	// Execute twice
	pipeline.Execute(ctx, block)
	pipeline.Execute(ctx, block)

	metrics := pipeline.GetMetrics()

	assert.Equalf(t, uint64(2), metrics.TotalValidations, "Expected 2 total validations, got %d", metrics.TotalValidations)
	assert.Equalf(t, uint64(2), metrics.PassedValidations, "Expected 2 passed validations, got %d", metrics.PassedValidations)
	assert.Equalf(t, uint64(0), metrics.FailedValidations, "Expected 0 failed validations, got %d", metrics.FailedValidations)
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
	require.NoError(t, pipeline.AddValidator(validator))

	// Execute three times
	for i := 0; i < 3; i++ {
		pipeline.Execute(ctx, block)
	}

	stats, err := pipeline.GetValidatorStats("test-validator")
	require.NoErrorf(t, err, "GetValidatorStats failed: %v", err)

	assert.Equalf(t, uint64(3), stats.Executions, "Expected 3 executions, got %d", stats.Executions)
	assert.Equalf(t, uint64(3), stats.Successes, "Expected 3 successes, got %d", stats.Successes)
	assert.Equalf(t, uint64(0), stats.Failures, "Expected 0 failures, got %d", stats.Failures)
}

func TestGetValidatorStatsNotFound(t *testing.T) {
	pipeline := NewPipeline(ModeSequential)

	_, err := pipeline.GetValidatorStats("non-existent")
	assert.Error(t, err, "GetValidatorStats should fail for non-existent validator")
}

func TestExecutionModes(t *testing.T) {
	modes := []ExecutionMode{ModeSequential, ModeParallel}

	for _, mode := range modes {
		assert.NotEmpty(t, mode, "Execution mode should not be empty")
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
		assert.Equalf(t, tt.expected, result, "min(%f, %f) = %f, expected %f", tt.a, tt.b, result, tt.expected)
	}
}

func TestNewPipelineMetrics(t *testing.T) {
	metrics := NewPipelineMetrics()

	require.NotNil(t, metrics, "NewPipelineMetrics returned nil")
	assert.NotNil(t, metrics.validatorMetrics, "Validator metrics map should not be nil")
}
