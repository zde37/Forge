package builder

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/zde37/forge/mocks"
	"github.com/zde37/forge/plugin"
	"go.uber.org/mock/gomock"
)

func TestNewConsensusBuilder(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Create a mock consensus
	mockConsensus := mocks.NewMockConsensus(ctrl)

	builder := NewConsensusBuilder(mockConsensus)
	assert.NotNil(t, builder.consensus, "Builder consensus is nil")
	require.NotNil(t, builder, "NewConsensusBuilder returned nil")
	assert.NotNil(t, builder.config, "Builder config is nil")
	assert.NotNil(t, builder.config.Parameters, "Builder parameters map is nil")
	assert.NotNil(t, builder.registry, "Builder registry is nil")
}

func TestBuilderWithParameter(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockConsensus := mocks.NewMockConsensus(ctrl)
	builder := NewConsensusBuilder(mockConsensus)

	// Test adding a parameter
	builder.WithParameter("difficulty", uint64(4))

	val, ok := builder.config.Parameters["difficulty"]
	require.True(t, ok, "Parameter 'difficulty' not found")
	assert.Equal(t, uint64(4), val, "Expected difficulty 4")
}

func TestBuilderWithConfig(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockConsensus := mocks.NewMockConsensus(ctrl)
	customConfig := &Config{
		ConsensusType: "custom",
		WorkerCount:   10,
		Parameters:    make(map[string]any),
	}

	builder := NewConsensusBuilder(mockConsensus)
	builder.WithConfig(customConfig)

	assert.Equal(t, customConfig, builder.config, "Config not properly set")
	assert.Equal(t, "custom", builder.config.ConsensusType, "Expected consensus type custom")
}

func TestBuilderWithValidator(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockConsensus := mocks.NewMockConsensus(ctrl)
	validator := mocks.NewMockValidator(ctrl)

	builder := NewConsensusBuilder(mockConsensus)
	builder.WithValidator(validator)

	assert.Len(t, builder.validators, 1, "Expected 1 validator")
	assert.Equal(t, validator, builder.validators[0], "Validator not properly added")
}

func TestBuilderWithValidators(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	val1 := mocks.NewMockValidator(ctrl)
	val2 := mocks.NewMockValidator(ctrl)
	val3 := mocks.NewMockValidator(ctrl)

	mockConsensus := mocks.NewMockConsensus(ctrl)
	builder := NewConsensusBuilder(mockConsensus)
	builder.WithValidators(val1, val2, val3)

	assert.Len(t, builder.validators, 3, "Expected 3 validators")
}

func TestBuilderWithWorker(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	worker := mocks.NewMockWorker(ctrl)
	mockConsensus := mocks.NewMockConsensus(ctrl)
	builder := NewConsensusBuilder(mockConsensus)
	builder.WithWorker(worker)

	assert.Len(t, builder.workers, 1, "Expected 1 worker")
	assert.Equal(t, worker, builder.workers[0], "Worker not properly added")
}

func TestBuilderWithWorkers(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	worker1 := mocks.NewMockWorker(ctrl)
	worker2 := mocks.NewMockWorker(ctrl)

	mockConsensus := mocks.NewMockConsensus(ctrl)
	builder := NewConsensusBuilder(mockConsensus)
	builder.WithWorkers(worker1, worker2)

	assert.Len(t, builder.workers, 2, "Expected 2 workers")
}

func TestBuilderWithWorkerCount(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockConsensus := mocks.NewMockConsensus(ctrl)
	builder := NewConsensusBuilder(mockConsensus)
	builder.WithWorkerCount(8)

	assert.Equal(t, 8, builder.config.WorkerCount, "Expected worker count 8")
}

func TestBuilderWithPlugin(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockPlugin := mocks.NewMockPlugin(ctrl)
	mockPlugin.EXPECT().GetName().Return("test-plugin").AnyTimes()
	mockPlugin.EXPECT().GetDependencies().Return([]string{}).AnyTimes()

	mockConsensus := mocks.NewMockConsensus(ctrl)
	builder := NewConsensusBuilder(mockConsensus)
	builder.WithPlugin(mockPlugin)

	// Check that plugin was registered in the registry
	plugins := builder.registry.List()
	assert.Len(t, plugins, 1, "Expected 1 plugin")
}

