package interfaces

import (
	"context"
)

// Hook represents a function that can be executed at specific points in the consensus flow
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

// Extension represents an extension point where custom logic can be added
type Extension interface {
	// GetName returns the extension name
	GetName() string

	// GetType returns the extension type
	GetType() ExtensionType

	// Execute runs the extension logic
	Execute(ctx context.Context, input ExtensionInput) (ExtensionOutput, error)

	// Validate checks if the extension can handle the input
	Validate(input ExtensionInput) error

	// GetMetadata returns extension metadata
	GetMetadata() ExtensionMetadata
}

// ExtensionType categorizes extensions
type ExtensionType string

const (
	// ExtensionTypeValidator adds custom validation logic
	ExtensionTypeValidator ExtensionType = "validator"

	// ExtensionTypeWorker adds custom worker strategies
	ExtensionTypeWorker ExtensionType = "worker"

	// ExtensionTypeHasher adds custom hash algorithms
	ExtensionTypeHasher ExtensionType = "hasher"

	// ExtensionTypeDifficulty adds custom difficulty algorithms
	ExtensionTypeDifficulty ExtensionType = "difficulty"

	// ExtensionTypeRule adds custom consensus rules
	ExtensionTypeRule ExtensionType = "rule"

	// ExtensionTypeMetric adds custom metrics collection
	ExtensionTypeMetric ExtensionType = "metric"

	// ExtensionTypeStorage adds custom storage backends
	ExtensionTypeStorage ExtensionType = "storage"

	// ExtensionTypeNetwork adds custom network protocols
	ExtensionTypeNetwork ExtensionType = "network"

	// ExtensionTypeTransform adds data transformation logic
	ExtensionTypeTransform ExtensionType = "transform"

	// ExtensionTypeSerializer adds custom serialization
	ExtensionTypeSerializer ExtensionType = "serializer"

	// ExtensionTypeCompressor adds custom compression
	ExtensionTypeCompressor ExtensionType = "compressor"

	// ExtensionTypeCrypto adds custom cryptography
	ExtensionTypeCrypto ExtensionType = "crypto"

	// ExtensionTypeMiddleware adds middleware processing
	ExtensionTypeMiddleware ExtensionType = "middleware"
)

// ExtensionInput contains input data for an extension
type ExtensionInput struct {
	Type    ExtensionType  `json:"type"`
	Data    any            `json:"data"`
	Context map[string]any `json:"context,omitempty"`
}

// ExtensionOutput contains output from an extension
type ExtensionOutput struct {
	Success  bool           `json:"success"`
	Result   any            `json:"result,omitempty"`
	Error    string         `json:"error,omitempty"`
	Metadata map[string]any `json:"metadata,omitempty"`
}

// ExtensionMetadata describes an extension
type ExtensionMetadata struct {
	Name         string         `json:"name"`
	Version      string         `json:"version"`
	Description  string         `json:"description"`
	Author       string         `json:"author,omitempty"`
	License      string         `json:"license,omitempty"`
	Capabilities []string       `json:"capabilities,omitempty"`
	Config       map[string]any `json:"config,omitempty"`
}

// ExtensionPoint defines where extensions can be plugged in
type ExtensionPoint struct {
	Name        string
	Type        ExtensionType
	Description string
	Required    bool
	Multiple    bool // Allow multiple extensions at this point
}

// Plugin represents a pluggable component that can extend consensus functionality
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
