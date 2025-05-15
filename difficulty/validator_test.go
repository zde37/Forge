package difficulty

import (
	"fmt"
	"testing"
	"time"

	"github.com/zde37/forge/interfaces"
	"github.com/zde37/forge/mocks"
	"go.uber.org/mock/gomock"
)

func TestNewValidator(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCalc := mocks.NewMockDifficultyCalculator(ctrl)

	validator := NewValidator(mockCalc)

	if validator == nil {
		t.Fatal("NewValidator returned nil")
	}

	if validator.calculator != mockCalc {
		t.Error("Calculator not set correctly")
	}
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

	if err != nil {
		t.Errorf("ValidateBlockDifficulty failed for genesis block: %v", err)
	}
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

	if err == nil {
		t.Error("Expected error for genesis block with wrong difficulty")
	}
}

func TestValidateBlockDifficultyNilBlock(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCalc := mocks.NewMockDifficultyCalculator(ctrl)

	validator := NewValidator(mockCalc)

	err := validator.ValidateBlockDifficulty(nil, nil)

	if err == nil {
		t.Error("Expected error for nil block")
	}
}

func TestValidateBlockDifficultyInvalidType(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCalc := mocks.NewMockDifficultyCalculator(ctrl)

	validator := NewValidator(mockCalc)

	mockBlock := mocks.NewMockBlock(ctrl)
	mockBlock.EXPECT().GetDifficulty().Return(any("not-a-uint64"))

	err := validator.ValidateBlockDifficulty(mockBlock, nil)

	if err == nil {
		t.Error("Expected error for non-uint64 difficulty")
	}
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

	if err != nil {
		t.Errorf("ValidateBlockDifficulty failed: %v", err)
	}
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

	if err == nil {
		t.Error("Expected error for incorrect difficulty")
	}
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

	if err == nil {
		t.Error("Expected error from difficulty calculation")
	}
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

	if err != nil {
		t.Errorf("ValidateDifficultyTransition failed: %v", err)
	}
}

func TestValidateDifficultyTransitionInvalidOld(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCalc := mocks.NewMockDifficultyCalculator(ctrl)
	mockCalc.EXPECT().ValidateDifficulty(uint64(5)).Return(fmt.Errorf("invalid difficulty"))

	validator := NewValidator(mockCalc)

	err := validator.ValidateDifficultyTransition(5, 10, nil)

	if err == nil {
		t.Error("Expected error for invalid old difficulty")
	}
}

func TestValidateDifficultyTransitionInvalidNew(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCalc := mocks.NewMockDifficultyCalculator(ctrl)
	mockCalc.EXPECT().ValidateDifficulty(uint64(5)).Return(nil)
	mockCalc.EXPECT().ValidateDifficulty(uint64(10)).Return(fmt.Errorf("invalid difficulty"))

	validator := NewValidator(mockCalc)

	err := validator.ValidateDifficultyTransition(5, 10, nil)

	if err == nil {
		t.Error("Expected error for invalid new difficulty")
	}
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

	if err == nil {
		t.Error("Expected error for incorrect difficulty transition")
	}
}

func TestValidateDifficultyRange(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCalc := mocks.NewMockDifficultyCalculator(ctrl)
	mockCalc.EXPECT().ValidateDifficulty(uint64(10)).Return(nil)

	validator := NewValidator(mockCalc)

	err := validator.ValidateDifficultyRange(10)

	if err != nil {
		t.Errorf("ValidateDifficultyRange failed: %v", err)
	}
}

func TestValidateDifficultyRangeInvalid(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCalc := mocks.NewMockDifficultyCalculator(ctrl)
	mockCalc.EXPECT().ValidateDifficulty(uint64(10)).Return(fmt.Errorf("out of range"))

	validator := NewValidator(mockCalc)

	err := validator.ValidateDifficultyRange(10)

	if err == nil {
		t.Error("Expected error for out of range difficulty")
	}
}

func TestGetExpectedDifficulty(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCalc := mocks.NewMockDifficultyCalculator(ctrl)
	mockCalc.EXPECT().CalculateNextDifficulty(uint64(5), gomock.Any()).Return(uint64(10), nil)

	validator := NewValidator(mockCalc)

	mockBlock := mocks.NewMockBlock(ctrl)

	difficulty, err := validator.GetExpectedDifficulty(5, []interfaces.Block{mockBlock})

	if err != nil {
		t.Errorf("GetExpectedDifficulty failed: %v", err)
	}

	if difficulty != 10 {
		t.Errorf("Expected difficulty 10, got %d", difficulty)
	}
}

