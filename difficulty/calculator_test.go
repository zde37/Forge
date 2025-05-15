package difficulty

import (
	"testing"
	"time"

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
	if calc.GetAlgorithmName() != AlgorithmFixed {
		t.Errorf("Expected algorithm %s, got %s", AlgorithmFixed, calc.GetAlgorithmName())
	}

	// Test fixed difficulty calculation
	currentDiff := uint64(500) // Different from fixed difficulty
	blocks := []interfaces.Block{}

	newDiff, err := calc.CalculateNextDifficulty(currentDiff, blocks)
	if err != nil {
		t.Fatalf("Fixed difficulty calculation failed: %v", err)
	}

	if newDiff != difficulty {
		t.Errorf("Fixed difficulty should always return same value: expected %d, got %d", difficulty, newDiff)
	}

	// Test min difficulty (same as fixed difficulty)
	if calc.GetMinDifficulty() != difficulty {
		t.Errorf("Expected min difficulty %d, got %d", difficulty, calc.GetMinDifficulty())
	}

	// Test max difficulty (same as fixed difficulty)
	if calc.GetMaxDifficulty() != difficulty {
		t.Errorf("Expected max difficulty %d, got %d", difficulty, calc.GetMaxDifficulty())
	}

	// Test target block time
	if calc.GetTargetBlockTime() != targetBlockTime {
		t.Errorf("Expected target block time %v, got %v", targetBlockTime, calc.GetTargetBlockTime())
	}

	// Test validate difficulty matching fixed value
	if err := calc.ValidateDifficulty(difficulty); err != nil {
		t.Errorf("Should accept difficulty matching fixed value: %v", err)
	}

	// Test validate difficulty different from fixed value
	if err := calc.ValidateDifficulty(500); err == nil {
		t.Error("Should reject difficulty different from fixed value")
	}
}

func TestAdjustableDifficultyCalculator(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	config := &interfaces.DifficultyAdjustmentConfig{
		TargetBlockTime:        10 * time.Second,
		AdjustmentInterval:     10,
		MinDifficulty:          100,
		MaxDifficulty:          100000,
		MaxAdjustmentFactor:    4.0,
		LookbackWindow:         10,
	}

	calc := NewAdjustableDifficultyCalculator(config)

	// Test algorithm name
	if calc.GetAlgorithmName() != AlgorithmAdjustable {
		t.Errorf("Expected algorithm %s, got %s", AlgorithmAdjustable, calc.GetAlgorithmName())
	}

	// Test target block time
	if calc.GetTargetBlockTime() != config.TargetBlockTime {
		t.Errorf("Expected target block time %v, got %v", config.TargetBlockTime, calc.GetTargetBlockTime())
	}

	// Test no adjustment with empty blocks
	currentDiff := uint64(1000)
	blocks := []interfaces.Block{}

	newDiff, err := calc.CalculateNextDifficulty(currentDiff, blocks)
	if err != nil {
		t.Fatalf("Calculation failed: %v", err)
	}

	if newDiff != currentDiff {
		t.Errorf("Should not adjust with no blocks: expected %d, got %d", currentDiff, newDiff)
	}

	// Test difficulty increase when blocks are too fast
	blocks = createMockBlocks(ctrl, 10, 5*time.Second) // Blocks every 5s (faster than 10s target)

	newDiff, err = calc.CalculateNextDifficulty(currentDiff, blocks)
	if err != nil {
		t.Fatalf("Calculation failed: %v", err)
	}

	if newDiff <= currentDiff {
		t.Errorf("Difficulty should increase when blocks are too fast: expected > %d, got %d", currentDiff, newDiff)
	}

	// Test difficulty decrease when blocks are too slow
	blocks = createMockBlocks(ctrl, 10, 20*time.Second) // Blocks every 20s (slower than 10s target)

	newDiff, err = calc.CalculateNextDifficulty(currentDiff, blocks)
	if err != nil {
		t.Fatalf("Calculation failed: %v", err)
	}

	if newDiff >= currentDiff {
		t.Errorf("Difficulty should decrease when blocks are too slow: expected < %d, got %d", currentDiff, newDiff)
	}

	// Test max adjustment factor is respected
	blocks = createMockBlocks(ctrl, 10, 1*time.Second) // Very fast blocks

	newDiff, err = calc.CalculateNextDifficulty(currentDiff, blocks)
	if err != nil {
		t.Fatalf("Calculation failed: %v", err)
	}

	maxAllowed := uint64(float64(currentDiff) * config.MaxAdjustmentFactor)
	if newDiff > maxAllowed {
		t.Errorf("Difficulty should not exceed max adjustment factor: expected <= %d, got %d", maxAllowed, newDiff)
	}

	// Test estimate returns same value
	estimated := calc.EstimateNextDifficulty(currentDiff, blocks)
	calculated, _ := calc.CalculateNextDifficulty(currentDiff, blocks)
	if estimated != calculated {
		t.Errorf("Estimate should match calculated value: expected %d, got %d", calculated, estimated)
	}
}

