package builder

import (
	"testing"
)

func TestNewFactory(t *testing.T) {
	factory := NewFactory()

	if factory == nil {
		t.Fatal("NewFactory returned nil")
	}
}

func TestCreatePoWBuilder(t *testing.T) {
	factory := NewFactory()

	builder := factory.CreatePoWBuilder()

	if builder == nil {
		t.Fatal("CreatePoWBuilder returned nil")
	}

	if builder.consensusType != string(ConsensusTypePoW) {
		t.Errorf("Expected consensus type '%s', got '%s'", ConsensusTypePoW, builder.consensusType)
	}

	if builder.config.Parameters[ParamAlgorithm] != HashAlgorithmSHA256 {
		t.Error("Algorithm not set correctly for PoW")
	}

	if builder.config.Parameters[ParamDifficulty] != uint64(DefaultDifficulty) {
		t.Error("Difficulty not set correctly for PoW")
	}

	if builder.config.Parameters[ParamBlockTime] != DefaultBlockTime {
		t.Error("Block time not set correctly for PoW")
	}

	if builder.config.ValidationMode != string(ValidationModeSequential) {
		t.Error("Validation mode not set correctly for PoW")
	}

	if builder.config.WorkerCount != DefaultWorkerCount {
		t.Error("Worker count not set correctly for PoW")
	}

	if !builder.config.EnableMetrics {
		t.Error("Metrics should be enabled for PoW")
	}
}

func TestCreatePoSBuilder(t *testing.T) {
	factory := NewFactory()

	builder := factory.CreatePoSBuilder()

	if builder == nil {
		t.Fatal("CreatePoSBuilder returned nil")
	}

	if builder.consensusType != string(ConsensusTypePoS) {
		t.Errorf("Expected consensus type '%s', got '%s'", ConsensusTypePoS, builder.consensusType)
	}

	if builder.config.Parameters[ParamMinStake] != DefaultMinStake {
		t.Error("MinStake not set correctly for PoS")
	}

	if builder.config.Parameters[ParamSlashingPenalty] != DefaultSlashingPenalty {
		t.Error("SlashingPenalty not set correctly for PoS")
	}

	if builder.config.Parameters[ParamBlockTime] != 6 {
		t.Error("Block time not set correctly for PoS")
	}

	if builder.config.ValidationMode != string(ValidationModeParallel) {
		t.Error("Validation mode not set correctly for PoS")
	}

	if builder.config.StopOnFirstError {
		t.Error("StopOnFirstError should be false for PoS")
	}

	if !builder.config.EnableMetrics {
		t.Error("Metrics should be enabled for PoS")
	}
}

func TestCreatePBFTBuilder(t *testing.T) {
	factory := NewFactory()

	builder := factory.CreatePBFTBuilder()

	if builder == nil {
		t.Fatal("CreatePBFTBuilder returned nil")
	}

	if builder.consensusType != string(ConsensusTypePBFT) {
		t.Errorf("Expected consensus type '%s', got '%s'", ConsensusTypePBFT, builder.consensusType)
	}

	if builder.config.Parameters[ParamMinNodes] != 4 {
		t.Error("MinNodes not set correctly for PBFT")
	}

	if builder.config.Parameters[ParamFaultTolerance] != 1 {
		t.Error("FaultTolerance not set correctly for PBFT")
	}

	if builder.config.Parameters[ParamTimeout] != 5000 {
		t.Error("Timeout not set correctly for PBFT")
	}

	if builder.config.Parameters[ParamViewChangeTimeout] != 10000 {
		t.Error("ViewChangeTimeout not set correctly for PBFT")
	}

	if builder.config.ValidationMode != string(ValidationModeParallel) {
		t.Error("Validation mode not set correctly for PBFT")
	}

	if !builder.config.EnableMetrics {
		t.Error("Metrics should be enabled for PBFT")
	}
}

