package plugin

import (
	"context"
	"fmt"
	"sync"

	"github.com/zde37/forge/interfaces"
)

// ExtensionRegistry manages extensions
type ExtensionRegistry struct {
	mu         sync.RWMutex
	extensions map[string][]interfaces.Extension // point name -> extensions
	points     map[string]*interfaces.ExtensionPoint
	factories  map[interfaces.ExtensionType]ExtensionFactory
}

// ExtensionFactory creates extensions of a specific type
type ExtensionFactory func(config map[string]any) (interfaces.Extension, error)

// NewExtensionRegistry creates a new extension registry
func NewExtensionRegistry() *ExtensionRegistry {
	return &ExtensionRegistry{
		extensions: make(map[string][]interfaces.Extension),
		points:     make(map[string]*interfaces.ExtensionPoint),
		factories:  make(map[interfaces.ExtensionType]ExtensionFactory),
	}
}

// RegisterExtensionPoint registers a new extension point
func (r *ExtensionRegistry) RegisterExtensionPoint(point *interfaces.ExtensionPoint) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.points[point.Name]; exists {
		return fmt.Errorf("extension point '%s' already registered", point.Name)
	}

	r.points[point.Name] = point
	r.extensions[point.Name] = []interfaces.Extension{}
	return nil
}

// RegisterExtension adds an extension to a specific point
func (r *ExtensionRegistry) RegisterExtension(pointName string, ext interfaces.Extension) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	point, exists := r.points[pointName]
	if !exists {
		return fmt.Errorf("extension point '%s' not found", pointName)
	}

	// Check if extension type matches
	if ext.GetType() != point.Type {
		return fmt.Errorf("extension type '%s' doesn't match point type '%s'",
			ext.GetType(), point.Type)
	}

	// Check if multiple extensions are allowed
	if !point.Multiple && len(r.extensions[pointName]) > 0 {
		return fmt.Errorf("extension point '%s' doesn't allow multiple extensions", pointName)
	}

	r.extensions[pointName] = append(r.extensions[pointName], ext)
	return nil
}

// GetExtensions returns all extensions for a specific point
func (r *ExtensionRegistry) GetExtensions(pointName string) ([]interfaces.Extension, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if _, exists := r.points[pointName]; !exists {
		return nil, fmt.Errorf("extension point '%s' not found", pointName)
	}

	return r.extensions[pointName], nil
}

// ExecuteExtensions runs all extensions at a specific point
func (r *ExtensionRegistry) ExecuteExtensions(ctx context.Context, pointName string, input interfaces.ExtensionInput) ([]interfaces.ExtensionOutput, error) {
	extensions, err := r.GetExtensions(pointName)
	if err != nil {
		return nil, err
	}

	outputs := make([]interfaces.ExtensionOutput, 0, len(extensions))
	for _, ext := range extensions {
		if err := ext.Validate(input); err != nil {
			outputs = append(outputs, interfaces.ExtensionOutput{
				Success: false,
				Error:   fmt.Sprintf("validation failed: %v", err),
			})
			continue
		}

		output, err := ext.Execute(ctx, input)
		if err != nil {
			output = interfaces.ExtensionOutput{
				Success: false,
				Error:   err.Error(),
			}
		}
		outputs = append(outputs, output)
	}

	return outputs, nil
}

// RegisterFactory registers a factory for creating extensions
func (r *ExtensionRegistry) RegisterFactory(extType interfaces.ExtensionType, factory ExtensionFactory) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.factories[extType] = factory
}

// CreateExtension creates an extension using a registered factory
func (r *ExtensionRegistry) CreateExtension(extType interfaces.ExtensionType, config map[string]any) (interfaces.Extension, error) {
	r.mu.RLock()
	factory, exists := r.factories[extType]
	r.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("no factory registered for type '%s'", extType)
	}

	return factory(config)
}

// Built-in extension implementations

// ValidatorExtension adds custom validation logic
type ValidatorExtension struct {
	name      string
	validator interfaces.Validator
	metadata  interfaces.ExtensionMetadata
}

// NewValidatorExtension creates a new validator extension
func NewValidatorExtension(name string, validator interfaces.Validator) *ValidatorExtension {
	return &ValidatorExtension{
		name:      name,
		validator: validator,
		metadata: interfaces.ExtensionMetadata{
			Name:        name,
			Version:     "1.0.0",
			Description: "Custom validator extension",
		},
	}
}

func (e *ValidatorExtension) GetName() string { return e.name }
func (e *ValidatorExtension) GetType() interfaces.ExtensionType {
	return interfaces.ExtensionTypeValidator
}
func (e *ValidatorExtension) GetMetadata() interfaces.ExtensionMetadata { return e.metadata }

func (e *ValidatorExtension) Validate(input interfaces.ExtensionInput) error {
	if input.Type != interfaces.ExtensionTypeValidator {
		return fmt.Errorf("invalid input type: expected %s, got %s", interfaces.ExtensionTypeValidator, input.Type)
	}
	return nil
}

