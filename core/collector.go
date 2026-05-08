package core

import (
	"fmt"
	"sync"

	"aegisdb-lib/model"
)

type AdapterFactory func(target model.Target) (CollectorAdapter, error)

var (
	adapterRegistryMu sync.RWMutex
	adapterRegistry   = map[string]AdapterFactory{}
)

func RegisterAdapterFactory(targetType string, factory AdapterFactory) error {
	if targetType == "" {
		return fmt.Errorf("target type is required")
	}
	if factory == nil {
		return fmt.Errorf("adapter factory is required")
	}
	adapterRegistryMu.Lock()
	defer adapterRegistryMu.Unlock()
	if _, exists := adapterRegistry[targetType]; exists {
		return fmt.Errorf("adapter factory already registered for %s", targetType)
	}
	adapterRegistry[targetType] = factory
	return nil
}

func NewAdapter(target model.Target) (CollectorAdapter, error) {
	adapterRegistryMu.RLock()
	factory := adapterRegistry[target.Type]
	adapterRegistryMu.RUnlock()
	if factory == nil {
		return nil, model.NewProbeError(model.ErrorUnsupported, "no adapter registered for target type", nil)
	}
	return factory(target)
}

func NewForTarget(config model.Config) (*Probe, error) {
	if err := config.Validate(); err != nil {
		return nil, err
	}
	config = config.WithDefaults()
	adapter, err := NewAdapter(config.Target)
	if err != nil {
		return nil, err
	}
	return New(adapter, config)
}
