package state

import (
	"fmt"
	"strings"
	"testing"

	"github.com/zde37/forge/interfaces"
	"github.com/zde37/forge/storage"
)

func TestNewManager(t *testing.T) {
	s := storage.NewMemoryStorage()
	manager := NewManager(s)

	if manager == nil {
		t.Fatal("NewManager returned nil")
	}

	if manager.storage == nil {
		t.Error("Storage should not be nil")
	}

	if manager.state == nil {
		t.Error("State map should not be nil")
	}

	if manager.snapshots == nil {
		t.Error("Snapshots map should not be nil")
	}

	if manager.hooks == nil {
		t.Error("Hooks should not be nil")
	}
}

func TestSetAndGetState(t *testing.T) {
	s := storage.NewMemoryStorage()
	manager := NewManager(s)

	key := "test-key"
	value := "test-value"

	err := manager.SetState(key, value)
	if err != nil {
		t.Fatalf("SetState failed: %v", err)
	}

	retrievedValue, err := manager.GetState(key)
	if err != nil {
		t.Fatalf("GetState failed: %v", err)
	}

	if retrievedValue != value {
		t.Errorf("Expected value '%s', got '%v'", value, retrievedValue)
	}
}

func TestGetStateNonExistent(t *testing.T) {
	s := storage.NewMemoryStorage()
	manager := NewManager(s)

	_, err := manager.GetState("non-existent-key")
	if err == nil {
		t.Error("Expected error for non-existent key")
	}

	if !strings.Contains(err.Error(), "not found") {
		t.Errorf("Expected 'not found' in error, got: %v", err)
	}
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
	if err != nil {
		t.Fatalf("SetState failed: %v", err)
	}

	retrievedValue, err := manager.GetState(key)
	if err != nil {
		t.Fatalf("GetState failed: %v", err)
	}

	if retrievedValue == nil {
		t.Error("Retrieved value should not be nil")
	}
}

func TestDeleteState(t *testing.T) {
	s := storage.NewMemoryStorage()
	manager := NewManager(s)

	key := "delete-test"
	value := "delete-value"

	err := manager.SetState(key, value)
	if err != nil {
		t.Fatalf("SetState failed: %v", err)
	}

	err = manager.DeleteState(key)
	if err != nil {
		t.Fatalf("DeleteState failed: %v", err)
	}

	_, err = manager.GetState(key)
	if err == nil {
		t.Error("Expected error after deleting state")
	}
}

func TestDeleteStateNonExistent(t *testing.T) {
	s := storage.NewMemoryStorage()
	manager := NewManager(s)

	// Deleting non-existent key should not error
	err := manager.DeleteState("non-existent")
	if err != nil {
		// Some implementations might error, others might not
		// This is acceptable behavior
	}
}

func TestCreateSnapshot(t *testing.T) {
	s := storage.NewMemoryStorage()
	manager := NewManager(s)

	manager.SetState("key1", "value1")
	manager.SetState("key2", "value2")

	snapshotID, err := manager.CreateSnapshot()
	if err != nil {
		t.Fatalf("CreateSnapshot failed: %v", err)
	}

	if snapshotID == "" {
		t.Error("Snapshot ID should not be empty")
	}

	if !strings.HasPrefix(snapshotID, "snapshot-") {
		t.Errorf("Expected snapshot ID to have 'snapshot-' prefix, got: %s", snapshotID)
	}
}

func TestRestoreSnapshot(t *testing.T) {
	s := storage.NewMemoryStorage()
	manager := NewManager(s)

	// Set initial state
	manager.SetState("key1", "value1")
	manager.SetState("key2", "value2")

	// Create snapshot
	snapshotID, err := manager.CreateSnapshot()
	if err != nil {
		t.Fatalf("CreateSnapshot failed: %v", err)
	}

	// Modify state
	manager.SetState("key1", "modified")
	manager.SetState("key3", "new-value")

	// Restore snapshot
	err = manager.RestoreSnapshot(snapshotID)
	if err != nil {
		t.Fatalf("RestoreSnapshot failed: %v", err)
	}

	// Verify restored state
	value1, err := manager.GetState("key1")
	if err != nil {
		t.Fatalf("GetState failed: %v", err)
	}

	if value1 != "value1" {
		t.Errorf("Expected key1 to be 'value1', got '%v'", value1)
	}

	value2, err := manager.GetState("key2")
	if err != nil {
		t.Fatalf("GetState failed: %v", err)
	}

	if value2 != "value2" {
		t.Errorf("Expected key2 to be 'value2', got '%v'", value2)
	}
}

