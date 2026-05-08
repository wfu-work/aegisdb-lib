package model

import "testing"

func TestRedactDSNURL(t *testing.T) {
	got := RedactDSN("postgres://user:secret@127.0.0.1:5432/app?sslmode=disable")
	want := "postgres://xxxxx:xxxxx@127.0.0.1:5432/app?sslmode=disable"
	if got != want {
		t.Fatalf("RedactDSN() = %q, want %q", got, want)
	}
}

func TestRedactDSNParams(t *testing.T) {
	got := RedactDSN("host=127.0.0.1&user=root&password=secret")
	want := "host=127.0.0.1&user=root&password=xxxxx"
	if got != want {
		t.Fatalf("RedactDSN() = %q, want %q", got, want)
	}
}

func TestSummarizeTargetRedactsMetricsURL(t *testing.T) {
	got := SummarizeTarget(Target{
		Type:       "postgres",
		MetricsURL: "http://user:secret@127.0.0.1:9187/metrics",
	}, nil)
	want := "http://xxxxx:xxxxx@127.0.0.1:9187/metrics"
	if got.MetricsURL != want {
		t.Fatalf("MetricsURL = %q, want %q", got.MetricsURL, want)
	}
}

func TestRedactDSNURLQuerySecrets(t *testing.T) {
	got := RedactDSN("https://127.0.0.1:9187/metrics?token=abc&password=secret&database=app")
	want := "https://127.0.0.1:9187/metrics?token=xxxxx&password=xxxxx&database=app"
	if got != want {
		t.Fatalf("RedactDSN() = %q, want %q", got, want)
	}
}

func TestSummarizeTargetRedactsSensitiveLabels(t *testing.T) {
	got := SummarizeTarget(Target{Type: "postgres"}, map[string]string{
		"env":          "prod",
		"access_token": "abc",
		"dsn":          "postgres://user:secret@127.0.0.1/app",
	})
	if got.Labels["env"] != "prod" {
		t.Fatalf("env label = %q, want prod", got.Labels["env"])
	}
	if got.Labels["access_token"] != "xxxxx" {
		t.Fatalf("access_token label = %q, want xxxxx", got.Labels["access_token"])
	}
	if got.Labels["dsn"] != "postgres://xxxxx:xxxxx@127.0.0.1/app" {
		t.Fatalf("dsn label = %q, want redacted dsn", got.Labels["dsn"])
	}
}
