package prometheushttp

import (
	"context"
	"fmt"
	"net/http"
	"time"

	aegisdb "aegisdb-lib"
	"aegisdb-lib/internal/promcapture"
	"aegisdb-lib/metrics"
)

type Options struct {
	Name         string
	Database     string
	MetricsURL   string
	Capabilities aegisdb.Capabilities
	Client       *http.Client
}

type Adapter struct {
	name         string
	database     string
	metricsURL   string
	capabilities aegisdb.Capabilities
	client       *http.Client
}

func New(options Options) (*Adapter, error) {
	if options.Name == "" {
		options.Name = "prometheus_http"
	}
	if options.MetricsURL == "" {
		return nil, fmt.Errorf("metrics url is required")
	}
	if options.Client == nil {
		options.Client = &http.Client{
			Timeout: 5 * time.Second,
		}
	}
	if options.Capabilities.Database == "" {
		options.Capabilities.Database = options.Database
	}
	return &Adapter{
		name:         options.Name,
		database:     options.Database,
		metricsURL:   options.MetricsURL,
		capabilities: options.Capabilities,
		client:       options.Client,
	}, nil
}

func (a *Adapter) Name() string {
	return a.name
}

func (a *Adapter) Capabilities() aegisdb.Capabilities {
	return a.capabilities
}

func (a *Adapter) Close() error {
	return nil
}

func (a *Adapter) Collect(ctx context.Context, target aegisdb.Target) ([]aegisdb.MetricSample, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.metricsURL, nil)
	if err != nil {
		return nil, err
	}
	resp, err := a.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("metrics endpoint returned status %d", resp.StatusCode)
	}

	families, err := promcapture.ParseText(resp.Body)
	if err != nil {
		return nil, err
	}
	return metrics.MetricFamiliesToSamples(families), nil
}
