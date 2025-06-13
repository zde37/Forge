package worker

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/zde37/forge/interfaces"
)

// BaseWorker provides a basic implementation of the Worker interface
// Users can embed this in their own workers to get default functionality
type BaseWorker struct {
	mu          sync.RWMutex
	id          string
	workerType  string
	address     string
	enabled     bool
	running     bool
	metrics     *BaseWorkerMetrics
	config      map[string]any
	workerCount int
	throughput  float64
	listeners   []interfaces.WorkerListener
	listenersMu sync.RWMutex
}

// BaseWorkerMetrics wraps interfaces.WorkerMetrics with thread-safety
type BaseWorkerMetrics struct {
	interfaces.WorkerMetrics
	mu            sync.RWMutex
	totalDuration time.Duration
	startTime     time.Time
}

// NewBaseWorker creates a new base worker
func NewBaseWorker(id, workerType string) *BaseWorker {
	return &BaseWorker{
		id:         id,
		workerType: workerType,
		enabled:    true,
		running:    false,
		metrics: &BaseWorkerMetrics{
			WorkerMetrics: interfaces.WorkerMetrics{
				TotalIterations:   0,
				SuccessfulResults: 0,
				FailedAttempts:    0,
				CurrentThroughput: 0,
				AverageThroughput: 0,
				PeakThroughput:    0,
				Uptime:            0,
				LastResultFound:   nil,
			},
			startTime: time.Now(),
		},
		config:      make(map[string]any),
		workerCount: 1, // Default to single worker
		throughput:  0.0,
		listeners:   []interfaces.WorkerListener{},
	}
}

// GetID returns the worker's unique identifier
func (w *BaseWorker) GetID() string {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.id
}

// GetType returns the worker type
func (w *BaseWorker) GetType() string {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.workerType
}

// GetAddress returns the worker's reward address
func (w *BaseWorker) GetAddress() string {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.address
}

// SetAddress sets the worker's reward address
func (w *BaseWorker) SetAddress(address string) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.address = address
	return nil
}

// IsEnabled returns whether the worker is enabled
func (w *BaseWorker) IsEnabled() bool {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.enabled
}

// Enable enables the worker
func (w *BaseWorker) Enable() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.enabled = true
}

// Disable disables the worker
func (w *BaseWorker) Disable() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.enabled = false
}

// Start starts the worker
func (w *BaseWorker) Start(ctx context.Context) error {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.running {
		return fmt.Errorf("worker %s is already running", w.id)
	}

	w.running = true
	return nil
}

// Stop stops the worker
func (w *BaseWorker) Stop() error {
	w.mu.Lock()
	defer w.mu.Unlock()

	if !w.running {
		return fmt.Errorf("worker %s is not running", w.id)
	}

	w.running = false
	return nil
}

// IsRunning returns whether the worker is running
func (w *BaseWorker) IsRunning() bool {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.running
}

// GetMetrics returns worker metrics
func (w *BaseWorker) GetMetrics() interfaces.WorkerMetrics {
	w.metrics.mu.RLock()
	defer w.metrics.mu.RUnlock()

	// Calculate values without modifying the struct
	uptime := time.Since(w.metrics.startTime)
	throughput := w.calculateThroughputUnsafe()

	// Create a copy with updated values
	metricsCopy := w.metrics.WorkerMetrics
	metricsCopy.Uptime = uptime
	metricsCopy.CurrentThroughput = throughput

	if w.metrics.LastResultFound != nil {
		t := *w.metrics.LastResultFound
		metricsCopy.LastResultFound = &t
	}

	return metricsCopy
}

// GetThroughput returns the current work throughput
func (w *BaseWorker) GetThroughput() float64 {
	w.mu.RLock()
	defer w.mu.RUnlock()

	// If we have a custom throughput set, return it
	if w.throughput > 0 {
		return w.throughput
	}

	// Otherwise calculate from metrics
	w.metrics.mu.RLock()
	defer w.metrics.mu.RUnlock()
	return w.calculateThroughputUnsafe()
}

// GetWorkerCount returns the number of concurrent workers
func (w *BaseWorker) GetWorkerCount() int {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.workerCount
}

