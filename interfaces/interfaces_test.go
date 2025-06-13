package interfaces_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/zde37/forge/interfaces"
	"github.com/zde37/forge/mocks"
	"go.uber.org/mock/gomock"
)

// TestConsensusInterface verifies the Consensus interface can be mocked
func TestConsensusInterface(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Create mock consensus
	consensus := mocks.NewMockConsensus(ctrl)

	// Test basic consensus operations
	ctx := context.Background()

	consensus.EXPECT().Start(ctx).Return(nil)
	consensus.EXPECT().Stop().Return(nil)
	consensus.EXPECT().GetConsensusType().Return("TestConsensus")
	consensus.EXPECT().GetDifficulty().Return(uint64(4))

	// Execute the expectations
	err := consensus.Start(ctx)
	require.NoError(t, err, "Failed to start consensus")

	err = consensus.Stop()
	require.NoError(t, err, "Failed to stop consensus")

	consensusType := consensus.GetConsensusType()
	assert.Equal(t, "TestConsensus", consensusType, "Expected consensus type 'TestConsensus'")

	difficulty := consensus.GetDifficulty()
	assert.Equal(t, uint64(4), difficulty, "Expected difficulty 4")
}

// TestBlockInterface verifies the Block interface can be mocked
func TestBlockInterface(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	block := mocks.NewMockBlock(ctrl)

	// Set expectations
	block.EXPECT().GetIndex().Return(uint64(1))
	block.EXPECT().GetData().Return([]byte("test data"))

	// Test Hashable interface methods (Block now embeds Hashable)
	expectedHash := []byte("abc123hash")
	block.EXPECT().ComputeHash().Return(expectedHash, nil)
	block.EXPECT().GetCachedHash().Return(expectedHash)
	block.EXPECT().GetHashableBytes().Return([]byte("test block data"), nil)

	// Test basic getters
	assert.Equal(t, uint64(1), block.GetIndex(), "Expected index 1")

	assert.Equal(t, "test data", string(block.GetData()), "Expected 'test data'")

	// Test hash computation
	hash, err := block.ComputeHash()
	assert.NoError(t, err, "ComputeHash failed")
	assert.Equal(t, string(expectedHash), string(hash), "Expected hash to match")

	// Test GetHashableBytes
	bytes, err := block.GetHashableBytes()
	assert.NoError(t, err, "GetHashableBytes failed")
	assert.Equal(t, "test block data", string(bytes), "Expected 'test block data'")

	// Test GetCachedHash
	cachedHash := block.GetCachedHash()
	assert.Equal(t, string(expectedHash), string(cachedHash), "Expected cached hash to match")
}

// TestHashableInterface verifies the Hashable interface can be mocked
func TestHashableInterface(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	hashable := mocks.NewMockHashable(ctrl)

	// Set expectations
	hashable.EXPECT().GetHashableBytes().Return([]byte("hashable data"), nil)
	hashable.EXPECT().ComputeHash().Return([]byte("computed_hash"), nil)

	bytes, err := hashable.GetHashableBytes()
	require.NoError(t, err, "GetHashableBytes failed")

	assert.Equal(t, "hashable data", string(bytes), "Expected 'hashable data'")

	hash, err := hashable.ComputeHash()
	require.NoError(t, err, "ComputeHash failed")

	assert.NotEmpty(t, hash, "ComputeHash returned empty hash")
}

// TestValidatorInterface verifies the Validator interface can be mocked
func TestValidatorInterface(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	validator := mocks.NewMockValidator(ctrl)
	block := mocks.NewMockBlock(ctrl)

	// Set expectations
	validator.EXPECT().GetName().Return("TestValidator")
	validator.EXPECT().IsEnabled().Return(true)
	validator.EXPECT().Validate(gomock.Any(), block).Return(interfaces.ValidationResult{
		Valid:         true,
		Score:         100.0,
		ValidatorName: "TestValidator",
	})

	assert.Equal(t, "TestValidator", validator.GetName(), "Expected name 'TestValidator'")

	assert.True(t, validator.IsEnabled(), "Expected validator to be enabled")

	ctx := context.Background()
	result := validator.Validate(ctx, block)
	assert.True(t, result.Valid, "Expected validation to pass")
}

