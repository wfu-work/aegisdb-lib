package model

import (
	"context"
	"errors"
	"testing"
)

func TestClassifyProbeErrorTimeout(t *testing.T) {
	err := ClassifyProbeError(context.Background(), context.DeadlineExceeded)
	if err.Code != ErrorTimeout {
		t.Fatalf("Code = %q, want %q", err.Code, ErrorTimeout)
	}
}

func TestClassifyProbeErrorAuth(t *testing.T) {
	err := ClassifyProbeError(context.Background(), errors.New("password authentication failed for user"))
	if err.Code != ErrorAuth {
		t.Fatalf("Code = %q, want %q", err.Code, ErrorAuth)
	}
}
