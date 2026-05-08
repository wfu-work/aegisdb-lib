# aegisdb-lib

`aegisdb-lib` 是一个用于数据库探测、健康检查和基础元数据采集的 Go 库。它优先复用成熟数据库 exporter 的采集逻辑，例如 `mysqld_exporter`、`postgres_exporter`，在其上做统一编排、结果标准化、权限校验、脱敏和诊断归因。

## 目标

- 统一不同数据库 exporter / collector 的探测入口，隐藏接入差异。
- 优先复用成熟 exporter 已验证的采集 SQL、权限要求和指标模型。
- 支持连接探测、权限探测、版本探测、基础状态探测、容量状态和元数据采集。
- 以库的形式优先交付，后续可以在其上封装 CLI、HTTP 服务或常驻 Agent。
- 输出结构化结果，方便写入日志、指标系统、告警系统或诊断报告。
- 默认只做低风险、只读探测，避免对业务库造成写入或高负载影响。

## 非目标

- 不做完整 APM 或长周期时序监控。
- 不内置复杂告警规则引擎。
- 不托管数据库凭据。
- 不重新实现成熟 exporter 已经覆盖的采集逻辑。
- 不默认执行 DDL、DML 或高成本诊断 SQL。
- 不绑定单一数据库厂商或单一观测平台。

## 支持范围规划

第一阶段优先支持成熟 exporter 已覆盖的数据库：

- MySQL / MariaDB
- PostgreSQL
- Redis
- MongoDB

第二阶段扩展：

- SQLite
- SQL Server
- Oracle

不同数据库能力差异较大，库内会通过 capability 模型描述 exporter 或驱动实际支持的探测项，而不是强行要求所有数据库实现相同功能。

## 核心概念

### Probe

一次探测任务。包含目标数据库、超时、探测项、上下文、采样限制等配置。

### Adapter

具体数据库适配器。优先包装成熟 exporter / collector；只有 exporter 不覆盖的连接、权限、诊断归因等能力，才在本库内补充实现。

### Check

一个具体检查项，例如：

- `connectivity`: 连接是否可用
- `auth`: 认证和权限是否满足最小要求
- `version`: 数据库版本
- `latency`: 基础查询延迟
- `readonly`: 当前连接是否只读
- `metadata`: 库、表、字段等基础元数据
- `capacity`: 连接数、表空间、缓存等容量信息

### Result

结构化探测结果。需要同时适合机器消费和人工排障阅读。

## 建议包结构

```text
.
├── README.md
├── go.mod
├── api.go                    # 根包兼容 API 转发，保持 import 面稳定
├── core/                     # Probe 生命周期、Adapter 接口和工厂注册表
├── model/                    # Config/Result/Check/Status/Metadata 等纯模型
├── metrics/                  # Prometheus MetricFamily 到 MetricSample 的转换
├── output/
│   └── jsonreport/           # Report JSON 输出辅助函数
├── internal/
│   ├── checks/               # 通用检查项推断和编排
│   ├── timeout/              # 超时和 deadline 工具
│   ├── redact/               # 敏感信息脱敏
│   └── promcapture/          # Prometheus 采集和文本解析
├── adapters/
│   ├── mysql/
│   ├── postgres/
│   ├── redis/
│   └── mongodb/
├── drivers/                  # 仅放 exporter 未覆盖的轻量驱动
│   └── sqlite/
└── cmd/
    └── aegisdb-probe/        # 轻量 JSON CLI
```

根包只保留稳定的库入口和兼容类型别名；模型、指标转换、检查推断和具体数据库实现按职责分包，避免后续把数据库差异或 exporter 细节堆在根目录。

## 公共 API 草案

```go
package aegisdb

import "context"

type Probe struct {
	adapter CollectorAdapter
	config Config
}

func New(adapter CollectorAdapter, config Config) (*Probe, error)

func (p *Probe) Run(ctx context.Context) (*Report, error)
```

配置模型：

```go
type Config struct {
	Target  Target
	Checks  []CheckName
	Timeout TimeoutConfig
	Limits  LimitConfig
	Labels  map[string]string
}

type Target struct {
	Type     string
	DSN      string
	Host     string
	Port     int
	Database string
	Username string
	Password string
	TLS      TLSConfig
}
```

适配器接口：

```go
type CollectorAdapter interface {
	Name() string
	Capabilities() Capabilities
	Close() error
	Probe(ctx context.Context, target Target, checks []CheckName) (*Report, error)
	Collect(ctx context.Context, target Target) ([]MetricSample, error)
}
```

结果模型：

