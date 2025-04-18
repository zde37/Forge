package validation

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/zde37/forge/interfaces"
)

// Pipeline implements the ValidationPipeline interface
type Pipeline struct {
	mu               sync.RWMutex
	validators       []interfaces.Validator
	stopOnFirstError bool
	mode             ExecutionMode
	metrics          *PipelineMetrics
}

// ExecutionMode defines how validators are executed
type ExecutionMode string

const (
	// ModeSequential executes validators one after another
	ModeSequential ExecutionMode = "sequential"

	// ModeParallel executes validators concurrently
	ModeParallel ExecutionMode = "parallel"
)

// PipelineMetrics tracks validation pipeline statistics
type PipelineMetrics struct {
	mu                    sync.RWMutex
	totalValidations      uint64
	successfulValidations uint64
	failedValidations     uint64
	totalDuration         time.Duration
	averageDuration       time.Duration
	validatorMetrics      map[string]*ValidatorStats
}

// ValidatorStats contains statistics for a specific validator
type ValidatorStats struct {
	Executions    uint64
	Successes     uint64
	Failures      uint64
	TotalDuration time.Duration
	AvgDuration   time.Duration
}

// NewPipeline creates a new validation pipeline
func NewPipeline(mode ExecutionMode) *Pipeline {
	return &Pipeline{
		validators:       []interfaces.Validator{},
		stopOnFirstError: true,
		mode:             mode,
		metrics:          NewPipelineMetrics(),
	}
}

// NewSequentialPipeline creates a pipeline that executes validators sequentially
func NewSequentialPipeline() *Pipeline {
	return NewPipeline(ModeSequential)
}

// NewParallelPipeline creates a pipeline that executes validators in parallel
func NewParallelPipeline() *Pipeline {
	return NewPipeline(ModeParallel)
}

// AddValidator adds a validator to the pipeline
func (p *Pipeline) AddValidator(validator interfaces.Validator) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if validator == nil {
		return fmt.Errorf("validator cannot be nil")
	}

	// Check for duplicate validator names
	for _, v := range p.validators {
		if v.GetName() == validator.GetName() {
			return fmt.Errorf("validator with name '%s' already exists", validator.GetName())
		}
	}

	p.validators = append(p.validators, validator)

	// Initialize metrics for this validator
	p.metrics.mu.Lock()
	p.metrics.validatorMetrics[validator.GetName()] = &ValidatorStats{}
	p.metrics.mu.Unlock()

	return nil
}

// RemoveValidator removes a validator by name
func (p *Pipeline) RemoveValidator(name string) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	for i, v := range p.validators {
		if v.GetName() == name {
			p.validators = append(p.validators[:i], p.validators[i+1:]...)

			// Remove metrics for this validator
			p.metrics.mu.Lock()
			delete(p.metrics.validatorMetrics, name)
			p.metrics.mu.Unlock()

			return nil
		}
	}

	return fmt.Errorf("validator '%s' not found", name)
}

// GetValidators returns all validators in the pipeline
func (p *Pipeline) GetValidators() []interfaces.Validator {
	p.mu.RLock()
	defer p.mu.RUnlock()

	// Return a copy to prevent external modification
	result := make([]interfaces.Validator, len(p.validators))
	copy(result, p.validators)
	return result
}

// Execute runs all validators on the block
func (p *Pipeline) Execute(ctx context.Context, block interfaces.Block) interfaces.ValidationResult {
	p.mu.RLock()
	mode := p.mode
	stopOnFirstError := p.stopOnFirstError
	validators := make([]interfaces.Validator, len(p.validators))
	copy(validators, p.validators)
	p.mu.RUnlock()

	start := time.Now()

	var result interfaces.ValidationResult
	if mode == ModeParallel {
		result = p.executeParallel(ctx, block, validators, stopOnFirstError)
	} else {
		result = p.executeSequential(ctx, block, validators, stopOnFirstError)
	}

	duration := time.Since(start)
	p.updateMetrics(result.Valid, duration)

	result.Duration = int64(duration)
	return result
}

// ExecuteParallel runs validators concurrently
func (p *Pipeline) ExecuteParallel(ctx context.Context, block interfaces.Block) interfaces.ValidationResult {
	p.mu.RLock()
	validators := make([]interfaces.Validator, len(p.validators))
	copy(validators, p.validators)
	stopOnFirstError := p.stopOnFirstError
	p.mu.RUnlock()

	start := time.Now()
	result := p.executeParallel(ctx, block, validators, stopOnFirstError)
	duration := time.Since(start)
	result.Duration = int64(duration)

	p.updateMetrics(result.Valid, duration)
	return result
}

// executeSequential runs validators one after another
func (p *Pipeline) executeSequential(ctx context.Context, block interfaces.Block, validators []interfaces.Validator, stopOnFirstError bool) interfaces.ValidationResult {
	result := interfaces.ValidationResult{
		Valid:         true,
		Score:         100.0,
		Errors:        []interfaces.ValidationError{},
		Details:       make(map[string]any),
		ValidatorName: "pipeline",
	}

	for _, validator := range validators {
		// Skip disabled validators
		if !validator.IsEnabled() {
			continue
		}

		// Check context cancellation
		select {
		case <-ctx.Done():
			result.Valid = false
			result.Errors = append(result.Errors, interfaces.ValidationError{
				Code:    "CONTEXT_CANCELLED",
				Message: ctx.Err().Error(),
			})
			return result
		default:
		}

		// Execute validator
		start := time.Now()
		vResult := validator.Validate(ctx, block)
		duration := time.Since(start)

		// Update validator metrics
		p.updateValidatorMetrics(validator.GetName(), vResult.Valid, duration)

		// Store result details
		result.Details[validator.GetName()] = vResult

		if !vResult.Valid {
			result.Valid = false
			result.Score = min(result.Score, vResult.Score)
			result.Errors = append(result.Errors, vResult.Errors...)

			if stopOnFirstError {
				return result
			}
		}
	}

	return result
}

