package model

type CheckName string

const (
	CheckConnectivity CheckName = "connectivity"
	CheckAuth         CheckName = "auth"
	CheckVersion      CheckName = "version"
	CheckLatency      CheckName = "latency"
	CheckReadOnly     CheckName = "readonly"
	CheckMetadata     CheckName = "metadata"
	CheckCapacity     CheckName = "capacity"
	CheckMetrics      CheckName = "metrics"
)

type CheckCost string

const (
	CheckCostLow    CheckCost = "low"
	CheckCostMedium CheckCost = "medium"
	CheckCostHigh   CheckCost = "high"
)

type CheckRisk string

const (
	CheckRiskReadOnly  CheckRisk = "readonly"
	CheckRiskExpensive CheckRisk = "expensive"
)

type CheckCapability struct {
	Name     CheckName
	Source   string
	Cost     CheckCost
	Risk     CheckRisk
	Required bool
}

type Capabilities struct {
	Database string
	Checks   []CheckCapability
}

func (c Capabilities) Supports(name CheckName) bool {
	_, ok := c.Find(name)
	return ok
}

func (c Capabilities) Find(name CheckName) (CheckCapability, bool) {
	for _, check := range c.Checks {
		if check.Name == name {
			return check, true
		}
	}
	return CheckCapability{}, false
}

func DefaultChecks() []CheckName {
	return []CheckName{
		CheckConnectivity,
		CheckMetrics,
	}
}
