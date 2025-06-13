package validator

import (
	"bytes"
	"context"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/zde37/forge/examples/proof-of-work/pkg/blockchain"
	"github.com/zde37/forge/hash"
	"github.com/zde37/forge/interfaces"
)

// PoWValidator validates Proof of Work blocks
type PoWValidator struct {
	name    string
	enabled bool
}

// NewPoWValidator creates a new PoW validator
func NewPoWValidator() *PoWValidator {
	return &PoWValidator{
		name:    "pow-validator",
		enabled: true,
	}
}

// GetName returns the validator name
func (v *PoWValidator) GetName() string {
	return v.name
}

// IsEnabled returns whether the validator is enabled
func (v *PoWValidator) IsEnabled() bool {
	return v.enabled
}

// Enable enables the validator
func (v *PoWValidator) Enable() {
	v.enabled = true
}

// Disable disables the validator
func (v *PoWValidator) Disable() {
	v.enabled = false
}

// SetEnabled sets whether the validator is enabled
func (v *PoWValidator) SetEnabled(enabled bool) {
	v.enabled = enabled
}

// GetMetrics returns validator metrics
func (v *PoWValidator) GetMetrics() interfaces.ValidatorMetrics {
	return interfaces.ValidatorMetrics{
		TotalValidations:      0, // Would track this in production
		PassedValidations:     0,
		FailedValidations:     0,
		AverageValidationTime: 0,
		LastValidationTime:    time.Now().Unix(),
	}
}

// GetPriority returns the validator priority
func (v *PoWValidator) GetPriority() int {
	return 0 // Default priority
}

// GetValidationRules returns the validation rules this validator implements
func (v *PoWValidator) GetValidationRules() []interfaces.ValidationRule {
	return []interfaces.ValidationRule{
		{
			ID:          "pow_hash_integrity",
			Name:        "hash_integrity",
			Description: "Validates that the block's hash matches its contents",
			Category:    "proof_of_work",
			Enabled:     true,
		},
		{
			ID:          "pow_difficulty_check",
			Name:        "proof_of_work",
			Description: "Validates that the hash meets the difficulty target",
			Category:    "proof_of_work",
			Enabled:     true,
		},
		{
			ID:          "pow_chain_linkage",
			Name:        "previous_hash_linkage",
			Description: "Validates that the block correctly links to the previous block",
			Category:    "proof_of_work",
			Enabled:     true,
		},
		{
			ID:          "pow_block_index",
			Name:        "block_index",
			Description: "Validates that the block index is correct in the chain",
			Category:    "proof_of_work",
			Enabled:     true,
		},
	}
}

// Validate performs Proof of Work validation
func (v *PoWValidator) Validate(ctx context.Context, block interfaces.Block) interfaces.ValidationResult {
	startTime := time.Now()
	result := interfaces.ValidationResult{
		Valid:         true,
		Score:         100.0,
		ValidatorName: v.name,
		Errors:        []interfaces.ValidationError{},
		Warnings:      []interfaces.ValidationWarning{},
	}

	if !v.enabled {
		result.Duration = time.Since(startTime).Nanoseconds()
		return result
	}

	// Type assert to PoW block
	powBlock, ok := block.(*blockchain.Block)
	if !ok {
		result.Valid = false
		result.Score = 0
		result.Errors = append(result.Errors, interfaces.ValidationError{
			Code:     "INVALID_BLOCK_TYPE",
			Message:  "invalid block type, expected *blockchain.Block",
			Severity: interfaces.SeverityCritical,
			Field:    "block_type",
		})
		result.Duration = time.Since(startTime).Nanoseconds()
		return result
	}

	// 1. Validate hash matches block contents
	if err := v.validateHashIntegrity(powBlock); err != nil {
		result.Valid = false
		result.Score -= 25
		result.Errors = append(result.Errors, interfaces.ValidationError{
			Code:     "HASH_INTEGRITY_FAILED",
			Message:  fmt.Sprintf("hash integrity check failed: %v", err),
			Severity: interfaces.SeverityCritical,
			Field:    "hash",
		})
	}

	// 2. Validate Proof of Work (hash meets difficulty target)
	if err := v.validateProofOfWork(powBlock); err != nil {
		result.Valid = false
		result.Score -= 25
		result.Errors = append(result.Errors, interfaces.ValidationError{
			Code:     "POW_VALIDATION_FAILED",
			Message:  fmt.Sprintf("proof of work validation failed: %v", err),
			Severity: interfaces.SeverityCritical,
			Field:    "proof_of_work",
		})
	}

	// Note: Chain-related validations (previous hash, index) are handled separately
	// via ValidateBlockInChain method when chain context is available

	if result.Score < 0 {
		result.Score = 0
	}

	result.Duration = time.Since(startTime).Nanoseconds()
	return result
}

// validateHashIntegrity ensures the block's hash matches its contents
func (v *PoWValidator) validateHashIntegrity(block *blockchain.Block) error {
	// Recalculate hash
	calculatedHash, err := block.CalculateHash()
	if err != nil {
		return fmt.Errorf("failed to calculate hash: %w", err)
	}

	// Compare with stored hash
	if !bytes.Equal(calculatedHash, block.GetHashBytes()) {
		return fmt.Errorf("hash mismatch: calculated %x, got %x", calculatedHash, block.GetHashBytes())
	}

	return nil
}

