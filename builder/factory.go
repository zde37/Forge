package builder

import (
	"context"

	"github.com/zde37/forge/interfaces"
	"github.com/zde37/forge/plugin"
)

// Factory provides pre-configured builders for common consensus setups
type Factory struct{}

// NewFactory creates a new factory instance
func NewFactory() *Factory {
	return &Factory{}
}

// CreatePoWBuilder creates a pre-configured builder for Proof of Work
func (f *Factory) CreatePoWBuilder() *ConsensusBuilder {
	return NewConsensusBuilder().
		WithType(ConsensusTypePoW).
		WithParameter(ParamAlgorithm, HashAlgorithmSHA256).
		WithParameter(ParamDifficulty, uint64(DefaultDifficulty)).
		WithParameter(ParamBlockTime, DefaultBlockTime).
		WithValidationMode(string(ValidationModeSequential)).
		WithWorkerCount(DefaultWorkerCount).
		WithCacheSize(DefaultCacheSize).
		WithMetrics(true)
}

// CreatePoSBuilder creates a pre-configured builder for Proof of Stake
func (f *Factory) CreatePoSBuilder() *ConsensusBuilder {
	return NewConsensusBuilder().
		WithType(ConsensusTypePoS).
		WithParameter(ParamMinStake, DefaultMinStake).
		WithParameter(ParamSlashingPenalty, DefaultSlashingPenalty).
		WithParameter(ParamBlockTime, 6). // seconds
		WithValidationMode(string(ValidationModeParallel)).
		WithStopOnFirstError(false).
		WithCacheSize(5000).
		WithMetrics(true)
}

// CreatePBFTBuilder creates a pre-configured builder for PBFT
func (f *Factory) CreatePBFTBuilder() *ConsensusBuilder {
	return NewConsensusBuilder().
		WithType(ConsensusTypePBFT).
		WithParameter(ParamMinNodes, 4).
		WithParameter(ParamFaultTolerance, 1).        // f = (n-1)/3
		WithParameter(ParamTimeout, 5000).            // milliseconds
		WithParameter(ParamViewChangeTimeout, 10000). // milliseconds
		WithValidationMode(string(ValidationModeParallel)).
		WithCacheSize(2000).
		WithMetrics(true)
}

// CreateRaftBuilder creates a pre-configured builder for Raft
func (f *Factory) CreateRaftBuilder() *ConsensusBuilder {
	return NewConsensusBuilder().
		WithType(ConsensusTypeRaft).
		WithParameter(ParamElectionTimeout, DefaultElectionTimeout).
		WithParameter(ParamHeartbeatInterval, DefaultHeartbeatInterval).
		WithParameter(ParamMaxLogEntries, DefaultMaxLogEntries).
		WithValidationMode(string(ValidationModeSequential)).
		WithStopOnFirstError(true).
		WithCacheSize(DefaultCacheSize).
		WithMetrics(true)
}

// CreateTestBuilder creates a minimal builder for testing
func (f *Factory) CreateTestBuilder() *ConsensusBuilder {
	return NewConsensusBuilder().
		WithType(ConsensusTypeTest).
		WithParameter(ParamMode, "test").
		WithValidationMode(string(ValidationModeSequential)).
		WithWorkerCount(1).
		WithMetrics(false).
		WithProfiling(false)
}

// CreateHighPerformancePoWBuilder creates a PoW builder optimized for performance
func (f *Factory) CreateHighPerformancePoWBuilder() *ConsensusBuilder {
	return NewConsensusBuilder().
		WithType(ConsensusTypePoW).
		WithParameter(ParamAlgorithm, HashAlgorithmSHA256).
		WithParameter(ParamDifficulty, uint64(6)).
		WithParameter(ParamBlockTime, DefaultBlockTime).
		WithParameter(ParamOptimizations, []string{OptimizationSIMD, OptimizationParallel, OptimizationCache}).
		WithValidationMode(string(ValidationModeParallel)).
		WithWorkerCount(16).  // More workers for high performance
		WithCacheSize(10000). // Larger cache
		WithMetrics(true).
		WithProfiling(true) // Enable profiling for optimization
}