func TestBitcoinStyleCalculator(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	minDifficulty := uint64(1)
	maxDifficulty := uint64(1 << 62)
	calc := NewBitcoinStyleCalculator(minDifficulty, maxDifficulty)

	// Test algorithm name
	if calc.GetAlgorithmName() != AlgorithmBitcoin {
		t.Errorf("Expected algorithm %s, got %s", AlgorithmBitcoin, calc.GetAlgorithmName())
	}

	// Test no adjustment with insufficient blocks
	currentDiff := uint64(1000000)
	blocks := createMockBlocks(ctrl, 100, 10*time.Minute)

	newDiff, err := calc.CalculateNextDifficulty(currentDiff, blocks)
	if err != nil {
		t.Fatalf("Calculation failed: %v", err)
	}

	if newDiff != currentDiff {
		t.Errorf("Should not adjust with insufficient blocks: expected %d, got %d", currentDiff, newDiff)
	}

	// Test adjustment at interval boundary
	blocks = createMockBlocks(ctrl, 2016, 10*time.Minute)

	newDiff, err = calc.CalculateNextDifficulty(currentDiff, blocks)
	if err != nil {
		t.Fatalf("Calculation failed: %v", err)
	}

	// Since blocks are at target time, difficulty should stay roughly the same
	diffRatio := float64(newDiff) / float64(currentDiff)
	if diffRatio < 0.9 || diffRatio > 1.1 {
		t.Errorf("Difficulty should stay roughly the same at target block time: ratio %f", diffRatio)
	}

	// Test difficulty increase with fast blocks
	blocks = createMockBlocks(ctrl, 2016, 5*time.Minute)

	newDiff, err = calc.CalculateNextDifficulty(currentDiff, blocks)
	if err != nil {
		t.Fatalf("Calculation failed: %v", err)
	}

	if newDiff <= currentDiff {
		t.Errorf("Difficulty should increase with fast blocks: expected > %d, got %d", currentDiff, newDiff)
	}

	// Test 4x max adjustment limit
	blocks = createMockBlocks(ctrl, 2016, 1*time.Minute) // 10x faster

	newDiff, err = calc.CalculateNextDifficulty(currentDiff, blocks)
	if err != nil {
		t.Fatalf("Calculation failed: %v", err)
	}

	maxAllowed := currentDiff * 4
	if newDiff > maxAllowed {
		t.Errorf("Difficulty should respect 4x max adjustment: expected <= %d, got %d", maxAllowed, newDiff)
	}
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
		TargetBlockTime:        10 * time.Second,
		AdjustmentInterval:     10,
		MinDifficulty:          100,
		MaxDifficulty:          10000,
		MaxAdjustmentFactor:    4.0,
		LookbackWindow:         10,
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
			if tc.shouldError && err == nil {
				t.Errorf("Expected error for difficulty %d", tc.input)
			}
			if !tc.shouldError && err != nil {
				t.Errorf("Unexpected error for difficulty %d: %v", tc.input, err)
			}
		})
	}
}
