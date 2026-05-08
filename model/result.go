package model

import "time"

type Report struct {
	Target      TargetSummary  `json:"target"`
	StartedAt   time.Time      `json:"started_at"`
	FinishedAt  time.Time      `json:"finished_at"`
	DurationMS  int64          `json:"duration_ms"`
	Status      Status         `json:"status"`
	Checks      []CheckResult  `json:"checks,omitempty"`
	Diagnostics []Diagnostic   `json:"diagnostics,omitempty"`
	Metrics     []MetricSample `json:"metrics,omitempty"`
}

type TargetSummary struct {
	Type       string            `json:"type"`
	Host       string            `json:"host,omitempty"`
	Port       int               `json:"port,omitempty"`
	Database   string            `json:"database,omitempty"`
	Username   string            `json:"username,omitempty"`
	DSN        string            `json:"dsn,omitempty"`
	MetricsURL string            `json:"metrics_url,omitempty"`
	Labels     map[string]string `json:"labels,omitempty"`
}

type CheckResult struct {
	Name       CheckName      `json:"name"`
	Status     Status         `json:"status"`
	DurationMS int64          `json:"duration_ms"`
	Data       map[string]any `json:"data,omitempty"`
	Error      *ProbeError    `json:"error,omitempty"`
}

type Diagnostic struct {
	Severity Status `json:"severity"`
	Code     string `json:"code"`
	Message  string `json:"message"`
	Source   string `json:"source,omitempty"`
}
