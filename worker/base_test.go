package worker

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/zde37/forge/mocks"
	"go.uber.org/mock/gomock"
)

func TestNewBaseWorkerCreation(t *testing.T) {
	worker := NewBaseWorker("worker-1", "test-type")

	require.NotNil(t, worker, "NewBaseWorker returned nil")

	assert.Equal(t, "worker-1", worker.GetID(), "Expected ID 'worker-1'")

	assert.Equal(t, "test-type", worker.GetType(), "Expected type 'test-type'")

	assert.True(t, worker.IsEnabled(), "Worker should be enabled by default")

	assert.False(t, worker.IsRunning(), "Worker should not be running initially")

	assert.NotNil(t, worker.metrics, "Metrics should not be nil")

	assert.NotNil(t, worker.config, "Config should not be nil")
}

func TestBaseWorkerGetID(t *testing.T) {
	worker := NewBaseWorker("test-id", "test-type")

	id := worker.GetID()

	assert.Equal(t, "test-id", id, "Expected ID 'test-id'")
}

func TestBaseWorkerGetType(t *testing.T) {
	worker := NewBaseWorker("worker-1", "cpu-worker")

	workerType := worker.GetType()

	assert.Equal(t, "cpu-worker", workerType, "Expected type 'cpu-worker'")
}

func TestBaseWorkerEnable(t *testing.T) {
	worker := NewBaseWorker("worker-1", "test-type")

	worker.Disable()

	assert.False(t, worker.IsEnabled(), "Worker should be disabled")

	worker.Enable()

	assert.True(t, worker.IsEnabled(), "Worker should be enabled after Enable()")
}

func TestBaseWorkerDisable(t *testing.T) {
	worker := NewBaseWorker("worker-1", "test-type")

	assert.True(t, worker.IsEnabled(), "Worker should be enabled initially")

	worker.Disable()

	assert.False(t, worker.IsEnabled(), "Worker should be disabled after Disable()")
}

func TestBaseWorkerStart(t *testing.T) {
	worker := NewBaseWorker("worker-1", "test-type")

	err := worker.Start(context.Background())
	require.NoError(t, err, "Start failed")

	assert.True(t, worker.IsRunning(), "Worker should be running after Start()")
}

func TestBaseWorkerStartAlreadyRunning(t *testing.T) {
	worker := NewBaseWorker("worker-1", "test-type")

	require.NoError(t, worker.Start(context.Background()))

	err := worker.Start(context.Background())

	require.Error(t, err, "Expected error when starting already running worker")
}

func TestBaseWorkerStop(t *testing.T) {
	worker := NewBaseWorker("worker-1", "test-type")

	require.NoError(t, worker.Start(context.Background()))

	err := worker.Stop()
	require.NoError(t, err, "Stop should not fail")

	assert.False(t, worker.IsRunning(), "Worker should not be running after Stop()")
}

func TestBaseWorkerStopNotRunning(t *testing.T) {
	worker := NewBaseWorker("worker-1", "test-type")

	err := worker.Stop()

	assert.Error(t, err, "Expected error when stopping non-running worker")
}

func TestBaseWorkerIsRunning(t *testing.T) {
	worker := NewBaseWorker("worker-1", "test-type")

	assert.False(t, worker.IsRunning(), "Worker should not be running initially")

	require.NoError(t, worker.Start(context.Background()))

	assert.True(t, worker.IsRunning(), "Worker should be running after Start()")

	require.NoError(t, worker.Stop())

	assert.False(t, worker.IsRunning(), "Worker should not be running after Stop()")
}

func TestBaseWorkerConfigure(t *testing.T) {
	worker := NewBaseWorker("worker-1", "test-type")

	config := map[string]any{
		"threads": 4,
		"timeout": 1000,
		"enabled": true,
	}

	err := worker.Configure(config)
	require.NoError(t, err, "Configure failed")

	value, exists := worker.GetConfig("threads")
	assert.True(t, exists, "Config key 'threads' should exist")

	assert.Equal(t, 4, value, "Expected threads value 4")
}

func TestBaseWorkerGetConfig(t *testing.T) {
	worker := NewBaseWorker("worker-1", "test-type")

	config := map[string]any{
		"key1": "value1",
		"key2": 42,
	}

	require.NoError(t, worker.Configure(config))

	value, exists := worker.GetConfig("key1")
	assert.True(t, exists, "Config key 'key1' should exist")

	assert.Equal(t, "value1", value, "Expected 'value1'")

	_, exists = worker.GetConfig("non-existent")
	assert.False(t, exists, "Non-existent key should return exists=false")
}

