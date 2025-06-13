package difficulty

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/zde37/forge/interfaces"
	"github.com/zde37/forge/mocks"
	"go.uber.org/mock/gomock"
)

func TestNewAdaptiveDifficultyCalculator(t *testing.T) {
	config := &interfaces.DifficultyAdjustmentConfig{
		AdjustmentInterval:  10,
		TargetBlockTime:     10 * time.Second,
		MaxAdjustmentFactor: 4.0,
		MinDifficulty:       1,
		MaxDifficulty:       1000,
		LookbackWindow:      10,
	}

	calculator := NewAdaptiveDifficultyCalculator(config)
	require.NotNil(t, calculator, "NewAdaptiveDifficultyCalculator returned nil")

	assert.Equal(t, config, calculator.config, "Config not set correctly")
	assert.Equal(t, AlgorithmAdaptive, calculator.algorithmName, "Algorithm name mismatch")
	assert.True(t, calculator.emergencyAdjustment, "Emergency adjustment should be enabled by default")
	assert.Equal(t, 10.0, calculator.emergencyThreshold, "Emergency threshold mismatch")
}

func TestAdaptiveCalculateNextDifficultyNoBlocks(t *testing.T) {
	config := &interfaces.DifficultyAdjustmentConfig{
		AdjustmentInterval:  10,
		TargetBlockTime:     10 * time.Second,
		MaxAdjustmentFactor: 4.0,
		MinDifficulty:       1,
		MaxDifficulty:       1000,
		LookbackWindow:      10,
	}

	calculator := NewAdaptiveDifficultyCalculator(config)

	difficulty, err := calculator.CalculateNextDifficulty(5, nil)
	require.NoError(t, err, "CalculateNextDifficulty failed")
	assert.Equal(t, uint64(5), difficulty, "Expected difficulty 5 with no blocks")
}

func TestAdaptiveCalculateNextDifficultyNormalAdjustment(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	config := &interfaces.DifficultyAdjustmentConfig{
		AdjustmentInterval:  2,
		TargetBlockTime:     10 * time.Second,
		MaxAdjustmentFactor: 4.0,
		MinDifficulty:       1,
		MaxDifficulty:       1000,
		LookbackWindow:      2,
	}

	calculator := NewAdaptiveDifficultyCalculator(config)

	// Create blocks with timestamps
	now := time.Now()

	block1 := mocks.NewMockBlock(ctrl)
	block1.EXPECT().GetTimestamp().Return(now).AnyTimes()

	// Second block 5 seconds later (half the target time)
	block2 := mocks.NewMockBlock(ctrl)
	block2.EXPECT().GetTimestamp().Return(now.Add(5 * time.Second)).AnyTimes()

	blocks := []interfaces.Block{block1, block2}

	difficulty, err := calculator.CalculateNextDifficulty(10, blocks)
	require.NoError(t, err, "CalculateNextDifficulty failed")

	// Blocks are coming faster, difficulty should increase
	assert.Greater(t, difficulty, uint64(10), "Expected difficulty to increase from 10")
}

func TestAdaptiveCalculateNextDifficultyNotAtInterval(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	config := &interfaces.DifficultyAdjustmentConfig{
		AdjustmentInterval:  10,
		TargetBlockTime:     10 * time.Second,
		MaxAdjustmentFactor: 4.0,
		MinDifficulty:       1,
		MaxDifficulty:       1000,
		LookbackWindow:      10,
	}

	calculator := NewAdaptiveDifficultyCalculator(config)

	block := mocks.NewMockBlock(ctrl)
	blocks := []interfaces.Block{block, block, block} // 3 blocks, not at interval

	difficulty, err := calculator.CalculateNextDifficulty(10, blocks)
	require.NoError(t, err, "CalculateNextDifficulty failed")
	assert.Equal(t, uint64(10), difficulty, "Expected difficulty unchanged at 10")
}

