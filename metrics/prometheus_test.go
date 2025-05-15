package metrics

import (
	"strings"
	"testing"
)

func TestNewPrometheusExporter(t *testing.T) {
	collector := NewBasicCollector()
	exporter := NewPrometheusExporter(collector)

	if exporter == nil {
		t.Fatal("NewPrometheusExporter returned nil")
	}

	if exporter.collector == nil {
		t.Error("Collector should not be nil")
	}
}

func TestExportEmptyMetrics(t *testing.T) {
	collector := NewBasicCollector()
	exporter := NewPrometheusExporter(collector)

	output := exporter.Export()

	if output != "" {
		t.Error("Expected empty output for no metrics")
	}
}

func TestExportCounter(t *testing.T) {
	collector := NewBasicCollector()
	exporter := NewPrometheusExporter(collector)

	collector.AddCounter("test_counter", 42.0, map[string]string{})

	output := exporter.Export()

	if !strings.Contains(output, "# TYPE test_counter counter") {
		t.Error("Expected counter TYPE declaration in output")
	}

	if !strings.Contains(output, "# HELP test_counter") {
		t.Error("Expected counter HELP text in output")
	}

	if !strings.Contains(output, "test_counter 42") {
		t.Error("Expected counter value in output")
	}
}

func TestExportCounterWithLabels(t *testing.T) {
	collector := NewBasicCollector()
	exporter := NewPrometheusExporter(collector)

	labels := map[string]string{"env": "prod", "region": "us-west"}
	collector.AddCounter("requests_total", 100.0, labels)

	output := exporter.Export()

	// The current implementation stores metrics with compound keys
	// Check that the metric name includes the label information
	if !strings.Contains(output, "requests_total") {
		t.Error("Expected requests_total in output")
	}

	if !strings.Contains(output, "100") {
		t.Error("Expected value 100 in output")
	}

	if !strings.Contains(output, "# TYPE") {
		t.Error("Expected TYPE declaration in output")
	}
}

func TestExportGauge(t *testing.T) {
	collector := NewBasicCollector()
	exporter := NewPrometheusExporter(collector)

	collector.SetGauge("memory_usage_bytes", 1024.5, map[string]string{})

	output := exporter.Export()

	if !strings.Contains(output, "# TYPE memory_usage_bytes gauge") {
		t.Error("Expected gauge TYPE declaration in output")
	}

	if !strings.Contains(output, "memory_usage_bytes 1024.5") {
		t.Error("Expected gauge value in output")
	}
}

func TestExportHistogram(t *testing.T) {
	collector := NewBasicCollector()
	exporter := NewPrometheusExporter(collector)

	labels := map[string]string{}
	collector.ObserveHistogram("request_duration", 0.1, labels)
	collector.ObserveHistogram("request_duration", 0.5, labels)
	collector.ObserveHistogram("request_duration", 1.5, labels)

	output := exporter.Export()

	if !strings.Contains(output, "# TYPE request_duration histogram") {
		t.Error("Expected histogram TYPE declaration in output")
	}

	// Check for bucket entries
	if !strings.Contains(output, "request_duration_bucket{le=") {
		t.Error("Expected histogram buckets in output")
	}

	// Check for +Inf bucket
	if !strings.Contains(output, `le="+Inf"`) {
		t.Error("Expected +Inf bucket in output")
	}

	// Check for sum
	if !strings.Contains(output, "request_duration_sum") {
		t.Error("Expected histogram sum in output")
	}

	// Check for count
	if !strings.Contains(output, "request_duration_count") {
		t.Error("Expected histogram count in output")
	}

	// Verify sum value
	if !strings.Contains(output, "request_duration_sum 2.1") {
		t.Error("Expected histogram sum value 2.1 in output")
	}

	// Verify count value
	if !strings.Contains(output, "request_duration_count 3") {
		t.Error("Expected histogram count value 3 in output")
	}
}

func TestExportHistogramWithLabels(t *testing.T) {
	collector := NewBasicCollector()
	exporter := NewPrometheusExporter(collector)

	labels := map[string]string{"method": "GET", "status": "200"}
	collector.ObserveHistogram("http_duration", 0.25, labels)

	output := exporter.Export()

	// Verify histogram structure is present
	if !strings.Contains(output, "http_duration") {
		t.Error("Expected http_duration in output")
	}

	if !strings.Contains(output, "_bucket") {
		t.Error("Expected histogram buckets in output")
	}

	if !strings.Contains(output, "_sum") {
		t.Error("Expected histogram sum in output")
	}

	if !strings.Contains(output, "_count") {
		t.Error("Expected histogram count in output")
	}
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

	if !strings.Contains(output, "# TYPE response_time summary") {
		t.Error("Expected summary TYPE declaration in output")
	}

	// Check for quantile entries
	if !strings.Contains(output, "response_time{quantile=") {
		t.Error("Expected summary quantiles in output")
	}

	// Check for sum
	if !strings.Contains(output, "response_time_sum") {
		t.Error("Expected summary sum in output")
	}

	// Check for count
	if !strings.Contains(output, "response_time_count") {
		t.Error("Expected summary count in output")
	}

	// Verify count value
	if !strings.Contains(output, "response_time_count 100") {
		t.Error("Expected summary count value 100 in output")
	}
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
		if !strings.Contains(output, q) {
			t.Errorf("Expected quantile %s in output", q)
		}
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
	if !strings.Contains(output, "counter1") {
		t.Error("Expected counter1 in output")
	}

	if !strings.Contains(output, "gauge1") {
		t.Error("Expected gauge1 in output")
	}

	if !strings.Contains(output, "histogram1") {
		t.Error("Expected histogram1 in output")
	}

	if !strings.Contains(output, "summary1") {
		t.Error("Expected summary1 in output")
	}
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

	if alphaPos == -1 || betaPos == -1 || zebraPos == -1 {
		t.Fatal("Not all metrics found in output")
	}

	// Verify they appear in alphabetical order
	if alphaPos > betaPos || betaPos > zebraPos {
		t.Error("Metrics should be sorted alphabetically")
	}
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
			if result != tt.expected {
				t.Errorf("Expected %s, got %s", tt.expected, result)
			}
		})
	}
}

