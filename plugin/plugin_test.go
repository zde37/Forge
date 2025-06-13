package plugin

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/zde37/forge/interfaces"
	"github.com/zde37/forge/mocks"
	"go.uber.org/mock/gomock"
)

// TestPluginRegistry tests the plugin registry functionality
func TestPluginRegistry(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	registry := NewRegistry()

	// Test registering a plugin
	plugin1 := mocks.NewMockPlugin(ctrl)
	plugin1.EXPECT().GetName().Return("plugin1").AnyTimes()
	plugin1.EXPECT().GetVersion().Return("1.0.0").AnyTimes()
	plugin1.EXPECT().GetCapabilities().Return([]interfaces.Capability{interfaces.CapabilityValidator}).AnyTimes()
	plugin1.EXPECT().GetStatus().Return(interfaces.PluginStatus{State: interfaces.PluginStateUninitialized}).AnyTimes()
	plugin1.EXPECT().GetDependencies().Return([]string{}).AnyTimes()

	err := registry.Register(plugin1)
	require.NoError(t, err, "Failed to register plugin")

	// Test getting a plugin
	retrieved, err := registry.Get("plugin1")
	require.NoError(t, err, "Failed to get plugin")
	assert.Equal(t, "plugin1", retrieved.GetName(), "Expected plugin name 'plugin1'")

	// Test duplicate registration
	err = registry.Register(plugin1)
	assert.Error(t, err, "Expected error for duplicate plugin registration")

	// Test listing plugins
	plugins := registry.List()
	assert.Len(t, plugins, 1, "Expected 1 plugin")

	// Test getting plugin by capability
	validators := registry.GetByCapability(interfaces.CapabilityValidator)
	assert.Len(t, validators, 1, "Expected 1 validator plugin")

	// Test unregistering
	err = registry.Unregister("plugin1")
	require.NoError(t, err, "Failed to unregister plugin")

	plugins = registry.List()
	assert.Empty(t, plugins, "Expected 0 plugins after unregister")
}

// TestPluginDependencies tests plugin dependency management
func TestPluginDependencies(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	registry := NewRegistry()

	// Register base plugin
	base := mocks.NewMockPlugin(ctrl)
	base.EXPECT().GetName().Return("base").AnyTimes()
	base.EXPECT().GetVersion().Return("1.0.0").AnyTimes()
	base.EXPECT().GetDependencies().Return([]string{}).AnyTimes()
	base.EXPECT().GetCapabilities().Return([]interfaces.Capability{}).AnyTimes()
	base.EXPECT().GetStatus().Return(interfaces.PluginStatus{State: interfaces.PluginStateUninitialized}).AnyTimes()

	err := registry.Register(base)
	require.NoError(t, err, "Failed to register base plugin")

	// Register dependent plugin
	dependent := mocks.NewMockPlugin(ctrl)
	dependent.EXPECT().GetName().Return("dependent").AnyTimes()
	dependent.EXPECT().GetVersion().Return("1.0.0").AnyTimes()
	dependent.EXPECT().GetDependencies().Return([]string{"base"}).AnyTimes()
	dependent.EXPECT().GetCapabilities().Return([]interfaces.Capability{}).AnyTimes()
	dependent.EXPECT().GetStatus().Return(interfaces.PluginStatus{State: interfaces.PluginStateUninitialized}).AnyTimes()

	err = registry.Register(dependent)
	require.NoError(t, err, "Failed to register dependent plugin")

	// Try to register plugin with missing dependency
	orphan := mocks.NewMockPlugin(ctrl)
	orphan.EXPECT().GetName().Return("orphan").AnyTimes()
	orphan.EXPECT().GetVersion().Return("1.0.0").AnyTimes()
	orphan.EXPECT().GetDependencies().Return([]string{"missing"}).AnyTimes()
	orphan.EXPECT().GetCapabilities().Return([]interfaces.Capability{}).AnyTimes()
	orphan.EXPECT().GetStatus().Return(interfaces.PluginStatus{State: interfaces.PluginStateUninitialized}).AnyTimes()

	err = registry.Register(orphan)
	assert.Error(t, err, "Expected error for missing dependency")

	// Try to unregister plugin that others depend on
	err = registry.Unregister("base")
	assert.Error(t, err, "Expected error when unregistering plugin with dependents")
}

