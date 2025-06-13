package consensus

import (
	"bytes"
	"context"
	"fmt"
	"math"
	"sync"
	"time"

	"encoding/hex"

	"github.com/zde37/forge/examples/proof-of-work/pkg/blockchain"
	"github.com/zde37/forge/examples/proof-of-work/pkg/miner"
	"github.com/zde37/forge/examples/proof-of-work/pkg/validator"
	"github.com/zde37/forge/hash"
	"github.com/zde37/forge/interfaces"
	"github.com/zde37/forge/plugin"
	"github.com/zde37/forge/validation"
	"github.com/zde37/forge/worker"
)

// ProofOfWork implements a complete PoW consensus using the Forge framework
type ProofOfWork struct {
	mu sync.RWMutex

	// Core components from Forge
	workerPool interfaces.WorkerPool
	pipeline   interfaces.ValidationPipeline
	eventBus   *plugin.EventBus

	// PoW specific components
	validator          *validator.PoWValidator
	difficultyAdjuster *DifficultyAdjuster

	// Blockchain state
	chain           []*blockchain.Block
	currentBlock    *blockchain.Block
	pendingTxs      [][]byte
	miningInProgress bool

	// Configuration
	numMiners          int
	blockReward        uint64
	currentDifficulty  uint64
}

// NewProofOfWork creates a new Proof of Work consensus instance
func NewProofOfWork(numMiners int) *ProofOfWork {
	// Create event bus
	eventBus := plugin.NewEventBus()

	// Create validation pipeline
	pipeline := validation.NewSequentialPipeline()

	// Create PoW validator
	powValidator := validator.NewPoWValidator()
	pipeline.AddValidator(powValidator)

	// Create worker pool
	workerPool := worker.NewWorkerPool(numMiners, interfaces.StrategyRoundRobin)

	// Create difficulty adjuster
	difficultyAdjuster := NewDifficultyAdjuster()

	pow := &ProofOfWork{
		workerPool:         workerPool,
		pipeline:           pipeline,
		eventBus:           eventBus,
		validator:          powValidator,
		difficultyAdjuster: difficultyAdjuster,
		chain:              make([]*blockchain.Block, 0),
		pendingTxs:         make([][]byte, 0),
		numMiners:          numMiners,
		blockReward:        50, // 50 coins per block
		currentDifficulty:  16, // Start with moderate difficulty (16 leading zero bits)
		miningInProgress:   false,
	}

	// Add miners to the pool
	for i := 0; i < numMiners; i++ {
		minerID := fmt.Sprintf("miner-%d", i)
		miner := miner.NewMiner(minerID)
		workerPool.AddWorker(miner)
	}

	return pow
}

// Start starts the PoW consensus
func (pow *ProofOfWork) Start(ctx context.Context) error {
	pow.mu.Lock()
	defer pow.mu.Unlock()

	// Start the worker pool
	if err := pow.workerPool.Start(ctx); err != nil {
		return fmt.Errorf("failed to start worker pool: %w", err)
	}

	// Create genesis block if chain is empty
	if len(pow.chain) == 0 {
		genesis := pow.createGenesisBlock()
		pow.chain = append(pow.chain, genesis)

		// Publish genesis block event
		pow.eventBus.Publish(&plugin.Event{
			Type:      "block.created",
			Data:      genesis,
			Timestamp: time.Now(),
		})
	}

	return nil
}

// Stop stops the PoW consensus
func (pow *ProofOfWork) Stop() error {
	pow.mu.Lock()
	defer pow.mu.Unlock()

	// Stop mining
	pow.miningInProgress = false

	// Stop the worker pool
	ctx := context.Background()
	if err := pow.workerPool.Stop(ctx); err != nil {
		return fmt.Errorf("failed to stop worker pool: %w", err)
	}

	// Close event bus
	pow.eventBus.Close()

	return nil
}

// createGenesisBlock creates the first block in the chain
func (pow *ProofOfWork) createGenesisBlock() *blockchain.Block {
	genesis := blockchain.NewBlock(0, []byte("Genesis Block"), []byte{}, pow.currentDifficulty)

	// Properly mine the genesis block
	var nonce uint64
	for nonce = 0; nonce < math.MaxUint64; nonce++ {
		genesis.SetNonce(nonce)
		blockHash, err := genesis.CalculateHash()
		if err != nil {
			continue
		}

		// Check if hash meets difficulty
		if hash.MeetsTargetDifficulty(blockHash, pow.currentDifficulty) {
			genesis.SetHashBytes(blockHash)
			genesis.SetProposer("genesis-miner")
			break
		}
	}

	return genesis
}

