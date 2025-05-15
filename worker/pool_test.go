package worker

import (
	"context"
	"testing"
	"time"

	"github.com/zde37/forge/mocks"
	"go.uber.org/mock/gomock"
)

func TestNewBaseWorker(t *testing.T) {
	worker := NewBaseWorker("worker-1", "cpu")

	if worker == nil {
		t.Fatal("NewBaseWorker returned nil")
	}

	if worker.GetID() != "worker-1" {
		t.Errorf("Expected ID 'worker-1', got '%s'", worker.GetID())
	}

	if worker.GetType() != "cpu" {
		t.Errorf("Expected type 'cpu', got '%s'", worker.GetType())
	}

	if !worker.IsEnabled() {
		t.Error("Worker should be enabled by default")
	}

	if worker.running {
		t.Error("Worker should not be running initially")
	}
}

func TestBaseWorkerEnableDisable(t *testing.T) {
	worker := NewBaseWorker("worker-1", "cpu")

	worker.Disable()
	if worker.IsEnabled() {
		t.Error("Worker should be disabled")
	}

	worker.Enable()
	if !worker.IsEnabled() {
		t.Error("Worker should be enabled")
	}
}

func TestNewPool(t *testing.T) {
	pool := NewPool(4, StrategyRoundRobin)

	if pool == nil {
		t.Fatal("NewPool returned nil")
	}

	if pool.maxWorkers != 4 {
		t.Errorf("Expected max workers 4, got %d", pool.maxWorkers)
	}

	if pool.strategy != StrategyRoundRobin {
		t.Errorf("Expected strategy %s, got %s", StrategyRoundRobin, pool.strategy)
	}

	if pool.running {
		t.Error("Pool should not be running initially")
	}

	if pool.workQueue == nil {
		t.Error("Work queue should not be nil")
	}

	if pool.resultQueue == nil {
		t.Error("Result queue should not be nil")
	}
}

func TestPoolAddWorker(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	pool := NewPool(4, StrategyRoundRobin)
	worker := mocks.NewMockWorker(ctrl)

	worker.EXPECT().GetID().Return("worker-1").AnyTimes()

	err := pool.AddWorker(worker)
	if err != nil {
		t.Fatalf("AddWorker failed: %v", err)
	}

	workers := pool.GetWorkers()
	if len(workers) != 1 {
		t.Errorf("Expected 1 worker, got %d", len(workers))
	}
}

func TestPoolAddWorkerNil(t *testing.T) {
	pool := NewPool(4, StrategyRoundRobin)

	err := pool.AddWorker(nil)
	if err == nil {
		t.Error("AddWorker should fail with nil worker")
	}
}

func TestPoolRemoveWorker(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	pool := NewPool(4, StrategyRoundRobin)
	worker := mocks.NewMockWorker(ctrl)

	worker.EXPECT().GetID().Return("worker-1").AnyTimes()

	pool.AddWorker(worker)
	err := pool.RemoveWorker("worker-1")

	if err != nil {
		t.Fatalf("RemoveWorker failed: %v", err)
	}

	workers := pool.GetWorkers()
	if len(workers) != 0 {
		t.Errorf("Expected 0 workers after removal, got %d", len(workers))
	}
}

func TestPoolGetWorkers(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	pool := NewPool(4, StrategyRoundRobin)

	worker1 := mocks.NewMockWorker(ctrl)
	worker1.EXPECT().GetID().Return("worker-1").AnyTimes()

	worker2 := mocks.NewMockWorker(ctrl)
	worker2.EXPECT().GetID().Return("worker-2").AnyTimes()

	pool.AddWorker(worker1)
	pool.AddWorker(worker2)

	workers := pool.GetWorkers()
	if len(workers) != 2 {
		t.Errorf("Expected 2 workers, got %d", len(workers))
	}

	// Ensure it returns a copy
	workers[0] = nil
	actualWorkers := pool.GetWorkers()
	if actualWorkers[0] == nil {
		t.Error("GetWorkers should return a copy, not the original slice")
	}
}

