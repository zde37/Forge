package interfaces_test

import (
	"context"
	"testing"
	"time"

	"github.com/zde37/forge/interfaces"
)

// TestConsensusInterface verifies the Consensus interface design
func TestConsensusInterface(t *testing.T) {
	// This test verifies that the interface can be implemented
	var _ interfaces.Consensus = (*mockConsensus)(nil)
}

// TestBlockInterface verifies the Block interface design
func TestBlockInterface(t *testing.T) {
	var _ interfaces.Block = (*mockBlock)(nil)

	block := &mockBlock{
		index:     1,
		timestamp: time.Now(),
		prevHash:  "0000",
		data:      []byte("test data"),
	}

	// Test basic getters
	if block.GetIndex() != 1 {
		t.Errorf("Expected index 1, got %d", block.GetIndex())
	}

	if string(block.GetData()) != "test data" {
		t.Errorf("Expected 'test data', got %s", string(block.GetData()))
	}

	// Test setters
	block.SetHash("abc123")
	if block.GetHash() != "abc123" {
		t.Errorf("Expected hash 'abc123', got %s", block.GetHash())
	}
}

// TestHashableInterface verifies the Hashable interface design
func TestHashableInterface(t *testing.T) {
	var _ interfaces.Hashable = (*mockHashable)(nil)

	hashable := &mockHashable{
		data: []byte("hashable data"),
	}

	bytes, err := hashable.GetHashableBytes()
	if err != nil {
		t.Fatalf("GetHashableBytes failed: %v", err)
	}

	if string(bytes) != "hashable data" {
		t.Errorf("Expected 'hashable data', got %s", string(bytes))
	}

	hash, err := hashable.ComputeHash()
	if err != nil {
		t.Fatalf("ComputeHash failed: %v", err)
	}

	if len(hash) == 0 {
		t.Error("ComputeHash returned empty hash")
	}
}

// TestValidatorInterface verifies the Validator interface design
func TestValidatorInterface(t *testing.T) {
	var _ interfaces.Validator = (*mockValidator)(nil)

	validator := &mockValidator{
		name:    "TestValidator",
		enabled: true,
	}

	if validator.GetName() != "TestValidator" {
		t.Errorf("Expected name 'TestValidator', got %s", validator.GetName())
	}

	if !validator.IsEnabled() {
		t.Error("Expected validator to be enabled")
	}

	ctx := context.Background()
	block := &mockBlock{}

	result := validator.Validate(ctx, block)
	if !result.Valid {
		t.Error("Expected validation to pass")
	}
}

// TestWorkerInterface verifies the Worker interface design
func TestWorkerInterface(t *testing.T) {
	var _ interfaces.Worker = (*mockWorker)(nil)

	worker := &mockWorker{
		id:         "worker1",
		throughput: 1000000, // 1M ops/s
	}

	if worker.GetID() != "worker1" {
		t.Errorf("Expected ID 'worker1', got %s", worker.GetID())
	}

	if worker.GetThroughput() != 1000000 {
		t.Errorf("Expected throughput 1000000, got %f", worker.GetThroughput())
	}

	// Test starting and stopping
	ctx := context.Background()
	if err := worker.Start(ctx); err != nil {
		t.Fatalf("Failed to start worker: %v", err)
	}

	if !worker.IsRunning() {
		t.Error("Expected worker to be running after Start()")
	}

	if err := worker.Stop(); err != nil {
		t.Fatalf("Failed to stop worker: %v", err)
	}

	if worker.IsRunning() {
		t.Error("Expected worker to be stopped after Stop()")
	}
}

// TestWorkPackageInterface verifies the WorkPackage interface design
func TestWorkPackageInterface(t *testing.T) {
	var _ interfaces.WorkPackage = (*mockWorkPackage)(nil)

	work := &mockWorkPackage{
		jobID:      "job123",
		difficulty: 4,
		createdAt:  time.Now(),
	}

	if work.GetJobID() != "job123" {
		t.Errorf("Expected job ID 'job123', got %s", work.GetJobID())
	}

	if work.GetDifficulty() != 4 {
		t.Errorf("Expected difficulty 4, got %d", work.GetDifficulty())
	}

	if work.GetTimeout() != 30*time.Second {
		t.Errorf("Expected timeout 30s, got %v", work.GetTimeout())
	}
}

// TestWorkResultInterface verifies the WorkResult interface design
func TestWorkResultInterface(t *testing.T) {
	var _ interfaces.WorkResult = (*mockWorkResult)(nil)

	result := &mockWorkResult{
		proof:      []byte("proof_data"),
		metadata:   map[string]any{"iterations": 1000000},
		duration:   5 * time.Second,
		throughput: 200000,
		timestamp:  time.Now(),
	}

	if string(result.GetProof()) != "proof_data" {
		t.Errorf("Expected proof 'proof_data', got %s", string(result.GetProof()))
	}

	if result.GetDuration() != 5*time.Second {
		t.Errorf("Expected duration 5s, got %v", result.GetDuration())
	}

	if result.GetThroughput() != 200000 {
		t.Errorf("Expected throughput 200000, got %f", result.GetThroughput())
	}
}

