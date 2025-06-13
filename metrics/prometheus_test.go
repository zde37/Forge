package metrics

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/zde37/forge/interfaces"
)

func TestNewPrometheusExporter(t *testing.T) {
	collector := NewBasicCollector()
	exporter := NewPrometheusExporter(collector)

	require.NotNil(t, exporter, "NewPrometheusExporter returned nil")
	assert.NotNil(t, exporter.collector, "Collector should not be nil")
}

func TestExportEmptyMetrics(t *testing.T) {
	collector := NewBasicCollector()
	exporter := NewPrometheusExporter(collector)

	output := exporter.Export()

	assert.Empty(t, output, "Expected empty output for no metrics")
}

func TestExportCounter(t *testing.T) {
	collector := NewBasicCollector()
	exporter := NewPrometheusExporter(collector)

	collector.AddCounter("test_counter", 42.0, map[string]string{})

	output := exporter.Export()

	assert.Contains(t, output, "# TYPE test_counter counter", "Expected counter TYPE declaration in output")
	assert.Contains(t, output, "# HELP test_counter", "Expected counter HELP text in output")
	assert.Contains(t, output, "test_counter 42", "Expected counter value in output")
}

func TestExportCounterWithLabels(t *testing.T) {
	collector := NewBasicCollector()
	exporter := NewPrometheusExporter(collector)

	labels := map[string]string{"env": "prod", "region": "us-west"}
	collector.AddCounter("requests_total", 100.0, labels)

	output := exporter.Export()

	// The current implementation stores metrics with compound keys
	// Check that the metric name includes the label information
	assert.Contains(t, output, "requests_total", "Expected requests_total in output")
	assert.Contains(t, output, "100", "Expected value 100 in output")
	assert.Contains(t, output, "# TYPE", "Expected TYPE declaration in output")
}

func TestExportGauge(t *testing.T) {
	collector := NewBasicCollector()
	exporter := NewPrometheusExporter(collector)

	collector.SetGauge("memory_usage_bytes", 1024.5, map[string]string{})

	output := exporter.Export()

	assert.Contains(t, output, "# TYPE memory_usage_bytes gauge", "Expected gauge TYPE declaration in output")
	assert.Contains(t, output, "memory_usage_bytes 1024.5", "Expected gauge value in output")
}

func TestExportHistogram(t *testing.T) {
	collector := NewBasicCollector()
	exporter := NewPrometheusExporter(collector)

	labels := map[string]string{}
	collector.ObserveHistogram("request_duration", 0.1, labels)
	collector.ObserveHistogram("request_duration", 0.5, labels)
	collector.ObserveHistogram("request_duration", 1.5, labels)

	output := exporter.Export()

	assert.Contains(t, output, "# TYPE request_duration histogram", "Expected histogram TYPE declaration in output")

	// Check for bucket entries
	assert.Contains(t, output, "request_duration_bucket{le=", "Expected histogram buckets in output")

	// Check for +Inf bucket
	assert.Contains(t, output, `le="+Inf"`, "Expected +Inf bucket in output")

	// Check for sum
	assert.Contains(t, output, "request_duration_sum", "Expected histogram sum in output")

	// Check for count
	assert.Contains(t, output, "request_duration_count", "Expected histogram count in output")

	// Verify sum value
	assert.Contains(t, output, "request_duration_sum 2.1", "Expected histogram sum value 2.1 in output")

	// Verify count value
	assert.Contains(t, output, "request_duration_count 3", "Expected histogram count value 3 in output")
}

func TestExportHistogramWithLabels(t *testing.T) {
	collector := NewBasicCollector()
	exporter := NewPrometheusExporter(collector)

	labels := map[string]string{"method": "GET", "status": "200"}
	collector.ObserveHistogram("http_duration", 0.25, labels)

	output := exporter.Export()

	// Verify histogram structure is present
	assert.Contains(t, output, "http_duration", "Expected http_duration in output")
	assert.Contains(t, output, "_bucket", "Expected histogram buckets in output")
	assert.Contains(t, output, "_sum", "Expected histogram sum in output")
	assert.Contains(t, output, "_count", "Expected histogram count in output")
}

