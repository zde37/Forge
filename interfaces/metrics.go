package interfaces

import "time"

// MetricType represents the type of metric
type MetricType string

const (
	MetricTypeCounter   MetricType = "counter"
	MetricTypeGauge     MetricType = "gauge"
	MetricTypeHistogram MetricType = "histogram"
	MetricTypeSummary   MetricType = "summary"
)

// Collector defines the interface for metrics collection
type Collector interface {
	// Counter operations
	IncrementCounter(name string, labels map[string]string)
	AddCounter(name string, value float64, labels map[string]string)
	GetCounter(name string, labels map[string]string) float64

	// Gauge operations
	SetGauge(name string, value float64, labels map[string]string)
	IncrementGauge(name string, labels map[string]string)
	DecrementGauge(name string, labels map[string]string)
	AddGauge(name string, value float64, labels map[string]string)
	GetGauge(name string, labels map[string]string) float64

	// Histogram operations
	ObserveHistogram(name string, value float64, labels map[string]string)
	GetHistogram(name string, labels map[string]string) *HistogramData

	// Summary operations
	ObserveSummary(name string, value float64, labels map[string]string)
	GetSummary(name string, labels map[string]string) *SummaryData

	// Timing helpers
	RecordDuration(name string, duration time.Duration, labels map[string]string)
	StartTimer(name string, labels map[string]string) func()

	// Metrics retrieval
	GetAllMetrics() map[string]Metric
	Reset()
}

// Metric represents a single metric
type Metric struct {
	Name   string
	Type   MetricType
	Value  float64
	Labels map[string]string
	Data   any
}

// HistogramData contains histogram statistics
type HistogramData struct {
	Count   uint64
	Sum     float64
	Min     float64
	Max     float64
	Mean    float64
	Stddev  float64
	Buckets map[float64]uint64
}

// SummaryData contains summary statistics
type SummaryData struct {
	Count     uint64
	Sum       float64
	Min       float64
	Max       float64
	Mean      float64
	Quantiles map[float64]float64 // e.g., 0.5 -> median, 0.95 -> 95th percentile
}
