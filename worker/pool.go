package worker

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/zde37/forge/interfaces"
)

// DistributionStrategy defines how work is distributed to workers
type DistributionStrategy string

const (
	// StrategyRoundRobin distributes work in round-robin fashion
	StrategyRoundRobin DistributionStrategy = "round_robin"

	// StrategyLeastBusy distributes work to the least busy worker
	StrategyLeastBusy DistributionStrategy = "least_busy"

	// StrategyRandom distributes work randomly
	StrategyRandom DistributionStrategy = "random"

	// StrategyBroadcast sends work to all workers
	StrategyBroadcast DistributionStrategy = "broadcast"
)

// Pool implements the WorkerPool interface
type Pool struct {
	mu               sync.RWMutex
	workers          []interfaces.Worker
	strategy         DistributionStrategy
	maxWorkers       int
	workQueue        chan interfaces.WorkPackage
	resultQueue      chan interfaces.WorkResult
	metrics          *PoolMetrics
	running          bool
	stopChan         chan struct{}
	wg               sync.WaitGroup
	currentWorkerIdx int // for round-robin
}

// PoolMetrics tracks worker pool statistics
type PoolMetrics struct {
	mu              sync.RWMutex
	totalJobs       uint64
	completedJobs   uint64
	failedJobs      uint64
	totalDuration   time.Duration
	averageDuration time.Duration
	activeWorkers   int
	idleWorkers     int
	queuedJobs      int
	workerMetrics   map[string]*WorkerStats
}

// WorkerStats contains statistics for a specific worker
type WorkerStats struct {
	JobsProcessed  uint64
	JobsSucceeded  uint64
	JobsFailed     uint64
	TotalDuration  time.Duration
	AvgDuration    time.Duration
	LastActiveTime time.Time
}

// NewPool creates a new worker pool
func NewPool(maxWorkers int, strategy DistributionStrategy) *Pool {
	return &Pool{
		workers:     []interfaces.Worker{},
		strategy:    strategy,
		maxWorkers:  maxWorkers,
		workQueue:   make(chan interfaces.WorkPackage, maxWorkers*10),
		resultQueue: make(chan interfaces.WorkResult, maxWorkers*10),
		metrics:     NewPoolMetrics(),
		stopChan:    make(chan struct{}),
	}
}

// AddWorker adds a worker to the pool
func (p *Pool) AddWorker(worker interfaces.Worker) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if len(p.workers) >= p.maxWorkers {
		return fmt.Errorf("worker pool is full (max: %d)", p.maxWorkers)
	}

	if worker == nil {
		return fmt.Errorf("worker cannot be nil")
	}

	// Check for duplicate worker IDs
	for _, w := range p.workers {
		if w.GetID() == worker.GetID() {
			return fmt.Errorf("worker with ID '%s' already exists", worker.GetID())
		}
	}

	p.workers = append(p.workers, worker)

	// Initialize metrics for this worker
	p.metrics.mu.Lock()
	p.metrics.workerMetrics[worker.GetID()] = &WorkerStats{
		LastActiveTime: time.Now(),
	}
	p.metrics.mu.Unlock()

	return nil
}

// RemoveWorker removes a worker by ID
func (p *Pool) RemoveWorker(id string) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	for i, w := range p.workers {
		if w.GetID() == id {
			p.workers = append(p.workers[:i], p.workers[i+1:]...)

			// Remove metrics for this worker
			p.metrics.mu.Lock()
			delete(p.metrics.workerMetrics, id)
			p.metrics.mu.Unlock()

			return nil
		}
	}

	return fmt.Errorf("worker '%s' not found", id)
}

// GetWorkers returns all workers in the pool
func (p *Pool) GetWorkers() []interfaces.Worker {
	p.mu.RLock()
	defer p.mu.RUnlock()

	// Return a copy to prevent external modification
	result := make([]interfaces.Worker, len(p.workers))
	copy(result, p.workers)
	return result
}

// Start starts the worker pool
func (p *Pool) Start(ctx context.Context) error {
	p.mu.Lock()
	if p.running {
		p.mu.Unlock()
		return fmt.Errorf("worker pool is already running")
	}

	if len(p.workers) == 0 {
		p.mu.Unlock()
		return fmt.Errorf("no workers available")
	}

	p.running = true
	p.stopChan = make(chan struct{}) // Recreate stop channel for each start
	workers := make([]interfaces.Worker, len(p.workers))
	copy(workers, p.workers)
	p.mu.Unlock()

	// Start all workers
	for _, worker := range workers {
		if err := worker.Start(ctx); err != nil {
			return fmt.Errorf("failed to start worker %s: %w", worker.GetID(), err)
		}
	}

	// Start the work dispatcher
	p.wg.Add(1)
	go p.dispatcher(ctx)

	return nil
}

