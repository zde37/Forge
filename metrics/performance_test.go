package metrics

import (
	"strings"
	"testing"
	"time"
)

func TestNewPerformanceTracker(t *testing.T) {
	collector := NewBasicCollector()
	tracker := NewPerformanceTracker(collector)

	if tracker == nil {
		t.Fatal("NewPerformanceTracker returned nil")
	}

	if tracker.collector == nil {
		t.Error("Collector should not be nil")
	}

	if tracker.startTime.IsZero() {
		t.Error("Start time should be set")
	}

	if !tracker.enabled {
		t.Error("Tracker should be enabled by default")
	}
}

func TestPerformanceTrackerEnableDisable(t *testing.T) {
	collector := NewBasicCollector()
	tracker := NewPerformanceTracker(collector)

	if !tracker.IsEnabled() {
		t.Error("Tracker should be enabled by default")
	}

	tracker.Disable()
	if tracker.IsEnabled() {
		t.Error("Tracker should be disabled")
	}

	tracker.Enable()
	if !tracker.IsEnabled() {
		t.Error("Tracker should be enabled")
	}
}

func TestCollectSystemMetrics(t *testing.T) {
	collector := NewBasicCollector()
	tracker := NewPerformanceTracker(collector)

	tracker.CollectSystemMetrics()

	// Verify that system metrics were collected
	labels := map[string]string{}

	memAlloc := collector.GetGauge(MetricSystemMemoryAlloc, labels)
	if memAlloc == 0 {
		t.Error("Expected non-zero memory allocation metric")
	}

	goroutines := collector.GetGauge(MetricSystemGoroutines, labels)
	if goroutines == 0 {
		t.Error("Expected non-zero goroutines metric")
	}

	cpuCores := collector.GetGauge(MetricSystemCPUCores, labels)
	if cpuCores == 0 {
		t.Error("Expected non-zero CPU cores metric")
	}

	uptime := collector.GetGauge(MetricSystemUptime, labels)
	if uptime < 0 {
		t.Error("Expected non-negative uptime metric")
	}
}

func TestCollectSystemMetricsWhenDisabled(t *testing.T) {
	collector := NewBasicCollector()
	tracker := NewPerformanceTracker(collector)

	tracker.Disable()
	tracker.CollectSystemMetrics()

	labels := map[string]string{}

	// When disabled, no metrics should be collected
	memAlloc := collector.GetGauge(MetricSystemMemoryAlloc, labels)
	if memAlloc != 0 {
		t.Error("Expected no metrics when tracker is disabled")
	}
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
	if started != 1.0 {
		t.Errorf("Expected operation started counter to be 1, got %f", started)
	}

	// Verify operation completed counter
	completed := collector.GetCounter(MetricOperationCompleted, labels)
	if completed != 1.0 {
		t.Errorf("Expected operation completed counter to be 1, got %f", completed)
	}

	// Verify operation duration was recorded
	durationData := collector.GetHistogram(MetricOperationDuration, labels)
	if durationData.Count != 1 {
		t.Errorf("Expected operation duration count to be 1, got %d", durationData.Count)
	}

	if durationData.Sum < 0.05 {
		t.Errorf("Expected operation duration to be at least 0.05 seconds, got %f", durationData.Sum)
	}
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
	if started != 0.0 {
		t.Error("Expected no operation metrics when tracker is disabled")
	}
}

func TestTrackBlockProcessing(t *testing.T) {
	collector := NewBasicCollector()
	tracker := NewPerformanceTracker(collector)

	labels := map[string]string{"chain": "main"}

	tracker.TrackBlockProcessing(100, 50, labels)
	tracker.TrackBlockProcessing(101, 75, labels)

	// Verify block height gauge
	blockHeight := collector.GetGauge(MetricBlockHeight, labels)
	if blockHeight != 101 {
		t.Errorf("Expected block height 101, got %f", blockHeight)
	}

	// Verify blocks processed counter
	blocksProcessed := collector.GetCounter(MetricBlocksProcessed, labels)
	if blocksProcessed != 2.0 {
		t.Errorf("Expected blocks processed to be 2, got %f", blocksProcessed)
	}

	// Verify transactions processed counter
	txProcessed := collector.GetCounter(MetricTransactionsProcessed, labels)
	if txProcessed != 125.0 { // 50 + 75
		t.Errorf("Expected transactions processed to be 125, got %f", txProcessed)
	}
}

