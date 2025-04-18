package interfaces

import "time"

// DifficultyCalculator defines the interface for difficulty adjustment algorithms
type DifficultyCalculator interface {
	// CalculateNextDifficulty computes the difficulty for the next block
	// based on historical data
	CalculateNextDifficulty(currentDifficulty uint64, blocks []Block) (uint64, error)

	// GetMinDifficulty returns the minimum allowed difficulty
	GetMinDifficulty() uint64

	// GetMaxDifficulty returns the maximum allowed difficulty
	GetMaxDifficulty() uint64

	// ValidateDifficulty checks if a difficulty value is valid
	ValidateDifficulty(difficulty uint64) error

	// GetAlgorithmName returns the name of the difficulty algorithm
	GetAlgorithmName() string

	// GetTargetBlockTime returns the desired time between blocks
	GetTargetBlockTime() time.Duration

	// EstimateNextDifficulty provides an estimate without committing
	EstimateNextDifficulty(currentDifficulty uint64, blocks []Block) uint64
}

// DifficultyAdjustmentConfig contains configuration for difficulty adjustment
type DifficultyAdjustmentConfig struct {
	// TargetBlockTime is the desired time between blocks
	TargetBlockTime time.Duration

	// AdjustmentInterval is how often difficulty is adjusted (in blocks)
	AdjustmentInterval uint64

	// MinDifficulty is the minimum allowed difficulty
	MinDifficulty uint64

	// MaxDifficulty is the maximum allowed difficulty
	MaxDifficulty uint64

	// MaxAdjustmentFactor is the maximum multiplier for adjustment (e.g., 4.0 means difficulty can at most quadruple)
	MaxAdjustmentFactor float64

	// LookbackWindow is how many blocks to consider for adjustment
	LookbackWindow uint64
}
