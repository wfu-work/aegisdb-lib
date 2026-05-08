package checks

import (
	"context"
	"errors"
	"strings"
	"time"

	"aegisdb-lib/internal/timeout"
	"aegisdb-lib/model"
)

type Adapter interface {
	Name() string
	Capabilities() model.Capabilities
}

type MetadataAdapter interface {
	CollectMetadata(ctx context.Context, target model.Target, limits model.LimitConfig) (*model.Metadata, error)
}

type Options struct {
	Adapter         Adapter
	MetadataAdapter MetadataAdapter
	Target          model.Target
	Checks          []model.CheckName
	Limits          model.LimitConfig
	CheckTimeout    time.Duration
}

func Build(ctx context.Context, samples []model.MetricSample, collectDuration time.Duration, options Options) []model.CheckResult {
	results := make([]model.CheckResult, 0, len(options.Checks))
	capabilities := options.Adapter.Capabilities()
	for _, check := range options.Checks {
		capability, supported := capabilities.Find(check)
		if !supported {
			results = append(results, unsupportedCheck(check, collectDuration, capabilities.Database))
			continue
		}
		switch check {
		case model.CheckConnectivity:
			results = append(results, model.CheckResult{
				Name:       model.CheckConnectivity,
				Status:     inferConnectivity(samples),
				DurationMS: collectDuration.Milliseconds(),
				Data: map[string]any{
					"adapter": options.Adapter.Name(),
					"source":  capability.Source,
				},
			})
		case model.CheckAuth:
			results = append(results, buildAuthCheck(samples, collectDuration, capability, options.Adapter.Name()))
		case model.CheckMetrics:
			results = append(results, model.CheckResult{
				Name:       model.CheckMetrics,
				Status:     model.StatusOK,
				DurationMS: collectDuration.Milliseconds(),
				Data: map[string]any{
					"summary": model.SummarizeMetrics(samples, 20),
					"source":  capability.Source,
				},
			})
		case model.CheckVersion:
			results = append(results, buildVersionCheck(samples, collectDuration, options.Adapter.Name()))
		case model.CheckLatency:
			results = append(results, buildLatencyCheck(samples, collectDuration))
		case model.CheckReadOnly:
			results = append(results, buildReadOnlyCheck(samples, collectDuration, options.Adapter.Name()))
		case model.CheckCapacity:
			results = append(results, buildCapacityCheck(samples, collectDuration))
		case model.CheckMetadata:
			results = append(results, buildMetadataCheck(ctx, capability, options))
		default:
			results = append(results, model.CheckResult{
				Name:   check,
				Status: model.StatusSkipped,
				Error:  model.NewProbeError(model.ErrorUnsupported, "check is not implemented by the core probe", nil),
			})
		}
	}
	return results
}

func buildMetadataCheck(ctx context.Context, capability model.CheckCapability, options Options) model.CheckResult {
	if options.MetadataAdapter == nil {
		return model.CheckResult{
			Name:   model.CheckMetadata,
			Status: model.StatusSkipped,
			Data: map[string]any{
				"adapter": options.Adapter.Name(),
				"source":  capability.Source,
			},
			Error: model.NewProbeError(model.ErrorUnsupported, "adapter does not implement metadata collection", nil),
		}
	}

	checkCtx, cancel := timeout.WithOptionalTimeout(ctx, options.CheckTimeout)
	defer cancel()

	started := time.Now()
	metadata, err := options.MetadataAdapter.CollectMetadata(checkCtx, options.Target, options.Limits)
	duration := time.Since(started)
	if err != nil {
		return model.CheckResult{
			Name:       model.CheckMetadata,
			Status:     statusFromError(checkCtx, err),
			DurationMS: duration.Milliseconds(),
			Data: map[string]any{
				"adapter": options.Adapter.Name(),
				"source":  capability.Source,
			},
			Error: model.ClassifyProbeError(checkCtx, err),
		}
	}

	limited, truncated := model.ApplyMetadataLimits(metadata, options.Limits)
	status := model.StatusOK
	if truncated {
		status = model.StatusWarning
	}
	return model.CheckResult{
		Name:       model.CheckMetadata,
		Status:     status,
		DurationMS: duration.Milliseconds(),
		Data: map[string]any{
			"adapter":  options.Adapter.Name(),
			"source":   capability.Source,
			"summary":  model.SummarizeMetadata(limited),
			"metadata": limited,
		},
	}
}

func buildAuthCheck(samples []model.MetricSample, collectDuration time.Duration, capability model.CheckCapability, adapterName string) model.CheckResult {
	status := inferConnectivity(samples)
	result := model.CheckResult{
		Name:       model.CheckAuth,
		Status:     status,
		DurationMS: collectDuration.Milliseconds(),
		Data: map[string]any{
			"adapter": adapterName,
			"source":  capability.Source,
		},
	}
	switch status {
	case model.StatusOK:
		return result
	case model.StatusCritical:
		result.Error = model.NewProbeError(model.ErrorAuth, "upstream collector reported target as unavailable", nil)
		return result
	default:
		result.Status = model.StatusUnknown
		result.Error = model.NewProbeError(model.ErrorAuth, "authentication status could not be inferred from metrics", nil)
		return result
	}
}

