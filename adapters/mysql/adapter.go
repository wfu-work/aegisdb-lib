package mysql

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"log/slog"

	aegisdb "aegisdb-lib"
	"aegisdb-lib/adapters/prometheuscollector"
	"aegisdb-lib/adapters/prometheushttp"
	mysqlcollector "github.com/prometheus/mysqld_exporter/collector"
)

type Options struct {
	MetricsURL string
	DSN        string
	DB         *sql.DB
}

func init() {
	_ = aegisdb.RegisterAdapterFactory("mysql", func(target aegisdb.Target) (aegisdb.CollectorAdapter, error) {
		return New(Options{MetricsURL: target.MetricsURL, DSN: target.DSN})
	})
	_ = aegisdb.RegisterAdapterFactory("mariadb", func(target aegisdb.Target) (aegisdb.CollectorAdapter, error) {
		return New(Options{MetricsURL: target.MetricsURL, DSN: target.DSN})
	})
}

type Adapter struct {
	metrics aegisdb.CollectorAdapter
	db      *sql.DB
}

func New(options Options) (*Adapter, error) {
	metrics, err := newMetricsAdapter(options)
	if err != nil {
		return nil, err
	}
	return &Adapter{
		metrics: metrics,
		db:      options.DB,
	}, nil
}

func NewWithDB(options Options, db *sql.DB) (*Adapter, error) {
	options.DB = db
	return New(options)
}

func newMetricsAdapter(options Options) (aegisdb.CollectorAdapter, error) {
	if options.MetricsURL != "" {
		return prometheushttp.New(prometheushttp.Options{
			Name:         "mysqld_exporter",
			Database:     "mysql",
			MetricsURL:   options.MetricsURL,
			Capabilities: capabilities(options.DB != nil),
		})
	}
	if options.DSN == "" {
		return nil, fmt.Errorf("metrics url or dsn is required")
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	exporter := mysqlcollector.New(context.Background(), options.DSN, defaultScrapers(), logger)
	return prometheuscollector.New(prometheuscollector.Options{
		Name:         "mysqld_exporter",
		Database:     "mysql",
		Collector:    exporter,
		Capabilities: capabilities(options.DB != nil),
	})
}

func (a *Adapter) Name() string {
	return a.metrics.Name()
}

func (a *Adapter) Capabilities() aegisdb.Capabilities {
	return capabilities(a.db != nil)
}

func (a *Adapter) Collect(ctx context.Context, target aegisdb.Target) ([]aegisdb.MetricSample, error) {
	return a.metrics.Collect(ctx, target)
}

func (a *Adapter) CollectMetadata(ctx context.Context, target aegisdb.Target, limits aegisdb.LimitConfig) (*aegisdb.Metadata, error) {
	collector := metadataCollector{
		db:     a.db,
		limits: limits,
	}
	return collector.Collect(ctx)
}

func (a *Adapter) Close() error {
	return a.metrics.Close()
}

func defaultScrapers() []mysqlcollector.Scraper {
	return []mysqlcollector.Scraper{
		mysqlcollector.ScrapeGlobalStatus{},
		mysqlcollector.ScrapeGlobalVariables{},
	}
}

func capabilities(withMetadata bool) aegisdb.Capabilities {
	checks := []aegisdb.CheckCapability{
		{Name: aegisdb.CheckConnectivity, Source: "upstream:mysqld_exporter", Cost: aegisdb.CheckCostLow, Risk: aegisdb.CheckRiskReadOnly, Required: true},
		{Name: aegisdb.CheckAuth, Source: "upstream:mysqld_exporter:up", Cost: aegisdb.CheckCostLow, Risk: aegisdb.CheckRiskReadOnly},
		{Name: aegisdb.CheckMetrics, Source: "upstream:mysqld_exporter", Cost: aegisdb.CheckCostLow, Risk: aegisdb.CheckRiskReadOnly, Required: true},
		{Name: aegisdb.CheckVersion, Source: "upstream:mysqld_exporter", Cost: aegisdb.CheckCostLow, Risk: aegisdb.CheckRiskReadOnly},
		{Name: aegisdb.CheckReadOnly, Source: "upstream:mysqld_exporter:variables", Cost: aegisdb.CheckCostLow, Risk: aegisdb.CheckRiskReadOnly},
		{Name: aegisdb.CheckCapacity, Source: "upstream:mysqld_exporter", Cost: aegisdb.CheckCostMedium, Risk: aegisdb.CheckRiskReadOnly},
	}
	if withMetadata {
		checks = append(checks, aegisdb.CheckCapability{
			Name:   aegisdb.CheckMetadata,
			Source: "information_schema",
			Cost:   aegisdb.CheckCostMedium,
			Risk:   aegisdb.CheckRiskReadOnly,
		})
	}
	return aegisdb.Capabilities{
		Database: "mysql",
		Checks:   checks,
	}
}