// AddTransaction adds a transaction to the pending pool
func (pow *ProofOfWork) AddTransaction(tx []byte) {
	pow.mu.Lock()
	defer pow.mu.Unlock()

	pow.pendingTxs = append(pow.pendingTxs, tx)

	// Publish transaction event
	pow.eventBus.Publish(&plugin.Event{
		Type:      "transaction.added",
		Data:      tx,
		Timestamp: time.Now(),
	})
}

// MineBlock starts mining a new block
func (pow *ProofOfWork) MineBlock(ctx context.Context) (*blockchain.Block, error) {
	pow.mu.Lock()

	if pow.miningInProgress {
		pow.mu.Unlock()
		return nil, fmt.Errorf("mining already in progress")
	}

	if len(pow.pendingTxs) == 0 {
		pow.mu.Unlock()
		return nil, fmt.Errorf("no transactions to mine")
	}

	pow.miningInProgress = true

	// Get the last block
	lastBlock := pow.chain[len(pow.chain)-1]

	// Calculate next difficulty
	var blocks []interfaces.Block
	for _, b := range pow.chain {
		blocks = append(blocks, b)
	}
	nextDifficulty := pow.difficultyAdjuster.CalculateNextDifficulty(blocks)

	// Create new block template
	blockData := pow.createBlockData(pow.pendingTxs)
	newBlock := blockchain.NewBlock(
		uint64(len(pow.chain)),
		blockData,
		lastBlock.GetHashBytes(),
		nextDifficulty,
	)

	// Clear pending transactions
	pow.pendingTxs = [][]byte{}

	pow.mu.Unlock()

	// Create work package
	workPackage := worker.NewBasicWorkPackage(
		fmt.Sprintf("block-%d", newBlock.GetIndex()),
		"pow-mining",
		blockData,
	)
	workPackage.SetBlockTemplate(newBlock)
	target := pow.difficultyAdjuster.GetTargetFromDifficulty(nextDifficulty)
	workPackage.SetTarget(target.Bytes())
	workPackage.SetDifficulty(nextDifficulty)

	// Submit to worker pool for mining
	if err := pow.workerPool.Submit(workPackage); err != nil {
		pow.mu.Lock()
		pow.miningInProgress = false
		pow.mu.Unlock()
		return nil, fmt.Errorf("failed to submit work: %w", err)
	}

	// Wait for result
	result, err := pow.workerPool.GetResult(ctx)
	if err != nil {
		pow.mu.Lock()
		pow.miningInProgress = false
		pow.mu.Unlock()
		return nil, fmt.Errorf("mining failed: %w", err)
	}

	// Get the mined block from result
	minedBlock, ok := result.GetBlock().(*blockchain.Block)
	if !ok {
		pow.mu.Lock()
		pow.miningInProgress = false
		pow.mu.Unlock()
		return nil, fmt.Errorf("invalid block type in result")
	}

	// Validate the mined block with basic validation first
	validationResult := pow.validator.Validate(ctx, minedBlock)
	if !validationResult.Valid {
		pow.mu.Lock()
		pow.miningInProgress = false
		pow.mu.Unlock()
		errorMessages := ""
		for _, err := range validationResult.Errors {
			errorMessages += err.Message + "; "
		}
		return nil, fmt.Errorf("block validation failed: %s", errorMessages)
	}

	// Now perform chain-aware validation with full context
	pow.mu.RLock()
	var previousBlock *blockchain.Block
	if len(pow.chain) > 0 {
		previousBlock = pow.chain[len(pow.chain)-1]
	}
	chainHeight := len(pow.chain)
	pow.mu.RUnlock()

	if err := pow.validator.ValidateBlockInChain(minedBlock, previousBlock, chainHeight); err != nil {
		pow.mu.Lock()
		pow.miningInProgress = false
		pow.mu.Unlock()
		return nil, fmt.Errorf("chain validation failed: %w", err)
	}

	// Add to chain
	pow.mu.Lock()
	pow.chain = append(pow.chain, minedBlock)
	pow.currentDifficulty = nextDifficulty
	pow.miningInProgress = false
	pow.mu.Unlock()

	// Publish block mined event
	pow.eventBus.Publish(&plugin.Event{
		Type:      "block.mined",
		Data:      minedBlock,
		Timestamp: time.Now(),
		Metadata: map[string]any{
			"miner_id":  result.GetWorkerID(),
			"hash_rate": result.GetThroughput(),
			"duration":  result.GetDuration(),
		},
	})

	return minedBlock, nil
}

