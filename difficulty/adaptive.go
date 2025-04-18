package difficulty

// This file contains an OPTIONAL adaptive difficulty calculator that can handle
// extreme hashing power changes (like the quantum computing scenario).
//
// Unlike Bitcoin's 4x max adjustment, this implementation includes:
// - Emergency adjustment mechanism when blocks are produced 10x+ faster/slower
// - Square root damping to prevent overcorrection
// - 100x max emergency adjustment (vs Bitcoin's 4x)
// - Uses recent blocks for faster response to sudden changes
//
// This is a REFERENCE IMPLEMENTATION for future use. The standard
// FixedDifficultyCalculator and AdjustableDifficultyCalculator are the
// recommended defaults. Use this only if you need protection against
// extreme sudden hashing power changes.

import (
	"fmt"
	"math"
	"time"

	"github.com/zde37/forge/interfaces"
)

// AdaptiveDifficultyCalculator implements a more responsive difficulty adjustment
// that can handle sudden large changes in hashing power (e.g., quantum computing breakthrough)
type AdaptiveDifficultyCalculator struct {
	config              *interfaces.DifficultyAdjustmentConfig
	algorithmName       string
	emergencyAdjustment bool
	emergencyThreshold  float64 // How much faster/slower triggers emergency adjustment
}

// NewAdaptiveDifficultyCalculator creates an adaptive difficulty calculator.
// This calculator can respond to extreme hashing power changes better than
// Bitcoin's algorithm, but at the cost of potential instability.
func NewAdaptiveDifficultyCalculator(config *interfaces.DifficultyAdjustmentConfig) *AdaptiveDifficultyCalculator {
	return &AdaptiveDifficultyCalculator{
		config:              config,
		algorithmName:       AlgorithmAdaptive,
		emergencyAdjustment: true,
		emergencyThreshold:  10.0, // Trigger emergency if blocks are 10x faster/slower
	}
}

// CalculateNextDifficulty calculates difficulty with emergency adjustments
func (c *AdaptiveDifficultyCalculator) CalculateNextDifficulty(currentDifficulty uint64, blocks []interfaces.Block) (uint64, error) {
	if len(blocks) == 0 {
		return currentDifficulty, nil
	}

	// Check if we should do an emergency adjustment
	if c.emergencyAdjustment && c.shouldTriggerEmergencyAdjustment(blocks) {
		return c.calculateEmergencyAdjustment(currentDifficulty, blocks)
	}

	// Normal adjustment at specified intervals
	if uint64(len(blocks))%c.config.AdjustmentInterval != 0 {
		return currentDifficulty, nil
	}

	return c.calculateNormalAdjustment(currentDifficulty, blocks)
}

// shouldTriggerEmergencyAdjustment checks if blocks are being produced too fast/slow
func (c *AdaptiveDifficultyCalculator) shouldTriggerEmergencyAdjustment(blocks []interfaces.Block) bool {
	// Look at recent blocks to detect anomalies
	recentBlockCount := 10
	if len(blocks) < recentBlockCount {
		return false
	}

	recentBlocks := blocks[len(blocks)-recentBlockCount:]
	avgBlockTime := c.calculateAverageBlockTime(recentBlocks)

	if avgBlockTime == 0 {
		return false
	}

	// Calculate how much faster/slower than target
	ratio := c.config.TargetBlockTime.Seconds() / avgBlockTime.Seconds()

	// Trigger emergency if blocks are coming 10x faster or slower
	return ratio > c.emergencyThreshold || ratio < 1.0/c.emergencyThreshold
}