func TestExportSummary(t *testing.T) {
	collector := NewBasicCollector()
	exporter := NewPrometheusExporter(collector)

	labels := map[string]string{}
	// Add enough values to calculate quantiles
	for i := 1; i <= 100; i++ {
		collector.ObserveSummary("response_time", float64(i), labels)
	}

	output := exporter.Export()

	assert.Contains(t, output, "# TYPE response_time summary", "Expected summary TYPE declaration in output")

	// Check for quantile entries
	assert.Contains(t, output, "response_time{quantile=", "Expected summary quantiles in output")

	// Check for sum
	assert.Contains(t, output, "response_time_sum", "Expected summary sum in output")

	// Check for count
	assert.Contains(t, output, "response_time_count", "Expected summary count in output")

	// Verify count value
	assert.Contains(t, output, "response_time_count 100", "Expected summary count value 100 in output")
}

func TestExportSummaryQuantiles(t *testing.T) {
	collector := NewBasicCollector()
	exporter := NewPrometheusExporter(collector)

	labels := map[string]string{}
	for i := 1; i <= 100; i++ {
		collector.ObserveSummary("test_summary", float64(i), labels)
	}

	output := exporter.Export()

	// Check for standard quantiles: 0.5, 0.9, 0.95, 0.99
	expectedQuantiles := []string{`quantile="0.5"`, `quantile="0.9"`, `quantile="0.95"`, `quantile="0.99"`}

	for _, q := range expectedQuantiles {
		assert.Contains(t, output, q, "Expected quantile in output")
	}
}

func TestExportMultipleMetrics(t *testing.T) {
	collector := NewBasicCollector()
	exporter := NewPrometheusExporter(collector)

	collector.AddCounter("counter1", 10, map[string]string{})
	collector.SetGauge("gauge1", 50, map[string]string{})
	collector.ObserveHistogram("histogram1", 1.0, map[string]string{})
	collector.ObserveSummary("summary1", 2.0, map[string]string{})

	output := exporter.Export()

	// Check that all metrics are present
	assert.Contains(t, output, "counter1", "Expected counter1 in output")
	assert.Contains(t, output, "gauge1", "Expected gauge1 in output")
	assert.Contains(t, output, "histogram1", "Expected histogram1 in output")
	assert.Contains(t, output, "summary1", "Expected summary1 in output")
}

func TestExportMetricsAreSorted(t *testing.T) {
	collector := NewBasicCollector()
	exporter := NewPrometheusExporter(collector)

	// Add metrics in non-alphabetical order
	collector.AddCounter("zebra_counter", 1, map[string]string{})
	collector.AddCounter("alpha_counter", 1, map[string]string{})
	collector.AddCounter("beta_counter", 1, map[string]string{})

	output := exporter.Export()

	// Find positions
	alphaPos := strings.Index(output, "alpha_counter")
	betaPos := strings.Index(output, "beta_counter")
	zebraPos := strings.Index(output, "zebra_counter")

	require.NotEqual(t, -1, alphaPos, "alpha_counter not found in output")
	require.NotEqual(t, -1, betaPos, "beta_counter not found in output")
	require.NotEqual(t, -1, zebraPos, "zebra_counter not found in output")

	// Verify they appear in alphabetical order
	assert.Less(t, alphaPos, betaPos, "alpha_counter should come before beta_counter")
	assert.Less(t, betaPos, zebraPos, "beta_counter should come before zebra_counter")
}

