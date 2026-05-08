package promcapture

import (
	"context"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"
)

func TestGatherCollector(t *testing.T) {
	gauge := prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "aegisdb_test_up",
		Help: "Test collector status.",
	})
	gauge.Set(1)

	samples, err := Gather(context.Background(), gauge, func(families map[string]*dto.MetricFamily) []Sample {
		family := families["aegisdb_test_up"]
		if family == nil || len(family.Metric) != 1 {
			return nil
		}
		return []Sample{{
			Name:  family.GetName(),
			Help:  family.GetHelp(),
			Type:  family.GetType().String(),
			Value: family.Metric[0].GetGauge().GetValue(),
		}}
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(samples) != 1 {
		t.Fatalf("len(samples) = %d, want 1", len(samples))
	}
	if samples[0].Name != "aegisdb_test_up" || samples[0].Value != 1 {
		t.Fatalf("sample = %+v, want aegisdb_test_up=1", samples[0])
	}
}
