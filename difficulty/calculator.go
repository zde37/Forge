package difficulty

import (
	"fmt"
	"time"

	"github.com/zde37/forge/interfaces"
)

// Algorithm name constants
const (
	// AlgorithmFixed represents a fixed difficulty calculator
	AlgorithmFixed = "fixed"

	// AlgorithmAdjustable represents an adjustable difficulty calculator
	AlgorithmAdjustable = "adjustable"

	// AlgorithmBitcoin represents a Bitcoin-style difficulty calculator
	AlgorithmBitcoin = "bitcoin"

	// AlgorithmAdaptive represents an adaptive difficulty calculator
	AlgorithmAdaptive = "adaptive"
)

// FixedDifficultyCalculator implements a fixed difficulty that never changes
type FixedDifficultyCalculator struct {
	difficulty      uint64
	targetBlockTime time.Duration
	algorithmName   string
}

// NewFixedDifficultyCalculator creates a new fixed difficulty calculator
func NewFixedDifficultyCalculator(difficulty uint64, targetBlockTime time.Duration) *FixedDifficultyCalculator {
	return &FixedDifficultyCalculator{
		difficulty:      difficulty,
		targetBlockTime: targetBlockTime,
		algorithmName:   AlgorithmFixed,
	}
}

// CalculateNextDifficulty returns the fixed difficulty value
func (c *FixedDifficultyCalculator) CalculateNextDifficulty(currentDifficulty uint64, blocks []interfaces.Block) (uint64, error) {
	return c.difficulty, nil
}

// GetMinDifficulty returns the fixed difficulty
func (c *FixedDifficultyCalculator) GetMinDifficulty() uint64 {
	return c.difficulty
}

// GetMaxDifficulty returns the fixed difficulty
func (c *FixedDifficultyCalculator) GetMaxDifficulty() uint64 {
	return c.difficulty
}

// ValidateDifficulty checks if difficulty matches the fixed value
func (c *FixedDifficultyCalculator) ValidateDifficulty(difficulty uint64) error {
	if difficulty != c.difficulty {
		return fmt.Errorf("invalid difficulty: expected %d, got %d", c.difficulty, difficulty)
	}
	return nil
}

// GetAlgorithmName returns the algorithm name
func (c *FixedDifficultyCalculator) GetAlgorithmName() string {
	return c.algorithmName
}

// GetTargetBlockTime returns the target block time
func (c *FixedDifficultyCalculator) GetTargetBlockTime() time.Duration {
	return c.targetBlockTime
}

// EstimateNextDifficulty returns the fixed difficulty
func (c *FixedDifficultyCalculator) EstimateNextDifficulty(currentDifficulty uint64, blocks []interfaces.Block) uint64 {
	return c.difficulty
}

// AdjustableDifficultyCalculator implements difficulty adjustment based on block times
type AdjustableDifficultyCalculator struct {
	config        *interfaces.DifficultyAdjustmentConfig
	algorithmName string
}

// NewAdjustableDifficultyCalculator creates a new adjustable difficulty calculator
func NewAdjustableDifficultyCalculator(config *interfaces.DifficultyAdjustmentConfig) *AdjustableDifficultyCalculator {
	return &AdjustableDifficultyCalculator{
		config:        config,
		algorithmName: AlgorithmAdjustable,
	}
}

