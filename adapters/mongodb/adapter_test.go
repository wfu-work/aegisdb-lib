package mongodb

import (
	"net/http"
	"net/http/httptest"
	"testing"

	aegisdb "aegisdb-lib"
)

func TestRegisteredFactoryUsesMetricsURL(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`# HELP mongodb_up Whether the last scrape succeeded.
# TYPE mongodb_up gauge
mongodb_up 1
`))
	}))
	defer server.Close()

	probe, err := aegisdb.NewForTarget(aegisdb.Config{
		Target: aegisdb.Target{
			Type:       "mongodb",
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

func TestMongoAliasRegistered(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`# HELP mongodb_up Whether the last scrape succeeded.
# TYPE mongodb_up gauge
mongodb_up 1
`))
	}))
	defer server.Close()

	adapter, err := aegisdb.NewAdapter(aegisdb.Target{
		Type:       "mongo",
		MetricsURL: server.URL,
	})
	if err != nil {
		t.Fatal(err)
	}
	if adapter.Name() != "mongodb_exporter" {
		t.Fatalf("adapter.Name() = %q, want mongodb_exporter", adapter.Name())
	}
}