func TestBaseWorkerProcess(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	worker := NewBaseWorker("worker-1", "test-type")
	require.NoError(t, worker.Start(context.Background()))

	mockBlock := mocks.NewMockBlock(ctrl)
	mockBlock.EXPECT().ComputeHash().Return([]byte("test-hash"), nil).AnyTimes()

	mockWork := mocks.NewMockWorkPackage(ctrl)
	mockWork.EXPECT().GetJobID().Return("job-1").AnyTimes()
	mockWork.EXPECT().GetBlockTemplate().Return(mockBlock).AnyTimes()

	result, err := worker.Process(context.Background(), mockWork)

	require.NoError(t, err, "Process failed")

	require.NotNil(t, result, "Result should not be nil")

	assert.Equal(t, "job-1", result.GetJobID(), "Expected job ID 'job-1'")

	assert.Equal(t, "worker-1", result.GetWorkerID(), "Expected worker ID 'worker-1'")
}

func TestBaseWorkerProcessDisabled(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	worker := NewBaseWorker("worker-1", "test-type")
	require.NoError(t, worker.Start(context.Background()))
	worker.Disable()

	mockWork := mocks.NewMockWorkPackage(ctrl)

	_, err := worker.Process(context.Background(), mockWork)

	assert.Error(t, err, "Expected error when processing with disabled worker")
}

func TestBaseWorkerProcessNotRunning(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	worker := NewBaseWorker("worker-1", "test-type")

	mockWork := mocks.NewMockWorkPackage(ctrl)

	_, err := worker.Process(context.Background(), mockWork)

	assert.Error(t, err, "Expected error when processing with non-running worker")
}

func TestBaseWorkerProcessContextCancellation(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	worker := NewBaseWorker("worker-1", "test-type")
	require.NoError(t, worker.Start(context.Background()))

	mockWork := mocks.NewMockWorkPackage(ctrl)

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	_, err := worker.Process(ctx, mockWork)

	assert.Error(t, err, "Expected context cancellation error")

	assert.Equal(t, context.Canceled, err, "Expected context.Canceled error")
}

func TestBaseWorkerGetMetrics(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	worker := NewBaseWorker("worker-1", "test-type")
	require.NoError(t, worker.Start(context.Background()))

	mockBlock := mocks.NewMockBlock(ctrl)
	mockBlock.EXPECT().ComputeHash().Return([]byte("test-hash"), nil).AnyTimes()

	mockWork := mocks.NewMockWorkPackage(ctrl)
	mockWork.EXPECT().GetJobID().Return("job-1").AnyTimes()
	mockWork.EXPECT().GetBlockTemplate().Return(mockBlock).AnyTimes()

	// Process some work
	result1, err := worker.Process(context.Background(), mockWork)
	require.NoError(t, err)
	require.NotNil(t, result1)

	result2, err := worker.Process(context.Background(), mockWork)
	require.NoError(t, err)
	require.NotNil(t, result2)

	metrics := worker.GetMetrics()

	assert.Equal(t, uint64(2), metrics.TotalIterations, "Expected 2 total iterations")

	assert.Equal(t, uint64(2), metrics.SuccessfulResults, "Expected 2 successful results")

	assert.Equal(t, uint64(0), metrics.FailedAttempts, "Expected 0 failed attempts")
}

func TestBaseWorkerReset(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	worker := NewBaseWorker("worker-1", "test-type")
	require.NoError(t, worker.Start(context.Background()))

	mockBlock := mocks.NewMockBlock(ctrl)
	mockBlock.EXPECT().ComputeHash().Return([]byte("test-hash"), nil).AnyTimes()

	mockWork := mocks.NewMockWorkPackage(ctrl)
	mockWork.EXPECT().GetJobID().Return("job-1").AnyTimes()
	mockWork.EXPECT().GetBlockTemplate().Return(mockBlock).AnyTimes()

	// Process some work
	result1, err := worker.Process(context.Background(), mockWork)
	require.NoError(t, err)
	require.NotNil(t, result1)

	result2, err := worker.Process(context.Background(), mockWork)
	require.NoError(t, err)
	require.NotNil(t, result2)

	worker.Reset()

	metrics := worker.GetMetrics()

	assert.Equal(t, uint64(0), metrics.TotalIterations, "Expected 0 total iterations after reset")

	assert.Equal(t, uint64(0), metrics.SuccessfulResults, "Expected 0 successful results after reset")

	assert.Equal(t, uint64(0), metrics.FailedAttempts, "Expected 0 failed attempts after reset")
}

