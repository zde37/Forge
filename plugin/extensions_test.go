package plugin_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/zde37/forge/interfaces"
	"github.com/zde37/forge/plugin"
)

// Mock extension for testing
type mockExtension struct {
	name     string
	extType  plugin.ExtensionType
	metadata plugin.ExtensionMetadata
}

func newMockExtension(name string, extType plugin.ExtensionType) *mockExtension {
	return &mockExtension{
		name:    name,
		extType: extType,
		metadata: plugin.ExtensionMetadata{
			Name:        name,
			Version:     "1.0.0",
			Description: "Mock extension for testing",
		},
	}
}

func (e *mockExtension) GetName() string                      { return e.name }
func (e *mockExtension) GetType() plugin.ExtensionType        { return e.extType }
func (e *mockExtension) GetMetadata() plugin.ExtensionMetadata { return e.metadata }

func (e *mockExtension) Validate(input plugin.ExtensionInput) error {
	if input.Type != e.extType {
		return fmt.Errorf("type mismatch: expected %s, got %s", e.extType, input.Type)
	}
	return nil
}

func (e *mockExtension) Execute(ctx context.Context, input plugin.ExtensionInput) (plugin.ExtensionOutput, error) {
	return plugin.ExtensionOutput{
		Success: true,
		Result:  fmt.Sprintf("processed by %s", e.name),
	}, nil
}

// TestExtensionRegistry tests extension registration and execution
func TestExtensionRegistry(t *testing.T) {
	registry := plugin.NewExtensionRegistry()

	// Register extension points
	point1 := &plugin.ExtensionPoint{
		Name:        "validation",
		Type:        plugin.ExtensionTypeValidator,
		Description: "Block validation extension point",
		Required:    false,
		Multiple:    true,
	}

	point2 := &plugin.ExtensionPoint{
		Name:        "hashing",
		Type:        plugin.ExtensionTypeHasher,
		Description: "Hash algorithm extension point",
		Required:    false,
		Multiple:    false,
	}

	err := registry.RegisterExtensionPoint(point1)
	if err != nil {
		t.Fatalf("Failed to register extension point: %v", err)
	}

	err = registry.RegisterExtensionPoint(point2)
	if err != nil {
		t.Fatalf("Failed to register extension point: %v", err)
	}

	// Test duplicate point registration
	err = registry.RegisterExtensionPoint(point1)
	if err == nil {
		t.Error("Expected error for duplicate extension point")
	}

	// Register extensions
	ext1 := newMockExtension("validator1", plugin.ExtensionTypeValidator)
	ext2 := newMockExtension("validator2", plugin.ExtensionTypeValidator)
	ext3 := newMockExtension("hasher1", plugin.ExtensionTypeHasher)

	err = registry.RegisterExtension("validation", ext1)
	if err != nil {
		t.Fatalf("Failed to register extension: %v", err)
	}

	err = registry.RegisterExtension("validation", ext2)
	if err != nil {
		t.Fatalf("Failed to register second validator: %v", err)
	}

	err = registry.RegisterExtension("hashing", ext3)
	if err != nil {
		t.Fatalf("Failed to register hasher: %v", err)
	}

	// Test registering to non-existent point
	err = registry.RegisterExtension("nonexistent", ext1)
	if err == nil {
		t.Error("Expected error for non-existent extension point")
	}

	// Test type mismatch
	wrongType := newMockExtension("wrong", plugin.ExtensionTypeWorker)
	err = registry.RegisterExtension("validation", wrongType)
	if err == nil {
		t.Error("Expected error for type mismatch")
	}

	// Test multiple extensions on non-multiple point
	ext4 := newMockExtension("hasher2", plugin.ExtensionTypeHasher)
	err = registry.RegisterExtension("hashing", ext4)
	if err == nil {
		t.Error("Expected error for multiple extensions on non-multiple point")
	}

	// Get extensions
	validators, err := registry.GetExtensions("validation")
	if err != nil {
		t.Fatalf("Failed to get extensions: %v", err)
	}

	if len(validators) != 2 {
		t.Errorf("Expected 2 validators, got %d", len(validators))
	}

	// Execute extensions
	ctx := context.Background()
	input := plugin.ExtensionInput{
		Type: plugin.ExtensionTypeValidator,
		Data: "test data",
	}

	outputs, err := registry.ExecuteExtensions(ctx, "validation", input)
	if err != nil {
		t.Fatalf("Failed to execute extensions: %v", err)
	}

	if len(outputs) != 2 {
		t.Errorf("Expected 2 outputs, got %d", len(outputs))
	}

	for i, output := range outputs {
		if !output.Success {
			t.Errorf("Extension %d failed: %s", i, output.Error)
		}
	}
}