// TestPluginLifecycle tests plugin initialization and start/stop
func TestPluginLifecycle(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	registry := NewRegistry()
	ctx := context.Background()

	// Register plugins
	plugin1 := mocks.NewMockPlugin(ctrl)
	plugin1.EXPECT().GetName().Return("plugin1").AnyTimes()
	plugin1.EXPECT().GetVersion().Return("1.0.0").AnyTimes()
	plugin1.EXPECT().GetDependencies().Return([]string{}).AnyTimes()
	plugin1.EXPECT().GetCapabilities().Return([]interfaces.Capability{}).AnyTimes()
	plugin1.EXPECT().GetStatus().Return(interfaces.PluginStatus{State: interfaces.PluginStateUninitialized}).AnyTimes()
	plugin1.EXPECT().Initialize(ctx, map[string]any{"key": "value1"}).Return(nil)
	plugin1.EXPECT().Start(ctx).Return(nil)
	plugin1.EXPECT().Stop().Return(nil)

	plugin2 := mocks.NewMockPlugin(ctrl)
	plugin2.EXPECT().GetName().Return("plugin2").AnyTimes()
	plugin2.EXPECT().GetVersion().Return("1.0.0").AnyTimes()
	plugin2.EXPECT().GetDependencies().Return([]string{}).AnyTimes()
	plugin2.EXPECT().GetCapabilities().Return([]interfaces.Capability{}).AnyTimes()
	plugin2.EXPECT().GetStatus().Return(interfaces.PluginStatus{State: interfaces.PluginStateUninitialized}).AnyTimes()
	plugin2.EXPECT().Initialize(ctx, map[string]any{"key": "value2"}).Return(nil)
	plugin2.EXPECT().Start(ctx).Return(nil)
	plugin2.EXPECT().Stop().Return(nil)

	require.NoError(t, registry.Register(plugin1))
	require.NoError(t, registry.Register(plugin2))

	// Initialize all plugins
	configs := map[string]map[string]any{
		"plugin1": {"key": "value1"},
		"plugin2": {"key": "value2"},
	}

	err := registry.InitializeAll(ctx, configs)
	require.NoError(t, err, "Failed to initialize plugins")

	// Start all plugins
	err = registry.StartAll(ctx)
	require.NoError(t, err, "Failed to start plugins")

	// Stop all plugins
	err = registry.StopAll()
	require.NoError(t, err, "Failed to stop plugins")
}

// TestHookManager tests hook management and execution
func TestHookManager(t *testing.T) {
	manager := NewHookManager()
	ctx := context.Background()

	// Track hook executions
	var executed []string
	var mu sync.Mutex

	// Register hooks with different priorities
	hook1 := NewHookFunc("hook1", 10, func(ctx context.Context, data any) error {
		mu.Lock()
		executed = append(executed, "hook1")
		mu.Unlock()
		return nil
	})

	hook2 := NewHookFunc("hook2", 5, func(ctx context.Context, data any) error {
		mu.Lock()
		executed = append(executed, "hook2")
		mu.Unlock()
		return nil
	})

	hook3 := NewHookFunc("hook3", 15, func(ctx context.Context, data any) error {
		mu.Lock()
		executed = append(executed, "hook3")
		mu.Unlock()
		return nil
	})

	// Register hooks
	manager.Register(HookBeforeBlockValidate, hook1)
	manager.Register(HookBeforeBlockValidate, hook2)
	manager.Register(HookBeforeBlockValidate, hook3)

	// Execute hooks
	err := manager.Execute(ctx, HookBeforeBlockValidate, nil)
	require.NoError(t, err, "Hook execution failed")

	// Check execution order (should be priority order: hook2, hook1, hook3)
	mu.Lock()
	require.Len(t, executed, 3, "Expected 3 hooks executed")
	assert.Equal(t, []string{"hook2", "hook1", "hook3"}, executed, "Hooks executed in wrong order")
	mu.Unlock()

	// Test disabling a hook
	hook2.SetEnabled(false)
	executed = []string{}

	err = manager.Execute(ctx, HookBeforeBlockValidate, nil)
	require.NoError(t, err, "Hook execution failed")

	mu.Lock()
	assert.Len(t, executed, 2, "Expected 2 hooks executed (hook2 disabled)")
	executed = []string{}
	mu.Unlock()

	// Test unregistering a hook
	err = manager.Unregister(HookBeforeBlockValidate, "hook1")
	require.NoError(t, err, "Failed to unregister hook")

	err = manager.Execute(ctx, HookBeforeBlockValidate, nil)
	require.NoError(t, err, "Hook execution failed")

	mu.Lock()
	defer mu.Unlock()
	assert.Len(t, executed, 1, "Expected only hook3 executed")
	if len(executed) > 0 {
		assert.Equal(t, "hook3", executed[0], "Expected only hook3 executed")
	}
}

// TestHookError tests hook error handling
func TestHookError(t *testing.T) {
	manager := NewHookManager()
	ctx := context.Background()

	// Hook that returns error but continues
	hook1 := NewHookFunc("hook1", 1, func(ctx context.Context, data any) error {
		return errors.New("hook1 error")
	})

	// Hook that should execute after error
	var hook2Executed bool
	hook2 := NewHookFunc("hook2", 2, func(ctx context.Context, data any) error {
		hook2Executed = true
		return nil
	})

	manager.Register(HookBeforeBlockValidate, hook1)
	manager.Register(HookBeforeBlockValidate, hook2)

	// Execute should continue despite hook1 error
	err := manager.Execute(ctx, HookBeforeBlockValidate, nil)
	require.NoError(t, err, "Hook execution should continue on error")

	assert.True(t, hook2Executed, "Hook2 should have executed despite hook1 error")
}

