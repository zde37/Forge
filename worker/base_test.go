package worker

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/zde37/forge/mocks"
	"go.uber.org/mock/gomock"
)

func TestNewBaseWorkerCreation(t *testing.T) {
	worker := NewBaseWorker("worker-1", "test-type")

	if worker == nil {
		t.Fatal("NewBaseWorker returned nil")
	}

	if worker.GetID() != "worker-1" {
		t.Errorf("Expected ID 'worker-1', got '%s'", worker.GetID())
	}

	if worker.GetType() != "test-type" {
		t.Errorf("Expected type 'test-type', got '%s'", worker.GetType())
	}

	if !worker.IsEnabled() {
		t.Error("Worker should be enabled by default")
	}

	if worker.IsRunning() {
		t.Error("Worker should not be running initially")
	}

	if worker.metrics == nil {
		t.Error("Metrics should not be nil")
	}

	if worker.config == nil {
		t.Error("Config should not be nil")
	}
}

func TestBaseWorkerGetID(t *testing.T) {
	worker := NewBaseWorker("test-id", "test-type")

	id := worker.GetID()

	if id != "test-id" {
		t.Errorf("Expected ID 'test-id', got '%s'", id)
	}
}

func TestBaseWorkerGetType(t *testing.T) {
	worker := NewBaseWorker("worker-1", "cpu-worker")

	workerType := worker.GetType()

	if workerType != "cpu-worker" {
		t.Errorf("Expected type 'cpu-worker', got '%s'", workerType)
	}
}

func TestBaseWorkerEnable(t *testing.T) {
	worker := NewBaseWorker("worker-1", "test-type")

	worker.Disable()

	if worker.IsEnabled() {
		t.Error("Worker should be disabled")
	}

	worker.Enable()

	if !worker.IsEnabled() {
		t.Error("Worker should be enabled after Enable()")
	}
}

func TestBaseWorkerDisable(t *testing.T) {
	worker := NewBaseWorker("worker-1", "test-type")

	if !worker.IsEnabled() {
		t.Error("Worker should be enabled initially")
	}

	worker.Disable()

	if worker.IsEnabled() {
		t.Error("Worker should be disabled after Disable()")
	}
}

func TestBaseWorkerStart(t *testing.T) {
	worker := NewBaseWorker("worker-1", "test-type")

	err := worker.Start(context.Background())
	if err != nil {
		t.Errorf("Start failed: %v", err)
	}

	if !worker.IsRunning() {
		t.Error("Worker should be running after Start()")
	}
}

func TestBaseWorkerStartAlreadyRunning(t *testing.T) {
	worker := NewBaseWorker("worker-1", "test-type")

	worker.Start(context.Background())

	err := worker.Start(context.Background())

	if err == nil {
		t.Error("Expected error when starting already running worker")
	}
}

func TestBaseWorkerStop(t *testing.T) {
	worker := NewBaseWorker("worker-1", "test-type")

	worker.Start(context.Background())

	err := worker.Stop()
	if err != nil {
		t.Errorf("Stop failed: %v", err)
	}

	if worker.IsRunning() {
		t.Error("Worker should not be running after Stop()")
	}
}

func TestBaseWorkerStopNotRunning(t *testing.T) {
	worker := NewBaseWorker("worker-1", "test-type")

	err := worker.Stop()

	if err == nil {
		t.Error("Expected error when stopping non-running worker")
	}
}

func TestBaseWorkerIsRunning(t *testing.T) {
	worker := NewBaseWorker("worker-1", "test-type")

	if worker.IsRunning() {
		t.Error("Worker should not be running initially")
	}

	worker.Start(context.Background())

	if !worker.IsRunning() {
		t.Error("Worker should be running after Start()")
	}

	worker.Stop()

	if worker.IsRunning() {
		t.Error("Worker should not be running after Stop()")
	}
}

func TestBaseWorkerConfigure(t *testing.T) {
	worker := NewBaseWorker("worker-1", "test-type")

	config := map[string]any{
		"threads": 4,
		"timeout": 1000,
		"enabled": true,
	}

	err := worker.Configure(config)
	if err != nil {
		t.Errorf("Configure failed: %v", err)
	}

	value, exists := worker.GetConfig("threads")
	if !exists {
		t.Error("Config key 'threads' should exist")
	}

	if value != 4 {
		t.Errorf("Expected threads value 4, got %v", value)
	}
}