// executeParallel runs validators concurrently
func (p *Pipeline) executeParallel(ctx context.Context, block interfaces.Block, validators []interfaces.Validator, stopOnFirstError bool) interfaces.ValidationResult {
	result := interfaces.ValidationResult{
		Valid:         true,
		Score:         100.0,
		Errors:        []interfaces.ValidationError{},
		Details:       make(map[string]any),
		ValidatorName: "pipeline",
	}

	// Filter enabled validators
	enabledValidators := make([]interfaces.Validator, 0, len(validators))
	for _, v := range validators {
		if v.IsEnabled() {
			enabledValidators = append(enabledValidators, v)
		}
	}

	if len(enabledValidators) == 0 {
		return result
	}

	// Channel for results
	type validationResult struct {
		name     string
		result   interfaces.ValidationResult
		duration time.Duration
	}
	resultChan := make(chan validationResult, len(enabledValidators))

	// Context for early cancellation
	cancelCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	// Launch validators concurrently
	var wg sync.WaitGroup
	for _, validator := range enabledValidators {
		wg.Add(1)
		go func(v interfaces.Validator) {
			defer wg.Done()

			start := time.Now()
			vResult := v.Validate(cancelCtx, block)
			duration := time.Since(start)

			select {
			case resultChan <- validationResult{
				name:     v.GetName(),
				result:   vResult,
				duration: duration,
			}:
			case <-cancelCtx.Done():
				// Context cancelled, don't send result
			}
		}(validator)
	}

	// Wait for all validators to complete
	go func() {
		wg.Wait()
		close(resultChan)
	}()

	// Collect results
	for vr := range resultChan {
		// Update validator metrics
		p.updateValidatorMetrics(vr.name, vr.result.Valid, vr.duration)

		// Store result details
		result.Details[vr.name] = vr.result

		if !vr.result.Valid {
			result.Valid = false
			result.Score = min(result.Score, vr.result.Score)
			result.Errors = append(result.Errors, vr.result.Errors...)

			if stopOnFirstError {
				cancel() // Cancel remaining validators
			}
		}
	}

	return result
}

// SetStopOnFirstError sets whether to stop validation on first error
func (p *Pipeline) SetStopOnFirstError(stop bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.stopOnFirstError = stop
}

// SetMode sets the execution mode (sequential or parallel)
func (p *Pipeline) SetMode(mode ExecutionMode) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.mode = mode
}

// GetMetrics returns pipeline metrics
func (p *Pipeline) GetMetrics() interfaces.ValidatorMetrics {
	p.metrics.mu.RLock()
	defer p.metrics.mu.RUnlock()

	return interfaces.ValidatorMetrics{
		TotalValidations:      p.metrics.totalValidations,
		PassedValidations:     p.metrics.successfulValidations,
		FailedValidations:     p.metrics.failedValidations,
		AverageValidationTime: int64(p.metrics.averageDuration),
	}
}

// GetValidatorStats returns statistics for a specific validator
func (p *Pipeline) GetValidatorStats(name string) (*ValidatorStats, error) {
	p.metrics.mu.RLock()
	defer p.metrics.mu.RUnlock()

	stats, exists := p.metrics.validatorMetrics[name]
	if !exists {
		return nil, fmt.Errorf("validator '%s' not found", name)
	}

	// Return a copy
	return &ValidatorStats{
		Executions:    stats.Executions,
		Successes:     stats.Successes,
		Failures:      stats.Failures,
		TotalDuration: stats.TotalDuration,
		AvgDuration:   stats.AvgDuration,
	}, nil
}

// updateMetrics updates pipeline-level metrics
func (p *Pipeline) updateMetrics(valid bool, duration time.Duration) {
	p.metrics.mu.Lock()
	defer p.metrics.mu.Unlock()

	p.metrics.totalValidations++
	if valid {
		p.metrics.successfulValidations++
	} else {
		p.metrics.failedValidations++
	}

	p.metrics.totalDuration += duration
	p.metrics.averageDuration = time.Duration(int64(p.metrics.totalDuration) / int64(p.metrics.totalValidations))
}

// updateValidatorMetrics updates metrics for a specific validator
func (p *Pipeline) updateValidatorMetrics(name string, valid bool, duration time.Duration) {
	p.metrics.mu.Lock()
	defer p.metrics.mu.Unlock()

	stats, exists := p.metrics.validatorMetrics[name]
	if !exists {
		stats = &ValidatorStats{}
		p.metrics.validatorMetrics[name] = stats
	}

	stats.Executions++
	if valid {
		stats.Successes++
	} else {
		stats.Failures++
	}

	stats.TotalDuration += duration
	stats.AvgDuration = time.Duration(int64(stats.TotalDuration) / int64(stats.Executions))
}

// NewPipelineMetrics creates new pipeline metrics
func NewPipelineMetrics() *PipelineMetrics {
	return &PipelineMetrics{
		validatorMetrics: make(map[string]*ValidatorStats),
	}
}

// Helper function to get minimum of two float64 values
func min(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}
