package state

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/zde37/forge/interfaces"
	"maps"
)

const (
	// StateKeyPrefix is the prefix for state keys in storage
	StateKeyPrefix = "state:"

	// SnapshotKeyPrefix is the prefix for snapshot keys in storage
	SnapshotKeyPrefix = "snapshot:"
)

// Manager implements the StateManager interface
type Manager struct {
	mu        sync.RWMutex
	storage   interfaces.Storage
	state     map[string]any
	snapshots map[string]*Snapshot
	hooks     *SyncHooks
}

// Snapshot represents a state snapshot
type Snapshot struct {
	ID        string
	Timestamp time.Time
	State     map[string]any
	Hash      []byte
}

// SyncHooks contains hooks for state synchronization
type SyncHooks struct {
	mu               sync.RWMutex
	beforeTransition []func(transition interfaces.StateTransition) error
	afterTransition  []func(transition interfaces.StateTransition)
	beforeSnapshot   []func() error
	afterSnapshot    []func(snapshotID string)
}

// NewManager creates a new state manager
func NewManager(storage interfaces.Storage) *Manager {
	return &Manager{
		storage:   storage,
		state:     make(map[string]any),
		snapshots: make(map[string]*Snapshot),
		hooks:     NewSyncHooks(),
	}
}

// GetState retrieves a state value
func (m *Manager) GetState(key string) (any, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	value, exists := m.state[key]
	if !exists {
		return nil, fmt.Errorf("state key '%s' not found", key)
	}

	return value, nil
}

// SetState sets a state value
func (m *Manager) SetState(key string, value any) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.state[key] = value

	// Persist to storage
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("failed to marshal state: %w", err)
	}

	if err := m.storage.Put([]byte(StateKeyPrefix+key), data); err != nil {
		return fmt.Errorf("failed to persist state: %w", err)
	}

	return nil
}

// DeleteState removes a state value
func (m *Manager) DeleteState(key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Check if key exists before deletion
	if _, exists := m.state[key]; !exists {
		return fmt.Errorf("state key '%s' not found", key)
	}

	delete(m.state, key)

	// Remove from storage
	if err := m.storage.Delete([]byte(StateKeyPrefix + key)); err != nil {
		return fmt.Errorf("failed to delete state from storage: %w", err)
	}

	return nil
}

// CreateSnapshot creates a new state snapshot
func (m *Manager) CreateSnapshot() (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Run before-snapshot hooks
	if err := m.hooks.runBeforeSnapshot(); err != nil {
		return "", fmt.Errorf("before-snapshot hook failed: %w", err)
	}

	// Create snapshot ID
	snapshotID := fmt.Sprintf("snapshot-%d", time.Now().UnixNano())

	// Deep copy the state
	stateCopy := make(map[string]any)
	maps.Copy(stateCopy, m.state)

	// Calculate state hash
	hash, err := m.calculateStateHashLocked()
	if err != nil {
		return "", fmt.Errorf("failed to calculate state hash: %w", err)
	}

	snapshot := &Snapshot{
		ID:        snapshotID,
		Timestamp: time.Now(),
		State:     stateCopy,
		Hash:      hash,
	}

	// Store snapshot
	m.snapshots[snapshotID] = snapshot

	// Persist snapshot to storage
	snapshotData, err := json.Marshal(snapshot)
	if err != nil {
		return "", fmt.Errorf("failed to marshal snapshot: %w", err)
	}

	if err := m.storage.Put([]byte(SnapshotKeyPrefix+snapshotID), snapshotData); err != nil {
		return "", fmt.Errorf("failed to persist snapshot: %w", err)
	}

	// Run after-snapshot hooks
	m.hooks.runAfterSnapshot(snapshotID)

	return snapshotID, nil
}

// RestoreSnapshot restores state from a snapshot
func (m *Manager) RestoreSnapshot(snapshotID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	snapshot, exists := m.snapshots[snapshotID]
	if !exists {
		// Try loading from storage
		data, err := m.storage.Get([]byte(SnapshotKeyPrefix + snapshotID))
		if err != nil {
			return fmt.Errorf("snapshot '%s' not found", snapshotID)
		}

		snapshot = &Snapshot{}
		if err := json.Unmarshal(data, snapshot); err != nil {
			return fmt.Errorf("failed to unmarshal snapshot: %w", err)
		}

		m.snapshots[snapshotID] = snapshot
	}

	// Deep copy snapshot state
	m.state = make(map[string]any)
	maps.Copy(m.state, snapshot.State)

	// Persist restored state
	for key, value := range m.state {
		data, err := json.Marshal(value)
		if err != nil {
			return fmt.Errorf("failed to marshal state value: %w", err)
		}

		if err := m.storage.Put([]byte(StateKeyPrefix+key), data); err != nil {
			return fmt.Errorf("failed to persist restored state: %w", err)
		}
	}

	return nil
}

