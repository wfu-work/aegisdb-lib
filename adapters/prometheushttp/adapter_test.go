package prometheushttp

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	aegisdb "aegisdb-lib"
)

func TestCollectParsesMetrics(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4")
		_, _ = w.Write([]byte(`# HELP pg_up Whether the last scrape succeeded.
# TYPE pg_up gauge
pg_up 1
# HELP pg_connections Current connections.
# TYPE pg_connections gauge
pg_connections{database="app"} 12
`))
	}))
	defer server.Close()

	adapter, err := New(Options{
		Name:       "postgres_exporter",
		Database:   "postgres",
		MetricsURL: server.URL,
	})
	if err != nil {
		t.Fatal(err)
	}

	samples, err := adapter.Collect(context.Background(), aegisdb.Target{Type: "postgres"})
	if err != nil {
		t.Fatal(err)
	}
	if len(samples) != 2 {
		t.Fatalf("len(samples) = %d, want 2", len(samples))
	}
	if samples[0].Name == "" {
		t.Fatal("sample name is empty")
	}
}

func TestCollectRejectsNonOK(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "nope", http.StatusServiceUnavailable)
	}))
	defer server.Close()

	adapter, err := New(Options{
		MetricsURL: server.URL,
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := adapter.Collect(context.Background(), aegisdb.Target{Type: "postgres"}); err == nil {
		t.Fatal("Collect() error is nil, want non-nil")
	}
}