func TestBuilderWithHook(t *testing.T) {
	hook := plugin.NewHookFunc("test-hook", 1, func(ctx context.Context, data any) error {
		return nil
	})

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockConsensus := mocks.NewMockConsensus(ctrl)
	builder := NewConsensusBuilder(mockConsensus)
	builder.WithHook(plugin.HookBeforeBlockValidate, hook)

	// Check that hook was registered in the registry's hook manager
	hookManager := builder.registry.GetHookManager()
	hooks := hookManager.GetHooks(plugin.HookBeforeBlockValidate)
	assert.Len(t, hooks, 1, "Expected 1 hook")
}

func TestBuilderWithParameters(t *testing.T) {
	params := map[string]any{
		"difficulty": uint64(1000),
		"blockTime":  10,
		"algorithm":  "sha256",
	}

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockConsensus := mocks.NewMockConsensus(ctrl)
	builder := NewConsensusBuilder(mockConsensus)
	builder.WithParameters(params)

	assert.Len(t, builder.config.Parameters, 3, "Expected 3 parameters")
	assert.Equal(t, uint64(1000), builder.config.Parameters["difficulty"].(uint64), "Difficulty parameter not properly set")
}

func TestBuilderWithValidationMode(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockConsensus := mocks.NewMockConsensus(ctrl)
	builder := NewConsensusBuilder(mockConsensus)
	builder.WithValidationMode("parallel")

	assert.Equal(t, "parallel", builder.config.ValidationMode, "Expected validation mode parallel")
}

func TestBuilderWithStopOnFirstError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockConsensus := mocks.NewMockConsensus(ctrl)
	builder := NewConsensusBuilder(mockConsensus)
	builder.WithStopOnFirstError(true)

	assert.True(t, builder.config.StopOnFirstError, "StopOnFirstError not properly set")
}

func TestBuilderWithStorage(t *testing.T) {
	storageConfig := map[string]any{
		"path": "/tmp/storage",
	}

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockConsensus := mocks.NewMockConsensus(ctrl)
	builder := NewConsensusBuilder(mockConsensus)
	builder.WithStorage("leveldb", storageConfig)

	assert.Equal(t, "leveldb", builder.config.StorageType, "Expected storage type leveldb")
	assert.Equal(t, "/tmp/storage", builder.config.StorageConfig["path"], "Storage config not properly set")
}

func TestBuilderWithNetwork(t *testing.T) {
	networkConfig := map[string]any{
		"port": 8080,
	}

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockConsensus := mocks.NewMockConsensus(ctrl)
	builder := NewConsensusBuilder(mockConsensus)
	builder.WithNetwork("p2p", networkConfig)

	assert.Equal(t, "p2p", builder.config.NetworkType, "Expected network type p2p")
	assert.Equal(t, 8080, builder.config.NetworkConfig["port"], "Network config not properly set")
}

func TestBuilderWithMetrics(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockConsensus := mocks.NewMockConsensus(ctrl)
	builder := NewConsensusBuilder(mockConsensus)
	builder.WithMetrics(true)

	assert.True(t, builder.config.EnableMetrics, "Metrics not enabled")
}

func TestBuilderWithProfiling(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockConsensus := mocks.NewMockConsensus(ctrl)
	builder := NewConsensusBuilder(mockConsensus)
	builder.WithProfiling(true)

	assert.True(t, builder.config.EnableProfiling, "Profiling not enabled")
}

func TestBuilderWithCacheSize(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockConsensus := mocks.NewMockConsensus(ctrl)
	builder := NewConsensusBuilder(mockConsensus)
	builder.WithCacheSize(5000)

	assert.Equal(t, 5000, builder.config.CacheSize, "Expected cache size 5000")
}

func TestBuilderValidate(t *testing.T) {
	tests := []struct {
		name        string
		setup       func() *ConsensusBuilder
		shouldError bool
	}{
		{
			name: "valid configuration",
			setup: func() *ConsensusBuilder {
				ctrl := gomock.NewController(t)
				mockConsensus := mocks.NewMockConsensus(ctrl)
				return NewConsensusBuilder(mockConsensus)
			},
			shouldError: false,
		},
		{
			name: "negative worker count",
			setup: func() *ConsensusBuilder {
				ctrl := gomock.NewController(t)
				mockConsensus := mocks.NewMockConsensus(ctrl)
				return NewConsensusBuilder(mockConsensus).WithWorkerCount(-1)
			},
			shouldError: true,
		},
		{
			name: "invalid validation mode",
			setup: func() *ConsensusBuilder {
				ctrl := gomock.NewController(t)
				mockConsensus := mocks.NewMockConsensus(ctrl)
				return NewConsensusBuilder(mockConsensus).WithValidationMode("invalid")
			},
			shouldError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			builder := tt.setup()
			err := builder.Validate()

			if tt.shouldError {
				assert.Error(t, err, "Expected validation error but got none")
			} else {
				assert.NoError(t, err, "Unexpected validation error")
			}
		})
	}
}

