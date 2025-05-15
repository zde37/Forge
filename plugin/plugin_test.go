package plugin_test

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/zde37/forge/plugin"
)

// Mock plugin implementation for testing
type mockPlugin struct {
	name         string
	version      string
	initialized  bool
	started      bool
	dependencies []string
	capabilities []plugin.Capability
	status       plugin.PluginStatus
	mu           sync.Mutex
}

func newMockPlugin(name, version string) *mockPlugin {
	return &mockPlugin{
		name:    name,
		version: version,
		status: plugin.PluginStatus{
			State: plugin.PluginStateUninitialized,
		},
		capabilities: []plugin.Capability{plugin.CapabilityValidator},
	}
}

func (p *mockPlugin) GetName() string                      { return p.name }
func (p *mockPlugin) GetVersion() string                   { return p.version }
func (p *mockPlugin) GetDependencies() []string            { return p.dependencies }
func (p *mockPlugin) GetCapabilities() []plugin.Capability { return p.capabilities }
func (p *mockPlugin) GetStatus() plugin.PluginStatus {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.status
}

func (p *mockPlugin) Initialize(ctx context.Context, config map[string]any) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.initialized {
		return errors.New("already initialized")
	}
	p.initialized = true
	p.status.State = plugin.PluginStateInitialized
	return nil
}

func (p *mockPlugin) Start(ctx context.Context) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if !p.initialized {
		return errors.New("not initialized")
	}
	if p.started {
		return errors.New("already started")
	}
	p.started = true
	p.status.State = plugin.PluginStateRunning
	return nil
}

func (p *mockPlugin) Stop() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if !p.started {
		return nil
	}
	p.started = false
	p.status.State = plugin.PluginStateStopped
	return nil
}

// TestPluginRegistry tests the plugin registry functionality
func TestPluginRegistry(t *testing.T) {
	registry := plugin.NewRegistry()

	// Test registering a plugin
	plugin1 := newMockPlugin("plugin1", "1.0.0")
	err := registry.Register(plugin1)
	if err != nil {
		t.Fatalf("Failed to register plugin: %v", err)
	}

	// Test getting a plugin
	retrieved, err := registry.Get("plugin1")
	if err != nil {
		t.Fatalf("Failed to get plugin: %v", err)
	}
	if retrieved.GetName() != "plugin1" {
		t.Errorf("Expected plugin name 'plugin1', got '%s'", retrieved.GetName())
	}

	// Test duplicate registration
	err = registry.Register(plugin1)
	if err == nil {
		t.Error("Expected error for duplicate plugin registration")
	}

	// Test listing plugins
	plugins := registry.List()
	if len(plugins) != 1 {
		t.Errorf("Expected 1 plugin, got %d", len(plugins))
	}

	// Test getting plugin by capability
	validators := registry.GetByCapability(plugin.CapabilityValidator)
	if len(validators) != 1 {
		t.Errorf("Expected 1 validator plugin, got %d", len(validators))
	}

	// Test unregistering
	err = registry.Unregister("plugin1")
	if err != nil {
		t.Fatalf("Failed to unregister plugin: %v", err)
	}

	plugins = registry.List()
	if len(plugins) != 0 {
		t.Errorf("Expected 0 plugins after unregister, got %d", len(plugins))
	}
}

// TestPluginDependencies tests plugin dependency management
func TestPluginDependencies(t *testing.T) {
	registry := plugin.NewRegistry()

	// Register base plugin
	base := newMockPlugin("base", "1.0.0")
	err := registry.Register(base)
	if err != nil {
		t.Fatalf("Failed to register base plugin: %v", err)
	}

	// Register dependent plugin
	dependent := newMockPlugin("dependent", "1.0.0")
	dependent.dependencies = []string{"base"}
	err = registry.Register(dependent)
	if err != nil {
		t.Fatalf("Failed to register dependent plugin: %v", err)
	}

	// Try to register plugin with missing dependency
	orphan := newMockPlugin("orphan", "1.0.0")
	orphan.dependencies = []string{"missing"}
	err = registry.Register(orphan)
	if err == nil {
		t.Error("Expected error for missing dependency")
	}

	// Try to unregister plugin that others depend on
	err = registry.Unregister("base")
	if err == nil {
		t.Error("Expected error when unregistering plugin with dependents")
	}
}

