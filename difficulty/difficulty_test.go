package difficulty

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/zde37/forge/interfaces"
	"github.com/zde37/forge/mocks"
	"go.uber.org/mock/gomock"
)

func TestNewValidator(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCalc := mocks.NewMockDifficultyCalculator(ctrl)

	validator := NewValidator(mockCalc)
	require.NotNil(t, validator, "NewValidator returned nil")
	assert.Equal(t, mockCalc, validator.calculator, "Calculator not set correctly")
}

func TestValidateBlockDifficultyGenesisBlock(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCalc := mocks.NewMockDifficultyCalculator(ctrl)
	mockCalc.EXPECT().GetMinDifficulty().Return(uint64(1)).AnyTimes()
	mockCalc.EXPECT().ValidateDifficulty(uint64(1)).Return(nil)

	validator := NewValidator(mockCalc)

	mockBlock := mocks.NewMockBlock(ctrl)
	mockBlock.EXPECT().GetDifficulty().Return(any(uint64(1)))

	err := validator.ValidateBlockDifficulty(mockBlock, nil)
	assert.NoError(t, err, "ValidateBlockDifficulty failed for genesis block")
}

func TestValidateBlockDifficultyGenesisWrongDifficulty(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCalc := mocks.NewMockDifficultyCalculator(ctrl)
	mockCalc.EXPECT().GetMinDifficulty().Return(uint64(1)).AnyTimes()
	mockCalc.EXPECT().ValidateDifficulty(uint64(10)).Return(nil)

	validator := NewValidator(mockCalc)

	mockBlock := mocks.NewMockBlock(ctrl)
	mockBlock.EXPECT().GetDifficulty().Return(any(uint64(10)))

	err := validator.ValidateBlockDifficulty(mockBlock, nil)
	assert.Error(t, err, "Expected error for genesis block with wrong difficulty")
}

func TestValidateBlockDifficultyNilBlock(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCalc := mocks.NewMockDifficultyCalculator(ctrl)

	validator := NewValidator(mockCalc)

	err := validator.ValidateBlockDifficulty(nil, nil)
	assert.Error(t, err, "Expected error for nil block")
}

func TestValidateBlockDifficultyInvalidType(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCalc := mocks.NewMockDifficultyCalculator(ctrl)

	validator := NewValidator(mockCalc)

	mockBlock := mocks.NewMockBlock(ctrl)
	mockBlock.EXPECT().GetDifficulty().Return(any("not-a-uint64"))

	err := validator.ValidateBlockDifficulty(mockBlock, nil)
	assert.Error(t, err, "Expected error for non-uint64 difficulty")
}

func TestValidateBlockDifficultyWithPreviousBlocks(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCalc := mocks.NewMockDifficultyCalculator(ctrl)
	mockCalc.EXPECT().ValidateDifficulty(uint64(10)).Return(nil)
	mockCalc.EXPECT().CalculateNextDifficulty(uint64(5), gomock.Any()).Return(uint64(10), nil)

	validator := NewValidator(mockCalc)

	mockPrevBlock := mocks.NewMockBlock(ctrl)
	mockPrevBlock.EXPECT().GetDifficulty().Return(any(uint64(5)))

	mockBlock := mocks.NewMockBlock(ctrl)
	mockBlock.EXPECT().GetDifficulty().Return(any(uint64(10)))

	previousBlocks := []interfaces.Block{mockPrevBlock}

	err := validator.ValidateBlockDifficulty(mockBlock, previousBlocks)
	assert.NoError(t, err, "ValidateBlockDifficulty failed")
}

func TestValidateBlockDifficultyIncorrect(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCalc := mocks.NewMockDifficultyCalculator(ctrl)
	mockCalc.EXPECT().ValidateDifficulty(uint64(15)).Return(nil)
	mockCalc.EXPECT().CalculateNextDifficulty(uint64(5), gomock.Any()).Return(uint64(10), nil)

	validator := NewValidator(mockCalc)

	mockPrevBlock := mocks.NewMockBlock(ctrl)
	mockPrevBlock.EXPECT().GetDifficulty().Return(any(uint64(5)))

	mockBlock := mocks.NewMockBlock(ctrl)
	mockBlock.EXPECT().GetDifficulty().Return(any(uint64(15)))

	previousBlocks := []interfaces.Block{mockPrevBlock}

	err := validator.ValidateBlockDifficulty(mockBlock, previousBlocks)
	assert.Error(t, err, "Expected error for incorrect difficulty")
}