// CalculateNextDifficulty calculates difficulty based on recent block times
func (c *AdjustableDifficultyCalculator) CalculateNextDifficulty(currentDifficulty uint64, blocks []interfaces.Block) (uint64, error) {
	if len(blocks) == 0 {
		return currentDifficulty, nil
	}

	// Only adjust at specified intervals
	if uint64(len(blocks))%c.config.AdjustmentInterval != 0 {
		return currentDifficulty, nil
	}

	// Calculate average block time over the lookback window
	lookbackBlocks := c.getLookbackBlocks(blocks)
	if len(lookbackBlocks) < 2 {
		return currentDifficulty, nil
	}

	avgBlockTime := c.calculateAverageBlockTime(lookbackBlocks)
	if avgBlockTime == 0 {
		return currentDifficulty, nil
	}

	// Calculate adjustment ratio
	targetTime := c.config.TargetBlockTime.Seconds()
	actualTime := avgBlockTime.Seconds()
	adjustmentRatio := targetTime / actualTime

	// Apply max adjustment factor limits
	if adjustmentRatio > c.config.MaxAdjustmentFactor {
		adjustmentRatio = c.config.MaxAdjustmentFactor
	} else if adjustmentRatio < 1.0/c.config.MaxAdjustmentFactor {
		adjustmentRatio = 1.0 / c.config.MaxAdjustmentFactor
	}

	// Calculate new difficulty
	newDifficulty := uint64(float64(currentDifficulty) * adjustmentRatio)

	// Apply min/max bounds
	if newDifficulty < c.config.MinDifficulty {
		newDifficulty = c.config.MinDifficulty
	}
	if newDifficulty > c.config.MaxDifficulty {
		newDifficulty = c.config.MaxDifficulty
	}

	return newDifficulty, nil
}

// GetMinDifficulty returns the minimum difficulty
func (c *AdjustableDifficultyCalculator) GetMinDifficulty() uint64 {
	return c.config.MinDifficulty
}

// GetMaxDifficulty returns the maximum difficulty
func (c *AdjustableDifficultyCalculator) GetMaxDifficulty() uint64 {
	return c.config.MaxDifficulty
}

// ValidateDifficulty checks if difficulty is within bounds
func (c *AdjustableDifficultyCalculator) ValidateDifficulty(difficulty uint64) error {
	if difficulty < c.config.MinDifficulty {
		return fmt.Errorf("difficulty %d is below minimum %d", difficulty, c.config.MinDifficulty)
	}
	if difficulty > c.config.MaxDifficulty {
		return fmt.Errorf("difficulty %d exceeds maximum %d", difficulty, c.config.MaxDifficulty)
	}
	return nil
}

// GetAlgorithmName returns the algorithm name
func (c *AdjustableDifficultyCalculator) GetAlgorithmName() string {
	return c.algorithmName
}

// GetTargetBlockTime returns the target block time
func (c *AdjustableDifficultyCalculator) GetTargetBlockTime() time.Duration {
	return c.config.TargetBlockTime
}

// EstimateNextDifficulty provides an estimate without validation
func (c *AdjustableDifficultyCalculator) EstimateNextDifficulty(currentDifficulty uint64, blocks []interfaces.Block) uint64 {
	nextDifficulty, err := c.CalculateNextDifficulty(currentDifficulty, blocks)
	if err != nil {
		return currentDifficulty
	}
	return nextDifficulty
}

// getLookbackBlocks returns the blocks to use for calculation
func (c *AdjustableDifficultyCalculator) getLookbackBlocks(blocks []interfaces.Block) []interfaces.Block {
	windowSize := int(c.config.LookbackWindow)
	if windowSize == 0 || windowSize > len(blocks) {
		return blocks
	}

	startIdx := len(blocks) - windowSize
	return blocks[startIdx:]
}

// calculateAverageBlockTime calculates the average time between blocks
func (c *AdjustableDifficultyCalculator) calculateAverageBlockTime(blocks []interfaces.Block) time.Duration {
	if len(blocks) < 2 {
		return 0
	}

	firstTimestamp := blocks[0].GetTimestamp()
	lastTimestamp := blocks[len(blocks)-1].GetTimestamp()

	totalTime := lastTimestamp.Sub(firstTimestamp)
	blockCount := len(blocks) - 1

	if blockCount == 0 {
		return 0
	}

	return totalTime / time.Duration(blockCount)
}

// BitcoinStyleCalculator implements Bitcoin's difficulty adjustment algorithm
type BitcoinStyleCalculator struct {
	config        *interfaces.DifficultyAdjustmentConfig
	algorithmName string
}

