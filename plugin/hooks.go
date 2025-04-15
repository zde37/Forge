package plugin

import (
	"context"
	"fmt"
	"sync"

	"github.com/zde37/forge/interfaces"
)

// HookPoint defines where hooks can be attached in the consensus flow
type HookPoint string

const (
	// Consensus lifecycle hooks
	HookBeforeConsensusStart HookPoint = "before_consensus_start"
	HookAfterConsensusStart  HookPoint = "after_consensus_start"
	HookBeforeConsensusStop  HookPoint = "before_consensus_stop"
	HookAfterConsensusStop   HookPoint = "after_consensus_stop"

	// Block processing hooks
	HookBeforeBlockPropose   HookPoint = "before_block_propose"
	HookAfterBlockPropose    HookPoint = "after_block_propose"
	HookBeforeBlockValidate  HookPoint = "before_block_validate"
	HookAfterBlockValidate   HookPoint = "after_block_validate"
	HookBeforeBlockAccept    HookPoint = "before_block_accept"
	HookAfterBlockAccept     HookPoint = "after_block_accept"
	HookBeforeBlockReject    HookPoint = "before_block_reject"
	HookAfterBlockReject     HookPoint = "after_block_reject"

	// Worker hooks (consensus work processing)
	HookBeforeWorkStart      HookPoint = "before_work_start"
	HookAfterWorkStart       HookPoint = "after_work_start"
	HookBeforeWorkStop       HookPoint = "before_work_stop"
	HookAfterWorkStop        HookPoint = "after_work_stop"
	HookOnSolutionFound      HookPoint = "on_solution_found"
	HookOnWorkProgress       HookPoint = "on_work_progress"

	// Difficulty adjustment hooks
	HookBeforeDifficultyAdjust HookPoint = "before_difficulty_adjust"
	HookAfterDifficultyAdjust  HookPoint = "after_difficulty_adjust"

	// Validation hooks
	HookBeforeValidation     HookPoint = "before_validation"
	HookAfterValidation      HookPoint = "after_validation"
	HookOnValidationFailure  HookPoint = "on_validation_failure"

	// Network hooks
	HookOnPeerConnect        HookPoint = "on_peer_connect"
	HookOnPeerDisconnect     HookPoint = "on_peer_disconnect"
	HookOnBlockReceived      HookPoint = "on_block_received"
	HookOnBlockBroadcast     HookPoint = "on_block_broadcast"
)

// Hook represents a function that can be executed at specific points
type Hook interface {
	// GetName returns the hook's name for identification
	GetName() string

	// GetPriority returns execution priority (lower executes first)
	GetPriority() int

	// Execute runs the hook with the provided data
	Execute(ctx context.Context, data any) error

	// ContinueOnError indicates if other hooks should run if this fails
	ContinueOnError() bool

	// IsEnabled checks if the hook is currently enabled
	IsEnabled() bool

	// SetEnabled enables or disables the hook
	SetEnabled(enabled bool)
}

// HookFunc is a simple function-based hook implementation
type HookFunc struct {
	name            string
	priority        int
	fn              func(ctx context.Context, data any) error
	continueOnError bool
	enabled         bool
	mu              sync.RWMutex
}

// NewHookFunc creates a new function-based hook
func NewHookFunc(name string, priority int, fn func(context.Context, any) error) *HookFunc {
	return &HookFunc{
		name:            name,
		priority:        priority,
		fn:              fn,
		continueOnError: true,
		enabled:         true,
	}
}

func (h *HookFunc) GetName() string     { return h.name }
func (h *HookFunc) GetPriority() int    { return h.priority }
func (h *HookFunc) ContinueOnError() bool { return h.continueOnError }

func (h *HookFunc) Execute(ctx context.Context, data any) error {
	h.mu.RLock()
	defer h.mu.RUnlock()

	if !h.enabled {
		return nil
	}

	return h.fn(ctx, data)
}

func (h *HookFunc) IsEnabled() bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.enabled
}

func (h *HookFunc) SetEnabled(enabled bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.enabled = enabled
}

// HookData contains data passed to hooks at various points
type HookData struct {
	Type      HookPoint      `json:"type"`
	Timestamp int64          `json:"timestamp"`
	Data      map[string]any `json:"data"`
}