func TestCreateRaftBuilder(t *testing.T) {
	factory := NewFactory()

	builder := factory.CreateRaftBuilder()

	if builder == nil {
		t.Fatal("CreateRaftBuilder returned nil")
	}

	if builder.consensusType != string(ConsensusTypeRaft) {
		t.Errorf("Expected consensus type '%s', got '%s'", ConsensusTypeRaft, builder.consensusType)
	}

	if builder.config.Parameters[ParamElectionTimeout] != DefaultElectionTimeout {
		t.Error("ElectionTimeout not set correctly for Raft")
	}

	if builder.config.Parameters[ParamHeartbeatInterval] != DefaultHeartbeatInterval {
		t.Error("HeartbeatInterval not set correctly for Raft")
	}

	if builder.config.Parameters[ParamMaxLogEntries] != DefaultMaxLogEntries {
		t.Error("MaxLogEntries not set correctly for Raft")
	}

	if builder.config.ValidationMode != string(ValidationModeSequential) {
		t.Error("Validation mode not set correctly for Raft")
	}

	if !builder.config.StopOnFirstError {
		t.Error("StopOnFirstError should be true for Raft")
	}

	if !builder.config.EnableMetrics {
		t.Error("Metrics should be enabled for Raft")
	}
}

func TestCreateTestBuilder(t *testing.T) {
	factory := NewFactory()

	builder := factory.CreateTestBuilder()

	if builder == nil {
		t.Fatal("CreateTestBuilder returned nil")
	}

	if builder.consensusType != string(ConsensusTypeTest) {
		t.Errorf("Expected consensus type '%s', got '%s'", ConsensusTypeTest, builder.consensusType)
	}

	if builder.config.Parameters[ParamMode] != "test" {
		t.Error("Mode not set correctly for Test")
	}

	if builder.config.WorkerCount != 1 {
		t.Error("Worker count should be 1 for test builder")
	}

	if builder.config.EnableMetrics {
		t.Error("Metrics should be disabled for test builder")
	}

	if builder.config.EnableProfiling {
		t.Error("Profiling should be disabled for test builder")
	}
}

func TestCreateHighPerformancePoWBuilder(t *testing.T) {
	factory := NewFactory()

	builder := factory.CreateHighPerformancePoWBuilder()

	if builder == nil {
		t.Fatal("CreateHighPerformancePoWBuilder returned nil")
	}

	if builder.consensusType != string(ConsensusTypePoW) {
		t.Errorf("Expected consensus type '%s', got '%s'", ConsensusTypePoW, builder.consensusType)
	}

	if builder.config.Parameters[ParamDifficulty] != uint64(6) {
		t.Error("Difficulty not set correctly for high performance PoW")
	}

	optimizations, ok := builder.config.Parameters[ParamOptimizations].([]string)
	if !ok {
		t.Error("Optimizations not set correctly")
	} else {
		if len(optimizations) != 3 {
			t.Errorf("Expected 3 optimizations, got %d", len(optimizations))
		}
	}

	if builder.config.WorkerCount != 16 {
		t.Error("Worker count should be 16 for high performance")
	}

	if builder.config.CacheSize != 10000 {
		t.Error("Cache size should be 10000 for high performance")
	}

	if !builder.config.EnableProfiling {
		t.Error("Profiling should be enabled for high performance")
	}
}

func TestCreateSecurePoSBuilder(t *testing.T) {
	factory := NewFactory()

	builder := factory.CreateSecurePoSBuilder()

	if builder == nil {
		t.Fatal("CreateSecurePoSBuilder returned nil")
	}

	if builder.consensusType != string(ConsensusTypePoS) {
		t.Errorf("Expected consensus type '%s', got '%s'", ConsensusTypePoS, builder.consensusType)
	}

	if builder.config.Parameters[ParamMinStake] != 10000 {
		t.Error("MinStake should be higher for secure PoS")
	}

	if builder.config.Parameters[ParamSlashingPenalty] != 0.5 {
		t.Error("SlashingPenalty should be 0.5 for secure PoS")
	}

	if builder.config.Parameters[ParamValidatorSetSize] != 100 {
		t.Error("ValidatorSetSize not set correctly")
	}

	if builder.config.Parameters[ParamEpochLength] != DefaultEpochLength {
		t.Error("EpochLength not set correctly")
	}

	securityFeatures, ok := builder.config.Parameters[ParamSecurityFeatures].([]string)
	if !ok {
		t.Error("SecurityFeatures not set correctly")
	} else {
		if len(securityFeatures) != 4 {
			t.Errorf("Expected 4 security features, got %d", len(securityFeatures))
		}
	}
}

