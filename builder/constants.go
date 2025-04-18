package builder

// ConsensusType represents the type of consensus mechanism
type ConsensusType string

const (
	// Core consensus types
	ConsensusTypePoW    ConsensusType = "pow"    // Proof of Work
	ConsensusTypePoS    ConsensusType = "pos"    // Proof of Stake
	ConsensusTypePBFT   ConsensusType = "pbft"   // Practical Byzantine Fault Tolerance
	ConsensusTypeRaft   ConsensusType = "raft"   // Raft consensus
	ConsensusTypeCustom ConsensusType = "custom" // Custom consensus implementation

	// Extended consensus types
	ConsensusTypeDPoS       ConsensusType = "dpos"       // Delegated Proof of Stake
	ConsensusTypePoA        ConsensusType = "poa"        // Proof of Authority
	ConsensusTypePoET       ConsensusType = "poet"       // Proof of Elapsed Time
	ConsensusTypePoB        ConsensusType = "pob"        // Proof of Burn
	ConsensusTypePoC        ConsensusType = "poc"        // Proof of Capacity
	ConsensusTypeHybrid     ConsensusType = "hybrid"     // Hybrid consensus
	ConsensusTypeTendermint ConsensusType = "tendermint" // Tendermint consensus
	ConsensusTypeHotStuff   ConsensusType = "hotstuff"   // HotStuff consensus

	// Special types
	ConsensusTypeTest        ConsensusType = "test"        // Test consensus for testing
	ConsensusTypeLightweight ConsensusType = "lightweight" // Lightweight consensus for resource-constrained environments
)

// ValidationMode represents the validation execution mode
type ValidationMode string

const (
	ValidationModeSequential ValidationMode = "sequential" // Validators run one after another
	ValidationModeParallel   ValidationMode = "parallel"   // Validators run concurrently
)

// StorageType represents the type of storage backend
type StorageType string

const (
	StorageTypeMemory     StorageType = "memory"     // In-memory storage
	StorageTypePersistent StorageType = "persistent" // Persistent disk storage
	StorageTypeLevelDB    StorageType = "leveldb"    // LevelDB storage
	StorageTypeBadgerDB   StorageType = "badgerdb"   // BadgerDB storage
	StorageTypeRocksDB    StorageType = "rocksdb"    // RocksDB storage
	StorageTypeCustom     StorageType = "custom"     // Custom storage implementation
)

// NetworkType represents the type of network protocol
type NetworkType string

const (
	NetworkTypeP2P    NetworkType = "p2p"    // Peer-to-peer network
	NetworkTypeLocal  NetworkType = "local"  // Local/in-process network
	NetworkTypeMemory NetworkType = "memory" // In-memory network for testing
	NetworkTypeCustom NetworkType = "custom" // Custom network implementation
)

// WorkerType represents the type of worker implementation
type WorkerType string

const (
	WorkerTypeCPU         WorkerType = "cpu"         // CPU-based worker
	WorkerTypeGPU         WorkerType = "gpu"         // GPU-based worker
	WorkerTypeASIC        WorkerType = "asic"        // ASIC-based worker
	WorkerTypeFPGA        WorkerType = "fpga"        // FPGA-based worker
	WorkerTypeDistributed WorkerType = "distributed" // Distributed worker
	WorkerTypeCustom      WorkerType = "custom"      // Custom worker implementation
)

// HashAlgorithm represents the hash algorithm to use
type HashAlgorithm string

const (
	HashAlgorithmSHA256      HashAlgorithm = "sha256"      // SHA-256
	HashAlgorithmSHA3        HashAlgorithm = "sha3"        // SHA-3 (Keccak)
	HashAlgorithmBlake2b     HashAlgorithm = "blake2b"     // Blake2b
	HashAlgorithmBlake2s     HashAlgorithm = "blake2s"     // Blake2s
	HashAlgorithmBlake3      HashAlgorithm = "blake3"      // Blake3
	HashAlgorithmScrypt      HashAlgorithm = "scrypt"      // Scrypt
	HashAlgorithmArgon2      HashAlgorithm = "argon2"      // Argon2
	HashAlgorithmEthash      HashAlgorithm = "ethash"      // Ethash (Ethereum)
	HashAlgorithmRandomX     HashAlgorithm = "randomx"     // RandomX (Monero)
	HashAlgorithmCryptonight HashAlgorithm = "cryptonight" // Cryptonight
	HashAlgorithmCustom      HashAlgorithm = "custom"      // Custom hash algorithm
)