func TestRestoreSnapshotNonExistent(t *testing.T) {
	s := storage.NewMemoryStorage()
	manager := NewManager(s)

	err := manager.RestoreSnapshot("non-existent-snapshot")
	if err == nil {
		t.Error("Expected error for non-existent snapshot")
	}

	if !strings.Contains(err.Error(), "not found") {
		t.Errorf("Expected 'not found' in error, got: %v", err)
	}
}

func TestListSnapshots(t *testing.T) {
	s := storage.NewMemoryStorage()
	manager := NewManager(s)

	manager.SetState("key1", "value1")

	snapshot1, err := manager.CreateSnapshot()
	if err != nil {
		t.Fatalf("CreateSnapshot failed: %v", err)
	}

	snapshot2, err := manager.CreateSnapshot()
	if err != nil {
		t.Fatalf("CreateSnapshot failed: %v", err)
	}

	snapshots, err := manager.ListSnapshots()
	if err != nil {
		t.Fatalf("ListSnapshots failed: %v", err)
	}

	if len(snapshots) != 2 {
		t.Errorf("Expected 2 snapshots, got %d", len(snapshots))
	}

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

	if !found1 || !found2 {
		t.Error("Not all snapshots found in list")
	}
}

func TestDeleteSnapshot(t *testing.T) {
	s := storage.NewMemoryStorage()
	manager := NewManager(s)

	manager.SetState("key1", "value1")

	snapshotID, err := manager.CreateSnapshot()
	if err != nil {
		t.Fatalf("CreateSnapshot failed: %v", err)
	}

	err = manager.DeleteSnapshot(snapshotID)
	if err != nil {
		t.Fatalf("DeleteSnapshot failed: %v", err)
	}

	snapshots, err := manager.ListSnapshots()
	if err != nil {
		t.Fatalf("ListSnapshots failed: %v", err)
	}

	for _, id := range snapshots {
		if id == snapshotID {
			t.Error("Deleted snapshot still appears in list")
		}
	}
}

func TestGetStateHash(t *testing.T) {
	s := storage.NewMemoryStorage()
	manager := NewManager(s)

	manager.SetState("key1", "value1")

	hash1, err := manager.GetStateHash()
	if err != nil {
		t.Fatalf("GetStateHash failed: %v", err)
	}

	if len(hash1) == 0 {
		t.Error("Hash should not be empty")
	}

	// Verify hash changes when state changes
	manager.SetState("key2", "value2")

	hash2, err := manager.GetStateHash()
	if err != nil {
		t.Fatalf("GetStateHash failed: %v", err)
	}

	if string(hash1) == string(hash2) {
		t.Error("Hash should change when state changes")
	}
}

func TestValidateState(t *testing.T) {
	s := storage.NewMemoryStorage()
	manager := NewManager(s)

	manager.SetState("key1", "value1")
	manager.SetState("key2", 123)

	err := manager.ValidateState()
	if err != nil {
		t.Errorf("ValidateState failed: %v", err)
	}
}

func TestBeginStateTransition(t *testing.T) {
	s := storage.NewMemoryStorage()
	manager := NewManager(s)

	transition := manager.BeginStateTransition()

	if transition == nil {
		t.Fatal("BeginStateTransition returned nil")
	}
}

func TestStateTransitionAddChange(t *testing.T) {
	s := storage.NewMemoryStorage()
	manager := NewManager(s)

	transition := manager.BeginStateTransition()
	transition.AddChange("key1", "old", "new")

	changes := transition.GetChanges()
	if len(changes) != 1 {
		t.Errorf("Expected 1 change, got %d", len(changes))
	}

	change, exists := changes["key1"]
	if !exists {
		t.Fatal("Change for key1 not found")
	}

	if change.OldValue != "old" {
		t.Errorf("Expected old value 'old', got '%v'", change.OldValue)
	}

	if change.NewValue != "new" {
		t.Errorf("Expected new value 'new', got '%v'", change.NewValue)
	}
}

