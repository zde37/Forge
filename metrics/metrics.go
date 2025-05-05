package metrics

import (
	"fmt"
	"math"
	"sort"
	"sync"
	"time"
)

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

// BasicCollector implements a basic metrics collector
type BasicCollector struct {
	mu         sync.RWMutex
	counters   map[string]float64
	gauges     map[string]float64
	histograms map[string]*histogram
	summaries  map[string]*summary
}

// NewBasicCollector creates a new basic metrics collector
func NewBasicCollector() *BasicCollector {
	return &BasicCollector{
		counters:   make(map[string]float64),
		gauges:     make(map[string]float64),
		histograms: make(map[string]*histogram),
		summaries:  make(map[string]*summary),
	}
}

// IncrementCounter increments a counter by 1
func (c *BasicCollector) IncrementCounter(name string, labels map[string]string) {
	c.AddCounter(name, 1, labels)
}

// AddCounter adds a value to a counter
func (c *BasicCollector) AddCounter(name string, value float64, labels map[string]string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	key := makeKey(name, labels)
	c.counters[key] += value
}

// GetCounter gets a counter value
func (c *BasicCollector) GetCounter(name string, labels map[string]string) float64 {
	c.mu.RLock()
	defer c.mu.RUnlock()

	key := makeKey(name, labels)
	return c.counters[key]
}

// SetGauge sets a gauge value
func (c *BasicCollector) SetGauge(name string, value float64, labels map[string]string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	key := makeKey(name, labels)
	c.gauges[key] = value
}

// IncrementGauge increments a gauge by 1
func (c *BasicCollector) IncrementGauge(name string, labels map[string]string) {
	c.AddGauge(name, 1, labels)
}

// DecrementGauge decrements a gauge by 1
func (c *BasicCollector) DecrementGauge(name string, labels map[string]string) {
	c.AddGauge(name, -1, labels)
}

// AddGauge adds a value to a gauge
func (c *BasicCollector) AddGauge(name string, value float64, labels map[string]string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	key := makeKey(name, labels)
	c.gauges[key] += value
}

// GetGauge gets a gauge value
func (c *BasicCollector) GetGauge(name string, labels map[string]string) float64 {
	c.mu.RLock()
	defer c.mu.RUnlock()

	key := makeKey(name, labels)
	return c.gauges[key]
}

// ObserveHistogram observes a value in a histogram
func (c *BasicCollector) ObserveHistogram(name string, value float64, labels map[string]string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	key := makeKey(name, labels)
	h, exists := c.histograms[key]
	if !exists {
		h = newHistogram()
		c.histograms[key] = h
	}

	h.observe(value)
}

// GetHistogram gets histogram data
func (c *BasicCollector) GetHistogram(name string, labels map[string]string) *HistogramData {
	c.mu.RLock()
	defer c.mu.RUnlock()

	key := makeKey(name, labels)
	h, exists := c.histograms[key]
	if !exists {
		return &HistogramData{}
	}

	return h.getData()
}

// ObserveSummary observes a value in a summary
func (c *BasicCollector) ObserveSummary(name string, value float64, labels map[string]string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	key := makeKey(name, labels)
	s, exists := c.summaries[key]
	if !exists {
		s = newSummary()
		c.summaries[key] = s
	}

	s.observe(value)
}

// GetSummary gets summary data
func (c *BasicCollector) GetSummary(name string, labels map[string]string) *SummaryData {
	c.mu.RLock()
	defer c.mu.RUnlock()

	key := makeKey(name, labels)
	s, exists := c.summaries[key]
	if !exists {
		return &SummaryData{}
	}

	return s.getData()
}

// RecordDuration records a duration
func (c *BasicCollector) RecordDuration(name string, duration time.Duration, labels map[string]string) {
	c.ObserveHistogram(name, duration.Seconds(), labels)
}

// StartTimer starts a timer and returns a function to stop it
func (c *BasicCollector) StartTimer(name string, labels map[string]string) func() {
	start := time.Now()
	return func() {
		duration := time.Since(start)
		c.RecordDuration(name, duration, labels)
	}
}

// GetAllMetrics returns all metrics
func (c *BasicCollector) GetAllMetrics() map[string]Metric {
	c.mu.RLock()
	defer c.mu.RUnlock()

	metrics := make(map[string]Metric)

	// Add counters
	for key, value := range c.counters {
		metrics[key] = Metric{
			Name:  key,
			Type:  MetricTypeCounter,
			Value: value,
		}
	}

	// Add gauges
	for key, value := range c.gauges {
		metrics[key] = Metric{
			Name:  key,
			Type:  MetricTypeGauge,
			Value: value,
		}
	}

	// Add histograms
	for key, h := range c.histograms {
		metrics[key] = Metric{
			Name: key,
			Type: MetricTypeHistogram,
			Data: h.getData(),
		}
	}

	// Add summaries
	for key, s := range c.summaries {
		metrics[key] = Metric{
			Name: key,
			Type: MetricTypeSummary,
			Data: s.getData(),
		}
	}

	return metrics
}

