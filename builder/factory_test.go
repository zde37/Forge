package builder

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/zde37/forge/mocks"
	"go.uber.org/mock/gomock"
)

func TestNewFactory(t *testing.T) {
	factory := NewFactory()
	require.NotNil(t, factory, "NewFactory returned nil")
}

func TestCreatePoWBuilder(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockConsensus := mocks.NewMockConsensus(ctrl)
	factory := NewFactory()

	builder := factory.CreatePoWBuilder(mockConsensus)
	require.NotNil(t, builder, "CreatePoWBuilder returned nil")

	assert.Equal(t, mockConsensus, builder.consensus, "Consensus not properly set")
	assert.Equal(t, HashAlgorithmSHA256, builder.config.Parameters[ParamAlgorithm], "Algorithm not set correctly for PoW")
	assert.Equal(t, uint64(DefaultDifficulty), builder.config.Parameters[ParamDifficulty], "Difficulty not set correctly for PoW")
	assert.Equal(t, DefaultBlockTime, builder.config.Parameters[ParamBlockTime], "Block time not set correctly for PoW")
	assert.Equal(t, string(ValidationModeSequential), builder.config.ValidationMode, "Validation mode not set correctly for PoW")
	assert.Equal(t, DefaultWorkerCount, builder.config.WorkerCount, "Worker count not set correctly for PoW")
	assert.True(t, builder.config.EnableMetrics, "Metrics should be enabled for PoW")
}

func TestCreatePoSBuilder(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockConsensus := mocks.NewMockConsensus(ctrl)
	factory := NewFactory()

	builder := factory.CreatePoSBuilder(mockConsensus)
	require.NotNil(t, builder, "CreatePoSBuilder returned nil")

	assert.Equal(t, mockConsensus, builder.consensus, "Consensus not properly set")
	assert.Equal(t, DefaultMinStake, builder.config.Parameters[ParamMinStake], "MinStake not set correctly for PoS")
	assert.Equal(t, DefaultSlashingPenalty, builder.config.Parameters[ParamSlashingPenalty], "SlashingPenalty not set correctly for PoS")
	assert.Equal(t, 6, builder.config.Parameters[ParamBlockTime], "Block time not set correctly for PoS")
	assert.Equal(t, string(ValidationModeParallel), builder.config.ValidationMode, "Validation mode not set correctly for PoS")
	assert.False(t, builder.config.StopOnFirstError, "StopOnFirstError should be false for PoS")
	assert.True(t, builder.config.EnableMetrics, "Metrics should be enabled for PoS")
}

func TestCreatePBFTBuilder(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockConsensus := mocks.NewMockConsensus(ctrl)
	factory := NewFactory()

	builder := factory.CreatePBFTBuilder(mockConsensus)
	require.NotNil(t, builder, "CreatePBFTBuilder returned nil")

	assert.Equal(t, mockConsensus, builder.consensus, "Consensus not properly set")
	assert.Equal(t, 4, builder.config.Parameters[ParamMinNodes], "MinNodes not set correctly for PBFT")
	assert.Equal(t, 1, builder.config.Parameters[ParamFaultTolerance], "FaultTolerance not set correctly for PBFT")
	assert.Equal(t, 5000, builder.config.Parameters[ParamTimeout], "Timeout not set correctly for PBFT")
	assert.Equal(t, 10000, builder.config.Parameters[ParamViewChangeTimeout], "ViewChangeTimeout not set correctly for PBFT")
	assert.Equal(t, string(ValidationModeParallel), builder.config.ValidationMode, "Validation mode not set correctly for PBFT")
	assert.True(t, builder.config.EnableMetrics, "Metrics should be enabled for PBFT")
}

func TestCreateRaftBuilder(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockConsensus := mocks.NewMockConsensus(ctrl)
	factory := NewFactory()

	builder := factory.CreateRaftBuilder(mockConsensus)
	require.NotNil(t, builder, "CreateRaftBuilder returned nil")

	assert.Equal(t, DefaultElectionTimeout, builder.config.Parameters[ParamElectionTimeout], "ElectionTimeout not set correctly for Raft")
	assert.Equal(t, DefaultHeartbeatInterval, builder.config.Parameters[ParamHeartbeatInterval], "HeartbeatInterval not set correctly for Raft")
	assert.Equal(t, DefaultMaxLogEntries, builder.config.Parameters[ParamMaxLogEntries], "MaxLogEntries not set correctly for Raft")
	assert.Equal(t, string(ValidationModeSequential), builder.config.ValidationMode, "Validation mode not set correctly for Raft")
	assert.True(t, builder.config.StopOnFirstError, "StopOnFirstError should be true for Raft")
	assert.True(t, builder.config.EnableMetrics, "Metrics should be enabled for Raft")
}

func TestCreateCustomBuilder(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockConsensus := mocks.NewMockConsensus(ctrl)
	factory := NewFactory()

	customConfig := &Config{
		ConsensusType: "custom",
		WorkerCount:   5,
		Parameters:    map[string]any{"test": true},
	}

	builder := factory.CreateCustomBuilder(mockConsensus, customConfig)
	require.NotNil(t, builder, "CreateCustomBuilder returned nil")
	assert.Equal(t, customConfig, builder.config, "Custom config not properly set")
}