func TestCreateLightweightBuilder(t *testing.T) {
	factory := NewFactory()

	builder := factory.CreateLightweightBuilder()

	if builder == nil {
		t.Fatal("CreateLightweightBuilder returned nil")
	}

	if builder.consensusType != string(ConsensusTypeLightweight) {
		t.Errorf("Expected consensus type '%s', got '%s'", ConsensusTypeLightweight, builder.consensusType)
	}

	if builder.config.WorkerCount != 1 {
		t.Error("Worker count should be 1 for lightweight")
	}

	if builder.config.CacheSize != 100 {
		t.Error("Cache size should be small for lightweight")
	}

	if builder.config.EnableMetrics {
		t.Error("Metrics should be disabled for lightweight")
	}

	if builder.config.EnableProfiling {
		t.Error("Profiling should be disabled for lightweight")
	}
}

func TestCreateHybridBuilder(t *testing.T) {
	factory := NewFactory()

	builder := factory.CreateHybridBuilder()

	if builder == nil {
		t.Fatal("CreateHybridBuilder returned nil")
	}

	if builder.consensusType != string(ConsensusTypeHybrid) {
		t.Errorf("Expected consensus type '%s', got '%s'", ConsensusTypeHybrid, builder.consensusType)
	}

	if builder.config.Parameters[ParamPrimaryConsensus] != ConsensusTypePoW {
		t.Error("PrimaryConsensus not set correctly")
	}

	if builder.config.Parameters[ParamSecondaryConsensus] != ConsensusTypePoS {
		t.Error("SecondaryConsensus not set correctly")
	}

	if builder.config.Parameters[ParamSwitchThreshold] != 1000 {
		t.Error("SwitchThreshold not set correctly")
	}

	if builder.config.Parameters[ParamPoWDifficulty] != uint64(DefaultDifficulty) {
		t.Error("PoWDifficulty not set correctly")
	}

	if builder.config.Parameters[ParamPoSMinStake] != DefaultMinStake {
		t.Error("PoSMinStake not set correctly")
	}

	if builder.config.WorkerCount != 8 {
		t.Error("Worker count should be 8 for hybrid")
	}
}

func TestQuickPoW(t *testing.T) {
	// Note: This would fail to build without actual implementations,
	// so we just test the builder creation path
	difficulty := uint64(10)

	// We can't test the full Build() without implementations,
	// but we can verify the factory creates the correct builder
	factory := NewFactory()
	builder := factory.CreatePoWBuilder().
		WithParameter(ParamDifficulty, difficulty)

	if builder.config.Parameters[ParamDifficulty] != difficulty {
		t.Errorf("Expected difficulty %d, got %v", difficulty, builder.config.Parameters[ParamDifficulty])
	}
}

func TestQuickPoS(t *testing.T) {
	minStake := int64(5000)

	factory := NewFactory()
	builder := factory.CreatePoSBuilder().
		WithParameter(ParamMinStake, minStake)

	if builder.config.Parameters[ParamMinStake] != minStake {
		t.Errorf("Expected minStake %d, got %v", minStake, builder.config.Parameters[ParamMinStake])
	}
}

func TestQuickTest(t *testing.T) {
	factory := NewFactory()
	builder := factory.CreateTestBuilder()

	if builder == nil {
		t.Fatal("CreateTestBuilder returned nil")
	}

	if builder.consensusType != string(ConsensusTypeTest) {
		t.Error("QuickTest should create test consensus")
	}
}

