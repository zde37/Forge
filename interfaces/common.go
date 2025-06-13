package interfaces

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
	Keys        int64 `json:"keys"`
	Size        int64 `json:"size"`
	Reads       int64 `json:"reads"`
	Writes      int64 `json:"writes"`
	Deletes     int64 `json:"deletes"`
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
