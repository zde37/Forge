package builder

import (
	"context"
	"fmt"

	"github.com/zde37/forge/interfaces"
	"github.com/zde37/forge/plugin"
	"maps"
	"slices"
)

// ConsensusBuilder provides a fluent API for building consensus implementations
type ConsensusBuilder struct {
	consensusType string
	config        *Config
	validators    []interfaces.Validator
	workers       []interfaces.Worker
	plugins       []plugin.Plugin
	hooks         map[plugin.HookPoint][]plugin.Hook
	eventBus      *plugin.EventBus
	errors        []error
}

// Config holds configuration for consensus building
type Config struct {
	// General settings
	ConsensusType string         `json:"consensus_type"`
	Parameters    map[string]any `json:"parameters"`

	// Worker settings
	WorkerCount int    `json:"worker_count"`
	WorkerType  string `json:"worker_type"`

	// Validation settings
	ValidationMode   string `json:"validation_mode"` // "sequential", "parallel"
	StopOnFirstError bool   `json:"stop_on_first_error"`

	// Network settings
	NetworkType   string         `json:"network_type"`
	NetworkConfig map[string]any `json:"network_config"`

	// Storage settings
	StorageType   string         `json:"storage_type"`
	StorageConfig map[string]any `json:"storage_config"`

	// Plugin settings
	EnabledPlugins []string       `json:"enabled_plugins"`
	PluginConfigs  map[string]any `json:"plugin_configs"`

	// Performance settings
	CacheSize       int  `json:"cache_size"`
	EnableMetrics   bool `json:"enable_metrics"`
	EnableProfiling bool `json:"enable_profiling"`
}

// NewConsensusBuilder creates a new consensus builder
func NewConsensusBuilder() *ConsensusBuilder {
	return &ConsensusBuilder{
		config:   &Config{Parameters: make(map[string]any)},
		hooks:    make(map[plugin.HookPoint][]plugin.Hook),
		eventBus: plugin.NewEventBus(),
	}
}

// WithType sets the consensus type (e.g., ConsensusTypePoW, ConsensusTypePoS)
func (b *ConsensusBuilder) WithType(consensusType ConsensusType) *ConsensusBuilder {
	b.consensusType = string(consensusType)
	b.config.ConsensusType = string(consensusType)
	return b
}

// WithConfig applies a complete configuration
func (b *ConsensusBuilder) WithConfig(config *Config) *ConsensusBuilder {
	b.config = config
	b.consensusType = config.ConsensusType
	return b
}

// WithValidator adds a validator to the consensus
func (b *ConsensusBuilder) WithValidator(validator interfaces.Validator) *ConsensusBuilder {
	b.validators = append(b.validators, validator)
	return b
}

// WithValidators adds multiple validators
func (b *ConsensusBuilder) WithValidators(validators ...interfaces.Validator) *ConsensusBuilder {
	b.validators = append(b.validators, validators...)
	return b
}

// WithWorker adds a worker to the consensus
func (b *ConsensusBuilder) WithWorker(worker interfaces.Worker) *ConsensusBuilder {
	b.workers = append(b.workers, worker)
	return b
}

// WithWorkers adds multiple workers
func (b *ConsensusBuilder) WithWorkers(workers ...interfaces.Worker) *ConsensusBuilder {
	b.workers = append(b.workers, workers...)
	return b
}

// WithWorkerCount sets the number of workers to create
func (b *ConsensusBuilder) WithWorkerCount(count int) *ConsensusBuilder {
	b.config.WorkerCount = count
	return b
}

// WithPlugin adds a plugin to the consensus
func (b *ConsensusBuilder) WithPlugin(plugin plugin.Plugin) *ConsensusBuilder {
	b.plugins = append(b.plugins, plugin)
	return b
}

// WithHook adds a hook at a specific point
func (b *ConsensusBuilder) WithHook(point plugin.HookPoint, hook plugin.Hook) *ConsensusBuilder {
	b.hooks[point] = append(b.hooks[point], hook)
	return b
}

// WithParameter sets a consensus-specific parameter
func (b *ConsensusBuilder) WithParameter(key string, value any) *ConsensusBuilder {
	b.config.Parameters[key] = value
	return b
}

// WithParameters sets multiple parameters
func (b *ConsensusBuilder) WithParameters(params map[string]any) *ConsensusBuilder {
	maps.Copy(b.config.Parameters, params)
	return b
}

// WithValidationMode sets the validation mode ("sequential" or "parallel")
func (b *ConsensusBuilder) WithValidationMode(mode string) *ConsensusBuilder {
	b.config.ValidationMode = mode
	return b
}

// WithStopOnFirstError sets whether to stop validation on first error
func (b *ConsensusBuilder) WithStopOnFirstError(stop bool) *ConsensusBuilder {
	b.config.StopOnFirstError = stop
	return b
}

// WithStorage sets the storage configuration
func (b *ConsensusBuilder) WithStorage(storageType string, config map[string]any) *ConsensusBuilder {
	b.config.StorageType = storageType
	b.config.StorageConfig = config
	return b
}

// WithNetwork sets the network configuration
func (b *ConsensusBuilder) WithNetwork(networkType string, config map[string]any) *ConsensusBuilder {
	b.config.NetworkType = networkType
	b.config.NetworkConfig = config
	return b
}

// WithMetrics enables metrics collection
func (b *ConsensusBuilder) WithMetrics(enabled bool) *ConsensusBuilder {
	b.config.EnableMetrics = enabled
	return b
}

// WithProfiling enables performance profiling
func (b *ConsensusBuilder) WithProfiling(enabled bool) *ConsensusBuilder {
	b.config.EnableProfiling = enabled
	return b
}