func TestBaseWorkerConcurrentAccess(t *testing.T) {
	worker := NewBaseWorker("worker-1", "test-type")
	require.NoError(t, worker.Start(context.Background()))

	// Use real BasicWorkPackage instead of mocks for concurrent testing
	// to avoid gomock contention issues
	workPackages := make([]*BasicWorkPackage, 50)
	for i := 0; i < 50; i++ {
		workPackages[i] = NewBasicWorkPackage(
			fmt.Sprintf("job-%d", i),
			"test-work",
			[]byte(fmt.Sprintf("data-%d", i)),
		)
	}

	var wg sync.WaitGroup
	iterations := 50

	// Concurrent Process calls with different work packages
	for i := 0; i < iterations; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			result, err := worker.Process(context.Background(), workPackages[idx])
			assert.NoError(t, err)
			assert.NotNil(t, result)
		}(i)
	}

	// Concurrent GetMetrics calls
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			worker.GetMetrics()
		}()
	}

	// Concurrent Enable/Disable
	for i := 0; i < 10; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			worker.Enable()
		}()
		go func() {
			defer wg.Done()
			worker.IsEnabled()
		}()
	}

	// Concurrent configuration access
	for i := 0; i < 10; i++ {
		wg.Add(2)
		go func(idx int) {
			defer wg.Done()
			err := worker.Configure(map[string]any{fmt.Sprintf("key%d", idx): idx})
			assert.NoError(t, err)
		}(i)
		go func(idx int) {
			defer wg.Done()
			worker.GetConfig(fmt.Sprintf("key%d", idx))
		}(i)
	}

	wg.Wait()

	// Verify worker is still functional after concurrent access
	metrics := worker.GetMetrics()
	assert.NotEqual(t, uint64(0), metrics.TotalIterations, "Expected some iterations to have been processed")

	// Should not panic or deadlock
}

func TestNewBasicWorkResult(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockBlock := mocks.NewMockBlock(ctrl)

	result := NewBasicWorkResult("job-1", "worker-1", mockBlock)

	require.NotNil(t, result, "NewBasicWorkResult returned nil")

	assert.Equal(t, "job-1", result.GetJobID(), "Expected job ID 'job-1'")

	assert.Equal(t, "worker-1", result.GetWorkerID(), "Expected worker ID 'worker-1'")

	assert.Equal(t, mockBlock, result.GetBlock(), "Block not set correctly")

	assert.False(t, result.GetTimestamp().IsZero(), "Timestamp should be set")

	assert.NotNil(t, result.GetMetadata(), "Metadata should not be nil")
}

func TestBasicWorkResultGetBlock(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockBlock := mocks.NewMockBlock(ctrl)

	result := NewBasicWorkResult("job-1", "worker-1", mockBlock)

	block := result.GetBlock()

	assert.Equal(t, mockBlock, block, "GetBlock did not return expected block")
}

func TestBasicWorkResultProof(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockBlock := mocks.NewMockBlock(ctrl)

	result := NewBasicWorkResult("job-1", "worker-1", mockBlock)

	assert.Nil(t, result.GetProof(), "Proof should be nil initially")

	proof := []byte("test-proof")
	result.SetProof(proof)

	assert.Equal(t, proof, result.GetProof(), "Proof not set correctly")
}

func TestBasicWorkResultMetadata(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockBlock := mocks.NewMockBlock(ctrl)

	result := NewBasicWorkResult("job-1", "worker-1", mockBlock)

	result.SetMetadata("key1", "value1")
	result.SetMetadata("key2", 42)

	metadata := result.GetMetadata()

	assert.Equal(t, "value1", metadata["key1"], "Metadata key1 not set correctly")

	assert.Equal(t, 42, metadata["key2"], "Metadata key2 not set correctly")
}

func TestBasicWorkResultDuration(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockBlock := mocks.NewMockBlock(ctrl)

	result := NewBasicWorkResult("job-1", "worker-1", mockBlock)

	assert.Equal(t, time.Duration(0), result.GetDuration(), "Duration should be 0 initially")

	duration := 500 * time.Millisecond
	result.SetDuration(duration)

	assert.Equal(t, duration, result.GetDuration(), "Duration not set correctly")
}

func TestBasicWorkResultThroughput(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockBlock := mocks.NewMockBlock(ctrl)

	result := NewBasicWorkResult("job-1", "worker-1", mockBlock)

	assert.Equal(t, 0.0, result.GetThroughput(), "Throughput should be 0 initially")

	throughput := 1500.5
	result.SetThroughput(throughput)

	assert.Equal(t, throughput, result.GetThroughput(), "Throughput not set correctly")
}

func TestBasicWorkResultVerify(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockBlock := mocks.NewMockBlock(ctrl)

	result := NewBasicWorkResult("job-1", "worker-1", mockBlock)

	err := result.Verify()

	assert.NoError(t, err, "Verify failed")
}