// BlockHookData is passed to block-related hooks
type BlockHookData struct {
	HookData
	Block  interfaces.Block `json:"-"`
	Result any              `json:"result,omitempty"`
	Error  error            `json:"error,omitempty"`
}

// WorkerHookData is passed to worker-related hooks
type WorkerHookData struct {
	HookData
	JobID    string                  `json:"job_id"`
	Work     interfaces.WorkPackage  `json:"-"`
	Result   interfaces.WorkResult   `json:"-"`
	Progress WorkerProgress          `json:"progress,omitempty"`
}

// WorkerProgress contains work progress information
type WorkerProgress struct {
	Iterations uint64  `json:"iterations"`
	Throughput float64 `json:"throughput"`
	Elapsed    int64   `json:"elapsed_ns"`
}

// ValidationHookData is passed to validation hooks
type ValidationHookData struct {
	HookData
	Block      interfaces.Block              `json:"-"`
	Validator  interfaces.Validator          `json:"-"`
	Result     interfaces.ValidationResult   `json:"result"`
}

// DifficultyHookData is passed to difficulty adjustment hooks
type DifficultyHookData struct {
	HookData
	OldDifficulty any              `json:"old_difficulty"`
	NewDifficulty any              `json:"new_difficulty"`
	Blocks        []interfaces.Block `json:"-"`
	Reason        string           `json:"reason"`
}

// HookManager manages hook execution with proper ordering and error handling
type HookManager struct {
	mu    sync.RWMutex
	hooks map[HookPoint][]*hookEntry
}

type hookEntry struct {
	hook     Hook
	priority int
}

// NewHookManager creates a new hook manager
func NewHookManager() *HookManager {
	return &HookManager{
		hooks: make(map[HookPoint][]*hookEntry),
	}
}

// Register adds a hook to a specific point
func (m *HookManager) Register(point HookPoint, hook Hook) {
	m.mu.Lock()
	defer m.mu.Unlock()

	entry := &hookEntry{
		hook:     hook,
		priority: hook.GetPriority(),
	}

	hooks := m.hooks[point]

	// Insert in priority order
	inserted := false
	for i, h := range hooks {
		if entry.priority < h.priority {
			// Insert at position i
			hooks = append(hooks[:i], append([]*hookEntry{entry}, hooks[i:]...)...)
			inserted = true
			break
		}
	}

	if !inserted {
		hooks = append(hooks, entry)
	}

	m.hooks[point] = hooks
}

// Unregister removes a hook by name from a specific point
func (m *HookManager) Unregister(point HookPoint, name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	hooks := m.hooks[point]
	for i, h := range hooks {
		if h.hook.GetName() == name {
			m.hooks[point] = append(hooks[:i], hooks[i+1:]...)
			return nil
		}
	}

	return fmt.Errorf("hook '%s' not found at point '%s'", name, point)
}

// Execute runs all hooks for a specific point
func (m *HookManager) Execute(ctx context.Context, point HookPoint, data any) error {
	m.mu.RLock()
	hooks := make([]*hookEntry, len(m.hooks[point]))
	copy(hooks, m.hooks[point])
	m.mu.RUnlock()

	for _, entry := range hooks {
		if !entry.hook.IsEnabled() {
			continue
		}

		if err := entry.hook.Execute(ctx, data); err != nil {
			if !entry.hook.ContinueOnError() {
				return fmt.Errorf("hook '%s' failed at %s: %w",
					entry.hook.GetName(), point, err)
			}
			// Log error and continue
		}
	}

	return nil
}

// GetHooks returns all hooks for a specific point
func (m *HookManager) GetHooks(point HookPoint) []Hook {
	m.mu.RLock()
	defer m.mu.RUnlock()

	entries := m.hooks[point]
	result := make([]Hook, len(entries))
	for i, entry := range entries {
		result[i] = entry.hook
	}

	return result
}

// Clear removes all hooks from a specific point
func (m *HookManager) Clear(point HookPoint) {
	m.mu.Lock()
	defer m.mu.Unlock()

	delete(m.hooks, point)
}

// ClearAll removes all hooks
func (m *HookManager) ClearAll() {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.hooks = make(map[HookPoint][]*hookEntry)
}