func TestBaseWorkerGetConfig(t *testing.T) {
	worker := NewBaseWorker("worker-1", "test-type")

	config := map[string]any{
		"key1": "value1",
		"key2": 42,
	}

	worker.Configure(config)

	value, exists := worker.GetConfig("key1")
	if !exists {
		t.Error("Config key 'key1' should exist")
	}

	if value != "value1" {
		t.Errorf("Expected 'value1', got '%v'", value)
	}

	_, exists = worker.GetConfig("non-existent")
	if exists {
		t.Error("Non-existent key should return exists=false")
	}
}

func TestBaseWorkerProcess(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	worker := NewBaseWorker("worker-1", "test-type")
	worker.Start(context.Background())

	mockBlock := mocks.NewMockBlock(ctrl)
	mockBlock.EXPECT().GetHash().Return("test-hash").AnyTimes()

	mockWork := mocks.NewMockWorkPackage(ctrl)
	mockWork.EXPECT().GetJobID().Return("job-1").AnyTimes()
	mockWork.EXPECT().GetBlockTemplate().Return(mockBlock).AnyTimes()

	result, err := worker.Process(context.Background(), mockWork)

	if err != nil {
		t.Errorf("Process failed: %v", err)
	}

	if result == nil {
		t.Error("Result should not be nil")
	}

	if result.GetJobID() != "job-1" {
		t.Errorf("Expected job ID 'job-1', got '%s'", result.GetJobID())
	}

	if result.GetWorkerID() != "worker-1" {
		t.Errorf("Expected worker ID 'worker-1', got '%s'", result.GetWorkerID())
	}
}

func TestBaseWorkerProcessDisabled(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	worker := NewBaseWorker("worker-1", "test-type")
	worker.Start(context.Background())
	worker.Disable()

	mockWork := mocks.NewMockWorkPackage(ctrl)

	_, err := worker.Process(context.Background(), mockWork)

	if err == nil {
		t.Error("Expected error when processing with disabled worker")
	}
}

func TestBaseWorkerProcessNotRunning(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	worker := NewBaseWorker("worker-1", "test-type")

	mockWork := mocks.NewMockWorkPackage(ctrl)

	_, err := worker.Process(context.Background(), mockWork)

	if err == nil {
		t.Error("Expected error when processing with non-running worker")
	}
}

func TestBaseWorkerProcessContextCancellation(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	worker := NewBaseWorker("worker-1", "test-type")
	worker.Start(context.Background())

	mockWork := mocks.NewMockWorkPackage(ctrl)

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	_, err := worker.Process(ctx, mockWork)

	if err == nil {
		t.Error("Expected context cancellation error")
	}

	if err != context.Canceled {
		t.Errorf("Expected context.Canceled error, got %v", err)
	}
}

func TestBaseWorkerGetMetrics(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	worker := NewBaseWorker("worker-1", "test-type")
	worker.Start(context.Background())

	mockBlock := mocks.NewMockBlock(ctrl)
	mockBlock.EXPECT().GetHash().Return("test-hash").AnyTimes()

	mockWork := mocks.NewMockWorkPackage(ctrl)
	mockWork.EXPECT().GetJobID().Return("job-1").AnyTimes()
	mockWork.EXPECT().GetBlockTemplate().Return(mockBlock).AnyTimes()

	// Process some work
	worker.Process(context.Background(), mockWork)
	worker.Process(context.Background(), mockWork)

	metrics := worker.GetMetrics()

	if metrics.TotalIterations != 2 {
		t.Errorf("Expected 2 total iterations, got %d", metrics.TotalIterations)
	}

	if metrics.SuccessfulResults != 2 {
		t.Errorf("Expected 2 successful results, got %d", metrics.SuccessfulResults)
	}

	if metrics.FailedAttempts != 0 {
		t.Errorf("Expected 0 failed attempts, got %d", metrics.FailedAttempts)
	}
}

func TestBaseWorkerReset(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	worker := NewBaseWorker("worker-1", "test-type")
	worker.Start(context.Background())

	mockBlock := mocks.NewMockBlock(ctrl)
	mockBlock.EXPECT().GetHash().Return("test-hash").AnyTimes()

	mockWork := mocks.NewMockWorkPackage(ctrl)
	mockWork.EXPECT().GetJobID().Return("job-1").AnyTimes()
	mockWork.EXPECT().GetBlockTemplate().Return(mockBlock).AnyTimes()

	// Process some work
	worker.Process(context.Background(), mockWork)
	worker.Process(context.Background(), mockWork)

	worker.Reset()

	metrics := worker.GetMetrics()

	if metrics.TotalIterations != 0 {
		t.Errorf("Expected 0 total iterations after reset, got %d", metrics.TotalIterations)
	}

	if metrics.SuccessfulResults != 0 {
		t.Errorf("Expected 0 successful results after reset, got %d", metrics.SuccessfulResults)
	}

	if metrics.FailedAttempts != 0 {
		t.Errorf("Expected 0 failed attempts after reset, got %d", metrics.FailedAttempts)
	}
}