// TestPluginLifecycle tests plugin initialization and start/stop
func TestPluginLifecycle(t *testing.T) {
	registry := plugin.NewRegistry()
	ctx := context.Background()

	// Register plugins
	plugin1 := newMockPlugin("plugin1", "1.0.0")
	plugin2 := newMockPlugin("plugin2", "1.0.0")

	registry.Register(plugin1)
	registry.Register(plugin2)

	// Initialize all plugins
	configs := map[string]map[string]any{
		"plugin1": {"key": "value1"},
		"plugin2": {"key": "value2"},
	}

	err := registry.InitializeAll(ctx, configs)
	if err != nil {
		t.Fatalf("Failed to initialize plugins: %v", err)
	}

	if !plugin1.initialized || !plugin2.initialized {
		t.Error("Plugins not properly initialized")
	}

	// Start all plugins
	err = registry.StartAll(ctx)
	if err != nil {
		t.Fatalf("Failed to start plugins: %v", err)
	}

	if !plugin1.started || !plugin2.started {
		t.Error("Plugins not properly started")
	}

	// Stop all plugins
	err = registry.StopAll()
	if err != nil {
		t.Fatalf("Failed to stop plugins: %v", err)
	}

	if plugin1.started || plugin2.started {
		t.Error("Plugins not properly stopped")
	}
}

