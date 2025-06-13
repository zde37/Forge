package metrics

import (
	"math"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/zde37/forge/interfaces"
)

func TestNewBasicCollector(t *testing.T) {
	collector := NewBasicCollector()

	require.NotNil(t, collector, "NewBasicCollector returned nil")
	assert.NotNil(t, collector.counters, "Counters map should not be nil")
	assert.NotNil(t, collector.gauges, "Gauges map should not be nil")
	assert.NotNil(t, collector.histograms, "Histograms map should not be nil")
	assert.NotNil(t, collector.summaries, "Summaries map should not be nil")
}

func TestIncrementCounter(t *testing.T) {
	collector := NewBasicCollector()
	labels := map[string]string{"env": "test"}

	collector.IncrementCounter("test_counter", labels)

	value := collector.GetCounter("test_counter", labels)
	assert.Equal(t, 1.0, value, "Expected counter value 1.0")

	collector.IncrementCounter("test_counter", labels)
	value = collector.GetCounter("test_counter", labels)
	assert.Equal(t, 2.0, value, "Expected counter value 2.0")
}

func TestAddCounter(t *testing.T) {
	collector := NewBasicCollector()
	labels := map[string]string{"service": "api"}

	collector.AddCounter("requests_total", 5.5, labels)

	value := collector.GetCounter("requests_total", labels)
	assert.Equal(t, 5.5, value, "Expected counter value 5.5")

	collector.AddCounter("requests_total", 3.2, labels)
	value = collector.GetCounter("requests_total", labels)
	assert.True(t, almostEqual(value, 8.7), "Expected counter value 8.7, got %f", value)
}

func TestGetCounterNonExistent(t *testing.T) {
	collector := NewBasicCollector()
	labels := map[string]string{"env": "test"}

	value := collector.GetCounter("non_existent", labels)
	assert.Equal(t, 0.0, value, "Expected non-existent counter to return 0.0")
}

func TestSetGauge(t *testing.T) {
	collector := NewBasicCollector()
	labels := map[string]string{"host": "server1"}

	collector.SetGauge("memory_usage", 1024.5, labels)

	value := collector.GetGauge("memory_usage", labels)
	assert.Equal(t, 1024.5, value, "Expected gauge value 1024.5")

	collector.SetGauge("memory_usage", 2048.0, labels)
	value = collector.GetGauge("memory_usage", labels)
	assert.Equal(t, 2048.0, value, "Expected gauge value 2048.0")
}

func TestIncrementGauge(t *testing.T) {
	collector := NewBasicCollector()
	labels := map[string]string{}

	collector.IncrementGauge("active_connections", labels)

	value := collector.GetGauge("active_connections", labels)
	assert.Equal(t, 1.0, value, "Expected gauge value 1.0")
}

func TestDecrementGauge(t *testing.T) {
	collector := NewBasicCollector()
	labels := map[string]string{}

	collector.SetGauge("queue_size", 10.0, labels)
	collector.DecrementGauge("queue_size", labels)

	value := collector.GetGauge("queue_size", labels)
	assert.Equal(t, 9.0, value, "Expected gauge value 9.0")
}

func TestAddGauge(t *testing.T) {
	collector := NewBasicCollector()
	labels := map[string]string{}

	collector.AddGauge("temperature", 20.5, labels)
	collector.AddGauge("temperature", 5.3, labels)

	value := collector.GetGauge("temperature", labels)
	assert.InDelta(t, 25.8, value, 0.0001, "Expected gauge value 25.8")
}

func TestObserveHistogram(t *testing.T) {
	collector := NewBasicCollector()
	labels := map[string]string{}

	collector.ObserveHistogram("request_duration", 0.5, labels)
	collector.ObserveHistogram("request_duration", 1.0, labels)
	collector.ObserveHistogram("request_duration", 2.0, labels)

	data := collector.GetHistogram("request_duration", labels)

	assert.Equal(t, uint64(3), data.Count, "Expected histogram count 3")
	assert.InDelta(t, 3.5, data.Sum, 0.0001, "Expected histogram sum 3.5")
	assert.Equal(t, 0.5, data.Min, "Expected histogram min 0.5")
	assert.Equal(t, 2.0, data.Max, "Expected histogram max 2.0")

	expectedMean := 3.5 / 3.0
	assert.InDelta(t, expectedMean, data.Mean, 0.0001, "Expected histogram mean")
}

func TestGetHistogramNonExistent(t *testing.T) {
	collector := NewBasicCollector()
	labels := map[string]string{}

	data := collector.GetHistogram("non_existent", labels)

	assert.Equal(t, uint64(0), data.Count, "Expected empty histogram count 0")
}

