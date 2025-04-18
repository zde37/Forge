package interfaces

import (
	"context"
	"io"
)

// Logger defines the interface for logging
type Logger interface {
	Debug(msg string, args ...any)
	Info(msg string, args ...any)
	Warn(msg string, args ...any)
	Error(msg string, args ...any)
	Fatal(msg string, args ...any)
	WithField(key string, value any) Logger
	WithFields(fields map[string]any) Logger
}

// MetricsCollector defines the interface for collecting metrics
type MetricsCollector interface {
	// Counter metrics
	IncrementCounter(name string, value int64, tags ...string)

	// Gauge metrics
	SetGauge(name string, value float64, tags ...string)

	// Histogram metrics
	RecordHistogram(name string, value float64, tags ...string)

	// Timer metrics
	StartTimer(name string) func()

	// Get current metrics
	GetMetrics() map[string]any

	// Reset metrics
	Reset()
}

// KeyStore defines the interface for managing cryptographic keys
type KeyStore interface {
	// Key generation
	GenerateKey(algorithm string) ([]byte, error)

	// Key storage
	StoreKey(id string, key []byte) error
	GetKey(id string) ([]byte, error)
	DeleteKey(id string) error

	// Key listing
	ListKeys() ([]string, error)

	// Signing operations
	Sign(keyID string, data []byte) ([]byte, error)
	Verify(keyID string, data []byte, signature []byte) (bool, error)

	// Import/Export
	ImportKey(id string, key []byte, format string) error
	ExportKey(id string, format string) ([]byte, error)
}

// Storage defines the interface for data persistence
type Storage interface {
	// Basic operations
	Put(key []byte, value []byte) error
	Get(key []byte) ([]byte, error)
	Delete(key []byte) error
	Has(key []byte) (bool, error)

	// Batch operations
	BatchPut(items map[string][]byte) error
	BatchGet(keys [][]byte) (map[string][]byte, error)
	BatchDelete(keys [][]byte) error

	// Iterator
	NewIterator(prefix []byte) Iterator

	// Transaction support
	BeginTransaction() Transaction

	// Management
	Close() error
	Compact() error
	GetStats() StorageStats
}

// Iterator defines the interface for iterating over storage entries
type Iterator interface {
	Next() bool
	Key() []byte
	Value() []byte
	Error() error
	Release()
	Seek(key []byte) bool
}

// Transaction defines the interface for storage transactions
type Transaction interface {
	Put(key []byte, value []byte) error
	Get(key []byte) ([]byte, error)
	Delete(key []byte) error
	Commit() error
	Rollback() error
	Discard()
}

// StorageStats contains storage statistics
type StorageStats struct {
	Keys       int64  `json:"keys"`
	Size       int64  `json:"size"`
	Reads      int64  `json:"reads"`
	Writes     int64  `json:"writes"`
	Deletes    int64  `json:"deletes"`
	Compactions int64 `json:"compactions"`
}

// StateManager defines the interface for managing consensus state
type StateManager interface {
	// State operations
	GetState(key string) (any, error)
	SetState(key string, value any) error
	DeleteState(key string) error

	// Snapshot operations
	CreateSnapshot() (string, error)
	RestoreSnapshot(snapshotID string) error
	ListSnapshots() ([]string, error)
	DeleteSnapshot(snapshotID string) error

	// State transitions
	BeginStateTransition() StateTransition
	ApplyStateTransition(transition StateTransition) error

	// State validation
	ValidateState() error
	GetStateHash() ([]byte, error)
}

// StateTransition represents a state transition
type StateTransition interface {
	AddChange(key string, oldValue, newValue any)
	GetChanges() map[string]StateChange
	Validate() error
	Apply() error
	Rollback() error
}

// StateChange represents a single state change
type StateChange struct {
	Key      string `json:"key"`
	OldValue any    `json:"old_value"`
	NewValue any    `json:"new_value"`
	Applied  bool   `json:"applied"`
}

// NetworkInterface defines the interface for network communication
type NetworkInterface interface {
	// Connection management
	Connect(address string) error
	Disconnect(address string) error
	IsConnected(address string) bool
	GetPeers() []string

	// Message sending
	Send(peer string, message []byte) error
	Broadcast(message []byte) error

	// Message receiving
	Receive() ([]byte, string, error)
	Subscribe(topic string, handler func([]byte, string)) error
	Unsubscribe(topic string) error

	// Network info
	GetAddress() string
	GetNetworkID() string
	GetStats() NetworkStats
}