// calculateEmergencyAdjustment performs an aggressive adjustment for extreme changes
// Example: If hashing power increased 1,000,000x:
//   - Bitcoin would need ~10 adjustment periods to catch up (at 4x per period)
//   - This algorithm uses sqrt damping + 100x max to catch up much faster
func (c *AdaptiveDifficultyCalculator) calculateEmergencyAdjustment(currentDifficulty uint64, blocks []interfaces.Block) (uint64, error) {
	// Use recent blocks for more responsive adjustment
	recentBlockCount := 100
	if len(blocks) < recentBlockCount {
		recentBlockCount = len(blocks)
	}

	recentBlocks := blocks[len(blocks)-recentBlockCount:]
	avgBlockTime := c.calculateAverageBlockTime(recentBlocks)

	if avgBlockTime == 0 {
		return currentDifficulty, nil
	}

	// Calculate adjustment ratio based on actual vs target time
	targetTime := c.config.TargetBlockTime.Seconds()
	actualTime := avgBlockTime.Seconds()
	adjustmentRatio := targetTime / actualTime

	// Apply square root damping to prevent overcorrection
	// This softens extreme adjustments while still being responsive
	if adjustmentRatio > 1.0 {
		adjustmentRatio = 1.0 + math.Sqrt(adjustmentRatio-1.0)
	} else if adjustmentRatio < 1.0 {
		adjustmentRatio = 1.0 - math.Sqrt(1.0-adjustmentRatio)
	}

	// Still apply maximum limit, but much higher than Bitcoin's 4x
	maxEmergencyAdjustment := 100.0
	if adjustmentRatio > maxEmergencyAdjustment {
		adjustmentRatio = maxEmergencyAdjustment
	} else if adjustmentRatio < 1.0/maxEmergencyAdjustment {
		adjustmentRatio = 1.0 / maxEmergencyAdjustment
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

// calculateNormalAdjustment performs standard difficulty adjustment
func (c *AdaptiveDifficultyCalculator) calculateNormalAdjustment(currentDifficulty uint64, blocks []interfaces.Block) (uint64, error) {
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

	// Apply max adjustment factor limits (more generous than Bitcoin)
	maxFactor := c.config.MaxAdjustmentFactor
	if adjustmentRatio > maxFactor {
		adjustmentRatio = maxFactor
	} else if adjustmentRatio < 1.0/maxFactor {
		adjustmentRatio = 1.0 / maxFactor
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
func (c *AdaptiveDifficultyCalculator) GetMinDifficulty() uint64 {
	return c.config.MinDifficulty
}

// GetMaxDifficulty returns the maximum difficulty
func (c *AdaptiveDifficultyCalculator) GetMaxDifficulty() uint64 {
	return c.config.MaxDifficulty
}

// ValidateDifficulty checks if difficulty is within bounds
func (c *AdaptiveDifficultyCalculator) ValidateDifficulty(difficulty uint64) error {
	if difficulty < c.config.MinDifficulty {
		return fmt.Errorf("difficulty %d is below minimum %d", difficulty, c.config.MinDifficulty)
	}
	if difficulty > c.config.MaxDifficulty {
		return fmt.Errorf("difficulty %d exceeds maximum %d", difficulty, c.config.MaxDifficulty)
	}
	return nil
}

// GetAlgorithmName returns the algorithm name
func (c *AdaptiveDifficultyCalculator) GetAlgorithmName() string {
	return c.algorithmName
}

// GetTargetBlockTime returns the target block time
func (c *AdaptiveDifficultyCalculator) GetTargetBlockTime() time.Duration {
	return c.config.TargetBlockTime
}

// EstimateNextDifficulty provides an estimate
func (c *AdaptiveDifficultyCalculator) EstimateNextDifficulty(currentDifficulty uint64, blocks []interfaces.Block) uint64 {
	nextDifficulty, err := c.CalculateNextDifficulty(currentDifficulty, blocks)
	if err != nil {
		return currentDifficulty
	}
	return nextDifficulty
}

// SetEmergencyAdjustment enables or disables emergency adjustments
func (c *AdaptiveDifficultyCalculator) SetEmergencyAdjustment(enabled bool) {
	c.emergencyAdjustment = enabled
}

// SetEmergencyThreshold sets the threshold for triggering emergency adjustments
func (c *AdaptiveDifficultyCalculator) SetEmergencyThreshold(threshold float64) {
	c.emergencyThreshold = threshold
}

// getLookbackBlocks returns the blocks for calculation
func (c *AdaptiveDifficultyCalculator) getLookbackBlocks(blocks []interfaces.Block) []interfaces.Block {
	windowSize := int(c.config.LookbackWindow)
	if windowSize == 0 || windowSize > len(blocks) {
		return blocks
	}

	startIdx := len(blocks) - windowSize
	return blocks[startIdx:]
}

// calculateAverageBlockTime calculates the average time between blocks
func (c *AdaptiveDifficultyCalculator) calculateAverageBlockTime(blocks []interfaces.Block) time.Duration {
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