func TestPoolGetMetrics(t *testing.T) {
	pool := NewPool(4, StrategyRoundRobin)

	metrics := pool.GetMetrics()

	if metrics == nil {
		t.Fatal("GetMetrics returned nil")
	}

	metrics.mu.RLock()
	defer metrics.mu.RUnlock()

	if metrics.totalJobs != 0 {
		t.Error("Initial total jobs should be 0")
	}

	if metrics.completedJobs != 0 {
		t.Error("Initial completed jobs should be 0")
	}
}

func TestNewPoolMetrics(t *testing.T) {
	metrics := NewPoolMetrics()

	if metrics == nil {
		t.Fatal("NewPoolMetrics returned nil")
	}

	if metrics.workerMetrics == nil {
		t.Error("Worker metrics map should not be nil")
	}
}

func TestDistributionStrategies(t *testing.T) {
	strategies := []DistributionStrategy{
		StrategyRoundRobin,
		StrategyLeastBusy,
		StrategyRandom,
		StrategyBroadcast,
	}

	for _, strategy := range strategies {
		if strategy == "" {
			t.Error("Distribution strategy should not be empty")
		}
	}
}

func TestPoolStartStop(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	pool := NewPool(2, StrategyRoundRobin)
	ctx := context.Background()

	worker := mocks.NewMockWorker(ctrl)
	worker.EXPECT().GetID().Return("worker-1").AnyTimes()
	worker.EXPECT().Start(gomock.Any()).Return(nil).AnyTimes()
	worker.EXPECT().Stop().Return(nil).AnyTimes()

	pool.AddWorker(worker)

	err := pool.Start(ctx)
	if err != nil {
		t.Fatalf("Start failed: %v", err)
	}

	if !pool.running {
		t.Error("Pool should be running")
	}

	// Give it a moment to start
	time.Sleep(10 * time.Millisecond)

	err = pool.Stop(ctx)
	if err != nil {
		t.Fatalf("Stop failed: %v", err)
	}

	if pool.running {
		t.Error("Pool should not be running")
	}
}

func TestPoolSubmitWork(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	pool := NewPool(2, StrategyRoundRobin)
	ctx := context.Background()

	worker := mocks.NewMockWorker(ctrl)
	worker.EXPECT().GetID().Return("worker-1").AnyTimes()
	worker.EXPECT().Start(gomock.Any()).Return(nil).AnyTimes()
	worker.EXPECT().Stop().Return(nil).AnyTimes()
	worker.EXPECT().Process(gomock.Any(), gomock.Any()).Return(nil, nil).AnyTimes()

	pool.AddWorker(worker)
	pool.Start(ctx)
	defer pool.Stop(ctx)

	// Give it a moment to start
	time.Sleep(10 * time.Millisecond)

	workPackage := mocks.NewMockWorkPackage(ctrl)

	err := pool.Submit(workPackage)
	if err != nil {
		t.Errorf("Submit failed: %v", err)
	}
}

func TestPoolIsRunning(t *testing.T) {
	pool := NewPool(4, StrategyRoundRobin)

	if pool.IsRunning() {
		t.Error("Pool should not be running initially")
	}

	pool.running = true

	if !pool.IsRunning() {
		t.Error("Pool should be running")
	}
}

func TestPoolGetStrategy(t *testing.T) {
	pool := NewPool(4, StrategyLeastBusy)

	if pool.GetStrategy() != StrategyLeastBusy {
		t.Errorf("Expected strategy %s, got %s", StrategyLeastBusy, pool.GetStrategy())
	}
}

func TestPoolSetStrategy(t *testing.T) {
	pool := NewPool(4, StrategyRoundRobin)

	pool.SetStrategy(StrategyLeastBusy)

	if pool.GetStrategy() != StrategyLeastBusy {
		t.Errorf("Expected strategy %s, got %s", StrategyLeastBusy, pool.GetStrategy())
	}
}