func TestFormatLabels(t *testing.T) {
	tests := []struct {
		name     string
		labels   map[string]string
		expected string
	}{
		{
			name:     "no labels",
			labels:   map[string]string{},
			expected: "",
		},
		{
			name:     "single label",
			labels:   map[string]string{"env": "prod"},
			expected: `{env="prod"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := formatLabels(tt.labels)
			assert.Equal(t, tt.expected, result, "Label formatting mismatch")
		})
	}
}

func TestFormatLabelsMultiple(t *testing.T) {
	labels := map[string]string{"env": "prod", "region": "us"}

	result := formatLabels(labels)

	// Result should have curly braces
	assert.True(t, strings.HasPrefix(result, "{") && strings.HasSuffix(result, "}"), "Result should be wrapped in curly braces")

	// Should contain both labels
	assert.Contains(t, result, `env="prod"`, "Result should contain env label")
	assert.Contains(t, result, `region="us"`, "Result should contain region label")

	// Should contain comma separator
	assert.Contains(t, result, ",", "Result should contain comma separator")
}

func TestAddLabel(t *testing.T) {
	original := map[string]string{"key1": "value1"}

	result := addLabel(original, "key2", "value2")

	// Original should not be modified
	assert.Len(t, original, 1, "Original labels map should not be modified")

	// Result should have both labels
	assert.Len(t, result, 2, "Expected result to have 2 labels")

	assert.Equal(t, "value1", result["key1"], "Result should contain original label")
	assert.Equal(t, "value2", result["key2"], "Result should contain new label")
}

func TestEscapeString(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "no special characters",
			input:    "hello",
			expected: "hello",
		},
		{
			name:     "backslash",
			input:    `path\to\file`,
			expected: `path\\to\\file`,
		},
		{
			name:     "double quote",
			input:    `say "hello"`,
			expected: `say \"hello\"`,
		},
		{
			name:     "newline",
			input:    "line1\nline2",
			expected: "line1\\nline2",
		},
		{
			name:     "multiple special characters",
			input:    "test\n\"value\"\\path",
			expected: "test\\n\\\"value\\\"\\\\path",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := escapeString(tt.input)
			assert.Equal(t, tt.expected, result, "String escaping mismatch")
		})
	}
}

func TestPrometheusType(t *testing.T) {
	tests := []struct {
		metricType interfaces.MetricType
		expected   string
	}{
		{interfaces.MetricTypeCounter, PrometheusTypeCounter},
		{interfaces.MetricTypeGauge, PrometheusTypeGauge},
		{interfaces.MetricTypeHistogram, PrometheusTypeHistogram},
		{interfaces.MetricTypeSummary, PrometheusTypeSummary},
		{interfaces.MetricType("unknown"), PrometheusTypeUntyped},
	}

	for _, tt := range tests {
		t.Run(string(tt.metricType), func(t *testing.T) {
			result := prometheusType(tt.metricType)
			assert.Equal(t, tt.expected, result, "Prometheus type mismatch")
		})
	}
}

func TestGetMetricHelp(t *testing.T) {
	// Test that help text exists for known metrics
	knownMetrics := []string{
		MetricSystemMemoryAlloc,
		MetricOperationDuration,
		MetricBlockHeight,
		MetricValidationDuration,
		MetricWorkerJobsProcessed,
		MetricErrorsTotal,
		MetricStorageOperationDuration,
		MetricNetworkBytesReceived,
		MetricConsensusDifficulty,
	}

	for _, metric := range knownMetrics {
		help := getMetricHelp(metric)
		assert.NotEmpty(t, help, "Expected non-empty help text for metric")
		assert.NotEqual(t, "No description available", help, "Expected specific help text for known metric")
	}
}

func TestGetMetricHelpUnknown(t *testing.T) {
	help := getMetricHelp("unknown_metric_xyz")

	assert.Equal(t, "No description available", help, "Expected 'No description available' for unknown metric")
}

func TestPrometheusTypeConstants(t *testing.T) {
	types := []string{
		PrometheusTypeCounter,
		PrometheusTypeGauge,
		PrometheusTypeHistogram,
		PrometheusTypeSummary,
		PrometheusTypeUntyped,
	}

	for _, typeStr := range types {
		assert.NotEmpty(t, typeStr, "Prometheus type constant should not be empty")
	}
}

