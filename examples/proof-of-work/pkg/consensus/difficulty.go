package consensus

import (
	"math/big"
	"time"

	"github.com/zde37/forge/examples/proof-of-work/pkg/blockchain"
	"github.com/zde37/forge/interfaces"
)

const (
	// BlockInterval is the target time between blocks (10 minutes like Bitcoin)
	// For demo purposes, this can be overridden
	BlockInterval = 10 * time.Minute

	// DifficultyAdjustmentInterval is how often to adjust difficulty (2016 blocks like Bitcoin)
	DifficultyAdjustmentInterval = 2016

	// MaxDifficultyAdjustment limits how much difficulty can change at once (factor of 4)
	MaxDifficultyAdjustment = 4

	// MinDifficulty is the minimum allowed difficulty
	MinDifficulty = 1

	// MaxDifficulty is the maximum allowed difficulty
	MaxDifficulty uint64 = 0xFFFFFFFFFFFFFFFF // max uint64
)

// DifficultyAdjuster implements Bitcoin-style difficulty adjustment
type DifficultyAdjuster struct {
	targetBlockTime time.Duration
	adjustInterval  int
	minDifficulty   uint64
	maxDifficulty   uint64
}

// NewDifficultyAdjuster creates a new Bitcoin-style difficulty adjuster
func NewDifficultyAdjuster() *DifficultyAdjuster {
	return &DifficultyAdjuster{
		targetBlockTime: BlockInterval,
		adjustInterval:  DifficultyAdjustmentInterval,
		minDifficulty:   MinDifficulty,
		maxDifficulty:   MaxDifficulty,
	}
}

// NewDifficultyAdjusterForDemo creates a difficulty adjuster suitable for demos
// with shorter block times and more frequent adjustments
func NewDifficultyAdjusterForDemo() *DifficultyAdjuster {
	return &DifficultyAdjuster{
		targetBlockTime: 5 * time.Second,        // 5 seconds between blocks for demo
		adjustInterval:  10,                     // Adjust every 10 blocks for demo
		minDifficulty:   8,                      // Minimum 8 leading zero bits
		maxDifficulty:   32,                     // Maximum 32 leading zero bits for demo
	}
}

// CalculateNextDifficulty calculates the next difficulty based on the previous blocks
func (da *DifficultyAdjuster) CalculateNextDifficulty(blocks []interfaces.Block) uint64 {
	if len(blocks) == 0 {
		return da.minDifficulty
	}

	currentBlock := blocks[len(blocks)-1].(*blockchain.Block)
	currentDifficulty := currentBlock.GetDifficultyUint64()

	// Check if we need to adjust difficulty
	if !da.shouldAdjustDifficulty(len(blocks)) {
		return currentDifficulty
	}

	// Calculate the actual time taken for the last adjustment period
	actualTime := da.calculateActualTime(blocks)
	expectedTime := da.calculateExpectedTime()

	// Calculate new difficulty based on time ratio
	newDifficulty := da.adjustDifficulty(currentDifficulty, actualTime, expectedTime)

	return newDifficulty
}

// shouldAdjustDifficulty checks if it's time to adjust the difficulty
func (da *DifficultyAdjuster) shouldAdjustDifficulty(blockHeight int) bool {
	// Adjust every DifficultyAdjustmentInterval blocks
	return blockHeight%da.adjustInterval == 0 && blockHeight > 0
}

// calculateActualTime calculates the actual time taken for the last adjustment period
func (da *DifficultyAdjuster) calculateActualTime(blocks []interfaces.Block) time.Duration {
	if len(blocks) < da.adjustInterval {
		// Not enough blocks for a full period, use what we have
		if len(blocks) <= 1 {
			return da.targetBlockTime
		}

		firstBlock := blocks[0].(*blockchain.Block)
		lastBlock := blocks[len(blocks)-1].(*blockchain.Block)
		return lastBlock.GetTimestamp().Sub(firstBlock.GetTimestamp())
	}

	// Get the first and last blocks of the adjustment period
	startIdx := len(blocks) - da.adjustInterval
	firstBlock := blocks[startIdx].(*blockchain.Block)
	lastBlock := blocks[len(blocks)-1].(*blockchain.Block)

	return lastBlock.GetTimestamp().Sub(firstBlock.GetTimestamp())
}

// calculateExpectedTime calculates the expected time for the adjustment period
func (da *DifficultyAdjuster) calculateExpectedTime() time.Duration {
	return time.Duration(da.adjustInterval) * da.targetBlockTime
}