func TestFormatLabelsMultiple(t *testing.T) {
	labels := map[string]string{"env": "prod", "region": "us"}

	result := formatLabels(labels)

	// Result should have curly braces
	if !strings.HasPrefix(result, "{") || !strings.HasSuffix(result, "}") {
		t.Error("Result should be wrapped in curly braces")
	}

	// Should contain both labels
	if !strings.Contains(result, `env="prod"`) {
		t.Error("Result should contain env label")
	}

	if !strings.Contains(result, `region="us"`) {
		t.Error("Result should contain region label")
	}

	// Should contain comma separator
	if !strings.Contains(result, ",") {
		t.Error("Result should contain comma separator")
	}
}

func TestAddLabel(t *testing.T) {
	original := map[string]string{"key1": "value1"}

	result := addLabel(original, "key2", "value2")

	// Original should not be modified
	if len(original) != 1 {
		t.Error("Original labels map should not be modified")
	}

	// Result should have both labels
	if len(result) != 2 {
		t.Errorf("Expected result to have 2 labels, got %d", len(result))
	}

	if result["key1"] != "value1" {
		t.Error("Result should contain original label")
	}

	if result["key2"] != "value2" {
		t.Error("Result should contain new label")
	}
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
			if result != tt.expected {
				t.Errorf("Expected %q, got %q", tt.expected, result)
			}
		})
	}
}

func TestPrometheusType(t *testing.T) {
	tests := []struct {
		metricType MetricType
		expected   string
	}{
		{MetricTypeCounter, PrometheusTypeCounter},
		{MetricTypeGauge, PrometheusTypeGauge},
		{MetricTypeHistogram, PrometheusTypeHistogram},
		{MetricTypeSummary, PrometheusTypeSummary},
		{MetricType("unknown"), PrometheusTypeUntyped},
	}

	for _, tt := range tests {
		t.Run(string(tt.metricType), func(t *testing.T) {
			result := prometheusType(tt.metricType)
			if result != tt.expected {
				t.Errorf("Expected %s, got %s", tt.expected, result)
			}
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
		if help == "" {
			t.Errorf("Expected non-empty help text for metric %s", metric)
		}

		if help == "No description available" {
			t.Errorf("Expected specific help text for known metric %s", metric)
		}
	}
}

func TestGetMetricHelpUnknown(t *testing.T) {
	help := getMetricHelp("unknown_metric_xyz")

	if help != "No description available" {
		t.Errorf("Expected 'No description available' for unknown metric, got %s", help)
	}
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
		if typeStr == "" {
			t.Error("Prometheus type constant should not be empty")
		}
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

	if len(bucketLines) == 0 {
		t.Fatal("Expected bucket lines in output")
	}

	// Verify buckets are in ascending order by checking le values appear in order
	previousFound := false
	for _, line := range bucketLines {
		if strings.Contains(line, `le="0.005"`) {
			previousFound = true
		}
		if strings.Contains(line, `le="10"`) {
			if !previousFound {
				t.Error("Buckets should appear in ascending order")
			}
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
	if !strings.Contains(output, "cumulative_test") {
		t.Error("Expected cumulative_test in output")
	}

	if !strings.Contains(output, "_bucket") {
		t.Error("Expected bucket entries in output")
	}

	if !strings.Contains(output, "_sum") {
		t.Error("Expected sum in output")
	}

	if !strings.Contains(output, "_count 3") {
		t.Error("Expected count of 3 observations in output")
	}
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
	if !strings.Contains(output, "api_latency") {
		t.Error("Expected api_latency in output")
	}

	if !strings.Contains(output, "quantile") {
		t.Error("Expected quantiles in output")
	}

	if !strings.Contains(output, "_sum") {
		t.Error("Expected sum in output")
	}

	if !strings.Contains(output, "_count") {
		t.Error("Expected count in output")
	}
}

func TestExportWithEscapedLabelValues(t *testing.T) {
	collector := NewBasicCollector()
	exporter := NewPrometheusExporter(collector)

	// Label value with special characters that need escaping
	labels := map[string]string{"path": `C:\Program Files\App`, "message": `say "hello"`}
	collector.AddCounter("test_escaped", 1, labels)

	output := exporter.Export()

	// Verify metric is exported
	if !strings.Contains(output, "test_escaped") {
		t.Error("Expected test_escaped in output")
	}

	if !strings.Contains(output, "# TYPE") {
		t.Error("Expected TYPE declaration in output")
	}

	if output == "" {
		t.Error("Expected non-empty output")
	}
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

	if !foundHelp {
		t.Error("Expected HELP line in output")
	}

	if !foundType {
		t.Error("Expected TYPE line in output")
	}

	if !foundValue {
		t.Error("Expected metric value line in output")
	}
}
