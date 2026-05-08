package model

import "testing"

func TestMergeStatusOKWithSkippedStaysOK(t *testing.T) {
	got := MergeStatus(StatusOK, StatusSkipped)
	if got != StatusOK {
		t.Fatalf("MergeStatus() = %q, want %q", got, StatusOK)
	}
}

func TestMergeStatusAllSkipped(t *testing.T) {
	got := MergeStatus(StatusSkipped, StatusSkipped)
	if got != StatusSkipped {
		t.Fatalf("MergeStatus() = %q, want %q", got, StatusSkipped)
	}
}

func TestMergeStatusWarningWins(t *testing.T) {
	got := MergeStatus(StatusOK, StatusWarning, StatusSkipped)
	if got != StatusWarning {
		t.Fatalf("MergeStatus() = %q, want %q", got, StatusWarning)
	}
}

func TestMergeStatusCriticalWinsAfterWarning(t *testing.T) {
	got := MergeStatus(StatusWarning, StatusCritical)
	if got != StatusCritical {
		t.Fatalf("MergeStatus() = %q, want %q", got, StatusCritical)
	}
}
