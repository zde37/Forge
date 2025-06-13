package metrics

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewPerformanceTracker(t *testing.T) {
	collector := NewBasicCollector()
	tracker := NewPerformanceTracker(collector)

	require.NotNil(t, tracker, "NewPerformanceTracker returned nil")
	assert.NotNil(t, tracker.collector, "Collector should not be nil")
	assert.False(t, tracker.startTime.IsZero(), "Start time should be set")
	assert.True(t, tracker.enabled, "Tracker should be enabled by default")
}

func TestPerformanceTrackerEnableDisable(t *testing.T) {
	collector := NewBasicCollector()
	tracker := NewPerformanceTracker(collector)

	assert.True(t, tracker.IsEnabled(), "Tracker should be enabled by default")

	tracker.Disable()
	assert.False(t, tracker.IsEnabled(), "Tracker should be disabled")

	tracker.Enable()
	assert.True(t, tracker.IsEnabled(), "Tracker should be enabled")
}

func TestCollectSystemMetrics(t *testing.T) {
	collector := NewBasicCollector()
	tracker := NewPerformanceTracker(collector)

	tracker.CollectSystemMetrics()

	// Verify that system metrics were collected
	labels := map[string]string{}

	memAlloc := collector.GetGauge(MetricSystemMemoryAlloc, labels)
	assert.NotZero(t, memAlloc, "Expected non-zero memory allocation metric")

	goroutines := collector.GetGauge(MetricSystemGoroutines, labels)
	assert.NotZero(t, goroutines, "Expected non-zero goroutines metric")

	cpuCores := collector.GetGauge(MetricSystemCPUCores, labels)
	assert.NotZero(t, cpuCores, "Expected non-zero CPU cores metric")

	uptime := collector.GetGauge(MetricSystemUptime, labels)
	assert.GreaterOrEqual(t, uptime, 0.0, "Expected non-negative uptime metric")
}

func TestCollectSystemMetricsWhenDisabled(t *testing.T) {
	collector := NewBasicCollector()
	tracker := NewPerformanceTracker(collector)

	tracker.Disable()
	tracker.CollectSystemMetrics()

	labels := map[string]string{}

	// When disabled, no metrics should be collected
	memAlloc := collector.GetGauge(MetricSystemMemoryAlloc, labels)
	assert.Zero(t, memAlloc, "Expected no metrics when tracker is disabled")
}

func TestTrackOperation(t *testing.T) {
	collector := NewBasicCollector()
	tracker := NewPerformanceTracker(collector)

	labels := map[string]string{"operation": "test_op"}

	stop := tracker.TrackOperation("test_operation", labels)

	// Simulate some work
	time.Sleep(50 * time.Millisecond)

	stop()

	// Verify operation started counter
	started := collector.GetCounter(MetricOperationStarted, labels)
	assert.Equal(t, 1.0, started, "Expected operation started counter to be 1")

	// Verify operation completed counter
	completed := collector.GetCounter(MetricOperationCompleted, labels)
	assert.Equal(t, 1.0, completed, "Expected operation completed counter to be 1")

	// Verify operation duration was recorded
	durationData := collector.GetHistogram(MetricOperationDuration, labels)
	assert.Equal(t, uint64(1), durationData.Count, "Expected operation duration count to be 1")
	assert.GreaterOrEqual(t, durationData.Sum, 0.05, "Expected operation duration to be at least 0.05 seconds")
}

func TestTrackOperationWhenDisabled(t *testing.T) {
	collector := NewBasicCollector()
	tracker := NewPerformanceTracker(collector)
	tracker.Disable()

	labels := map[string]string{"operation": "test_op"}

	stop := tracker.TrackOperation("test_operation", labels)
	time.Sleep(10 * time.Millisecond)
	stop()

	// When disabled, no metrics should be collected
	started := collector.GetCounter(MetricOperationStarted, labels)
	assert.Equal(t, 0.0, started, "Expected no operation metrics when tracker is disabled")
}

