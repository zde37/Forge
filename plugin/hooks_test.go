package plugin

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestNewHookFunc(t *testing.T) {
	fn := func(ctx context.Context, data any) error {
		return nil
	}

	hook := NewHookFunc("test-hook", 10, fn)

	if hook == nil {
		t.Fatal("NewHookFunc returned nil")
	}

	if hook.GetName() != "test-hook" {
		t.Errorf("Expected name 'test-hook', got '%s'", hook.GetName())
	}

	if hook.GetPriority() != 10 {
		t.Errorf("Expected priority 10, got %d", hook.GetPriority())
	}

	if !hook.IsEnabled() {
		t.Error("Hook should be enabled by default")
	}

	if !hook.ContinueOnError() {
		t.Error("Hook should continue on error by default")
	}
}

func TestHookFuncExecute(t *testing.T) {
	var executed atomic.Bool
	var receivedData any

	fn := func(ctx context.Context, data any) error {
		executed.Store(true)
		receivedData = data
		return nil
	}

	hook := NewHookFunc("test-hook", 0, fn)

	testData := "test-data"
	err := hook.Execute(context.Background(), testData)

	if err != nil {
		t.Errorf("Execute failed: %v", err)
	}

	if !executed.Load() {
		t.Error("Hook function was not executed")
	}

	if receivedData != testData {
		t.Errorf("Expected data '%v', got '%v'", testData, receivedData)
	}
}

func TestHookFuncExecuteError(t *testing.T) {
	expectedErr := fmt.Errorf("hook error")

	fn := func(ctx context.Context, data any) error {
		return expectedErr
	}

	hook := NewHookFunc("test-hook", 0, fn)

	err := hook.Execute(context.Background(), nil)

	if err == nil {
		t.Error("Expected error from hook execution")
	}

	if err != expectedErr {
		t.Errorf("Expected error '%v', got '%v'", expectedErr, err)
	}
}

func TestHookFuncDisabled(t *testing.T) {
	var executed atomic.Bool

	fn := func(ctx context.Context, data any) error {
		executed.Store(true)
		return nil
	}

	hook := NewHookFunc("test-hook", 0, fn)
	hook.SetEnabled(false)

	if hook.IsEnabled() {
		t.Error("Hook should be disabled")
	}

	err := hook.Execute(context.Background(), nil)

	if err != nil {
		t.Errorf("Execute failed: %v", err)
	}

	if executed.Load() {
		t.Error("Disabled hook should not execute")
	}
}

func TestHookFuncSetEnabled(t *testing.T) {
	hook := NewHookFunc("test-hook", 0, func(ctx context.Context, data any) error {
		return nil
	})

	if !hook.IsEnabled() {
		t.Error("Hook should be enabled initially")
	}

	hook.SetEnabled(false)

	if hook.IsEnabled() {
		t.Error("Hook should be disabled after SetEnabled(false)")
	}

	hook.SetEnabled(true)

	if !hook.IsEnabled() {
		t.Error("Hook should be enabled after SetEnabled(true)")
	}
}

func TestNewHookManager(t *testing.T) {
	manager := NewHookManager()

	if manager == nil {
		t.Fatal("NewHookManager returned nil")
	}

	if manager.hooks == nil {
		t.Error("Hooks map should not be nil")
	}
}

func TestHookManagerRegister(t *testing.T) {
	manager := NewHookManager()

	hook := NewHookFunc("test-hook", 10, func(ctx context.Context, data any) error {
		return nil
	})

	manager.Register(HookBeforeBlockPropose, hook)

	hooks := manager.GetHooks(HookBeforeBlockPropose)

	if len(hooks) != 1 {
		t.Errorf("Expected 1 hook, got %d", len(hooks))
	}

	if hooks[0].GetName() != "test-hook" {
		t.Errorf("Expected hook name 'test-hook', got '%s'", hooks[0].GetName())
	}
}