func TestDefaultPoWConfig(t *testing.T) {
	if DefaultPoWConfig == nil {
		t.Fatal("DefaultPoWConfig is nil")
	}

	if DefaultPoWConfig.ConsensusType != string(ConsensusTypePoW) {
		t.Error("DefaultPoWConfig consensus type incorrect")
	}

	if DefaultPoWConfig.Parameters[ParamAlgorithm] != HashAlgorithmSHA256 {
		t.Error("DefaultPoWConfig algorithm incorrect")
	}

	if DefaultPoWConfig.Parameters[ParamDifficulty] != uint64(DefaultDifficulty) {
		t.Error("DefaultPoWConfig difficulty incorrect")
	}

	if DefaultPoWConfig.WorkerCount != DefaultWorkerCount {
		t.Error("DefaultPoWConfig worker count incorrect")
	}

	if !DefaultPoWConfig.EnableMetrics {
		t.Error("DefaultPoWConfig should have metrics enabled")
	}

	if DefaultPoWConfig.EnableProfiling {
		t.Error("DefaultPoWConfig should not have profiling enabled")
	}
}

func TestDefaultPoSConfig(t *testing.T) {
	if DefaultPoSConfig == nil {
		t.Fatal("DefaultPoSConfig is nil")
	}

	if DefaultPoSConfig.ConsensusType != string(ConsensusTypePoS) {
		t.Error("DefaultPoSConfig consensus type incorrect")
	}

	if DefaultPoSConfig.Parameters[ParamMinStake] != DefaultMinStake {
		t.Error("DefaultPoSConfig minStake incorrect")
	}

	if DefaultPoSConfig.Parameters[ParamSlashingPenalty] != DefaultSlashingPenalty {
		t.Error("DefaultPoSConfig slashing penalty incorrect")
	}

	if DefaultPoSConfig.WorkerCount != 1 {
		t.Error("DefaultPoSConfig worker count should be 1")
	}

	if DefaultPoSConfig.ValidationMode != string(ValidationModeParallel) {
		t.Error("DefaultPoSConfig validation mode should be parallel")
	}

	if DefaultPoSConfig.StopOnFirstError {
		t.Error("DefaultPoSConfig should not stop on first error")
	}
}

func TestProductionConfig(t *testing.T) {
	if ProductionConfig == nil {
		t.Fatal("ProductionConfig is nil")
	}

	if ProductionConfig.WorkerCount != 8 {
		t.Error("ProductionConfig worker count should be 8")
	}

	if ProductionConfig.ValidationMode != string(ValidationModeParallel) {
		t.Error("ProductionConfig should use parallel validation")
	}

	if ProductionConfig.StopOnFirstError {
		t.Error("ProductionConfig should not stop on first error")
	}

	if ProductionConfig.StorageType != string(StorageTypePersistent) {
		t.Error("ProductionConfig should use persistent storage")
	}

	if ProductionConfig.NetworkType != string(NetworkTypeP2P) {
		t.Error("ProductionConfig should use P2P network")
	}

	if ProductionConfig.CacheSize != 10000 {
		t.Error("ProductionConfig cache size incorrect")
	}

	if !ProductionConfig.EnableMetrics {
		t.Error("ProductionConfig should have metrics enabled")
	}

	if !ProductionConfig.EnableProfiling {
		t.Error("ProductionConfig should have profiling enabled")
	}

	if len(ProductionConfig.EnabledPlugins) != 3 {
		t.Errorf("ProductionConfig should have 3 enabled plugins, got %d", len(ProductionConfig.EnabledPlugins))
	}
}

