package prometheuscollector

import (
	"context"
	"fmt"

	aegisdb "aegisdb-lib"
	"aegisdb-lib/internal/promcapture"
	"aegisdb-lib/metrics"
	"github.com/prometheus/client_golang/prometheus"
)

type Options struct {
	Name         string
	Database     string
	Collector    prometheus.Collector
	Capabilities aegisdb.Capabilities
}

type Adapter struct {
	name         string
	database     string
	collector    prometheus.Collector
	capabilities aegisdb.Capabilities
}

func New(options Options) (*Adapter, error) {
	if options.Name == "" {
		options.Name = "prometheus_collector"
	}
	if options.Collector == nil {
		return nil, fmt.Errorf("prometheus collector is required")
	}
	if options.Capabilities.Database == "" {
		options.Capabilities.Database = options.Database
	}
	return &Adapter{
		name:         options.Name,
		database:     options.Database,
		collector:    options.Collector,
		capabilities: options.Capabilities,
	}, nil
}

func (a *Adapter) Name() string {
	return a.name
}

func (a *Adapter) Capabilities() aegisdb.Capabilities {
	return a.capabilities
}

func (a *Adapter) Collect(ctx context.Context, target aegisdb.Target) ([]aegisdb.MetricSample, error) {
	families, err := promcapture.GatherFamilies(ctx, a.collector)
	if err != nil {
		return nil, err
	}
	return metrics.MetricFamiliesToSamples(families), nil
}

func (a *Adapter) Close() error {
	return nil
}