// PresetConfiguration represents predefined configuration presets
type PresetConfiguration string

const (
	PresetPoW         PresetConfiguration = "pow"         // Default PoW configuration
	PresetPoS         PresetConfiguration = "pos"         // Default PoS configuration
	PresetProduction  PresetConfiguration = "production"  // Production-ready configuration
	PresetDevelopment PresetConfiguration = "development" // Development configuration
	PresetTesting     PresetConfiguration = "testing"     // Testing configuration
	PresetBenchmark   PresetConfiguration = "benchmark"   // Benchmarking configuration
)

// Default configuration values
const (
	DefaultWorkerCount        = 4
	DefaultCacheSize          = 1000
	DefaultBlockTime          = 10 // seconds
	DefaultDifficulty         = 4
	DefaultMinStake           = 1000
	DefaultSlashingPenalty    = 0.1
	DefaultMaxPeers           = 50
	DefaultElectionTimeout    = 150 // milliseconds
	DefaultHeartbeatInterval  = 50  // milliseconds
	DefaultMaxLogEntries      = 10000
	DefaultEpochLength        = 100
	DefaultCheckpointInterval = 10
)

// Plugin types
const (
	PluginTypeMonitoring = "monitoring"
	PluginTypeAlerting   = "alerting"
	PluginTypeBackup     = "backup"
	PluginTypeDebug      = "debug"
	PluginTypeTrace      = "trace"
	PluginTypeMetrics    = "metrics"
	PluginTypeLogging    = "logging"
	PluginTypeSecurity   = "security"
)

// Error messages
const (
	ErrConsensusTypeNotSpecified   = "consensus type not specified"
	ErrInvalidWorkerCount          = "invalid worker count: %d"
	ErrInvalidValidationMode       = "invalid validation mode: %s"
	ErrUnsupportedConsensusType    = "unsupported consensus type: %s"
	ErrValidatorRegistrationFailed = "failed to register validator: %w"
	ErrWorkerRegistrationFailed    = "failed to register worker: %w"
	ErrPluginRegistrationFailed    = "failed to register plugin: %w"
	ErrBuildValidationFailed       = "validation failed: %w"
)

// Security feature flags
const (
	SecurityFeatureSlashing                  = "slashing"
	SecurityFeatureCheckpointing             = "checkpointing"
	SecurityFeatureFraudProofs               = "fraud_proofs"
	SecurityFeatureLongRangeAttackProtection = "long_range_attack_protection"
	SecurityFeatureDoubleSpendProtection     = "double_spend_protection"
	SecurityFeatureReplayProtection          = "replay_protection"
)

// Optimization flags
const (
	OptimizationSIMD     = "simd"
	OptimizationParallel = "parallel"
	OptimizationCache    = "cache"
	OptimizationGPU      = "gpu"
	OptimizationASM      = "asm"
)

// Parameter names for consensus configuration
const (
	// Common parameters
	ParamAlgorithm     = "algorithm"
	ParamDifficulty    = "difficulty"
	ParamBlockTime     = "blockTime"
	ParamMode          = "mode"
	ParamOptimizations = "optimizations"

	// PoS specific parameters
	ParamMinStake           = "minStake"
	ParamSlashingPenalty    = "slashingPenalty"
	ParamValidatorSetSize   = "validatorSetSize"
	ParamEpochLength        = "epochLength"
	ParamCheckpointInterval = "checkpointInterval"
	ParamSecurityFeatures   = "securityFeatures"

	// PBFT specific parameters
	ParamMinNodes          = "minNodes"
	ParamFaultTolerance    = "faultTolerance"
	ParamTimeout           = "timeout"
	ParamViewChangeTimeout = "viewChangeTimeout"

	// Raft specific parameters
	ParamElectionTimeout   = "electionTimeout"
	ParamHeartbeatInterval = "heartbeatInterval"
	ParamMaxLogEntries     = "maxLogEntries"

	// Hybrid consensus parameters
	ParamPrimaryConsensus   = "primaryConsensus"
	ParamSecondaryConsensus = "secondaryConsensus"
	ParamSwitchThreshold    = "switchThreshold"
	ParamPoWDifficulty      = "powDifficulty"
	ParamPoSMinStake        = "posMinStake"
)
