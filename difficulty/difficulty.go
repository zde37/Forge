package difficulty

import (
	"fmt"

	"github.com/zde37/forge/interfaces"
)

// Validator provides difficulty validation utilities
type Validator struct {
	calculator interfaces.DifficultyCalculator
}

// NewValidator creates a new difficulty validator
func NewValidator(calculator interfaces.DifficultyCalculator) *Validator {
	return &Validator{
		calculator: calculator,
	}
}

// ValidateBlockDifficulty validates that a block's difficulty is correct
func (v *Validator) ValidateBlockDifficulty(block interfaces.Block, previousBlocks []interfaces.Block) error {
	if block == nil {
		return fmt.Errorf("block cannot be nil")
	}

	blockDifficultyRaw := block.GetDifficulty()
	blockDifficulty, ok := blockDifficultyRaw.(uint64)
	if !ok {
		return fmt.Errorf("block difficulty is not a uint64: %T", blockDifficultyRaw)
	}

	// Validate difficulty is within bounds
	if err := v.calculator.ValidateDifficulty(blockDifficulty); err != nil {
		return fmt.Errorf("invalid difficulty value: %w", err)
	}

	// If no previous blocks, use minimum difficulty
	if len(previousBlocks) == 0 {
		if blockDifficulty != v.calculator.GetMinDifficulty() {
			return fmt.Errorf("genesis block must use minimum difficulty %d, got %d",
				v.calculator.GetMinDifficulty(), blockDifficulty)
		}
		return nil
	}

	// Calculate expected difficulty
	currentDifficultyRaw := previousBlocks[len(previousBlocks)-1].GetDifficulty()
	currentDifficulty, ok := currentDifficultyRaw.(uint64)
	if !ok {
		return fmt.Errorf("current difficulty is not a uint64: %T", currentDifficultyRaw)
	}
	expectedDifficulty, err := v.calculator.CalculateNextDifficulty(currentDifficulty, previousBlocks)
	if err != nil {
		return fmt.Errorf("failed to calculate expected difficulty: %w", err)
	}

	// Validate block difficulty matches expected
	if blockDifficulty != expectedDifficulty {
		return fmt.Errorf("incorrect difficulty: expected %d, got %d", expectedDifficulty, blockDifficulty)
	}

	return nil
}

// ValidateDifficultyTransition validates a difficulty change is legitimate
func (v *Validator) ValidateDifficultyTransition(oldDifficulty, newDifficulty uint64, blocks []interfaces.Block) error {
	// Validate both difficulties are in valid range
	if err := v.calculator.ValidateDifficulty(oldDifficulty); err != nil {
		return fmt.Errorf("invalid old difficulty: %w", err)
	}
	if err := v.calculator.ValidateDifficulty(newDifficulty); err != nil {
		return fmt.Errorf("invalid new difficulty: %w", err)
	}

	// Calculate expected difficulty
	expectedDifficulty, err := v.calculator.CalculateNextDifficulty(oldDifficulty, blocks)
	if err != nil {
		return fmt.Errorf("failed to calculate expected difficulty: %w", err)
	}

	// Validate transition matches expected
	if newDifficulty != expectedDifficulty {
		return fmt.Errorf("invalid difficulty transition: expected %d, got %d", expectedDifficulty, newDifficulty)
	}

	return nil
}

// ValidateDifficultyRange checks if difficulty is within min/max bounds
func (v *Validator) ValidateDifficultyRange(difficulty uint64) error {
	return v.calculator.ValidateDifficulty(difficulty)
}

// GetExpectedDifficulty returns the expected difficulty for the next block
func (v *Validator) GetExpectedDifficulty(currentDifficulty uint64, blocks []interfaces.Block) (uint64, error) {
	return v.calculator.CalculateNextDifficulty(currentDifficulty, blocks)
}

// EstimateDifficulty provides a difficulty estimate
func (v *Validator) EstimateDifficulty(currentDifficulty uint64, blocks []interfaces.Block) uint64 {
	return v.calculator.EstimateNextDifficulty(currentDifficulty, blocks)
}

// DifficultyStats provides statistics about difficulty
type DifficultyStats struct {
	CurrentDifficulty uint64
	MinDifficulty     uint64
	MaxDifficulty     uint64
	NextDifficulty    uint64
	ChangeRatio       float64
	IsAdjustmentBlock bool
}

// GetDifficultyStats returns difficulty statistics
func (v *Validator) GetDifficultyStats(currentDifficulty uint64, blocks []interfaces.Block) (*DifficultyStats, error) {
	nextDifficulty, err := v.calculator.CalculateNextDifficulty(currentDifficulty, blocks)
	if err != nil {
		return nil, err
	}

	changeRatio := 1.0
	if currentDifficulty > 0 {
		changeRatio = float64(nextDifficulty) / float64(currentDifficulty)
	}

	return &DifficultyStats{
		CurrentDifficulty: currentDifficulty,
		MinDifficulty:     v.calculator.GetMinDifficulty(),
		MaxDifficulty:     v.calculator.GetMaxDifficulty(),
		NextDifficulty:    nextDifficulty,
		ChangeRatio:       changeRatio,
		IsAdjustmentBlock: nextDifficulty != currentDifficulty,
	}, nil
}