// NewBitcoinStyleCalculator creates a Bitcoin-style difficulty calculator
// Adjusts difficulty every 2016 blocks to target 10-minute block times
func NewBitcoinStyleCalculator(minDifficulty, maxDifficulty uint64) *BitcoinStyleCalculator {
	return &BitcoinStyleCalculator{
		config: &interfaces.DifficultyAdjustmentConfig{
			TargetBlockTime:     10 * time.Minute,
			AdjustmentInterval:  2016,
			MinDifficulty:       minDifficulty,
			MaxDifficulty:       maxDifficulty,
			MaxAdjustmentFactor: 4.0,
			LookbackWindow:      2016,
		},
		algorithmName: AlgorithmBitcoin,
	}
}

// CalculateNextDifficulty implements Bitcoin's difficulty adjustment
func (c *BitcoinStyleCalculator) CalculateNextDifficulty(currentDifficulty uint64, blocks []interfaces.Block) (uint64, error) {
	// Only adjust every 2016 blocks
	if len(blocks) == 0 || uint64(len(blocks))%c.config.AdjustmentInterval != 0 {
		return currentDifficulty, nil
	}

	// Get the last 2016 blocks
	lookbackBlocks := c.getLookbackBlocks(blocks)
	if len(lookbackBlocks) < int(c.config.AdjustmentInterval) {
		return currentDifficulty, nil
	}

	// Calculate actual time taken
	firstBlock := lookbackBlocks[0]
	lastBlock := lookbackBlocks[len(lookbackBlocks)-1]
	actualTime := lastBlock.GetTimestamp().Sub(firstBlock.GetTimestamp())

	// Calculate expected time
	expectedTime := c.config.TargetBlockTime * time.Duration(c.config.AdjustmentInterval)

	// Calculate adjustment
	adjustmentRatio := float64(expectedTime) / float64(actualTime)

	// Apply 4x limit (Bitcoin rule)
	if adjustmentRatio > 4.0 {
		adjustmentRatio = 4.0
	} else if adjustmentRatio < 0.25 {
		adjustmentRatio = 0.25
	}

	// Calculate new difficulty
	newDifficulty := uint64(float64(currentDifficulty) * adjustmentRatio)

	// Apply bounds
	if newDifficulty < c.config.MinDifficulty {
		newDifficulty = c.config.MinDifficulty
	}
	if newDifficulty > c.config.MaxDifficulty {
		newDifficulty = c.config.MaxDifficulty
	}

	return newDifficulty, nil
}

// GetMinDifficulty returns the minimum difficulty
func (c *BitcoinStyleCalculator) GetMinDifficulty() uint64 {
	return c.config.MinDifficulty
}

// GetMaxDifficulty returns the maximum difficulty
func (c *BitcoinStyleCalculator) GetMaxDifficulty() uint64 {
	return c.config.MaxDifficulty
}

// ValidateDifficulty checks if difficulty is within bounds
func (c *BitcoinStyleCalculator) ValidateDifficulty(difficulty uint64) error {
	if difficulty < c.config.MinDifficulty {
		return fmt.Errorf("difficulty %d is below minimum %d", difficulty, c.config.MinDifficulty)
	}
	if difficulty > c.config.MaxDifficulty {
		return fmt.Errorf("difficulty %d exceeds maximum %d", difficulty, c.config.MaxDifficulty)
	}
	return nil
}

// GetAlgorithmName returns the algorithm name
func (c *BitcoinStyleCalculator) GetAlgorithmName() string {
	return c.algorithmName
}

// GetTargetBlockTime returns the target block time
func (c *BitcoinStyleCalculator) GetTargetBlockTime() time.Duration {
	return c.config.TargetBlockTime
}

// EstimateNextDifficulty provides an estimate
func (c *BitcoinStyleCalculator) EstimateNextDifficulty(currentDifficulty uint64, blocks []interfaces.Block) uint64 {
	nextDifficulty, err := c.CalculateNextDifficulty(currentDifficulty, blocks)
	if err != nil {
		return currentDifficulty
	}
	return nextDifficulty
}

// getLookbackBlocks returns the blocks for calculation
func (c *BitcoinStyleCalculator) getLookbackBlocks(blocks []interfaces.Block) []interfaces.Block {
	windowSize := int(c.config.LookbackWindow)
	if windowSize == 0 || windowSize > len(blocks) {
		return blocks
	}

	startIdx := len(blocks) - windowSize
	return blocks[startIdx:]
}
