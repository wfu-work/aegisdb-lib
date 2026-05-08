package model

import (
	"errors"
	"testing"
)

func TestConfigValidateMissingTargetType(t *testing.T) {
	err := Config{}.Validate()
	if !errors.Is(err, ErrMissingTargetType) {
		t.Fatalf("Validate() error = %v, want ErrMissingTargetType", err)
	}
}

func TestConfigValidateRejectsNegativeTimeout(t *testing.T) {
	err := Config{
		Target:  Target{Type: "postgres"},
		Timeout: TimeoutConfig{Total: -1},
	}.Validate()
	if !errors.Is(err, ErrInvalidTimeout) {
		t.Fatalf("Validate() error = %v, want ErrInvalidTimeout", err)
	}
}

func TestConfigValidateRejectsNegativeLimit(t *testing.T) {
	err := Config{
		Target: Target{Type: "postgres"},
		Limits: LimitConfig{MaxMetrics: -1},
	}.Validate()
	if !errors.Is(err, ErrInvalidLimit) {
		t.Fatalf("Validate() error = %v, want ErrInvalidLimit", err)
	}
}

func TestConfigWithDefaults(t *testing.T) {
	config := Config{Target: Target{Type: "postgres"}}.WithDefaults()
	if config.Timeout.Total <= 0 || config.Timeout.Check <= 0 {
		t.Fatalf("timeouts were not defaulted: %+v", config.Timeout)
	}
	if len(config.Checks) == 0 {
		t.Fatal("checks were not defaulted")
	}
	if config.Limits.MaxMetrics <= 0 || config.Limits.MaxColumns <= 0 {
		t.Fatalf("limits were not defaulted: %+v", config.Limits)
	}
}
