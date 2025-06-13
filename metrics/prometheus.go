package metrics

import (
	"fmt"
	"maps"
	"sort"
	"strings"

	"github.com/zde37/forge/interfaces"
)

// Prometheus type constants
const (
	PrometheusTypeCounter   = "counter"
	PrometheusTypeGauge     = "gauge"
	PrometheusTypeHistogram = "histogram"
	PrometheusTypeSummary   = "summary"
	PrometheusTypeUntyped   = "untyped"
)

// PrometheusExporter exports metrics in Prometheus format
type PrometheusExporter struct {
	collector interfaces.Collector
}

// NewPrometheusExporter creates a new Prometheus exporter
func NewPrometheusExporter(collector interfaces.Collector) *PrometheusExporter {
	return &PrometheusExporter{
		collector: collector,
	}
}

// Export exports all metrics in Prometheus text format
func (e *PrometheusExporter) Export() string {
	metrics := e.collector.GetAllMetrics()

	var sb strings.Builder

	// Group metrics by name
	metricGroups := make(map[string][]interfaces.Metric)
	for _, metric := range metrics {
		metricGroups[metric.Name] = append(metricGroups[metric.Name], metric)
	}

	// Sort metric names for deterministic output
	metricNames := make([]string, 0, len(metricGroups))
	for name := range metricGroups {
		metricNames = append(metricNames, name)
	}
	sort.Strings(metricNames)

	// Export each metric group
	for _, name := range metricNames {
		group := metricGroups[name]
		if len(group) == 0 {
			continue
		}

		// Get first metric to determine type
		firstMetric := group[0]

		// Write TYPE and HELP
		sb.WriteString(fmt.Sprintf("# HELP %s %s\n", name, getMetricHelp(name)))
		sb.WriteString(fmt.Sprintf("# TYPE %s %s\n", name, prometheusType(firstMetric.Type)))

		// Write metric values
		for _, metric := range group {
			e.writeMetric(&sb, metric)
		}

		sb.WriteString("\n")
	}

	return sb.String()
}

// writeMetric writes a single metric in Prometheus format
func (e *PrometheusExporter) writeMetric(sb *strings.Builder, metric interfaces.Metric) {
	switch metric.Type {
	case interfaces.MetricTypeCounter, interfaces.MetricTypeGauge:
		e.writeSimpleMetric(sb, metric)

	case interfaces.MetricTypeHistogram:
		e.writeHistogram(sb, metric)

	case interfaces.MetricTypeSummary:
		e.writeSummary(sb, metric)
	}
}

// writeSimpleMetric writes a counter or gauge metric
func (e *PrometheusExporter) writeSimpleMetric(sb *strings.Builder, metric interfaces.Metric) {
	labels := formatLabels(metric.Labels)
	sb.WriteString(fmt.Sprintf("%s%s %g\n", metric.Name, labels, metric.Value))
}

// writeHistogram writes a histogram metric
func (e *PrometheusExporter) writeHistogram(sb *strings.Builder, metric interfaces.Metric) {
	data, ok := metric.Data.(*interfaces.HistogramData)
	if !ok {
		return
	}

	labels := formatLabels(metric.Labels)

	// Write buckets
	if data.Buckets != nil {
		bucketKeys := make([]float64, 0, len(data.Buckets))
		for bucket := range data.Buckets {
			bucketKeys = append(bucketKeys, bucket)
		}
		sort.Float64s(bucketKeys)

		cumulative := uint64(0)
		for _, bucket := range bucketKeys {
			count := data.Buckets[bucket]
			cumulative += count
			bucketLabel := addLabel(metric.Labels, "le", fmt.Sprintf("%g", bucket))
			sb.WriteString(fmt.Sprintf("%s_bucket%s %d\n", metric.Name, formatLabels(bucketLabel), cumulative))
		}

		// +Inf bucket
		infLabel := addLabel(metric.Labels, "le", "+Inf")
		sb.WriteString(fmt.Sprintf("%s_bucket%s %d\n", metric.Name, formatLabels(infLabel), data.Count))
	}

	// Write sum and count
	sb.WriteString(fmt.Sprintf("%s_sum%s %g\n", metric.Name, labels, data.Sum))
	sb.WriteString(fmt.Sprintf("%s_count%s %d\n", metric.Name, labels, data.Count))
}