// Reset resets all metrics
func (c *BasicCollector) Reset() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.counters = make(map[string]float64)
	c.gauges = make(map[string]float64)
	c.histograms = make(map[string]*histogram)
	c.summaries = make(map[string]*summary)
}

// makeKey creates a unique key from name and labels
func makeKey(name string, labels map[string]string) string {
	if len(labels) == 0 {
		return name
	}

	key := name
	for k, v := range labels {
		key += fmt.Sprintf("_%s=%s", k, v)
	}
	return key
}

// histogram implements histogram tracking
type histogram struct {
	mu      sync.RWMutex
	count   uint64
	sum     float64
	min     float64
	max     float64
	values  []float64
	buckets map[float64]uint64
}

// defaultBuckets returns production-grade histogram buckets
// Based on Prometheus default buckets: 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10
func defaultBuckets() []float64 {
	return []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10}
}

func newHistogram() *histogram {
	h := &histogram{
		min:     0,
		max:     0,
		values:  []float64{},
		buckets: make(map[float64]uint64),
	}

	// Initialize buckets with default values
	for _, bucket := range defaultBuckets() {
		h.buckets[bucket] = 0
	}

	return h
}

func (h *histogram) observe(value float64) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.count++
	h.sum += value
	h.values = append(h.values, value)

	if h.count == 1 {
		h.min = value
		h.max = value
	} else {
		if value < h.min {
			h.min = value
		}
		if value > h.max {
			h.max = value
		}
	}

	// Update buckets - increment all buckets that are >= value
	for bucket := range h.buckets {
		if value <= bucket {
			h.buckets[bucket]++
		}
	}
}

func (h *histogram) getData() *HistogramData {
	h.mu.RLock()
	defer h.mu.RUnlock()

	mean := 0.0
	if h.count > 0 {
		mean = h.sum / float64(h.count)
	}

	// Calculate standard deviation
	stddev := 0.0
	if h.count > 1 {
		variance := 0.0
		for _, v := range h.values {
			diff := v - mean
			variance += diff * diff
		}
		variance /= float64(h.count - 1)
		stddev = math.Sqrt(variance)
	}

	// Copy buckets
	bucketsCopy := make(map[float64]uint64, len(h.buckets))
	for k, v := range h.buckets {
		bucketsCopy[k] = v
	}

	return &HistogramData{
		Count:   h.count,
		Sum:     h.sum,
		Min:     h.min,
		Max:     h.max,
		Mean:    mean,
		Stddev:  stddev,
		Buckets: bucketsCopy,
	}
}

// summary implements summary tracking
type summary struct {
	mu     sync.RWMutex
	count  uint64
	sum    float64
	min    float64
	max    float64
	values []float64
}

func newSummary() *summary {
	return &summary{
		values: []float64{},
	}
}

func (s *summary) observe(value float64) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.count++
	s.sum += value
	s.values = append(s.values, value)

	if s.count == 1 {
		s.min = value
		s.max = value
	} else {
		if value < s.min {
			s.min = value
		}
		if value > s.max {
			s.max = value
		}
	}
}

func (s *summary) getData() *SummaryData {
	s.mu.RLock()
	defer s.mu.RUnlock()

	mean := 0.0
	if s.count > 0 {
		mean = s.sum / float64(s.count)
	}

	// Calculate quantiles
	quantiles := make(map[float64]float64)
	if len(s.values) > 0 {
		// Sort values for accurate quantile calculation
		sortedValues := make([]float64, len(s.values))
		copy(sortedValues, s.values)
		sort.Float64s(sortedValues)

		// Calculate standard quantiles: 0.5 (median), 0.9, 0.95, 0.99
		quantileTargets := []float64{0.5, 0.9, 0.95, 0.99}
		for _, q := range quantileTargets {
			quantiles[q] = calculateQuantile(sortedValues, q)
		}
	}

	return &SummaryData{
		Count:     s.count,
		Sum:       s.sum,
		Min:       s.min,
		Max:       s.max,
		Mean:      mean,
		Quantiles: quantiles,
	}
}

// calculateQuantile calculates a quantile value using linear interpolation
// sortedValues must be pre-sorted in ascending order
// quantile should be between 0 and 1 (e.g., 0.5 for median, 0.95 for 95th percentile)
func calculateQuantile(sortedValues []float64, quantile float64) float64 {
	if len(sortedValues) == 0 {
		return 0.0
	}
	if len(sortedValues) == 1 {
		return sortedValues[0]
	}

	// Calculate the rank (position) for this quantile
	// Rank ranges from 0 to len-1
	rank := quantile * float64(len(sortedValues)-1)

	// Get the lower and upper indices
	lowerIndex := int(math.Floor(rank))
	upperIndex := int(math.Ceil(rank))

	// If rank is exactly on an index, return that value
	if lowerIndex == upperIndex {
		return sortedValues[lowerIndex]
	}

	// Linear interpolation between the two closest values
	weight := rank - float64(lowerIndex)
	return sortedValues[lowerIndex]*(1-weight) + sortedValues[upperIndex]*weight
}
