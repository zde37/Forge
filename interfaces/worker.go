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

// WorkerListener defines callbacks for worker events
type WorkerListener interface {
	// OnWorkStarted is called when work begins
	OnWorkStarted(jobID string)

	// OnWorkProgress is called periodically with progress updates
	OnWorkProgress(jobID string, progress WorkProgress)

	// OnWorkCompleted is called when valid result is found
	OnWorkCompleted(result WorkResult)

	// OnWorkFailed is called when work fails
	OnWorkFailed(jobID string, err error)

	// OnWorkCancelled is called when work is cancelled
	OnWorkCancelled(jobID string)
}

// WorkProgress represents progress information for ongoing work
type WorkProgress struct {
	// JobID identifies the work package
	JobID string `json:"job_id"`

	// Iterations is the number of iterations/attempts made
	Iterations uint64 `json:"iterations"`

	// Throughput is the current processing rate
	Throughput float64 `json:"throughput"`

	// ElapsedTime is how long the work has been running
	ElapsedTime time.Duration `json:"elapsed_time"`

	// EstimatedCompletion is the estimated time to completion (if calculable)
	EstimatedCompletion *time.Duration `json:"estimated_completion,omitempty"`

	// Custom progress data specific to consensus type
	Custom map[string]any `json:"custom,omitempty"`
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

	// ResourceUsage contains resource consumption metrics
	ResourceUsage *ResourceMetrics `json:"resource_usage,omitempty"`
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

// ResourceMetrics contains resource consumption information
type ResourceMetrics struct {
	// CPUUsage is the CPU usage percentage
	CPUUsage float64 `json:"cpu_usage,omitempty"`

	// MemoryUsage is the memory usage in bytes
	MemoryUsage uint64 `json:"memory_usage,omitempty"`

	// Temperature is the hardware temperature if available
	Temperature *float64 `json:"temperature,omitempty"`

	// PowerUsage is the power consumption in watts if available
	PowerUsage *float64 `json:"power_usage,omitempty"`

	// Efficiency is the work done per watt if calculable
	Efficiency *float64 `json:"efficiency,omitempty"`
}

// WorkerPool defines the interface for managing multiple workers
type WorkerPool interface {
	// AddWorker adds a worker to the pool
	AddWorker(worker Worker) error

	// RemoveWorker removes a worker from the pool
	RemoveWorker(workerID string) error

	// GetWorkers returns all workers in the pool
	GetWorkers() []Worker

	// DistributeWork distributes work among pool workers
	DistributeWork(work WorkPackage) error

	// SubmitResult processes a work result submission
	SubmitResult(workerID string, result WorkResult) error

	// GetPoolThroughput returns the combined throughput of all workers
	GetPoolThroughput() float64

	// GetPoolMetrics returns pool-wide metrics
	GetPoolMetrics() PoolMetrics

	// SetStrategy sets the work distribution strategy
	SetStrategy(strategy DistributionStrategy)
}

// PoolMetrics contains metrics for a worker pool
type PoolMetrics struct {
	// TotalWorkers is the number of workers in the pool
	TotalWorkers int `json:"total_workers"`

	// ActiveWorkers is the number of currently active workers
	ActiveWorkers int `json:"active_workers"`

	// PoolThroughput is the combined throughput
	PoolThroughput float64 `json:"pool_throughput"`

	// WorkDistributed is the total work packages distributed
	WorkDistributed uint64 `json:"work_distributed"`

	// ResultsReceived is the number of results received
	ResultsReceived uint64 `json:"results_received"`

	// ValidResults is the number of valid results
	ValidResults uint64 `json:"valid_results"`

	// Efficiency is the pool's efficiency percentage
	Efficiency float64 `json:"efficiency"`
}

// DistributionStrategy defines how work is distributed among workers
type DistributionStrategy string

const (
	// StrategyRoundRobin distributes work in round-robin fashion
	StrategyRoundRobin DistributionStrategy = "round_robin"

	// StrategyLoadBalanced distributes based on worker load
	StrategyLoadBalanced DistributionStrategy = "load_balanced"

	// StrategyPriority distributes based on worker priority/performance
	StrategyPriority DistributionStrategy = "priority"

	// StrategyRandom distributes randomly
	StrategyRandom DistributionStrategy = "random"
)