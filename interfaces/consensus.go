package interfaces

import (
	"context"
	"time"
)

// Consensus defines the core interface for any consensus mechanism.
// This is the main interface that allows different consensus algorithms
// (PoW, PoS, etc.) to be plugged into a system.
type Consensus interface {
	// Start begins the consensus mechanism operations
	Start(ctx context.Context) error

	// Stop gracefully shuts down the consensus mechanism
	Stop() error

	// ValidateBlock checks if a block meets the consensus rules
	ValidateBlock(block Block) error

	// ProposeBlock creates a new block proposal according to consensus rules
	ProposeBlock(data []byte) (Block, error)

	// GetDifficulty returns the current consensus difficulty/threshold
	GetDifficulty() any

	// AdjustDifficulty recalculates difficulty based on consensus rules
	AdjustDifficulty(blocks []Block) error

	// GetConsensusType returns the type of consensus (e.g., "PoW", "PoS")
	GetConsensusType() string

	// GetStatus returns the current status of the consensus mechanism
	GetStatus() ConsensusStatus

	// RegisterValidator adds a validator to the consensus mechanism
	RegisterValidator(validator Validator) error

	// RegisterWorker adds a worker to the consensus mechanism
	// Workers process consensus tasks (mining in PoW, validating in PoS, etc.)
	RegisterWorker(worker Worker) error

	// OnBlockAccepted is called when a block is accepted by the network
	OnBlockAccepted(block Block) error

	// OnBlockRejected is called when a block is rejected
	OnBlockRejected(block Block, reason error) error

	// GetMetrics returns consensus-related metrics for monitoring
	GetMetrics() ConsensusMetrics
}

// ConsensusStatus represents the current state of the consensus mechanism
type ConsensusStatus struct {
	// Active indicates if consensus is currently running
	Active bool `json:"active"`

	// CurrentHeight is the current blockchain height
	CurrentHeight uint64 `json:"current_height"`

	// LastBlockTime is when the last block was produced
	LastBlockTime time.Time `json:"last_block_time"`

	// Participants is the number of active consensus participants
	Participants int `json:"participants"`

	// Health indicates the health status of consensus
	Health HealthStatus `json:"health"`

	// Additional status information
	Details map[string]any `json:"details,omitempty"`
}

// HealthStatus represents the health state of the consensus mechanism
type HealthStatus string

const (
	// HealthHealthy indicates consensus is operating normally
	HealthHealthy HealthStatus = "healthy"

	// HealthDegraded indicates consensus is operational but with issues
	HealthDegraded HealthStatus = "degraded"

	// HealthUnhealthy indicates consensus has critical issues
	HealthUnhealthy HealthStatus = "unhealthy"
)

// ConsensusMetrics contains metrics for monitoring consensus performance
type ConsensusMetrics struct {
	// BlocksProposed is the total number of blocks proposed
	BlocksProposed uint64 `json:"blocks_proposed"`

	// BlocksAccepted is the total number of blocks accepted
	BlocksAccepted uint64 `json:"blocks_accepted"`

	// BlocksRejected is the total number of blocks rejected
	BlocksRejected uint64 `json:"blocks_rejected"`

	// AverageBlockTime is the average time between blocks
	AverageBlockTime time.Duration `json:"average_block_time"`

	// LastBlockTime is the timestamp of the last block
	LastBlockTime time.Time `json:"last_block_time"`

	// ConsensusRounds is the number of consensus rounds completed
	ConsensusRounds uint64 `json:"consensus_rounds"`

	// FailedRounds is the number of failed consensus rounds
	FailedRounds uint64 `json:"failed_rounds"`

	// Additional metrics specific to consensus type
	CustomMetrics map[string]any `json:"custom_metrics,omitempty"`
}