```go
type Report struct {
	Target      TargetSummary
	StartedAt   time.Time
	FinishedAt  time.Time
	DurationMS  int64
	Status      Status
	Checks      []CheckResult
	Diagnostics []Diagnostic
}

type CheckResult struct {
	Name       CheckName
	Status     Status
	DurationMS int64
	Data       map[string]any
	Error      *ProbeError
}
```

## 探测流程

1. 解析配置并脱敏敏感字段。
2. 根据 `Target.Type` 选择数据库 adapter。
3. 创建带 deadline 的上下文。
4. 调用对应 exporter collector 执行一次采集。
5. 捕获 Prometheus metrics，并转换为本库统一的 `MetricSample`。
6. 根据指标、错误和 adapter 诊断信息生成检查项结果。
7. 对慢查询、高成本 collector 和元数据数量应用限制。
8. 汇总检查结果，生成 `Report`。
9. 调用方决定输出到日志、HTTP 响应、指标系统或报告文件。

## 结果状态

```text
ok        探测成功，结果正常
warning   探测成功，但存在风险或降级
critical  探测失败，或核心能力不可用
skipped   Adapter 不支持、未配置或前置检查失败
unknown   发生未分类错误
```

## 安全设计

- 默认只执行只读 SQL。
- DSN、密码、token、证书内容在日志和结果中必须脱敏。
- 所有探测必须支持 `context.Context` 取消。
- 所有检查项必须有超时。
- 元数据采集必须有限制，例如最大 schema 数、最大表数、最大字段数。
- 默认不采集表数据样本。
- 错误对象中区分用户可见信息和内部调试信息。

## 性能约束

- 单次探测默认总超时建议为 5 秒。
- 单个检查项默认超时建议为 1 秒。
- 元数据采集应分页或设置上限。
- Adapter 实现不得创建无限 goroutine。
- 后续 Agent 场景需要增加并发限制和连接复用策略。

## 第三方库规划

核心原则：成熟 exporter 已经覆盖的数据库，不重新写采集 SQL。`aegisdb-lib` 的价值放在统一编排、collector 适配、结果归一化、错误分类、权限建议和多目标探测。数据库 exporter 依赖放到 `adapters/*` 子包，根包只保留标准库和 Prometheus metric 抽象所需的最小依赖。

### 优先复用项目

| 数据库 | 优先复用项目 | 接入方式 |
| --- | --- | --- |
| MySQL / MariaDB | `prometheus/mysqld_exporter` | 优先 import collector；不稳定时走 sidecar `/metrics`。 |
| PostgreSQL | `prometheus-community/postgres_exporter` | 优先 import collector；不稳定时走 sidecar `/metrics`。 |
| Redis | `oliver006/redis_exporter` | v0.2 评估 import exporter 或 sidecar `/metrics`。 |
| MongoDB | `percona/mongodb_exporter` | v0.2 评估 import exporter 或 sidecar `/metrics`。 |

### 运行时核心依赖

| 用途 | 推荐库 | 是否必需 | 说明 |
| --- | --- | --- | --- |
| Prometheus Collector 接口 | `github.com/prometheus/client_golang/prometheus` | v0.1 必需 | 统一接入各 exporter 的 collector 输出。 |
| Prometheus DTO | `github.com/prometheus/client_model/go` | v0.1 必需 | 将 collector 输出转换为结构化 `MetricSample`。 |
| MySQL / MariaDB exporter | `github.com/prometheus/mysqld_exporter/collector` | v0.1 必需 | 复用 mysqld_exporter 的 scraper、权限模型和指标定义。 |
| PostgreSQL exporter | `github.com/prometheus-community/postgres_exporter/collector` | v0.1 必需 | 复用 postgres_exporter 的 collector 和探针能力。 |
| Redis exporter | `github.com/oliver006/redis_exporter/exporter` | v0.2 可选 | Redis 阶段优先包装 redis_exporter。 |
| MongoDB exporter | `github.com/percona/mongodb_exporter/exporter` | v0.2 可选 | MongoDB 阶段优先包装 Percona MongoDB exporter。 |
| SQLite 驱动 | `modernc.org/sqlite` | v0.2 可选 | SQLite 没有同级别通用 exporter 时，再用轻量只读驱动补齐。 |
| SQL Server exporter | 待评估 | v0.3 可选 | 优先找成熟 exporter；没有稳定库 API 时考虑 sidecar HTTP scrape 模式。 |
| Oracle exporter | 待评估 | v0.3 可选 | Oracle 驱动和客户端环境复杂，优先隔离到独立 adapter。 |

