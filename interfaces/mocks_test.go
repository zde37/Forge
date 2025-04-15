package interfaces_test

import (
	"context"
	"crypto/sha256"
	"sync"
	"time"

	"github.com/zde37/forge/interfaces"
)

// Mock implementations for testing interfaces

// mockConsensus implements the Consensus interface
type mockConsensus struct {
	consensusType string
	difficulty    any
	validators    []interfaces.Validator
	workers       []interfaces.Worker
	mu            sync.RWMutex
}

func (c *mockConsensus) Start(ctx context.Context) error                     { return nil }
func (c *mockConsensus) Stop() error                                         { return nil }
func (c *mockConsensus) ValidateBlock(block interfaces.Block) error          { return nil }
func (c *mockConsensus) ProposeBlock(data []byte) (interfaces.Block, error)  { return &mockBlock{data: data}, nil }
func (c *mockConsensus) GetDifficulty() any                                  { return c.difficulty }
func (c *mockConsensus) AdjustDifficulty(blocks []interfaces.Block) error    { return nil }
func (c *mockConsensus) GetConsensusType() string                            { return c.consensusType }
func (c *mockConsensus) GetStatus() interfaces.ConsensusStatus {
	return interfaces.ConsensusStatus{
		Active:       true,
		Health:       interfaces.HealthHealthy,
		Participants: len(c.workers),
	}
}
func (c *mockConsensus) RegisterValidator(v interfaces.Validator) error {
	c.validators = append(c.validators, v)
	return nil
}
func (c *mockConsensus) RegisterWorker(w interfaces.Worker) error {
	c.workers = append(c.workers, w)
	return nil
}
func (c *mockConsensus) OnBlockAccepted(block interfaces.Block) error          { return nil }
func (c *mockConsensus) OnBlockRejected(block interfaces.Block, err error) error { return nil }
func (c *mockConsensus) GetMetrics() interfaces.ConsensusMetrics {
	return interfaces.ConsensusMetrics{}
}

// mockBlock implements the Block interface
type mockBlock struct {
	mu         sync.RWMutex
	index      uint64
	timestamp  time.Time
	prevHash   string
	hash       string
	data       []byte
	nonce      uint64
	difficulty any
	proof      []byte
	proposer   string
	metadata   map[string]any
}

func (b *mockBlock) GetIndex() uint64                    { return b.index }
func (b *mockBlock) GetTimestamp() time.Time             { return b.timestamp }
func (b *mockBlock) GetPreviousHash() string             { return b.prevHash }
func (b *mockBlock) GetHash() string                     { b.mu.RLock(); defer b.mu.RUnlock(); return b.hash }
func (b *mockBlock) SetHash(hash string)                 { b.mu.Lock(); defer b.mu.Unlock(); b.hash = hash }
func (b *mockBlock) GetData() []byte                     { return b.data }
func (b *mockBlock) SetData(data []byte)                 { b.data = data }
func (b *mockBlock) GetNonce() uint64                    { return b.nonce }
func (b *mockBlock) SetNonce(nonce uint64)               { b.nonce = nonce }
func (b *mockBlock) GetDifficulty() any                  { return b.difficulty }
func (b *mockBlock) SetDifficulty(difficulty any)        { b.difficulty = difficulty }
func (b *mockBlock) GetProof() []byte                    { return b.proof }
func (b *mockBlock) SetProof(proof []byte)               { b.proof = proof }
func (b *mockBlock) GetProposer() string                 { return b.proposer }
func (b *mockBlock) SetProposer(proposer string)         { b.proposer = proposer }
func (b *mockBlock) Validate() error                     { return nil }
func (b *mockBlock) Clone() interfaces.Block             { return &mockBlock{index: b.index} }
func (b *mockBlock) Serialize() ([]byte, error)          { return b.data, nil }
func (b *mockBlock) GetSize() int                        { return len(b.data) }
func (b *mockBlock) GetMetadata() map[string]any         { return b.metadata }
func (b *mockBlock) SetMetadata(metadata map[string]any) { b.metadata = metadata }

// mockHashable implements the Hashable interface
type mockHashable struct {
	data       []byte
	cachedHash []byte
}