// TestValidationPipeline verifies the ValidationPipeline interface design
func TestValidationPipeline(t *testing.T) {
	var _ interfaces.ValidationPipeline = (*mockValidationPipeline)(nil)

	pipeline := &mockValidationPipeline{
		validators: []interfaces.Validator{},
	}

	validator := &mockValidator{name: "TestValidator", enabled: true}
	if err := pipeline.AddValidator(validator); err != nil {
		t.Fatalf("Failed to add validator: %v", err)
	}

	validators := pipeline.GetValidators()
	if len(validators) != 1 {
		t.Errorf("Expected 1 validator, got %d", len(validators))
	}

	ctx := context.Background()
	block := &mockBlock{}

	result := pipeline.Execute(ctx, block)
	if !result.Valid {
		t.Error("Expected pipeline validation to pass")
	}
}

// TestWorkerPool verifies the WorkerPool interface design
func TestWorkerPool(t *testing.T) {
	var _ interfaces.WorkerPool = (*mockWorkerPool)(nil)

	pool := &mockWorkerPool{
		workers: []interfaces.Worker{},
	}

	worker := &mockWorker{id: "worker1", throughput: 1000000}
	if err := pool.AddWorker(worker); err != nil {
		t.Fatalf("Failed to add worker: %v", err)
	}

	workers := pool.GetWorkers()
	if len(workers) != 1 {
		t.Errorf("Expected 1 worker, got %d", len(workers))
	}

	if pool.GetPoolThroughput() != 1000000 {
		t.Errorf("Expected pool throughput 1000000, got %f", pool.GetPoolThroughput())
	}
}

// TestInterfaceComposition verifies that interfaces work well together
func TestInterfaceComposition(t *testing.T) {
	// Create a consensus system with all components
	consensus := &mockConsensus{
		consensusType: "TestConsensus",
		difficulty:    uint64(4),
		validators:    []interfaces.Validator{},
		workers:       []interfaces.Worker{},
	}

	// Add a validator
	validator := &mockValidator{name: "BlockValidator", enabled: true}
	if err := consensus.RegisterValidator(validator); err != nil {
		t.Fatalf("Failed to register validator: %v", err)
	}

	// Add a worker
	worker := &mockWorker{id: "worker1", throughput: 1000000}
	if err := consensus.RegisterWorker(worker); err != nil {
		t.Fatalf("Failed to register worker: %v", err)
	}

	// Create and validate a block
	block := &mockBlock{
		index:     1,
		timestamp: time.Now(),
		prevHash:  "0000",
		data:      []byte("test block"),
	}

	if err := consensus.ValidateBlock(block); err != nil {
		t.Fatalf("Block validation failed: %v", err)
	}

	// Test consensus type
	if consensus.GetConsensusType() != "TestConsensus" {
		t.Errorf("Expected consensus type 'TestConsensus', got %s", consensus.GetConsensusType())
	}
}

// TestHasherInterface verifies the Hasher interface design
func TestHasherInterface(t *testing.T) {
	var _ interfaces.Hasher = (*mockHasher)(nil)

	hasher := &mockHasher{
		algorithm: "SHA256",
		hashSize:  32,
	}

	if hasher.GetAlgorithm() != "SHA256" {
		t.Errorf("Expected algorithm 'SHA256', got %s", hasher.GetAlgorithm())
	}

	if hasher.GetHashSize() != 32 {
		t.Errorf("Expected hash size 32, got %d", hasher.GetHashSize())
	}

	if !hasher.IsSecure() {
		t.Error("Expected SHA256 to be secure")
	}

	data := []byte("test data")
	hash, err := hasher.Hash(data)
	if err != nil {
		t.Fatalf("Hash failed: %v", err)
	}

	if len(hash) != 32 {
		t.Errorf("Expected hash length 32, got %d", len(hash))
	}
}

// TestWorkerListener verifies the WorkerListener interface design
func TestWorkerListener(t *testing.T) {
	var _ interfaces.WorkerListener = (*mockWorkerListener)(nil)

	listener := &mockWorkerListener{}

	// Simulate worker events
	listener.OnWorkStarted("job123")
	if listener.lastJobStarted != "job123" {
		t.Errorf("Expected last job started 'job123', got %s", listener.lastJobStarted)
	}

	progress := interfaces.WorkProgress{
		JobID:      "job123",
		Iterations: 1000,
		Throughput: 1000000,
	}
	listener.OnWorkProgress("job123", progress)
	if listener.lastIterations != 1000 {
		t.Errorf("Expected last iterations 1000, got %d", listener.lastIterations)
	}

	result := &mockWorkResult{proof: []byte("proof")}
	listener.OnWorkCompleted(result)
	if listener.resultsCompleted != 1 {
		t.Errorf("Expected results completed 1, got %d", listener.resultsCompleted)
	}
}