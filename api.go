package aegisdb

import (
	"context"

	"aegisdb-lib/core"
	"aegisdb-lib/metrics"
	"aegisdb-lib/model"

	dto "github.com/prometheus/client_model/go"
)

type Probe = core.Probe
type CollectorAdapter = core.CollectorAdapter
type MetadataAdapter = core.MetadataAdapter
type AdapterFactory = core.AdapterFactory

type Config = model.Config
type Target = model.Target
type TLSConfig = model.TLSConfig
type TimeoutConfig = model.TimeoutConfig
type LimitConfig = model.LimitConfig

type CheckName = model.CheckName
type CheckCost = model.CheckCost
type CheckRisk = model.CheckRisk
type CheckCapability = model.CheckCapability
type Capabilities = model.Capabilities

type Status = model.Status
type ErrorCode = model.ErrorCode
type ProbeError = model.ProbeError

type MetricType = model.MetricType
type MetricSample = model.MetricSample
type MetricsSummary = model.MetricsSummary

type Report = model.Report
type TargetSummary = model.TargetSummary
type CheckResult = model.CheckResult
type Diagnostic = model.Diagnostic

type Metadata = model.Metadata
type SchemaMetadata = model.SchemaMetadata
type TableMetadata = model.TableMetadata
type ColumnMetadata = model.ColumnMetadata
type MetadataSummary = model.MetadataSummary

const (
	CheckConnectivity CheckName = model.CheckConnectivity
	CheckAuth         CheckName = model.CheckAuth
	CheckVersion      CheckName = model.CheckVersion
	CheckLatency      CheckName = model.CheckLatency
	CheckReadOnly     CheckName = model.CheckReadOnly
	CheckMetadata     CheckName = model.CheckMetadata
	CheckCapacity     CheckName = model.CheckCapacity
	CheckMetrics      CheckName = model.CheckMetrics

	CheckCostLow    CheckCost = model.CheckCostLow
	CheckCostMedium CheckCost = model.CheckCostMedium
	CheckCostHigh   CheckCost = model.CheckCostHigh

	CheckRiskReadOnly  CheckRisk = model.CheckRiskReadOnly
	CheckRiskExpensive CheckRisk = model.CheckRiskExpensive

	StatusOK       Status = model.StatusOK
	StatusWarning  Status = model.StatusWarning
	StatusCritical Status = model.StatusCritical
	StatusSkipped  Status = model.StatusSkipped
	StatusUnknown  Status = model.StatusUnknown

	ErrorConfig      ErrorCode = model.ErrorConfig
	ErrorNetwork     ErrorCode = model.ErrorNetwork
	ErrorAuth        ErrorCode = model.ErrorAuth
	ErrorPermission  ErrorCode = model.ErrorPermission
	ErrorQuery       ErrorCode = model.ErrorQuery
	ErrorTimeout     ErrorCode = model.ErrorTimeout
	ErrorAdapter     ErrorCode = model.ErrorAdapter
	ErrorUnsupported ErrorCode = model.ErrorUnsupported

	MetricCounter     MetricType = model.MetricCounter
	MetricGauge       MetricType = model.MetricGauge
	MetricHistogram   MetricType = model.MetricHistogram
	MetricSummaryType MetricType = model.MetricSummaryType
	MetricUnknown     MetricType = model.MetricUnknown
)

var ErrNilAdapter = core.ErrNilAdapter
var ErrMissingTargetType = model.ErrMissingTargetType
var ErrInvalidLimit = model.ErrInvalidLimit
var ErrInvalidTimeout = model.ErrInvalidTimeout

func New(adapter CollectorAdapter, config Config) (*Probe, error) {
	return core.New(adapter, config)
}

func RegisterAdapterFactory(targetType string, factory AdapterFactory) error {
	return core.RegisterAdapterFactory(targetType, factory)
}

func NewAdapter(target Target) (CollectorAdapter, error) {
	return core.NewAdapter(target)
}

func NewForTarget(config Config) (*Probe, error) {
	return core.NewForTarget(config)
}

func DefaultChecks() []CheckName {
	return model.DefaultChecks()
}

func MergeStatus(statuses ...Status) Status {
	return model.MergeStatus(statuses...)
}

func NewProbeError(code ErrorCode, message string, err error) *ProbeError {
	return model.NewProbeError(code, message, err)
}

func ClassifyProbeError(ctx context.Context, err error) *ProbeError {
	return model.ClassifyProbeError(ctx, err)
}

func SummarizeMetrics(samples []MetricSample, maxNames int) MetricsSummary {
	return model.SummarizeMetrics(samples, maxNames)
}

func SummarizeTarget(target Target, labels map[string]string) TargetSummary {
	return model.SummarizeTarget(target, labels)
}

func RedactDSN(dsn string) string {
	return model.RedactDSN(dsn)
}

func SummarizeMetadata(metadata *Metadata) MetadataSummary {
	return model.SummarizeMetadata(metadata)
}

func ApplyMetadataLimits(metadata *Metadata, limits LimitConfig) (*Metadata, bool) {
	return model.ApplyMetadataLimits(metadata, limits)
}

func MetricFamiliesToSamples(families map[string]*dto.MetricFamily) []MetricSample {
	return metrics.MetricFamiliesToSamples(families)
}