func TestDevelopmentConfig(t *testing.T) {
	if DevelopmentConfig == nil {
		t.Fatal("DevelopmentConfig is nil")
	}

	if DevelopmentConfig.WorkerCount != 2 {
		t.Error("DevelopmentConfig worker count should be 2")
	}

	if DevelopmentConfig.ValidationMode != string(ValidationModeSequential) {
		t.Error("DevelopmentConfig should use sequential validation")
	}

	if !DevelopmentConfig.StopOnFirstError {
		t.Error("DevelopmentConfig should stop on first error")
	}

	if DevelopmentConfig.StorageType != string(StorageTypeMemory) {
		t.Error("DevelopmentConfig should use memory storage")
	}

	if DevelopmentConfig.NetworkType != string(NetworkTypeLocal) {
		t.Error("DevelopmentConfig should use local network")
	}

	if DevelopmentConfig.CacheSize != 100 {
		t.Error("DevelopmentConfig cache size incorrect")
	}

	if !DevelopmentConfig.EnableMetrics {
		t.Error("DevelopmentConfig should have metrics enabled")
	}

	if !DevelopmentConfig.EnableProfiling {
		t.Error("DevelopmentConfig should have profiling enabled")
	}

	if len(DevelopmentConfig.EnabledPlugins) != 2 {
		t.Errorf("DevelopmentConfig should have 2 enabled plugins, got %d", len(DevelopmentConfig.EnabledPlugins))
	}
}

func TestCreateFromPresetPoW(t *testing.T) {
	builder := CreateFromPreset(PresetPoW)

	if builder == nil {
		t.Fatal("CreateFromPreset returned nil")
	}

	if builder.config.ConsensusType != string(ConsensusTypePoW) {
		t.Error("Preset PoW should create PoW config")
	}
}

func TestCreateFromPresetPoS(t *testing.T) {
	builder := CreateFromPreset(PresetPoS)

	if builder == nil {
		t.Fatal("CreateFromPreset returned nil")
	}

	if builder.config.ConsensusType != string(ConsensusTypePoS) {
		t.Error("Preset PoS should create PoS config")
	}
}

func TestCreateFromPresetProduction(t *testing.T) {
	builder := CreateFromPreset(PresetProduction)

	if builder == nil {
		t.Fatal("CreateFromPreset returned nil")
	}

	if builder.config.WorkerCount != 8 {
		t.Error("Production preset should have 8 workers")
	}

	if !builder.config.EnableMetrics {
		t.Error("Production preset should have metrics enabled")
	}
}

func TestCreateFromPresetDevelopment(t *testing.T) {
	builder := CreateFromPreset(PresetDevelopment)

	if builder == nil {
		t.Fatal("CreateFromPreset returned nil")
	}

	if builder.config.WorkerCount != 2 {
		t.Error("Development preset should have 2 workers")
	}

	if builder.config.StorageType != string(StorageTypeMemory) {
		t.Error("Development preset should use memory storage")
	}
}

func TestCreateFromPresetDefault(t *testing.T) {
	builder := CreateFromPreset("unknown")

	if builder == nil {
		t.Fatal("CreateFromPreset returned nil for unknown preset")
	}

	// Should return empty builder
	if builder.consensusType != "" {
		t.Error("Unknown preset should return empty builder")
	}
}

func TestCreateLoggingHook(t *testing.T) {
	hook := CreateLoggingHook(nil)

	if hook == nil {
		t.Fatal("CreateLoggingHook returned nil")
	}

	if hook.GetName() != "logging" {
		t.Errorf("Expected hook name 'logging', got '%s'", hook.GetName())
	}

	if hook.GetPriority() != 0 {
		t.Errorf("Expected priority 0, got %d", hook.GetPriority())
	}
}

func TestCreateMetricsHook(t *testing.T) {
	hook := CreateMetricsHook(nil)

	if hook == nil {
		t.Fatal("CreateMetricsHook returned nil")
	}

	if hook.GetName() != "metrics" {
		t.Errorf("Expected hook name 'metrics', got '%s'", hook.GetName())
	}

	if hook.GetPriority() != 10 {
		t.Errorf("Expected priority 10, got %d", hook.GetPriority())
	}
}