func TestHookManagerRegisterPriority(t *testing.T) {
	manager := NewHookManager()

	hook1 := NewHookFunc("hook-priority-30", 30, func(ctx context.Context, data any) error {
		return nil
	})
	hook2 := NewHookFunc("hook-priority-10", 10, func(ctx context.Context, data any) error {
		return nil
	})
	hook3 := NewHookFunc("hook-priority-20", 20, func(ctx context.Context, data any) error {
		return nil
	})

	manager.Register(HookBeforeBlockValidate, hook1)
	manager.Register(HookBeforeBlockValidate, hook2)
	manager.Register(HookBeforeBlockValidate, hook3)

	hooks := manager.GetHooks(HookBeforeBlockValidate)

	if len(hooks) != 3 {
		t.Errorf("Expected 3 hooks, got %d", len(hooks))
	}

	// Verify priority ordering (lower priority executes first)
	if hooks[0].GetPriority() != 10 {
		t.Errorf("First hook should have priority 10, got %d", hooks[0].GetPriority())
	}
	if hooks[1].GetPriority() != 20 {
		t.Errorf("Second hook should have priority 20, got %d", hooks[1].GetPriority())
	}
	if hooks[2].GetPriority() != 30 {
		t.Errorf("Third hook should have priority 30, got %d", hooks[2].GetPriority())
	}
}

func TestHookManagerUnregister(t *testing.T) {
	manager := NewHookManager()

	hook := NewHookFunc("test-hook", 0, func(ctx context.Context, data any) error {
		return nil
	})

	manager.Register(HookAfterBlockAccept, hook)

	err := manager.Unregister(HookAfterBlockAccept, "test-hook")
	if err != nil {
		t.Errorf("Unregister failed: %v", err)
	}

	hooks := manager.GetHooks(HookAfterBlockAccept)
	if len(hooks) != 0 {
		t.Errorf("Expected 0 hooks after unregister, got %d", len(hooks))
	}
}

func TestHookManagerUnregisterNonExistent(t *testing.T) {
	manager := NewHookManager()

	err := manager.Unregister(HookBeforeWorkStart, "non-existent")

	if err == nil {
		t.Error("Expected error when unregistering non-existent hook")
	}
}

func TestHookManagerExecute(t *testing.T) {
	manager := NewHookManager()

	var executed atomic.Bool
	hook := NewHookFunc("test-hook", 0, func(ctx context.Context, data any) error {
		executed.Store(true)
		return nil
	})

	manager.Register(HookAfterWorkStop, hook)

	err := manager.Execute(context.Background(), HookAfterWorkStop, nil)
	if err != nil {
		t.Errorf("Execute failed: %v", err)
	}

	if !executed.Load() {
		t.Error("Hook was not executed")
	}
}

