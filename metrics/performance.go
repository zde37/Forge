package metrics

import (
	"runtime"
	"sync"
	"time"

	"github.com/zde37/forge/interfaces"
)

const (
	// System metrics
	MetricSystemMemoryAlloc      = "system_memory_alloc_bytes"
	MetricSystemMemoryTotalAlloc = "system_memory_total_alloc_bytes"
	MetricSystemMemorySys        = "system_memory_sys_bytes"
	MetricSystemMemoryHeapAlloc  = "system_memory_heap_alloc_bytes"
	MetricSystemMemoryHeapSys    = "system_memory_heap_sys_bytes"
	MetricSystemMemoryHeapIdle   = "system_memory_heap_idle_bytes"
	MetricSystemMemoryHeapInUse  = "system_memory_heap_in_use_bytes"
	MetricSystemGCRuns           = "system_gc_runs_total"
	MetricSystemGCPause          = "system_gc_pause_ns"
	MetricSystemGoroutines       = "system_goroutines_total"
	MetricSystemCPUCores         = "system_cpu_cores"
	MetricSystemUptime           = "system_uptime_seconds"

	// Operation metrics
	MetricOperationStarted   = "operation_started_total"
	MetricOperationCompleted = "operation_completed_total"
	MetricOperationDuration  = "operation_duration_seconds"

	// Block metrics
	MetricBlockHeight           = "block_height"
	MetricBlocksProcessed       = "blocks_processed_total"
	MetricTransactionsProcessed = "transactions_processed_total"

	// Validation metrics
	MetricValidationDuration = "validation_duration_seconds"
	MetricValidationsTotal   = "validations_total"
	MetricValidationsSuccess = "validations_success_total"
	MetricValidationsFailed  = "validations_failed_total"

	// Worker metrics
	MetricWorkerJobsProcessed = "worker_jobs_processed_total"
	MetricWorkerThroughput    = "worker_throughput"

	// Error metrics
	MetricErrorsTotal = "errors_total"

	// Storage metrics
	MetricStorageOperationDuration = "storage_operation_duration_seconds"
	MetricStorageOperationsTotal   = "storage_operations_total"
	MetricStorageOperationsSuccess = "storage_operations_success_total"
	MetricStorageOperationsFailed  = "storage_operations_failed_total"

	// Network metrics
	MetricNetworkBytesReceived = "network_bytes_received_total"
	MetricNetworkBytesSent     = "network_bytes_sent_total"

	// Consensus metrics
	MetricConsensusDifficulty = "consensus_difficulty"
	MetricConsensusBlockTime  = "consensus_block_time_seconds"

	// Label key constants
	LabelWorkerID  = "worker_id"
	LabelErrorType = "error_type"
	LabelOperation = "operation"
)

// PerformanceTracker tracks system and application performance metrics
type PerformanceTracker struct {
	mu        sync.RWMutex
	collector interfaces.Collector
	startTime time.Time
	enabled   bool
}

// NewPerformanceTracker creates a new performance tracker
func NewPerformanceTracker(collector interfaces.Collector) *PerformanceTracker {
	return &PerformanceTracker{
		collector: collector,
		startTime: time.Now(),
		enabled:   true,
	}
}

// Enable enables performance tracking
func (pt *PerformanceTracker) Enable() {
	pt.mu.Lock()
	defer pt.mu.Unlock()
	pt.enabled = true
}

// Disable disables performance tracking
func (pt *PerformanceTracker) Disable() {
	pt.mu.Lock()
	defer pt.mu.Unlock()
	pt.enabled = false
}

// IsEnabled returns whether performance tracking is enabled
func (pt *PerformanceTracker) IsEnabled() bool {
	pt.mu.RLock()
	defer pt.mu.RUnlock()
	return pt.enabled
}

// CollectSystemMetrics collects system-level metrics
func (pt *PerformanceTracker) CollectSystemMetrics() {
	if !pt.IsEnabled() {
		return
	}

	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	labels := map[string]string{}

	// Memory metrics
	pt.collector.SetGauge(MetricSystemMemoryAlloc, float64(m.Alloc), labels)
	pt.collector.SetGauge(MetricSystemMemoryTotalAlloc, float64(m.TotalAlloc), labels)
	pt.collector.SetGauge(MetricSystemMemorySys, float64(m.Sys), labels)
	pt.collector.SetGauge(MetricSystemMemoryHeapAlloc, float64(m.HeapAlloc), labels)
	pt.collector.SetGauge(MetricSystemMemoryHeapSys, float64(m.HeapSys), labels)
	pt.collector.SetGauge(MetricSystemMemoryHeapIdle, float64(m.HeapIdle), labels)
	pt.collector.SetGauge(MetricSystemMemoryHeapInUse, float64(m.HeapInuse), labels)

	// GC metrics
	pt.collector.SetGauge(MetricSystemGCRuns, float64(m.NumGC), labels)
	pt.collector.SetGauge(MetricSystemGCPause, float64(m.PauseNs[(m.NumGC+255)%256]), labels)

	// Goroutine metrics
	pt.collector.SetGauge(MetricSystemGoroutines, float64(runtime.NumGoroutine()), labels)

	// CPU metrics
	pt.collector.SetGauge(MetricSystemCPUCores, float64(runtime.NumCPU()), labels)

	// Uptime
	uptime := time.Since(pt.startTime).Seconds()
	pt.collector.SetGauge(MetricSystemUptime, uptime, labels)
}

