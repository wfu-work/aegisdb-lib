package jsonreport

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"aegisdb-lib/model"
)

func TestMarshalReportUsesRedactedTargetSummary(t *testing.T) {
	report := &model.Report{
		Target: model.SummarizeTarget(model.Target{
			Type: "postgres",
			DSN:  "postgres://user:secret@127.0.0.1:5432/app?sslmode=disable",
		}, nil),
		StartedAt:  time.Unix(1, 0).UTC(),
		FinishedAt: time.Unix(2, 0).UTC(),
		Status:     model.StatusOK,
	}

	data, err := Marshal(report)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "secret") {
		t.Fatalf("json contains unredacted secret: %s", data)
	}

	var decoded model.Report
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.Target.DSN != "postgres://xxxxx:xxxxx@127.0.0.1:5432/app?sslmode=disable" {
		t.Fatalf("decoded.Target.DSN = %q", decoded.Target.DSN)
	}
}

func TestWriteIndent(t *testing.T) {
	var buf bytes.Buffer
	err := WriteIndent(&buf, &model.Report{Status: model.StatusWarning}, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "\n  ") {
		t.Fatalf("indented json missing indentation: %q", buf.String())
	}
}