说明：部分 exporter 项目的 Go 包未承诺稳定库 API。接入时需要固定版本，并把所有 exporter 直接调用封装在 `adapters/*` 内，避免把不稳定 API 泄漏到本库公共接口。

### Exporter 复用方式

优先级从高到低：

1. 直接 import exporter 的 collector/exporter 包，在内存中执行 `prometheus.Collector`。
2. 如果 exporter 包 API 不稳定但二进制稳定，支持 sidecar HTTP scrape：启动或连接外部 exporter，通过 `/metrics` 拉取并解析。
3. 如果没有成熟 exporter，才实现本库自己的轻量只读 probe。

内存 collector 模式建议流程：

```text
adapter.New(...)
  -> 构造 upstream exporter collector
  -> 注册到临时 prometheus.Registry
  -> Gather()
  -> 转换 MetricFamily 为 MetricSample
  -> 映射为 CheckResult / Report
```

sidecar scrape 模式建议流程：

```text
adapter.NewHTTP(...)
  -> GET http://exporter/metrics
  -> expfmt.TextParser 解析
  -> 转换 MetricFamily 为 MetricSample
  -> 映射为 CheckResult / Report
```

### 建议暂不引入的运行时库

- 配置库：根库不需要 `viper`。库层接收结构体配置即可，CLI 层再决定是否支持 YAML、ENV 或 flags。
- 日志库：根库不绑定 `zap`、`logrus` 或 `slog` 封装。错误和结果结构化返回，由调用方记录日志。
- ORM：不使用 GORM、Ent、SQLBoiler 等 ORM。成熟 exporter 的 SQL 优先；没有 exporter 时才写明确、短小、可审计的只读 SQL。
- 自研指标命名体系：优先保留 upstream exporter metric name，再额外提供本库标准化状态。
- 依赖注入框架：当前复杂度不需要。

### CLI 和配置可选依赖

如果后续实现 `cmd/aegisdb-probe`：

| 用途 | 推荐库 | 说明 |
| --- | --- | --- |
| CLI 命令 | `github.com/spf13/cobra` | 适合多子命令和长期维护；如果 CLI 很薄，也可以只用标准库 `flag`。 |
| 配置文件 | `gopkg.in/yaml.v3` | 只在 CLI 层解析 YAML，不进入根库。 |
| 环境变量映射 | `github.com/caarlos0/env/v11` | 可选，用于 Agent/容器场景读取环境变量。 |

### 测试依赖

| 用途 | 推荐库 | 说明 |
| --- | --- | --- |
| 断言 | `github.com/stretchr/testify` | 用于单元测试可读性；也可以只用标准库 `testing`。 |
| 集成测试容器 | `github.com/testcontainers/testcontainers-go` | 启动真实 MySQL、PostgreSQL、Redis、MongoDB，并验证 exporter adapter。 |
| SQLite 测试 | `modernc.org/sqlite` | 可同时作为运行时驱动和测试驱动。 |
| Mock | `go.uber.org/mock` | 只有接口 mock 明显降低测试成本时再引入。 |

集成测试建议使用 build tag 隔离：

```bash
go test ./...
go test -tags=integration ./...
```

### 观测输出可选依赖

这些不建议放进根包，后续按需放到 `exporters/`：

| 用途 | 推荐库 | 说明 |
| --- | --- | --- |
| Prometheus | `github.com/prometheus/client_golang` | 既用于采集 upstream collector，也用于后续将探测结果重新暴露为 metrics。 |
| Prometheus expfmt | `github.com/prometheus/common/expfmt` | sidecar HTTP scrape 模式需要解析 `/metrics` 文本。 |
| OpenTelemetry | `go.opentelemetry.io/otel` | 用于 trace、metric 或日志关联。 |

### 推荐依赖分层

```text
根包 aegisdb
  标准库
  github.com/prometheus/client_model/go

internal/promcapture
  github.com/prometheus/client_golang/prometheus
  github.com/prometheus/common/expfmt

adapters/mysql
  github.com/prometheus/mysqld_exporter/collector

adapters/postgres
  github.com/prometheus-community/postgres_exporter/collector

adapters/redis
  github.com/oliver006/redis_exporter/exporter

adapters/mongodb
  github.com/percona/mongodb_exporter/exporter

drivers/sqlite 或 adapters/sqlite
  modernc.org/sqlite

cmd/aegisdb-probe
  github.com/spf13/cobra
  gopkg.in/yaml.v3

exporters/prometheus
  github.com/prometheus/client_golang

集成测试
  github.com/testcontainers/testcontainers-go
  github.com/stretchr/testify
```

