package builder

import (
	"context"

	"github.com/zde37/forge/interfaces"
	"github.com/zde37/forge/plugin"
)

// Factory provides pre-configured builders for common consensus setups
// As a framework, Forge doesn't provide consensus implementations - users must provide their own
type Factory struct{}

// NewFactory creates a new factory instance
func NewFactory() *Factory {
	return &Factory{}
}

// CreatePoWBuilder creates a pre-configured builder for Proof of Work
// Users must provide their own PoW implementation
func (f *Factory) CreatePoWBuilder(powConsensus interfaces.Consensus) *ConsensusBuilder {
	return NewConsensusBuilder(powConsensus).
		WithParameter(ParamAlgorithm, HashAlgorithmSHA256).
		WithParameter(ParamDifficulty, uint64(DefaultDifficulty)).
		WithParameter(ParamBlockTime, DefaultBlockTime).
		WithValidationMode(string(ValidationModeSequential)).
		WithWorkerCount(DefaultWorkerCount).
		WithCacheSize(DefaultCacheSize).
		WithMetrics(true)
}

// CreatePoSBuilder creates a pre-configured builder for Proof of Stake
// Users must provide their own PoS implementation
func (f *Factory) CreatePoSBuilder(posConsensus interfaces.Consensus) *ConsensusBuilder {
	return NewConsensusBuilder(posConsensus).
		WithParameter(ParamMinStake, DefaultMinStake).
		WithParameter(ParamSlashingPenalty, DefaultSlashingPenalty).
		WithParameter(ParamBlockTime, 6). // seconds
		WithValidationMode(string(ValidationModeParallel)).
		WithStopOnFirstError(false).
		WithCacheSize(5000).
		WithMetrics(true)
}

// CreatePBFTBuilder creates a pre-configured builder for PBFT
// Users must provide their own PBFT implementation
func (f *Factory) CreatePBFTBuilder(pbftConsensus interfaces.Consensus) *ConsensusBuilder {
	return NewConsensusBuilder(pbftConsensus).
		WithParameter(ParamMinNodes, 4).
		WithParameter(ParamFaultTolerance, 1).        // f = (n-1)/3
		WithParameter(ParamTimeout, 5000).            // milliseconds
		WithParameter(ParamViewChangeTimeout, 10000). // milliseconds
		WithValidationMode(string(ValidationModeParallel)).
		WithCacheSize(2000).
		WithMetrics(true)
}

// CreateRaftBuilder creates a pre-configured builder for Raft consensus
// Users must provide their own Raft implementation
func (f *Factory) CreateRaftBuilder(raftConsensus interfaces.Consensus) *ConsensusBuilder {
	return NewConsensusBuilder(raftConsensus).
		WithParameter(ParamElectionTimeout, DefaultElectionTimeout).
		WithParameter(ParamHeartbeatInterval, DefaultHeartbeatInterval).
		WithParameter(ParamMaxLogEntries, DefaultMaxLogEntries).
		WithValidationMode(string(ValidationModeSequential)).
		WithStopOnFirstError(true). // Raft needs to stop on first error
		WithWorkerCount(1).         // Raft typically uses single leader
		WithCacheSize(10000).
		WithMetrics(true)
}

// CreateCustomBuilder creates a builder for custom consensus implementations
// Users provide both the implementation and configuration
func (f *Factory) CreateCustomBuilder(customConsensus interfaces.Consensus, config *Config) *ConsensusBuilder {
	builder := NewConsensusBuilder(customConsensus)
	if config != nil {
		builder.WithConfig(config)
	}
	return builder
}

// BuildWithHooks creates a consensus with pre-configured hooks
func (f *Factory) BuildWithHooks(consensus interfaces.Consensus, hooks map[plugin.HookPoint][]interfaces.Hook) (*ConsensusBuilder, error) {
	builder := NewConsensusBuilder(consensus)

	for point, hookList := range hooks {
		for _, hook := range hookList {
			builder.WithHook(point, hook)
		}
	}

	return builder, nil
}

// BuildWithPlugins creates a consensus with plugins
func (f *Factory) BuildWithPlugins(consensus interfaces.Consensus, plugins ...interfaces.Plugin) (*ConsensusBuilder, error) {
	builder := NewConsensusBuilder(consensus)

	for _, p := range plugins {
		builder.WithPlugin(p)
	}

	return builder, nil
}

// BuildComplete creates a fully configured consensus with all components
func (f *Factory) BuildComplete(
	consensus interfaces.Consensus,
	config *Config,
	validators []interfaces.Validator,
	workers []interfaces.Worker,
	plugins []interfaces.Plugin,
	hooks map[plugin.HookPoint][]interfaces.Hook,
) (*ConsensusBuilder, error) {
	builder := NewConsensusBuilder(consensus)

	// Apply configuration
	if config != nil {
		builder.WithConfig(config)
	}

	// Add validators
	for _, v := range validators {
		builder.WithValidator(v)
	}

	// Add workers
	for _, w := range workers {
		builder.WithWorker(w)
	}

	// Add plugins
	for _, p := range plugins {
		builder.WithPlugin(p)
	}

	// Add hooks
	for point, hookList := range hooks {
		for _, h := range hookList {
			builder.WithHook(point, h)
		}
	}

	return builder, nil
}

// StartConsensus is a convenience method to build and start consensus in one call
func (f *Factory) StartConsensus(ctx context.Context, builder *ConsensusBuilder) (interfaces.Consensus, error) {
	consensus, err := builder.Build()
	if err != nil {
		return nil, err
	}

	if err := consensus.Start(ctx); err != nil {
		return nil, err
	}

	return consensus, nil
}
