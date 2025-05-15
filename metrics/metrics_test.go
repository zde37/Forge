package metrics

import (
	"math"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestNewBasicCollector(t *testing.T) {
	collector := NewBasicCollector()

	if collector == nil {
		t.Fatal("NewBasicCollector returned nil")
	}

	if collector.counters == nil {
		t.Error("Counters map should not be nil")
	}

	if collector.gauges == nil {
		t.Error("Gauges map should not be nil")
	}

	if collector.histograms == nil {
		t.Error("Histograms map should not be nil")
	}

	if collector.summaries == nil {
		t.Error("Summaries map should not be nil")
	}
}

func TestIncrementCounter(t *testing.T) {
	collector := NewBasicCollector()
	labels := map[string]string{"env": "test"}

	collector.IncrementCounter("test_counter", labels)

	value := collector.GetCounter("test_counter", labels)
	if value != 1.0 {
		t.Errorf("Expected counter value 1.0, got %f", value)
	}

	collector.IncrementCounter("test_counter", labels)
	value = collector.GetCounter("test_counter", labels)
	if value != 2.0 {
		t.Errorf("Expected counter value 2.0, got %f", value)
	}
}

func TestAddCounter(t *testing.T) {
	collector := NewBasicCollector()
	labels := map[string]string{"service": "api"}

	collector.AddCounter("requests_total", 5.5, labels)

	value := collector.GetCounter("requests_total", labels)
	if value != 5.5 {
		t.Errorf("Expected counter value 5.5, got %f", value)
	}

	collector.AddCounter("requests_total", 3.2, labels)
	value = collector.GetCounter("requests_total", labels)
	if !almostEqual(value, 8.7) {
		t.Errorf("Expected counter value 8.7, got %f", value)
	}
}

func TestGetCounterNonExistent(t *testing.T) {
	collector := NewBasicCollector()
	labels := map[string]string{"env": "test"}

	value := collector.GetCounter("non_existent", labels)
	if value != 0.0 {
		t.Errorf("Expected non-existent counter to return 0.0, got %f", value)
	}
}

func TestSetGauge(t *testing.T) {
	collector := NewBasicCollector()
	labels := map[string]string{"host": "server1"}

	collector.SetGauge("memory_usage", 1024.5, labels)

	value := collector.GetGauge("memory_usage", labels)
	if value != 1024.5 {
		t.Errorf("Expected gauge value 1024.5, got %f", value)
	}

	collector.SetGauge("memory_usage", 2048.0, labels)
	value = collector.GetGauge("memory_usage", labels)
	if value != 2048.0 {
		t.Errorf("Expected gauge value 2048.0, got %f", value)
	}
}

func TestIncrementGauge(t *testing.T) {
	collector := NewBasicCollector()
	labels := map[string]string{}

	collector.IncrementGauge("active_connections", labels)

	value := collector.GetGauge("active_connections", labels)
	if value != 1.0 {
		t.Errorf("Expected gauge value 1.0, got %f", value)
	}
}

func TestDecrementGauge(t *testing.T) {
	collector := NewBasicCollector()
	labels := map[string]string{}

	collector.SetGauge("queue_size", 10.0, labels)
	collector.DecrementGauge("queue_size", labels)

	value := collector.GetGauge("queue_size", labels)
	if value != 9.0 {
		t.Errorf("Expected gauge value 9.0, got %f", value)
	}
}

func TestAddGauge(t *testing.T) {
	collector := NewBasicCollector()
	labels := map[string]string{}

	collector.AddGauge("temperature", 20.5, labels)
	collector.AddGauge("temperature", 5.3, labels)

	value := collector.GetGauge("temperature", labels)
	if !almostEqual(value, 25.8) {
		t.Errorf("Expected gauge value 25.8, got %f", value)
	}
}

func TestObserveHistogram(t *testing.T) {
	collector := NewBasicCollector()
	labels := map[string]string{}

	collector.ObserveHistogram("request_duration", 0.5, labels)
	collector.ObserveHistogram("request_duration", 1.0, labels)
	collector.ObserveHistogram("request_duration", 2.0, labels)

	data := collector.GetHistogram("request_duration", labels)

	if data.Count != 3 {
		t.Errorf("Expected histogram count 3, got %d", data.Count)
	}

	if !almostEqual(data.Sum, 3.5) {
		t.Errorf("Expected histogram sum 3.5, got %f", data.Sum)
	}

	if data.Min != 0.5 {
		t.Errorf("Expected histogram min 0.5, got %f", data.Min)
	}

	if data.Max != 2.0 {
		t.Errorf("Expected histogram max 2.0, got %f", data.Max)
	}

	expectedMean := 3.5 / 3.0
	if !almostEqual(data.Mean, expectedMean) {
		t.Errorf("Expected histogram mean %f, got %f", expectedMean, data.Mean)
	}
}

func TestGetHistogramNonExistent(t *testing.T) {
	collector := NewBasicCollector()
	labels := map[string]string{}

	data := collector.GetHistogram("non_existent", labels)

	if data.Count != 0 {
		t.Errorf("Expected empty histogram count 0, got %d", data.Count)
	}
}

func TestHistogramBuckets(t *testing.T) {
	collector := NewBasicCollector()
	labels := map[string]string{}

	// Observe values that should fall into specific buckets
	collector.ObserveHistogram("latency", 0.001, labels)  // <= 0.005
	collector.ObserveHistogram("latency", 0.02, labels)   // <= 0.025
	collector.ObserveHistogram("latency", 0.08, labels)   // <= 0.1
	collector.ObserveHistogram("latency", 0.6, labels)    // <= 1
	collector.ObserveHistogram("latency", 3.0, labels)    // <= 5

	data := collector.GetHistogram("latency", labels)

	if data.Buckets == nil {
		t.Fatal("Histogram buckets should not be nil")
	}

	// Check that buckets are cumulative
	if data.Buckets[0.005] != 1 {
		t.Errorf("Expected bucket 0.005 to have count 1, got %d", data.Buckets[0.005])
	}

	if data.Buckets[0.025] != 2 {
		t.Errorf("Expected bucket 0.025 to have count 2, got %d", data.Buckets[0.025])
	}

	if data.Buckets[0.1] != 3 {
		t.Errorf("Expected bucket 0.1 to have count 3, got %d", data.Buckets[0.1])
	}

	if data.Buckets[1] != 4 {
		t.Errorf("Expected bucket 1 to have count 4, got %d", data.Buckets[1])
	}

	if data.Buckets[5] != 5 {
		t.Errorf("Expected bucket 5 to have count 5, got %d", data.Buckets[5])
	}
}

func TestHistogramStandardDeviation(t *testing.T) {
	collector := NewBasicCollector()
	labels := map[string]string{}

	// Add known values to calculate expected stddev
	values := []float64{1.0, 2.0, 3.0, 4.0, 5.0}
	for _, v := range values {
		collector.ObserveHistogram("test_values", v, labels)
	}

	data := collector.GetHistogram("test_values", labels)

	// Expected mean: (1+2+3+4+5)/5 = 3.0
	// Expected variance: ((1-3)^2 + (2-3)^2 + (3-3)^2 + (4-3)^2 + (5-3)^2) / 4 = 10/4 = 2.5
	// Expected stddev: sqrt(2.5) ≈ 1.5811
	expectedStddev := math.Sqrt(2.5)

	if !almostEqual(data.Mean, 3.0) {
		t.Errorf("Expected mean 3.0, got %f", data.Mean)
	}

	if !almostEqual(data.Stddev, expectedStddev) {
		t.Errorf("Expected stddev %f, got %f", expectedStddev, data.Stddev)
	}
}

func TestObserveSummary(t *testing.T) {
	collector := NewBasicCollector()
	labels := map[string]string{}

	collector.ObserveSummary("response_time", 0.5, labels)
	collector.ObserveSummary("response_time", 1.0, labels)
	collector.ObserveSummary("response_time", 1.5, labels)
	collector.ObserveSummary("response_time", 2.0, labels)

	data := collector.GetSummary("response_time", labels)

	if data.Count != 4 {
		t.Errorf("Expected summary count 4, got %d", data.Count)
	}

	if !almostEqual(data.Sum, 5.0) {
		t.Errorf("Expected summary sum 5.0, got %f", data.Sum)
	}

	if data.Min != 0.5 {
		t.Errorf("Expected summary min 0.5, got %f", data.Min)
	}

	if data.Max != 2.0 {
		t.Errorf("Expected summary max 2.0, got %f", data.Max)
	}

	if !almostEqual(data.Mean, 1.25) {
		t.Errorf("Expected summary mean 1.25, got %f", data.Mean)
	}
}

func TestGetSummaryNonExistent(t *testing.T) {
	collector := NewBasicCollector()
	labels := map[string]string{}

	data := collector.GetSummary("non_existent", labels)

	if data.Count != 0 {
		t.Errorf("Expected empty summary count 0, got %d", data.Count)
	}
}

func TestSummaryQuantiles(t *testing.T) {
	collector := NewBasicCollector()
	labels := map[string]string{}

	// Add values from 1 to 100
	for i := 1; i <= 100; i++ {
		collector.ObserveSummary("test_quantiles", float64(i), labels)
	}

	data := collector.GetSummary("test_quantiles", labels)

	if data.Quantiles == nil {
		t.Fatal("Summary quantiles should not be nil")
	}

	// Check median (0.5 quantile)
	median := data.Quantiles[0.5]
	if !almostEqual(median, 50.5) { // Median of 1-100 should be around 50.5
		t.Errorf("Expected median around 50.5, got %f", median)
	}

	// Check 90th percentile
	p90 := data.Quantiles[0.9]
	if p90 < 85 || p90 > 95 { // Should be around 90
		t.Errorf("Expected p90 around 90, got %f", p90)
	}

	// Check 95th percentile
	p95 := data.Quantiles[0.95]
	if p95 < 90 || p95 > 100 { // Should be around 95
		t.Errorf("Expected p95 around 95, got %f", p95)
	}

	// Check 99th percentile
	p99 := data.Quantiles[0.99]
	if p99 < 95 || p99 > 100 { // Should be around 99
		t.Errorf("Expected p99 around 99, got %f", p99)
	}
}

func TestCalculateQuantile(t *testing.T) {
	tests := []struct {
		name     string
		values   []float64
		quantile float64
		expected float64
	}{
		{
			name:     "empty slice",
			values:   []float64{},
			quantile: 0.5,
			expected: 0.0,
		},
		{
			name:     "single value",
			values:   []float64{5.0},
			quantile: 0.5,
			expected: 5.0,
		},
		{
			name:     "median of odd count",
			values:   []float64{1, 2, 3, 4, 5},
			quantile: 0.5,
			expected: 3.0,
		},
		{
			name:     "median of even count",
			values:   []float64{1, 2, 3, 4},
			quantile: 0.5,
			expected: 2.5, // Linear interpolation between 2 and 3
		},
		{
			name:     "minimum (0th percentile)",
			values:   []float64{1, 2, 3, 4, 5},
			quantile: 0.0,
			expected: 1.0,
		},
		{
			name:     "maximum (100th percentile)",
			values:   []float64{1, 2, 3, 4, 5},
			quantile: 1.0,
			expected: 5.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := calculateQuantile(tt.values, tt.quantile)
			if !almostEqual(result, tt.expected) {
				t.Errorf("Expected quantile %f, got %f", tt.expected, result)
			}
		})
	}
}