// SetWorkerCount adjusts the number of concurrent workers
func (w *BaseWorker) SetWorkerCount(count int) error {
	if count < 1 {
		return fmt.Errorf("worker count must be at least 1")
	}

	w.mu.Lock()
	defer w.mu.Unlock()
	w.workerCount = count

	// Notify listeners about the change
	w.notifyListeners(interfaces.WorkerEvent{
		Type:      interfaces.WorkerEventCountChanged,
		WorkerID:  w.id,
		Timestamp: time.Now(),
		Data:      count,
	})

	return nil
}

// RegisterListener registers a listener for worker events
func (w *BaseWorker) RegisterListener(listener interfaces.WorkerListener) {
	if listener == nil {
		return
	}

	w.listenersMu.Lock()
	defer w.listenersMu.Unlock()
	w.listeners = append(w.listeners, listener)
}

// UnregisterListener removes a worker event listener
func (w *BaseWorker) UnregisterListener(listener interfaces.WorkerListener) {
	if listener == nil {
		return
	}

	w.listenersMu.Lock()
	defer w.listenersMu.Unlock()

	// Find and remove the listener
	for i, l := range w.listeners {
		if l == listener {
			w.listeners = append(w.listeners[:i], w.listeners[i+1:]...)
			break
		}
	}
}

// SetThroughput allows setting a custom throughput value
func (w *BaseWorker) SetThroughput(throughput float64) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.throughput = throughput
}

// notifyListeners notifies all registered listeners of an event
func (w *BaseWorker) notifyListeners(event interfaces.WorkerEvent) {
	w.listenersMu.RLock()
	listeners := make([]interfaces.WorkerListener, len(w.listeners))
	copy(listeners, w.listeners)
	w.listenersMu.RUnlock()

	for _, listener := range listeners {
		// Call appropriate listener method based on event type
		switch event.Type {
		case interfaces.WorkerEventStarted:
			if work, ok := event.Data.(interfaces.WorkPackage); ok {
				listener.OnWorkStarted(w.id, work)
			}
		case interfaces.WorkerEventProgress:
			if progress, ok := event.Data.(float64); ok {
				listener.OnWorkProgress(w.id, progress)
			}
		case interfaces.WorkerEventCompleted:
			if result, ok := event.Data.(interfaces.WorkResult); ok {
				listener.OnWorkCompleted(w.id, result)
			}
		case interfaces.WorkerEventFailed:
			if err, ok := event.Data.(error); ok {
				listener.OnWorkFailed(w.id, err)
			}
		case interfaces.WorkerEventCancelled:
			listener.OnWorkCancelled(w.id)
		case interfaces.WorkerEventThroughputUpdated:
			if throughput, ok := event.Data.(float64); ok {
				listener.OnThroughputUpdated(w.id, throughput)
			}
		case interfaces.WorkerEventCountChanged:
			// This event type is for informational purposes, no specific listener method
		}
	}
}

// Process processes a work package (default implementation)
// Users should override this method in their own workers
func (w *BaseWorker) Process(ctx context.Context, work interfaces.WorkPackage) (interfaces.WorkResult, error) {
	start := time.Now()

	// Check if worker is enabled
	if !w.IsEnabled() {
		return nil, fmt.Errorf("worker %s is disabled", w.id)
	}

	// Check if worker is running
	if !w.IsRunning() {
		return nil, fmt.Errorf("worker %s is not running", w.id)
	}

	// Check context cancellation
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	// Update metrics
	duration := time.Since(start)
	w.updateMetrics(true, duration)

	// Return a basic result (users should override this)
	result := NewBasicWorkResult(work.GetJobID(), w.id, work.GetBlockTemplate())
	result.SetDuration(duration)
	return result, nil
}

// Configure sets worker configuration
func (w *BaseWorker) Configure(config map[string]any) error {
	w.mu.Lock()
	defer w.mu.Unlock()

	for key, value := range config {
		w.config[key] = value
	}

	return nil
}

// GetConfig returns worker configuration
func (w *BaseWorker) GetConfig(key string) (any, bool) {
	w.mu.RLock()
	defer w.mu.RUnlock()

	value, exists := w.config[key]
	return value, exists
}