func TestGetExpectedDifficultyError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCalc := mocks.NewMockDifficultyCalculator(ctrl)
	mockCalc.EXPECT().CalculateNextDifficulty(uint64(5), gomock.Any()).Return(uint64(0), fmt.Errorf("calculation error"))

	validator := NewValidator(mockCalc)

	mockBlock := mocks.NewMockBlock(ctrl)

	_, err := validator.GetExpectedDifficulty(5, []interfaces.Block{mockBlock})

	if err == nil {
		t.Error("Expected error from GetExpectedDifficulty")
	}
}

func TestEstimateDifficulty(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCalc := mocks.NewMockDifficultyCalculator(ctrl)
	mockCalc.EXPECT().EstimateNextDifficulty(uint64(5), gomock.Any()).Return(uint64(10))

	validator := NewValidator(mockCalc)

	mockBlock := mocks.NewMockBlock(ctrl)

	difficulty := validator.EstimateDifficulty(5, []interfaces.Block{mockBlock})

	if difficulty != 10 {
		t.Errorf("Expected estimated difficulty 10, got %d", difficulty)
	}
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

	if err != nil {
		t.Errorf("GetDifficultyStats failed: %v", err)
	}

	if stats == nil {
		t.Fatal("Stats should not be nil")
	}

	if stats.CurrentDifficulty != 5 {
		t.Errorf("Expected current difficulty 5, got %d", stats.CurrentDifficulty)
	}

	if stats.NextDifficulty != 10 {
		t.Errorf("Expected next difficulty 10, got %d", stats.NextDifficulty)
	}

	if stats.MinDifficulty != 1 {
		t.Errorf("Expected min difficulty 1, got %d", stats.MinDifficulty)
	}

	if stats.MaxDifficulty != 100 {
		t.Errorf("Expected max difficulty 100, got %d", stats.MaxDifficulty)
	}

	expectedRatio := float64(10) / float64(5)
	if stats.ChangeRatio != expectedRatio {
		t.Errorf("Expected change ratio %f, got %f", expectedRatio, stats.ChangeRatio)
	}

	if !stats.IsAdjustmentBlock {
		t.Error("Should be an adjustment block when difficulty changes")
	}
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

	if err != nil {
		t.Errorf("GetDifficultyStats failed: %v", err)
	}

	if stats.IsAdjustmentBlock {
		t.Error("Should not be an adjustment block when difficulty stays the same")
	}

	if stats.ChangeRatio != 1.0 {
		t.Errorf("Expected change ratio 1.0, got %f", stats.ChangeRatio)
	}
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

	if err != nil {
		t.Errorf("GetDifficultyStats failed: %v", err)
	}

	if stats.ChangeRatio != 1.0 {
		t.Errorf("Expected change ratio 1.0 for zero current difficulty, got %f", stats.ChangeRatio)
	}
}

func TestGetDifficultyStatsError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockCalc := mocks.NewMockDifficultyCalculator(ctrl)
	mockCalc.EXPECT().CalculateNextDifficulty(uint64(5), gomock.Any()).Return(uint64(0), fmt.Errorf("calculation error"))

	validator := NewValidator(mockCalc)

	mockBlock := mocks.NewMockBlock(ctrl)

	_, err := validator.GetDifficultyStats(5, []interfaces.Block{mockBlock})

	if err == nil {
		t.Error("Expected error from GetDifficultyStats")
	}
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

	if err == nil {
		t.Error("Expected error for invalid block difficulty value")
	}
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

	if err == nil {
		t.Error("Expected error for previous block with non-uint64 difficulty")
	}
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

	if stats.CurrentDifficulty != 5 {
		t.Error("CurrentDifficulty not set")
	}

	if stats.MinDifficulty != 1 {
		t.Error("MinDifficulty not set")
	}

	if stats.MaxDifficulty != 100 {
		t.Error("MaxDifficulty not set")
	}

	if stats.NextDifficulty != 10 {
		t.Error("NextDifficulty not set")
	}

	if stats.ChangeRatio != 2.0 {
		t.Error("ChangeRatio not set")
	}

	if !stats.IsAdjustmentBlock {
		t.Error("IsAdjustmentBlock not set")
	}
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
	if err != nil {
		t.Errorf("Genesis block validation failed: %v", err)
	}

	// Validate difficulty range
	err = validator.ValidateDifficultyRange(1)
	if err != nil {
		t.Errorf("Difficulty range validation failed: %v", err)
	}

	err = validator.ValidateDifficultyRange(1001)
	if err == nil {
		t.Error("Expected error for difficulty above max")
	}

	// Get stats
	stats, err := validator.GetDifficultyStats(1, []interfaces.Block{genesisBlock})
	if err != nil {
		t.Errorf("GetDifficultyStats failed: %v", err)
	}

	if stats.MinDifficulty != 1 {
		t.Errorf("Expected min difficulty 1, got %d", stats.MinDifficulty)
	}

	if stats.MaxDifficulty != 1000 {
		t.Errorf("Expected max difficulty 1000, got %d", stats.MaxDifficulty)
	}
}