func TestTrackBlockProcessing(t *testing.T) {
	collector := NewBasicCollector()
	tracker := NewPerformanceTracker(collector)

	labels := map[string]string{"chain": "main"}

	tracker.TrackBlockProcessing(100, 50, labels)
	tracker.TrackBlockProcessing(101, 75, labels)

	// Verify block height gauge
	blockHeight := collector.GetGauge(MetricBlockHeight, labels)
	assert.Equal(t, 101.0, blockHeight, "Expected block height 101")

	// Verify blocks processed counter
	blocksProcessed := collector.GetCounter(MetricBlocksProcessed, labels)
	assert.Equal(t, 2.0, blocksProcessed, "Expected blocks processed to be 2")

	// Verify transactions processed counter
	txProcessed := collector.GetCounter(MetricTransactionsProcessed, labels)
	assert.Equal(t, 125.0, txProcessed, "Expected transactions processed to be 125") // 50 + 75
}

func TestTrackBlockProcessingWhenDisabled(t *testing.T) {
	collector := NewBasicCollector()
	tracker := NewPerformanceTracker(collector)
	tracker.Disable()

	labels := map[string]string{"chain": "main"}

	tracker.TrackBlockProcessing(100, 50, labels)

	blockHeight := collector.GetGauge(MetricBlockHeight, labels)
	assert.Equal(t, 0.0, blockHeight, "Expected no block metrics when tracker is disabled")
}

func TestTrackValidation(t *testing.T) {
	collector := NewBasicCollector()
	tracker := NewPerformanceTracker(collector)

	labels := map[string]string{"validator": "rule1"}

	// Track successful validation
	tracker.TrackValidation(true, 100*time.Millisecond, labels)

	// Track failed validation
	tracker.TrackValidation(false, 50*time.Millisecond, labels)

	// Verify total validations
	total := collector.GetCounter(MetricValidationsTotal, labels)
	assert.Equal(t, 2.0, total, "Expected total validations to be 2")

	// Verify successful validations
	success := collector.GetCounter(MetricValidationsSuccess, labels)
	assert.Equal(t, 1.0, success, "Expected successful validations to be 1")

	// Verify failed validations
	failed := collector.GetCounter(MetricValidationsFailed, labels)
	assert.Equal(t, 1.0, failed, "Expected failed validations to be 1")

	// Verify validation duration was recorded
	durationData := collector.GetHistogram(MetricValidationDuration, labels)
	assert.Equal(t, uint64(2), durationData.Count, "Expected validation duration count to be 2")

	expectedSum := 0.15 // 0.1 + 0.05
	assert.InDelta(t, expectedSum, durationData.Sum, 0.0001, "Expected validation duration sum")
}

func TestTrackValidationWhenDisabled(t *testing.T) {
	collector := NewBasicCollector()
	tracker := NewPerformanceTracker(collector)
	tracker.Disable()

	labels := map[string]string{"validator": "rule1"}

	tracker.TrackValidation(true, 100*time.Millisecond, labels)

	total := collector.GetCounter(MetricValidationsTotal, labels)
	assert.Equal(t, 0.0, total, "Expected no validation metrics when tracker is disabled")
}

func TestTrackWorkerActivity(t *testing.T) {
	collector := NewBasicCollector()
	tracker := NewPerformanceTracker(collector)

	labels := map[string]string{"pool": "main"}

	tracker.TrackWorkerActivity("worker-1", 100, 50.5, labels)

	// The TrackWorkerActivity method modifies the labels internally
	// So we need to verify by checking all metrics
	allMetrics := collector.GetAllMetrics()

	foundJobs := false
	foundThroughput := false

	for _, metric := range allMetrics {
		if strings.Contains(metric.Name, MetricWorkerJobsProcessed) && strings.Contains(metric.Name, "worker-1") {
			assert.Equal(t, 100.0, metric.Value, "Expected jobs processed to be 100")
			foundJobs = true
		}
		if strings.Contains(metric.Name, MetricWorkerThroughput) && strings.Contains(metric.Name, "worker-1") {
			assert.Equal(t, 50.5, metric.Value, "Expected throughput to be 50.5")
			foundThroughput = true
		}
	}

	assert.True(t, foundJobs, "Jobs processed metric not found")
	assert.True(t, foundThroughput, "Throughput metric not found")
}

