package model

import (
	"errors"
	"fmt"
	"time"
)

var ErrMissingTargetType = errors.New("target type is required")
var ErrInvalidLimit = errors.New("limit must be greater than zero")
var ErrInvalidTimeout = errors.New("timeout must be greater than zero")

type Config struct {
	Target  Target
	Checks  []CheckName
	Timeout TimeoutConfig
	Limits  LimitConfig
	Labels  map[string]string
}

type Target struct {
	Type       string
	DSN        string
	MetricsURL string
	Host       string
	Port       int
	Database   string
	Username   string
	Password   string
	TLS        TLSConfig
}

type TLSConfig struct {
	Enabled            bool
	InsecureSkipVerify bool
	ServerName         string
	CAFile             string
	CertFile           string
	KeyFile            string
}

type TimeoutConfig struct {
	Total time.Duration
	Check time.Duration
}

type LimitConfig struct {
	MaxSchemas int
	MaxTables  int
	MaxColumns int
	MaxMetrics int
}

func (c Config) WithDefaults() Config {
	if len(c.Checks) == 0 {
		c.Checks = DefaultChecks()
	}
	if c.Timeout.Total <= 0 {
		c.Timeout.Total = 5 * time.Second
	}
	if c.Timeout.Check <= 0 {
		c.Timeout.Check = time.Second
	}
	if c.Limits.MaxMetrics <= 0 {
		c.Limits.MaxMetrics = 20000
	}
	if c.Limits.MaxSchemas <= 0 {
		c.Limits.MaxSchemas = 50
	}
	if c.Limits.MaxTables <= 0 {
		c.Limits.MaxTables = 500
	}
	if c.Limits.MaxColumns <= 0 {
		c.Limits.MaxColumns = 5000
	}
	return c
}

func (c Config) Validate() error {
	if c.Target.Type == "" {
		return ErrMissingTargetType
	}
	if c.Timeout.Total < 0 {
		return fmt.Errorf("%w: total timeout", ErrInvalidTimeout)
	}
	if c.Timeout.Check < 0 {
		return fmt.Errorf("%w: check timeout", ErrInvalidTimeout)
	}
	if c.Limits.MaxSchemas < 0 {
		return fmt.Errorf("%w: max schemas", ErrInvalidLimit)
	}
	if c.Limits.MaxTables < 0 {
		return fmt.Errorf("%w: max tables", ErrInvalidLimit)
	}
	if c.Limits.MaxColumns < 0 {
		return fmt.Errorf("%w: max columns", ErrInvalidLimit)
	}
	if c.Limits.MaxMetrics < 0 {
		return fmt.Errorf("%w: max metrics", ErrInvalidLimit)
	}
	return nil
}