// TestHookManager tests hook management and execution
func TestHookManager(t *testing.T) {
	manager := plugin.NewHookManager()
	ctx := context.Background()

	// Track hook executions
	var executed []string
	var mu sync.Mutex

	// Register hooks with different priorities
	hook1 := plugin.NewHookFunc("hook1", 10, func(ctx context.Context, data any) error {
		mu.Lock()
		executed = append(executed, "hook1")
		mu.Unlock()
		return nil
	})

	hook2 := plugin.NewHookFunc("hook2", 5, func(ctx context.Context, data any) error {
		mu.Lock()
		executed = append(executed, "hook2")
		mu.Unlock()
		return nil
	})

	hook3 := plugin.NewHookFunc("hook3", 15, func(ctx context.Context, data any) error {
		mu.Lock()
		executed = append(executed, "hook3")
		mu.Unlock()
		return nil
	})

	// Register hooks
	manager.Register(plugin.HookBeforeBlockValidate, hook1)
	manager.Register(plugin.HookBeforeBlockValidate, hook2)
	manager.Register(plugin.HookBeforeBlockValidate, hook3)

	// Execute hooks
	err := manager.Execute(ctx, plugin.HookBeforeBlockValidate, nil)
	if err != nil {
		t.Fatalf("Hook execution failed: %v", err)
	}

	// Check execution order (should be priority order: hook2, hook1, hook3)
	mu.Lock()
	if len(executed) != 3 {
		mu.Unlock()
		t.Fatalf("Expected 3 hooks executed, got %d", len(executed))
	}

	if executed[0] != "hook2" || executed[1] != "hook1" || executed[2] != "hook3" {
		mu.Unlock()
		t.Errorf("Hooks executed in wrong order: %v", executed)
		return
	}

	// Test disabling a hook
	hook2.SetEnabled(false)
	executed = []string{}
	mu.Unlock() // Unlock before next Execute

	err = manager.Execute(ctx, plugin.HookBeforeBlockValidate, nil)
	if err != nil {
		t.Fatalf("Hook execution failed: %v", err)
	}

	mu.Lock()
	if len(executed) != 2 {
		mu.Unlock()
		t.Errorf("Expected 2 hooks executed (hook2 disabled), got %d", len(executed))
		return
	}
	executed = []string{}
	mu.Unlock()

	// Test unregistering a hook
	err = manager.Unregister(plugin.HookBeforeBlockValidate, "hook1")
	if err != nil {
		t.Fatalf("Failed to unregister hook: %v", err)
	}

	err = manager.Execute(ctx, plugin.HookBeforeBlockValidate, nil)
	if err != nil {
		t.Fatalf("Hook execution failed: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(executed) != 1 || executed[0] != "hook3" {
		t.Errorf("Expected only hook3 executed, got %v", executed)
	}
}

// TestHookError tests hook error handling
func TestHookError(t *testing.T) {
	manager := plugin.NewHookManager()
	ctx := context.Background()

	// Hook that returns error but continues
	hook1 := plugin.NewHookFunc("hook1", 1, func(ctx context.Context, data any) error {
		return errors.New("hook1 error")
	})

	// Hook that should execute after error
	var hook2Executed bool
	hook2 := plugin.NewHookFunc("hook2", 2, func(ctx context.Context, data any) error {
		hook2Executed = true
		return nil
	})

	manager.Register(plugin.HookBeforeBlockValidate, hook1)
	manager.Register(plugin.HookBeforeBlockValidate, hook2)

	// Execute should continue despite hook1 error
	err := manager.Execute(ctx, plugin.HookBeforeBlockValidate, nil)
	if err != nil {
		t.Fatalf("Hook execution should continue on error: %v", err)
	}

	if !hook2Executed {
		t.Error("Hook2 should have executed despite hook1 error")
	}
}

// TestEventBus tests event publishing and subscription
func TestEventBus(t *testing.T) {
	eventBus := plugin.NewEventBus()

	// Track received events
	var received []*plugin.Event
	var mu sync.Mutex
	eventReceived := make(chan struct{}, 3)

	// Subscribe to block events
	subID := eventBus.Subscribe(
		[]plugin.EventType{plugin.EventBlockProposed, plugin.EventBlockAccepted},
		func(ctx context.Context, event *plugin.Event) error {
			mu.Lock()
			received = append(received, event)
			mu.Unlock()
			eventReceived <- struct{}{}
			return nil
		},
	)

	// Publish events
	event1 := plugin.NewEvent(plugin.EventBlockProposed, "test", map[string]any{"block": 1})
	event2 := plugin.NewEvent(plugin.EventBlockAccepted, "test", map[string]any{"block": 1})
	event3 := plugin.NewEvent(plugin.EventBlockRejected, "test", map[string]any{"block": 2})

	eventBus.Publish(event1)
	eventBus.Publish(event2)
	eventBus.Publish(event3) // Should not be received

	// Wait for async handlers to process (with timeout)
	timeout := time.After(1 * time.Second)
	for i := 0; i < 2; i++ {
		select {
		case <-eventReceived:
			// Event processed
		case <-timeout:
			t.Fatal("Timeout waiting for events to be processed")
		}
	}

	mu.Lock()
	defer mu.Unlock()

	if len(received) != 2 {
		t.Errorf("Expected 2 events received, got %d", len(received))
	}

	// Test unsubscribe
	err := eventBus.Unsubscribe(subID)
	if err != nil {
		t.Fatalf("Failed to unsubscribe: %v", err)
	}

	received = []*plugin.Event{}
	eventBus.Publish(event1)

	// Give a brief moment for any potential (erroneous) processing
	select {
	case <-eventReceived:
		t.Error("Should not receive events after unsubscribe")
	case <-time.After(100 * time.Millisecond):
		// Expected - no event should be received
	}

	if len(received) != 0 {
		t.Error("Should not receive events after unsubscribe")
	}
}

// TestEventBusAsync tests async event delivery
func TestEventBusAsync(t *testing.T) {
	eventBus := plugin.NewEventBus()

	var counter int32
	wg := &sync.WaitGroup{}

	// Subscribe with async handler
	eventBus.SubscribeAsync(
		[]plugin.EventType{plugin.EventBlockProposed},
		func(ctx context.Context, event *plugin.Event) error {
			defer wg.Done()
			time.Sleep(10 * time.Millisecond) // Simulate processing
			atomic.AddInt32(&counter, 1)
			return nil
		},
	)

	// Publish multiple events
	wg.Add(3)
	for i := 0; i < 3; i++ {
		event := plugin.NewEvent(plugin.EventBlockProposed, "test", i)
		eventBus.Publish(event)
	}

	// Wait for async processing
	wg.Wait()

	if atomic.LoadInt32(&counter) != 3 {
		t.Errorf("Expected 3 async events processed, got %d", counter)
	}
}

// TestEventFilter tests event filtering
func TestEventFilter(t *testing.T) {
	eventBus := plugin.NewEventBus()

	var received []*plugin.Event
	var mu sync.Mutex
	eventReceived := make(chan struct{}, 3)

	// Subscribe with filter
	filter := func(event *plugin.Event) bool {
		// Only accept events from "allowed" source
		return event.Source == "allowed"
	}

	eventBus.SubscribeWithFilter(
		[]plugin.EventType{plugin.EventBlockProposed},
		func(ctx context.Context, event *plugin.Event) error {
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
	event1 := plugin.NewEvent(plugin.EventBlockProposed, "allowed", nil)
	event2 := plugin.NewEvent(plugin.EventBlockProposed, "blocked", nil)
	event3 := plugin.NewEvent(plugin.EventBlockProposed, "allowed", nil)

	eventBus.Publish(event1)
	eventBus.Publish(event2)
	eventBus.Publish(event3)

	// Wait for the 2 allowed events (with timeout)
	timeout := time.After(1 * time.Second)
	for i := 0; i < 2; i++ {
		select {
		case <-eventReceived:
			// Event processed
		case <-timeout:
			t.Fatal("Timeout waiting for filtered events")
		}
	}

	mu.Lock()
	defer mu.Unlock()

	if len(received) != 2 {
		t.Errorf("Expected 2 filtered events, got %d", len(received))
	}
}

// TestEventHistory tests event history tracking
func TestEventHistory(t *testing.T) {
	eventBus := plugin.NewEventBus()

	// Publish some events
	for i := 0; i < 5; i++ {
		event := plugin.NewEvent(plugin.EventBlockProposed, "test", i)
		eventBus.Publish(event)
	}

	// Get history
	history := eventBus.GetHistory(3)
	if len(history) != 3 {
		t.Errorf("Expected 3 events in history, got %d", len(history))
	}

	// Check that we got the latest events
	lastEvent := history[len(history)-1]
	if lastEvent.Data.(int) != 4 {
		t.Errorf("Expected last event data to be 4, got %v", lastEvent.Data)
	}
}