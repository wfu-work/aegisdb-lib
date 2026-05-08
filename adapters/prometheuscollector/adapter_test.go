package prometheuscollector

import (
	"testing"

	aegisdb "aegisdb-lib"
	"github.com/prometheus/client_golang/prometheus"
)

func TestCollectGatherCollectorMetrics(t *testing.T) {
	gauge := prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "collector_up",
		Help: "Collector status.",
	})
	gauge.Set(1)

	adapter, err := New(Options{
		Name:      "test_collector",
		Database:  "testdb",
		Collector: gauge,
		Capabilities: aegisdb.Capabilities{
			Database: "testdb",
			Checks: []aegisdb.CheckCapability{
				{Name: aegisdb.CheckConnectivity, Source: "test", Cost: aegisdb.CheckCostLow, Risk: aegisdb.CheckRiskReadOnly},
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	probe, err := aegisdb.New(adapter, aegisdb.Config{
		Target: aegisdb.Target{Type: "testdb"},
		Checks: []aegisdb.CheckName{aegisdb.CheckConnectivity},
	})
	if err != nil {
		t.Fatal(err)
	}
	report, err := probe.Run(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if report.Status != aegisdb.StatusOK {
		t.Fatalf("report.Status = %q, want %q", report.Status, aegisdb.StatusOK)
	}
	if len(report.Metrics) != 1 || report.Metrics[0].Name != "collector_up" {
		t.Fatalf("metrics = %+v, want collector_up", report.Metrics)
	}
}

func TestNewRequiresCollector(t *testing.T) {
	if _, err := New(Options{}); err == nil {
		t.Fatal("New() error is nil, want non-nil")
	}
}