// WithCacheSize sets the cache size for consensus operations
func (b *ConsensusBuilder) WithCacheSize(size int) *ConsensusBuilder {
	b.config.CacheSize = size
	return b
}

// Validate checks if the configuration is valid
func (b *ConsensusBuilder) Validate() error {
	if b.consensusType == "" {
		return fmt.Errorf("consensus type not specified")
	}

	if b.config.WorkerCount < 0 {
		return fmt.Errorf("invalid worker count: %d", b.config.WorkerCount)
	}

	if b.config.ValidationMode != "" &&
		ValidationMode(b.config.ValidationMode) != ValidationModeSequential &&
		ValidationMode(b.config.ValidationMode) != ValidationModeParallel {
		return fmt.Errorf(ErrInvalidValidationMode, b.config.ValidationMode)
	}

	// Check for any accumulated errors
	if len(b.errors) > 0 {
		return fmt.Errorf("builder has errors: %v", b.errors)
	}

	return nil
}

// Build creates the consensus implementation
func (b *ConsensusBuilder) Build() (interfaces.Consensus, error) {
	// Validate configuration
	if err := b.Validate(); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	// Create consensus based on type
	var consensus interfaces.Consensus

	switch ConsensusType(b.consensusType) {
	case ConsensusTypePoW:
		consensus = b.buildPoW()
	case ConsensusTypePoS:
		consensus = b.buildPoS()
	case ConsensusTypePBFT:
		consensus = b.buildPBFT()
	case ConsensusTypeRaft:
		consensus = b.buildRaft()
	case ConsensusTypeCustom:
		consensus = b.buildCustom()
	default:
		return nil, fmt.Errorf(ErrUnsupportedConsensusType, b.consensusType)
	}

	if consensus == nil {
		return nil, fmt.Errorf("failed to create consensus of type: %s", b.consensusType)
	}

	// Register validators
	for _, validator := range b.validators {
		if err := consensus.RegisterValidator(validator); err != nil {
			return nil, fmt.Errorf("failed to register validator: %w", err)
		}
	}

	// Register workers
	for _, worker := range b.workers {
		if err := consensus.RegisterWorker(worker); err != nil {
			return nil, fmt.Errorf("failed to register worker: %w", err)
		}
	}

	return consensus, nil
}

// BuildWithContext creates the consensus implementation with a context
func (b *ConsensusBuilder) BuildWithContext(ctx context.Context) (interfaces.Consensus, error) {
	consensus, err := b.Build()
	if err != nil {
		return nil, err
	}

	// Initialize plugins if any
	if len(b.plugins) > 0 {
		pluginRegistry := plugin.NewRegistry()
		for _, p := range b.plugins {
			if err := pluginRegistry.Register(p); err != nil {
				return nil, fmt.Errorf("failed to register plugin: %w", err)
			}
		}

		// Initialize all plugins
		pluginConfigs := make(map[string]map[string]any)
		for name, config := range b.config.PluginConfigs {
			if configMap, ok := config.(map[string]any); ok {
				pluginConfigs[name] = configMap
			}
		}

		if err := pluginRegistry.InitializeAll(ctx, pluginConfigs); err != nil {
			return nil, fmt.Errorf("failed to initialize plugins: %w", err)
		}

		// Start all plugins
		if err := pluginRegistry.StartAll(ctx); err != nil {
			return nil, fmt.Errorf("failed to start plugins: %w", err)
		}
	}

	return consensus, nil
}

// GetConfig returns the current configuration
func (b *ConsensusBuilder) GetConfig() *Config {
	return b.config
}

// GetEventBus returns the event bus for event handling
func (b *ConsensusBuilder) GetEventBus() *plugin.EventBus {
	return b.eventBus
}

// Reset resets the builder to initial state
func (b *ConsensusBuilder) Reset() *ConsensusBuilder {
	return NewConsensusBuilder()
}

// Clone creates a copy of the builder with the same configuration
func (b *ConsensusBuilder) Clone() *ConsensusBuilder {
	newBuilder := NewConsensusBuilder()
	newBuilder.consensusType = b.consensusType
	newBuilder.config = b.config // Note: This is a shallow copy
	newBuilder.validators = slices.Clone(b.validators)
	newBuilder.workers = slices.Clone(b.workers)
	newBuilder.plugins = append([]plugin.Plugin{}, b.plugins...)

	// Copy hooks
	for point, hooks := range b.hooks {
		newBuilder.hooks[point] = slices.Clone(hooks)
	}

	return newBuilder
}

// These are placeholder methods that would be implemented based on specific consensus types
// In a real implementation, these would create actual consensus implementations

func (b *ConsensusBuilder) buildPoW() interfaces.Consensus {
	// This would create a Proof of Work consensus
	// For now, returning nil as the actual implementation will be in examples/proof-of-work
	return nil
}

func (b *ConsensusBuilder) buildPoS() interfaces.Consensus {
	// This would create a Proof of Stake consensus
	// For now, returning nil as the actual implementation will be in examples/proof-of-stake
	return nil
}

func (b *ConsensusBuilder) buildPBFT() interfaces.Consensus {
	// This would create a PBFT consensus
	// For now, returning nil as the actual implementation will be in examples/pbft
	return nil
}

func (b *ConsensusBuilder) buildRaft() interfaces.Consensus {
	// This would create a Raft consensus
	// For now, returning nil as the actual implementation will be in examples/raft
	return nil
}

func (b *ConsensusBuilder) buildCustom() interfaces.Consensus {
	// This would create a custom consensus based on provided configuration
	// For now, returning nil
	return nil
}