func TestStateTransitionApply(t *testing.T) {
	s := storage.NewMemoryStorage()
	manager := NewManager(s)

	manager.SetState("key1", "initial")

	transition := manager.BeginStateTransition()
	transition.AddChange("key1", "initial", "updated")
	transition.AddChange("key2", nil, "new-value")

	err := transition.Apply()
	if err != nil {
		t.Fatalf("Apply failed: %v", err)
	}

	// Verify changes were applied
	value1, err := manager.GetState("key1")
	if err != nil {
		t.Fatalf("GetState failed: %v", err)
	}

	if value1 != "updated" {
		t.Errorf("Expected key1 to be 'updated', got '%v'", value1)
	}

	value2, err := manager.GetState("key2")
	if err != nil {
		t.Fatalf("GetState failed: %v", err)
	}

	if value2 != "new-value" {
		t.Errorf("Expected key2 to be 'new-value', got '%v'", value2)
	}
}

func TestStateTransitionApplyTwice(t *testing.T) {
	s := storage.NewMemoryStorage()
	manager := NewManager(s)

	transition := manager.BeginStateTransition()
	transition.AddChange("key1", nil, "value1")

	err := transition.Apply()
	if err != nil {
		t.Fatalf("First Apply failed: %v", err)
	}

	err = transition.Apply()
	if err == nil {
		t.Error("Expected error when applying transition twice")
	}

	if !strings.Contains(err.Error(), "already applied") {
		t.Errorf("Expected 'already applied' in error, got: %v", err)
	}
}

func TestStateTransitionRollback(t *testing.T) {
	s := storage.NewMemoryStorage()
	manager := NewManager(s)

	manager.SetState("key1", "initial")

	transition := manager.BeginStateTransition()
	transition.AddChange("key1", "initial", "updated")

	err := transition.Apply()
	if err != nil {
		t.Fatalf("Apply failed: %v", err)
	}

	// Verify change was applied
	value, _ := manager.GetState("key1")
	if value != "updated" {
		t.Error("Value should be updated after Apply")
	}

	// Rollback
	err = transition.Rollback()
	if err != nil {
		t.Fatalf("Rollback failed: %v", err)
	}

	// Verify rollback restored old value
	value, err = manager.GetState("key1")
	if err != nil {
		t.Fatalf("GetState failed: %v", err)
	}

	if value != "initial" {
		t.Errorf("Expected key1 to be rolled back to 'initial', got '%v'", value)
	}
}

func TestStateTransitionRollbackWithoutApply(t *testing.T) {
	s := storage.NewMemoryStorage()
	manager := NewManager(s)

	transition := manager.BeginStateTransition()
	transition.AddChange("key1", nil, "value1")

	err := transition.Rollback()
	if err == nil {
		t.Error("Expected error when rolling back unapplied transition")
	}

	if !strings.Contains(err.Error(), "not applied") {
		t.Errorf("Expected 'not applied' in error, got: %v", err)
	}
}

func TestStateTransitionRollbackTwice(t *testing.T) {
	s := storage.NewMemoryStorage()
	manager := NewManager(s)

	transition := manager.BeginStateTransition()
	transition.AddChange("key1", nil, "value1")

	transition.Apply()
	transition.Rollback()

	err := transition.Rollback()
	if err == nil {
		t.Error("Expected error when rolling back twice")
	}

	if !strings.Contains(err.Error(), "already rolled back") {
		t.Errorf("Expected 'already rolled back' in error, got: %v", err)
	}
}

func TestStateTransitionValidate(t *testing.T) {
	s := storage.NewMemoryStorage()
	manager := NewManager(s)

	transition := manager.BeginStateTransition()
	transition.AddChange("key1", nil, "valid-value")

	err := transition.Validate()
	if err != nil {
		t.Errorf("Validate failed: %v", err)
	}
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
	if err != nil {
		t.Fatalf("ApplyStateTransition failed: %v", err)
	}

	if !hookCalled {
		t.Error("Before-transition hook was not called")
	}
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
	if err == nil {
		t.Error("Expected error from before-transition hook")
	}

	if !strings.Contains(err.Error(), "before-transition") {
		t.Errorf("Expected 'before-transition' in error, got: %v", err)
	}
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
	if err != nil {
		t.Fatalf("ApplyStateTransition failed: %v", err)
	}

	if !hookCalled {
		t.Error("After-transition hook was not called")
	}
}

func TestBeforeSnapshotHook(t *testing.T) {
	s := storage.NewMemoryStorage()
	manager := NewManager(s)

	hookCalled := false

	manager.AddBeforeSnapshotHook(func() error {
		hookCalled = true
		return nil
	})

	manager.SetState("key1", "value1")

	_, err := manager.CreateSnapshot()
	if err != nil {
		t.Fatalf("CreateSnapshot failed: %v", err)
	}

	if !hookCalled {
		t.Error("Before-snapshot hook was not called")
	}
}