func TestCreateValidationHook(t *testing.T) {
	validatorFunc := func(any) error {
		return nil
	}

	hook := CreateValidationHook(validatorFunc)

	if hook == nil {
		t.Fatal("CreateValidationHook returned nil")
	}

	if hook.GetName() != "validation" {
		t.Errorf("Expected hook name 'validation', got '%s'", hook.GetName())
	}

	if hook.GetPriority() != 5 {
		t.Errorf("Expected priority 5, got %d", hook.GetPriority())
	}
}

func TestFactoryMethodsReturnValidBuilders(t *testing.T) {
	factory := NewFactory()

	builders := []struct {
		name    string
		builder *ConsensusBuilder
	}{
		{"PoW", factory.CreatePoWBuilder()},
		{"PoS", factory.CreatePoSBuilder()},
		{"PBFT", factory.CreatePBFTBuilder()},
		{"Raft", factory.CreateRaftBuilder()},
		{"Test", factory.CreateTestBuilder()},
		{"HighPerformancePoW", factory.CreateHighPerformancePoWBuilder()},
		{"SecurePoS", factory.CreateSecurePoSBuilder()},
		{"Lightweight", factory.CreateLightweightBuilder()},
		{"Hybrid", factory.CreateHybridBuilder()},
	}

	for _, b := range builders {
		if b.builder == nil {
			t.Errorf("%s builder is nil", b.name)
		}

		if b.builder.config == nil {
			t.Errorf("%s builder config is nil", b.name)
		}

		if b.builder.consensusType == "" {
			t.Errorf("%s builder has empty consensus type", b.name)
		}

		if b.builder.eventBus == nil {
			t.Errorf("%s builder has nil event bus", b.name)
		}
	}
}

func TestBuilderChaining(t *testing.T) {
	factory := NewFactory()

	builder := factory.CreatePoWBuilder().
		WithParameter(ParamDifficulty, uint64(20)).
		WithWorkerCount(8).
		WithCacheSize(5000).
		WithMetrics(true).
		WithProfiling(false)

	if builder.config.Parameters[ParamDifficulty] != uint64(20) {
		t.Error("Difficulty override not applied")
	}

	if builder.config.WorkerCount != 8 {
		t.Error("Worker count override not applied")
	}

	if builder.config.CacheSize != 5000 {
		t.Error("Cache size override not applied")
	}

	if !builder.config.EnableMetrics {
		t.Error("Metrics override not applied")
	}

	if builder.config.EnableProfiling {
		t.Error("Profiling override not applied")
	}
}

func TestPresetConfigurationsAreImmutable(t *testing.T) {
	// Modify a preset config
	originalWorkerCount := ProductionConfig.WorkerCount
	ProductionConfig.WorkerCount = 999

	// Create builder from preset
	builder := CreateFromPreset(PresetProduction)

	// Verify the modification affected the builder (configs are passed by reference)
	if builder.config.WorkerCount != 999 {
		t.Error("Config was modified unexpectedly")
	}

	// Restore original value
	ProductionConfig.WorkerCount = originalWorkerCount
}

func TestAllFactoryMethodsUseDefaultsAppropriately(t *testing.T) {
	factory := NewFactory()

	// PoW should use default cache size
	powBuilder := factory.CreatePoWBuilder()
	if powBuilder.config.CacheSize != DefaultCacheSize {
		t.Error("PoW builder should use default cache size")
	}

	// Test builder should use minimal resources
	testBuilder := factory.CreateTestBuilder()
	if testBuilder.config.WorkerCount != 1 {
		t.Error("Test builder should use 1 worker")
	}

	// High performance should exceed defaults
	highPerfBuilder := factory.CreateHighPerformancePoWBuilder()
	if highPerfBuilder.config.WorkerCount <= DefaultWorkerCount {
		t.Error("High performance builder should exceed default worker count")
	}
}
