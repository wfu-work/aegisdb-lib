package model

import (
	"context"
	"errors"
	"net"
	"strings"
)

type ErrorCode string

const (
	ErrorConfig      ErrorCode = "config_error"
	ErrorNetwork     ErrorCode = "network_error"
	ErrorAuth        ErrorCode = "auth_error"
	ErrorPermission  ErrorCode = "permission_error"
	ErrorQuery       ErrorCode = "query_error"
	ErrorTimeout     ErrorCode = "timeout_error"
	ErrorAdapter     ErrorCode = "adapter_error"
	ErrorUnsupported ErrorCode = "unsupported_error"
)

type ProbeError struct {
	Code    ErrorCode `json:"code"`
	Message string    `json:"message"`
	Cause   string    `json:"cause,omitempty"`
}

func (e *ProbeError) Error() string {
	if e == nil {
		return ""
	}
	if e.Message != "" {
		return e.Message
	}
	return string(e.Code)
}

func NewProbeError(code ErrorCode, message string, err error) *ProbeError {
	probeErr := &ProbeError{
		Code:    code,
		Message: message,
	}
	if err != nil {
		probeErr.Cause = err.Error()
	}
	return probeErr
}

func ClassifyProbeError(ctx context.Context, err error) *ProbeError {
	if err == nil {
		return nil
	}
	if errors.Is(ctx.Err(), context.DeadlineExceeded) || errors.Is(err, context.DeadlineExceeded) {
		return NewProbeError(ErrorTimeout, "probe timed out", err)
	}
	if errors.Is(ctx.Err(), context.Canceled) || errors.Is(err, context.Canceled) {
		return NewProbeError(ErrorTimeout, "probe was canceled", err)
	}
	if errors.Is(err, ErrMissingTargetType) ||
		errors.Is(err, ErrInvalidTimeout) ||
		errors.Is(err, ErrInvalidLimit) {
		return NewProbeError(ErrorConfig, "probe configuration is invalid", err)
	}

	var netErr net.Error
	if errors.As(err, &netErr) {
		if netErr.Timeout() {
			return NewProbeError(ErrorTimeout, "network operation timed out", err)
		}
		return NewProbeError(ErrorNetwork, "network operation failed", err)
	}

	message := strings.ToLower(err.Error())
	switch {
	case strings.Contains(message, "access denied"),
		strings.Contains(message, "authentication failed"),
		strings.Contains(message, "password authentication failed"),
		strings.Contains(message, "invalid password"):
		return NewProbeError(ErrorAuth, "database authentication failed", err)
	case strings.Contains(message, "permission denied"),
		strings.Contains(message, "insufficient privilege"),
		strings.Contains(message, "not authorized"):
		return NewProbeError(ErrorPermission, "database permission check failed", err)
	case strings.Contains(message, "unsupported"),
		strings.Contains(message, "not implemented"):
		return NewProbeError(ErrorUnsupported, "requested capability is unsupported", err)
	case strings.Contains(message, "connection refused"),
		strings.Contains(message, "no such host"),
		strings.Contains(message, "network is unreachable"):
		return NewProbeError(ErrorNetwork, "database network connection failed", err)
	default:
		return NewProbeError(ErrorAdapter, "collector adapter failed", err)
	}
}
