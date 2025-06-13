package plugin

import (
	"context"
	"fmt"
	"sync"

	"github.com/zde37/forge/interfaces"
)

// Registry manages plugin registration and lifecycle
type Registry struct {
	mu          sync.RWMutex
	plugins     map[string]interfaces.Plugin
	hookManager *HookManager
	order       []string // Maintains registration order
	started     bool
	ctx         context.Context
	cancel      context.CancelFunc
	eventBus    *EventBus
}

// NewRegistry creates a new plugin registry
func NewRegistry() *Registry {
	ctx, cancel := context.WithCancel(context.Background())
	return &Registry{
		plugins:     make(map[string]interfaces.Plugin),
		hookManager: NewHookManager(),
		order:       []string{},
		eventBus:    NewEventBus(),
		ctx:         ctx,
		cancel:      cancel,
	}
}

// Register adds a plugin to the registry
func (r *Registry) Register(plugin interfaces.Plugin) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.started {
		return fmt.Errorf("cannot register plugin after registry is started")
	}

	name := plugin.GetName()
	if _, exists := r.plugins[name]; exists {
		return fmt.Errorf("plugin '%s' already registered", name)
	}

	// Check dependencies
	for _, dep := range plugin.GetDependencies() {
		if _, exists := r.plugins[dep]; !exists {
			return fmt.Errorf("dependency '%s' not found for plugin '%s'", dep, name)
		}
	}

	r.plugins[name] = plugin
	r.order = append(r.order, name)

	return nil
}

// Unregister removes a plugin from the registry
func (r *Registry) Unregister(name string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.started {
		return fmt.Errorf("cannot unregister plugin while registry is running")
	}

	if _, exists := r.plugins[name]; !exists {
		return fmt.Errorf("plugin '%s' not found", name)
	}

	// Check if other plugins depend on this one
	for pName, plugin := range r.plugins {
		if pName == name {
			continue
		}
		for _, dep := range plugin.GetDependencies() {
			if dep == name {
				return fmt.Errorf("plugin '%s' depends on '%s', cannot unregister", pName, name)
			}
		}
	}

	delete(r.plugins, name)

	// Remove from order slice
	newOrder := []string{}
	for _, p := range r.order {
		if p != name {
			newOrder = append(newOrder, p)
		}
	}
	r.order = newOrder

	return nil
}

// Get returns a plugin by name
func (r *Registry) Get(name string) (interfaces.Plugin, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	plugin, exists := r.plugins[name]
	if !exists {
		return nil, fmt.Errorf("plugin '%s' not found", name)
	}

	return plugin, nil
}

// GetByCapability returns all plugins with a specific capability
func (r *Registry) GetByCapability(capability interfaces.Capability) []interfaces.Plugin {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var result []interfaces.Plugin
	for _, plugin := range r.plugins {
		for _, cap := range plugin.GetCapabilities() {
			if cap == capability {
				result = append(result, plugin)
				break
			}
		}
	}
	return result
}

// List returns all registered plugins
func (r *Registry) List() []interfaces.Plugin {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]interfaces.Plugin, 0, len(r.order))
	for _, name := range r.order {
		result = append(result, r.plugins[name])
	}
	return result
}

// InitializeAll initializes all plugins in dependency order
func (r *Registry) InitializeAll(ctx context.Context, configs map[string]map[string]any) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Initialize in registration order (assumes dependencies are registered first)
	for _, name := range r.order {
		plugin := r.plugins[name]
		config := configs[name]
		if config == nil {
			config = make(map[string]any)
		}

		if err := plugin.Initialize(ctx, config); err != nil {
			return fmt.Errorf("failed to initialize plugin '%s': %w", name, err)
		}
	}

	return nil
}

// StartAll starts all plugins
func (r *Registry) StartAll(ctx context.Context) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.started {
		return fmt.Errorf("registry already started")
	}

	for _, name := range r.order {
		plugin := r.plugins[name]
		if err := plugin.Start(ctx); err != nil {
			// Stop already started plugins
			for i := range r.order {
				if r.order[i] == name {
					break
				}
				_ = r.plugins[r.order[i]].Stop()
			}
			return fmt.Errorf("failed to start plugin '%s': %w", name, err)
		}
	}

	r.started = true
	return nil
}

// StopAll stops all plugins in reverse order
func (r *Registry) StopAll() error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if !r.started {
		return nil
	}

	var firstErr error
	// Stop in reverse order
	for i := len(r.order) - 1; i >= 0; i-- {
		plugin := r.plugins[r.order[i]]
		if err := plugin.Stop(); err != nil && firstErr == nil {
			firstErr = fmt.Errorf("failed to stop plugin '%s': %w", r.order[i], err)
		}
	}

	r.started = false
	r.cancel()

	return firstErr
}

// RegisterHook registers a hook for a specific hook point with priority support
func (r *Registry) RegisterHook(point HookPoint, hook interfaces.Hook) {
	r.hookManager.Register(point, hook)
}

// ExecuteHooks executes all hooks for a specific point in priority order
func (r *Registry) ExecuteHooks(point HookPoint, data any) error {
	return r.hookManager.Execute(r.ctx, point, data)
}

// GetEventBus returns the event bus for publishing/subscribing to events
func (r *Registry) GetEventBus() *EventBus {
	return r.eventBus
}

// GetHookManager returns the hook manager for direct access to hook operations
func (r *Registry) GetHookManager() *HookManager {
	return r.hookManager
}

// Close shuts down the registry and all plugins
func (r *Registry) Close() error {
	if err := r.StopAll(); err != nil {
		return err
	}
	r.eventBus.Close()
	return nil
}

// Clone creates a deep copy of the Registry
// Note: This clones the structure but plugins themselves are references (as they're interfaces)
// The cloned registry will have:
// - The same plugins registered (but not initialized/started)
// - A clone of the HookManager with all hooks
// - A new EventBus (subscriptions are not cloned)
func (r *Registry) Clone() *Registry {
	r.mu.RLock()
	defer r.mu.RUnlock()

	// Create a new registry
	newRegistry := NewRegistry()

	// Copy plugins (the plugins themselves are interfaces, so we copy references)
	// We maintain the same registration order
	for _, name := range r.order {
		if plugin, exists := r.plugins[name]; exists {
			// Register the plugin in the new registry
			// We ignore errors here since these plugins were already validated
			_ = newRegistry.Register(plugin)
		}
	}

	// Clone the HookManager with all hooks and priorities
	newRegistry.hookManager = r.hookManager.Clone()

	// Note: We don't clone the EventBus subscriptions as they're runtime state
	// The new registry gets a fresh EventBus

	// We also don't copy the started state or context
	// The cloned registry is in a fresh, unstarted state

	return newRegistry
}