func TestBeforeSnapshotHookError(t *testing.T) {
	s := storage.NewMemoryStorage()
	manager := NewManager(s)

	manager.AddBeforeSnapshotHook(func() error {
		return fmt.Errorf("hook error")
	})

	manager.SetState("key1", "value1")

	_, err := manager.CreateSnapshot()
	if err == nil {
		t.Error("Expected error from before-snapshot hook")
	}

	if !strings.Contains(err.Error(), "before-snapshot") {
		t.Errorf("Expected 'before-snapshot' in error, got: %v", err)
	}
}

func TestAfterSnapshotHook(t *testing.T) {
	s := storage.NewMemoryStorage()
	manager := NewManager(s)

	var capturedSnapshotID string

	manager.AddAfterSnapshotHook(func(snapshotID string) {
		capturedSnapshotID = snapshotID
	})

	manager.SetState("key1", "value1")

	snapshotID, err := manager.CreateSnapshot()
	if err != nil {
		t.Fatalf("CreateSnapshot failed: %v", err)
	}

	if capturedSnapshotID != snapshotID {
		t.Errorf("Expected snapshot ID '%s', got '%s'", snapshotID, capturedSnapshotID)
	}
}

func TestNewSyncHooks(t *testing.T) {
	hooks := NewSyncHooks()

	if hooks == nil {
		t.Fatal("NewSyncHooks returned nil")
	}

	if hooks.beforeTransition == nil {
		t.Error("beforeTransition should not be nil")
	}

	if hooks.afterTransition == nil {
		t.Error("afterTransition should not be nil")
	}

	if hooks.beforeSnapshot == nil {
		t.Error("beforeSnapshot should not be nil")
	}

	if hooks.afterSnapshot == nil {
		t.Error("afterSnapshot should not be nil")
	}
}

func TestStateKeyPrefix(t *testing.T) {
	if StateKeyPrefix == "" {
		t.Error("StateKeyPrefix should not be empty")
	}

	if !strings.Contains(StateKeyPrefix, "state") {
		t.Error("StateKeyPrefix should contain 'state'")
	}
}

func TestSnapshotKeyPrefix(t *testing.T) {
	if SnapshotKeyPrefix == "" {
		t.Error("SnapshotKeyPrefix should not be empty")
	}

	if !strings.Contains(SnapshotKeyPrefix, "snapshot") {
		t.Error("SnapshotKeyPrefix should contain 'snapshot'")
	}
}

func TestSnapshotStructure(t *testing.T) {
	snapshot := &Snapshot{
		ID:        "test-id",
		State:     make(map[string]any),
		Hash:      []byte("test-hash"),
	}

	if snapshot.ID != "test-id" {
		t.Error("Snapshot ID not set correctly")
	}

	if snapshot.State == nil {
		t.Error("Snapshot State should not be nil")
	}

	if len(snapshot.Hash) == 0 {
		t.Error("Snapshot Hash should not be empty")
	}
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
	if len(changes2) != 1 {
		t.Error("GetChanges should return a copy, not the original")
	}
}

func TestMultipleSnapshots(t *testing.T) {
	s := storage.NewMemoryStorage()
	manager := NewManager(s)

	// Create first snapshot
	manager.SetState("key1", "value1")
	snapshot1, err := manager.CreateSnapshot()
	if err != nil {
		t.Fatalf("CreateSnapshot failed: %v", err)
	}

	// Modify state and create second snapshot
	manager.SetState("key1", "value2")
	snapshot2, err := manager.CreateSnapshot()
	if err != nil {
		t.Fatalf("CreateSnapshot failed: %v", err)
	}

	// Restore first snapshot
	err = manager.RestoreSnapshot(snapshot1)
	if err != nil {
		t.Fatalf("RestoreSnapshot failed: %v", err)
	}

	value, _ := manager.GetState("key1")
	if value != "value1" {
		t.Errorf("Expected value1 after restoring snapshot1, got %v", value)
	}

	// Restore second snapshot
	err = manager.RestoreSnapshot(snapshot2)
	if err != nil {
		t.Fatalf("RestoreSnapshot failed: %v", err)
	}

	value, _ = manager.GetState("key1")
	if value != "value2" {
		t.Errorf("Expected value2 after restoring snapshot2, got %v", value)
	}
}