func TestHookManagerExecuteMultiple(t *testing.T) {
	manager := NewHookManager()

	var executionOrder []string
	var mu sync.Mutex

	hook1 := NewHookFunc("hook-1", 10, func(ctx context.Context, data any) error {
		mu.Lock()
		executionOrder = append(executionOrder, "hook-1")
		mu.Unlock()
		return nil
	})

	hook2 := NewHookFunc("hook-2", 20, func(ctx context.Context, data any) error {
		mu.Lock()
		executionOrder = append(executionOrder, "hook-2")
		mu.Unlock()
		return nil
	})

	hook3 := NewHookFunc("hook-3", 5, func(ctx context.Context, data any) error {
		mu.Lock()
		executionOrder = append(executionOrder, "hook-3")
		mu.Unlock()
		return nil
	})

	manager.Register(HookOnSolutionFound, hook1)
	manager.Register(HookOnSolutionFound, hook2)
	manager.Register(HookOnSolutionFound, hook3)

	err := manager.Execute(context.Background(), HookOnSolutionFound, nil)
	if err != nil {
		t.Errorf("Execute failed: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()

	if len(executionOrder) != 3 {
		t.Errorf("Expected 3 hooks executed, got %d", len(executionOrder))
	}

	// Verify execution order by priority
	if executionOrder[0] != "hook-3" {
		t.Errorf("First hook should be hook-3, got %s", executionOrder[0])
	}
	if executionOrder[1] != "hook-1" {
		t.Errorf("Second hook should be hook-1, got %s", executionOrder[1])
	}
	if executionOrder[2] != "hook-2" {
		t.Errorf("Third hook should be hook-2, got %s", executionOrder[2])
	}
}

func TestHookManagerExecuteError(t *testing.T) {
	manager := NewHookManager()

	expectedErr := fmt.Errorf("hook error")

	hook := NewHookFunc("test-hook", 0, func(ctx context.Context, data any) error {
		return expectedErr
	})
	hook.continueOnError = false // Stop on error

	manager.Register(HookBeforeDifficultyAdjust, hook)

	err := manager.Execute(context.Background(), HookBeforeDifficultyAdjust, nil)

	if err == nil {
		t.Error("Expected error from hook execution")
	}
}

func TestHookManagerExecuteContinueOnError(t *testing.T) {
	manager := NewHookManager()

	var hook2Executed atomic.Bool

	hook1 := NewHookFunc("hook-1", 10, func(ctx context.Context, data any) error {
		return fmt.Errorf("hook 1 error")
	})
	hook1.continueOnError = true // Continue on error

	hook2 := NewHookFunc("hook-2", 20, func(ctx context.Context, data any) error {
		hook2Executed.Store(true)
		return nil
	})

	manager.Register(HookAfterDifficultyAdjust, hook1)
	manager.Register(HookAfterDifficultyAdjust, hook2)

	err := manager.Execute(context.Background(), HookAfterDifficultyAdjust, nil)

	if err != nil {
		t.Errorf("Should not return error when continueOnError is true, got: %v", err)
	}

	if !hook2Executed.Load() {
		t.Error("Second hook should have executed despite first hook error")
	}
}

func TestHookManagerExecuteDisabledHook(t *testing.T) {
	manager := NewHookManager()

	var executed atomic.Bool
	hook := NewHookFunc("test-hook", 0, func(ctx context.Context, data any) error {
		executed.Store(true)
		return nil
	})
	hook.SetEnabled(false)

	manager.Register(HookOnValidationFailure, hook)

	err := manager.Execute(context.Background(), HookOnValidationFailure, nil)
	if err != nil {
		t.Errorf("Execute failed: %v", err)
	}

	if executed.Load() {
		t.Error("Disabled hook should not execute")
	}
}

func TestHookManagerGetHooks(t *testing.T) {
	manager := NewHookManager()

	hook1 := NewHookFunc("hook-1", 0, func(ctx context.Context, data any) error {
		return nil
	})
	hook2 := NewHookFunc("hook-2", 0, func(ctx context.Context, data any) error {
		return nil
	})

	manager.Register(HookOnPeerConnect, hook1)
	manager.Register(HookOnPeerConnect, hook2)

	hooks := manager.GetHooks(HookOnPeerConnect)

	if len(hooks) != 2 {
		t.Errorf("Expected 2 hooks, got %d", len(hooks))
	}
}

func TestHookManagerGetHooksEmpty(t *testing.T) {
	manager := NewHookManager()

	hooks := manager.GetHooks(HookOnPeerDisconnect)

	if hooks == nil {
		t.Error("GetHooks should not return nil")
	}

	if len(hooks) != 0 {
		t.Errorf("Expected 0 hooks, got %d", len(hooks))
	}
}

func TestHookManagerClear(t *testing.T) {
	manager := NewHookManager()

	hook := NewHookFunc("test-hook", 0, func(ctx context.Context, data any) error {
		return nil
	})

	manager.Register(HookOnBlockReceived, hook)
	manager.Clear(HookOnBlockReceived)

	hooks := manager.GetHooks(HookOnBlockReceived)

	if len(hooks) != 0 {
		t.Errorf("Expected 0 hooks after clear, got %d", len(hooks))
	}
}

func TestHookManagerClearAll(t *testing.T) {
	manager := NewHookManager()

	hook := NewHookFunc("test-hook", 0, func(ctx context.Context, data any) error {
		return nil
	})

	manager.Register(HookOnBlockBroadcast, hook)
	manager.Register(HookBeforeValidation, hook)
	manager.Register(HookAfterValidation, hook)

	manager.ClearAll()

	if len(manager.GetHooks(HookOnBlockBroadcast)) != 0 {
		t.Error("All hooks should be cleared")
	}
	if len(manager.GetHooks(HookBeforeValidation)) != 0 {
		t.Error("All hooks should be cleared")
	}
	if len(manager.GetHooks(HookAfterValidation)) != 0 {
		t.Error("All hooks should be cleared")
	}
}

func TestHookManagerConcurrentRegister(t *testing.T) {
	manager := NewHookManager()

	var wg sync.WaitGroup
	hookCount := 100

	for i := 0; i < hookCount; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			hook := NewHookFunc(fmt.Sprintf("hook-%d", index), index, func(ctx context.Context, data any) error {
				return nil
			})
			manager.Register(HookBeforeConsensusStart, hook)
		}(i)
	}

	wg.Wait()

	hooks := manager.GetHooks(HookBeforeConsensusStart)

	if len(hooks) != hookCount {
		t.Errorf("Expected %d hooks, got %d", hookCount, len(hooks))
	}
}