// ListSnapshots returns all snapshot IDs
func (m *Manager) ListSnapshots() ([]string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	snapshots := make([]string, 0, len(m.snapshots))
	for id := range m.snapshots {
		snapshots = append(snapshots, id)
	}

	return snapshots, nil
}

// DeleteSnapshot deletes a snapshot
func (m *Manager) DeleteSnapshot(snapshotID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Check if snapshot exists before deletion
	if _, exists := m.snapshots[snapshotID]; !exists {
		return fmt.Errorf("snapshot '%s' not found", snapshotID)
	}

	delete(m.snapshots, snapshotID)

	// Remove from storage
	if err := m.storage.Delete([]byte(SnapshotKeyPrefix + snapshotID)); err != nil {
		return fmt.Errorf("failed to delete snapshot from storage: %w", err)
	}

	return nil
}

// BeginStateTransition creates a new state transition
func (m *Manager) BeginStateTransition() interfaces.StateTransition {
	return &StateTransitionImpl{
		manager: m,
		changes: make(map[string]interfaces.StateChange),
	}
}

// ApplyStateTransition applies a state transition
func (m *Manager) ApplyStateTransition(transition interfaces.StateTransition) error {
	// Run before-transition hooks
	if err := m.hooks.runBeforeTransition(transition); err != nil {
		return fmt.Errorf("before-transition hook failed: %w", err)
	}

	// Apply the transition
	if err := transition.Apply(); err != nil {
		return fmt.Errorf("failed to apply transition: %w", err)
	}

	// Run after-transition hooks
	m.hooks.runAfterTransition(transition)

	return nil
}

// ValidateState validates the current state
func (m *Manager) ValidateState() error {
	m.mu.RLock()
	defer m.mu.RUnlock()

	// Basic validation: ensure all state values can be marshaled
	for key, value := range m.state {
		if _, err := json.Marshal(value); err != nil {
			return fmt.Errorf("invalid state value for key '%s': %w", key, err)
		}
	}

	return nil
}

// GetStateHash returns the hash of the current state
func (m *Manager) GetStateHash() ([]byte, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return m.calculateStateHashLocked()
}

// calculateStateHashLocked calculates the hash of the current state (must be called with lock held)
func (m *Manager) calculateStateHashLocked() ([]byte, error) {
	// Serialize state to JSON
	data, err := json.Marshal(m.state)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal state: %w", err)
	}

	// Calculate SHA-256 hash
	hash := sha256.Sum256(data)
	return hash[:], nil
}

// AddBeforeTransitionHook adds a hook to run before state transitions
func (m *Manager) AddBeforeTransitionHook(hook func(transition interfaces.StateTransition) error) {
	m.hooks.AddBeforeTransition(hook)
}

// AddAfterTransitionHook adds a hook to run after state transitions
func (m *Manager) AddAfterTransitionHook(hook func(transition interfaces.StateTransition)) {
	m.hooks.AddAfterTransition(hook)
}

// AddBeforeSnapshotHook adds a hook to run before snapshots
func (m *Manager) AddBeforeSnapshotHook(hook func() error) {
	m.hooks.AddBeforeSnapshot(hook)
}

// AddAfterSnapshotHook adds a hook to run after snapshots
func (m *Manager) AddAfterSnapshotHook(hook func(snapshotID string)) {
	m.hooks.AddAfterSnapshot(hook)
}

// StateTransitionImpl implements the StateTransition interface
type StateTransitionImpl struct {
	manager    *Manager
	changes    map[string]interfaces.StateChange
	applied    bool
	rolledBack bool
}

// AddChange adds a state change to the transition
func (t *StateTransitionImpl) AddChange(key string, oldValue, newValue any) {
	t.changes[key] = interfaces.StateChange{
		Key:      key,
		OldValue: oldValue,
		NewValue: newValue,
		Applied:  false,
	}
}

// GetChanges returns all changes in the transition
func (t *StateTransitionImpl) GetChanges() map[string]interfaces.StateChange {
	// Return a copy
	changes := make(map[string]interfaces.StateChange)
	maps.Copy(changes, t.changes)
	return changes
}

