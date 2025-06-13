package worker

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

func TestNewBaseWorker(t *testing.T) {
	worker := NewBaseWorker("worker-1", "cpu")

	require.NotNil(t, worker, "NewBaseWorker returned nil")

	assert.Equal(t, "worker-1", worker.GetID(), "Expected ID 'worker-1'")

	assert.Equal(t, "cpu", worker.GetType(), "Expected type 'cpu'")

	assert.True(t, worker.IsEnabled(), "Worker should be enabled by default")

	assert.False(t, worker.running, "Worker should not be running initially")
}

func TestBaseWorkerEnableDisable(t *testing.T) {
	worker := NewBaseWorker("worker-1", "cpu")

	worker.Disable()
	assert.False(t, worker.IsEnabled(), "Worker should be disabled")

	worker.Enable()
	assert.True(t, worker.IsEnabled(), "Worker should be enabled")
}

func TestNewPool(t *testing.T) {
	pool := NewWorkerPool(4, interfaces.StrategyRoundRobin)

	require.NotNil(t, pool, "NewWorkerPool returned nil")

	assert.Equal(t, 4, pool.maxWorkers, "Expected max workers 4")

	assert.Equal(t, interfaces.StrategyRoundRobin, pool.strategy, "Expected strategy StrategyRoundRobin")

	assert.False(t, pool.running, "Pool should not be running initially")

	assert.NotNil(t, pool.workQueue, "Work queue should not be nil")

	assert.NotNil(t, pool.resultQueue, "Result queue should not be nil")
}

func TestPoolAddWorker(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	pool := NewWorkerPool(4, interfaces.StrategyRoundRobin)
	worker := mocks.NewMockWorker(ctrl)

	worker.EXPECT().GetID().Return("worker-1").AnyTimes()

	err := pool.AddWorker(worker)
	require.NoError(t, err, "AddWorker failed")

	workers := pool.GetWorkers()
	assert.Equal(t, 1, len(workers), "Expected 1 worker")
}

func TestPoolAddWorkerNil(t *testing.T) {
	pool := NewWorkerPool(4, interfaces.StrategyRoundRobin)

	err := pool.AddWorker(nil)
	assert.Error(t, err, "AddWorker should fail with nil worker")
}

func TestPoolRemoveWorker(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	pool := NewWorkerPool(4, interfaces.StrategyRoundRobin)
	worker := mocks.NewMockWorker(ctrl)

	worker.EXPECT().GetID().Return("worker-1").AnyTimes()

	require.NoError(t, pool.AddWorker(worker))
	err := pool.RemoveWorker("worker-1")

	require.NoError(t, err, "RemoveWorker should not fail")

	workers := pool.GetWorkers()
	assert.Equal(t, 0, len(workers), "Expected 0 workers after removal")
}

func TestPoolGetWorkers(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	pool := NewWorkerPool(4, interfaces.StrategyRoundRobin)

	worker1 := mocks.NewMockWorker(ctrl)
	worker1.EXPECT().GetID().Return("worker-1").AnyTimes()

	worker2 := mocks.NewMockWorker(ctrl)
	worker2.EXPECT().GetID().Return("worker-2").AnyTimes()

	require.NoError(t, pool.AddWorker(worker1))
	require.NoError(t, pool.AddWorker(worker2))

	workers := pool.GetWorkers()
	assert.Equal(t, 2, len(workers), "Expected 2 workers")

	// Ensure it returns a copy
	workers[0] = nil
	actualWorkers := pool.GetWorkers()
	assert.NotNil(t, actualWorkers[0], "GetWorkers should return a copy, not the original slice")
}

func TestPoolGetMetrics(t *testing.T) {
	pool := NewWorkerPool(4, interfaces.StrategyRoundRobin)

	metrics := pool.GetMetrics()

	require.NotNil(t, metrics, "GetMetrics returned nil")

	metrics.mu.RLock()
	defer metrics.mu.RUnlock()

	assert.Equal(t, uint64(0), metrics.totalJobs, "Initial total jobs should be 0")

	assert.Equal(t, uint64(0), metrics.completedJobs, "Initial completed jobs should be 0")
}

func TestNewPoolMetrics(t *testing.T) {
	metrics := NewPoolMetrics()

	require.NotNil(t, metrics, "NewPoolMetrics returned nil")

	assert.NotNil(t, metrics.workerMetrics, "Worker metrics map should not be nil")
}

func TestDistributionStrategies(t *testing.T) {
	strategies := []interfaces.DistributionStrategy{
		interfaces.StrategyRoundRobin,
		interfaces.StrategyLeastBusy,
		interfaces.StrategyRandom,
		interfaces.StrategyBroadcast,
	}

	for _, strategy := range strategies {
		assert.NotEmpty(t, strategy, "Distribution strategy should not be empty")
	}
}

func TestPoolStartStop(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	pool := NewWorkerPool(2, interfaces.StrategyRoundRobin)
	ctx := context.Background()

	worker := mocks.NewMockWorker(ctrl)
	worker.EXPECT().GetID().Return("worker-1").AnyTimes()
	worker.EXPECT().Start(gomock.Any()).Return(nil).AnyTimes()
	worker.EXPECT().Stop().Return(nil).AnyTimes()

	require.NoError(t, pool.AddWorker(worker))

	err := pool.Start(ctx)
	require.NoError(t, err, "Start should not fail")

	assert.True(t, pool.running, "Pool should be running")

	// Give it a moment to start
	time.Sleep(10 * time.Millisecond)

	err = pool.Stop(ctx)
	require.NoError(t, err, "Stop should not fail")

	assert.False(t, pool.running, "Pool should not be running")
}

func TestPoolSubmitWork(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	pool := NewWorkerPool(2, interfaces.StrategyRoundRobin)
	ctx := context.Background()

	worker := mocks.NewMockWorker(ctrl)
	worker.EXPECT().GetID().Return("worker-1").AnyTimes()
	worker.EXPECT().Start(gomock.Any()).Return(nil).AnyTimes()
	worker.EXPECT().Stop().Return(nil).AnyTimes()
	worker.EXPECT().Process(gomock.Any(), gomock.Any()).Return(nil, nil).AnyTimes()

	require.NoError(t, pool.AddWorker(worker))
	require.NoError(t, pool.Start(ctx))
	defer func() {
		err := pool.Stop(ctx)
		require.NoError(t, err)
	}()

	// Give it a moment to start
	time.Sleep(10 * time.Millisecond)

	workPackage := mocks.NewMockWorkPackage(ctrl)

	err := pool.Submit(workPackage)
	assert.NoError(t, err, "Submit failed")
}

func TestPoolIsRunning(t *testing.T) {
	pool := NewWorkerPool(4, interfaces.StrategyRoundRobin)

	assert.False(t, pool.IsRunning(), "Pool should not be running initially")

	pool.running = true

	assert.True(t, pool.IsRunning(), "Pool should be running")
}

func TestPoolGetStrategy(t *testing.T) {
	pool := NewWorkerPool(4, interfaces.StrategyLeastBusy)

	assert.Equal(t, interfaces.StrategyLeastBusy, pool.GetStrategy(), "Expected strategy StrategyLeastBusy")
}

func TestPoolSetStrategy(t *testing.T) {
	pool := NewWorkerPool(4, interfaces.StrategyRoundRobin)

	pool.SetStrategy(interfaces.StrategyLeastBusy)

	assert.Equal(t, interfaces.StrategyLeastBusy, pool.GetStrategy(), "Expected strategy StrategyLeastBusy")
}