// writeSummary writes a summary metric
func (e *PrometheusExporter) writeSummary(sb *strings.Builder, metric interfaces.Metric) {
	data, ok := metric.Data.(*interfaces.SummaryData)
	if !ok {
		return
	}

	labels := formatLabels(metric.Labels)

	// Write quantiles
	if data.Quantiles != nil {
		quantileKeys := make([]float64, 0, len(data.Quantiles))
		for quantile := range data.Quantiles {
			quantileKeys = append(quantileKeys, quantile)
		}
		sort.Float64s(quantileKeys)

		for _, quantile := range quantileKeys {
			value := data.Quantiles[quantile]
			quantileLabel := addLabel(metric.Labels, "quantile", fmt.Sprintf("%g", quantile))
			sb.WriteString(fmt.Sprintf("%s%s %g\n", metric.Name, formatLabels(quantileLabel), value))
		}
	}

	// Write sum and count
	sb.WriteString(fmt.Sprintf("%s_sum%s %g\n", metric.Name, labels, data.Sum))
	sb.WriteString(fmt.Sprintf("%s_count%s %d\n", metric.Name, labels, data.Count))
}

// formatLabels formats labels for Prometheus output
func formatLabels(labels map[string]string) string {
	if len(labels) == 0 {
		return ""
	}

	pairs := make([]string, 0, len(labels))
	for key, value := range labels {
		pairs = append(pairs, fmt.Sprintf(`%s="%s"`, key, escapeString(value)))
	}

	sort.Strings(pairs)
	return "{" + strings.Join(pairs, ",") + "}"
}

// addLabel adds a label to a label map
func addLabel(labels map[string]string, key, value string) map[string]string {
	newLabels := make(map[string]string, len(labels)+1)
	maps.Copy(newLabels, labels)
	newLabels[key] = value
	return newLabels
}

// escapeString escapes special characters in label values
func escapeString(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "\"", "\\\"")
	s = strings.ReplaceAll(s, "\n", "\\n")
	return s
}

// prometheusType converts metric type to Prometheus type
func prometheusType(metricType interfaces.MetricType) string {
	switch metricType {
	case interfaces.MetricTypeCounter:
		return PrometheusTypeCounter
	case interfaces.MetricTypeGauge:
		return PrometheusTypeGauge
	case interfaces.MetricTypeHistogram:
		return PrometheusTypeHistogram
	case interfaces.MetricTypeSummary:
		return PrometheusTypeSummary
	default:
		return PrometheusTypeUntyped
	}
}

// getMetricHelp returns a help string for a metric
func getMetricHelp(name string) string {
	helpTexts := map[string]string{
		MetricSystemMemoryAlloc:        "Bytes of allocated heap objects",
		MetricSystemMemoryTotalAlloc:   "Cumulative bytes allocated for heap objects",
		MetricSystemMemorySys:          "Total bytes of memory obtained from the OS",
		MetricSystemMemoryHeapAlloc:    "Bytes of allocated heap objects",
		MetricSystemMemoryHeapSys:      "Bytes of heap memory obtained from the OS",
		MetricSystemMemoryHeapIdle:     "Bytes in idle spans",
		MetricSystemMemoryHeapInUse:    "Bytes in in-use spans",
		MetricSystemGCRuns:             "Number of completed GC cycles",
		MetricSystemGCPause:            "GC pause duration in nanoseconds",
		MetricSystemGoroutines:         "Number of goroutines",
		MetricSystemCPUCores:           "Number of CPU cores",
		MetricSystemUptime:             "System uptime in seconds",
		MetricOperationStarted:         "Total number of operations started",
		MetricOperationCompleted:       "Total number of operations completed",
		MetricOperationDuration:        "Operation duration in seconds",
		MetricBlockHeight:              "Current block height",
		MetricBlocksProcessed:          "Total number of blocks processed",
		MetricTransactionsProcessed:    "Total number of transactions processed",
		MetricValidationDuration:       "Validation duration in seconds",
		MetricValidationsTotal:         "Total number of validations",
		MetricValidationsSuccess:       "Total number of successful validations",
		MetricValidationsFailed:        "Total number of failed validations",
		MetricWorkerJobsProcessed:      "Total number of jobs processed by worker",
		MetricWorkerThroughput:         "Worker throughput",
		MetricErrorsTotal:              "Total number of errors",
		MetricStorageOperationDuration: "Storage operation duration in seconds",
		MetricStorageOperationsTotal:   "Total number of storage operations",
		MetricStorageOperationsSuccess: "Total number of successful storage operations",
		MetricStorageOperationsFailed:  "Total number of failed storage operations",
		MetricNetworkBytesReceived:     "Total bytes received from network",
		MetricNetworkBytesSent:         "Total bytes sent to network",
		MetricConsensusDifficulty:      "Current consensus difficulty",
		MetricConsensusBlockTime:       "Consensus block time in seconds",
	}

	if help, exists := helpTexts[name]; exists {
		return help
	}

	return "No description available"
}