// Stop stops the worker pool
func (p *Pool) Stop(ctx context.Context) error {
	p.mu.Lock()
	if !p.running {
		p.mu.Unlock()
		return fmt.Errorf("worker pool is not running")
	}
	p.running = false
	workers := make([]interfaces.Worker, len(p.workers))
	copy(workers, p.workers)
	p.mu.Unlock()

	// Signal stop
	close(p.stopChan)

	// Wait for dispatcher to finish
	p.wg.Wait()

	// Stop all workers
	for _, worker := range workers {
		if err := worker.Stop(); err != nil {
			return fmt.Errorf("failed to stop worker %s: %w", worker.GetID(), err)
		}
	}

	return nil
}

// Submit submits work to the pool
func (p *Pool) Submit(work interfaces.WorkPackage) error {
	p.mu.RLock()
	defer p.mu.RUnlock()

	if !p.running {
		return fmt.Errorf("worker pool is not running")
	}

	select {
	case p.workQueue <- work:
		p.metrics.mu.Lock()
		p.metrics.totalJobs++
		p.metrics.queuedJobs++
		p.metrics.mu.Unlock()
		return nil
	default:
		return fmt.Errorf("work queue is full")
	}
}

// GetResult retrieves a work result
func (p *Pool) GetResult(ctx context.Context) (interfaces.WorkResult, error) {
	select {
	case result := <-p.resultQueue:
		return result, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// dispatcher dispatches work to workers based on the strategy
func (p *Pool) dispatcher(ctx context.Context) {
	defer p.wg.Done()

	for {
		select {
		case work := <-p.workQueue:
			p.metrics.mu.Lock()
			p.metrics.queuedJobs--
			p.metrics.mu.Unlock()

			p.dispatchWork(ctx, work)

		case <-p.stopChan:
			return

		case <-ctx.Done():
			return
		}
	}
}

// dispatchWork dispatches work to a worker based on the strategy
func (p *Pool) dispatchWork(ctx context.Context, work interfaces.WorkPackage) {
	p.mu.RLock()
	strategy := p.strategy
	workers := make([]interfaces.Worker, len(p.workers))
	copy(workers, p.workers)
	p.mu.RUnlock()

	if len(workers) == 0 {
		return
	}

	switch strategy {
	case StrategyRoundRobin:
		p.dispatchRoundRobin(ctx, work, workers)
	case StrategyLeastBusy:
		p.dispatchLeastBusy(ctx, work, workers)
	case StrategyRandom:
		p.dispatchRandom(ctx, work, workers)
	case StrategyBroadcast:
		p.dispatchBroadcast(ctx, work, workers)
	default:
		p.dispatchRoundRobin(ctx, work, workers)
	}
}

// dispatchRoundRobin dispatches work in round-robin fashion
func (p *Pool) dispatchRoundRobin(ctx context.Context, work interfaces.WorkPackage, workers []interfaces.Worker) {
	p.mu.Lock()
	worker := workers[p.currentWorkerIdx]
	p.currentWorkerIdx = (p.currentWorkerIdx + 1) % len(workers)
	p.mu.Unlock()

	p.processWork(ctx, worker, work)
}

// dispatchLeastBusy dispatches work to the least busy worker
func (p *Pool) dispatchLeastBusy(ctx context.Context, work interfaces.WorkPackage, workers []interfaces.Worker) {
	// Find the worker with the least active jobs
	var leastBusyWorker interfaces.Worker
	minJobs := uint64(^uint64(0)) // max uint64

	p.metrics.mu.RLock()
	for _, worker := range workers {
		stats, exists := p.metrics.workerMetrics[worker.GetID()]
		if !exists {
			leastBusyWorker = worker
			break
		}
		activeJobs := stats.JobsProcessed - stats.JobsSucceeded - stats.JobsFailed
		if activeJobs < minJobs {
			minJobs = activeJobs
			leastBusyWorker = worker
		}
	}
	p.metrics.mu.RUnlock()

	if leastBusyWorker != nil {
		p.processWork(ctx, leastBusyWorker, work)
	}
}

// dispatchRandom dispatches work to a random worker
func (p *Pool) dispatchRandom(ctx context.Context, work interfaces.WorkPackage, workers []interfaces.Worker) {
	// Simple pseudo-random selection using time
	idx := int(time.Now().UnixNano()) % len(workers)
	p.processWork(ctx, workers[idx], work)
}

// dispatchBroadcast sends work to all workers
func (p *Pool) dispatchBroadcast(ctx context.Context, work interfaces.WorkPackage, workers []interfaces.Worker) {
	for _, worker := range workers {
		go p.processWork(ctx, worker, work)
	}
}

// processWork processes work with a worker
func (p *Pool) processWork(ctx context.Context, worker interfaces.Worker, work interfaces.WorkPackage) {
	start := time.Now()

	result, err := worker.Process(ctx, work)
	duration := time.Since(start)

	// Update worker metrics
	p.updateWorkerMetrics(worker.GetID(), err == nil, duration)

	// Update pool metrics
	p.metrics.mu.Lock()
	p.metrics.completedJobs++
	if err != nil {
		p.metrics.failedJobs++
	}
	p.metrics.totalDuration += duration
	if p.metrics.completedJobs > 0 {
		p.metrics.averageDuration = time.Duration(int64(p.metrics.totalDuration) / int64(p.metrics.completedJobs))
	}
	p.metrics.mu.Unlock()

	// Send result
	if result != nil {
		select {
		case p.resultQueue <- result:
		default:
			// Result queue is full, drop result
		}
	}
}

// updateWorkerMetrics updates metrics for a specific worker
func (p *Pool) updateWorkerMetrics(id string, success bool, duration time.Duration) {
	p.metrics.mu.Lock()
	defer p.metrics.mu.Unlock()

	stats, exists := p.metrics.workerMetrics[id]
	if !exists {
		stats = &WorkerStats{}
		p.metrics.workerMetrics[id] = stats
	}

	stats.JobsProcessed++
	if success {
		stats.JobsSucceeded++
	} else {
		stats.JobsFailed++
	}

	stats.TotalDuration += duration
	stats.AvgDuration = time.Duration(int64(stats.TotalDuration) / int64(stats.JobsProcessed))
	stats.LastActiveTime = time.Now()
}

// GetMetrics returns pool metrics
func (p *Pool) GetMetrics() *PoolMetrics {
	p.metrics.mu.RLock()
	defer p.metrics.mu.RUnlock()

	// Return a copy
	return &PoolMetrics{
		totalJobs:       p.metrics.totalJobs,
		completedJobs:   p.metrics.completedJobs,
		failedJobs:      p.metrics.failedJobs,
		totalDuration:   p.metrics.totalDuration,
		averageDuration: p.metrics.averageDuration,
		activeWorkers:   p.metrics.activeWorkers,
		idleWorkers:     p.metrics.idleWorkers,
		queuedJobs:      p.metrics.queuedJobs,
	}
}

// GetWorkerStats returns statistics for a specific worker
func (p *Pool) GetWorkerStats(id string) (*WorkerStats, error) {
	p.metrics.mu.RLock()
	defer p.metrics.mu.RUnlock()

	stats, exists := p.metrics.workerMetrics[id]
	if !exists {
		return nil, fmt.Errorf("worker '%s' not found", id)
	}

	// Return a copy
	return &WorkerStats{
		JobsProcessed:  stats.JobsProcessed,
		JobsSucceeded:  stats.JobsSucceeded,
		JobsFailed:     stats.JobsFailed,
		TotalDuration:  stats.TotalDuration,
		AvgDuration:    stats.AvgDuration,
		LastActiveTime: stats.LastActiveTime,
	}, nil
}

// SetStrategy sets the work distribution strategy
func (p *Pool) SetStrategy(strategy DistributionStrategy) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.strategy = strategy
}

// GetStrategy returns the current distribution strategy
func (p *Pool) GetStrategy() DistributionStrategy {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.strategy
}

// IsRunning returns whether the pool is running
func (p *Pool) IsRunning() bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.running
}

// NewPoolMetrics creates new pool metrics
func NewPoolMetrics() *PoolMetrics {
	return &PoolMetrics{
		workerMetrics: make(map[string]*WorkerStats),
	}
}
