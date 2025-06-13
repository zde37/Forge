package state

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/zde37/forge/interfaces"
	"github.com/zde37/forge/storage"
)

func TestNewManager(t *testing.T) {
	s := storage.NewMemoryStorage()
	manager := NewManager(s)

	require.NotNil(t, manager, "NewManager returned nil")
	assert.NotNil(t, manager.storage, "Storage should not be nil")
	assert.NotNil(t, manager.state, "State map should not be nil")
	assert.NotNil(t, manager.snapshots, "Snapshots map should not be nil")
	assert.NotNil(t, manager.hooks, "Hooks should not be nil")
}

func TestSetAndGetState(t *testing.T) {
	s := storage.NewMemoryStorage()
	manager := NewManager(s)

	key := "test-key"
	value := "test-value"

	err := manager.SetState(key, value)
	require.NoError(t, err, "SetState failed")

	retrievedValue, err := manager.GetState(key)
	require.NoError(t, err, "GetState failed")

	assert.Equal(t, value, retrievedValue, "Expected value mismatch")
}

func TestGetStateNonExistent(t *testing.T) {
	s := storage.NewMemoryStorage()
	manager := NewManager(s)

	_, err := manager.GetState("non-existent-key")
	require.Error(t, err, "Expected error for non-existent key")
	assert.Contains(t, err.Error(), "not found", "Expected 'not found' in error")
}

func TestSetStateComplexValue(t *testing.T) {
	s := storage.NewMemoryStorage()
	manager := NewManager(s)

	type testStruct struct {
		ID   int
		Name string
	}

	key := "complex-key"
	value := testStruct{ID: 1, Name: "test"}

	err := manager.SetState(key, value)
	require.NoError(t, err, "SetState failed")

	retrievedValue, err := manager.GetState(key)
	require.NoError(t, err, "GetState failed")

	assert.NotNil(t, retrievedValue, "Retrieved value should not be nil")
}

func TestDeleteState(t *testing.T) {
	s := storage.NewMemoryStorage()
	manager := NewManager(s)

	key := "delete-test"
	value := "delete-value"

	err := manager.SetState(key, value)
	require.NoError(t, err, "SetState failed")

	err = manager.DeleteState(key)
	require.NoError(t, err, "DeleteState failed")

	_, err = manager.GetState(key)
	require.Error(t, err, "Expected error after deleting state")
}

func TestDeleteStateNonExistent(t *testing.T) {
	s := storage.NewMemoryStorage()
	manager := NewManager(s)

	// Deleting non-existent key should error (strict API)
	err := manager.DeleteState("non-existent")
	require.Error(t, err, "should error when deleting non-existent key")
	assert.Contains(t, err.Error(), "state key 'non-existent' not found")
}

func TestCreateSnapshot(t *testing.T) {
	s := storage.NewMemoryStorage()
	manager := NewManager(s)

	require.NoError(t, manager.SetState("key1", "value1"))
	require.NoError(t, manager.SetState("key2", "value2"))

	snapshotID, err := manager.CreateSnapshot()
	require.NoError(t, err, "CreateSnapshot should not fail")

	assert.NotEmpty(t, snapshotID, "Snapshot ID should not be empty")
	assert.True(t, strings.HasPrefix(snapshotID, "snapshot-"), "Expected snapshot ID to have 'snapshot-' prefix, got: %s", snapshotID)
}

func TestRestoreSnapshot(t *testing.T) {
	s := storage.NewMemoryStorage()
	manager := NewManager(s)

	// Set initial state
	require.NoError(t, manager.SetState("key1", "value1"))
	require.NoError(t, manager.SetState("key2", "value2"))

	// Create snapshot
	snapshotID, err := manager.CreateSnapshot()
	require.NoError(t, err, "CreateSnapshot should not fail")

	// Modify state
	require.NoError(t, manager.SetState("key1", "modified"))
	require.NoError(t, manager.SetState("key3", "new-value"))

	// Restore snapshot
	err = manager.RestoreSnapshot(snapshotID)
	require.NoError(t, err, "RestoreSnapshot should not fail")

	// Verify restored state
	value1, err := manager.GetState("key1")
	require.NoError(t, err, "GetState should not fail")

	assert.Equal(t, "value1", value1, "Expected key1 to be 'value1'")

	value2, err := manager.GetState("key2")
	require.NoError(t, err, "GetState failed")

	assert.Equal(t, "value2", value2, "Expected key2 to be 'value2'")
}