// CreateSecurePoSBuilder creates a PoS builder with enhanced security features
func (f *Factory) CreateSecurePoSBuilder() *ConsensusBuilder {
	return NewConsensusBuilder().
		WithType(ConsensusTypePoS).
		WithParameter(ParamMinStake, 10000).
		WithParameter(ParamSlashingPenalty, 0.5). // Higher penalty
		WithParameter(ParamValidatorSetSize, 100).
		WithParameter(ParamEpochLength, DefaultEpochLength).
		WithParameter(ParamCheckpointInterval, DefaultCheckpointInterval).
		WithParameter(ParamSecurityFeatures, []string{
			SecurityFeatureSlashing,
			SecurityFeatureCheckpointing,
			SecurityFeatureFraudProofs,
			SecurityFeatureLongRangeAttackProtection,
		}).
		WithValidationMode(string(ValidationModeParallel)).
		WithStopOnFirstError(false).
		WithCacheSize(5000).
		WithMetrics(true)
}

// CreateLightweightBuilder creates a minimal resource consumption builder
func (f *Factory) CreateLightweightBuilder() *ConsensusBuilder {
	return NewConsensusBuilder().
		WithType(ConsensusTypeLightweight).
		WithParameter(ParamMode, "minimal").
		WithValidationMode(string(ValidationModeSequential)).
		WithWorkerCount(1).
		WithCacheSize(100). // Small cache
		WithMetrics(false). // No metrics to save resources
		WithProfiling(false)
}

// CreateHybridBuilder creates a builder for hybrid consensus (e.g., PoW/PoS)
func (f *Factory) CreateHybridBuilder() *ConsensusBuilder {
	return NewConsensusBuilder().
		WithType(ConsensusTypeHybrid).
		WithParameter(ParamPrimaryConsensus, ConsensusTypePoW).
		WithParameter(ParamSecondaryConsensus, ConsensusTypePoS).
		WithParameter(ParamSwitchThreshold, 1000). // Block height to switch
		WithParameter(ParamPoWDifficulty, uint64(DefaultDifficulty)).
		WithParameter(ParamPoSMinStake, DefaultMinStake).
		WithValidationMode(string(ValidationModeParallel)).
		WithWorkerCount(8).
		WithCacheSize(3000).
		WithMetrics(true)
}

// Quick creation functions for common use cases

// QuickPoW creates a simple PoW consensus with default settings
func QuickPoW(difficulty uint64) (interfaces.Consensus, error) {
	builder := NewFactory().CreatePoWBuilder().
		WithParameter(ParamDifficulty, difficulty)
	return builder.Build()
}

// QuickPoS creates a simple PoS consensus with default settings
func QuickPoS(minStake int64) (interfaces.Consensus, error) {
	builder := NewFactory().CreatePoSBuilder().
		WithParameter(ParamMinStake, minStake)
	return builder.Build()
}

// QuickTest creates a test consensus for unit testing
func QuickTest() (interfaces.Consensus, error) {
	return NewFactory().CreateTestBuilder().Build()
}

// Preset configurations as constants

// DefaultPoWConfig provides default PoW configuration
var DefaultPoWConfig = &Config{
	ConsensusType: string(ConsensusTypePoW),
	Parameters: map[string]any{
		ParamAlgorithm:  HashAlgorithmSHA256,
		ParamDifficulty: uint64(DefaultDifficulty),
		ParamBlockTime:  DefaultBlockTime,
	},
	WorkerCount:      DefaultWorkerCount,
	ValidationMode:   string(ValidationModeSequential),
	StopOnFirstError: true,
	CacheSize:        DefaultCacheSize,
	EnableMetrics:    true,
	EnableProfiling:  false,
}

// DefaultPoSConfig provides default PoS configuration
var DefaultPoSConfig = &Config{
	ConsensusType: string(ConsensusTypePoS),
	Parameters: map[string]any{
		ParamMinStake:        DefaultMinStake,
		ParamSlashingPenalty: DefaultSlashingPenalty,
		ParamBlockTime:       6,
	},
	WorkerCount:      1,
	ValidationMode:   string(ValidationModeParallel),
	StopOnFirstError: false,
	CacheSize:        5000,
	EnableMetrics:    true,
	EnableProfiling:  false,
}