func TestBaseWorkerConcurrentAccess(t *testing.T) {
	worker := NewBaseWorker("worker-1", "test-type")
	worker.Start(context.Background())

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
			worker.Process(context.Background(), workPackages[idx])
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
			worker.Configure(map[string]any{fmt.Sprintf("key%d", idx): idx})
		}(i)
		go func(idx int) {
			defer wg.Done()
			worker.GetConfig(fmt.Sprintf("key%d", idx))
		}(i)
	}

	wg.Wait()

	// Verify worker is still functional after concurrent access
	metrics := worker.GetMetrics()
	if metrics.TotalIterations == 0 {
		t.Error("Expected some iterations to have been processed")
	}

	// Should not panic or deadlock
}

func TestNewBasicWorkResult(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockBlock := mocks.NewMockBlock(ctrl)

	result := NewBasicWorkResult("job-1", "worker-1", mockBlock)

	if result == nil {
		t.Fatal("NewBasicWorkResult returned nil")
	}

	if result.GetJobID() != "job-1" {
		t.Errorf("Expected job ID 'job-1', got '%s'", result.GetJobID())
	}

	if result.GetWorkerID() != "worker-1" {
		t.Errorf("Expected worker ID 'worker-1', got '%s'", result.GetWorkerID())
	}

	if result.GetBlock() != mockBlock {
		t.Error("Block not set correctly")
	}

	if result.GetTimestamp().IsZero() {
		t.Error("Timestamp should be set")
	}

	if result.GetMetadata() == nil {
		t.Error("Metadata should not be nil")
	}
}

func TestBasicWorkResultGetBlock(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockBlock := mocks.NewMockBlock(ctrl)

	result := NewBasicWorkResult("job-1", "worker-1", mockBlock)

	block := result.GetBlock()

	if block != mockBlock {
		t.Error("GetBlock did not return expected block")
	}
}

func TestBasicWorkResultProof(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockBlock := mocks.NewMockBlock(ctrl)

	result := NewBasicWorkResult("job-1", "worker-1", mockBlock)

	if result.GetProof() != nil {
		t.Error("Proof should be nil initially")
	}

	proof := []byte("test-proof")
	result.SetProof(proof)

	if string(result.GetProof()) != string(proof) {
		t.Error("Proof not set correctly")
	}
}

func TestBasicWorkResultMetadata(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockBlock := mocks.NewMockBlock(ctrl)

	result := NewBasicWorkResult("job-1", "worker-1", mockBlock)

	result.SetMetadata("key1", "value1")
	result.SetMetadata("key2", 42)

	metadata := result.GetMetadata()

	if metadata["key1"] != "value1" {
		t.Error("Metadata key1 not set correctly")
	}

	if metadata["key2"] != 42 {
		t.Error("Metadata key2 not set correctly")
	}
}

func TestBasicWorkResultDuration(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockBlock := mocks.NewMockBlock(ctrl)

	result := NewBasicWorkResult("job-1", "worker-1", mockBlock)

	if result.GetDuration() != 0 {
		t.Error("Duration should be 0 initially")
	}

	duration := 500 * time.Millisecond
	result.SetDuration(duration)

	if result.GetDuration() != duration {
		t.Error("Duration not set correctly")
	}
}

func TestBasicWorkResultThroughput(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockBlock := mocks.NewMockBlock(ctrl)

	result := NewBasicWorkResult("job-1", "worker-1", mockBlock)

	if result.GetThroughput() != 0.0 {
		t.Error("Throughput should be 0 initially")
	}

	throughput := 1500.5
	result.SetThroughput(throughput)

	if result.GetThroughput() != throughput {
		t.Error("Throughput not set correctly")
	}
}

func TestBasicWorkResultVerify(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockBlock := mocks.NewMockBlock(ctrl)

	result := NewBasicWorkResult("job-1", "worker-1", mockBlock)

	err := result.Verify()

	if err != nil {
		t.Errorf("Verify failed: %v", err)
	}
}

func TestBasicWorkResultVerifyNilBlock(t *testing.T) {
	result := NewBasicWorkResult("job-1", "worker-1", nil)

	err := result.Verify()

	if err == nil {
		t.Error("Expected error when verifying result with nil block")
	}
}

