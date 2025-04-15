package plugin

import (
	"context"
	"fmt"
	"sync"
)

// Plugin represents a consensus plugin that can extend functionality
type Plugin interface {
	// GetName returns the unique name of the plugin
	GetName() string

	// GetVersion returns the plugin version
	GetVersion() string

	// Initialize is called when the plugin is registered
	Initialize(ctx context.Context, config map[string]any) error

	// Start begins plugin operations
	Start(ctx context.Context) error

	// Stop halts plugin operations
	Stop() error

	// GetDependencies returns plugin names this plugin depends on
	GetDependencies() []string

	// GetCapabilities returns what capabilities this plugin provides
	GetCapabilities() []Capability

	// GetStatus returns the current plugin status
	GetStatus() PluginStatus
}

// Capability represents a specific capability a plugin provides
type Capability string

const (
	// CapabilityValidator indicates the plugin provides validation
	CapabilityValidator Capability = "validator"

	// CapabilityWorker indicates the plugin provides consensus work processing
	CapabilityWorker Capability = "worker"

	// CapabilityHasher indicates the plugin provides hashing
	CapabilityHasher Capability = "hasher"

	// CapabilityMonitor indicates the plugin provides monitoring
	CapabilityMonitor Capability = "monitor"

	// CapabilityStorage indicates the plugin provides storage
	CapabilityStorage Capability = "storage"

	// CapabilityNetwork indicates the plugin provides networking
	CapabilityNetwork Capability = "network"
)

// PluginStatus represents the current state of a plugin
type PluginStatus struct {
	State   PluginState    `json:"state"`
	Message string         `json:"message,omitempty"`
	Error   error          `json:"error,omitempty"`
	Metrics map[string]any `json:"metrics,omitempty"`
}

// PluginState represents the plugin's lifecycle state
type PluginState string

const (
	// PluginStateUninitialized means the plugin hasn't been initialized
	PluginStateUninitialized PluginState = "uninitialized"

	// PluginStateInitialized means the plugin is initialized but not started
	PluginStateInitialized PluginState = "initialized"

	// PluginStateRunning means the plugin is actively running
	PluginStateRunning PluginState = "running"

	// PluginStateStopped means the plugin has been stopped
	PluginStateStopped PluginState = "stopped"

	// PluginStateError means the plugin encountered an error
	PluginStateError PluginState = "error"
)

// Registry manages plugin registration and lifecycle
type Registry struct {
	mu       sync.RWMutex
	plugins  map[string]Plugin
	hooks    map[HookPoint][]Hook
	order    []string // Maintains registration order
	started  bool
	ctx      context.Context
	cancel   context.CancelFunc
	eventBus *EventBus
}

// NewRegistry creates a new plugin registry
func NewRegistry() *Registry {
	ctx, cancel := context.WithCancel(context.Background())
	return &Registry{
		plugins:  make(map[string]Plugin),
		hooks:    make(map[HookPoint][]Hook),
		order:    []string{},
		eventBus: NewEventBus(),
		ctx:      ctx,
		cancel:   cancel,
	}
}

// Register adds a plugin to the registry
func (r *Registry) Register(plugin Plugin) error {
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
func (r *Registry) Get(name string) (Plugin, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	plugin, exists := r.plugins[name]
	if !exists {
		return nil, fmt.Errorf("plugin '%s' not found", name)
	}

	return plugin, nil
}

// GetByCapability returns all plugins with a specific capability
func (r *Registry) GetByCapability(capability Capability) []Plugin {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var result []Plugin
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
func (r *Registry) List() []Plugin {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]Plugin, 0, len(r.order))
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

// RegisterHook registers a hook for a specific hook point
func (r *Registry) RegisterHook(point HookPoint, hook Hook) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.hooks[point] = append(r.hooks[point], hook)
}

// ExecuteHooks executes all hooks for a specific point
func (r *Registry) ExecuteHooks(point HookPoint, data any) error {
	r.mu.RLock()
	hooks := r.hooks[point]
	r.mu.RUnlock()

	for _, hook := range hooks {
		if err := hook.Execute(r.ctx, data); err != nil {
			if !hook.ContinueOnError() {
				return fmt.Errorf("hook execution failed at %s: %w", point, err)
			}
		}
	}

	return nil
}

// GetEventBus returns the event bus for publishing/subscribing to events
func (r *Registry) GetEventBus() *EventBus {
	return r.eventBus
}

// Close shuts down the registry and all plugins
func (r *Registry) Close() error {
	if err := r.StopAll(); err != nil {
		return err
	}
	r.eventBus.Close()
	return nil
}
