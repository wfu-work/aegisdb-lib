package promcapture

import (
	"context"
	"io"

	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"
	"github.com/prometheus/common/expfmt"
	"github.com/prometheus/common/model"
)

type Sample struct {
	Name        string
	Help        string
	Type        string
	Labels      map[string]string
	Value       float64
	TimestampMs *int64
}

type Converter func(map[string]*dto.MetricFamily) []Sample

func Gather(ctx context.Context, collector prometheus.Collector, convert Converter) ([]Sample, error) {
	families, err := GatherFamilies(ctx, collector)
	if err != nil {
		return nil, err
	}
	return convert(families), nil
}

func GatherFamilies(ctx context.Context, collector prometheus.Collector) (map[string]*dto.MetricFamily, error) {
	registry := prometheus.NewRegistry()
	if err := registry.Register(collector); err != nil {
		return nil, err
	}

	type result struct {
		families map[string]*dto.MetricFamily
		err      error
	}
	ch := make(chan result, 1)
	go func() {
		families, err := registry.Gather()
		if err != nil {
			ch <- result{err: err}
			return
		}
		familyMap := make(map[string]*dto.MetricFamily, len(families))
		for _, family := range families {
			familyMap[family.GetName()] = family
		}
		ch <- result{families: familyMap}
	}()

	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case result := <-ch:
		return result.families, result.err
	}
}

func ParseText(reader io.Reader) (map[string]*dto.MetricFamily, error) {
	parser := expfmt.NewTextParser(model.UTF8Validation)
	return parser.TextToMetricFamilies(reader)
}