func TestAdaptiveEmergencyAdjustment(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	config := &interfaces.DifficultyAdjustmentConfig{
		AdjustmentInterval:  100,
		TargetBlockTime:     10 * time.Second,
		MaxAdjustmentFactor: 4.0,
		MinDifficulty:       1,
		MaxDifficulty:       100000,
		LookbackWindow:      100,
	}

	calculator := NewAdaptiveDifficultyCalculator(config)

	now := time.Now()

	// Create 20 blocks with very fast timestamps (triggering emergency)
	blocks := make([]interfaces.Block, 20)
	for i := 0; i < 20; i++ {
		block := mocks.NewMockBlock(ctrl)
		// Blocks coming 100x faster than target (0.1 seconds instead of 10)
		block.EXPECT().GetTimestamp().Return(now.Add(time.Duration(i) * 100 * time.Millisecond)).AnyTimes()
		blocks[i] = block
	}

	difficulty, err := calculator.CalculateNextDifficulty(10, blocks)
	require.NoError(t, err, "CalculateNextDifficulty failed")

	// Emergency adjustment should trigger and increase difficulty significantly
	assert.Greater(t, difficulty, uint64(10), "Expected emergency adjustment to increase difficulty from 10")
}

func TestAdaptiveSetEmergencyAdjustment(t *testing.T) {
	config := &interfaces.DifficultyAdjustmentConfig{
		AdjustmentInterval:  10,
		TargetBlockTime:     10 * time.Second,
		MaxAdjustmentFactor: 4.0,
		MinDifficulty:       1,
		MaxDifficulty:       1000,
		LookbackWindow:      10,
	}

	calculator := NewAdaptiveDifficultyCalculator(config)
	assert.True(t, calculator.emergencyAdjustment, "Emergency adjustment should be enabled by default")

	calculator.SetEmergencyAdjustment(false)
	assert.False(t, calculator.emergencyAdjustment, "Emergency adjustment should be disabled")

	calculator.SetEmergencyAdjustment(true)
	assert.True(t, calculator.emergencyAdjustment, "Emergency adjustment should be enabled")
}

func TestAdaptiveSetEmergencyThreshold(t *testing.T) {
	config := &interfaces.DifficultyAdjustmentConfig{
		AdjustmentInterval:  10,
		TargetBlockTime:     10 * time.Second,
		MaxAdjustmentFactor: 4.0,
		MinDifficulty:       1,
		MaxDifficulty:       1000,
		LookbackWindow:      10,
	}

	calculator := NewAdaptiveDifficultyCalculator(config)
	assert.Equal(t, 10.0, calculator.emergencyThreshold, "Expected default threshold 10.0")

	calculator.SetEmergencyThreshold(20.0)
	assert.Equal(t, 20.0, calculator.emergencyThreshold, "Expected threshold 20.0")
}

func TestAdaptiveGetMinDifficulty(t *testing.T) {
	config := &interfaces.DifficultyAdjustmentConfig{
		AdjustmentInterval:  10,
		TargetBlockTime:     10 * time.Second,
		MaxAdjustmentFactor: 4.0,
		MinDifficulty:       5,
		MaxDifficulty:       1000,
		LookbackWindow:      10,
	}

	calculator := NewAdaptiveDifficultyCalculator(config)
	assert.Equal(t, uint64(5), calculator.GetMinDifficulty(), "Expected min difficulty 5")
}

func TestAdaptiveGetMaxDifficulty(t *testing.T) {
	config := &interfaces.DifficultyAdjustmentConfig{
		AdjustmentInterval:  10,
		TargetBlockTime:     10 * time.Second,
		MaxAdjustmentFactor: 4.0,
		MinDifficulty:       1,
		MaxDifficulty:       9999,
		LookbackWindow:      10,
	}

	calculator := NewAdaptiveDifficultyCalculator(config)
	assert.Equal(t, uint64(9999), calculator.GetMaxDifficulty(), "Expected max difficulty 9999")
}