func TestNewBasicWorkPackage(t *testing.T) {
	data := []byte("test-data")
	pkg := NewBasicWorkPackage("job-1", "work-type-1", data)

	if pkg == nil {
		t.Fatal("NewBasicWorkPackage returned nil")
	}

	if pkg.GetJobID() != "job-1" {
		t.Errorf("Expected job ID 'job-1', got '%s'", pkg.GetJobID())
	}

	if pkg.GetWorkType() != "work-type-1" {
		t.Errorf("Expected work type 'work-type-1', got '%s'", pkg.GetWorkType())
	}

	if string(pkg.GetData()) != string(data) {
		t.Error("Data not set correctly")
	}

	if pkg.GetMetadata() == nil {
		t.Error("Metadata should not be nil")
	}

	if pkg.GetPriority() != 0 {
		t.Errorf("Expected priority 0, got %d", pkg.GetPriority())
	}

	if pkg.maxRetries != 3 {
		t.Errorf("Expected max retries 3, got %d", pkg.maxRetries)
	}
}

func TestBasicWorkPackageGetData(t *testing.T) {
	data := []byte("test-data")
	pkg := NewBasicWorkPackage("job-1", "work-type-1", data)

	retrievedData := pkg.GetData()

	if string(retrievedData) != string(data) {
		t.Error("GetData did not return expected data")
	}
}

func TestBasicWorkPackageMetadata(t *testing.T) {
	pkg := NewBasicWorkPackage("job-1", "work-type-1", []byte("data"))

	pkg.SetMetadata("key1", "value1")
	pkg.SetMetadata("key2", 100)

	metadata := pkg.GetMetadata()

	if metadata["key1"] != "value1" {
		t.Error("Metadata key1 not set correctly")
	}

	if metadata["key2"] != 100 {
		t.Error("Metadata key2 not set correctly")
	}
}

func TestBasicWorkPackagePriority(t *testing.T) {
	pkg := NewBasicWorkPackage("job-1", "work-type-1", []byte("data"))

	if pkg.GetPriority() != 0 {
		t.Error("Priority should be 0 initially")
	}

	pkg.SetPriority(10)

	if pkg.GetPriority() != 10 {
		t.Error("Priority not set correctly")
	}
}

func TestBasicWorkPackageDeadline(t *testing.T) {
	pkg := NewBasicWorkPackage("job-1", "work-type-1", []byte("data"))

	if !pkg.GetDeadline().IsZero() {
		t.Error("Deadline should be zero initially")
	}

	deadline := time.Now().Add(time.Hour)
	pkg.SetDeadline(deadline)

	if !pkg.GetDeadline().Equal(deadline) {
		t.Error("Deadline not set correctly")
	}
}

func TestBasicWorkPackageRetry(t *testing.T) {
	pkg := NewBasicWorkPackage("job-1", "work-type-1", []byte("data"))

	if pkg.GetRetryCount() != 0 {
		t.Error("Retry count should be 0 initially")
	}

	if !pkg.CanRetry() {
		t.Error("Should be able to retry initially")
	}

	pkg.IncrementRetry()

	if pkg.GetRetryCount() != 1 {
		t.Error("Retry count should be 1 after increment")
	}

	pkg.IncrementRetry()
	pkg.IncrementRetry()

	if pkg.GetRetryCount() != 3 {
		t.Error("Retry count should be 3")
	}

	if pkg.CanRetry() {
		t.Error("Should not be able to retry after max retries")
	}

	pkg.IncrementRetry()

	if pkg.GetRetryCount() != 4 {
		t.Error("Retry count should still increment beyond max")
	}
}

func TestBaseWorkerMetricsCalculation(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	worker := NewBaseWorker("worker-1", "test-type")
	worker.Start(context.Background())

	mockBlock := mocks.NewMockBlock(ctrl)
	mockBlock.EXPECT().GetHash().Return("test-hash").AnyTimes()

	mockWork := mocks.NewMockWorkPackage(ctrl)
	mockWork.EXPECT().GetJobID().Return("job-1").AnyTimes()
	mockWork.EXPECT().GetBlockTemplate().Return(mockBlock).AnyTimes()

	// Process multiple jobs
	for i := 0; i < 10; i++ {
		worker.Process(context.Background(), mockWork)
	}

	metrics := worker.GetMetrics()

	if metrics.TotalIterations != 10 {
		t.Errorf("Expected 10 total iterations, got %d", metrics.TotalIterations)
	}

	if metrics.CurrentThroughput <= 0 {
		t.Error("Throughput should be greater than 0")
	}
}
