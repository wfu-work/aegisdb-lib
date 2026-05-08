package redact

import (
	"regexp"
	"strings"
)

const redactedValue = "xxxxx"

var keyValueSecretPattern = regexp.MustCompile(`(?i)(^|[?&;\s])([a-z0-9_.-]*(?:password|passwd|pwd|token|secret|api[_-]?key|private[_-]?key|certificate|cert)[a-z0-9_.-]*=)([^&;\s]+)`)

func DSN(dsn string) string {
	if dsn == "" {
		return ""
	}
	dsn = redactURLUserInfo(dsn)
	return redactKeyValues(dsn)
}

func redactURLUserInfo(value string) string {
	at := strings.LastIndex(value, "@")
	scheme := strings.Index(value, "://")
	if at > -1 && scheme > -1 && scheme < at {
		return value[:scheme+3] + redactedValue + ":" + redactedValue + value[at:]
	}
	return value
}

func redactKeyValues(value string) string {
	return keyValueSecretPattern.ReplaceAllString(value, "${1}${2}"+redactedValue)
}

func sensitiveKey(key string) bool {
	normalized := strings.ToLower(strings.ReplaceAll(strings.ReplaceAll(key, "-", "_"), ".", "_"))
	switch {
	case strings.Contains(normalized, "password"),
		strings.Contains(normalized, "passwd"),
		strings.Contains(normalized, "pwd"),
		strings.Contains(normalized, "token"),
		strings.Contains(normalized, "secret"),
		strings.Contains(normalized, "api_key"),
		strings.Contains(normalized, "private_key"),
		strings.Contains(normalized, "certificate"),
		strings.Contains(normalized, "cert"):
		return true
	default:
		return false
	}
}

func Labels(labels map[string]string) map[string]string {
	if len(labels) == 0 {
		return nil
	}
	cloned := make(map[string]string, len(labels))
	for key, value := range labels {
		if sensitiveKey(key) {
			cloned[key] = redactedValue
			continue
		}
		if strings.Contains(value, "://") {
			cloned[key] = DSN(value)
			continue
		}
		cloned[key] = redactKeyValues(value)
	}
	return cloned
}
