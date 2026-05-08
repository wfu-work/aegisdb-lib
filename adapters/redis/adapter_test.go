package redis

import (
	"net/http"
	"net/http/httptest"
	"testing"

	aegisdb "aegisdb-lib"
)

func TestRegisteredFactoryUsesMetricsURL(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`# HELP redis_up Whether the last scrape succeeded.
# TYPE redis_up gauge
redis_up 1
`))
	}))
	defer server.Close()

	probe, err := aegisdb.NewForTarget(aegisdb.Config{
		Target: aegisdb.Target{
			Type:       "redis",
			MetricsURL: server.URL,
		},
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
}

func TestCapabilities(t *testing.T) {
	adapter, err := New(Options{MetricsURL: "http://127.0.0.1:9121/metrics"})
	if err != nil {
		t.Fatal(err)
	}
	if !adapter.Capabilities().Supports(aegisdb.CheckCapacity) {
		t.Fatal("capacity capability is missing")
	}
	if adapter.Capabilities().Supports(aegisdb.CheckMetadata) {
		t.Fatal("metadata capability is present for sidecar redis adapter")
	}
}