### v0.1 最小依赖清单

第一版建议只引入：

```bash
go get github.com/prometheus/client_golang
go get github.com/prometheus/client_model
go get github.com/prometheus/common
go get github.com/prometheus/mysqld_exporter
go get github.com/prometheus-community/postgres_exporter
go get github.com/stretchr/testify
```

如果 v0.1 要做真实数据库集成测试，再增加：

```bash
go get github.com/testcontainers/testcontainers-go
```

## 错误模型

错误需要可分类，方便上层做告警和用户提示：

- `config_error`: 配置错误
- `network_error`: 网络不可达、DNS、连接超时
- `auth_error`: 认证失败
- `permission_error`: 权限不足
- `query_error`: 探测 SQL 执行失败
- `timeout_error`: 超时
- `adapter_error`: Adapter 或 upstream exporter 内部错误
- `unsupported_error`: 数据库或检查项不支持

## 测试策略

- 单元测试覆盖配置校验、脱敏、结果汇总和错误分类。
- Adapter 测试使用 `testcontainers-go` 或本地 Docker Compose 启动真实数据库。
- 每个 adapter 至少覆盖连接成功、认证失败、超时、权限不足、upstream exporter 采集失败和元数据限制。
- 对公共 API 增加兼容性测试，减少后续破坏性变更。
- CI 中先跑轻量单元测试，集成测试通过 build tag 单独启用。

## 版本路线

### v0.1

- 定义公共 API 和结果模型。
- 实现 exporter adapter 注册机制。
- 实现 Prometheus collector 捕获和 MetricFamily 转换。
- 基于 `mysqld_exporter` 实现 MySQL / MariaDB adapter。
- 基于 `postgres_exporter` 实现 PostgreSQL adapter。
- 实现敏感信息脱敏。

### v0.2

- 增加基础元数据采集。
- 增加检查项能力模型。
- 增加结构化错误分类。
- 增加集成测试。
- 基于成熟 exporter 增加 Redis / MongoDB adapter。

### v0.3

- 增加状态和容量类检查。
- 增加 JSON 输出辅助函数。
- 增加示例 CLI。

### v1.0

- 稳定公共 API。
- 完成主流关系型数据库支持。
- 完成兼容性文档和迁移指南。

## 使用示例草案

```go
package main

import (
	"context"
	"log"
	"time"

	aegisdb "aegisdb-lib"
	"aegisdb-lib/adapters/postgres"
)

func main() {
	adapter, err := postgres.New(postgres.Options{
		MetricsURL: "http://127.0.0.1:9187/metrics",
	})
	if err != nil {
		log.Fatal(err)
	}
	defer adapter.Close()

	probe, err := aegisdb.New(adapter, aegisdb.Config{
		Target: aegisdb.Target{
			Type:       "postgres",
			MetricsURL: "http://127.0.0.1:9187/metrics",
		},
		Checks: []aegisdb.CheckName{
			aegisdb.CheckConnectivity,
			aegisdb.CheckVersion,
			aegisdb.CheckLatency,
		},
		Timeout: aegisdb.TimeoutConfig{
			Total: 5 * time.Second,
			Check: time.Second,
		},
	})
	if err != nil {
		log.Fatal(err)
	}

	report, err := probe.Run(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("database status: %s", report.Status)
}
```

CLI 示例：

```bash
go run ./cmd/aegisdb-probe \
  -type postgres \
  -metrics-url http://127.0.0.1:9187/metrics \
  -check connectivity,metrics,version,capacity \
  -pretty
```

## 实施顺序建议

1. 将根包从 `main` 调整为库包。
2. 定义 `Config`、`CollectorAdapter`、`Report`、`CheckResult`、`MetricSample` 等核心类型。
3. 实现检查编排器，不绑定任何具体数据库。
4. 实现 Prometheus collector 捕获器，将 `prometheus.Collector` 输出转为 `MetricSample`。
5. 先包装 `postgres_exporter` 或 `mysqld_exporter`，验证 adapter 边界。
6. 补齐脱敏、超时、错误分类和单元测试。
7. 再扩展 Redis、MongoDB 和 sidecar HTTP scrape 模式。
8. 最后增加 CLI 或 Agent 封装。

## 开发约定

- 公共 API 保持小而稳定。
- Adapter 只处理 upstream exporter 差异，通用逻辑放在根包或 `internal/`。
- 检查项要显式声明来源、成本和风险等级，例如 `upstream:postgres_exporter`。
- 新增 adapter 必须提供能力声明、基础测试、版本锁定和示例配置。
- 不在日志中输出原始 DSN 或密码。