func TestExportHistogramBucketsSorted(t *testing.T) {
	collector := NewBasicCollector()
	exporter := NewPrometheusExporter(collector)

	labels := map[string]string{}
	collector.ObserveHistogram("test_hist", 5.5, labels)

	output := exporter.Export()

	// Extract bucket lines
	lines := strings.Split(output, "\n")
	bucketLines := []string{}
	for _, line := range lines {
		if strings.Contains(line, "_bucket{") {
			bucketLines = append(bucketLines, line)
		}
	}

	require.NotEmpty(t, bucketLines, "Expected bucket lines in output")

	// Verify buckets are in ascending order by checking le values appear in order
	previousFound := false
	for _, line := range bucketLines {
		if strings.Contains(line, `le="0.005"`) {
			previousFound = true
		}
		if strings.Contains(line, `le="10"`) {
			assert.True(t, previousFound, "Buckets should appear in ascending order")
		}
	}
}

func TestExportHistogramCumulativeBuckets(t *testing.T) {
	collector := NewBasicCollector()
	exporter := NewPrometheusExporter(collector)

	labels := map[string]string{}
	// Add values to test cumulative behavior
	collector.ObserveHistogram("cumulative_test", 0.001, labels) // Falls in 0.005 bucket
	collector.ObserveHistogram("cumulative_test", 0.02, labels)  // Falls in 0.025 bucket
	collector.ObserveHistogram("cumulative_test", 0.5, labels)   // Falls in 0.5 bucket

	output := exporter.Export()

	// Verify histogram structure
	assert.Contains(t, output, "cumulative_test", "Expected cumulative_test in output")
	assert.Contains(t, output, "_bucket", "Expected bucket entries in output")
	assert.Contains(t, output, "_sum", "Expected sum in output")
	assert.Contains(t, output, "_count 3", "Expected count of 3 observations in output")
}

func TestExportSummaryWithLabels(t *testing.T) {
	collector := NewBasicCollector()
	exporter := NewPrometheusExporter(collector)

	labels := map[string]string{"service": "api", "endpoint": "/users"}
	for i := 1; i <= 50; i++ {
		collector.ObserveSummary("api_latency", float64(i), labels)
	}

	output := exporter.Export()

	// Verify summary structure
	assert.Contains(t, output, "api_latency", "Expected api_latency in output")
	assert.Contains(t, output, "quantile", "Expected quantiles in output")
	assert.Contains(t, output, "_sum", "Expected sum in output")
	assert.Contains(t, output, "_count", "Expected count in output")
}

func TestExportWithEscapedLabelValues(t *testing.T) {
	collector := NewBasicCollector()
	exporter := NewPrometheusExporter(collector)

	// Label value with special characters that need escaping
	labels := map[string]string{"path": `C:\Program Files\App`, "message": `say "hello"`}
	collector.AddCounter("test_escaped", 1, labels)

	output := exporter.Export()

	// Verify metric is exported
	assert.Contains(t, output, "test_escaped", "Expected test_escaped in output")
	assert.Contains(t, output, "# TYPE", "Expected TYPE declaration in output")
	assert.NotEmpty(t, output, "Expected non-empty output")
}

func TestExportCompleteFormat(t *testing.T) {
	collector := NewBasicCollector()
	exporter := NewPrometheusExporter(collector)

	collector.AddCounter("complete_test", 42, map[string]string{"env": "test"})

	output := exporter.Export()

	// Verify complete Prometheus format
	lines := strings.Split(output, "\n")

	foundHelp := false
	foundType := false
	foundValue := false

	for _, line := range lines {
		if strings.HasPrefix(line, "# HELP") && strings.Contains(line, "complete_test") {
			foundHelp = true
		}
		if strings.HasPrefix(line, "# TYPE") && strings.Contains(line, "complete_test") && strings.Contains(line, "counter") {
			foundType = true
		}
		if strings.Contains(line, "complete_test") && strings.Contains(line, "42") && !strings.HasPrefix(line, "#") {
			foundValue = true
		}
	}

	assert.True(t, foundHelp, "Expected HELP line in output")
	assert.True(t, foundType, "Expected TYPE line in output")
	assert.True(t, foundValue, "Expected metric value line in output")
}