// Validate validates the transition
func (t *StateTransitionImpl) Validate() error {
	// Ensure all values can be marshaled
	for key, change := range t.changes {
		if _, err := json.Marshal(change.NewValue); err != nil {
			return fmt.Errorf("invalid new value for key '%s': %w", key, err)
		}
	}

	return nil
}

// Apply applies the transition
func (t *StateTransitionImpl) Apply() error {
	if t.applied {
		return fmt.Errorf("transition already applied")
	}

	if t.rolledBack {
		return fmt.Errorf("transition has been rolled back")
	}

	// Validate first
	if err := t.Validate(); err != nil {
		return err
	}

	t.manager.mu.Lock()
	defer t.manager.mu.Unlock()

	// Apply all changes
	for key, change := range t.changes {
		t.manager.state[key] = change.NewValue

		// Persist to storage
		data, err := json.Marshal(change.NewValue)
		if err != nil {
			return fmt.Errorf("failed to marshal state: %w", err)
		}

		if err := t.manager.storage.Put([]byte(StateKeyPrefix+key), data); err != nil {
			return fmt.Errorf("failed to persist state: %w", err)
		}

		// Mark as applied
		change.Applied = true
		t.changes[key] = change
	}

	t.applied = true
	return nil
}

// Rollback rolls back the transition
func (t *StateTransitionImpl) Rollback() error {
	if !t.applied {
		return fmt.Errorf("transition not applied yet")
	}

	if t.rolledBack {
		return fmt.Errorf("transition already rolled back")
	}

	t.manager.mu.Lock()
	defer t.manager.mu.Unlock()

	// Rollback all changes
	for key, change := range t.changes {
		if change.Applied {
			t.manager.state[key] = change.OldValue

			// Persist to storage
			data, err := json.Marshal(change.OldValue)
			if err != nil {
				return fmt.Errorf("failed to marshal state: %w", err)
			}

			if err := t.manager.storage.Put([]byte(StateKeyPrefix+key), data); err != nil {
				return fmt.Errorf("failed to persist state: %w", err)
			}
		}
	}

	t.rolledBack = true
	return nil
}

// NewSyncHooks creates new synchronization hooks
func NewSyncHooks() *SyncHooks {
	return &SyncHooks{
		beforeTransition: []func(transition interfaces.StateTransition) error{},
		afterTransition:  []func(transition interfaces.StateTransition){},
		beforeSnapshot:   []func() error{},
		afterSnapshot:    []func(snapshotID string){},
	}
}

// AddBeforeTransition adds a before-transition hook
func (h *SyncHooks) AddBeforeTransition(hook func(transition interfaces.StateTransition) error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.beforeTransition = append(h.beforeTransition, hook)
}

// AddAfterTransition adds an after-transition hook
func (h *SyncHooks) AddAfterTransition(hook func(transition interfaces.StateTransition)) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.afterTransition = append(h.afterTransition, hook)
}

// AddBeforeSnapshot adds a before-snapshot hook
func (h *SyncHooks) AddBeforeSnapshot(hook func() error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.beforeSnapshot = append(h.beforeSnapshot, hook)
}

// AddAfterSnapshot adds an after-snapshot hook
func (h *SyncHooks) AddAfterSnapshot(hook func(snapshotID string)) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.afterSnapshot = append(h.afterSnapshot, hook)
}

// runBeforeTransition runs all before-transition hooks
func (h *SyncHooks) runBeforeTransition(transition interfaces.StateTransition) error {
	h.mu.RLock()
	defer h.mu.RUnlock()

	for _, hook := range h.beforeTransition {
		if err := hook(transition); err != nil {
			return err
		}
	}

	return nil
}

// runAfterTransition runs all after-transition hooks
func (h *SyncHooks) runAfterTransition(transition interfaces.StateTransition) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	for _, hook := range h.afterTransition {
		hook(transition)
	}
}

// runBeforeSnapshot runs all before-snapshot hooks
func (h *SyncHooks) runBeforeSnapshot() error {
	h.mu.RLock()
	defer h.mu.RUnlock()

	for _, hook := range h.beforeSnapshot {
		if err := hook(); err != nil {
			return err
		}
	}

	return nil
}

// runAfterSnapshot runs all after-snapshot hooks
func (h *SyncHooks) runAfterSnapshot(snapshotID string) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	for _, hook := range h.afterSnapshot {
		hook(snapshotID)
	}
}