// createBlockData combines transactions into block data
func (pow *ProofOfWork) createBlockData(txs [][]byte) []byte {
	if len(txs) == 0 {
		return []byte{}
	}

	// Join transactions with newline separator
	return bytes.Join(txs, []byte("\n"))
}

// GetChain returns the current blockchain
func (pow *ProofOfWork) GetChain() []*blockchain.Block {
	pow.mu.RLock()
	defer pow.mu.RUnlock()

	// Return a copy to prevent external modification
	chain := make([]*blockchain.Block, len(pow.chain))
	copy(chain, pow.chain)
	return chain
}

// GetCurrentDifficulty returns the current mining difficulty
func (pow *ProofOfWork) GetCurrentDifficulty() uint64 {
	pow.mu.RLock()
	defer pow.mu.RUnlock()
	return pow.currentDifficulty
}

// GetHashRate estimates the current network hash rate
func (pow *ProofOfWork) GetHashRate() float64 {
	pow.mu.RLock()
	defer pow.mu.RUnlock()

	var blocks []interfaces.Block
	for _, b := range pow.chain {
		blocks = append(blocks, b)
	}

	// Estimate based on last 100 blocksx
	return pow.difficultyAdjuster.EstimateHashRate(blocks, 100)
}

// GetPendingTransactionCount returns the number of pending transactions
func (pow *ProofOfWork) GetPendingTransactionCount() int {
	pow.mu.RLock()
	defer pow.mu.RUnlock()
	return len(pow.pendingTxs)
}

// GetAverageBlockTime returns the average time between blocks
func (pow *ProofOfWork) GetAverageBlockTime() time.Duration {
	pow.mu.RLock()
	defer pow.mu.RUnlock()

	var blocks []interfaces.Block
	for _, b := range pow.chain {
		blocks = append(blocks, b)
	}

	// Calculate based on last 100 blocks
	return pow.difficultyAdjuster.GetAverageBlockTime(blocks, 100)
}

// ValidateChain validates the entire blockchain
func (pow *ProofOfWork) ValidateChain(ctx context.Context) error {
	pow.mu.RLock()
	defer pow.mu.RUnlock()

	// Validate each block
	for i, block := range pow.chain {
		result := pow.validator.Validate(ctx, block)
		if !result.Valid {
			errorMessages := ""
			for _, err := range result.Errors {
				errorMessages += err.Message + "; "
			}
			return fmt.Errorf("block %d validation failed: %s", i, errorMessages)
		}
	}

	return nil
}

// GetEventBus returns the event bus for subscribing to consensus events
func (pow *ProofOfWork) GetEventBus() *plugin.EventBus {
	return pow.eventBus
}

// ValidateBlock checks if a block meets the consensus rules
func (pow *ProofOfWork) ValidateBlock(block interfaces.Block) error {
	pow.mu.RLock()
	defer pow.mu.RUnlock()

	// Validate using the PoW validator
	ctx := context.Background()
	result := pow.validator.Validate(ctx, block)
	if !result.Valid {
		errorMessages := ""
		for _, err := range result.Errors {
			errorMessages += err.Message + "; "
		}
		return fmt.Errorf("block validation failed: %s", errorMessages)
	}

	return nil
}

// ProposeBlock creates a new block proposal according to consensus rules
func (pow *ProofOfWork) ProposeBlock(data []byte) (interfaces.Block, error) {
	pow.mu.Lock()
	defer pow.mu.Unlock()

	if pow.miningInProgress {
		return nil, fmt.Errorf("mining already in progress")
	}

	// Get the last block
	lastBlock := pow.chain[len(pow.chain)-1]

	// Calculate next difficulty
	var blocks []interfaces.Block
	for _, b := range pow.chain {
		blocks = append(blocks, b)
	}
	nextDifficulty := pow.difficultyAdjuster.CalculateNextDifficulty(blocks)

	// Create new block
	newBlock := blockchain.NewBlock(
		uint64(len(pow.chain)),
		data,
		lastBlock.GetHashBytes(),
		nextDifficulty,
	)

	return newBlock, nil
}

// GetDifficulty returns the current consensus difficulty
func (pow *ProofOfWork) GetDifficulty() any {
	pow.mu.RLock()
	defer pow.mu.RUnlock()
	return pow.currentDifficulty
}