// TestWorkerInterface verifies the Worker interface can be mocked
func TestWorkerInterface(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	worker := mocks.NewMockWorker(ctrl)

	// Set expectations
	worker.EXPECT().GetID().Return("worker1").AnyTimes()
	worker.EXPECT().GetThroughput().Return(1000000.0).AnyTimes()
	worker.EXPECT().Start(gomock.Any()).Return(nil)
	worker.EXPECT().IsRunning().Return(true).Times(1)
	worker.EXPECT().Stop().Return(nil)
	worker.EXPECT().IsRunning().Return(false).Times(1)

	assert.Equal(t, "worker1", worker.GetID(), "Expected ID 'worker1'")

	assert.Equal(t, 1000000.0, worker.GetThroughput(), "Expected throughput 1000000")

	// Test starting and stopping
	ctx := context.Background()
	err := worker.Start(ctx)
	require.NoError(t, err, "Failed to start worker")

	assert.True(t, worker.IsRunning(), "Expected worker to be running after Start()")

	err = worker.Stop()
	require.NoError(t, err, "Failed to stop worker")

	assert.False(t, worker.IsRunning(), "Expected worker to be stopped after Stop()")
}

// TestWorkPackageInterface verifies the WorkPackage interface can be mocked
func TestWorkPackageInterface(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	work := mocks.NewMockWorkPackage(ctrl)

	// Set expectations
	work.EXPECT().GetJobID().Return("job123")
	work.EXPECT().GetDifficulty().Return(uint64(4))
	work.EXPECT().GetTimeout().Return(30 * time.Second)

	assert.Equal(t, "job123", work.GetJobID(), "Expected job ID 'job123'")

	assert.Equal(t, uint64(4), work.GetDifficulty(), "Expected difficulty 4")

	assert.Equal(t, 30*time.Second, work.GetTimeout(), "Expected timeout 30s")
}

// TestWorkResultInterface verifies the WorkResult interface can be mocked
func TestWorkResultInterface(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	result := mocks.NewMockWorkResult(ctrl)

	// Set expectations
	result.EXPECT().GetProof().Return([]byte("proof_data"))
	result.EXPECT().GetDuration().Return(5 * time.Second)
	result.EXPECT().GetThroughput().Return(200000.0)

	assert.Equal(t, "proof_data", string(result.GetProof()), "Expected proof 'proof_data'")

	assert.Equal(t, 5*time.Second, result.GetDuration(), "Expected duration 5s")

	assert.Equal(t, 200000.0, result.GetThroughput(), "Expected throughput 200000")
}

// TestValidationPipeline verifies the ValidationPipeline interface can be mocked
func TestValidationPipeline(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	pipeline := mocks.NewMockValidationPipeline(ctrl)
	validator := mocks.NewMockValidator(ctrl)
	block := mocks.NewMockBlock(ctrl)

	// Set expectations
	validator.EXPECT().GetName().Return("TestValidator").AnyTimes()
	pipeline.EXPECT().AddValidator(validator).Return(nil)
	pipeline.EXPECT().GetValidators().Return([]interfaces.Validator{validator})
	pipeline.EXPECT().Execute(gomock.Any(), block).Return(interfaces.ValidationResult{
		Valid: true,
		Score: 100.0,
	})

	err := pipeline.AddValidator(validator)
	require.NoError(t, err, "Failed to add validator")

	validators := pipeline.GetValidators()
	assert.Len(t, validators, 1, "Expected 1 validator")

	ctx := context.Background()
	result := pipeline.Execute(ctx, block)
	assert.True(t, result.Valid, "Expected pipeline validation to pass")
}

// TestWorkerPool verifies the WorkerPool interface can be mocked
func TestWorkerPool(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	pool := mocks.NewMockWorkerPool(ctrl)
	worker := mocks.NewMockWorker(ctrl)

	// Set expectations
	worker.EXPECT().GetID().Return("worker1").AnyTimes()
	worker.EXPECT().GetThroughput().Return(1000000.0).AnyTimes()

	pool.EXPECT().AddWorker(worker).Return(nil)
	pool.EXPECT().GetWorkers().Return([]interfaces.Worker{worker})

	err := pool.AddWorker(worker)
	require.NoError(t, err, "Failed to add worker")

	workers := pool.GetWorkers()
	assert.Len(t, workers, 1, "Expected 1 worker")
}