func TestAdaptiveValidateDifficulty(t *testing.T) {
	config := &interfaces.DifficultyAdjustmentConfig{
		AdjustmentInterval:  10,
		TargetBlockTime:     10 * time.Second,
		MaxAdjustmentFactor: 4.0,
		MinDifficulty:       1,
		MaxDifficulty:       1000,
		LookbackWindow:      10,
	}

	calculator := NewAdaptiveDifficultyCalculator(config)

	err := calculator.ValidateDifficulty(500)
	assert.NoError(t, err, "ValidateDifficulty failed for valid difficulty")
}

func TestAdaptiveValidateDifficultyBelowMin(t *testing.T) {
	config := &interfaces.DifficultyAdjustmentConfig{
		AdjustmentInterval:  10,
		TargetBlockTime:     10 * time.Second,
		MaxAdjustmentFactor: 4.0,
		MinDifficulty:       10,
		MaxDifficulty:       1000,
		LookbackWindow:      10,
	}

	calculator := NewAdaptiveDifficultyCalculator(config)

	err := calculator.ValidateDifficulty(5)
	assert.Error(t, err, "Expected error for difficulty below minimum")
}

func TestAdaptiveValidateDifficultyAboveMax(t *testing.T) {
	config := &interfaces.DifficultyAdjustmentConfig{
		AdjustmentInterval:  10,
		TargetBlockTime:     10 * time.Second,
		MaxAdjustmentFactor: 4.0,
		MinDifficulty:       1,
		MaxDifficulty:       1000,
		LookbackWindow:      10,
	}

	calculator := NewAdaptiveDifficultyCalculator(config)

	err := calculator.ValidateDifficulty(1500)
	assert.Error(t, err, "Expected error for difficulty above maximum")
}

func TestAdaptiveGetAlgorithmName(t *testing.T) {
	config := &interfaces.DifficultyAdjustmentConfig{
		AdjustmentInterval:  10,
		TargetBlockTime:     10 * time.Second,
		MaxAdjustmentFactor: 4.0,
		MinDifficulty:       1,
		MaxDifficulty:       1000,
		LookbackWindow:      10,
	}

	calculator := NewAdaptiveDifficultyCalculator(config)
	assert.Equal(t, AlgorithmAdaptive, calculator.GetAlgorithmName(), "Algorithm name mismatch")
}

func TestAdaptiveGetTargetBlockTime(t *testing.T) {
	targetTime := 15 * time.Second

	config := &interfaces.DifficultyAdjustmentConfig{
		AdjustmentInterval:  10,
		TargetBlockTime:     targetTime,
		MaxAdjustmentFactor: 4.0,
		MinDifficulty:       1,
		MaxDifficulty:       1000,
		LookbackWindow:      10,
	}

	calculator := NewAdaptiveDifficultyCalculator(config)
	assert.Equal(t, targetTime, calculator.GetTargetBlockTime(), "Target block time mismatch")
}

func TestAdaptiveEstimateNextDifficulty(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	config := &interfaces.DifficultyAdjustmentConfig{
		AdjustmentInterval:  2,
		TargetBlockTime:     10 * time.Second,
		MaxAdjustmentFactor: 4.0,
		MinDifficulty:       1,
		MaxDifficulty:       1000,
		LookbackWindow:      2,
	}

	calculator := NewAdaptiveDifficultyCalculator(config)

	now := time.Now()

	block1 := mocks.NewMockBlock(ctrl)
	block1.EXPECT().GetTimestamp().Return(now).AnyTimes()

	block2 := mocks.NewMockBlock(ctrl)
	block2.EXPECT().GetTimestamp().Return(now.Add(10 * time.Second)).AnyTimes()

	blocks := []interfaces.Block{block1, block2}

	estimate := calculator.EstimateNextDifficulty(10, blocks)

	// Estimate should return a valid difficulty
	assert.GreaterOrEqual(t, estimate, calculator.GetMinDifficulty(), "Estimate below minimum difficulty")
	assert.LessOrEqual(t, estimate, calculator.GetMaxDifficulty(), "Estimate above maximum difficulty")
}