// TestEventBus tests event publishing and subscription
func TestEventBus(t *testing.T) {
	eventBus := NewEventBus()

	// Track received events
	var received []*Event
	var mu sync.Mutex
	eventReceived := make(chan struct{}, 3)

	// Subscribe to block events
	subID := eventBus.Subscribe(
		[]EventType{EventBlockProposed, EventBlockAccepted},
		func(ctx context.Context, event *Event) error {
			mu.Lock()
			received = append(received, event)
			mu.Unlock()
			eventReceived <- struct{}{}
			return nil
		},
	)

	// Publish events
	event1 := NewEvent(EventBlockProposed, "test", map[string]any{"block": 1})
	event2 := NewEvent(EventBlockAccepted, "test", map[string]any{"block": 1})
	event3 := NewEvent(EventBlockRejected, "test", map[string]any{"block": 2})

	require.NoError(t, eventBus.Publish(event1))
	require.NoError(t, eventBus.Publish(event2))
	require.NoError(t, eventBus.Publish(event3)) // Should not be received

	// Wait for async handlers to process (with timeout)
	timeout := time.After(1 * time.Second)
	for i := 0; i < 2; i++ {
		select {
		case <-eventReceived:
			// Event processed
		case <-timeout:
			require.Fail(t, "Timeout waiting for events to be processed")
		}
	}

	mu.Lock()
	defer mu.Unlock()

	assert.Len(t, received, 2, "Expected 2 events received")

	// Test unsubscribe
	err := eventBus.Unsubscribe(subID)
	require.NoError(t, err, "Failed to unsubscribe")

	received = []*Event{}
	require.NoError(t, eventBus.Publish(event1))

	// Give a brief moment for any potential (erroneous) processing
	select {
	case <-eventReceived:
		assert.Fail(t, "Should not receive events after unsubscribe")
	case <-time.After(100 * time.Millisecond):
		// Expected - no event should be received
	}

	assert.Empty(t, received, "Should not receive events after unsubscribe")
}

// TestEventBusAsync tests async event delivery
func TestEventBusAsync(t *testing.T) {
	eventBus := NewEventBus()

	var counter int32
	wg := &sync.WaitGroup{}

	// Subscribe with async handler
	eventBus.SubscribeAsync(
		[]EventType{EventBlockProposed},
		func(ctx context.Context, event *Event) error {
			defer wg.Done()
			time.Sleep(10 * time.Millisecond) // Simulate processing
			atomic.AddInt32(&counter, 1)
			return nil
		},
	)

	// Publish multiple events
	wg.Add(3)
	for i := 0; i < 3; i++ {
		event := NewEvent(EventBlockProposed, "test", i)
		require.NoError(t, eventBus.Publish(event))
	}

	// Wait for async processing
	wg.Wait()

	assert.Equal(t, int32(3), atomic.LoadInt32(&counter), "Expected 3 async events processed")
}

// TestEventFilter tests event filtering
func TestEventFilter(t *testing.T) {
	eventBus := NewEventBus()

	var received []*Event
	var mu sync.Mutex
	eventReceived := make(chan struct{}, 3)

	// Subscribe with filter
	filter := func(event *Event) bool {
		// Only accept events from "allowed" source
		return event.Source == "allowed"
	}

	eventBus.SubscribeWithFilter(
		[]EventType{EventBlockProposed},
		func(ctx context.Context, event *Event) error {
			mu.Lock()
			received = append(received, event)
			mu.Unlock()
			eventReceived <- struct{}{}
			return nil
		},
		filter,
		false,
	)

	// Publish events from different sources
	event1 := NewEvent(EventBlockProposed, "allowed", nil)
	event2 := NewEvent(EventBlockProposed, "blocked", nil)
	event3 := NewEvent(EventBlockProposed, "allowed", nil)

	require.NoError(t, eventBus.Publish(event1))
	require.NoError(t, eventBus.Publish(event2))
	require.NoError(t, eventBus.Publish(event3))

	// Wait for the 2 allowed events (with timeout)
	timeout := time.After(1 * time.Second)
	for i := 0; i < 2; i++ {
		select {
		case <-eventReceived:
			// Event processed
		case <-timeout:
			require.Fail(t, "Timeout waiting for filtered events")
		}
	}

	mu.Lock()
	defer mu.Unlock()

	assert.Len(t, received, 2, "Expected 2 filtered events")
}

// TestEventHistory tests event history tracking
func TestEventHistory(t *testing.T) {
	eventBus := NewEventBus()

	// Publish some events
	for i := 0; i < 5; i++ {
		event := NewEvent(EventBlockProposed, "test", i)
		require.NoError(t, eventBus.Publish(event))
	}

	// Get history
	history := eventBus.GetHistory(3)
	assert.Len(t, history, 3, "Expected 3 events in history")

	// Check that we got the latest events
	if len(history) > 0 {
		lastEvent := history[len(history)-1]
		assert.Equal(t, 4, lastEvent.Data.(int), "Expected last event data to be 4")
	}
}