// TestInterfaceComposition verifies that interfaces work well together
func TestInterfaceComposition(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Create mocked components
	consensus := mocks.NewMockConsensus(ctrl)
	validator := mocks.NewMockValidator(ctrl)
	worker := mocks.NewMockWorker(ctrl)
	block := mocks.NewMockBlock(ctrl)

	// Set expectations for the composition test
	validator.EXPECT().GetName().Return("BlockValidator").AnyTimes()
	worker.EXPECT().GetID().Return("worker1").AnyTimes()

	consensus.EXPECT().RegisterValidator(validator).Return(nil)
	consensus.EXPECT().RegisterWorker(worker).Return(nil)
	consensus.EXPECT().ValidateBlock(block).Return(nil)
	consensus.EXPECT().GetConsensusType().Return("TestConsensus")

	// Test the composition
	err := consensus.RegisterValidator(validator)
	require.NoError(t, err, "Failed to register validator")

	err = consensus.RegisterWorker(worker)
	require.NoError(t, err, "Failed to register worker")

	err = consensus.ValidateBlock(block)
	require.NoError(t, err, "Block validation failed")

	assert.Equal(t, "TestConsensus", consensus.GetConsensusType(), "Expected consensus type 'TestConsensus'")
}

// TestHasherInterface verifies the Hasher interface can be mocked
func TestHasherInterface(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	hasher := mocks.NewMockHasher(ctrl)

	// Set expectations
	hasher.EXPECT().GetAlgorithm().Return("SHA256")
	hasher.EXPECT().GetHashSize().Return(32)
	hasher.EXPECT().IsSecure().Return(true)
	hasher.EXPECT().Hash([]byte("test data")).Return(make([]byte, 32), nil)

	assert.Equal(t, "SHA256", hasher.GetAlgorithm(), "Expected algorithm 'SHA256'")

	assert.Equal(t, 32, hasher.GetHashSize(), "Expected hash size 32")

	assert.True(t, hasher.IsSecure(), "Expected SHA256 to be secure")

	data := []byte("test data")
	hash, err := hasher.Hash(data)
	require.NoError(t, err, "Hash failed")

	assert.Len(t, hash, 32, "Expected hash length 32")
}

// TestWorkerListener verifies the WorkerListener interface design
func TestWorkerListener(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Create mock WorkerListener using generated mocks
	listener := mocks.NewMockWorkerListener(ctrl)

	// Create mock WorkPackage and WorkResult for testing
	mockWorkPackage := mocks.NewMockWorkPackage(ctrl)
	mockWorkResult := mocks.NewMockWorkResult(ctrl)

	// Set expectations for the mock
	mockWorkPackage.EXPECT().GetJobID().Return("job123").AnyTimes()
	mockWorkResult.EXPECT().GetJobID().Return("job123").AnyTimes()

	// Test OnWorkStarted
	listener.EXPECT().OnWorkStarted("worker1", mockWorkPackage).Times(1)
	listener.OnWorkStarted("worker1", mockWorkPackage)

	// Test OnWorkProgress with float64
	listener.EXPECT().OnWorkProgress("worker1", 50.5).Times(1)
	listener.OnWorkProgress("worker1", 50.5)

	// Test OnWorkCompleted with workerID and result
	listener.EXPECT().OnWorkCompleted("worker1", mockWorkResult).Times(1)
	listener.OnWorkCompleted("worker1", mockWorkResult)

	// Test OnWorkFailed
	listener.EXPECT().OnWorkFailed("worker1", gomock.Any()).Times(1)
	listener.OnWorkFailed("worker1", nil)

	// Test OnWorkCancelled
	listener.EXPECT().OnWorkCancelled("worker1").Times(1)
	listener.OnWorkCancelled("worker1")

	// Test the new OnThroughputUpdated method
	listener.EXPECT().OnThroughputUpdated("worker1", 1000000.0).Times(1)
	listener.OnThroughputUpdated("worker1", 1000000.0)
}
