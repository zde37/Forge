package miner

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/zde37/forge/hash"
	"github.com/zde37/forge/interfaces"
	"github.com/zde37/forge/worker"
	"github.com/zde37/forge/examples/proof-of-work/pkg/blockchain"
)

// Miner implements the Worker interface for Proof of Work mining
type Miner struct {
	*worker.BaseWorker
	hashRate uint64 // hashes per second
}

// NewMiner creates a new PoW miner
func NewMiner(id string) *Miner {
	return &Miner{
		BaseWorker: worker.NewBaseWorker(id, "pow-miner"),
		hashRate:   0,
	}
}

// Process performs Proof of Work mining
func (m *Miner) Process(ctx context.Context, work interfaces.WorkPackage) (interfaces.WorkResult, error) {
	start := time.Now()

	// Check if worker is enabled and running
	if !m.IsEnabled() {
		return nil, fmt.Errorf("miner %s is disabled", m.GetID())
	}

	if !m.IsRunning() {
		return nil, fmt.Errorf("miner %s is not running", m.GetID())
	}

	// Get the block template from work package
	block := work.GetBlockTemplate()
	if block == nil {
		return nil, fmt.Errorf("no block template in work package")
	}

	// Type assert to our PoW block
	powBlock, ok := block.(*blockchain.Block)
	if !ok {
		return nil, fmt.Errorf("invalid block type, expected *blockchain.Block")
	}

	// Get target difficulty
	target := work.GetTarget()
	difficulty := work.GetDifficulty()

	// Mine the block
	minedBlock, nonce, found := m.mineBlock(ctx, powBlock, target, difficulty)
	if !found {
		return nil, fmt.Errorf("mining cancelled or failed")
	}

	// Calculate duration and hash rate
	duration := time.Since(start)
	hashRate := float64(nonce) / duration.Seconds()

	// Create result
	result := worker.NewBasicWorkResult(work.GetJobID(), m.GetID(), minedBlock)
	result.SetDuration(duration)
	result.SetThroughput(hashRate)
	result.SetMetadata("nonce", nonce)
	result.SetMetadata("hash_rate", hashRate)
	result.SetMetadata("hashes_computed", nonce)

	return result, nil
}

// mineBlock performs the actual Proof of Work algorithm
func (m *Miner) mineBlock(ctx context.Context, block *blockchain.Block, target []byte, difficulty uint64) (*blockchain.Block, uint64, bool) {
	// Clone the block to avoid modifying the original
	workBlock := block.Clone().(*blockchain.Block)

	var nonce uint64
	for nonce = 0; nonce < math.MaxUint64; nonce++ {
		// Check for cancellation
		select {
		case <-ctx.Done():
			return nil, nonce, false
		default:
		}

		// Set the current nonce
		workBlock.SetNonce(nonce)

		// Calculate hash
		blockHash, err := workBlock.CalculateHash()
		if err != nil {
			continue
		}

		// Check if hash meets difficulty target using the proper function
		if hash.MeetsTargetDifficulty(blockHash, difficulty) {
			// Found a valid hash!
			workBlock.SetHashBytes(blockHash)
			workBlock.SetProposer(m.GetID())
			return workBlock, nonce, true
		}

		// Update hash rate periodically (every 10000 hashes)
		if nonce%10000 == 0 {
			m.hashRate = nonce
		}
	}

	return nil, nonce, false
}

// GetHashRate returns the current hash rate
func (m *Miner) GetHashRate() uint64 {
	return m.hashRate
}

// GetThroughput returns the current work throughput (hashes/sec for PoW)
func (m *Miner) GetThroughput() float64 {
	return float64(m.hashRate)
}

// GetWorkerCount returns the number of concurrent workers (always 1 for a single miner)
func (m *Miner) GetWorkerCount() int {
	return 1
}

// SetWorkerCount adjusts the number of concurrent workers (not supported for single miner)
func (m *Miner) SetWorkerCount(count int) error {
	// Single miner doesn't support multiple workers
	if count != 1 {
		return fmt.Errorf("miner only supports single worker mode")
	}
	return nil
}

// Start starts the miner
func (m *Miner) Start(ctx context.Context) error {
	err := m.BaseWorker.Start(ctx)
	if err != nil {
		return err
	}
	m.hashRate = 0
	return nil
}

// Stop stops the miner
func (m *Miner) Stop() error {
	err := m.BaseWorker.Stop()
	if err != nil {
		return err
	}
	m.hashRate = 0
	return nil
}
