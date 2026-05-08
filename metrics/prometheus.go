package metrics

import (
	"fmt"
	"sort"
	"time"

	"aegisdb-lib/model"
	dto "github.com/prometheus/client_model/go"
)

func MetricFamiliesToSamples(families map[string]*dto.MetricFamily) []model.MetricSample {
	samples := make([]model.MetricSample, 0)
	names := make([]string, 0, len(families))
	for name := range families {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		family := families[name]
		if family == nil {
			continue
		}
		metricType := metricTypeFromDTO(family.GetType())
		for _, metric := range family.GetMetric() {
			samples = append(samples, metricToSamples(name, family.GetHelp(), metricType, metric)...)
		}
	}
	return samples
}

func metricToSamples(name string, help string, metricType model.MetricType, metric *dto.Metric) []model.MetricSample {
	if metric == nil {
		return nil
	}
	labels := labelsFromDTO(metric.GetLabel())
	timestamp := timestampFromDTO(metric)
	switch {
	case metric.Gauge != nil:
		return []model.MetricSample{{
			Name:      name,
			Help:      help,
			Type:      metricType,
			Labels:    labels,
			Value:     metric.GetGauge().GetValue(),
			Timestamp: timestamp,
		}}
	case metric.Counter != nil:
		return []model.MetricSample{{
			Name:      name,
			Help:      help,
			Type:      metricType,
			Labels:    labels,
			Value:     metric.GetCounter().GetValue(),
			Timestamp: timestamp,
		}}
	case metric.Untyped != nil:
		return []model.MetricSample{{
			Name:      name,
			Help:      help,
			Type:      model.MetricUnknown,
			Labels:    labels,
			Value:     metric.GetUntyped().GetValue(),
			Timestamp: timestamp,
		}}
	case metric.Histogram != nil:
		return histogramToSamples(name, help, labels, timestamp, metric.GetHistogram())
	case metric.Summary != nil:
		return summaryToSamples(name, help, labels, timestamp, metric.GetSummary())
	default:
		return nil
	}
}

func histogramToSamples(name string, help string, labels map[string]string, timestamp *time.Time, histogram *dto.Histogram) []model.MetricSample {
	samples := []model.MetricSample{
		{
			Name:      name + "_sum",
			Help:      help,
			Type:      model.MetricHistogram,
			Labels:    cloneLabels(labels),
			Value:     histogram.GetSampleSum(),
			Timestamp: timestamp,
		},
		{
			Name:      name + "_count",
			Help:      help,
			Type:      model.MetricHistogram,
			Labels:    cloneLabels(labels),
			Value:     float64(histogram.GetSampleCount()),
			Timestamp: timestamp,
		},
	}
	for _, bucket := range histogram.GetBucket() {
		bucketLabels := cloneLabels(labels)
		if bucketLabels == nil {
			bucketLabels = map[string]string{}
		}
		bucketLabels["le"] = fmt.Sprintf("%g", bucket.GetUpperBound())
		samples = append(samples, model.MetricSample{
			Name:      name + "_bucket",
			Help:      help,
			Type:      model.MetricHistogram,
			Labels:    bucketLabels,
			Value:     float64(bucket.GetCumulativeCount()),
			Timestamp: timestamp,
		})
	}
	return samples
}

func summaryToSamples(name string, help string, labels map[string]string, timestamp *time.Time, summary *dto.Summary) []model.MetricSample {
	samples := []model.MetricSample{
		{
			Name:      name + "_sum",
			Help:      help,
			Type:      model.MetricSummaryType,
			Labels:    cloneLabels(labels),
			Value:     summary.GetSampleSum(),
			Timestamp: timestamp,
		},
		{
			Name:      name + "_count",
			Help:      help,
			Type:      model.MetricSummaryType,
			Labels:    cloneLabels(labels),
			Value:     float64(summary.GetSampleCount()),
			Timestamp: timestamp,
		},
	}
	for _, quantile := range summary.GetQuantile() {
		quantileLabels := cloneLabels(labels)
		if quantileLabels == nil {
			quantileLabels = map[string]string{}
		}
		quantileLabels["quantile"] = fmt.Sprintf("%g", quantile.GetQuantile())
		samples = append(samples, model.MetricSample{
			Name:      name,
			Help:      help,
			Type:      model.MetricSummaryType,
			Labels:    quantileLabels,
			Value:     quantile.GetValue(),
			Timestamp: timestamp,
		})
	}
	return samples
}

func labelsFromDTO(pairs []*dto.LabelPair) map[string]string {
	if len(pairs) == 0 {
		return nil
	}
	labels := make(map[string]string, len(pairs))
	for _, pair := range pairs {
		labels[pair.GetName()] = pair.GetValue()
	}
	return labels
}

func timestampFromDTO(metric *dto.Metric) *time.Time {
	if metric.TimestampMs == nil {
		return nil
	}
	timestamp := time.UnixMilli(metric.GetTimestampMs())
	return &timestamp
}

func metricTypeFromDTO(metricType dto.MetricType) model.MetricType {
	switch metricType {
	case dto.MetricType_COUNTER:
		return model.MetricCounter
	case dto.MetricType_GAUGE:
		return model.MetricGauge
	case dto.MetricType_HISTOGRAM:
		return model.MetricHistogram
	case dto.MetricType_SUMMARY:
		return model.MetricSummaryType
	default:
		return model.MetricUnknown
	}
}

func cloneLabels(labels map[string]string) map[string]string {
	if len(labels) == 0 {
		return nil
	}
	cloned := make(map[string]string, len(labels))
	for key, value := range labels {
		cloned[key] = value
	}
	return cloned
}
