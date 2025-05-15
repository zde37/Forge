package builder

import (
	"context"
	"testing"

	"github.com/zde37/forge/mocks"
	"github.com/zde37/forge/plugin"
	"go.uber.org/mock/gomock"
)

func TestNewConsensusBuilder(t *testing.T) {
	builder := NewConsensusBuilder()
	if builder == nil {
		t.Fatal("NewConsensusBuilder returned nil")
	}

	if builder.config == nil {
		t.Error("Builder config is nil")
	}

	if builder.config.Parameters == nil {
		t.Error("Builder parameters map is nil")
	}

	if builder.hooks == nil {
		t.Error("Builder hooks map is nil")
	}

	if builder.eventBus == nil {
		t.Error("Builder event bus is nil")
	}
}

func TestBuilderWithType(t *testing.T) {
	builder := NewConsensusBuilder()
	builder.WithType(ConsensusTypePoW)

	if builder.consensusType != string(ConsensusTypePoW) {
		t.Errorf("Expected consensus type %s, got %s", ConsensusTypePoW, builder.consensusType)
	}

	if builder.config.ConsensusType != string(ConsensusTypePoW) {
		t.Errorf("Expected config type %s, got %s", ConsensusTypePoW, builder.config.ConsensusType)
	}
}

func TestBuilderWithConfig(t *testing.T) {
	customConfig := &Config{
		ConsensusType: "custom",
		WorkerCount:   10,
		Parameters:    make(map[string]any),
	}

	builder := NewConsensusBuilder()
	builder.WithConfig(customConfig)

	if builder.config != customConfig {
		t.Error("Config not properly set")
	}

	if builder.consensusType != "custom" {
		t.Errorf("Expected consensus type %s, got %s", "custom", builder.consensusType)
	}
}

func TestBuilderWithValidator(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	validator := mocks.NewMockValidator(ctrl)
	builder := NewConsensusBuilder()
	builder.WithValidator(validator)

	if len(builder.validators) != 1 {
		t.Errorf("Expected 1 validator, got %d", len(builder.validators))
	}

	if builder.validators[0] != validator {
		t.Error("Validator not properly added")
	}
}

func TestBuilderWithValidators(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	val1 := mocks.NewMockValidator(ctrl)
	val2 := mocks.NewMockValidator(ctrl)
	val3 := mocks.NewMockValidator(ctrl)

	builder := NewConsensusBuilder()
	builder.WithValidators(val1, val2, val3)

	if len(builder.validators) != 3 {
		t.Errorf("Expected 3 validators, got %d", len(builder.validators))
	}
}

func TestBuilderWithWorker(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	worker := mocks.NewMockWorker(ctrl)
	builder := NewConsensusBuilder()
	builder.WithWorker(worker)

	if len(builder.workers) != 1 {
		t.Errorf("Expected 1 worker, got %d", len(builder.workers))
	}

	if builder.workers[0] != worker {
		t.Error("Worker not properly added")
	}
}

func TestBuilderWithWorkers(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	worker1 := mocks.NewMockWorker(ctrl)
	worker2 := mocks.NewMockWorker(ctrl)

	builder := NewConsensusBuilder()
	builder.WithWorkers(worker1, worker2)

	if len(builder.workers) != 2 {
		t.Errorf("Expected 2 workers, got %d", len(builder.workers))
	}
}

func TestBuilderWithWorkerCount(t *testing.T) {
	builder := NewConsensusBuilder()
	builder.WithWorkerCount(8)

	if builder.config.WorkerCount != 8 {
		t.Errorf("Expected worker count 8, got %d", builder.config.WorkerCount)
	}
}

func TestBuilderWithPlugin(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockPlugin := &mockPlugin{name: "test-plugin"}
	builder := NewConsensusBuilder()
	builder.WithPlugin(mockPlugin)

	if len(builder.plugins) != 1 {
		t.Errorf("Expected 1 plugin, got %d", len(builder.plugins))
	}
}

func TestBuilderWithHook(t *testing.T) {
	hook := plugin.NewHookFunc("test-hook", 1, func(ctx context.Context, data any) error {
		return nil
	})

	builder := NewConsensusBuilder()
	builder.WithHook(plugin.HookBeforeBlockValidate, hook)

	hooks := builder.hooks[plugin.HookBeforeBlockValidate]
	if len(hooks) != 1 {
		t.Errorf("Expected 1 hook, got %d", len(hooks))
	}
}