// NetworkStats contains network statistics
type NetworkStats struct {
	ConnectedPeers int64 `json:"connected_peers"`
	MessagesSent   int64 `json:"messages_sent"`
	MessagesRecv   int64 `json:"messages_recv"`
	BytesSent      int64 `json:"bytes_sent"`
	BytesRecv      int64 `json:"bytes_recv"`
	Errors         int64 `json:"errors"`
}

// Cache defines the interface for caching
type Cache interface {
	// Basic operations
	Get(key string) (any, bool)
	Set(key string, value any) error
	Delete(key string) error

	// Advanced operations
	GetWithExpiry(key string) (any, int64, bool)
	SetWithTTL(key string, value any, ttl int64) error

	// Bulk operations
	GetMulti(keys []string) map[string]any
	SetMulti(items map[string]any) error
	DeleteMulti(keys []string) error

	// Management
	Clear() error
	Size() int
	Keys() []string
	Stats() CacheStats
}

// CacheStats contains cache statistics
type CacheStats struct {
	Hits       int64   `json:"hits"`
	Misses     int64   `json:"misses"`
	Sets       int64   `json:"sets"`
	Deletes    int64   `json:"deletes"`
	Evictions  int64   `json:"evictions"`
	Size       int     `json:"size"`
	Capacity   int     `json:"capacity"`
	HitRate    float64 `json:"hit_rate"`
}

// EventEmitter defines the interface for event emission
type EventEmitter interface {
	Emit(event string, data any) error
	On(event string, handler func(any)) error
	Once(event string, handler func(any)) error
	Off(event string) error
	RemoveAllListeners() error
}

// Serializer defines the interface for serialization
type Serializer interface {
	Serialize(v any) ([]byte, error)
	Deserialize(data []byte, v any) error
	GetFormat() string
}

// Compressor defines the interface for compression
type Compressor interface {
	Compress(data []byte) ([]byte, error)
	Decompress(data []byte) ([]byte, error)
	GetAlgorithm() string
	GetCompressionRatio(original, compressed []byte) float64
}

// RateLimiter defines the interface for rate limiting
type RateLimiter interface {
	Allow() bool
	AllowN(n int) bool
	Wait(ctx context.Context) error
	WaitN(ctx context.Context, n int) error
	Reserve() Reservation
	ReserveN(n int) Reservation
	Burst() int
	Rate() float64
}

// Reservation represents a rate limiter reservation
type Reservation interface {
	OK() bool
	Delay() int64
	Cancel()
}

// Scheduler defines the interface for task scheduling
type Scheduler interface {
	Schedule(task func(), delay int64) (string, error)
	ScheduleRepeating(task func(), interval int64) (string, error)
	Cancel(taskID string) error
	CancelAll() error
	GetScheduledTasks() []string
	Start() error
	Stop() error
}

// HealthChecker defines the interface for health checking
type HealthChecker interface {
	Check(ctx context.Context) HealthCheckStatus
	RegisterCheck(name string, checker func() error)
	UnregisterCheck(name string)
	GetChecks() map[string]func() error
}

// HealthCheckStatus represents the health check status
type HealthCheckStatus struct {
	Status  HealthStatus            `json:"status"`
	Checks  map[string]CheckResult  `json:"checks"`
	Message string                  `json:"message,omitempty"`
}

// CheckResult represents a single health check result
type CheckResult struct {
	Status  HealthStatus `json:"status"`
	Message string       `json:"message,omitempty"`
	Error   error        `json:"error,omitempty"`
}

// Auditor defines the interface for audit logging
type Auditor interface {
	LogEvent(event AuditEvent) error
	GetEvents(filter AuditFilter) ([]AuditEvent, error)
	Clear() error
	Export(writer io.Writer, format string) error
}

// AuditEvent represents an auditable event
type AuditEvent struct {
	ID        string         `json:"id"`
	Timestamp int64          `json:"timestamp"`
	Type      string         `json:"type"`
	Actor     string         `json:"actor"`
	Action    string         `json:"action"`
	Target    string         `json:"target"`
	Result    string         `json:"result"`
	Metadata  map[string]any `json:"metadata,omitempty"`
}

// AuditFilter defines filters for querying audit events
type AuditFilter struct {
	StartTime int64    `json:"start_time,omitempty"`
	EndTime   int64    `json:"end_time,omitempty"`
	Types     []string `json:"types,omitempty"`
	Actors    []string `json:"actors,omitempty"`
	Actions   []string `json:"actions,omitempty"`
	Limit     int      `json:"limit,omitempty"`
}