package core

import (
	"context"
	"errors"
	"time"

	"aegisdb-lib/internal/checks"
	"aegisdb-lib/internal/timeout"
	"aegisdb-lib/model"
)

var ErrNilAdapter = errors.New("collector adapter is required")

type Probe struct {
	adapter CollectorAdapter
	config  model.Config
}

func New(adapter CollectorAdapter, config model.Config) (*Probe, error) {
	if adapter == nil {
		return nil, ErrNilAdapter
	}
	if err := config.Validate(); err != nil {
		return nil, err
	}
	config = config.WithDefaults()
	return &Probe{
		adapter: adapter,
		config:  config,
	}, nil
}

func (p *Probe) Run(ctx context.Context) (*model.Report, error) {
	started := time.Now()
	ctx, cancel := timeout.WithOptionalTimeout(ctx, p.config.Timeout.Total)
	defer cancel()

	report := &model.Report{
		Target:    model.SummarizeTarget(p.config.Target, p.config.Labels),
		StartedAt: started,
		Status:    model.StatusUnknown,
	}

	collectCtx, collectCancel := timeout.WithOptionalTimeout(ctx, p.config.Timeout.Check)
	defer collectCancel()

	collectStarted := time.Now()
	samples, err := p.adapter.Collect(collectCtx, p.config.Target)
	collectDuration := time.Since(collectStarted)
	if err != nil {
		check := model.CheckResult{
			Name:       model.CheckConnectivity,
			Status:     statusFromError(collectCtx, err),
			DurationMS: collectDuration.Milliseconds(),
			Error:      model.ClassifyProbeError(collectCtx, err),
		}
		report.Checks = append(report.Checks, check)
		report.Diagnostics = append(report.Diagnostics, diagnosticsFromChecks(report.Checks, p.adapter.Name())...)
		report.Status = check.Status
		report.FinishedAt = time.Now()
		report.DurationMS = time.Since(started).Milliseconds()
		return report, err
	}

	if p.config.Limits.MaxMetrics > 0 && len(samples) > p.config.Limits.MaxMetrics {
		report.Diagnostics = append(report.Diagnostics, model.Diagnostic{
			Severity: model.StatusWarning,
			Code:     "metrics_truncated",
			Message:  "metric sample count exceeded configured limit",
			Source:   p.adapter.Name(),
		})
		samples = samples[:p.config.Limits.MaxMetrics]
	}
	report.Metrics = samples
	var metadataAdapter checks.MetadataAdapter
	if adapter, ok := p.adapter.(MetadataAdapter); ok {
		metadataAdapter = adapter
	}
	report.Checks = checks.Build(ctx, samples, collectDuration, checks.Options{
		Adapter:         p.adapter,
		MetadataAdapter: metadataAdapter,
		Target:          p.config.Target,
		Checks:          p.config.Checks,
		Limits:          p.config.Limits,
		CheckTimeout:    p.config.Timeout.Check,
	})
	report.Diagnostics = append(report.Diagnostics, diagnosticsFromChecks(report.Checks, p.adapter.Name())...)
	report.Status = statusFromChecks(report.Checks)
	report.FinishedAt = time.Now()
	report.DurationMS = time.Since(started).Milliseconds()
	return report, nil
}

func statusFromChecks(checks []model.CheckResult) model.Status {
	statuses := make([]model.Status, 0, len(checks))
	for _, check := range checks {
		statuses = append(statuses, check.Status)
	}
	return model.MergeStatus(statuses...)
}

func statusFromError(ctx context.Context, err error) model.Status {
	if errors.Is(ctx.Err(), context.DeadlineExceeded) || errors.Is(err, context.DeadlineExceeded) {
		return model.StatusCritical
	}
	return model.StatusCritical
}

func diagnosticsFromChecks(checks []model.CheckResult, source string) []model.Diagnostic {
	diagnostics := make([]model.Diagnostic, 0)
	for _, check := range checks {
		if check.Status == model.StatusOK {
			continue
		}
		diagnostic := model.Diagnostic{
			Severity: check.Status,
			Code:     string(check.Name),
			Message:  "check did not complete successfully",
			Source:   source,
		}
		if check.Error != nil {
			diagnostic.Code = string(check.Error.Code)
			diagnostic.Message = check.Error.Message
		}
		diagnostics = append(diagnostics, diagnostic)
	}
	return diagnostics
}
