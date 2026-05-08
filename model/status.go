package model

type Status string

const (
	StatusOK       Status = "ok"
	StatusWarning  Status = "warning"
	StatusCritical Status = "critical"
	StatusSkipped  Status = "skipped"
	StatusUnknown  Status = "unknown"
)

func MergeStatus(statuses ...Status) Status {
	if len(statuses) == 0 {
		return StatusUnknown
	}
	hasCritical := false
	hasWarning := false
	hasOK := false
	hasSkipped := false
	hasUnknown := false
	for _, status := range statuses {
		switch status {
		case StatusCritical:
			hasCritical = true
		case StatusWarning:
			hasWarning = true
		case StatusUnknown:
			hasUnknown = true
		case StatusSkipped:
			hasSkipped = true
		case StatusOK:
			hasOK = true
		}
	}
	if hasCritical {
		return StatusCritical
	}
	if hasWarning {
		return StatusWarning
	}
	if hasOK {
		return StatusOK
	}
	if hasUnknown {
		return StatusUnknown
	}
	if hasSkipped {
		return StatusSkipped
	}
	return StatusUnknown
}