func TestRecordDuration(t *testing.T) {
	collector := NewBasicCollector()
	labels := map[string]string{}

	duration := 500 * time.Millisecond
	collector.RecordDuration("operation_duration", duration, labels)

	data := collector.GetHistogram("operation_duration", labels)

	if data.Count != 1 {
		t.Errorf("Expected histogram count 1, got %d", data.Count)
	}

	expectedSeconds := 0.5
	if !almostEqual(data.Sum, expectedSeconds) {
		t.Errorf("Expected histogram sum %f seconds, got %f", expectedSeconds, data.Sum)
	}
}

func TestStartTimer(t *testing.T) {
	collector := NewBasicCollector()
	labels := map[string]string{}

	stop := collector.StartTimer("task_duration", labels)

	// Simulate some work
	time.Sleep(50 * time.Millisecond)

	stop()

	data := collector.GetHistogram("task_duration", labels)

	if data.Count != 1 {
		t.Errorf("Expected histogram count 1, got %d", data.Count)
	}

	// Should be at least 50ms (0.05 seconds)
	if data.Sum < 0.05 {
		t.Errorf("Expected duration at least 0.05 seconds, got %f", data.Sum)
	}
}

func TestGetAllMetrics(t *testing.T) {
	collector := NewBasicCollector()

	collector.AddCounter("counter1", 10, map[string]string{"type": "test"})
	collector.SetGauge("gauge1", 50.5, map[string]string{"env": "prod"})
	collector.ObserveHistogram("histogram1", 1.0, map[string]string{})
	collector.ObserveSummary("summary1", 2.0, map[string]string{})

	metrics := collector.GetAllMetrics()

	if len(metrics) != 4 {
		t.Errorf("Expected 4 metrics, got %d", len(metrics))
	}

	// Verify counter
	counterFound := false
	for _, metric := range metrics {
		if strings.Contains(metric.Name, "counter1") {
			if metric.Type != MetricTypeCounter {
				t.Errorf("Expected counter type, got %s", metric.Type)
			}
			counterFound = true
			break
		}
	}
	if !counterFound {
		t.Error("Counter metric not found in all metrics")
	}

	// Verify gauge
	gaugeFound := false
	for _, metric := range metrics {
		if strings.Contains(metric.Name, "gauge1") {
			if metric.Type != MetricTypeGauge {
				t.Errorf("Expected gauge type, got %s", metric.Type)
			}
			gaugeFound = true
			break
		}
	}
	if !gaugeFound {
		t.Error("Gauge metric not found in all metrics")
	}

	// Verify histogram
	histogramFound := false
	for _, metric := range metrics {
		if strings.Contains(metric.Name, "histogram1") {
			if metric.Type != MetricTypeHistogram {
				t.Errorf("Expected histogram type, got %s", metric.Type)
			}
			histogramFound = true
			break
		}
	}
	if !histogramFound {
		t.Error("Histogram metric not found in all metrics")
	}

	// Verify summary
	summaryFound := false
	for _, metric := range metrics {
		if strings.Contains(metric.Name, "summary1") {
			if metric.Type != MetricTypeSummary {
				t.Errorf("Expected summary type, got %s", metric.Type)
			}
			summaryFound = true
			break
		}
	}
	if !summaryFound {
		t.Error("Summary metric not found in all metrics")
	}
}