func TestHistogramBuckets(t *testing.T) {
	collector := NewBasicCollector()
	labels := map[string]string{}

	// Observe values that should fall into specific buckets
	collector.ObserveHistogram("latency", 0.001, labels) // <= 0.005
	collector.ObserveHistogram("latency", 0.02, labels)  // <= 0.025
	collector.ObserveHistogram("latency", 0.08, labels)  // <= 0.1
	collector.ObserveHistogram("latency", 0.6, labels)   // <= 1
	collector.ObserveHistogram("latency", 3.0, labels)   // <= 5

	data := collector.GetHistogram("latency", labels)

	require.NotNil(t, data.Buckets, "Histogram buckets should not be nil")

	// Check that buckets are cumulative
	assert.Equal(t, uint64(1), data.Buckets[0.005], "Expected bucket 0.005 to have count 1")
	assert.Equal(t, uint64(2), data.Buckets[0.025], "Expected bucket 0.025 to have count 2")
	assert.Equal(t, uint64(3), data.Buckets[0.1], "Expected bucket 0.1 to have count 3")
	assert.Equal(t, uint64(4), data.Buckets[1], "Expected bucket 1 to have count 4")
	assert.Equal(t, uint64(5), data.Buckets[5], "Expected bucket 5 to have count 5")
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

	assert.InDelta(t, 3.0, data.Mean, 0.0001, "Expected mean 3.0")
	assert.InDelta(t, expectedStddev, data.Stddev, 0.0001, "Expected stddev")
}

func TestObserveSummary(t *testing.T) {
	collector := NewBasicCollector()
	labels := map[string]string{}

	collector.ObserveSummary("response_time", 0.5, labels)
	collector.ObserveSummary("response_time", 1.0, labels)
	collector.ObserveSummary("response_time", 1.5, labels)
	collector.ObserveSummary("response_time", 2.0, labels)

	data := collector.GetSummary("response_time", labels)

	assert.Equal(t, uint64(4), data.Count, "Expected summary count 4")
	assert.InDelta(t, 5.0, data.Sum, 0.0001, "Expected summary sum 5.0")
	assert.Equal(t, 0.5, data.Min, "Expected summary min 0.5")
	assert.Equal(t, 2.0, data.Max, "Expected summary max 2.0")
	assert.InDelta(t, 1.25, data.Mean, 0.0001, "Expected summary mean 1.25")
}

func TestGetSummaryNonExistent(t *testing.T) {
	collector := NewBasicCollector()
	labels := map[string]string{}

	data := collector.GetSummary("non_existent", labels)

	assert.Equal(t, uint64(0), data.Count, "Expected empty summary count 0")
}

func TestSummaryQuantiles(t *testing.T) {
	collector := NewBasicCollector()
	labels := map[string]string{}

	// Add values from 1 to 100
	for i := 1; i <= 100; i++ {
		collector.ObserveSummary("test_quantiles", float64(i), labels)
	}

	data := collector.GetSummary("test_quantiles", labels)

	require.NotNil(t, data.Quantiles, "Summary quantiles should not be nil")

	// Check median (0.5 quantile)
	median := data.Quantiles[0.5]
	assert.InDelta(t, 50.5, median, 0.0001, "Expected median around 50.5")

	// Check 90th percentile
	p90 := data.Quantiles[0.9]
	assert.GreaterOrEqual(t, p90, 85.0, "Expected p90 >= 85")
	assert.LessOrEqual(t, p90, 95.0, "Expected p90 <= 95")

	// Check 95th percentile
	p95 := data.Quantiles[0.95]
	assert.GreaterOrEqual(t, p95, 90.0, "Expected p95 >= 90")
	assert.LessOrEqual(t, p95, 100.0, "Expected p95 <= 100")

	// Check 99th percentile
	p99 := data.Quantiles[0.99]
	assert.GreaterOrEqual(t, p99, 95.0, "Expected p99 >= 95")
	assert.LessOrEqual(t, p99, 100.0, "Expected p99 <= 100")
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
			assert.InDelta(t, tt.expected, result, 0.0001, "Expected quantile")
		})
	}
}

func TestRecordDuration(t *testing.T) {
	collector := NewBasicCollector()
	labels := map[string]string{}

	duration := 500 * time.Millisecond
	collector.RecordDuration("operation_duration", duration, labels)

	data := collector.GetHistogram("operation_duration", labels)

	assert.Equal(t, uint64(1), data.Count, "Expected histogram count 1")

	expectedSeconds := 0.5
	assert.InDelta(t, expectedSeconds, data.Sum, 0.0001, "Expected histogram sum")
}

func TestStartTimer(t *testing.T) {
	collector := NewBasicCollector()
	labels := map[string]string{}

	stop := collector.StartTimer("task_duration", labels)

	// Simulate some work
	time.Sleep(50 * time.Millisecond)

	stop()

	data := collector.GetHistogram("task_duration", labels)

	assert.Equal(t, uint64(1), data.Count, "Expected histogram count 1")

	// Should be at least 50ms (0.05 seconds)
	assert.GreaterOrEqual(t, data.Sum, 0.05, "Expected duration at least 0.05 seconds")
}