func TestRestoreSnapshotNonExistent(t *testing.T) {
	s := storage.NewMemoryStorage()
	manager := NewManager(s)

	err := manager.RestoreSnapshot("non-existent-snapshot")
	require.Error(t, err, "Expected error for non-existent snapshot")
	assert.Contains(t, err.Error(), "not found", "Expected 'not found' in error")
}

func TestListSnapshots(t *testing.T) {
	s := storage.NewMemoryStorage()
	manager := NewManager(s)

	require.NoError(t, manager.SetState("key1", "value1"))

	snapshot1, err := manager.CreateSnapshot()
	require.NoError(t, err, "CreateSnapshot failed")

	snapshot2, err := manager.CreateSnapshot()
	require.NoError(t, err, "CreateSnapshot failed")

	snapshots, err := manager.ListSnapshots()
	require.NoError(t, err, "ListSnapshots failed")

	assert.Len(t, snapshots, 2, "Expected 2 snapshots")

	found1 := false
	found2 := false

	for _, id := range snapshots {
		if id == snapshot1 {
			found1 = true
		}
		if id == snapshot2 {
			found2 = true
		}
	}

	assert.True(t, found1 && found2, "Not all snapshots found in list")
}

func TestDeleteSnapshot(t *testing.T) {
	s := storage.NewMemoryStorage()
	manager := NewManager(s)

	require.NoError(t, manager.SetState("key1", "value1"))

	snapshotID, err := manager.CreateSnapshot()
	require.NoError(t, err, "CreateSnapshot failed")

	err = manager.DeleteSnapshot(snapshotID)
	require.NoError(t, err, "DeleteSnapshot failed")

	snapshots, err := manager.ListSnapshots()
	require.NoError(t, err, "ListSnapshots failed")

	for _, id := range snapshots {
		assert.NotEqual(t, snapshotID, id, "Deleted snapshot still appears in list")
	}
}

func TestGetStateHash(t *testing.T) {
	s := storage.NewMemoryStorage()
	manager := NewManager(s)

	require.NoError(t, manager.SetState("key1", "value1"))

	hash1, err := manager.GetStateHash()
	require.NoError(t, err, "GetStateHash failed")

	assert.NotEmpty(t, hash1, "Hash should not be empty")

	// Verify hash changes when state changes
	require.NoError(t, manager.SetState("key2", "value2"))

	hash2, err := manager.GetStateHash()
	require.NoError(t, err, "GetStateHash failed")

	assert.NotEqual(t, string(hash1), string(hash2), "Hash should change when state changes")
}

func TestValidateState(t *testing.T) {
	s := storage.NewMemoryStorage()
	manager := NewManager(s)

	require.NoError(t, manager.SetState("key1", "value1"))
	require.NoError(t, manager.SetState("key2", 123))

	err := manager.ValidateState()
	assert.NoError(t, err, "ValidateState failed")
}

func TestBeginStateTransition(t *testing.T) {
	s := storage.NewMemoryStorage()
	manager := NewManager(s)

	transition := manager.BeginStateTransition()

	require.NotNil(t, transition, "BeginStateTransition returned nil")
}

func TestStateTransitionAddChange(t *testing.T) {
	s := storage.NewMemoryStorage()
	manager := NewManager(s)

	transition := manager.BeginStateTransition()
	transition.AddChange("key1", "old", "new")

	changes := transition.GetChanges()
	assert.Len(t, changes, 1, "Expected 1 change")

	change, exists := changes["key1"]
	require.True(t, exists, "Change for key1 not found")

	assert.Equal(t, "old", change.OldValue, "Expected old value 'old'")
	assert.Equal(t, "new", change.NewValue, "Expected new value 'new'")
}

func TestStateTransitionApply(t *testing.T) {
	s := storage.NewMemoryStorage()
	manager := NewManager(s)

	require.NoError(t, manager.SetState("key1", "initial"))

	transition := manager.BeginStateTransition()
	transition.AddChange("key1", "initial", "updated")
	transition.AddChange("key2", nil, "new-value")

	err := transition.Apply()
	require.NoError(t, err, "Apply failed")

	// Verify changes were applied
	value1, err := manager.GetState("key1")
	require.NoError(t, err, "GetState failed")

	assert.Equal(t, "updated", value1, "Expected key1 to be 'updated'")

	value2, err := manager.GetState("key2")
	require.NoError(t, err, "GetState failed")

	assert.Equal(t, "new-value", value2, "Expected key2 to be 'new-value'")
}