func TestBasicWorkResultVerifyNilBlock(t *testing.T) {
	result := NewBasicWorkResult("job-1", "worker-1", nil)

	err := result.Verify()

	assert.Error(t, err, "Expected error when verifying result with nil block")
}

func TestNewBasicWorkPackage(t *testing.T) {
	data := []byte("test-data")
	pkg := NewBasicWorkPackage("job-1", "work-type-1", data)

	require.NotNil(t, pkg, "NewBasicWorkPackage returned nil")

	assert.Equal(t, "job-1", pkg.GetJobID(), "Expected job ID 'job-1'")

	assert.Equal(t, "work-type-1", pkg.GetWorkType(), "Expected work type 'work-type-1'")

	assert.Equal(t, data, pkg.GetData(), "Data not set correctly")

	assert.NotNil(t, pkg.GetMetadata(), "Metadata should not be nil")

	assert.Equal(t, 0, pkg.GetPriority(), "Expected priority 0")

	assert.Equal(t, 3, pkg.maxRetries, "Expected max retries 3")
}

func TestBasicWorkPackageGetData(t *testing.T) {
	data := []byte("test-data")
	pkg := NewBasicWorkPackage("job-1", "work-type-1", data)

	retrievedData := pkg.GetData()

	assert.Equal(t, data, retrievedData, "GetData did not return expected data")
}

func TestBasicWorkPackageMetadata(t *testing.T) {
	pkg := NewBasicWorkPackage("job-1", "work-type-1", []byte("data"))

	pkg.SetMetadata("key1", "value1")
	pkg.SetMetadata("key2", 100)

	metadata := pkg.GetMetadata()

	assert.Equal(t, "value1", metadata["key1"], "Metadata key1 not set correctly")

	assert.Equal(t, 100, metadata["key2"], "Metadata key2 not set correctly")
}

func TestBasicWorkPackagePriority(t *testing.T) {
	pkg := NewBasicWorkPackage("job-1", "work-type-1", []byte("data"))

	assert.Equal(t, 0, pkg.GetPriority(), "Priority should be 0 initially")

	pkg.SetPriority(10)

	assert.Equal(t, 10, pkg.GetPriority(), "Priority not set correctly")
}

func TestBasicWorkPackageDeadline(t *testing.T) {
	pkg := NewBasicWorkPackage("job-1", "work-type-1", []byte("data"))

	assert.True(t, pkg.GetDeadline().IsZero(), "Deadline should be zero initially")

	deadline := time.Now().Add(time.Hour)
	pkg.SetDeadline(deadline)

	assert.True(t, pkg.GetDeadline().Equal(deadline), "Deadline not set correctly")
}

func TestBasicWorkPackageRetry(t *testing.T) {
	pkg := NewBasicWorkPackage("job-1", "work-type-1", []byte("data"))

	assert.Equal(t, 0, pkg.GetRetryCount(), "Retry count should be 0 initially")

	assert.True(t, pkg.CanRetry(), "Should be able to retry initially")

	pkg.IncrementRetry()

	assert.Equal(t, 1, pkg.GetRetryCount(), "Retry count should be 1 after increment")

	pkg.IncrementRetry()
	pkg.IncrementRetry()

	assert.Equal(t, 3, pkg.GetRetryCount(), "Retry count should be 3")

	assert.False(t, pkg.CanRetry(), "Should not be able to retry after max retries")

	pkg.IncrementRetry()

	assert.Equal(t, 4, pkg.GetRetryCount(), "Retry count should still increment beyond max")
}

func TestBaseWorkerMetricsCalculation(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	worker := NewBaseWorker("worker-1", "test-type")
	require.NoError(t, worker.Start(context.Background()))

	mockBlock := mocks.NewMockBlock(ctrl)
	mockBlock.EXPECT().ComputeHash().Return([]byte("test-hash"), nil).AnyTimes()

	mockWork := mocks.NewMockWorkPackage(ctrl)
	mockWork.EXPECT().GetJobID().Return("job-1").AnyTimes()
	mockWork.EXPECT().GetBlockTemplate().Return(mockBlock).AnyTimes()

	// Process multiple jobs
	for i := 0; i < 10; i++ {
		result, err := worker.Process(context.Background(), mockWork)
		require.NoError(t, err)
		require.NotNil(t, result)
	}

	metrics := worker.GetMetrics()

	assert.Equal(t, uint64(10), metrics.TotalIterations, "Expected 10 total iterations")

	assert.Greater(t, metrics.CurrentThroughput, 0.0, "Throughput should be greater than 0")
}
