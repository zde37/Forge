package interfaces

import (
	"context"
	"time"
)

// Worker defines the interface for consensus workers.
// Workers perform the computational work required by the consensus mechanism:
// - Mining (finding nonces) in Proof of Work
// - Validating and proposing in Proof of Stake
// - Voting and consensus in PBFT/BFT systems
type Worker interface {
	// Start begins worker operations
	Start(ctx context.Context) error

	// Stop halts worker operations
	Stop() error

	// Process attempts to process a work package according to consensus rules
	Process(ctx context.Context, work WorkPackage) (WorkResult, error)

	// GetThroughput returns the current work throughput (e.g., hashes/sec for PoW)
	GetThroughput() float64

	// GetWorkerCount returns the number of concurrent workers/threads
	GetWorkerCount() int

	// SetWorkerCount adjusts the number of concurrent workers
	SetWorkerCount(count int) error

	// GetID returns the worker's unique identifier
	GetID() string

	// GetAddress returns the worker's reward address (if applicable)
	GetAddress() string

	// SetAddress sets the worker's reward address
	SetAddress(address string) error

	// GetMetrics returns worker performance metrics
	GetMetrics() WorkerMetrics

	// IsRunning checks if the worker is currently active
	IsRunning() bool

	// RegisterListener registers a listener for worker events
	RegisterListener(listener WorkerListener)

	// UnregisterListener removes a worker event listener
	UnregisterListener(listener WorkerListener)
}

// WorkPackage defines the work to be processed by consensus workers
type WorkPackage interface {
	// GetBlockTemplate returns the block template to process
	GetBlockTemplate() Block

	// GetTarget returns the target/threshold to meet (consensus-specific)
	GetTarget() []byte

	// GetDifficulty returns the difficulty value (consensus-specific)
	GetDifficulty() uint64

	// GetParameters returns consensus-specific parameters
	GetParameters() map[string]any

	// SetParameters sets consensus-specific parameters
	SetParameters(params map[string]any)

	// GetTimeout returns the processing timeout duration
	GetTimeout() time.Duration

	// GetJobID returns a unique identifier for this work
	GetJobID() string

	// GetCreatedAt returns when this work package was created
	GetCreatedAt() time.Time

	// IsStale checks if this work package is outdated
	IsStale() bool

	// Validate checks if the work package is valid
	Validate() error
}

// WorkResult represents the result of successful work processing
type WorkResult interface {
	// GetBlock returns the processed block
	GetBlock() Block

	// GetProof returns the consensus proof (nonce for PoW, signature for PoS, etc.)
	GetProof() []byte

	// GetMetadata returns result metadata (attempts, iterations, etc.)
	GetMetadata() map[string]any

	// GetDuration returns how long processing took
	GetDuration() time.Duration

	// GetThroughput returns the throughput achieved during processing
	GetThroughput() float64

	// GetWorkerID returns the ID of the worker who found the solution
	GetWorkerID() string

	// GetJobID returns the ID of the work package
	GetJobID() string

	// GetTimestamp returns when the solution was found
	GetTimestamp() time.Time

	// Verify checks if the result is valid
	Verify() error
}

// WorkerEventType represents the type of worker event
type WorkerEventType string

const (
	// WorkerEventStarted is triggered when work begins
	WorkerEventStarted WorkerEventType = "work_started"

	// WorkerEventProgress is triggered for progress updates
	WorkerEventProgress WorkerEventType = "work_progress"

	// WorkerEventCompleted is triggered when work completes successfully
	WorkerEventCompleted WorkerEventType = "work_completed"

	// WorkerEventFailed is triggered when work fails
	WorkerEventFailed WorkerEventType = "work_failed"

	// WorkerEventCancelled is triggered when work is cancelled
	WorkerEventCancelled WorkerEventType = "work_cancelled"

	// WorkerEventThroughputUpdated is triggered when throughput changes
	WorkerEventThroughputUpdated WorkerEventType = "throughput_updated"

	// WorkerEventCountChanged is triggered when worker count changes
	WorkerEventCountChanged WorkerEventType = "worker_count_changed"
)

// WorkerEvent represents an event from a worker
type WorkerEvent struct {
	// Type is the event type
	Type WorkerEventType

	// WorkerID is the ID of the worker that triggered the event
	WorkerID string

	// Timestamp is when the event occurred
	Timestamp time.Time

	// Data contains event-specific data
	Data any
}