func TestReset(t *testing.T) {
	collector := NewBasicCollector()

	collector.AddCounter("counter1", 10, map[string]string{})
	collector.SetGauge("gauge1", 50.5, map[string]string{})
	collector.ObserveHistogram("histogram1", 1.0, map[string]string{})
	collector.ObserveSummary("summary1", 2.0, map[string]string{})

	metrics := collector.GetAllMetrics()
	if len(metrics) != 4 {
		t.Errorf("Expected 4 metrics before reset, got %d", len(metrics))
	}

	collector.Reset()

	metrics = collector.GetAllMetrics()
	if len(metrics) != 0 {
		t.Errorf("Expected 0 metrics after reset, got %d", len(metrics))
	}

	// Verify individual metric types are empty
	if collector.GetCounter("counter1", map[string]string{}) != 0.0 {
		t.Error("Counter should be 0 after reset")
	}

	if collector.GetGauge("gauge1", map[string]string{}) != 0.0 {
		t.Error("Gauge should be 0 after reset")
	}
}

func TestMakeKey(t *testing.T) {
	tests := []struct {
		name     string
		metricName string
		labels   map[string]string
	}{
		{
			name:       "no labels",
			metricName: "test_metric",
			labels:     map[string]string{},
		},
		{
			name:       "single label",
			metricName: "test_metric",
			labels:     map[string]string{"env": "prod"},
		},
		{
			name:       "multiple labels",
			metricName: "test_metric",
			labels:     map[string]string{"env": "prod", "region": "us-west"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			key := makeKey(tt.metricName, tt.labels)

			if key == "" {
				t.Error("makeKey returned empty string")
			}

			// Key should at least contain the metric name
			if !strings.Contains(key, tt.metricName) {
				t.Errorf("Key should contain metric name '%s', got '%s'", tt.metricName, key)
			}

			// If labels exist, key should be different from just the metric name
			if len(tt.labels) > 0 && key == tt.metricName {
				t.Error("Key should include labels")
			}
		})
	}
}

