package worker

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/zde37/forge/interfaces"
)

// WorkerPool implements the WorkerPool interface
type WorkerPool struct {
	mu               sync.RWMutex
	workers          []interfaces.Worker
	strategy         interfaces.DistributionStrategy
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
	workerMetrics   map[string]*interfaces.WorkerMetrics
}

// NewWorkerPool creates a new worker pool
func NewWorkerPool(maxWorkers int, strategy interfaces.DistributionStrategy) *WorkerPool {
	return &WorkerPool{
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
func (p *WorkerPool) AddWorker(worker interfaces.Worker) error {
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
	p.metrics.workerMetrics[worker.GetID()] = &interfaces.WorkerMetrics{
		TotalIterations:   0,
		SuccessfulResults: 0,
		FailedAttempts:    0,
		CurrentThroughput: 0,
		AverageThroughput: 0,
		PeakThroughput:    0,
		Uptime:            0,
		LastResultFound:   nil,
	}
	p.metrics.mu.Unlock()

	return nil
}

// RemoveWorker removes a worker by ID
func (p *WorkerPool) RemoveWorker(id string) error {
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
func (p *WorkerPool) GetWorkers() []interfaces.Worker {
	p.mu.RLock()
	defer p.mu.RUnlock()

	// Return a copy to prevent external modification
	result := make([]interfaces.Worker, len(p.workers))
	copy(result, p.workers)
	return result
}

// Start starts the worker pool
func (p *WorkerPool) Start(ctx context.Context) error {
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
func (p *WorkerPool) Stop(ctx context.Context) error {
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
func (p *WorkerPool) Submit(work interfaces.WorkPackage) error {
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
func (p *WorkerPool) GetResult(ctx context.Context) (interfaces.WorkResult, error) {
	select {
	case result := <-p.resultQueue:
		return result, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// dispatcher dispatches work to workers based on the strategy
func (p *WorkerPool) dispatcher(ctx context.Context) {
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
func (p *WorkerPool) dispatchWork(ctx context.Context, work interfaces.WorkPackage) {
	p.mu.RLock()
	strategy := p.strategy
	workers := make([]interfaces.Worker, len(p.workers))
	copy(workers, p.workers)
	p.mu.RUnlock()

	if len(workers) == 0 {
		return
	}

	switch strategy {
	case interfaces.StrategyRoundRobin:
		p.dispatchRoundRobin(ctx, work, workers)
	case interfaces.StrategyLeastBusy:
		p.dispatchLeastBusy(ctx, work, workers)
	case interfaces.StrategyLoadBalanced:
		// For now, use the same implementation as LeastBusy
		// TODO: Implement more sophisticated load balancing
		p.dispatchLeastBusy(ctx, work, workers)
	case interfaces.StrategyRandom:
		p.dispatchRandom(ctx, work, workers)
	case interfaces.StrategyBroadcast:
		p.dispatchBroadcast(ctx, work, workers)
	case interfaces.StrategyPriority:
		// TODO: Implement priority-based distribution
		p.dispatchRoundRobin(ctx, work, workers)
	default:
		p.dispatchRoundRobin(ctx, work, workers)
	}
}

// dispatchRoundRobin dispatches work in round-robin fashion
func (p *WorkerPool) dispatchRoundRobin(ctx context.Context, work interfaces.WorkPackage, workers []interfaces.Worker) {
	p.mu.Lock()
	worker := workers[p.currentWorkerIdx]
	p.currentWorkerIdx = (p.currentWorkerIdx + 1) % len(workers)
	p.mu.Unlock()

	p.processWork(ctx, worker, work)
}

// dispatchLeastBusy dispatches work to the least busy worker
func (p *WorkerPool) dispatchLeastBusy(ctx context.Context, work interfaces.WorkPackage, workers []interfaces.Worker) {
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
		activeJobs := stats.TotalIterations - stats.SuccessfulResults - stats.FailedAttempts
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
func (p *WorkerPool) dispatchRandom(ctx context.Context, work interfaces.WorkPackage, workers []interfaces.Worker) {
	// Simple pseudo-random selection using time
	idx := int(time.Now().UnixNano()) % len(workers)
	p.processWork(ctx, workers[idx], work)
}

// dispatchBroadcast sends work to all workers
func (p *WorkerPool) dispatchBroadcast(ctx context.Context, work interfaces.WorkPackage, workers []interfaces.Worker) {
	for _, worker := range workers {
		go p.processWork(ctx, worker, work)
	}
}

// processWork processes work with a worker
func (p *WorkerPool) processWork(ctx context.Context, worker interfaces.Worker, work interfaces.WorkPackage) {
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
func (p *WorkerPool) updateWorkerMetrics(id string, success bool, duration time.Duration) {
	p.metrics.mu.Lock()
	defer p.metrics.mu.Unlock()

	metrics, exists := p.metrics.workerMetrics[id]
	if !exists {
		now := time.Now()
		metrics = &interfaces.WorkerMetrics{
			LastResultFound: &now,
		}
		p.metrics.workerMetrics[id] = metrics
	}

	metrics.TotalIterations++
	if success {
		metrics.SuccessfulResults++
		now := time.Now()
		metrics.LastResultFound = &now
	} else {
		metrics.FailedAttempts++
	}

	// Update throughput calculations
	if metrics.TotalIterations > 0 {
		// Calculate average throughput based on duration
		if duration > 0 {
			currentThroughput := float64(time.Second) / float64(duration)
			metrics.CurrentThroughput = currentThroughput

			// Update average throughput
			metrics.AverageThroughput = (metrics.AverageThroughput*float64(metrics.TotalIterations-1) + currentThroughput) / float64(metrics.TotalIterations)

			// Update peak throughput
			if currentThroughput > metrics.PeakThroughput {
				metrics.PeakThroughput = currentThroughput
			}
		}
	}
}

// GetMetrics returns pool metrics
func (p *WorkerPool) GetMetrics() *PoolMetrics {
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

// GetWorkerMetrics returns metrics for a specific worker
func (p *WorkerPool) GetWorkerMetrics(id string) (*interfaces.WorkerMetrics, error) {
	p.metrics.mu.RLock()
	defer p.metrics.mu.RUnlock()

	metrics, exists := p.metrics.workerMetrics[id]
	if !exists {
		return nil, fmt.Errorf("worker '%s' not found", id)
	}

	// Return a copy to avoid concurrent modification
	metricsCopy := *metrics
	if metrics.LastResultFound != nil {
		t := *metrics.LastResultFound
		metricsCopy.LastResultFound = &t
	}

	return &metricsCopy, nil
}

// SetStrategy sets the work distribution strategy
func (p *WorkerPool) SetStrategy(strategy interfaces.DistributionStrategy) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.strategy = strategy
}

// GetStrategy returns the current distribution strategy
func (p *WorkerPool) GetStrategy() interfaces.DistributionStrategy {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.strategy
}

// IsRunning returns whether the pool is running
func (p *WorkerPool) IsRunning() bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.running
}

// NewPoolMetrics creates new pool metrics
func NewPoolMetrics() *PoolMetrics {
	return &PoolMetrics{
		workerMetrics: make(map[string]*interfaces.WorkerMetrics),
	}
}