func TestTrackWorkerActivityWithNilLabels(t *testing.T) {
	collector := NewBasicCollector()
	tracker := NewPerformanceTracker(collector)

	tracker.TrackWorkerActivity("worker-2", 200, 75.0, nil)

	// Labels should be created with worker_id
	expectedLabels := map[string]string{LabelWorkerID: "worker-2"}

	jobsProcessed := collector.GetGauge(MetricWorkerJobsProcessed, expectedLabels)
	assert.Equal(t, 200.0, jobsProcessed, "Expected jobs processed to be 200")
}

func TestTrackWorkerActivityWhenDisabled(t *testing.T) {
	collector := NewBasicCollector()
	tracker := NewPerformanceTracker(collector)
	tracker.Disable()

	tracker.TrackWorkerActivity("worker-1", 100, 50.5, nil)

	expectedLabels := map[string]string{LabelWorkerID: "worker-1"}
	jobsProcessed := collector.GetGauge(MetricWorkerJobsProcessed, expectedLabels)
	assert.Equal(t, 0.0, jobsProcessed, "Expected no worker metrics when tracker is disabled")
}

func TestTrackError(t *testing.T) {
	collector := NewBasicCollector()
	tracker := NewPerformanceTracker(collector)

	labels := map[string]string{"module": "consensus"}

	tracker.TrackError("ValidationError", labels)
	tracker.TrackError("NetworkError", labels)

	// Verify errors were tracked by checking all metrics
	allMetrics := collector.GetAllMetrics()

	foundValidation := false
	foundNetwork := false

	for _, metric := range allMetrics {
		if strings.Contains(metric.Name, MetricErrorsTotal) && strings.Contains(metric.Name, "ValidationError") {
			assert.Equal(t, 1.0, metric.Value, "Expected validation errors to be 1")
			foundValidation = true
		}
		if strings.Contains(metric.Name, MetricErrorsTotal) && strings.Contains(metric.Name, "NetworkError") {
			assert.Equal(t, 1.0, metric.Value, "Expected network errors to be 1")
			foundNetwork = true
		}
	}

	assert.True(t, foundValidation, "Validation error metric not found")
	assert.True(t, foundNetwork, "Network error metric not found")
}

func TestTrackErrorWithNilLabels(t *testing.T) {
	collector := NewBasicCollector()
	tracker := NewPerformanceTracker(collector)

	tracker.TrackError("DatabaseError", nil)

	expectedLabels := map[string]string{LabelErrorType: "DatabaseError"}
	errors := collector.GetCounter(MetricErrorsTotal, expectedLabels)
	assert.Equal(t, 1.0, errors, "Expected database errors to be 1")
}

func TestTrackErrorWhenDisabled(t *testing.T) {
	collector := NewBasicCollector()
	tracker := NewPerformanceTracker(collector)
	tracker.Disable()

	tracker.TrackError("TestError", nil)

	expectedLabels := map[string]string{LabelErrorType: "TestError"}
	errors := collector.GetCounter(MetricErrorsTotal, expectedLabels)
	assert.Equal(t, 0.0, errors, "Expected no error metrics when tracker is disabled")
}

