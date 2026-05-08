package core

import "aegisdb-lib/model"

type Config = model.Config
type Target = model.Target
type TimeoutConfig = model.TimeoutConfig
type LimitConfig = model.LimitConfig
type CheckName = model.CheckName
type CheckCapability = model.CheckCapability
type Capabilities = model.Capabilities
type MetricSample = model.MetricSample
type Metadata = model.Metadata
type SchemaMetadata = model.SchemaMetadata
type TableMetadata = model.TableMetadata
type ColumnMetadata = model.ColumnMetadata
type MetadataSummary = model.MetadataSummary
type ProbeError = model.ProbeError

const (
	CheckConnectivity = model.CheckConnectivity
	CheckAuth         = model.CheckAuth
	CheckVersion      = model.CheckVersion
	CheckLatency      = model.CheckLatency
	CheckReadOnly     = model.CheckReadOnly
	CheckMetadata     = model.CheckMetadata
	CheckCapacity     = model.CheckCapacity
	CheckMetrics      = model.CheckMetrics

	CheckCostLow    = model.CheckCostLow
	CheckCostMedium = model.CheckCostMedium

	CheckRiskReadOnly = model.CheckRiskReadOnly

	MetricGauge     = model.MetricGauge
	MetricHistogram = model.MetricHistogram

	StatusOK       = model.StatusOK
	StatusWarning  = model.StatusWarning
	StatusCritical = model.StatusCritical
	StatusSkipped  = model.StatusSkipped

	ErrorAdapter     = model.ErrorAdapter
	ErrorAuth        = model.ErrorAuth
	ErrorUnsupported = model.ErrorUnsupported
)

var ErrInvalidLimit = model.ErrInvalidLimit
var ErrInvalidTimeout = model.ErrInvalidTimeout