func (h *mockHashable) GetHashableBytes() ([]byte, error) { return h.data, nil }
func (h *mockHashable) GetHashAlgorithm() string          { return "SHA256" }
func (h *mockHashable) ComputeHash() ([]byte, error) {
	hasher := sha256.New()
	hasher.Write(h.data)
	return hasher.Sum(nil), nil
}
func (h *mockHashable) GetCachedHash() []byte            { return h.cachedHash }
func (h *mockHashable) InvalidateCache()                 { h.cachedHash = nil }
func (h *mockHashable) Verify(hash []byte) (bool, error) {
	computed, err := h.ComputeHash()
	if err != nil {
		return false, err
	}
	if len(computed) != len(hash) {
		return false, nil
	}
	for i := range computed {
		if computed[i] != hash[i] {
			return false, nil
		}
	}
	return true, nil
}

// mockHasher implements the Hasher interface
type mockHasher struct {
	algorithm string
	hashSize  int
}

func (h *mockHasher) Hash(data []byte) ([]byte, error) {
	hasher := sha256.New()
	hasher.Write(data)
	return hasher.Sum(nil), nil
}
func (h *mockHasher) HashMultiple(data ...[]byte) ([]byte, error) {
	hasher := sha256.New()
	for _, d := range data {
		hasher.Write(d)
	}
	return hasher.Sum(nil), nil
}
func (h *mockHasher) GetAlgorithm() string       { return h.algorithm }
func (h *mockHasher) GetHashSize() int           { return h.hashSize }
func (h *mockHasher) IsSecure() bool             { return true }
func (h *mockHasher) Reset()                     {}
func (h *mockHasher) Clone() interfaces.Hasher   { return &mockHasher{algorithm: h.algorithm, hashSize: h.hashSize} }

// mockValidator implements the Validator interface
type mockValidator struct {
	name     string
	priority int
	enabled  bool
}

func (v *mockValidator) Validate(ctx context.Context, block interfaces.Block) interfaces.ValidationResult {
	return interfaces.ValidationResult{
		Valid:         true,
		Score:         100.0,
		ValidatorName: v.name,
	}
}
func (v *mockValidator) ValidateChain(ctx context.Context, blocks []interfaces.Block) interfaces.ValidationResult {
	return interfaces.ValidationResult{
		Valid:         true,
		Score:         100.0,
		ValidatorName: v.name,
	}
}
func (v *mockValidator) GetName() string                                  { return v.name }
func (v *mockValidator) GetPriority() int                                 { return v.priority }
func (v *mockValidator) IsEnabled() bool                                  { return v.enabled }
func (v *mockValidator) SetEnabled(e bool)                                { v.enabled = e }
func (v *mockValidator) CanValidateAsync() bool                           { return true }
func (v *mockValidator) GetValidationRules() []interfaces.ValidationRule  { return nil }
func (v *mockValidator) GetMetrics() interfaces.ValidatorMetrics          { return interfaces.ValidatorMetrics{} }

// mockWorker implements the Worker interface
type mockWorker struct {
	id         string
	address    string
	running    bool
	throughput float64
	workers    int
	listeners  []interfaces.WorkerListener
	mu         sync.RWMutex
}

func (w *mockWorker) Start(ctx context.Context) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.running = true
	return nil
}
func (w *mockWorker) Stop() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.running = false
	return nil
}
func (w *mockWorker) Process(ctx context.Context, work interfaces.WorkPackage) (interfaces.WorkResult, error) {
	return &mockWorkResult{jobID: work.GetJobID()}, nil
}
func (w *mockWorker) GetThroughput() float64                          { return w.throughput }
func (w *mockWorker) GetWorkerCount() int                           { return w.workers }
func (w *mockWorker) SetWorkerCount(count int) error                { w.workers = count; return nil }
func (w *mockWorker) GetID() string                                 { return w.id }
func (w *mockWorker) GetAddress() string                            { return w.address }
func (w *mockWorker) SetAddress(address string) error               { w.address = address; return nil }
func (w *mockWorker) IsRunning() bool                               { w.mu.RLock(); defer w.mu.RUnlock(); return w.running }
func (w *mockWorker) GetMetrics() interfaces.WorkerMetrics          { return interfaces.WorkerMetrics{CurrentThroughput: w.throughput} }
func (w *mockWorker) RegisterListener(l interfaces.WorkerListener)  { w.listeners = append(w.listeners, l) }
func (w *mockWorker) UnregisterListener(l interfaces.WorkerListener) {}

// mockWorkPackage implements the WorkPackage interface
type mockWorkPackage struct {
	block      interfaces.Block
	target     []byte
	difficulty uint64
	params     map[string]any
	jobID      string
	createdAt  time.Time
}