func unsupportedCheck(check model.CheckName, duration time.Duration, database string) model.CheckResult {
	return model.CheckResult{
		Name:       check,
		Status:     model.StatusSkipped,
		DurationMS: duration.Milliseconds(),
		Data: map[string]any{
			"database": database,
		},
		Error: model.NewProbeError(model.ErrorUnsupported, "check is not supported by adapter capabilities", nil),
	}
}

func buildVersionCheck(samples []model.MetricSample, collectDuration time.Duration, adapterName string) model.CheckResult {
	data := map[string]any{
		"adapter": adapterName,
	}
	for _, sample := range samples {
		for key, value := range sample.Labels {
			lowerKey := strings.ToLower(key)
			if lowerKey == "version" || lowerKey == "server_version" {
				data["version"] = value
				data["metric"] = sample.Name
				return model.CheckResult{
					Name:       model.CheckVersion,
					Status:     model.StatusOK,
					DurationMS: collectDuration.Milliseconds(),
					Data:       data,
				}
			}
		}
		if strings.Contains(strings.ToLower(sample.Name), "version") {
			data["metric"] = sample.Name
			data["value"] = sample.Value
			return model.CheckResult{
				Name:       model.CheckVersion,
				Status:     model.StatusOK,
				DurationMS: collectDuration.Milliseconds(),
				Data:       data,
			}
		}
	}
	return model.CheckResult{
		Name:       model.CheckVersion,
		Status:     model.StatusSkipped,
		DurationMS: collectDuration.Milliseconds(),
		Data:       data,
		Error:      model.NewProbeError(model.ErrorUnsupported, "version signal was not found in collected metrics", nil),
	}
}

func buildLatencyCheck(samples []model.MetricSample, collectDuration time.Duration) model.CheckResult {
	matched := make([]string, 0, 8)
	for _, sample := range samples {
		name := strings.ToLower(sample.Name)
		if strings.Contains(name, "latency") || strings.Contains(name, "duration") || strings.Contains(name, "seconds") {
			matched = append(matched, sample.Name)
			if len(matched) == 8 {
				break
			}
		}
	}
	if len(matched) == 0 {
		return model.CheckResult{
			Name:       model.CheckLatency,
			Status:     model.StatusSkipped,
			DurationMS: collectDuration.Milliseconds(),
			Error:      model.NewProbeError(model.ErrorUnsupported, "latency metrics were not found", nil),
		}
	}
	return model.CheckResult{
		Name:       model.CheckLatency,
		Status:     model.StatusOK,
		DurationMS: collectDuration.Milliseconds(),
		Data: map[string]any{
			"matched_metrics": matched,
		},
	}
}

func buildReadOnlyCheck(samples []model.MetricSample, collectDuration time.Duration, adapterName string) model.CheckResult {
	for _, sample := range samples {
		name := strings.ToLower(sample.Name)
		if strings.Contains(name, "read_only") || strings.Contains(name, "readonly") {
			return model.CheckResult{
				Name:       model.CheckReadOnly,
				Status:     model.StatusOK,
				DurationMS: collectDuration.Milliseconds(),
				Data: map[string]any{
					"adapter":  adapterName,
					"metric":   sample.Name,
					"readonly": sample.Value != 0,
				},
			}
		}
	}
	return model.CheckResult{
		Name:       model.CheckReadOnly,
		Status:     model.StatusSkipped,
		DurationMS: collectDuration.Milliseconds(),
		Error:      model.NewProbeError(model.ErrorUnsupported, "readonly metrics were not found", nil),
	}
}

func buildCapacityCheck(samples []model.MetricSample, collectDuration time.Duration) model.CheckResult {
	values := map[string]float64{}
	for _, sample := range samples {
		name := strings.ToLower(sample.Name)
		switch {
		case strings.Contains(name, "connections"),
			strings.Contains(name, "backends"),
			strings.Contains(name, "threads"),
			strings.Contains(name, "cache"),
			strings.Contains(name, "size"):
			values[sample.Name] = sample.Value
			if len(values) >= 8 {
				break
			}
		}
	}
	if len(values) == 0 {
		return model.CheckResult{
			Name:       model.CheckCapacity,
			Status:     model.StatusSkipped,
			DurationMS: collectDuration.Milliseconds(),
			Error:      model.NewProbeError(model.ErrorUnsupported, "capacity metrics were not found", nil),
		}
	}
	return model.CheckResult{
		Name:       model.CheckCapacity,
		Status:     model.StatusOK,
		DurationMS: collectDuration.Milliseconds(),
		Data: map[string]any{
			"metrics": values,
		},
	}
}

func inferConnectivity(samples []model.MetricSample) model.Status {
	if len(samples) == 0 {
		return model.StatusUnknown
	}
	for _, sample := range samples {
		if sample.Name == "up" || hasUpSuffix(sample.Name) {
			if sample.Value == 1 {
				return model.StatusOK
			}
			return model.StatusCritical
		}
	}
	return model.StatusOK
}

func hasUpSuffix(name string) bool {
	if len(name) < 3 {
		return false
	}
	return name[len(name)-3:] == "_up"
}

func statusFromError(ctx context.Context, err error) model.Status {
	if errors.Is(ctx.Err(), context.DeadlineExceeded) || errors.Is(err, context.DeadlineExceeded) {
		return model.StatusCritical
	}
	return model.StatusCritical
}