func TestValidateBlockDifficultyCalculationError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCalc := mocks.NewMockDifficultyCalculator(ctrl)
	mockCalc.EXPECT().ValidateDifficulty(uint64(10)).Return(nil)
	mockCalc.EXPECT().CalculateNextDifficulty(uint64(5), gomock.Any()).Return(uint64(0), fmt.Errorf("calculation error"))

	validator := NewValidator(mockCalc)

	mockPrevBlock := mocks.NewMockBlock(ctrl)
	mockPrevBlock.EXPECT().GetDifficulty().Return(any(uint64(5)))

	mockBlock := mocks.NewMockBlock(ctrl)
	mockBlock.EXPECT().GetDifficulty().Return(any(uint64(10)))

	previousBlocks := []interfaces.Block{mockPrevBlock}

	err := validator.ValidateBlockDifficulty(mockBlock, previousBlocks)

	assert.Error(t, err, "Expected error from difficulty calculation")
}

func TestValidateDifficultyTransition(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCalc := mocks.NewMockDifficultyCalculator(ctrl)
	mockCalc.EXPECT().ValidateDifficulty(uint64(5)).Return(nil)
	mockCalc.EXPECT().ValidateDifficulty(uint64(10)).Return(nil)
	mockCalc.EXPECT().CalculateNextDifficulty(uint64(5), gomock.Any()).Return(uint64(10), nil)

	validator := NewValidator(mockCalc)

	mockBlock := mocks.NewMockBlock(ctrl)

	err := validator.ValidateDifficultyTransition(5, 10, []interfaces.Block{mockBlock})
	assert.NoError(t, err, "ValidateDifficultyTransition failed")
}

func TestValidateDifficultyTransitionInvalidOld(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCalc := mocks.NewMockDifficultyCalculator(ctrl)
	mockCalc.EXPECT().ValidateDifficulty(uint64(5)).Return(fmt.Errorf("invalid difficulty"))

	validator := NewValidator(mockCalc)

	err := validator.ValidateDifficultyTransition(5, 10, nil)

	assert.Error(t, err, "Expected error for invalid old difficulty")
}

func TestValidateDifficultyTransitionInvalidNew(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCalc := mocks.NewMockDifficultyCalculator(ctrl)
	mockCalc.EXPECT().ValidateDifficulty(uint64(5)).Return(nil)
	mockCalc.EXPECT().ValidateDifficulty(uint64(10)).Return(fmt.Errorf("invalid difficulty"))

	validator := NewValidator(mockCalc)

	err := validator.ValidateDifficultyTransition(5, 10, nil)

	assert.Error(t, err, "Expected error for invalid new difficulty")
}

func TestValidateDifficultyTransitionIncorrect(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCalc := mocks.NewMockDifficultyCalculator(ctrl)
	mockCalc.EXPECT().ValidateDifficulty(uint64(5)).Return(nil)
	mockCalc.EXPECT().ValidateDifficulty(uint64(15)).Return(nil)
	mockCalc.EXPECT().CalculateNextDifficulty(uint64(5), gomock.Any()).Return(uint64(10), nil)

	validator := NewValidator(mockCalc)

	mockBlock := mocks.NewMockBlock(ctrl)

	err := validator.ValidateDifficultyTransition(5, 15, []interfaces.Block{mockBlock})

	assert.Error(t, err, "Expected error for incorrect difficulty transition")
}

func TestValidateDifficultyRange(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCalc := mocks.NewMockDifficultyCalculator(ctrl)
	mockCalc.EXPECT().ValidateDifficulty(uint64(10)).Return(nil)

	validator := NewValidator(mockCalc)

	err := validator.ValidateDifficultyRange(10)
	assert.NoError(t, err, "ValidateDifficultyRange failed")
}

func TestValidateDifficultyRangeInvalid(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCalc := mocks.NewMockDifficultyCalculator(ctrl)
	mockCalc.EXPECT().ValidateDifficulty(uint64(10)).Return(fmt.Errorf("out of range"))

	validator := NewValidator(mockCalc)

	err := validator.ValidateDifficultyRange(10)

	assert.Error(t, err, "Expected error for out of range difficulty")
}

