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

func TestFixedDifficultyCalculator(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	difficulty := uint64(1000)
	targetBlockTime := 10 * time.Second
	calc := NewFixedDifficultyCalculator(difficulty, targetBlockTime)

	// Test algorithm name
	assert.Equal(t, AlgorithmFixed, calc.GetAlgorithmName(), "Algorithm name mismatch")

	// Test fixed difficulty calculation
	currentDiff := uint64(500) // Different from fixed difficulty
	blocks := []interfaces.Block{}

	newDiff, err := calc.CalculateNextDifficulty(currentDiff, blocks)
	require.NoError(t, err, "Fixed difficulty calculation failed")
	assert.Equal(t, difficulty, newDiff, "Fixed difficulty should always return same value")

	// Test min difficulty (same as fixed difficulty)
	assert.Equal(t, difficulty, calc.GetMinDifficulty(), "Min difficulty mismatch")

	// Test max difficulty (same as fixed difficulty)
	assert.Equal(t, difficulty, calc.GetMaxDifficulty(), "Max difficulty mismatch")

	// Test target block time
	assert.Equal(t, targetBlockTime, calc.GetTargetBlockTime(), "Target block time mismatch")

	// Test validate difficulty matching fixed value
	err = calc.ValidateDifficulty(difficulty)
	assert.NoError(t, err, "Should accept difficulty matching fixed value")

	// Test validate difficulty different from fixed value
	err = calc.ValidateDifficulty(500)
	assert.Error(t, err, "Should reject difficulty different from fixed value")
}

func TestAdjustableDifficultyCalculator(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	config := &interfaces.DifficultyAdjustmentConfig{
		TargetBlockTime:     10 * time.Second,
		AdjustmentInterval:  10,
		MinDifficulty:       100,
		MaxDifficulty:       100000,
		MaxAdjustmentFactor: 4.0,
		LookbackWindow:      10,
	}

	calc := NewAdjustableDifficultyCalculator(config)

	// Test algorithm name
	assert.Equal(t, AlgorithmAdjustable, calc.GetAlgorithmName(), "Algorithm name mismatch")

	// Test target block time
	assert.Equal(t, config.TargetBlockTime, calc.GetTargetBlockTime(), "Target block time mismatch")

	// Test no adjustment with empty blocks
	currentDiff := uint64(1000)
	blocks := []interfaces.Block{}

	newDiff, err := calc.CalculateNextDifficulty(currentDiff, blocks)
	require.NoError(t, err, "Calculation failed")
	assert.Equal(t, currentDiff, newDiff, "Should not adjust with no blocks")

	// Test difficulty increase when blocks are too fast
	blocks = createMockBlocks(ctrl, 10, 5*time.Second) // Blocks every 5s (faster than 10s target)

	newDiff, err = calc.CalculateNextDifficulty(currentDiff, blocks)
	require.NoError(t, err, "Calculation failed")
	assert.Greater(t, newDiff, currentDiff, "Difficulty should increase when blocks are too fast")

	// Test difficulty decrease when blocks are too slow
	blocks = createMockBlocks(ctrl, 10, 20*time.Second) // Blocks every 20s (slower than 10s target)

	newDiff, err = calc.CalculateNextDifficulty(currentDiff, blocks)
	require.NoError(t, err, "Calculation failed")
	assert.Less(t, newDiff, currentDiff, "Difficulty should decrease when blocks are too slow")

	// Test max adjustment factor is respected
	blocks = createMockBlocks(ctrl, 10, 1*time.Second) // Very fast blocks

	newDiff, err = calc.CalculateNextDifficulty(currentDiff, blocks)
	require.NoError(t, err, "Calculation failed")

	maxAllowed := uint64(float64(currentDiff) * config.MaxAdjustmentFactor)
	assert.LessOrEqual(t, newDiff, maxAllowed, "Difficulty should not exceed max adjustment factor")

	// Test estimate returns same value
	estimated := calc.EstimateNextDifficulty(currentDiff, blocks)
	calculated, err := calc.CalculateNextDifficulty(currentDiff, blocks)
	require.NoError(t, err, "Calculation failed")
	assert.Equal(t, calculated, estimated, "Estimate should match calculated value")
}