// updateMetrics updates worker metrics
func (w *BaseWorker) updateMetrics(success bool, duration time.Duration) {
	w.metrics.mu.Lock()
	defer w.metrics.mu.Unlock()

	w.metrics.TotalIterations++
	if success {
		w.metrics.SuccessfulResults++
		now := time.Now()
		w.metrics.LastResultFound = &now
	} else {
		w.metrics.FailedAttempts++
	}

	// Update internal duration tracking
	w.metrics.totalDuration += duration

	// Update throughput calculations
	if w.metrics.TotalIterations > 0 && duration > 0 {
		currentThroughput := float64(time.Second) / float64(duration)
		w.metrics.CurrentThroughput = currentThroughput

		// Update average throughput
		w.metrics.AverageThroughput = (w.metrics.AverageThroughput*float64(w.metrics.TotalIterations-1) + currentThroughput) / float64(w.metrics.TotalIterations)

		// Update peak throughput
		if currentThroughput > w.metrics.PeakThroughput {
			w.metrics.PeakThroughput = currentThroughput
		}
	}
}

// calculateThroughputUnsafe calculates the worker's throughput
// Must be called with w.metrics.mu held (either RLock or Lock)
func (w *BaseWorker) calculateThroughputUnsafe() float64 {
	if w.metrics.TotalIterations == 0 || w.metrics.totalDuration == 0 {
		return 0.0
	}

	// Jobs per second
	seconds := w.metrics.totalDuration.Seconds()
	if seconds == 0 {
		return 0.0
	}

	return float64(w.metrics.TotalIterations) / seconds
}

// Reset resets worker metrics
func (w *BaseWorker) Reset() {
	w.metrics.mu.Lock()
	defer w.metrics.mu.Unlock()

	w.metrics.TotalIterations = 0
	w.metrics.SuccessfulResults = 0
	w.metrics.FailedAttempts = 0
	w.metrics.CurrentThroughput = 0
	w.metrics.AverageThroughput = 0
	w.metrics.PeakThroughput = 0
	w.metrics.Uptime = 0
	w.metrics.LastResultFound = nil
	w.metrics.totalDuration = 0
	w.metrics.startTime = time.Now()
}

// BasicWorkResult provides a basic implementation of WorkResult
type BasicWorkResult struct {
	block      interfaces.Block
	proof      []byte
	jobID      string
	workerID   string
	duration   time.Duration
	throughput float64
	timestamp  time.Time
	metadata   map[string]any
}

// NewBasicWorkResult creates a new basic work result
func NewBasicWorkResult(jobID, workerID string, block interfaces.Block) *BasicWorkResult {
	return &BasicWorkResult{
		jobID:     jobID,
		workerID:  workerID,
		block:     block,
		timestamp: time.Now(),
		metadata:  make(map[string]any),
	}
}

// GetBlock returns the processed block
func (r *BasicWorkResult) GetBlock() interfaces.Block {
	return r.block
}

// GetProof returns the consensus proof
func (r *BasicWorkResult) GetProof() []byte {
	return r.proof
}

// SetProof sets the consensus proof
func (r *BasicWorkResult) SetProof(proof []byte) {
	r.proof = proof
}

// GetMetadata returns result metadata
func (r *BasicWorkResult) GetMetadata() map[string]any {
	return r.metadata
}

// SetMetadata sets result metadata
func (r *BasicWorkResult) SetMetadata(key string, value any) {
	r.metadata[key] = value
}

// GetDuration returns how long processing took
func (r *BasicWorkResult) GetDuration() time.Duration {
	return r.duration
}

// SetDuration sets the processing duration
func (r *BasicWorkResult) SetDuration(duration time.Duration) {
	r.duration = duration
}

// GetThroughput returns the throughput achieved during processing
func (r *BasicWorkResult) GetThroughput() float64 {
	return r.throughput
}

// SetThroughput sets the throughput
func (r *BasicWorkResult) SetThroughput(throughput float64) {
	r.throughput = throughput
}

// GetWorkerID returns the ID of the worker who found the solution
func (r *BasicWorkResult) GetWorkerID() string {
	return r.workerID
}

// GetJobID returns the ID of the work package
func (r *BasicWorkResult) GetJobID() string {
	return r.jobID
}

// GetTimestamp returns when the solution was found
func (r *BasicWorkResult) GetTimestamp() time.Time {
	return r.timestamp
}

// Verify checks if the result is valid
func (r *BasicWorkResult) Verify() error {
	// Basic validation - users should override this for consensus-specific verification
	if r.block == nil {
		return fmt.Errorf("block is nil")
	}
	return nil
}

