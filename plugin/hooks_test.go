package plugin

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewHookFunc(t *testing.T) {
	fn := func(ctx context.Context, data any) error {
		return nil
	}

	hook := NewHookFunc("test-hook", 10, fn)

	require.NotNil(t, hook, "NewHookFunc returned nil")
	assert.Equal(t, "test-hook", hook.GetName(), "Expected name 'test-hook'")
	assert.Equal(t, 10, hook.GetPriority(), "Expected priority 10")
	assert.True(t, hook.IsEnabled(), "Hook should be enabled by default")
	assert.True(t, hook.ContinueOnError(), "Hook should continue on error by default")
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

	require.NoError(t, err, "Execute failed")
	assert.True(t, executed.Load(), "Hook function was not executed")
	assert.Equal(t, testData, receivedData, "Expected data mismatch")
}

func TestHookFuncExecuteError(t *testing.T) {
	expectedErr := fmt.Errorf("hook error")

	fn := func(ctx context.Context, data any) error {
		return expectedErr
	}

	hook := NewHookFunc("test-hook", 0, fn)

	err := hook.Execute(context.Background(), nil)

	require.Error(t, err, "Expected error from hook execution")
	assert.Equal(t, expectedErr, err, "Expected error mismatch")
}

func TestHookFuncDisabled(t *testing.T) {
	var executed atomic.Bool

	fn := func(ctx context.Context, data any) error {
		executed.Store(true)
		return nil
	}

	hook := NewHookFunc("test-hook", 0, fn)
	hook.SetEnabled(false)

	assert.False(t, hook.IsEnabled(), "Hook should be disabled")

	err := hook.Execute(context.Background(), nil)
	require.NoError(t, err, "Execute failed")
	assert.False(t, executed.Load(), "Disabled hook should not execute")
}

func TestHookFuncSetEnabled(t *testing.T) {
	hook := NewHookFunc("test-hook", 0, func(ctx context.Context, data any) error {
		return nil
	})

	assert.True(t, hook.IsEnabled(), "Hook should be enabled initially")

	hook.SetEnabled(false)
	assert.False(t, hook.IsEnabled(), "Hook should be disabled after SetEnabled(false)")

	hook.SetEnabled(true)
	assert.True(t, hook.IsEnabled(), "Hook should be enabled after SetEnabled(true)")
}

func TestNewHookManager(t *testing.T) {
	manager := NewHookManager()

	require.NotNil(t, manager, "NewHookManager returned nil")
	assert.NotNil(t, manager.hooks, "Hooks map should not be nil")
}

func TestHookManagerRegister(t *testing.T) {
	manager := NewHookManager()

	hook := NewHookFunc("test-hook", 10, func(ctx context.Context, data any) error {
		return nil
	})

	manager.Register(HookBeforeBlockPropose, hook)

	hooks := manager.GetHooks(HookBeforeBlockPropose)

	assert.Len(t, hooks, 1, "Expected 1 hook")
	assert.Equal(t, "test-hook", hooks[0].GetName(), "Expected hook name 'test-hook'")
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

	assert.Len(t, hooks, 3, "Expected 3 hooks")

	// Verify priority ordering (lower priority executes first)
	assert.Equal(t, 10, hooks[0].GetPriority(), "First hook should have priority 10")
	assert.Equal(t, 20, hooks[1].GetPriority(), "Second hook should have priority 20")
	assert.Equal(t, 30, hooks[2].GetPriority(), "Third hook should have priority 30")
}

func TestHookManagerUnregister(t *testing.T) {
	manager := NewHookManager()

	hook := NewHookFunc("test-hook", 0, func(ctx context.Context, data any) error {
		return nil
	})

	manager.Register(HookAfterBlockAccept, hook)

	err := manager.Unregister(HookAfterBlockAccept, "test-hook")
	require.NoError(t, err, "Unregister failed")

	hooks := manager.GetHooks(HookAfterBlockAccept)
	assert.Empty(t, hooks, "Expected 0 hooks after unregister")
}

func TestHookManagerUnregisterNonExistent(t *testing.T) {
	manager := NewHookManager()

	err := manager.Unregister(HookBeforeWorkStart, "non-existent")

	assert.Error(t, err, "Expected error when unregistering non-existent hook")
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
	require.NoError(t, err, "Execute failed")

	assert.True(t, executed.Load(), "Hook was not executed")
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
	require.NoError(t, err, "Execute failed")

	mu.Lock()
	defer mu.Unlock()

	assert.Len(t, executionOrder, 3, "Expected 3 hooks executed")

	// Verify execution order by priority
	assert.Equal(t, "hook-3", executionOrder[0], "First hook should be hook-3")
	assert.Equal(t, "hook-1", executionOrder[1], "Second hook should be hook-1")
	assert.Equal(t, "hook-2", executionOrder[2], "Third hook should be hook-2")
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

	assert.Error(t, err, "Expected error from hook execution")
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

	assert.NoError(t, err, "Should not return error when continueOnError is true")
	assert.True(t, hook2Executed.Load(), "Second hook should have executed despite first hook error")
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
	require.NoError(t, err, "Execute failed")
	assert.False(t, executed.Load(), "Disabled hook should not execute")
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

	assert.Len(t, hooks, 2, "Expected 2 hooks")
}

func TestHookManagerGetHooksEmpty(t *testing.T) {
	manager := NewHookManager()

	hooks := manager.GetHooks(HookOnPeerDisconnect)

	assert.NotNil(t, hooks, "GetHooks should not return nil")
	assert.Empty(t, hooks, "Expected 0 hooks")
}

func TestHookManagerClear(t *testing.T) {
	manager := NewHookManager()

	hook := NewHookFunc("test-hook", 0, func(ctx context.Context, data any) error {
		return nil
	})

	manager.Register(HookOnBlockReceived, hook)
	manager.Clear(HookOnBlockReceived)

	hooks := manager.GetHooks(HookOnBlockReceived)

	assert.Empty(t, hooks, "Expected 0 hooks after clear")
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

	assert.Empty(t, manager.GetHooks(HookOnBlockBroadcast), "All hooks should be cleared")
	assert.Empty(t, manager.GetHooks(HookBeforeValidation), "All hooks should be cleared")
	assert.Empty(t, manager.GetHooks(HookAfterValidation), "All hooks should be cleared")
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

	assert.Len(t, hooks, hookCount, "Expected correct number of hooks")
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
			err := manager.Execute(context.Background(), HookAfterConsensusStart, nil)
			require.NoError(t, err)
		}()
	}

	wg.Wait()

	assert.Equal(t, int32(execCount), executed.Load(), "Expected correct number of executions")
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
		assert.NotEmpty(t, hp, "Hook point should not be empty")
	}
}

func TestHookDataStructures(t *testing.T) {
	// Test HookData
	hookData := &HookData{
		Type:      HookBeforeBlockPropose,
		Timestamp: time.Now().UnixNano(),
		Data:      make(map[string]any),
	}

	assert.Equal(t, HookBeforeBlockPropose, hookData.Type, "HookData type not set correctly")
	assert.NotZero(t, hookData.Timestamp, "HookData timestamp not set")
	assert.NotNil(t, hookData.Data, "HookData data map should not be nil")

	// Test WorkerProgress
	progress := WorkerProgress{
		Iterations: 1000,
		Throughput: 1500.5,
		Elapsed:    time.Second,
	}

	assert.Equal(t, uint64(1000), progress.Iterations, "WorkerProgress iterations not set")
	assert.Equal(t, 1500.5, progress.Throughput, "WorkerProgress throughput not set")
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

	assert.Error(t, err, "Expected context cancellation error")
}