func TestBuilderWithParameter(t *testing.T) {
	builder := NewConsensusBuilder()
	builder.WithParameter("difficulty", uint64(1000))

	value, ok := builder.config.Parameters["difficulty"]
	if !ok {
		t.Error("Parameter not set")
	}

	if value.(uint64) != 1000 {
		t.Errorf("Expected difficulty 1000, got %v", value)
	}
}

func TestBuilderWithParameters(t *testing.T) {
	params := map[string]any{
		"difficulty": uint64(1000),
		"blockTime":  10,
		"algorithm":  "sha256",
	}

	builder := NewConsensusBuilder()
	builder.WithParameters(params)

	if len(builder.config.Parameters) != 3 {
		t.Errorf("Expected 3 parameters, got %d", len(builder.config.Parameters))
	}

	if builder.config.Parameters["difficulty"].(uint64) != 1000 {
		t.Error("Difficulty parameter not properly set")
	}
}

func TestBuilderWithValidationMode(t *testing.T) {
	builder := NewConsensusBuilder()
	builder.WithValidationMode("parallel")

	if builder.config.ValidationMode != "parallel" {
		t.Errorf("Expected validation mode parallel, got %s", builder.config.ValidationMode)
	}
}

func TestBuilderWithStopOnFirstError(t *testing.T) {
	builder := NewConsensusBuilder()
	builder.WithStopOnFirstError(true)

	if !builder.config.StopOnFirstError {
		t.Error("StopOnFirstError not properly set")
	}
}

func TestBuilderWithStorage(t *testing.T) {
	storageConfig := map[string]any{
		"path": "/tmp/storage",
	}

	builder := NewConsensusBuilder()
	builder.WithStorage("leveldb", storageConfig)

	if builder.config.StorageType != "leveldb" {
		t.Errorf("Expected storage type leveldb, got %s", builder.config.StorageType)
	}

	if builder.config.StorageConfig["path"] != "/tmp/storage" {
		t.Error("Storage config not properly set")
	}
}

func TestBuilderWithNetwork(t *testing.T) {
	networkConfig := map[string]any{
		"port": 8080,
	}

	builder := NewConsensusBuilder()
	builder.WithNetwork("p2p", networkConfig)

	if builder.config.NetworkType != "p2p" {
		t.Errorf("Expected network type p2p, got %s", builder.config.NetworkType)
	}

	if builder.config.NetworkConfig["port"] != 8080 {
		t.Error("Network config not properly set")
	}
}

func TestBuilderWithMetrics(t *testing.T) {
	builder := NewConsensusBuilder()
	builder.WithMetrics(true)

	if !builder.config.EnableMetrics {
		t.Error("Metrics not enabled")
	}
}

func TestBuilderWithProfiling(t *testing.T) {
	builder := NewConsensusBuilder()
	builder.WithProfiling(true)

	if !builder.config.EnableProfiling {
		t.Error("Profiling not enabled")
	}
}

func TestBuilderWithCacheSize(t *testing.T) {
	builder := NewConsensusBuilder()
	builder.WithCacheSize(5000)

	if builder.config.CacheSize != 5000 {
		t.Errorf("Expected cache size 5000, got %d", builder.config.CacheSize)
	}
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
				return NewConsensusBuilder().WithType(ConsensusTypePoW)
			},
			shouldError: false,
		},
		{
			name: "missing consensus type",
			setup: func() *ConsensusBuilder {
				return NewConsensusBuilder()
			},
			shouldError: true,
		},
		{
			name: "negative worker count",
			setup: func() *ConsensusBuilder {
				return NewConsensusBuilder().
					WithType(ConsensusTypePoW).
					WithWorkerCount(-1)
			},
			shouldError: true,
		},
		{
			name: "invalid validation mode",
			setup: func() *ConsensusBuilder {
				return NewConsensusBuilder().
					WithType(ConsensusTypePoW).
					WithValidationMode("invalid")
			},
			shouldError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			builder := tt.setup()
			err := builder.Validate()

			if tt.shouldError && err == nil {
				t.Error("Expected validation error but got none")
			}

			if !tt.shouldError && err != nil {
				t.Errorf("Unexpected validation error: %v", err)
			}
		})
	}
}