// AdjustDifficulty recalculates difficulty based on consensus rules
func (pow *ProofOfWork) AdjustDifficulty(blocks []interfaces.Block) error {
	pow.mu.Lock()
	defer pow.mu.Unlock()

	newDifficulty := pow.difficultyAdjuster.CalculateNextDifficulty(blocks)
	pow.currentDifficulty = newDifficulty

	// Publish difficulty adjustment event
	pow.eventBus.Publish(&plugin.Event{
		Type:      "difficulty.adjusted",
		Data:      newDifficulty,
		Timestamp: time.Now(),
	})

	return nil
}

// GetConsensusType returns the type of consensus
func (pow *ProofOfWork) GetConsensusType() string {
	return "PoW"
}

// GetStatus returns the current status of the consensus mechanism
func (pow *ProofOfWork) GetStatus() interfaces.ConsensusStatus {
	pow.mu.RLock()
	defer pow.mu.RUnlock()

	activeWorkers := 0
	for _, worker := range pow.workerPool.GetWorkers() {
		if worker.IsRunning() {
			activeWorkers++
		}
	}

	lastBlockTime := time.Time{}
	if len(pow.chain) > 0 {
		lastBlockTime = pow.chain[len(pow.chain)-1].GetTimestamp()
	}

	return interfaces.ConsensusStatus{
		Active:        pow.workerPool.IsRunning(),
		Health:        interfaces.HealthHealthy,
		Participants:  activeWorkers,
		CurrentHeight: uint64(len(pow.chain)),
		LastBlockTime: lastBlockTime,
		Details: map[string]any{
			"difficulty":         pow.currentDifficulty,
			"mining_in_progress": pow.miningInProgress,
			"pending_txs":        len(pow.pendingTxs),
		},
	}
}

// RegisterValidator adds a validator to the consensus mechanism
func (pow *ProofOfWork) RegisterValidator(validator interfaces.Validator) error {
	pow.mu.Lock()
	defer pow.mu.Unlock()

	// Add validator to the pipeline
	return pow.pipeline.AddValidator(validator)
}

// RegisterWorker adds a worker to the consensus mechanism
func (pow *ProofOfWork) RegisterWorker(worker interfaces.Worker) error {
	return pow.workerPool.AddWorker(worker)
}

// OnBlockAccepted is called when a block is accepted by the network
func (pow *ProofOfWork) OnBlockAccepted(block interfaces.Block) error {
	// Publish block accepted event
	pow.eventBus.Publish(&plugin.Event{
		Type:      "block.accepted",
		Data:      block,
		Timestamp: time.Now(),
		Metadata: map[string]any{
			"block_height": block.GetIndex(),
			"block_hash":   getBlockHashString(block),
		},
	})

	return nil
}

// OnBlockRejected is called when a block is rejected
func (pow *ProofOfWork) OnBlockRejected(block interfaces.Block, reason error) error {
	// Publish block rejected event
	pow.eventBus.Publish(&plugin.Event{
		Type:      "block.rejected",
		Data:      block,
		Timestamp: time.Now(),
		Metadata: map[string]any{
			"block_height": block.GetIndex(),
			"block_hash":   getBlockHashString(block),
			"reason":       reason.Error(),
		},
	})

	return nil
}

// GetMetrics returns consensus-related metrics for monitoring
func (pow *ProofOfWork) GetMetrics() interfaces.ConsensusMetrics {
	pow.mu.RLock()
	defer pow.mu.RUnlock()

	totalBlocks := uint64(len(pow.chain))
	lastBlockTime := time.Time{}
	if len(pow.chain) > 0 {
		lastBlockTime = pow.chain[len(pow.chain)-1].GetTimestamp()
	}

	return interfaces.ConsensusMetrics{
		BlocksProposed:   totalBlocks,
		BlocksAccepted:   totalBlocks, // In this implementation, all mined blocks are accepted
		BlocksRejected:   0,            // Would need to track this
		AverageBlockTime: pow.GetAverageBlockTime(),
		LastBlockTime:    lastBlockTime,
		ConsensusRounds:  totalBlocks,
		FailedRounds:     0, // Would need to track this
		CustomMetrics: map[string]any{
			"pending_transactions": len(pow.pendingTxs),
			"block_reward":         pow.blockReward,
			"current_difficulty":   pow.currentDifficulty,
			"hash_rate":            pow.GetHashRate(),
			"num_miners":           pow.numMiners,
		},
	}
}

// getBlockHashString is a helper to get block hash as hex string
func getBlockHashString(block interfaces.Block) string {
	hash, err := block.ComputeHash()
	if err != nil {
		return ""
	}
	return hex.EncodeToString(hash)
}