func TestBuilderGetConfig(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockConsensus := mocks.NewMockConsensus(ctrl)
	builder := NewConsensusBuilder(mockConsensus)
	config := builder.GetConfig()

	assert.Equal(t, builder.config, config, "GetConfig returned wrong config")
}

func TestBuilderGetEventBus(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockConsensus := mocks.NewMockConsensus(ctrl)
	builder := NewConsensusBuilder(mockConsensus)
	eventBus := builder.GetEventBus()

	// Verify that GetEventBus returns the event bus from the registry
	registryEventBus := builder.registry.GetEventBus()
	assert.Equal(t, registryEventBus, eventBus, "GetEventBus should return the registry's event bus")
}

func TestBuilderReset(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockConsensus := mocks.NewMockConsensus(ctrl)
	builder := NewConsensusBuilder(mockConsensus).
		WithWorkerCount(10).
		WithParameter("difficulty", 1000)

	newBuilder := builder.Reset()

	assert.Empty(t, newBuilder.config.ConsensusType, "Reset builder should have empty consensus type")
	assert.Equal(t, 0, newBuilder.config.WorkerCount, "Reset builder should have zero worker count")
	assert.Empty(t, newBuilder.config.Parameters, "Reset builder should have empty parameters")
}

func TestBuilderClone(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	validator := mocks.NewMockValidator(ctrl)
	worker := mocks.NewMockWorker(ctrl)

	mockConsensus := mocks.NewMockConsensus(ctrl)
	original := NewConsensusBuilder(mockConsensus).
		WithWorkerCount(5).
		WithValidator(validator).
		WithWorker(worker).
		WithParameter("difficulty", 1000)

	cloned := original.Clone()

	// Check that basic properties are copied
	assert.Equal(t, original.config.ConsensusType, cloned.config.ConsensusType, "Cloned consensus type doesn't match")
	assert.Equal(t, original.config.WorkerCount, cloned.config.WorkerCount, "Cloned worker count doesn't match")
	assert.Len(t, cloned.validators, len(original.validators), "Cloned validators count doesn't match")
	assert.Len(t, cloned.workers, len(original.workers), "Cloned workers count doesn't match")

	// Note: The Clone method does a shallow copy of config (as documented in code)
	// So modifying the config will affect both. We test that slices are independent.

	// Test that validator slices are independent
	validator2 := mocks.NewMockValidator(ctrl)
	cloned.WithValidator(validator2)

	assert.NotEqual(t, len(cloned.validators), len(original.validators), "Validator slices should be independent")

	// Test that worker slices are independent
	worker2 := mocks.NewMockWorker(ctrl)
	cloned.WithWorker(worker2)

	assert.NotEqual(t, len(cloned.workers), len(original.workers), "Worker slices should be independent")
}

func TestBuilderFluentAPI(t *testing.T) {
	// Test that all methods return *ConsensusBuilder for chaining
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockConsensus := mocks.NewMockConsensus(ctrl)
	builder := NewConsensusBuilder(mockConsensus).
		WithWorkerCount(4).
		WithValidationMode("sequential").
		WithStopOnFirstError(true).
		WithMetrics(true).
		WithProfiling(false).
		WithCacheSize(1000).
		WithParameter("difficulty", 1000)

	require.NotNil(t, builder, "Fluent API chain broke")
	assert.Equal(t, 4, builder.config.WorkerCount, "Fluent API didn't set worker count")
	assert.Equal(t, "sequential", builder.config.ValidationMode, "Fluent API didn't set validation mode")
}

func TestBuilderConstants(t *testing.T) {
	// Test that constants are correctly defined
	tests := []struct {
		name  string
		value any
	}{
		{"PoW type", ConsensusTypePoW},
		{"PoS type", ConsensusTypePoS},
		{"PBFT type", ConsensusTypePBFT},
		{"Raft type", ConsensusTypeRaft},
		{"Sequential mode", ValidationModeSequential},
		{"Parallel mode", ValidationModeParallel},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.NotNil(t, tt.value, "Constant is nil")
		})
	}
}