func TestBitcoinStyleCalculator(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	minDifficulty := uint64(1)
	maxDifficulty := uint64(1 << 62)
	calc := NewBitcoinStyleCalculator(minDifficulty, maxDifficulty)

	// Test algorithm name
	assert.Equal(t, AlgorithmBitcoin, calc.GetAlgorithmName(), "Algorithm name mismatch")

	// Test no adjustment with insufficient blocks
	currentDiff := uint64(1000000)
	blocks := createMockBlocks(ctrl, 100, 10*time.Minute)

	newDiff, err := calc.CalculateNextDifficulty(currentDiff, blocks)
	require.NoError(t, err, "Calculation failed")
	assert.Equal(t, currentDiff, newDiff, "Should not adjust with insufficient blocks")

	// Test adjustment at interval boundary
	blocks = createMockBlocks(ctrl, 2016, 10*time.Minute)

	newDiff, err = calc.CalculateNextDifficulty(currentDiff, blocks)
	require.NoError(t, err, "Calculation failed")

	// Since blocks are at target time, difficulty should stay roughly the same
	diffRatio := float64(newDiff) / float64(currentDiff)
	assert.InDelta(t, 1.0, diffRatio, 0.1, "Difficulty should stay roughly the same at target block time")

	// Test difficulty increase with fast blocks
	blocks = createMockBlocks(ctrl, 2016, 5*time.Minute)

	newDiff, err = calc.CalculateNextDifficulty(currentDiff, blocks)
	require.NoError(t, err, "Calculation failed")
	assert.Greater(t, newDiff, currentDiff, "Difficulty should increase with fast blocks")

	// Test 4x max adjustment limit
	blocks = createMockBlocks(ctrl, 2016, 1*time.Minute) // 10x faster

	newDiff, err = calc.CalculateNextDifficulty(currentDiff, blocks)
	require.NoError(t, err, "Calculation failed")

	maxAllowed := currentDiff * 4
	assert.LessOrEqual(t, newDiff, maxAllowed, "Difficulty should respect 4x max adjustment")
}

// Helper function to create mock blocks
func createMockBlocks(ctrl *gomock.Controller, count int, interval time.Duration) []interfaces.Block {
	blocks := make([]interfaces.Block, count)
	baseTime := time.Unix(1700000000, 0)

	for i := 0; i < count; i++ {
		mockBlock := mocks.NewMockBlock(ctrl)
		timestamp := baseTime.Add(time.Duration(i) * interval)

		mockBlock.EXPECT().GetTimestamp().Return(timestamp).AnyTimes()
		mockBlock.EXPECT().GetIndex().Return(uint64(i)).AnyTimes()

		blocks[i] = mockBlock
	}

	return blocks
}

func TestDifficultyBoundaries(t *testing.T) {
	config := &interfaces.DifficultyAdjustmentConfig{
		TargetBlockTime:     10 * time.Second,
		AdjustmentInterval:  10,
		MinDifficulty:       100,
		MaxDifficulty:       10000,
		MaxAdjustmentFactor: 4.0,
		LookbackWindow:      10,
	}

	calc := NewAdjustableDifficultyCalculator(config)

	// Test difficulty validation
	testCases := []struct {
		name        string
		input       uint64
		shouldError bool
	}{
		{"below min", 50, true},
		{"at min", 100, false},
		{"normal", 1000, false},
		{"at max", 10000, false},
		{"above max", 20000, true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := calc.ValidateDifficulty(tc.input)
			if tc.shouldError {
				assert.Error(t, err, "Expected error for difficulty %d", tc.input)
			} else {
				assert.NoError(t, err, "Unexpected error for difficulty %d", tc.input)
			}
		})
	}
}