// adjustDifficulty adjusts the difficulty based on the time ratio
func (da *DifficultyAdjuster) adjustDifficulty(currentDifficulty uint64, actualTime, expectedTime time.Duration) uint64 {
	// Prevent division by zero
	if actualTime <= 0 {
		actualTime = 1
	}

	// Calculate the adjustment ratio
	// newDifficulty = oldDifficulty * expectedTime / actualTime
	ratio := float64(expectedTime) / float64(actualTime)

	// Limit the adjustment factor to prevent huge swings
	if ratio > MaxDifficultyAdjustment {
		ratio = MaxDifficultyAdjustment
	} else if ratio < 1.0/MaxDifficultyAdjustment {
		ratio = 1.0 / MaxDifficultyAdjustment
	}

	// Calculate new difficulty
	newDifficultyFloat := float64(currentDifficulty) * ratio
	newDifficulty := uint64(newDifficultyFloat)

	// Apply min/max bounds
	if newDifficulty < da.minDifficulty {
		newDifficulty = da.minDifficulty
	} else if newDifficulty > da.maxDifficulty {
		newDifficulty = da.maxDifficulty
	}

	return newDifficulty
}

// GetTargetFromDifficulty converts difficulty to a target hash value
func (da *DifficultyAdjuster) GetTargetFromDifficulty(difficulty uint64) *big.Int {
	// Target = MaxTarget / difficulty
	// Where MaxTarget is 2^256 - 1
	maxTarget := new(big.Int)
	maxTarget.SetString("FFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFF", 16)

	if difficulty == 0 {
		return maxTarget
	}

	target := new(big.Int)
	target.Div(maxTarget, big.NewInt(int64(difficulty)))

	return target
}

// GetDifficultyFromTarget converts a target hash value to difficulty
func (da *DifficultyAdjuster) GetDifficultyFromTarget(target *big.Int) uint64 {
	// Difficulty = MaxTarget / target
	maxTarget := new(big.Int)
	maxTarget.SetString("FFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFF", 16)

	if target.Cmp(big.NewInt(0)) <= 0 {
		return da.maxDifficulty
	}

	difficulty := new(big.Int)
	difficulty.Div(maxTarget, target)

	// Ensure difficulty is within bounds
	if difficulty.Cmp(big.NewInt(int64(da.maxDifficulty))) > 0 {
		return da.maxDifficulty
	}

	return difficulty.Uint64()
}

// EstimateHashRate estimates the network hash rate based on recent blocks
func (da *DifficultyAdjuster) EstimateHashRate(blocks []interfaces.Block, period int) float64 {
	if len(blocks) < 2 {
		return 0
	}

	// Use the last 'period' blocks or all available blocks
	startIdx := len(blocks) - period
	if startIdx < 0 {
		startIdx = 0
	}

	if startIdx >= len(blocks)-1 {
		return 0
	}

	// Calculate total difficulty and time
	totalDifficulty := uint64(0)
	for i := startIdx + 1; i < len(blocks); i++ {
		block := blocks[i].(*blockchain.Block)
		totalDifficulty += block.GetDifficultyUint64()
	}

	// Calculate time period
	firstBlock := blocks[startIdx].(*blockchain.Block)
	lastBlock := blocks[len(blocks)-1].(*blockchain.Block)
	timePeriod := lastBlock.GetTimestamp().Sub(firstBlock.GetTimestamp()).Seconds()

	if timePeriod <= 0 {
		return 0
	}

	// Hash rate = (total difficulty * 2^32) / time
	// This is a simplified estimation
	hashRate := float64(totalDifficulty) * 4294967296.0 / timePeriod

	return hashRate
}

// GetAverageBlockTime calculates the average time between blocks
func (da *DifficultyAdjuster) GetAverageBlockTime(blocks []interfaces.Block, period int) time.Duration {
	if len(blocks) < 2 {
		return da.targetBlockTime
	}

	// Use the last 'period' blocks or all available blocks
	startIdx := len(blocks) - period
	if startIdx < 0 {
		startIdx = 0
	}

	if startIdx >= len(blocks)-1 {
		return da.targetBlockTime
	}

	// Calculate time period
	firstBlock := blocks[startIdx].(*blockchain.Block)
	lastBlock := blocks[len(blocks)-1].(*blockchain.Block)
	totalTime := lastBlock.GetTimestamp().Sub(firstBlock.GetTimestamp())

	// Calculate average
	blockCount := len(blocks) - startIdx - 1
	if blockCount <= 0 {
		return da.targetBlockTime
	}

	return totalTime / time.Duration(blockCount)
}