func TestGetAllMetrics(t *testing.T) {
	collector := NewBasicCollector()

	collector.AddCounter("counter1", 10, map[string]string{"type": "test"})
	collector.SetGauge("gauge1", 50.5, map[string]string{"env": "prod"})
	collector.ObserveHistogram("histogram1", 1.0, map[string]string{})
	collector.ObserveSummary("summary1", 2.0, map[string]string{})

	metrics := collector.GetAllMetrics()

	assert.Equal(t, 4, len(metrics), "Expected 4 metrics")

	// Verify counter
	counterFound := false
	for _, metric := range metrics {
		if strings.Contains(metric.Name, "counter1") {
			assert.Equal(t, interfaces.MetricTypeCounter, metric.Type, "Expected counter type")
			counterFound = true
			break
		}
	}
	assert.True(t, counterFound, "Counter metric not found in all metrics")

	// Verify gauge
	gaugeFound := false
	for _, metric := range metrics {
		if strings.Contains(metric.Name, "gauge1") {
			assert.Equal(t, interfaces.MetricTypeGauge, metric.Type, "Expected gauge type")
			gaugeFound = true
			break
		}
	}
	assert.True(t, gaugeFound, "Gauge metric not found in all metrics")

	// Verify histogram
	histogramFound := false
	for _, metric := range metrics {
		if strings.Contains(metric.Name, "histogram1") {
			assert.Equal(t, interfaces.MetricTypeHistogram, metric.Type, "Expected histogram type")
			histogramFound = true
			break
		}
	}
	assert.True(t, histogramFound, "Histogram metric not found in all metrics")

	// Verify summary
	summaryFound := false
	for _, metric := range metrics {
		if strings.Contains(metric.Name, "summary1") {
			assert.Equal(t, interfaces.MetricTypeSummary, metric.Type, "Expected summary type")
			summaryFound = true
			break
		}
	}
	assert.True(t, summaryFound, "Summary metric not found in all metrics")
}

func TestReset(t *testing.T) {
	collector := NewBasicCollector()

	collector.AddCounter("counter1", 10, map[string]string{})
	collector.SetGauge("gauge1", 50.5, map[string]string{})
	collector.ObserveHistogram("histogram1", 1.0, map[string]string{})
	collector.ObserveSummary("summary1", 2.0, map[string]string{})

	metrics := collector.GetAllMetrics()
	assert.Equal(t, 4, len(metrics), "Expected 4 metrics before reset")

	collector.Reset()

	metrics = collector.GetAllMetrics()
	assert.Equal(t, 0, len(metrics), "Expected 0 metrics after reset")

	// Verify individual metric types are empty
	assert.Equal(t, 0.0, collector.GetCounter("counter1", map[string]string{}), "Counter should be 0 after reset")
	assert.Equal(t, 0.0, collector.GetGauge("gauge1", map[string]string{}), "Gauge should be 0 after reset")
}

func TestMakeKey(t *testing.T) {
	tests := []struct {
		name       string
		metricName string
		labels     map[string]string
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

			assert.NotEmpty(t, key, "makeKey returned empty string")

			// Key should at least contain the metric name
			assert.Contains(t, key, tt.metricName, "Key should contain metric name")

			// If labels exist, key should be different from just the metric name
			if len(tt.labels) > 0 {
				assert.NotEqual(t, tt.metricName, key, "Key should include labels")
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

	assert.Equal(t, 10.0, value1, "Expected counter with prod label to be 10")
	assert.Equal(t, 5.0, value2, "Expected counter with dev label to be 5")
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
	assert.Equal(t, float64(iterations), value, "Expected counter value after concurrent increments")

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
	assert.Equal(t, float64(iterations), gaugeValue, "Expected gauge value after concurrent additions")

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
	assert.Equal(t, uint64(iterations), histData.Count, "Expected histogram count after concurrent observations")
}

func TestDefaultBuckets(t *testing.T) {
	buckets := defaultBuckets()

	require.NotEmpty(t, buckets, "defaultBuckets should not return empty slice")

	// Check that buckets are in ascending order
	for i := 1; i < len(buckets); i++ {
		assert.Greater(t, buckets[i], buckets[i-1], "Buckets should be in ascending order")
	}

	// Verify expected Prometheus default buckets
	expectedBuckets := []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10}
	assert.Equal(t, len(expectedBuckets), len(buckets), "Expected bucket count")
}

func TestMetricTypes(t *testing.T) {
	types := []interfaces.MetricType{
		interfaces.MetricTypeCounter,
		interfaces.MetricTypeGauge,
		interfaces.MetricTypeHistogram,
		interfaces.MetricTypeSummary,
	}

	for _, metricType := range types {
		assert.NotEmpty(t, string(metricType), "Metric type should not be empty")
	}
}

// Helper function to compare floats with tolerance
func almostEqual(a, b float64) bool {
	tolerance := 0.0001
	return math.Abs(a-b) < tolerance
}