// TrackOperation tracks the performance of an operation
func (pt *PerformanceTracker) TrackOperation(operation string, labels map[string]string) func() {
	if !pt.IsEnabled() {
		return func() {}
	}

	start := time.Now()
	pt.collector.IncrementCounter(MetricOperationStarted, labels)

	return func() {
		duration := time.Since(start)
		pt.collector.RecordDuration(MetricOperationDuration, duration, labels)
		pt.collector.IncrementCounter(MetricOperationCompleted, labels)
	}
}

// TrackBlockProcessing tracks block processing metrics
func (pt *PerformanceTracker) TrackBlockProcessing(blockHeight uint64, txCount int, labels map[string]string) {
	if !pt.IsEnabled() {
		return
	}

	pt.collector.SetGauge(MetricBlockHeight, float64(blockHeight), labels)
	pt.collector.AddCounter(MetricTransactionsProcessed, float64(txCount), labels)
	pt.collector.IncrementCounter(MetricBlocksProcessed, labels)
}

// TrackValidation tracks validation metrics
func (pt *PerformanceTracker) TrackValidation(success bool, duration time.Duration, labels map[string]string) {
	if !pt.IsEnabled() {
		return
	}

	pt.collector.RecordDuration(MetricValidationDuration, duration, labels)
	pt.collector.IncrementCounter(MetricValidationsTotal, labels)

	if success {
		pt.collector.IncrementCounter(MetricValidationsSuccess, labels)
	} else {
		pt.collector.IncrementCounter(MetricValidationsFailed, labels)
	}
}

// TrackWorkerActivity tracks worker activity metrics
func (pt *PerformanceTracker) TrackWorkerActivity(workerID string, jobsProcessed uint64, throughput float64, labels map[string]string) {
	if !pt.IsEnabled() {
		return
	}

	if labels == nil {
		labels = make(map[string]string)
	}
	labels[LabelWorkerID] = workerID

	pt.collector.SetGauge(MetricWorkerJobsProcessed, float64(jobsProcessed), labels)
	pt.collector.SetGauge(MetricWorkerThroughput, throughput, labels)
}

// TrackError tracks error metrics
func (pt *PerformanceTracker) TrackError(errorType string, labels map[string]string) {
	if !pt.IsEnabled() {
		return
	}

	if labels == nil {
		labels = make(map[string]string)
	}
	labels[LabelErrorType] = errorType

	pt.collector.IncrementCounter(MetricErrorsTotal, labels)
}

// TrackStorageOperation tracks storage operation metrics
func (pt *PerformanceTracker) TrackStorageOperation(operation string, duration time.Duration, success bool, labels map[string]string) {
	if !pt.IsEnabled() {
		return
	}

	if labels == nil {
		labels = make(map[string]string)
	}
	labels[LabelOperation] = operation

	pt.collector.RecordDuration(MetricStorageOperationDuration, duration, labels)
	pt.collector.IncrementCounter(MetricStorageOperationsTotal, labels)

	if success {
		pt.collector.IncrementCounter(MetricStorageOperationsSuccess, labels)
	} else {
		pt.collector.IncrementCounter(MetricStorageOperationsFailed, labels)
	}
}

// TrackNetworkActivity tracks network activity metrics
func (pt *PerformanceTracker) TrackNetworkActivity(bytesReceived, bytesSent uint64, labels map[string]string) {
	if !pt.IsEnabled() {
		return
	}

	pt.collector.AddCounter(MetricNetworkBytesReceived, float64(bytesReceived), labels)
	pt.collector.AddCounter(MetricNetworkBytesSent, float64(bytesSent), labels)
}

// TrackConsensusMetrics tracks consensus-specific metrics
func (pt *PerformanceTracker) TrackConsensusMetrics(difficulty uint64, blockTime time.Duration, labels map[string]string) {
	if !pt.IsEnabled() {
		return
	}

	pt.collector.SetGauge(MetricConsensusDifficulty, float64(difficulty), labels)
	pt.collector.SetGauge(MetricConsensusBlockTime, blockTime.Seconds(), labels)
}

// GetSnapshot returns a snapshot of current metrics
func (pt *PerformanceTracker) GetSnapshot() map[string]interfaces.Metric {
	if !pt.IsEnabled() {
		return make(map[string]interfaces.Metric)
	}

	return pt.collector.GetAllMetrics()
}

// Reset resets all tracked metrics
func (pt *PerformanceTracker) Reset() {
	pt.collector.Reset()
	pt.startTime = time.Now()
}
