package aegisdb

import (
	"context"
	"testing"
)

type apiFakeAdapter struct{}

func (apiFakeAdapter) Name() string {
	return "api-fake"
}

func (apiFakeAdapter) Capabilities() Capabilities {
	return Capabilities{
		Database: "api",
		Checks: []CheckCapability{
			{Name: CheckConnectivity, Source: "test", Cost: CheckCostLow, Risk: CheckRiskReadOnly},
		},
	}
}

func (apiFakeAdapter) Collect(ctx context.Context, target Target) ([]MetricSample, error) {
	return []MetricSample{{Name: "api_up", Type: MetricGauge, Value: 1}}, nil
}

func (apiFakeAdapter) Close() error {
	return nil
}

func TestRootAPINewFacade(t *testing.T) {
	probe, err := New(apiFakeAdapter{}, Config{
		Target: Target{Type: "api"},
		Checks: []CheckName{CheckConnectivity},
	})
	if err != nil {
		t.Fatal(err)
	}
	report, err := probe.Run(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if report.Status != StatusOK {
		t.Fatalf("report.Status = %q, want %q", report.Status, StatusOK)
	}
}