// validateProofOfWork ensures the hash meets the difficulty target
func (v *PoWValidator) validateProofOfWork(block *blockchain.Block) error {
	// Get difficulty as uint64
	difficulty := block.GetDifficultyUint64()

	// Use the built-in function to check if hash meets difficulty
	if !hash.MeetsTargetDifficulty(block.GetHashBytes(), difficulty) {
		blockHashDifficulty := hash.GetDifficultyFromHash(block.GetHashBytes())
		return fmt.Errorf("block hash %x does not meet difficulty target (required: %d, actual: %d leading zeros)",
			block.GetHashBytes(), difficulty, blockHashDifficulty)
	}

	// Additional check: count leading zeros
	leadingZeros := hash.CountLeadingZeros(block.GetHashBytes())
	requiredZeros := difficulty / 4 // Approximate required leading zero bits

	if uint64(leadingZeros) < requiredZeros {
		return fmt.Errorf("insufficient proof of work: %d leading zeros, required ~%d",
			leadingZeros, requiredZeros)
	}

	return nil
}

// validatePreviousHash ensures the block correctly links to the previous block
func (v *PoWValidator) validatePreviousHash(block *blockchain.Block, previousBlock interfaces.Block) error {
	prevHash, err := previousBlock.ComputeHash()
	if err != nil {
		return fmt.Errorf("failed to compute previous block hash: %w", err)
	}

	expectedHashStr := hex.EncodeToString(prevHash)
	if block.GetPreviousHash() != expectedHashStr {
		return fmt.Errorf("previous hash mismatch: expected %s, got %s",
			expectedHashStr, block.GetPreviousHash())
	}
	return nil
}

// validateBlockIndex ensures the block index is correct in the chain
func (v *PoWValidator) validateBlockIndex(block *blockchain.Block, previousBlocks []interfaces.Block) error {
	expectedIndex := uint64(len(previousBlocks))

	if block.GetIndex() != expectedIndex {
		return fmt.Errorf("invalid block index: expected %d, got %d", expectedIndex, block.GetIndex())
	}

	return nil
}

// ValidateBlockInChain validates a block with chain context (previous block and chain height)
// This provides full validation including chain linkage and index verification
func (v *PoWValidator) ValidateBlockInChain(block *blockchain.Block, previousBlock *blockchain.Block, chainHeight int) error {
	// 1. Validate hash integrity
	if err := v.validateHashIntegrity(block); err != nil {
		return fmt.Errorf("hash integrity failed: %w", err)
	}

	// 2. Validate Proof of Work
	if err := v.validateProofOfWork(block); err != nil {
		return fmt.Errorf("proof of work failed: %w", err)
	}

	// 3. Validate previous hash linkage
	if previousBlock != nil {
		prevHash, err := previousBlock.CalculateHash()
		if err != nil {
			return fmt.Errorf("failed to calculate previous block hash: %w", err)
		}

		expectedPrevHash := hex.EncodeToString(prevHash)
		if block.GetPreviousHash() != expectedPrevHash {
			return fmt.Errorf("previous hash mismatch: expected %s, got %s",
				expectedPrevHash, block.GetPreviousHash())
		}
	} else {
		// Genesis block should have empty previous hash
		if block.GetPreviousHash() != "" && block.GetPreviousHash() != "0" {
			return fmt.Errorf("genesis block should have empty or zero previous hash, got %s",
				block.GetPreviousHash())
		}
	}

	// 4. Validate block index
	expectedIndex := uint64(chainHeight)
	if block.GetIndex() != expectedIndex {
		return fmt.Errorf("invalid block index: expected %d, got %d",
			expectedIndex, block.GetIndex())
	}

	// 5. Validate timestamp (should be after previous block)
	if previousBlock != nil {
		prevBlockTime := previousBlock.GetTimestamp()
		if !block.GetTimestamp().After(prevBlockTime) {
			return fmt.Errorf("block timestamp must be after previous block: current %v, previous %v",
				block.GetTimestamp(), prevBlockTime)
		}
	}

	return nil
}

// ValidateChain validates an entire blockchain
func (v *PoWValidator) ValidateChain(ctx context.Context, blocks []interfaces.Block) interfaces.ValidationResult {
	startTime := time.Now()
	result := interfaces.ValidationResult{
		Valid:         true,
		Score:         100.0,
		ValidatorName: v.name,
		Errors:        []interfaces.ValidationError{},
		Warnings:      []interfaces.ValidationWarning{},
	}

	if len(blocks) == 0 {
		result.Valid = false
		result.Score = 0
		result.Errors = append(result.Errors, interfaces.ValidationError{
			Code:     "EMPTY_BLOCKCHAIN",
			Message:  "empty blockchain",
			Severity: interfaces.SeverityCritical,
			Field:    "blocks",
		})
		result.Duration = time.Since(startTime).Nanoseconds()
		return result
	}

	// Validate each block using our comprehensive chain validation
	for i, block := range blocks {
		powBlock, ok := block.(*blockchain.Block)
		if !ok {
			result.Valid = false
			result.Score = 0
			result.Errors = append(result.Errors, interfaces.ValidationError{
				Code:     "INVALID_BLOCK_TYPE",
				Message:  fmt.Sprintf("block %d: invalid type", i),
				Severity: interfaces.SeverityCritical,
				Field:    fmt.Sprintf("block[%d]", i),
			})
			continue
		}

		// Use our comprehensive chain validation method
		var previousBlock *blockchain.Block
		if i > 0 {
			previousBlock, _ = blocks[i-1].(*blockchain.Block)
		}

		if err := v.ValidateBlockInChain(powBlock, previousBlock, i); err != nil {
			result.Valid = false
			result.Score = 0
			result.Errors = append(result.Errors, interfaces.ValidationError{
				Code:     "BLOCK_VALIDATION_FAILED",
				Message:  fmt.Sprintf("block %d: %v", i, err),
				Severity: interfaces.SeverityCritical,
				Field:    fmt.Sprintf("block[%d]", i),
			})
		}
	}

	if result.Score < 0 {
		result.Score = 0
	}

	result.Duration = time.Since(startTime).Nanoseconds()
	return result
}

