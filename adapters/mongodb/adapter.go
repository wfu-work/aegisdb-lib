package mongodb

import (
	aegisdb "aegisdb-lib"
	"aegisdb-lib/adapters/prometheushttp"
)

type Options struct {
	MetricsURL string
}

func init() {
	_ = aegisdb.RegisterAdapterFactory("mongodb", func(target aegisdb.Target) (aegisdb.CollectorAdapter, error) {
		return New(Options{MetricsURL: target.MetricsURL})
	})
	_ = aegisdb.RegisterAdapterFactory("mongo", func(target aegisdb.Target) (aegisdb.CollectorAdapter, error) {
		return New(Options{MetricsURL: target.MetricsURL})
	})
}

func New(options Options) (*prometheushttp.Adapter, error) {
	return prometheushttp.New(prometheushttp.Options{
		Name:         "mongodb_exporter",
		Database:     "mongodb",
		MetricsURL:   options.MetricsURL,
		Capabilities: capabilities(),
	})
}

func capabilities() aegisdb.Capabilities {
	return aegisdb.Capabilities{
		Database: "mongodb",
		Checks: []aegisdb.CheckCapability{
			{Name: aegisdb.CheckConnectivity, Source: "upstream:mongodb_exporter", Cost: aegisdb.CheckCostLow, Risk: aegisdb.CheckRiskReadOnly, Required: true},
			{Name: aegisdb.CheckAuth, Source: "upstream:mongodb_exporter:up", Cost: aegisdb.CheckCostLow, Risk: aegisdb.CheckRiskReadOnly},
			{Name: aegisdb.CheckMetrics, Source: "upstream:mongodb_exporter", Cost: aegisdb.CheckCostLow, Risk: aegisdb.CheckRiskReadOnly, Required: true},
			{Name: aegisdb.CheckVersion, Source: "upstream:mongodb_exporter", Cost: aegisdb.CheckCostLow, Risk: aegisdb.CheckRiskReadOnly},
			{Name: aegisdb.CheckCapacity, Source: "upstream:mongodb_exporter", Cost: aegisdb.CheckCostMedium, Risk: aegisdb.CheckRiskReadOnly},
		},
	}
}