// BasicWorkPackage provides a basic implementation of WorkPackage
type BasicWorkPackage struct {
	jobID      string
	workType   string
	data       []byte
	block      interfaces.Block
	target     []byte
	difficulty uint64
	metadata   map[string]any
	priority   int
	deadline   time.Time
	retryCount int
	maxRetries int
	createdAt  time.Time
	parameters map[string]any
	timeout    time.Duration
}

// NewBasicWorkPackage creates a new basic work package
func NewBasicWorkPackage(jobID, workType string, data []byte) *BasicWorkPackage {
	return &BasicWorkPackage{
		jobID:      jobID,
		workType:   workType,
		data:       data,
		metadata:   make(map[string]any),
		priority:   0,
		maxRetries: 3,
		createdAt:  time.Now(),
		parameters: make(map[string]any),
		timeout:    30 * time.Second,
	}
}

// GetJobID returns the job ID
func (p *BasicWorkPackage) GetJobID() string {
	return p.jobID
}

// GetWorkType returns the work type
func (p *BasicWorkPackage) GetWorkType() string {
	return p.workType
}

// GetData returns the work data
func (p *BasicWorkPackage) GetData() []byte {
	return p.data
}

// GetMetadata returns work metadata
func (p *BasicWorkPackage) GetMetadata() map[string]any {
	return p.metadata
}

// SetMetadata sets work metadata
func (p *BasicWorkPackage) SetMetadata(key string, value any) {
	p.metadata[key] = value
}

// GetPriority returns the work priority
func (p *BasicWorkPackage) GetPriority() int {
	return p.priority
}

// SetPriority sets the work priority
func (p *BasicWorkPackage) SetPriority(priority int) {
	p.priority = priority
}

// GetDeadline returns the work deadline
func (p *BasicWorkPackage) GetDeadline() time.Time {
	return p.deadline
}

// SetDeadline sets the work deadline
func (p *BasicWorkPackage) SetDeadline(deadline time.Time) {
	p.deadline = deadline
}

// CanRetry returns whether the work can be retried
func (p *BasicWorkPackage) CanRetry() bool {
	return p.retryCount < p.maxRetries
}

// IncrementRetry increments the retry count
func (p *BasicWorkPackage) IncrementRetry() {
	p.retryCount++
}

// GetRetryCount returns the current retry count
func (p *BasicWorkPackage) GetRetryCount() int {
	return p.retryCount
}

// GetBlockTemplate returns the block template
func (p *BasicWorkPackage) GetBlockTemplate() interfaces.Block {
	return p.block
}

// SetBlockTemplate sets the block template
func (p *BasicWorkPackage) SetBlockTemplate(block interfaces.Block) {
	p.block = block
}

// GetTarget returns the target/threshold
func (p *BasicWorkPackage) GetTarget() []byte {
	return p.target
}

// SetTarget sets the target/threshold
func (p *BasicWorkPackage) SetTarget(target []byte) {
	p.target = target
}

// GetDifficulty returns the difficulty
func (p *BasicWorkPackage) GetDifficulty() uint64 {
	return p.difficulty
}

// SetDifficulty sets the difficulty
func (p *BasicWorkPackage) SetDifficulty(difficulty uint64) {
	p.difficulty = difficulty
}

// GetCreatedAt returns when the work package was created
func (p *BasicWorkPackage) GetCreatedAt() time.Time {
	return p.createdAt
}

// GetParameters returns consensus-specific parameters
func (p *BasicWorkPackage) GetParameters() map[string]any {
	return p.parameters
}

// SetParameters sets consensus-specific parameters
func (p *BasicWorkPackage) SetParameters(params map[string]any) {
	p.parameters = params
}

// GetTimeout returns the processing timeout duration
func (p *BasicWorkPackage) GetTimeout() time.Duration {
	return p.timeout
}

// IsStale checks if this work package is outdated
func (p *BasicWorkPackage) IsStale() bool {
	if p.deadline.IsZero() {
		return false
	}
	return time.Now().After(p.deadline)
}

// Validate checks if the work package is valid
func (p *BasicWorkPackage) Validate() error {
	if p.jobID == "" {
		return fmt.Errorf("job ID cannot be empty")
	}
	if p.workType == "" {
		return fmt.Errorf("work type cannot be empty")
	}
	return nil
}