// TestValidatorExtension tests the built-in validator extension
func TestValidatorExtension(t *testing.T) {
	// Create mock validator
	validator := &mockValidator{
		name:    "TestValidator",
		enabled: true,
	}

	ext := plugin.NewValidatorExtension("test-validator", validator)

	// Test metadata
	if ext.GetName() != "test-validator" {
		t.Errorf("Expected name 'test-validator', got '%s'", ext.GetName())
	}

	if ext.GetType() != plugin.ExtensionTypeValidator {
		t.Errorf("Expected type %s, got %s", plugin.ExtensionTypeValidator, ext.GetType())
	}

	// Test validation
	input := plugin.ExtensionInput{
		Type: plugin.ExtensionTypeValidator,
		Data: &mockBlock{},
	}

	err := ext.Validate(input)
	if err != nil {
		t.Fatalf("Validation failed: %v", err)
	}

	// Test with wrong input type
	wrongInput := plugin.ExtensionInput{
		Type: plugin.ExtensionTypeHasher,
		Data: &mockBlock{},
	}

	err = ext.Validate(wrongInput)
	if err == nil {
		t.Error("Expected validation error for wrong input type")
	}

	// Test execution
	ctx := context.Background()
	output, err := ext.Execute(ctx, input)
	if err != nil {
		t.Fatalf("Execution failed: %v", err)
	}

	if !output.Success {
		t.Error("Expected successful execution")
	}

	result, ok := output.Result.(interfaces.ValidationResult)
	if !ok {
		t.Fatal("Expected ValidationResult in output")
	}

	if !result.Valid {
		t.Error("Expected valid result from mock validator")
	}
}

// TestHasherExtension tests the built-in hasher extension
func TestHasherExtension(t *testing.T) {
	// Create mock hasher
	hasher := &mockHasher{
		algorithm: "SHA256",
		hashSize:  32,
	}

	ext := plugin.NewHasherExtension("test-hasher", hasher)

	// Test metadata
	if ext.GetType() != plugin.ExtensionTypeHasher {
		t.Errorf("Expected type %s, got %s", plugin.ExtensionTypeHasher, ext.GetType())
	}

	// Test execution
	ctx := context.Background()
	input := plugin.ExtensionInput{
		Type: plugin.ExtensionTypeHasher,
		Data: []byte("test data"),
	}

	output, err := ext.Execute(ctx, input)
	if err != nil {
		t.Fatalf("Execution failed: %v", err)
	}

	if !output.Success {
		t.Error("Expected successful execution")
	}

	hash, ok := output.Result.([]byte)
	if !ok {
		t.Fatal("Expected []byte in output")
	}

	if len(hash) != 32 {
		t.Errorf("Expected 32-byte hash, got %d bytes", len(hash))
	}

	// Check metadata
	if output.Metadata["algorithm"] != "SHA256" {
		t.Error("Expected SHA256 in metadata")
	}
}

// TestMiddlewareExtension tests the middleware extension
func TestMiddlewareExtension(t *testing.T) {
	// Create middleware that transforms data
	middleware := func(ctx context.Context, data any) (any, error) {
		str, ok := data.(string)
		if !ok {
			return nil, fmt.Errorf("expected string data")
		}
		return fmt.Sprintf("transformed: %s", str), nil
	}

	ext := plugin.NewMiddlewareExtension("test-middleware", middleware)

	// Test execution
	ctx := context.Background()
	input := plugin.ExtensionInput{
		Type: plugin.ExtensionTypeMiddleware,
		Data: "original",
	}

	output, err := ext.Execute(ctx, input)
	if err != nil {
		t.Fatalf("Execution failed: %v", err)
	}

	if !output.Success {
		t.Error("Expected successful execution")
	}

	result, ok := output.Result.(string)
	if !ok {
		t.Fatal("Expected string in output")
	}

	if result != "transformed: original" {
		t.Errorf("Expected 'transformed: original', got '%s'", result)
	}
}

// TestExtensionChain tests chaining multiple extensions
func TestExtensionChain(t *testing.T) {
	// Create chain of middleware extensions
	ext1 := plugin.NewMiddlewareExtension("add-prefix", func(ctx context.Context, data any) (any, error) {
		str := data.(string)
		return fmt.Sprintf("prefix-%s", str), nil
	})

	ext2 := plugin.NewMiddlewareExtension("add-suffix", func(ctx context.Context, data any) (any, error) {
		str := data.(string)
		return fmt.Sprintf("%s-suffix", str), nil
	})

	ext3 := plugin.NewMiddlewareExtension("uppercase", func(ctx context.Context, data any) (any, error) {
		str := data.(string)
		return fmt.Sprintf("FINAL: %s", str), nil
	})

	chain := plugin.NewExtensionChain(ext1, ext2, ext3)

	// Execute chain
	ctx := context.Background()
	input := plugin.ExtensionInput{
		Type: plugin.ExtensionTypeMiddleware,
		Data: "data",
	}

	outputs, err := chain.Execute(ctx, input)
	if err != nil {
		t.Fatalf("Chain execution failed: %v", err)
	}

	if len(outputs) != 3 {
		t.Errorf("Expected 3 outputs, got %d", len(outputs))
	}

	// Check final result
	finalOutput := outputs[len(outputs)-1]
	if !finalOutput.Success {
		t.Error("Expected successful final execution")
	}

	expected := "FINAL: prefix-data-suffix"
	if finalOutput.Result != expected {
		t.Errorf("Expected '%s', got '%v'", expected, finalOutput.Result)
	}
}