func TestTrackBlockProcessingWhenDisabled(t *testing.T) {
	collector := NewBasicCollector()
	tracker := NewPerformanceTracker(collector)
	tracker.Disable()

	labels := map[string]string{"chain": "main"}

	tracker.TrackBlockProcessing(100, 50, labels)

	blockHeight := collector.GetGauge(MetricBlockHeight, labels)
	if blockHeight != 0 {
		t.Error("Expected no block metrics when tracker is disabled")
	}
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
	if total != 2.0 {
		t.Errorf("Expected total validations to be 2, got %f", total)
	}

	// Verify successful validations
	success := collector.GetCounter(MetricValidationsSuccess, labels)
	if success != 1.0 {
		t.Errorf("Expected successful validations to be 1, got %f", success)
	}

	// Verify failed validations
	failed := collector.GetCounter(MetricValidationsFailed, labels)
	if failed != 1.0 {
		t.Errorf("Expected failed validations to be 1, got %f", failed)
	}

	// Verify validation duration was recorded
	durationData := collector.GetHistogram(MetricValidationDuration, labels)
	if durationData.Count != 2 {
		t.Errorf("Expected validation duration count to be 2, got %d", durationData.Count)
	}

	expectedSum := 0.15 // 0.1 + 0.05
	if !almostEqual(durationData.Sum, expectedSum) {
		t.Errorf("Expected validation duration sum to be %f, got %f", expectedSum, durationData.Sum)
	}
}

func TestTrackValidationWhenDisabled(t *testing.T) {
	collector := NewBasicCollector()
	tracker := NewPerformanceTracker(collector)
	tracker.Disable()

	labels := map[string]string{"validator": "rule1"}

	tracker.TrackValidation(true, 100*time.Millisecond, labels)

	total := collector.GetCounter(MetricValidationsTotal, labels)
	if total != 0 {
		t.Error("Expected no validation metrics when tracker is disabled")
	}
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
			if metric.Value != 100.0 {
				t.Errorf("Expected jobs processed to be 100, got %f", metric.Value)
			}
			foundJobs = true
		}
		if strings.Contains(metric.Name, MetricWorkerThroughput) && strings.Contains(metric.Name, "worker-1") {
			if metric.Value != 50.5 {
				t.Errorf("Expected throughput to be 50.5, got %f", metric.Value)
			}
			foundThroughput = true
		}
	}

	if !foundJobs {
		t.Error("Jobs processed metric not found")
	}

	if !foundThroughput {
		t.Error("Throughput metric not found")
	}
}

func TestTrackWorkerActivityWithNilLabels(t *testing.T) {
	collector := NewBasicCollector()
	tracker := NewPerformanceTracker(collector)

	tracker.TrackWorkerActivity("worker-2", 200, 75.0, nil)

	// Labels should be created with worker_id
	expectedLabels := map[string]string{LabelWorkerID: "worker-2"}

	jobsProcessed := collector.GetGauge(MetricWorkerJobsProcessed, expectedLabels)
	if jobsProcessed != 200.0 {
		t.Errorf("Expected jobs processed to be 200, got %f", jobsProcessed)
	}
}