func (w *mockWorkPackage) GetBlockTemplate() interfaces.Block  { return w.block }
func (w *mockWorkPackage) GetTarget() []byte                   { return w.target }
func (w *mockWorkPackage) GetDifficulty() uint64               { return w.difficulty }
func (w *mockWorkPackage) GetParameters() map[string]any       { return w.params }
func (w *mockWorkPackage) SetParameters(p map[string]any)      { w.params = p }
func (w *mockWorkPackage) GetTimeout() time.Duration           { return 30 * time.Second }
func (w *mockWorkPackage) GetJobID() string                    { return w.jobID }
func (w *mockWorkPackage) GetCreatedAt() time.Time             { return w.createdAt }
func (w *mockWorkPackage) IsStale() bool                       { return false }
func (w *mockWorkPackage) Validate() error                     { return nil }

// mockWorkResult implements the WorkResult interface
type mockWorkResult struct {
	block      interfaces.Block
	proof      []byte
	metadata   map[string]any
	duration   time.Duration
	throughput float64
	workerID   string
	jobID      string
	timestamp  time.Time
}

func (r *mockWorkResult) GetBlock() interfaces.Block           { return r.block }
func (r *mockWorkResult) GetProof() []byte                     { return r.proof }
func (r *mockWorkResult) GetMetadata() map[string]any          { return r.metadata }
func (r *mockWorkResult) GetDuration() time.Duration           { return r.duration }
func (r *mockWorkResult) GetThroughput() float64               { return r.throughput }
func (r *mockWorkResult) GetWorkerID() string                  { return r.workerID }
func (r *mockWorkResult) GetJobID() string                     { return r.jobID }
func (r *mockWorkResult) GetTimestamp() time.Time              { return r.timestamp }
func (r *mockWorkResult) Verify() error                        { return nil }

// mockValidationPipeline implements the ValidationPipeline interface
type mockValidationPipeline struct {
	validators       []interfaces.Validator
	stopOnFirstError bool
}

func (p *mockValidationPipeline) AddValidator(v interfaces.Validator) error {
	p.validators = append(p.validators, v)
	return nil
}
func (p *mockValidationPipeline) RemoveValidator(name string) error { return nil }
func (p *mockValidationPipeline) GetValidators() []interfaces.Validator { return p.validators }
func (p *mockValidationPipeline) Execute(ctx context.Context, block interfaces.Block) interfaces.ValidationResult {
	return interfaces.ValidationResult{Valid: true, Score: 100}
}
func (p *mockValidationPipeline) ExecuteParallel(ctx context.Context, block interfaces.Block) interfaces.ValidationResult {
	return interfaces.ValidationResult{Valid: true, Score: 100}
}
func (p *mockValidationPipeline) SetStopOnFirstError(stop bool) { p.stopOnFirstError = stop }
func (p *mockValidationPipeline) GetMetrics() interfaces.ValidatorMetrics {
	return interfaces.ValidatorMetrics{}
}

// mockWorkerPool implements the WorkerPool interface
type mockWorkerPool struct {
	workers []interfaces.Worker
}

func (p *mockWorkerPool) AddWorker(worker interfaces.Worker) error {
	p.workers = append(p.workers, worker)
	return nil
}
func (p *mockWorkerPool) RemoveWorker(workerID string) error        { return nil }
func (p *mockWorkerPool) GetWorkers() []interfaces.Worker           { return p.workers }
func (p *mockWorkerPool) DistributeWork(work interfaces.WorkPackage) error { return nil }
func (p *mockWorkerPool) SubmitResult(workerID string, result interfaces.WorkResult) error { return nil }
func (p *mockWorkerPool) GetPoolThroughput() float64 {
	var total float64
	for _, w := range p.workers {
		total += w.GetThroughput()
	}
	return total
}
func (p *mockWorkerPool) GetPoolMetrics() interfaces.PoolMetrics {
	return interfaces.PoolMetrics{
		TotalWorkers:   len(p.workers),
		PoolThroughput: p.GetPoolThroughput(),
	}
}
func (p *mockWorkerPool) SetStrategy(strategy interfaces.DistributionStrategy) {}

// mockWorkerListener implements the WorkerListener interface
type mockWorkerListener struct {
	lastJobStarted   string
	lastIterations   uint64
	resultsCompleted int
}

func (l *mockWorkerListener) OnWorkStarted(jobID string)       { l.lastJobStarted = jobID }
func (l *mockWorkerListener) OnWorkProgress(jobID string, progress interfaces.WorkProgress) {
	l.lastIterations = progress.Iterations
}
func (l *mockWorkerListener) OnWorkCompleted(result interfaces.WorkResult) { l.resultsCompleted++ }
func (l *mockWorkerListener) OnWorkFailed(jobID string, err error)     {}
func (l *mockWorkerListener) OnWorkCancelled(jobID string)             {}