func TestTrackStorageOperation(t *testing.T) {
	collector := NewBasicCollector()
	tracker := NewPerformanceTracker(collector)

	labels := map[string]string{"backend": "memory"}

	// Track successful operation
	tracker.TrackStorageOperation("put", 10*time.Millisecond, true, labels)

	// Track failed operation
	tracker.TrackStorageOperation("get", 5*time.Millisecond, false, labels)

	// Verify metrics were tracked by checking all metrics
	allMetrics := collector.GetAllMetrics()

	foundPutTotal := false
	foundPutSuccess := false
	foundGetFailed := false
	foundDuration := false

	for _, metric := range allMetrics {
		if strings.Contains(metric.Name, MetricStorageOperationsTotal) && strings.Contains(metric.Name, "put") {
			assert.Equal(t, 1.0, metric.Value, "Expected put total to be 1")
			foundPutTotal = true
		}
		if strings.Contains(metric.Name, MetricStorageOperationsSuccess) && strings.Contains(metric.Name, "put") {
			assert.Equal(t, 1.0, metric.Value, "Expected put success to be 1")
			foundPutSuccess = true
		}
		if strings.Contains(metric.Name, MetricStorageOperationsFailed) && strings.Contains(metric.Name, "get") {
			assert.Equal(t, 1.0, metric.Value, "Expected get failed to be 1")
			foundGetFailed = true
		}
		if strings.Contains(metric.Name, MetricStorageOperationDuration) {
			foundDuration = true
		}
	}

	assert.True(t, foundPutTotal, "Put total metric not found")
	assert.True(t, foundPutSuccess, "Put success metric not found")
	assert.True(t, foundGetFailed, "Get failed metric not found")
	assert.True(t, foundDuration, "Duration metric not found")
}

func TestTrackStorageOperationWithNilLabels(t *testing.T) {
	collector := NewBasicCollector()
	tracker := NewPerformanceTracker(collector)

	tracker.TrackStorageOperation("delete", 15*time.Millisecond, true, nil)

	expectedLabels := map[string]string{LabelOperation: "delete"}
	total := collector.GetCounter(MetricStorageOperationsTotal, expectedLabels)
	assert.Equal(t, 1.0, total, "Expected delete total to be 1")
}

func TestTrackStorageOperationWhenDisabled(t *testing.T) {
	collector := NewBasicCollector()
	tracker := NewPerformanceTracker(collector)
	tracker.Disable()

	tracker.TrackStorageOperation("put", 10*time.Millisecond, true, nil)

	expectedLabels := map[string]string{LabelOperation: "put"}
	total := collector.GetCounter(MetricStorageOperationsTotal, expectedLabels)
	assert.Equal(t, 0.0, total, "Expected no storage metrics when tracker is disabled")
}

func TestTrackNetworkActivity(t *testing.T) {
	collector := NewBasicCollector()
	tracker := NewPerformanceTracker(collector)

	labels := map[string]string{"peer": "node1"}

	tracker.TrackNetworkActivity(1024, 2048, labels)
	tracker.TrackNetworkActivity(512, 1024, labels)

	// Verify bytes received counter
	bytesReceived := collector.GetCounter(MetricNetworkBytesReceived, labels)
	assert.Equal(t, 1536.0, bytesReceived, "Expected bytes received to be 1536") // 1024 + 512

	// Verify bytes sent counter
	bytesSent := collector.GetCounter(MetricNetworkBytesSent, labels)
	assert.Equal(t, 3072.0, bytesSent, "Expected bytes sent to be 3072") // 2048 + 1024
}

func TestTrackNetworkActivityWhenDisabled(t *testing.T) {
	collector := NewBasicCollector()
	tracker := NewPerformanceTracker(collector)
	tracker.Disable()

	labels := map[string]string{"peer": "node1"}

	tracker.TrackNetworkActivity(1024, 2048, labels)

	bytesReceived := collector.GetCounter(MetricNetworkBytesReceived, labels)
	assert.Equal(t, 0.0, bytesReceived, "Expected no network metrics when tracker is disabled")
}

func TestTrackConsensusMetrics(t *testing.T) {
	collector := NewBasicCollector()
	tracker := NewPerformanceTracker(collector)

	labels := map[string]string{"algorithm": "pow"}

	tracker.TrackConsensusMetrics(1000000, 10*time.Second, labels)

	// Verify difficulty gauge
	difficulty := collector.GetGauge(MetricConsensusDifficulty, labels)
	assert.Equal(t, 1000000.0, difficulty, "Expected difficulty to be 1000000")

	// Verify block time gauge
	blockTime := collector.GetGauge(MetricConsensusBlockTime, labels)
	assert.Equal(t, 10.0, blockTime, "Expected block time to be 10 seconds")
}

