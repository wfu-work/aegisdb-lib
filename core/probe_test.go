package core

import (
	"context"
	"errors"
	"testing"
)

type fakeAdapter struct {
	samples []MetricSample
	err     error
}

func (a fakeAdapter) Name() string {
	return "fake"
}

func (a fakeAdapter) Capabilities() Capabilities {
	return Capabilities{
		Database: "fake",
		Checks: []CheckCapability{
			{Name: CheckConnectivity, Source: "test", Cost: CheckCostLow, Risk: CheckRiskReadOnly},
			{Name: CheckAuth, Source: "test", Cost: CheckCostLow, Risk: CheckRiskReadOnly},
			{Name: CheckMetrics, Source: "test", Cost: CheckCostLow, Risk: CheckRiskReadOnly},
			{Name: CheckVersion, Source: "test", Cost: CheckCostLow, Risk: CheckRiskReadOnly},
			{Name: CheckLatency, Source: "test", Cost: CheckCostLow, Risk: CheckRiskReadOnly},
			{Name: CheckReadOnly, Source: "test", Cost: CheckCostLow, Risk: CheckRiskReadOnly},
			{Name: CheckCapacity, Source: "test", Cost: CheckCostLow, Risk: CheckRiskReadOnly},
		},
	}
}

func (a fakeAdapter) Collect(ctx context.Context, target Target) ([]MetricSample, error) {
	return a.samples, a.err
}

func (a fakeAdapter) Close() error {
	return nil
}

type fakeMetadataAdapter struct {
	fakeAdapter
	metadata    *Metadata
	metadataErr error
}

func (a fakeMetadataAdapter) Capabilities() Capabilities {
	capabilities := a.fakeAdapter.Capabilities()
	capabilities.Checks = append(capabilities.Checks, CheckCapability{
		Name:   CheckMetadata,
		Source: "test",
		Cost:   CheckCostMedium,
		Risk:   CheckRiskReadOnly,
	})
	return capabilities
}

func (a fakeMetadataAdapter) CollectMetadata(ctx context.Context, target Target, limits LimitConfig) (*Metadata, error) {
	return a.metadata, a.metadataErr
}

func TestProbeRunOK(t *testing.T) {
	probe, err := New(fakeAdapter{
		samples: []MetricSample{
			{Name: "pg_up", Type: MetricGauge, Value: 1},
			{Name: "pg_build_info", Type: MetricGauge, Value: 1, Labels: map[string]string{"version": "16.3"}},
			{Name: "pg_query_duration_seconds", Type: MetricHistogram, Value: 0.1},
			{Name: "pg_settings_transaction_read_only", Type: MetricGauge, Value: 0},
			{Name: "pg_stat_database_numbackends", Type: MetricGauge, Value: 3},
		},
	}, Config{
		Target: Target{Type: "postgres"},
		Checks: []CheckName{CheckConnectivity, CheckAuth, CheckMetrics, CheckVersion, CheckLatency, CheckReadOnly, CheckCapacity},
	})
	if err != nil {
		t.Fatal(err)
	}

	report, err := probe.Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if report.Status != StatusOK {
		t.Fatalf("report.Status = %q, want %q", report.Status, StatusOK)
	}
	if len(report.Metrics) != 5 {
		t.Fatalf("len(report.Metrics) = %d, want 5", len(report.Metrics))
	}
	if len(report.Checks) != 7 {
		t.Fatalf("len(report.Checks) = %d, want 7", len(report.Checks))
	}
	for _, check := range report.Checks {
		if check.Name == CheckVersion && check.Status != StatusOK {
			t.Fatalf("version check status = %q, want %q", check.Status, StatusOK)
		}
	}
}

func TestProbeRunReadOnlyCheck(t *testing.T) {
	probe, err := New(fakeAdapter{
		samples: []MetricSample{
			{Name: "pg_up", Type: MetricGauge, Value: 1},
			{Name: "pg_settings_transaction_read_only", Type: MetricGauge, Value: 1},
		},
	}, Config{
		Target: Target{Type: "postgres"},
		Checks: []CheckName{CheckReadOnly},
	})
	if err != nil {
		t.Fatal(err)
	}

	report, err := probe.Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	check := report.Checks[0]
	if check.Status != StatusOK {
		t.Fatalf("readonly status = %q, want %q", check.Status, StatusOK)
	}
	if got := check.Data["readonly"]; got != true {
		t.Fatalf("readonly = %v, want true", got)
	}
}

func TestProbeRunAuthCriticalWhenUpIsZero(t *testing.T) {
	probe, err := New(fakeAdapter{
		samples: []MetricSample{{Name: "pg_up", Type: MetricGauge, Value: 0}},
	}, Config{
		Target: Target{Type: "postgres"},
		Checks: []CheckName{CheckAuth},
	})
	if err != nil {
		t.Fatal(err)
	}

	report, err := probe.Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if got := report.Checks[0].Status; got != StatusCritical {
		t.Fatalf("auth status = %q, want %q", got, StatusCritical)
	}
	if got := report.Checks[0].Error.Code; got != ErrorAuth {
		t.Fatalf("error code = %q, want %q", got, ErrorAuth)
	}
}

