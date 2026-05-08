package model

import "aegisdb-lib/internal/redact"

func SummarizeTarget(target Target, labels map[string]string) TargetSummary {
	return TargetSummary{
		Type:       target.Type,
		Host:       target.Host,
		Port:       target.Port,
		Database:   target.Database,
		Username:   target.Username,
		DSN:        RedactDSN(target.DSN),
		MetricsURL: RedactDSN(target.MetricsURL),
		Labels:     redact.Labels(labels),
	}
}

func RedactDSN(dsn string) string {
	return redact.DSN(dsn)
}

func cloneLabels(labels map[string]string) map[string]string {
	return redact.Labels(labels)
}