func TestAdaptiveEmergencyAdjustmentBoundsCheck(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	config := &interfaces.DifficultyAdjustmentConfig{
		AdjustmentInterval:  100,
		TargetBlockTime:     10 * time.Second,
		MaxAdjustmentFactor: 4.0,
		MinDifficulty:       1,
		MaxDifficulty:       100,
		LookbackWindow:      100,
	}

	calculator := NewAdaptiveDifficultyCalculator(config)

	now := time.Now()

	// Create blocks with very fast timestamps
	blocks := make([]interfaces.Block, 20)
	for i := 0; i < 20; i++ {
		block := mocks.NewMockBlock(ctrl)
		block.EXPECT().GetTimestamp().Return(now.Add(time.Duration(i) * 10 * time.Millisecond)).AnyTimes()
		blocks[i] = block
	}

	difficulty, err := calculator.CalculateNextDifficulty(10, blocks)
	require.NoError(t, err, "CalculateNextDifficulty failed")

	// Even with emergency adjustment, should not exceed max
	assert.LessOrEqual(t, difficulty, calculator.GetMaxDifficulty(), "Difficulty exceeds maximum")

	// Should not go below min
	assert.GreaterOrEqual(t, difficulty, calculator.GetMinDifficulty(), "Difficulty below minimum")
}

func TestAdaptiveShouldTriggerEmergencyAdjustment(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	config := &interfaces.DifficultyAdjustmentConfig{
		AdjustmentInterval:  100,
		TargetBlockTime:     10 * time.Second,
		MaxAdjustmentFactor: 4.0,
		MinDifficulty:       1,
		MaxDifficulty:       100000,
		LookbackWindow:      100,
	}

	calculator := NewAdaptiveDifficultyCalculator(config)

	now := time.Now()

	// Create blocks with very fast timestamps (100x faster)
	blocks := make([]interfaces.Block, 20)
	for i := 0; i < 20; i++ {
		block := mocks.NewMockBlock(ctrl)
		block.EXPECT().GetTimestamp().Return(now.Add(time.Duration(i) * 100 * time.Millisecond)).AnyTimes()
		blocks[i] = block
	}

	shouldTrigger := calculator.shouldTriggerEmergencyAdjustment(blocks)
	assert.True(t, shouldTrigger, "Should trigger emergency adjustment for very fast blocks")
}

func TestAdaptiveShouldNotTriggerEmergencyWithFewBlocks(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	config := &interfaces.DifficultyAdjustmentConfig{
		AdjustmentInterval:  100,
		TargetBlockTime:     10 * time.Second,
		MaxAdjustmentFactor: 4.0,
		MinDifficulty:       1,
		MaxDifficulty:       100000,
		LookbackWindow:      100,
	}

	calculator := NewAdaptiveDifficultyCalculator(config)

	now := time.Now()

	// Only 5 blocks (less than required 10)
	blocks := make([]interfaces.Block, 5)
	for i := 0; i < 5; i++ {
		block := mocks.NewMockBlock(ctrl)
		block.EXPECT().GetTimestamp().Return(now.Add(time.Duration(i) * time.Second)).AnyTimes()
		blocks[i] = block
	}

	shouldTrigger := calculator.shouldTriggerEmergencyAdjustment(blocks)
	assert.False(t, shouldTrigger, "Should not trigger emergency adjustment with too few blocks")
}

func TestAdaptiveCalculateAverageBlockTime(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	config := &interfaces.DifficultyAdjustmentConfig{
		AdjustmentInterval:  10,
		TargetBlockTime:     10 * time.Second,
		MaxAdjustmentFactor: 4.0,
		MinDifficulty:       1,
		MaxDifficulty:       1000,
		LookbackWindow:      10,
	}

	calculator := NewAdaptiveDifficultyCalculator(config)

	now := time.Now()

	blocks := make([]interfaces.Block, 5)
	for i := 0; i < 5; i++ {
		block := mocks.NewMockBlock(ctrl)
		// 10 seconds between each block
		block.EXPECT().GetTimestamp().Return(now.Add(time.Duration(i) * 10 * time.Second)).AnyTimes()
		blocks[i] = block
	}

	avgTime := calculator.calculateAverageBlockTime(blocks)

	expectedAvg := 10 * time.Second
	assert.Equal(t, expectedAvg, avgTime, "Average block time mismatch")
}