func TestGetExpectedDifficulty(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCalc := mocks.NewMockDifficultyCalculator(ctrl)
	mockCalc.EXPECT().CalculateNextDifficulty(uint64(5), gomock.Any()).Return(uint64(10), nil)

	validator := NewValidator(mockCalc)

	mockBlock := mocks.NewMockBlock(ctrl)

	difficulty, err := validator.GetExpectedDifficulty(5, []interfaces.Block{mockBlock})
	require.NoError(t, err, "GetExpectedDifficulty failed")
	assert.Equal(t, uint64(10), difficulty, "Expected difficulty 10")
}

func TestGetExpectedDifficultyError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCalc := mocks.NewMockDifficultyCalculator(ctrl)
	mockCalc.EXPECT().CalculateNextDifficulty(uint64(5), gomock.Any()).Return(uint64(0), fmt.Errorf("calculation error"))

	validator := NewValidator(mockCalc)

	mockBlock := mocks.NewMockBlock(ctrl)

	_, err := validator.GetExpectedDifficulty(5, []interfaces.Block{mockBlock})

	assert.Error(t, err, "Expected error from GetExpectedDifficulty")
}

func TestEstimateDifficulty(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCalc := mocks.NewMockDifficultyCalculator(ctrl)
	mockCalc.EXPECT().EstimateNextDifficulty(uint64(5), gomock.Any()).Return(uint64(10))

	validator := NewValidator(mockCalc)

	mockBlock := mocks.NewMockBlock(ctrl)

	difficulty := validator.EstimateDifficulty(5, []interfaces.Block{mockBlock})
	assert.Equal(t, uint64(10), difficulty, "Expected estimated difficulty 10")
}

func TestGetDifficultyStats(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCalc := mocks.NewMockDifficultyCalculator(ctrl)
	mockCalc.EXPECT().CalculateNextDifficulty(uint64(5), gomock.Any()).Return(uint64(10), nil)
	mockCalc.EXPECT().GetMinDifficulty().Return(uint64(1))
	mockCalc.EXPECT().GetMaxDifficulty().Return(uint64(100))

	validator := NewValidator(mockCalc)

	mockBlock := mocks.NewMockBlock(ctrl)

	stats, err := validator.GetDifficultyStats(5, []interfaces.Block{mockBlock})
	require.NoError(t, err, "GetDifficultyStats failed")
	require.NotNil(t, stats, "Stats should not be nil")

	assert.Equal(t, uint64(5), stats.CurrentDifficulty, "Expected current difficulty 5")
	assert.Equal(t, uint64(10), stats.NextDifficulty, "Expected next difficulty 10")
	assert.Equal(t, uint64(1), stats.MinDifficulty, "Expected min difficulty 1")
	assert.Equal(t, uint64(100), stats.MaxDifficulty, "Expected max difficulty 100")

	expectedRatio := float64(10) / float64(5)
	assert.Equal(t, expectedRatio, stats.ChangeRatio, "Expected change ratio mismatch")
	assert.True(t, stats.IsAdjustmentBlock, "Should be an adjustment block when difficulty changes")
}

func TestGetDifficultyStatsNoAdjustment(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCalc := mocks.NewMockDifficultyCalculator(ctrl)
	mockCalc.EXPECT().CalculateNextDifficulty(uint64(5), gomock.Any()).Return(uint64(5), nil)
	mockCalc.EXPECT().GetMinDifficulty().Return(uint64(1))
	mockCalc.EXPECT().GetMaxDifficulty().Return(uint64(100))

	validator := NewValidator(mockCalc)

	mockBlock := mocks.NewMockBlock(ctrl)

	stats, err := validator.GetDifficultyStats(5, []interfaces.Block{mockBlock})
	require.NoError(t, err, "GetDifficultyStats failed")

	assert.False(t, stats.IsAdjustmentBlock, "Should not be an adjustment block when difficulty stays the same")
	assert.Equal(t, 1.0, stats.ChangeRatio, "Expected change ratio 1.0")
}

func TestGetDifficultyStatsZeroCurrentDifficulty(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCalc := mocks.NewMockDifficultyCalculator(ctrl)
	mockCalc.EXPECT().CalculateNextDifficulty(uint64(0), gomock.Any()).Return(uint64(1), nil)
	mockCalc.EXPECT().GetMinDifficulty().Return(uint64(1))
	mockCalc.EXPECT().GetMaxDifficulty().Return(uint64(100))

	validator := NewValidator(mockCalc)

	mockBlock := mocks.NewMockBlock(ctrl)

	stats, err := validator.GetDifficultyStats(0, []interfaces.Block{mockBlock})
	require.NoError(t, err, "GetDifficultyStats failed")

	assert.Equal(t, 1.0, stats.ChangeRatio, "Expected change ratio 1.0 for zero current difficulty")
}

