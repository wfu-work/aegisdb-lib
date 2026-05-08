package core

import (
	"context"

	"aegisdb-lib/model"
)

type CollectorAdapter interface {
	Name() string
	Capabilities() model.Capabilities
	Collect(ctx context.Context, target model.Target) ([]model.MetricSample, error)
	Close() error
}

type MetadataAdapter interface {
	CollectMetadata(ctx context.Context, target model.Target, limits model.LimitConfig) (*model.Metadata, error)
}