func TestAdaptiveCalculateAverageBlockTimeWithOneBlock(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	config := &interfaces.DifficultyAdjustmentConfig{
		AdjustmentInterval:  10,
		TargetBlockTime:     10 * time.Second,
		MaxAdjustmentFactor: 4.0,
		MinDifficulty:       1,
		MaxDifficulty:       1000,
		LookbackWindow:      10,
	}

	calculator := NewAdaptiveDifficultyCalculator(config)

	block := mocks.NewMockBlock(ctrl)

	avgTime := calculator.calculateAverageBlockTime([]interfaces.Block{block})
	assert.Equal(t, time.Duration(0), avgTime, "Expected 0 average time with one block")
}

func TestAdaptiveGetLookbackBlocks(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	config := &interfaces.DifficultyAdjustmentConfig{
		AdjustmentInterval:  10,
		TargetBlockTime:     10 * time.Second,
		MaxAdjustmentFactor: 4.0,
		MinDifficulty:       1,
		MaxDifficulty:       1000,
		LookbackWindow:      3,
	}

	calculator := NewAdaptiveDifficultyCalculator(config)

	blocks := make([]interfaces.Block, 10)
	for i := 0; i < 10; i++ {
		blocks[i] = mocks.NewMockBlock(ctrl)
	}

	lookback := calculator.getLookbackBlocks(blocks)
	assert.Len(t, lookback, 3, "Expected 3 lookback blocks")

	// Should return last 3 blocks
	assert.Equal(t, blocks[7], lookback[0], "Lookback should start from correct position")
}

func TestAdaptiveGetLookbackBlocksAllBlocks(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	config := &interfaces.DifficultyAdjustmentConfig{
		AdjustmentInterval:  10,
		TargetBlockTime:     10 * time.Second,
		MaxAdjustmentFactor: 4.0,
		MinDifficulty:       1,
		MaxDifficulty:       1000,
		LookbackWindow:      0, // 0 means use all blocks
	}

	calculator := NewAdaptiveDifficultyCalculator(config)

	blocks := make([]interfaces.Block, 10)
	for i := 0; i < 10; i++ {
		blocks[i] = mocks.NewMockBlock(ctrl)
	}

	lookback := calculator.getLookbackBlocks(blocks)
	assert.Len(t, lookback, 10, "Expected all 10 blocks")
}

func TestAdaptiveNormalAdjustmentMinMaxBounds(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	config := &interfaces.DifficultyAdjustmentConfig{
		AdjustmentInterval:  2,
		TargetBlockTime:     10 * time.Second,
		MaxAdjustmentFactor: 100.0, // Very high factor
		MinDifficulty:       5,
		MaxDifficulty:       50,
		LookbackWindow:      2,
	}

	calculator := NewAdaptiveDifficultyCalculator(config)

	now := time.Now()

	// Very fast blocks that would increase difficulty beyond max
	block1 := mocks.NewMockBlock(ctrl)
	block1.EXPECT().GetTimestamp().Return(now).AnyTimes()

	block2 := mocks.NewMockBlock(ctrl)
	block2.EXPECT().GetTimestamp().Return(now.Add(100 * time.Millisecond)).AnyTimes()

	blocks := []interfaces.Block{block1, block2}

	difficulty, err := calculator.CalculateNextDifficulty(10, blocks)
	require.NoError(t, err, "CalculateNextDifficulty failed")

	// Should be capped at max difficulty
	assert.LessOrEqual(t, difficulty, config.MaxDifficulty, "Difficulty exceeds max")
	assert.GreaterOrEqual(t, difficulty, config.MinDifficulty, "Difficulty below min")
}