// ProductionConfig provides production-ready configuration
var ProductionConfig = &Config{
	WorkerCount:      8,
	ValidationMode:   string(ValidationModeParallel),
	StopOnFirstError: false,
	StorageType:      string(StorageTypePersistent),
	StorageConfig: map[string]any{
		"path":       "/var/lib/consensus",
		"maxSize":    "100GB",
		"compaction": true,
		"journaling": true,
	},
	NetworkType: string(NetworkTypeP2P),
	NetworkConfig: map[string]any{
		"protocol":  "tcp",
		"port":      30303,
		"maxPeers":  DefaultMaxPeers,
		"discovery": true,
	},
	CacheSize:       10000,
	EnableMetrics:   true,
	EnableProfiling: true,
	EnabledPlugins: []string{
		PluginTypeMonitoring,
		PluginTypeAlerting,
		PluginTypeBackup,
	},
}

// DevelopmentConfig provides development-friendly configuration
var DevelopmentConfig = &Config{
	WorkerCount:      2,
	ValidationMode:   string(ValidationModeSequential),
	StopOnFirstError: true,
	StorageType:      string(StorageTypeMemory),
	StorageConfig:    map[string]any{},
	NetworkType:      string(NetworkTypeLocal),
	NetworkConfig: map[string]any{
		"protocol": string(NetworkTypeMemory),
		"port":     0,
	},
	CacheSize:       100,
	EnableMetrics:   true,
	EnableProfiling: true,
	EnabledPlugins: []string{
		PluginTypeDebug,
		PluginTypeTrace,
	},
}

// CreateFromPreset creates a builder from a preset configuration
func CreateFromPreset(preset PresetConfiguration) *ConsensusBuilder {
	switch preset {
	case PresetPoW:
		return NewConsensusBuilder().WithConfig(DefaultPoWConfig)
	case PresetPoS:
		return NewConsensusBuilder().WithConfig(DefaultPoSConfig)
	case PresetProduction:
		return NewConsensusBuilder().WithConfig(ProductionConfig)
	case PresetDevelopment:
		return NewConsensusBuilder().WithConfig(DevelopmentConfig)
	default:
		return NewConsensusBuilder()
	}
}

// ValidatorFactories - functions to create common validators

// CreateBlockSizeValidator creates a validator that checks block size
func CreateBlockSizeValidator(maxSize int) interfaces.Validator {
	// TODO: This would return an actual validator implementation
	// Placeholder for now - actual implementation would be in validators package
	return nil
}

// CreateTimestampValidator creates a validator that checks block timestamps
func CreateTimestampValidator(maxDrift int64) interfaces.Validator {
	// TODO:  This would return an actual validator implementation
	// Placeholder for now - actual implementation would be in validators package
	return nil
}

// CreateSignatureValidator creates a validator that verifies signatures
func CreateSignatureValidator(keyStore interfaces.KeyStore) interfaces.Validator {
	// TODO: This would return an actual validator implementation
	// Placeholder for now - actual implementation would be in validators package
	return nil
}

// WorkerFactories - functions to create common workers

// CreateCPUWorker creates a CPU-based worker
func CreateCPUWorker(threads int) interfaces.Worker {
	// TODO: This would return an actual worker implementation
	// Placeholder for now - actual implementation would be in workers package
	return nil
}

// CreateGPUWorker creates a GPU-based worker
func CreateGPUWorker(deviceID int) interfaces.Worker {
	// This would return an actual worker implementation
	// Placeholder for now - actual implementation would be in workers package
	return nil
}

// CreateDistributedWorker creates a worker for distributed processing
func CreateDistributedWorker(nodes []string) interfaces.Worker {
	// This would return an actual worker implementation
	// Placeholder for now - actual implementation would be in workers package
	return nil
}

// HookFactories - functions to create common hooks

// CreateLoggingHook creates a hook that logs events
func CreateLoggingHook(logger interfaces.Logger) plugin.Hook {
	return plugin.NewHookFunc(
		"logging",
		0, // priority
		func(ctx context.Context, data any) error {
			// Log the event
			return nil
		},
	)
}

// CreateMetricsHook creates a hook that collects metrics
func CreateMetricsHook(collector interfaces.MetricsCollector) plugin.Hook {
	return plugin.NewHookFunc(
		"metrics",
		10, // priority
		func(ctx context.Context, data any) error {
			// Collect metrics
			return nil
		},
	)
}

// CreateValidationHook creates a hook that performs additional validation
func CreateValidationHook(validator func(any) error) plugin.Hook {
	return plugin.NewHookFunc(
		"validation",
		5, // priority
		func(ctx context.Context, data any) error {
			return validator(data)
		},
	)
}