func TestGetDifficultyStatsError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCalc := mocks.NewMockDifficultyCalculator(ctrl)
	mockCalc.EXPECT().CalculateNextDifficulty(uint64(5), gomock.Any()).Return(uint64(0), fmt.Errorf("calculation error"))

	validator := NewValidator(mockCalc)

	mockBlock := mocks.NewMockBlock(ctrl)

	_, err := validator.GetDifficultyStats(5, []interfaces.Block{mockBlock})

	assert.Error(t, err, "Expected error from GetDifficultyStats")
}

func TestValidateBlockDifficultyInvalidBlockDifficulty(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCalc := mocks.NewMockDifficultyCalculator(ctrl)
	mockCalc.EXPECT().ValidateDifficulty(uint64(10)).Return(fmt.Errorf("invalid difficulty"))

	validator := NewValidator(mockCalc)

	mockBlock := mocks.NewMockBlock(ctrl)
	mockBlock.EXPECT().GetDifficulty().Return(any(uint64(10)))

	err := validator.ValidateBlockDifficulty(mockBlock, nil)

	assert.Error(t, err, "Expected error for invalid block difficulty value")
}

func TestValidateBlockDifficultyPreviousBlockInvalidType(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCalc := mocks.NewMockDifficultyCalculator(ctrl)
	mockCalc.EXPECT().ValidateDifficulty(uint64(10)).Return(nil)

	validator := NewValidator(mockCalc)

	mockPrevBlock := mocks.NewMockBlock(ctrl)
	mockPrevBlock.EXPECT().GetDifficulty().Return(any("not-uint64"))

	mockBlock := mocks.NewMockBlock(ctrl)
	mockBlock.EXPECT().GetDifficulty().Return(any(uint64(10)))

	previousBlocks := []interfaces.Block{mockPrevBlock}

	err := validator.ValidateBlockDifficulty(mockBlock, previousBlocks)

	assert.Error(t, err, "Expected error for previous block with non-uint64 difficulty")
}

func TestDifficultyStatsStruct(t *testing.T) {
	stats := &DifficultyStats{
		CurrentDifficulty: 5,
		MinDifficulty:     1,
		MaxDifficulty:     100,
		NextDifficulty:    10,
		ChangeRatio:       2.0,
		IsAdjustmentBlock: true,
	}

	assert.Equal(t, uint64(5), stats.CurrentDifficulty, "CurrentDifficulty not set")
	assert.Equal(t, uint64(1), stats.MinDifficulty, "MinDifficulty not set")
	assert.Equal(t, uint64(100), stats.MaxDifficulty, "MaxDifficulty not set")
	assert.Equal(t, uint64(10), stats.NextDifficulty, "NextDifficulty not set")
	assert.Equal(t, 2.0, stats.ChangeRatio, "ChangeRatio not set")
	assert.True(t, stats.IsAdjustmentBlock, "IsAdjustmentBlock not set")
}

func TestValidatorIntegration(t *testing.T) {
	// Create real calculator for integration test
	config := &interfaces.DifficultyAdjustmentConfig{
		AdjustmentInterval:  10,
		TargetBlockTime:     10 * time.Second,
		MaxAdjustmentFactor: 4.0,
		MinDifficulty:       1,
		MaxDifficulty:       1000,
		LookbackWindow:      10,
	}

	calculator := NewAdjustableDifficultyCalculator(config)
	validator := NewValidator(calculator)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Create genesis block
	genesisBlock := mocks.NewMockBlock(ctrl)
	genesisBlock.EXPECT().GetDifficulty().Return(any(uint64(1))).AnyTimes()

	// Validate genesis block
	err := validator.ValidateBlockDifficulty(genesisBlock, nil)
	assert.NoError(t, err, "Genesis block validation failed")

	// Validate difficulty range
	err = validator.ValidateDifficultyRange(1)
	assert.NoError(t, err, "Difficulty range validation failed")

	err = validator.ValidateDifficultyRange(1001)
	assert.Error(t, err, "Expected error for difficulty above max")

	// Get stats
	stats, err := validator.GetDifficultyStats(1, []interfaces.Block{genesisBlock})
	require.NoError(t, err, "GetDifficultyStats failed")

	assert.Equal(t, uint64(1), stats.MinDifficulty, "Expected min difficulty 1")
	assert.Equal(t, uint64(1000), stats.MaxDifficulty, "Expected max difficulty 1000")
}
