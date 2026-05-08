package core

import (
	"errors"
	"testing"
)

func TestRegisterAdapterFactoryAndNewAdapter(t *testing.T) {
	const targetType = "unit-test-registry"
	err := RegisterAdapterFactory(targetType, func(target Target) (CollectorAdapter, error) {
		return fakeAdapter{}, nil
	})
	if err != nil {
		t.Fatal(err)
	}

	adapter, err := NewAdapter(Target{Type: targetType})
	if err != nil {
		t.Fatal(err)
	}
	if adapter.Name() != "fake" {
		t.Fatalf("adapter.Name() = %q, want %q", adapter.Name(), "fake")
	}
}

func TestNewForTargetUsesRegisteredFactory(t *testing.T) {
	const targetType = "unit-test-new-for-target"
	err := RegisterAdapterFactory(targetType, func(target Target) (CollectorAdapter, error) {
		return fakeAdapter{
			samples: []MetricSample{{Name: "unit_up", Type: MetricGauge, Value: 1}},
		}, nil
	})
	if err != nil {
		t.Fatal(err)
	}

	probe, err := NewForTarget(Config{
		Target: Target{Type: targetType},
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

func TestNewForTargetMissingFactory(t *testing.T) {
	_, err := NewForTarget(Config{
		Target: Target{Type: "missing-adapter"},
	})
	if err == nil {
		t.Fatal("NewForTarget() error is nil, want non-nil")
	}
	probeErr, ok := err.(*ProbeError)
	if !ok {
		t.Fatalf("error type = %T, want *ProbeError", err)
	}
	if probeErr.Code != ErrorUnsupported {
		t.Fatalf("error code = %q, want %q", probeErr.Code, ErrorUnsupported)
	}
}

func TestNewForTargetRejectsNegativeLimitBeforeDefaults(t *testing.T) {
	_, err := NewForTarget(Config{
		Target: Target{Type: "unit-test-new-for-target"},
		Limits: LimitConfig{MaxMetrics: -1},
	})
	if !errors.Is(err, ErrInvalidLimit) {
		t.Fatalf("NewForTarget() error = %v, want ErrInvalidLimit", err)
	}
}