func TestProbeRunAdapterError(t *testing.T) {
	probe, err := New(fakeAdapter{err: errors.New("boom")}, Config{
		Target: Target{Type: "postgres"},
	})
	if err != nil {
		t.Fatal(err)
	}

	report, err := probe.Run(context.Background())
	if err == nil {
		t.Fatal("Run() error is nil, want non-nil")
	}
	if report.Status != StatusCritical {
		t.Fatalf("report.Status = %q, want %q", report.Status, StatusCritical)
	}
	if got := report.Checks[0].Error.Code; got != ErrorAdapter {
		t.Fatalf("error code = %q, want %q", got, ErrorAdapter)
	}
	if len(report.Diagnostics) != 1 {
		t.Fatalf("len(report.Diagnostics) = %d, want 1", len(report.Diagnostics))
	}
	if got := report.Diagnostics[0].Code; got != string(ErrorAdapter) {
		t.Fatalf("diagnostic code = %q, want %q", got, ErrorAdapter)
	}
}

func TestNewRejectsNegativeTimeoutBeforeDefaults(t *testing.T) {
	_, err := New(fakeAdapter{}, Config{
		Target:  Target{Type: "postgres"},
		Timeout: TimeoutConfig{Total: -1},
	})
	if !errors.Is(err, ErrInvalidTimeout) {
		t.Fatalf("New() error = %v, want ErrInvalidTimeout", err)
	}
}

func TestProbeRunUnsupportedCheck(t *testing.T) {
	probe, err := New(fakeAdapter{
		samples: []MetricSample{{Name: "pg_up", Type: MetricGauge, Value: 1}},
	}, Config{
		Target: Target{Type: "postgres"},
		Checks: []CheckName{CheckMetadata},
	})
	if err != nil {
		t.Fatal(err)
	}

	report, err := probe.Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if got := report.Checks[0].Status; got != StatusSkipped {
		t.Fatalf("metadata status = %q, want %q", got, StatusSkipped)
	}
	if got := report.Checks[0].Error.Code; got != ErrorUnsupported {
		t.Fatalf("error code = %q, want %q", got, ErrorUnsupported)
	}
	if len(report.Diagnostics) != 1 {
		t.Fatalf("len(report.Diagnostics) = %d, want 1", len(report.Diagnostics))
	}
	if got := report.Diagnostics[0].Code; got != string(ErrorUnsupported) {
		t.Fatalf("diagnostic code = %q, want %q", got, ErrorUnsupported)
	}
}

func TestProbeRunMetadataCheck(t *testing.T) {
	probe, err := New(fakeMetadataAdapter{
		fakeAdapter: fakeAdapter{
			samples: []MetricSample{{Name: "pg_up", Type: MetricGauge, Value: 1}},
		},
		metadata: &Metadata{
			Schemas: []SchemaMetadata{
				{
					Name: "public",
					Tables: []TableMetadata{
						{
							Schema: "public",
							Name:   "users",
							Type:   "base_table",
							Columns: []ColumnMetadata{
								{Name: "id", Type: "bigint"},
								{Name: "email", Type: "text", Nullable: true},
							},
						},
					},
				},
			},
		},
	}, Config{
		Target: Target{Type: "postgres"},
		Checks: []CheckName{CheckMetadata},
	})
	if err != nil {
		t.Fatal(err)
	}

	report, err := probe.Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	check := report.Checks[0]
	if check.Status != StatusOK {
		t.Fatalf("metadata status = %q, want %q", check.Status, StatusOK)
	}
	summary, ok := check.Data["summary"].(MetadataSummary)
	if !ok {
		t.Fatalf("summary type = %T, want MetadataSummary", check.Data["summary"])
	}
	if summary.SchemaCount != 1 || summary.TableCount != 1 || summary.ColumnCount != 2 {
		t.Fatalf("summary = %+v, want 1 schema, 1 table, 2 columns", summary)
	}
}

func TestProbeRunMetadataAppliesLimits(t *testing.T) {
	probe, err := New(fakeMetadataAdapter{
		fakeAdapter: fakeAdapter{
			samples: []MetricSample{{Name: "pg_up", Type: MetricGauge, Value: 1}},
		},
		metadata: &Metadata{
			Schemas: []SchemaMetadata{
				{
					Name: "public",
					Tables: []TableMetadata{
						{
							Schema: "public",
							Name:   "users",
							Columns: []ColumnMetadata{
								{Name: "id"},
								{Name: "email"},
							},
						},
					},
				},
			},
		},
	}, Config{
		Target: Target{Type: "postgres"},
		Checks: []CheckName{CheckMetadata},
		Limits: LimitConfig{MaxColumns: 1},
	})
	if err != nil {
		t.Fatal(err)
	}

	report, err := probe.Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	check := report.Checks[0]
	if check.Status != StatusWarning {
		t.Fatalf("metadata status = %q, want %q", check.Status, StatusWarning)
	}
	summary := check.Data["summary"].(MetadataSummary)
	if summary.ColumnCount != 1 || !summary.Truncated {
		t.Fatalf("summary = %+v, want 1 truncated column", summary)
	}
}