func (e *ValidatorExtension) Execute(ctx context.Context, input interfaces.ExtensionInput) (interfaces.ExtensionOutput, error) {
	block, ok := input.Data.(interfaces.Block)
	if !ok {
		return interfaces.ExtensionOutput{Success: false}, fmt.Errorf("invalid input data: expected Block")
	}

	result := e.validator.Validate(ctx, block)
	return interfaces.ExtensionOutput{
		Success: result.Valid,
		Result:  result,
	}, nil
}

// HasherExtension adds custom hash algorithms
type HasherExtension struct {
	name     string
	hasher   interfaces.Hasher
	metadata interfaces.ExtensionMetadata
}

// NewHasherExtension creates a new hasher extension
func NewHasherExtension(name string, hasher interfaces.Hasher) *HasherExtension {
	return &HasherExtension{
		name:   name,
		hasher: hasher,
		metadata: interfaces.ExtensionMetadata{
			Name:        name,
			Version:     "1.0.0",
			Description: fmt.Sprintf("Hasher extension for %s algorithm", hasher.GetAlgorithm()),
		},
	}
}

func (e *HasherExtension) GetName() string                           { return e.name }
func (e *HasherExtension) GetType() interfaces.ExtensionType         { return interfaces.ExtensionTypeHasher }
func (e *HasherExtension) GetMetadata() interfaces.ExtensionMetadata { return e.metadata }

func (e *HasherExtension) Validate(input interfaces.ExtensionInput) error {
	if input.Type != interfaces.ExtensionTypeHasher {
		return fmt.Errorf("invalid input type: expected %s, got %s", interfaces.ExtensionTypeHasher, input.Type)
	}
	return nil
}

func (e *HasherExtension) Execute(ctx context.Context, input interfaces.ExtensionInput) (interfaces.ExtensionOutput, error) {
	data, ok := input.Data.([]byte)
	if !ok {
		return interfaces.ExtensionOutput{Success: false}, fmt.Errorf("invalid input data: expected []byte")
	}

	hash, err := e.hasher.Hash(data)
	if err != nil {
		return interfaces.ExtensionOutput{Success: false, Error: err.Error()}, err
	}

	return interfaces.ExtensionOutput{
		Success: true,
		Result:  hash,
		Metadata: map[string]any{
			"algorithm": e.hasher.GetAlgorithm(),
			"hash_size": e.hasher.GetHashSize(),
		},
	}, nil
}

// MiddlewareExtension adds processing middleware
type MiddlewareExtension struct {
	name       string
	middleware func(context.Context, any) (any, error)
	metadata   interfaces.ExtensionMetadata
}

// NewMiddlewareExtension creates a new middleware extension
func NewMiddlewareExtension(name string, middleware func(context.Context, any) (any, error)) *MiddlewareExtension {
	return &MiddlewareExtension{
		name:       name,
		middleware: middleware,
		metadata: interfaces.ExtensionMetadata{
			Name:        name,
			Version:     "1.0.0",
			Description: "Middleware extension for processing pipeline",
		},
	}
}

func (e *MiddlewareExtension) GetName() string { return e.name }
func (e *MiddlewareExtension) GetType() interfaces.ExtensionType {
	return interfaces.ExtensionTypeMiddleware
}
func (e *MiddlewareExtension) GetMetadata() interfaces.ExtensionMetadata { return e.metadata }

func (e *MiddlewareExtension) Validate(input interfaces.ExtensionInput) error {
	if input.Type != interfaces.ExtensionTypeMiddleware {
		return fmt.Errorf("invalid input type: expected %s, got %s", interfaces.ExtensionTypeMiddleware, input.Type)
	}
	return nil
}

func (e *MiddlewareExtension) Execute(ctx context.Context, input interfaces.ExtensionInput) (interfaces.ExtensionOutput, error) {
	result, err := e.middleware(ctx, input.Data)
	if err != nil {
		return interfaces.ExtensionOutput{Success: false, Error: err.Error()}, err
	}

	return interfaces.ExtensionOutput{
		Success: true,
		Result:  result,
	}, nil
}

// ExtensionChain chains multiple extensions together
type ExtensionChain struct {
	extensions []interfaces.Extension
}

// NewExtensionChain creates a new extension chain
func NewExtensionChain(extensions ...interfaces.Extension) *ExtensionChain {
	return &ExtensionChain{extensions: extensions}
}

// Execute runs all extensions in the chain
func (c *ExtensionChain) Execute(ctx context.Context, input interfaces.ExtensionInput) ([]interfaces.ExtensionOutput, error) {
	outputs := make([]interfaces.ExtensionOutput, 0, len(c.extensions))
	currentInput := input

	for _, ext := range c.extensions {
		output, err := ext.Execute(ctx, currentInput)
		if err != nil {
			return outputs, fmt.Errorf("extension '%s' failed: %w", ext.GetName(), err)
		}

		outputs = append(outputs, output)

		// Use output as input for next extension
		if output.Result != nil {
			currentInput.Data = output.Result
		}
	}

	return outputs, nil
}