func TestStateTransitionApplyTwice(t *testing.T) {
	s := storage.NewMemoryStorage()
	manager := NewManager(s)

	transition := manager.BeginStateTransition()
	transition.AddChange("key1", nil, "value1")

	err := transition.Apply()
	require.NoError(t, err, "First Apply failed")

	err = transition.Apply()
	require.Error(t, err, "Expected error when applying transition twice")
	assert.Contains(t, err.Error(), "already applied", "Expected 'already applied' in error")
}

func TestStateTransitionRollback(t *testing.T) {
	s := storage.NewMemoryStorage()
	manager := NewManager(s)

	require.NoError(t, manager.SetState("key1", "initial"))

	transition := manager.BeginStateTransition()
	transition.AddChange("key1", "initial", "updated")

	err := transition.Apply()
	require.NoError(t, err, "Apply failed")

	// Verify change was applied
	value, err := manager.GetState("key1")
	require.NoError(t, err)
	assert.Equal(t, "updated", value, "Value should be updated after Apply")

	// Rollback
	err = transition.Rollback()
	require.NoError(t, err, "Rollback failed")

	// Verify rollback restored old value
	value, err = manager.GetState("key1")
	require.NoError(t, err, "GetState failed")

	assert.Equal(t, "initial", value, "Expected key1 to be rolled back to 'initial'")
}

func TestStateTransitionRollbackWithoutApply(t *testing.T) {
	s := storage.NewMemoryStorage()
	manager := NewManager(s)

	transition := manager.BeginStateTransition()
	transition.AddChange("key1", nil, "value1")

	err := transition.Rollback()
	require.Error(t, err, "Expected error when rolling back unapplied transition")
	assert.Contains(t, err.Error(), "not applied", "Expected 'not applied' in error")
}

func TestStateTransitionRollbackTwice(t *testing.T) {
	s := storage.NewMemoryStorage()
	manager := NewManager(s)

	transition := manager.BeginStateTransition()
	transition.AddChange("key1", nil, "value1")

	require.NoError(t, transition.Apply())
	require.NoError(t, transition.Rollback())

	err := transition.Rollback()
	require.Error(t, err, "Expected error when rolling back twice")

	assert.Contains(t, err.Error(), "already rolled back", "Expected 'already rolled back' in error")
}

func TestStateTransitionValidate(t *testing.T) {
	s := storage.NewMemoryStorage()
	manager := NewManager(s)

	transition := manager.BeginStateTransition()
	transition.AddChange("key1", nil, "valid-value")

	err := transition.Validate()
	assert.NoError(t, err, "Validate failed")
}

func TestBeforeTransitionHook(t *testing.T) {
	s := storage.NewMemoryStorage()
	manager := NewManager(s)

	hookCalled := false

	manager.AddBeforeTransitionHook(func(transition interfaces.StateTransition) error {
		hookCalled = true
		return nil
	})

	transition := manager.BeginStateTransition()
	transition.AddChange("key1", nil, "value1")

	err := manager.ApplyStateTransition(transition)
	require.NoError(t, err, "ApplyStateTransition failed")

	assert.True(t, hookCalled, "Before-transition hook was not called")
}

func TestBeforeTransitionHookError(t *testing.T) {
	s := storage.NewMemoryStorage()
	manager := NewManager(s)

	manager.AddBeforeTransitionHook(func(transition interfaces.StateTransition) error {
		return fmt.Errorf("hook error")
	})

	transition := manager.BeginStateTransition()
	transition.AddChange("key1", nil, "value1")

	err := manager.ApplyStateTransition(transition)
	require.Error(t, err, "Expected error from before-transition hook")
	assert.Contains(t, err.Error(), "before-transition", "Expected 'before-transition' in error")
}

func TestAfterTransitionHook(t *testing.T) {
	s := storage.NewMemoryStorage()
	manager := NewManager(s)

	hookCalled := false

	manager.AddAfterTransitionHook(func(transition interfaces.StateTransition) {
		hookCalled = true
	})

	transition := manager.BeginStateTransition()
	transition.AddChange("key1", nil, "value1")

	err := manager.ApplyStateTransition(transition)
	require.NoError(t, err, "ApplyStateTransition failed")

	assert.True(t, hookCalled, "After-transition hook was not called")
}

func TestBeforeSnapshotHook(t *testing.T) {
	s := storage.NewMemoryStorage()
	manager := NewManager(s)

	hookCalled := false

	manager.AddBeforeSnapshotHook(func() error {
		hookCalled = true
		return nil
	})

	require.NoError(t, manager.SetState("key1", "value1"))

	_, err := manager.CreateSnapshot()
	require.NoError(t, err, "CreateSnapshot failed")

	assert.True(t, hookCalled, "Before-snapshot hook was not called")
}