func TestHookManagerConcurrentExecute(t *testing.T) {
	manager := NewHookManager()

	var executed atomic.Int32
	hook := NewHookFunc("test-hook", 0, func(ctx context.Context, data any) error {
		executed.Add(1)
		time.Sleep(time.Millisecond)
		return nil
	})

	manager.Register(HookAfterConsensusStart, hook)

	var wg sync.WaitGroup
	execCount := 50

	for i := 0; i < execCount; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			manager.Execute(context.Background(), HookAfterConsensusStart, nil)
		}()
	}

	wg.Wait()

	if executed.Load() != int32(execCount) {
		t.Errorf("Expected %d executions, got %d", execCount, executed.Load())
	}
}

func TestHookPointConstants(t *testing.T) {
	hookPoints := []HookPoint{
		HookBeforeConsensusStart,
		HookAfterConsensusStart,
		HookBeforeConsensusStop,
		HookAfterConsensusStop,
		HookBeforeBlockPropose,
		HookAfterBlockPropose,
		HookBeforeBlockValidate,
		HookAfterBlockValidate,
		HookBeforeBlockAccept,
		HookAfterBlockAccept,
		HookBeforeBlockReject,
		HookAfterBlockReject,
		HookBeforeWorkStart,
		HookAfterWorkStart,
		HookBeforeWorkStop,
		HookAfterWorkStop,
		HookOnSolutionFound,
		HookOnWorkProgress,
		HookBeforeDifficultyAdjust,
		HookAfterDifficultyAdjust,
		HookBeforeValidation,
		HookAfterValidation,
		HookOnValidationFailure,
		HookOnPeerConnect,
		HookOnPeerDisconnect,
		HookOnBlockReceived,
		HookOnBlockBroadcast,
	}

	for _, hp := range hookPoints {
		if hp == "" {
			t.Error("Hook point should not be empty")
		}
	}
}

func TestHookDataStructures(t *testing.T) {
	// Test HookData
	hookData := &HookData{
		Type:      HookBeforeBlockPropose,
		Timestamp: time.Now().UnixNano(),
		Data:      make(map[string]any),
	}

	if hookData.Type != HookBeforeBlockPropose {
		t.Error("HookData type not set correctly")
	}

	if hookData.Timestamp == 0 {
		t.Error("HookData timestamp not set")
	}

	if hookData.Data == nil {
		t.Error("HookData data map should not be nil")
	}

	// Test WorkerProgress
	progress := WorkerProgress{
		Iterations: 1000,
		Throughput: 1500.5,
		Elapsed:    int64(time.Second),
	}

	if progress.Iterations != 1000 {
		t.Error("WorkerProgress iterations not set")
	}

	if progress.Throughput != 1500.5 {
		t.Error("WorkerProgress throughput not set")
	}
}

func TestHookFuncConcurrentEnableDisable(t *testing.T) {
	hook := NewHookFunc("test-hook", 0, func(ctx context.Context, data any) error {
		return nil
	})

	var wg sync.WaitGroup
	iterations := 100

	// Concurrent SetEnabled
	for i := 0; i < iterations; i++ {
		wg.Add(2)
		go func(enabled bool) {
			defer wg.Done()
			hook.SetEnabled(enabled)
		}(i%2 == 0)

		go func() {
			defer wg.Done()
			_ = hook.IsEnabled()
		}()
	}

	wg.Wait()

	// Should not panic or deadlock
}

func TestHookManagerContextCancellation(t *testing.T) {
	manager := NewHookManager()

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	hook := NewHookFunc("test-hook", 0, func(ctx context.Context, data any) error {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
			return nil
		}
	})
	hook.continueOnError = false

	manager.Register(HookBeforeConsensusStop, hook)

	err := manager.Execute(ctx, HookBeforeConsensusStop, nil)

	if err == nil {
		t.Error("Expected context cancellation error")
	}
}
