package redis

import (
	aegisdb "aegisdb-lib"
	"aegisdb-lib/adapters/prometheushttp"
)

type Options struct {
	MetricsURL string
}

func init() {
	_ = aegisdb.RegisterAdapterFactory("redis", func(target aegisdb.Target) (aegisdb.CollectorAdapter, error) {
		return New(Options{MetricsURL: target.MetricsURL})
	})
}

func New(options Options) (*prometheushttp.Adapter, error) {
	return prometheushttp.New(prometheushttp.Options{
		Name:         "redis_exporter",
		Database:     "redis",
		MetricsURL:   options.MetricsURL,
		Capabilities: capabilities(),
	})
}

func capabilities() aegisdb.Capabilities {
	return aegisdb.Capabilities{
		Database: "redis",
		Checks: []aegisdb.CheckCapability{
			{Name: aegisdb.CheckConnectivity, Source: "upstream:redis_exporter", Cost: aegisdb.CheckCostLow, Risk: aegisdb.CheckRiskReadOnly, Required: true},
			{Name: aegisdb.CheckAuth, Source: "upstream:redis_exporter:up", Cost: aegisdb.CheckCostLow, Risk: aegisdb.CheckRiskReadOnly},
			{Name: aegisdb.CheckMetrics, Source: "upstream:redis_exporter", Cost: aegisdb.CheckCostLow, Risk: aegisdb.CheckRiskReadOnly, Required: true},
			{Name: aegisdb.CheckVersion, Source: "upstream:redis_exporter", Cost: aegisdb.CheckCostLow, Risk: aegisdb.CheckRiskReadOnly},
			{Name: aegisdb.CheckCapacity, Source: "upstream:redis_exporter", Cost: aegisdb.CheckCostMedium, Risk: aegisdb.CheckRiskReadOnly},
		},
	}
}
