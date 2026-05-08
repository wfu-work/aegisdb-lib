package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	aegisdb "aegisdb-lib"
	_ "aegisdb-lib/adapters/mongodb"
	_ "aegisdb-lib/adapters/mysql"
	_ "aegisdb-lib/adapters/postgres"
	_ "aegisdb-lib/adapters/redis"
	"aegisdb-lib/output/jsonreport"
)

func main() {
	var checks checkList
	var labels labelList
	targetType := flag.String("type", "", "database type: mysql, mariadb, postgres, postgresql, redis, mongodb")
	metricsURL := flag.String("metrics-url", "", "exporter metrics URL")
	dsn := flag.String("dsn", "", "database DSN, redacted in output")
	host := flag.String("host", "", "database host")
	port := flag.Int("port", 0, "database port")
	database := flag.String("database", "", "database name")
	username := flag.String("username", "", "database username")
	totalTimeout := flag.Duration("timeout", 5*time.Second, "total probe timeout")
	checkTimeout := flag.Duration("check-timeout", time.Second, "per-check timeout")
	maxMetrics := flag.Int("max-metrics", 20000, "maximum metric samples to keep")
	maxSchemas := flag.Int("max-schemas", 50, "maximum schemas to keep when metadata is collected")
	maxTables := flag.Int("max-tables", 500, "maximum tables per schema to keep when metadata is collected")
	maxColumns := flag.Int("max-columns", 5000, "maximum columns per table to keep when metadata is collected")
	pretty := flag.Bool("pretty", false, "pretty-print JSON output")
	flag.Var(&checks, "check", "check to run; repeatable or comma-separated")
	flag.Var(&labels, "label", "target label as key=value; repeatable")
	flag.Parse()

	config := aegisdb.Config{
		Target: aegisdb.Target{
			Type:       *targetType,
			DSN:        *dsn,
			MetricsURL: *metricsURL,
			Host:       *host,
			Port:       *port,
			Database:   *database,
			Username:   *username,
		},
		Checks: checks.values(),
		Timeout: aegisdb.TimeoutConfig{
			Total: *totalTimeout,
			Check: *checkTimeout,
		},
		Limits: aegisdb.LimitConfig{
			MaxSchemas: *maxSchemas,
			MaxTables:  *maxTables,
			MaxColumns: *maxColumns,
			MaxMetrics: *maxMetrics,
		},
		Labels: labels.values(),
	}

	probe, err := aegisdb.NewForTarget(config)
	if err != nil {
		exitError(err)
	}
	report, err := probe.Run(context.Background())
	if report != nil {
		writeErr := writeReport(report, *pretty)
		if writeErr != nil {
			exitError(writeErr)
		}
	}
	if err != nil {
		os.Exit(1)
	}
}

type checkList []aegisdb.CheckName

func (l *checkList) String() string {
	if l == nil {
		return ""
	}
	parts := make([]string, 0, len(*l))
	for _, check := range *l {
		parts = append(parts, string(check))
	}
	return strings.Join(parts, ",")
}

func (l *checkList) Set(value string) error {
	for _, part := range strings.Split(value, ",") {
		check := strings.TrimSpace(part)
		if check == "" {
			continue
		}
		*l = append(*l, aegisdb.CheckName(check))
	}
	return nil
}

func (l checkList) values() []aegisdb.CheckName {
	if len(l) == 0 {
		return nil
	}
	values := make([]aegisdb.CheckName, len(l))
	copy(values, l)
	return values
}

type labelList map[string]string

func (l *labelList) String() string {
	if l == nil || len(*l) == 0 {
		return ""
	}
	parts := make([]string, 0, len(*l))
	for key, value := range *l {
		parts = append(parts, key+"="+value)
	}
	sort.Strings(parts)
	return strings.Join(parts, ",")
}

func (l *labelList) Set(value string) error {
	key, labelValue, ok := strings.Cut(value, "=")
	if !ok || strings.TrimSpace(key) == "" {
		return fmt.Errorf("label must use key=value")
	}
	if *l == nil {
		*l = map[string]string{}
	}
	(*l)[strings.TrimSpace(key)] = strings.TrimSpace(labelValue)
	return nil
}

func (l labelList) values() map[string]string {
	if len(l) == 0 {
		return nil
	}
	values := make(map[string]string, len(l))
	for key, value := range l {
		values[key] = value
	}
	return values
}

func writeReport(report *aegisdb.Report, pretty bool) error {
	if pretty {
		return jsonreport.WriteIndent(os.Stdout, report, "", "  ")
	}
	return jsonreport.Write(os.Stdout, report)
}

func exitError(err error) {
	_, _ = fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