// TestExtensionFactory tests extension factory registration and creation
func TestExtensionFactory(t *testing.T) {
	registry := plugin.NewExtensionRegistry()

	// Register a factory
	factory := func(config map[string]any) (plugin.Extension, error) {
		name, ok := config["name"].(string)
		if !ok {
			return nil, fmt.Errorf("name not found in config")
		}
		return newMockExtension(name, plugin.ExtensionTypeValidator), nil
	}

	registry.RegisterFactory(plugin.ExtensionTypeValidator, factory)

	// Create extension using factory
	config := map[string]any{
		"name": "factory-created",
	}

	ext, err := registry.CreateExtension(plugin.ExtensionTypeValidator, config)
	if err != nil {
		t.Fatalf("Failed to create extension: %v", err)
	}

	if ext.GetName() != "factory-created" {
		t.Errorf("Expected name 'factory-created', got '%s'", ext.GetName())
	}

	// Test creating with missing factory
	_, err = registry.CreateExtension(plugin.ExtensionTypeWorker, config)
	if err == nil {
		t.Error("Expected error for missing factory")
	}
}

// Mock validator for testing (reusing from previous test file)
type mockValidator struct {
	name     string
	enabled  bool
	priority int
}

func (v *mockValidator) Validate(ctx context.Context, block interfaces.Block) interfaces.ValidationResult {
	return interfaces.ValidationResult{
		Valid:         true,
		Score:         100.0,
		ValidatorName: v.name,
	}
}

func (v *mockValidator) ValidateChain(ctx context.Context, blocks []interfaces.Block) interfaces.ValidationResult {
	return interfaces.ValidationResult{Valid: true}
}

func (v *mockValidator) GetName() string                                 { return v.name }
func (v *mockValidator) GetPriority() int                                { return v.priority }
func (v *mockValidator) IsEnabled() bool                                 { return v.enabled }
func (v *mockValidator) SetEnabled(e bool)                               { v.enabled = e }
func (v *mockValidator) CanValidateAsync() bool                          { return false }
func (v *mockValidator) GetValidationRules() []interfaces.ValidationRule { return nil }
func (v *mockValidator) GetMetrics() interfaces.ValidatorMetrics         { return interfaces.ValidatorMetrics{} }

// Mock block for testing
type mockBlock struct{}

func (b *mockBlock) GetIndex() uint64                    { return 0 }
func (b *mockBlock) GetTimestamp() time.Time             { return time.Now() }
func (b *mockBlock) GetPreviousHash() string             { return "" }
func (b *mockBlock) GetHash() string                     { return "" }
func (b *mockBlock) SetHash(hash string)                 {}
func (b *mockBlock) GetData() []byte                     { return nil }
func (b *mockBlock) SetData(data []byte)                 {}
func (b *mockBlock) GetNonce() uint64                    { return 0 }
func (b *mockBlock) SetNonce(nonce uint64)               {}
func (b *mockBlock) GetDifficulty() any                  { return nil }
func (b *mockBlock) SetDifficulty(difficulty any)        {}
func (b *mockBlock) GetProof() []byte                    { return nil }
func (b *mockBlock) SetProof(proof []byte)               {}
func (b *mockBlock) GetProposer() string                 { return "" }
func (b *mockBlock) SetProposer(proposer string)         {}
func (b *mockBlock) Validate() error                     { return nil }
func (b *mockBlock) Clone() interfaces.Block             { return b }
func (b *mockBlock) Serialize() ([]byte, error)          { return nil, nil }
func (b *mockBlock) GetSize() int                        { return 0 }
func (b *mockBlock) GetMetadata() map[string]any         { return nil }
func (b *mockBlock) SetMetadata(metadata map[string]any) {}

// Mock hasher for testing
type mockHasher struct {
	algorithm string
	hashSize  int
}

func (h *mockHasher) Hash(data []byte) ([]byte, error) {
	// Return mock hash of correct size
	return make([]byte, h.hashSize), nil
}

func (h *mockHasher) HashMultiple(data ...[]byte) ([]byte, error) {
	return make([]byte, h.hashSize), nil
}

func (h *mockHasher) GetAlgorithm() string     { return h.algorithm }
func (h *mockHasher) GetHashSize() int         { return h.hashSize }
func (h *mockHasher) IsSecure() bool           { return true }
func (h *mockHasher) Reset()                   {}
func (h *mockHasher) Clone() interfaces.Hasher { return h }