func TestBeforeSnapshotHookError(t *testing.T) {
	s := storage.NewMemoryStorage()
	manager := NewManager(s)

	manager.AddBeforeSnapshotHook(func() error {
		return fmt.Errorf("hook error")
	})

	require.NoError(t, manager.SetState("key1", "value1"))

	_, err := manager.CreateSnapshot()
	require.Error(t, err, "Expected error from before-snapshot hook")
	assert.Contains(t, err.Error(), "before-snapshot", "Expected 'before-snapshot' in error")
}

func TestAfterSnapshotHook(t *testing.T) {
	s := storage.NewMemoryStorage()
	manager := NewManager(s)

	var capturedSnapshotID string

	manager.AddAfterSnapshotHook(func(snapshotID string) {
		capturedSnapshotID = snapshotID
	})

	require.NoError(t, manager.SetState("key1", "value1"))

	snapshotID, err := manager.CreateSnapshot()
	require.NoError(t, err, "CreateSnapshot failed")

	assert.Equal(t, snapshotID, capturedSnapshotID, "Expected snapshot ID mismatch")
}

func TestNewSyncHooks(t *testing.T) {
	hooks := NewSyncHooks()

	require.NotNil(t, hooks, "NewSyncHooks returned nil")
	assert.NotNil(t, hooks.beforeTransition, "beforeTransition should not be nil")
	assert.NotNil(t, hooks.afterTransition, "afterTransition should not be nil")
	assert.NotNil(t, hooks.beforeSnapshot, "beforeSnapshot should not be nil")
	assert.NotNil(t, hooks.afterSnapshot, "afterSnapshot should not be nil")
}

func TestStateKeyPrefix(t *testing.T) {
	assert.NotEmpty(t, StateKeyPrefix, "StateKeyPrefix should not be empty")
	assert.Contains(t, StateKeyPrefix, "state", "StateKeyPrefix should contain 'state'")
}

func TestSnapshotKeyPrefix(t *testing.T) {
	assert.NotEmpty(t, SnapshotKeyPrefix, "SnapshotKeyPrefix should not be empty")
	assert.Contains(t, SnapshotKeyPrefix, "snapshot", "SnapshotKeyPrefix should contain 'snapshot'")
}

func TestSnapshotStructure(t *testing.T) {
	snapshot := &Snapshot{
		ID:    "test-id",
		State: make(map[string]any),
		Hash:  []byte("test-hash"),
	}

	assert.Equal(t, "test-id", snapshot.ID, "Snapshot ID not set correctly")
	assert.NotNil(t, snapshot.State, "Snapshot State should not be nil")
	assert.NotEmpty(t, snapshot.Hash, "Snapshot Hash should not be empty")
}

func TestGetChangesReturnsCopy(t *testing.T) {
	s := storage.NewMemoryStorage()
	manager := NewManager(s)

	transition := manager.BeginStateTransition()
	transition.AddChange("key1", "old", "new")

	changes1 := transition.GetChanges()
	changes2 := transition.GetChanges()

	// Modify one copy
	delete(changes1, "key1")

	// Verify the other copy is not affected
	assert.Len(t, changes2, 1, "GetChanges should return a copy, not the original")
}

func TestMultipleSnapshots(t *testing.T) {
	s := storage.NewMemoryStorage()
	manager := NewManager(s)

	// Create first snapshot
	require.NoError(t, manager.SetState("key1", "value1"))
	snapshot1, err := manager.CreateSnapshot()
	require.NoError(t, err, "CreateSnapshot failed")

	// Modify state and create second snapshot
	require.NoError(t, manager.SetState("key1", "value2"))
	snapshot2, err := manager.CreateSnapshot()
	require.NoError(t, err, "CreateSnapshot failed")

	// Restore first snapshot
	err = manager.RestoreSnapshot(snapshot1)
	require.NoError(t, err, "RestoreSnapshot failed")

	value, _ := manager.GetState("key1")
	assert.Equal(t, "value1", value, "Expected value1 after restoring snapshot1")

	// Restore second snapshot
	err = manager.RestoreSnapshot(snapshot2)
	require.NoError(t, err, "RestoreSnapshot failed")

	value, _ = manager.GetState("key1")
	assert.Equal(t, "value2", value, "Expected value2 after restoring snapshot2")
}