func TestTrackWorkerActivityWhenDisabled(t *testing.T) {
	collector := NewBasicCollector()
	tracker := NewPerformanceTracker(collector)
	tracker.Disable()

	tracker.TrackWorkerActivity("worker-1", 100, 50.5, nil)

	expectedLabels := map[string]string{LabelWorkerID: "worker-1"}
	jobsProcessed := collector.GetGauge(MetricWorkerJobsProcessed, expectedLabels)
	if jobsProcessed != 0 {
		t.Error("Expected no worker metrics when tracker is disabled")
	}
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
			if metric.Value != 1.0 {
				t.Errorf("Expected validation errors to be 1, got %f", metric.Value)
			}
			foundValidation = true
		}
		if strings.Contains(metric.Name, MetricErrorsTotal) && strings.Contains(metric.Name, "NetworkError") {
			if metric.Value != 1.0 {
				t.Errorf("Expected network errors to be 1, got %f", metric.Value)
			}
			foundNetwork = true
		}
	}

	if !foundValidation {
		t.Error("Validation error metric not found")
	}

	if !foundNetwork {
		t.Error("Network error metric not found")
	}
}

func TestTrackErrorWithNilLabels(t *testing.T) {
	collector := NewBasicCollector()
	tracker := NewPerformanceTracker(collector)

	tracker.TrackError("DatabaseError", nil)

	expectedLabels := map[string]string{LabelErrorType: "DatabaseError"}
	errors := collector.GetCounter(MetricErrorsTotal, expectedLabels)
	if errors != 1.0 {
		t.Errorf("Expected database errors to be 1, got %f", errors)
	}
}

func TestTrackErrorWhenDisabled(t *testing.T) {
	collector := NewBasicCollector()
	tracker := NewPerformanceTracker(collector)
	tracker.Disable()

	tracker.TrackError("TestError", nil)

	expectedLabels := map[string]string{LabelErrorType: "TestError"}
	errors := collector.GetCounter(MetricErrorsTotal, expectedLabels)
	if errors != 0 {
		t.Error("Expected no error metrics when tracker is disabled")
	}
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
			if metric.Value != 1.0 {
				t.Errorf("Expected put total to be 1, got %f", metric.Value)
			}
			foundPutTotal = true
		}
		if strings.Contains(metric.Name, MetricStorageOperationsSuccess) && strings.Contains(metric.Name, "put") {
			if metric.Value != 1.0 {
				t.Errorf("Expected put success to be 1, got %f", metric.Value)
			}
			foundPutSuccess = true
		}
		if strings.Contains(metric.Name, MetricStorageOperationsFailed) && strings.Contains(metric.Name, "get") {
			if metric.Value != 1.0 {
				t.Errorf("Expected get failed to be 1, got %f", metric.Value)
			}
			foundGetFailed = true
		}
		if strings.Contains(metric.Name, MetricStorageOperationDuration) {
			foundDuration = true
		}
	}

	if !foundPutTotal {
		t.Error("Put total metric not found")
	}

	if !foundPutSuccess {
		t.Error("Put success metric not found")
	}

	if !foundGetFailed {
		t.Error("Get failed metric not found")
	}

	if !foundDuration {
		t.Error("Duration metric not found")
	}
}

func TestTrackStorageOperationWithNilLabels(t *testing.T) {
	collector := NewBasicCollector()
	tracker := NewPerformanceTracker(collector)

	tracker.TrackStorageOperation("delete", 15*time.Millisecond, true, nil)

	expectedLabels := map[string]string{LabelOperation: "delete"}
	total := collector.GetCounter(MetricStorageOperationsTotal, expectedLabels)
	if total != 1.0 {
		t.Errorf("Expected delete total to be 1, got %f", total)
	}
}

func TestTrackStorageOperationWhenDisabled(t *testing.T) {
	collector := NewBasicCollector()
	tracker := NewPerformanceTracker(collector)
	tracker.Disable()

	tracker.TrackStorageOperation("put", 10*time.Millisecond, true, nil)

	expectedLabels := map[string]string{LabelOperation: "put"}
	total := collector.GetCounter(MetricStorageOperationsTotal, expectedLabels)
	if total != 0 {
		t.Error("Expected no storage metrics when tracker is disabled")
	}
}