func TestBuilderGetConfig(t *testing.T) {
	builder := NewConsensusBuilder()
	config := builder.GetConfig()

	if config != builder.config {
		t.Error("GetConfig returned wrong config")
	}
}

func TestBuilderGetEventBus(t *testing.T) {
	builder := NewConsensusBuilder()
	eventBus := builder.GetEventBus()

	if eventBus != builder.eventBus {
		t.Error("GetEventBus returned wrong event bus")
	}
}

func TestBuilderReset(t *testing.T) {
	builder := NewConsensusBuilder().
		WithType(ConsensusTypePoW).
		WithWorkerCount(10).
		WithParameter("difficulty", 1000)

	newBuilder := builder.Reset()

	if newBuilder.consensusType != "" {
		t.Error("Reset builder should have empty consensus type")
	}

	if newBuilder.config.WorkerCount != 0 {
		t.Error("Reset builder should have zero worker count")
	}

	if len(newBuilder.config.Parameters) != 0 {
		t.Error("Reset builder should have empty parameters")
	}
}

func TestBuilderClone(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	validator := mocks.NewMockValidator(ctrl)
	worker := mocks.NewMockWorker(ctrl)

	original := NewConsensusBuilder().
		WithType(ConsensusTypePoW).
		WithWorkerCount(5).
		WithValidator(validator).
		WithWorker(worker).
		WithParameter("difficulty", 1000)

	cloned := original.Clone()

	// Check that basic properties are copied
	if cloned.consensusType != original.consensusType {
		t.Error("Cloned consensus type doesn't match")
	}

	if cloned.config.WorkerCount != original.config.WorkerCount {
		t.Error("Cloned worker count doesn't match")
	}

	if len(cloned.validators) != len(original.validators) {
		t.Error("Cloned validators count doesn't match")
	}

	if len(cloned.workers) != len(original.workers) {
		t.Error("Cloned workers count doesn't match")
	}

	// Note: The Clone method does a shallow copy of config (as documented in code)
	// So modifying the config will affect both. We test that slices are independent.

	// Test that validator slices are independent
	validator2 := mocks.NewMockValidator(ctrl)
	cloned.WithValidator(validator2)

	if len(cloned.validators) == len(original.validators) {
		t.Error("Validator slices should be independent")
	}

	// Test that worker slices are independent
	worker2 := mocks.NewMockWorker(ctrl)
	cloned.WithWorker(worker2)

	if len(cloned.workers) == len(original.workers) {
		t.Error("Worker slices should be independent")
	}
}

func TestBuilderFluentAPI(t *testing.T) {
	// Test that all methods return *ConsensusBuilder for chaining
	builder := NewConsensusBuilder().
		WithType(ConsensusTypePoW).
		WithWorkerCount(4).
		WithValidationMode("sequential").
		WithStopOnFirstError(true).
		WithMetrics(true).
		WithProfiling(false).
		WithCacheSize(1000).
		WithParameter("difficulty", 1000)

	if builder == nil {
		t.Fatal("Fluent API chain broke")
	}

	if builder.consensusType != string(ConsensusTypePoW) {
		t.Error("Fluent API didn't set consensus type")
	}

	if builder.config.WorkerCount != 4 {
		t.Error("Fluent API didn't set worker count")
	}

	if builder.config.ValidationMode != "sequential" {
		t.Error("Fluent API didn't set validation mode")
	}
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
			if tt.value == nil {
				t.Error("Constant is nil")
			}
		})
	}
}

// Mock plugin for testing
type mockPlugin struct {
	name         string
	version      string
	initialized  bool
	started      bool
	dependencies []string
	capabilities []plugin.Capability
	status       plugin.PluginStatus
}

func (p *mockPlugin) GetName() string                      { return p.name }
func (p *mockPlugin) GetVersion() string                   { return p.version }
func (p *mockPlugin) GetDependencies() []string            { return p.dependencies }
func (p *mockPlugin) GetCapabilities() []plugin.Capability { return p.capabilities }
func (p *mockPlugin) GetStatus() plugin.PluginStatus       { return p.status }

func (p *mockPlugin) Initialize(ctx context.Context, config map[string]any) error {
	p.initialized = true
	return nil
}

func (p *mockPlugin) Start(ctx context.Context) error {
	p.started = true
	return nil
}

func (p *mockPlugin) Stop() error {
	p.started = false
	return nil
}