func TestTrackConsensusMetricsWhenDisabled(t *testing.T) {
	collector := NewBasicCollector()
	tracker := NewPerformanceTracker(collector)
	tracker.Disable()

	labels := map[string]string{"algorithm": "pos"}

	tracker.TrackConsensusMetrics(500000, 5*time.Second, labels)

	difficulty := collector.GetGauge(MetricConsensusDifficulty, labels)
	assert.Equal(t, 0.0, difficulty, "Expected no consensus metrics when tracker is disabled")
}

func TestGetSnapshot(t *testing.T) {
	collector := NewBasicCollector()
	tracker := NewPerformanceTracker(collector)

	labels := map[string]string{}

	collector.AddCounter("test_counter", 10, labels)
	collector.SetGauge("test_gauge", 50, labels)

	snapshot := tracker.GetSnapshot()

	assert.Len(t, snapshot, 2, "Expected snapshot to have 2 metrics")
}

func TestGetSnapshotWhenDisabled(t *testing.T) {
	collector := NewBasicCollector()
	tracker := NewPerformanceTracker(collector)

	collector.AddCounter("test_counter", 10, map[string]string{})

	tracker.Disable()

	snapshot := tracker.GetSnapshot()

	assert.Empty(t, snapshot, "Expected empty snapshot when tracker is disabled")
}

func TestPerformanceTrackerReset(t *testing.T) {
	collector := NewBasicCollector()
	tracker := NewPerformanceTracker(collector)

	startTime := tracker.startTime

	labels := map[string]string{}
	collector.AddCounter("test_counter", 10, labels)

	// Wait a bit to ensure time difference
	time.Sleep(10 * time.Millisecond)

	tracker.Reset()

	// Verify metrics were reset
	snapshot := tracker.GetSnapshot()
	assert.Empty(t, snapshot, "Expected empty snapshot after reset")

	// Verify start time was reset
	assert.True(t, tracker.startTime.After(startTime), "Expected start time to be updated after reset")
}

func TestMetricNameConstants(t *testing.T) {
	// Verify all metric name constants are defined
	metricNames := []string{
		MetricSystemMemoryAlloc,
		MetricSystemMemoryTotalAlloc,
		MetricSystemMemorySys,
		MetricSystemMemoryHeapAlloc,
		MetricSystemMemoryHeapSys,
		MetricSystemMemoryHeapIdle,
		MetricSystemMemoryHeapInUse,
		MetricSystemGCRuns,
		MetricSystemGCPause,
		MetricSystemGoroutines,
		MetricSystemCPUCores,
		MetricSystemUptime,
		MetricOperationStarted,
		MetricOperationCompleted,
		MetricOperationDuration,
		MetricBlockHeight,
		MetricBlocksProcessed,
		MetricTransactionsProcessed,
		MetricValidationDuration,
		MetricValidationsTotal,
		MetricValidationsSuccess,
		MetricValidationsFailed,
		MetricWorkerJobsProcessed,
		MetricWorkerThroughput,
		MetricErrorsTotal,
		MetricStorageOperationDuration,
		MetricStorageOperationsTotal,
		MetricStorageOperationsSuccess,
		MetricStorageOperationsFailed,
		MetricNetworkBytesReceived,
		MetricNetworkBytesSent,
		MetricConsensusDifficulty,
		MetricConsensusBlockTime,
	}

	for _, name := range metricNames {
		assert.NotEmpty(t, name, "Metric name constant should not be empty")
	}
}

func TestLabelKeyConstants(t *testing.T) {
	labelKeys := []string{
		LabelWorkerID,
		LabelErrorType,
		LabelOperation,
	}

	for _, key := range labelKeys {
		assert.NotEmpty(t, key, "Label key constant should not be empty")
	}
}