func TestTrackNetworkActivity(t *testing.T) {
	collector := NewBasicCollector()
	tracker := NewPerformanceTracker(collector)

	labels := map[string]string{"peer": "node1"}

	tracker.TrackNetworkActivity(1024, 2048, labels)
	tracker.TrackNetworkActivity(512, 1024, labels)

	// Verify bytes received counter
	bytesReceived := collector.GetCounter(MetricNetworkBytesReceived, labels)
	if bytesReceived != 1536.0 { // 1024 + 512
		t.Errorf("Expected bytes received to be 1536, got %f", bytesReceived)
	}

	// Verify bytes sent counter
	bytesSent := collector.GetCounter(MetricNetworkBytesSent, labels)
	if bytesSent != 3072.0 { // 2048 + 1024
		t.Errorf("Expected bytes sent to be 3072, got %f", bytesSent)
	}
}

func TestTrackNetworkActivityWhenDisabled(t *testing.T) {
	collector := NewBasicCollector()
	tracker := NewPerformanceTracker(collector)
	tracker.Disable()

	labels := map[string]string{"peer": "node1"}

	tracker.TrackNetworkActivity(1024, 2048, labels)

	bytesReceived := collector.GetCounter(MetricNetworkBytesReceived, labels)
	if bytesReceived != 0 {
		t.Error("Expected no network metrics when tracker is disabled")
	}
}

func TestTrackConsensusMetrics(t *testing.T) {
	collector := NewBasicCollector()
	tracker := NewPerformanceTracker(collector)

	labels := map[string]string{"algorithm": "pow"}

	tracker.TrackConsensusMetrics(1000000, 10*time.Second, labels)

	// Verify difficulty gauge
	difficulty := collector.GetGauge(MetricConsensusDifficulty, labels)
	if difficulty != 1000000.0 {
		t.Errorf("Expected difficulty to be 1000000, got %f", difficulty)
	}

	// Verify block time gauge
	blockTime := collector.GetGauge(MetricConsensusBlockTime, labels)
	if blockTime != 10.0 {
		t.Errorf("Expected block time to be 10 seconds, got %f", blockTime)
	}
}

func TestTrackConsensusMetricsWhenDisabled(t *testing.T) {
	collector := NewBasicCollector()
	tracker := NewPerformanceTracker(collector)
	tracker.Disable()

	labels := map[string]string{"algorithm": "pos"}

	tracker.TrackConsensusMetrics(500000, 5*time.Second, labels)

	difficulty := collector.GetGauge(MetricConsensusDifficulty, labels)
	if difficulty != 0 {
		t.Error("Expected no consensus metrics when tracker is disabled")
	}
}

func TestGetSnapshot(t *testing.T) {
	collector := NewBasicCollector()
	tracker := NewPerformanceTracker(collector)

	labels := map[string]string{}

	collector.AddCounter("test_counter", 10, labels)
	collector.SetGauge("test_gauge", 50, labels)

	snapshot := tracker.GetSnapshot()

	if len(snapshot) != 2 {
		t.Errorf("Expected snapshot to have 2 metrics, got %d", len(snapshot))
	}
}

func TestGetSnapshotWhenDisabled(t *testing.T) {
	collector := NewBasicCollector()
	tracker := NewPerformanceTracker(collector)

	collector.AddCounter("test_counter", 10, map[string]string{})

	tracker.Disable()

	snapshot := tracker.GetSnapshot()

	if len(snapshot) != 0 {
		t.Error("Expected empty snapshot when tracker is disabled")
	}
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
	if len(snapshot) != 0 {
		t.Error("Expected empty snapshot after reset")
	}

	// Verify start time was reset
	if !tracker.startTime.After(startTime) {
		t.Error("Expected start time to be updated after reset")
	}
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
		if name == "" {
			t.Error("Metric name constant should not be empty")
		}
	}
}

func TestLabelKeyConstants(t *testing.T) {
	labelKeys := []string{
		LabelWorkerID,
		LabelErrorType,
		LabelOperation,
	}

	for _, key := range labelKeys {
		if key == "" {
			t.Error("Label key constant should not be empty")
		}
	}
}