func TestMetricsWithDifferentLabels(t *testing.T) {
	collector := NewBasicCollector()

	labels1 := map[string]string{"env": "prod"}
	labels2 := map[string]string{"env": "dev"}

	collector.AddCounter("requests", 10, labels1)
	collector.AddCounter("requests", 5, labels2)

	value1 := collector.GetCounter("requests", labels1)
	value2 := collector.GetCounter("requests", labels2)

	if value1 != 10.0 {
		t.Errorf("Expected counter with prod label to be 10, got %f", value1)
	}

	if value2 != 5.0 {
		t.Errorf("Expected counter with dev label to be 5, got %f", value2)
	}
}

func TestConcurrentMetricAccess(t *testing.T) {
	collector := NewBasicCollector()
	labels := map[string]string{}

	var wg sync.WaitGroup
	iterations := 100

	// Concurrent counter increments
	wg.Add(iterations)
	for i := 0; i < iterations; i++ {
		go func() {
			defer wg.Done()
			collector.IncrementCounter("concurrent_counter", labels)
		}()
	}
	wg.Wait()

	value := collector.GetCounter("concurrent_counter", labels)
	if value != float64(iterations) {
		t.Errorf("Expected counter value %d after concurrent increments, got %f", iterations, value)
	}

	// Concurrent gauge operations
	wg.Add(iterations)
	for i := 0; i < iterations; i++ {
		go func() {
			defer wg.Done()
			collector.AddGauge("concurrent_gauge", 1.0, labels)
		}()
	}
	wg.Wait()

	gaugeValue := collector.GetGauge("concurrent_gauge", labels)
	if gaugeValue != float64(iterations) {
		t.Errorf("Expected gauge value %d after concurrent additions, got %f", iterations, gaugeValue)
	}

	// Concurrent histogram observations
	wg.Add(iterations)
	for i := 0; i < iterations; i++ {
		go func(val float64) {
			defer wg.Done()
			collector.ObserveHistogram("concurrent_histogram", val, labels)
		}(float64(i))
	}
	wg.Wait()

	histData := collector.GetHistogram("concurrent_histogram", labels)
	if histData.Count != uint64(iterations) {
		t.Errorf("Expected histogram count %d after concurrent observations, got %d", iterations, histData.Count)
	}
}

func TestDefaultBuckets(t *testing.T) {
	buckets := defaultBuckets()

	if len(buckets) == 0 {
		t.Fatal("defaultBuckets should not return empty slice")
	}

	// Check that buckets are in ascending order
	for i := 1; i < len(buckets); i++ {
		if buckets[i] <= buckets[i-1] {
			t.Errorf("Buckets should be in ascending order: %v", buckets)
			break
		}
	}

	// Verify expected Prometheus default buckets
	expectedBuckets := []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10}
	if len(buckets) != len(expectedBuckets) {
		t.Errorf("Expected %d buckets, got %d", len(expectedBuckets), len(buckets))
	}
}

func TestMetricTypes(t *testing.T) {
	types := []MetricType{
		MetricTypeCounter,
		MetricTypeGauge,
		MetricTypeHistogram,
		MetricTypeSummary,
	}

	for _, metricType := range types {
		if metricType == "" {
			t.Error("Metric type should not be empty")
		}
	}
}

// Helper function to compare floats with tolerance
func almostEqual(a, b float64) bool {
	tolerance := 0.0001
	return math.Abs(a-b) < tolerance
}
