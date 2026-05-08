package model

import "time"

type MetricType string

const (
	MetricCounter     MetricType = "counter"
	MetricGauge       MetricType = "gauge"
	MetricHistogram   MetricType = "histogram"
	MetricSummaryType MetricType = "summary"
	MetricUnknown     MetricType = "unknown"
)

type MetricSample struct {
	Name      string            `json:"name"`
	Help      string            `json:"help,omitempty"`
	Type      MetricType        `json:"type"`
	Labels    map[string]string `json:"labels,omitempty"`
	Value     float64           `json:"value"`
	Timestamp *time.Time        `json:"timestamp,omitempty"`
}

type MetricsSummary struct {
	Total      int                `json:"total"`
	ByType     map[MetricType]int `json:"by_type"`
	FirstNames []string           `json:"first_names,omitempty"`
}

func SummarizeMetrics(samples []MetricSample, maxNames int) MetricsSummary {
	summary := MetricsSummary{
		Total:  len(samples),
		ByType: map[MetricType]int{},
	}
	for _, sample := range samples {
		summary.ByType[sample.Type]++
		if len(summary.FirstNames) < maxNames {
			summary.FirstNames = append(summary.FirstNames, sample.Name)
		}
	}
	return summary
}
