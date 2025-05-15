package difficulty

import (
	"testing"
	"time"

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

	if calculator == nil {
		t.Fatal("NewAdaptiveDifficultyCalculator returned nil")
	}

	if calculator.config != config {
		t.Error("Config not set correctly")
	}

	if calculator.algorithmName != AlgorithmAdaptive {
		t.Errorf("Expected algorithm name '%s', got '%s'", AlgorithmAdaptive, calculator.algorithmName)
	}

	if !calculator.emergencyAdjustment {
		t.Error("Emergency adjustment should be enabled by default")
	}

	if calculator.emergencyThreshold != 10.0 {
		t.Errorf("Expected emergency threshold 10.0, got %f", calculator.emergencyThreshold)
	}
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

	if err != nil {
		t.Errorf("CalculateNextDifficulty failed: %v", err)
	}

	if difficulty != 5 {
		t.Errorf("Expected difficulty 5 with no blocks, got %d", difficulty)
	}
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

	if err != nil {
		t.Errorf("CalculateNextDifficulty failed: %v", err)
	}

	// Blocks are coming faster, difficulty should increase
	if difficulty <= 10 {
		t.Errorf("Expected difficulty to increase from 10, got %d", difficulty)
	}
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

	if err != nil {
		t.Errorf("CalculateNextDifficulty failed: %v", err)
	}

	if difficulty != 10 {
		t.Errorf("Expected difficulty unchanged at 10, got %d", difficulty)
	}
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

	if err != nil {
		t.Errorf("CalculateNextDifficulty failed: %v", err)
	}

	// Emergency adjustment should trigger and increase difficulty significantly
	if difficulty <= 10 {
		t.Errorf("Expected emergency adjustment to increase difficulty from 10, got %d", difficulty)
	}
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

	if !calculator.emergencyAdjustment {
		t.Error("Emergency adjustment should be enabled by default")
	}

	calculator.SetEmergencyAdjustment(false)

	if calculator.emergencyAdjustment {
		t.Error("Emergency adjustment should be disabled")
	}

	calculator.SetEmergencyAdjustment(true)

	if !calculator.emergencyAdjustment {
		t.Error("Emergency adjustment should be enabled")
	}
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

	if calculator.emergencyThreshold != 10.0 {
		t.Errorf("Expected default threshold 10.0, got %f", calculator.emergencyThreshold)
	}

	calculator.SetEmergencyThreshold(20.0)

	if calculator.emergencyThreshold != 20.0 {
		t.Errorf("Expected threshold 20.0, got %f", calculator.emergencyThreshold)
	}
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

	if calculator.GetMinDifficulty() != 5 {
		t.Errorf("Expected min difficulty 5, got %d", calculator.GetMinDifficulty())
	}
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

	if calculator.GetMaxDifficulty() != 9999 {
		t.Errorf("Expected max difficulty 9999, got %d", calculator.GetMaxDifficulty())
	}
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

	if err != nil {
		t.Errorf("ValidateDifficulty failed for valid difficulty: %v", err)
	}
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

	if err == nil {
		t.Error("Expected error for difficulty below minimum")
	}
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

	if err == nil {
		t.Error("Expected error for difficulty above maximum")
	}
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

	if calculator.GetAlgorithmName() != AlgorithmAdaptive {
		t.Errorf("Expected algorithm name '%s', got '%s'", AlgorithmAdaptive, calculator.GetAlgorithmName())
	}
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

	if calculator.GetTargetBlockTime() != targetTime {
		t.Errorf("Expected target block time %v, got %v", targetTime, calculator.GetTargetBlockTime())
	}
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
	if estimate < calculator.GetMinDifficulty() || estimate > calculator.GetMaxDifficulty() {
		t.Errorf("Estimate %d out of valid range [%d, %d]",
			estimate, calculator.GetMinDifficulty(), calculator.GetMaxDifficulty())
	}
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

	if err != nil {
		t.Errorf("CalculateNextDifficulty failed: %v", err)
	}

	// Even with emergency adjustment, should not exceed max
	if difficulty > calculator.GetMaxDifficulty() {
		t.Errorf("Difficulty %d exceeds maximum %d", difficulty, calculator.GetMaxDifficulty())
	}

	// Should not go below min
	if difficulty < calculator.GetMinDifficulty() {
		t.Errorf("Difficulty %d below minimum %d", difficulty, calculator.GetMinDifficulty())
	}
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

	if !shouldTrigger {
		t.Error("Should trigger emergency adjustment for very fast blocks")
	}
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

	if shouldTrigger {
		t.Error("Should not trigger emergency adjustment with too few blocks")
	}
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
	if avgTime != expectedAvg {
		t.Errorf("Expected average block time %v, got %v", expectedAvg, avgTime)
	}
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

	if avgTime != 0 {
		t.Errorf("Expected 0 average time with one block, got %v", avgTime)
	}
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

	if len(lookback) != 3 {
		t.Errorf("Expected 3 lookback blocks, got %d", len(lookback))
	}

	// Should return last 3 blocks
	if lookback[0] != blocks[7] {
		t.Error("Lookback should start from correct position")
	}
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

	if len(lookback) != 10 {
		t.Errorf("Expected all 10 blocks, got %d", len(lookback))
	}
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

	if err != nil {
		t.Errorf("CalculateNextDifficulty failed: %v", err)
	}

	// Should be capped at max difficulty
	if difficulty > config.MaxDifficulty {
		t.Errorf("Difficulty %d exceeds max %d", difficulty, config.MaxDifficulty)
	}

	if difficulty < config.MinDifficulty {
		t.Errorf("Difficulty %d below min %d", difficulty, config.MinDifficulty)
	}
}
