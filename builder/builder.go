package builder

import (
	"context"
	"fmt"

	"maps"
	"slices"

	"github.com/zde37/forge/interfaces"
	"github.com/zde37/forge/plugin"
)

// ConsensusBuilder provides a fluent API for configuring consensus implementations
// As a framework, Forge does not provide implementations - users must provide their own
type ConsensusBuilder struct {
	consensus  interfaces.Consensus // The user-provided consensus implementation
	config     *Config
	validators []interfaces.Validator
	workers    []interfaces.Worker
	registry   *plugin.Registry // Single source of truth for plugins, hooks, and events
	errors     []error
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

// NewConsensusBuilder creates a new builder with the user-provided consensus implementation
func NewConsensusBuilder(consensus interfaces.Consensus) *ConsensusBuilder {
	if consensus == nil {
		panic("consensus implementation cannot be nil - Forge is a framework that requires user-provided implementations")
	}
	return &ConsensusBuilder{
		consensus: consensus,
		config:    &Config{Parameters: make(map[string]any)},
		registry:  plugin.NewRegistry(),
	}
}

// WithConfig applies a complete configuration
func (b *ConsensusBuilder) WithConfig(config *Config) *ConsensusBuilder {
	b.config = config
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
func (b *ConsensusBuilder) WithPlugin(p interfaces.Plugin) *ConsensusBuilder {
	if err := b.registry.Register(p); err != nil {
		b.errors = append(b.errors, fmt.Errorf("failed to register plugin: %w", err))
	}
	return b
}

// WithHook adds a hook at a specific point with priority support
func (b *ConsensusBuilder) WithHook(point plugin.HookPoint, hook interfaces.Hook) *ConsensusBuilder {
	b.registry.RegisterHook(point, hook)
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
	if b.consensus == nil {
		return fmt.Errorf("consensus implementation not provided")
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

// Build configures and returns the consensus implementation
// This method wires up validators and workers with the consensus
// Use BuildWithContext() if you need workers started and plugins initialized
func (b *ConsensusBuilder) Build() (interfaces.Consensus, error) {
	// Validate configuration
	if err := b.Validate(); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	// Register validators with the consensus
	for _, validator := range b.validators {
		if err := b.consensus.RegisterValidator(validator); err != nil {
			return nil, fmt.Errorf("failed to register validator: %w", err)
		}
	}

	// Register workers with the consensus
	for _, worker := range b.workers {
		if err := b.consensus.RegisterWorker(worker); err != nil {
			return nil, fmt.Errorf("failed to register worker: %w", err)
		}
	}

	return b.consensus, nil
}

// BuildWithContext builds the consensus AND starts components that need initialization
// This method:
// 1. Calls Build() to wire up all dependencies
// 2. Starts workers (they have Start methods)
// 3. Initializes and starts plugins (if any exist)
// Use this instead of Build() when you need to start workers or initialize plugins
func (b *ConsensusBuilder) BuildWithContext(ctx context.Context) (interfaces.Consensus, error) {
	consensus, err := b.Build()
	if err != nil {
		return nil, err
	}

	// Start all workers
	for _, worker := range b.workers {
		if err := worker.Start(ctx); err != nil {
			return nil, fmt.Errorf("failed to start worker %s: %w", worker.GetID(), err)
		}
	}

	// Initialize and start plugins using the existing registry
	// Prepare plugin configurations
	pluginConfigs := make(map[string]map[string]any)
	for name, config := range b.config.PluginConfigs {
		if configMap, ok := config.(map[string]any); ok {
			pluginConfigs[name] = configMap
		}
	}

	// Initialize all registered plugins
	if err := b.registry.InitializeAll(ctx, pluginConfigs); err != nil {
		return nil, fmt.Errorf("failed to initialize plugins: %w", err)
	}

	// Start all plugins
	if err := b.registry.StartAll(ctx); err != nil {
		return nil, fmt.Errorf("failed to start plugins: %w", err)
	}

	return consensus, nil
}

// GetConfig returns the current configuration
func (b *ConsensusBuilder) GetConfig() *Config {
	return b.config
}

// GetEventBus returns the event bus for event handling
func (b *ConsensusBuilder) GetEventBus() *plugin.EventBus {
	return b.registry.GetEventBus()
}

// GetHookManager returns the hook manager for hook execution
func (b *ConsensusBuilder) GetHookManager() *plugin.HookManager {
	return b.registry.GetHookManager()
}

// GetRegistry returns the plugin registry
func (b *ConsensusBuilder) GetRegistry() *plugin.Registry {
	return b.registry
}

// Reset resets the builder to initial state but keeps the consensus implementation
func (b *ConsensusBuilder) Reset() *ConsensusBuilder {
	return NewConsensusBuilder(b.consensus)
}

// Clone creates a copy of the builder with the same configuration
func (b *ConsensusBuilder) Clone() *ConsensusBuilder {
	newBuilder := NewConsensusBuilder(b.consensus)
	newBuilder.config = b.config // Note: This is a shallow copy
	newBuilder.validators = slices.Clone(b.validators)
	newBuilder.workers = slices.Clone(b.workers)

	// Clone the registry to copy all plugins and hooks
	newBuilder.registry = b.registry.Clone()

	return newBuilder
}