// WorkerListener defines callbacks for worker events
type WorkerListener interface {
	// OnWorkStarted is called when work begins
	// workerID identifies the worker, work is the package being processed
	OnWorkStarted(workerID string, work WorkPackage)

	// OnWorkProgress is called periodically with progress updates
	// workerID identifies the worker, progress is a float64 representing progress percentage
	OnWorkProgress(workerID string, progress float64)

	// OnWorkCompleted is called when valid result is found
	// workerID identifies the worker, result is the completed work result
	OnWorkCompleted(workerID string, result WorkResult)

	// OnWorkFailed is called when work fails
	// workerID identifies the worker, err is the error that occurred
	OnWorkFailed(workerID string, err error)

	// OnWorkCancelled is called when work is cancelled
	// workerID identifies the worker that had work cancelled
	OnWorkCancelled(workerID string)

	// OnThroughputUpdated is called when worker throughput changes
	// workerID identifies the worker, throughput is the new throughput value
	OnThroughputUpdated(workerID string, throughput float64)
}

// WorkerMetrics contains performance metrics for a worker
type WorkerMetrics struct {
	// TotalIterations is the total number of iterations performed
	TotalIterations uint64 `json:"total_iterations"`

	// SuccessfulResults is the number of valid results found
	SuccessfulResults uint64 `json:"successful_results"`

	// FailedAttempts is the number of failed attempts
	FailedAttempts uint64 `json:"failed_attempts"`

	// CurrentThroughput is the current processing rate
	CurrentThroughput float64 `json:"current_throughput"`

	// AverageThroughput is the average processing rate since start
	AverageThroughput float64 `json:"average_throughput"`

	// PeakThroughput is the highest processing rate achieved
	PeakThroughput float64 `json:"peak_throughput"`

	// Uptime is how long the worker has been running
	Uptime time.Duration `json:"uptime"`

	// LastResultFound is when the last valid result was found
	LastResultFound *time.Time `json:"last_result_found,omitempty"`

	// SubWorkerMetrics contains per-subworker statistics
	SubWorkerMetrics []SubWorkerMetric `json:"sub_worker_metrics,omitempty"`
}

// SubWorkerMetric contains metrics for a single sub-worker/thread
type SubWorkerMetric struct {
	// ID is the sub-worker identifier
	ID string `json:"id"`

	// Throughput is this sub-worker's processing rate
	Throughput float64 `json:"throughput"`

	// Iterations is the total iterations by this sub-worker
	Iterations uint64 `json:"iterations"`

	// Status is the sub-worker's current status
	Status WorkerStatus `json:"status"`

	// LastUpdate is when this sub-worker last reported
	LastUpdate time.Time `json:"last_update"`
}

// WorkerStatus represents the state of a worker
type WorkerStatus string

const (
	// WorkerStatusActive indicates the worker is actively processing
	WorkerStatusActive WorkerStatus = "active"

	// WorkerStatusIdle indicates the worker is idle
	WorkerStatusIdle WorkerStatus = "idle"

	// WorkerStatusError indicates the worker has encountered an error
	WorkerStatusError WorkerStatus = "error"

	// WorkerStatusStopped indicates the worker is stopped
	WorkerStatusStopped WorkerStatus = "stopped"
)

// WorkerPool defines the interface for managing multiple workers
type WorkerPool interface {
	// Start starts the worker pool
	Start(ctx context.Context) error

	// Stop stops the worker pool
	Stop(ctx context.Context) error

	// AddWorker adds a worker to the pool
	AddWorker(worker Worker) error

	// RemoveWorker removes a worker from the pool
	RemoveWorker(workerID string) error

	// GetWorkers returns all workers in the pool
	GetWorkers() []Worker

	// Submit submits work to the pool
	Submit(work WorkPackage) error

	// GetResult retrieves a work result from the pool
	GetResult(ctx context.Context) (WorkResult, error)

	// IsRunning returns whether the pool is running
	IsRunning() bool
}

// DistributionStrategy defines how work is distributed among workers
type DistributionStrategy string

const (
	// StrategyRoundRobin distributes work in round-robin fashion
	StrategyRoundRobin DistributionStrategy = "round_robin"

	// StrategyLeastBusy distributes work to the least busy worker
	StrategyLeastBusy DistributionStrategy = "least_busy"

	// StrategyRandom distributes randomly
	StrategyRandom DistributionStrategy = "random"

	// StrategyBroadcast sends work to all workers
	StrategyBroadcast DistributionStrategy = "broadcast"

	// StrategyLoadBalanced distributes based on worker load
	StrategyLoadBalanced DistributionStrategy = "load_balanced"

	// StrategyPriority distributes based on worker priority/performance
	StrategyPriority DistributionStrategy = "priority"
)
