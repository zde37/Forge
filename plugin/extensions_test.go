package plugin

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/zde37/forge/interfaces"
	"github.com/zde37/forge/mocks"
	"go.uber.org/mock/gomock"
)

// TestExtensionRegistry tests extension registration and execution
func TestExtensionRegistry(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	registry := NewExtensionRegistry()

	// Register extension points
	point1 := &interfaces.ExtensionPoint{
		Name:        "validation",
		Type:        interfaces.ExtensionTypeValidator,
		Description: "Block validation extension point",
		Required:    false,
		Multiple:    true,
	}

	point2 := &interfaces.ExtensionPoint{
		Name:        "hashing",
		Type:        interfaces.ExtensionTypeHasher,
		Description: "Hash algorithm extension point",
		Required:    false,
		Multiple:    false,
	}

	err := registry.RegisterExtensionPoint(point1)
	require.NoError(t, err, "Failed to register extension point")

	err = registry.RegisterExtensionPoint(point2)
	require.NoError(t, err, "Failed to register extension point")

	// Test duplicate point registration
	err = registry.RegisterExtensionPoint(point1)
	assert.Error(t, err, "Expected error for duplicate extension point")

	// Create mock extensions
	ext1 := mocks.NewMockExtension(ctrl)
	ext1.EXPECT().GetName().Return("validator1").AnyTimes()
	ext1.EXPECT().GetType().Return(interfaces.ExtensionTypeValidator).AnyTimes()
	ext1.EXPECT().GetMetadata().Return(interfaces.ExtensionMetadata{
		Name:        "validator1",
		Version:     "1.0.0",
		Description: "Mock validator extension",
	}).AnyTimes()

	ext2 := mocks.NewMockExtension(ctrl)
	ext2.EXPECT().GetName().Return("validator2").AnyTimes()
	ext2.EXPECT().GetType().Return(interfaces.ExtensionTypeValidator).AnyTimes()
	ext2.EXPECT().GetMetadata().Return(interfaces.ExtensionMetadata{
		Name:        "validator2",
		Version:     "1.0.0",
		Description: "Mock validator extension 2",
	}).AnyTimes()

	ext3 := mocks.NewMockExtension(ctrl)
	ext3.EXPECT().GetName().Return("hasher1").AnyTimes()
	ext3.EXPECT().GetType().Return(interfaces.ExtensionTypeHasher).AnyTimes()
	ext3.EXPECT().GetMetadata().Return(interfaces.ExtensionMetadata{
		Name:        "hasher1",
		Version:     "1.0.0",
		Description: "Mock hasher extension",
	}).AnyTimes()

	err = registry.RegisterExtension("validation", ext1)
	require.NoError(t, err, "Failed to register extension")

	err = registry.RegisterExtension("validation", ext2)
	require.NoError(t, err, "Failed to register second validator")

	err = registry.RegisterExtension("hashing", ext3)
	require.NoError(t, err, "Failed to register hasher")

	// Test registering to non-existent point
	err = registry.RegisterExtension("nonexistent", ext1)
	assert.Error(t, err, "Expected error for non-existent extension point")

	// Test type mismatch
	wrongType := mocks.NewMockExtension(ctrl)
	wrongType.EXPECT().GetType().Return(interfaces.ExtensionTypeWorker).AnyTimes()
	err = registry.RegisterExtension("validation", wrongType)
	assert.Error(t, err, "Expected error for type mismatch")

	// Test multiple extensions on non-multiple point
	ext4 := mocks.NewMockExtension(ctrl)
	ext4.EXPECT().GetType().Return(interfaces.ExtensionTypeHasher).AnyTimes()
	err = registry.RegisterExtension("hashing", ext4)
	assert.Error(t, err, "Expected error for multiple extensions on non-multiple point")

	// Get extensions
	validators, err := registry.GetExtensions("validation")
	require.NoError(t, err, "Failed to get extensions")

	assert.Len(t, validators, 2, "Expected 2 validators")

	// Execute extensions
	ctx := context.Background()
	input := interfaces.ExtensionInput{
		Type: interfaces.ExtensionTypeValidator,
		Data: "test data",
	}

	// Mock the Validate and Execute calls
	ext1.EXPECT().Validate(input).Return(nil)
	ext1.EXPECT().Execute(ctx, input).Return(interfaces.ExtensionOutput{
		Success: true,
		Result:  "processed by validator1",
	}, nil)

	ext2.EXPECT().Validate(input).Return(nil)
	ext2.EXPECT().Execute(ctx, input).Return(interfaces.ExtensionOutput{
		Success: true,
		Result:  "processed by validator2",
	}, nil)

	outputs, err := registry.ExecuteExtensions(ctx, "validation", input)
	require.NoError(t, err, "Failed to execute extensions")

	assert.Len(t, outputs, 2, "Expected 2 outputs")

	for i, output := range outputs {
		assert.True(t, output.Success, fmt.Sprintf("Extension %d failed: %s", i, output.Error))
	}
}

// TestValidatorExtension tests the built-in validator extension
func TestValidatorExtension(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Create mock validator
	validator := mocks.NewMockValidator(ctrl)
	validator.EXPECT().GetName().Return("TestValidator").AnyTimes()
	validator.EXPECT().IsEnabled().Return(true).AnyTimes()

	ext := NewValidatorExtension("test-validator", validator)

	// Test metadata
	assert.Equal(t, "test-validator", ext.GetName(), "Expected name 'test-validator'")
	assert.Equal(t, interfaces.ExtensionTypeValidator, ext.GetType(), "Expected type to be validator")

	// Create mock block for testing
	mockBlock := mocks.NewMockBlock(ctrl)

	// Test validation
	input := interfaces.ExtensionInput{
		Type: interfaces.ExtensionTypeValidator,
		Data: mockBlock,
	}

	err := ext.Validate(input)
	require.NoError(t, err, "Validation failed")

	// Test with wrong input type
	wrongInput := interfaces.ExtensionInput{
		Type: interfaces.ExtensionTypeHasher,
		Data: mockBlock,
	}

	err = ext.Validate(wrongInput)
	assert.Error(t, err, "Expected validation error for wrong input type")

	// Test execution
	ctx := context.Background()

	// Mock the Validate call that will happen during Execute
	validator.EXPECT().Validate(gomock.Any(), gomock.Any()).Return(interfaces.ValidationResult{
		Valid:         true,
		ValidatorName: "TestValidator",
		Score:         100.0,
	})

	output, err := ext.Execute(ctx, input)
	require.NoError(t, err, "Execution failed")

	assert.True(t, output.Success, "Expected successful execution")

	result, ok := output.Result.(interfaces.ValidationResult)
	require.True(t, ok, "Expected ValidationResult in output")

	assert.True(t, result.Valid, "Expected valid result from mock validator")
}

// TestHasherExtension tests the built-in hasher extension
func TestHasherExtension(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Create mock hasher
	hasher := mocks.NewMockHasher(ctrl)
	hasher.EXPECT().GetAlgorithm().Return("SHA256").AnyTimes()
	hasher.EXPECT().GetHashSize().Return(32).AnyTimes()

	ext := NewHasherExtension("test-hasher", hasher)

	// Test metadata
	assert.Equal(t, interfaces.ExtensionTypeHasher, ext.GetType(), "Expected type to be hasher")

	// Test execution
	ctx := context.Background()
	input := interfaces.ExtensionInput{
		Type: interfaces.ExtensionTypeHasher,
		Data: []byte("test data"),
	}

	// Mock the Hash call that will happen during Execute
	expectedHash := make([]byte, 32)
	for i := range expectedHash {
		expectedHash[i] = byte(i)
	}
	hasher.EXPECT().Hash([]byte("test data")).Return(expectedHash, nil)

	output, err := ext.Execute(ctx, input)
	require.NoError(t, err, "Execution failed")

	assert.True(t, output.Success, "Expected successful execution")

	hash, ok := output.Result.([]byte)
	require.True(t, ok, "Expected []byte in output")

	assert.Len(t, hash, 32, "Expected 32-byte hash")

	// Check metadata
	assert.Equal(t, "SHA256", output.Metadata["algorithm"], "Expected SHA256 in metadata")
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

	ext := NewMiddlewareExtension("test-middleware", middleware)

	// Test execution
	ctx := context.Background()
	input := interfaces.ExtensionInput{
		Type: interfaces.ExtensionTypeMiddleware,
		Data: "original",
	}

	output, err := ext.Execute(ctx, input)
	require.NoError(t, err, "Execution failed")

	assert.True(t, output.Success, "Expected successful execution")

	result, ok := output.Result.(string)
	require.True(t, ok, "Expected string in output")

	assert.Equal(t, "transformed: original", result, "Expected transformed result")
}

// TestExtensionChain tests chaining multiple extensions
func TestExtensionChain(t *testing.T) {
	// Create chain of middleware extensions
	ext1 := NewMiddlewareExtension("add-prefix", func(ctx context.Context, data any) (any, error) {
		str := data.(string)
		return fmt.Sprintf("prefix-%s", str), nil
	})

	ext2 := NewMiddlewareExtension("add-suffix", func(ctx context.Context, data any) (any, error) {
		str := data.(string)
		return fmt.Sprintf("%s-suffix", str), nil
	})

	ext3 := NewMiddlewareExtension("uppercase", func(ctx context.Context, data any) (any, error) {
		str := data.(string)
		return fmt.Sprintf("FINAL: %s", str), nil
	})

	chain := NewExtensionChain(ext1, ext2, ext3)

	// Execute chain
	ctx := context.Background()
	input := interfaces.ExtensionInput{
		Type: interfaces.ExtensionTypeMiddleware,
		Data: "data",
	}

	outputs, err := chain.Execute(ctx, input)
	require.NoError(t, err, "Chain execution failed")

	assert.Len(t, outputs, 3, "Expected 3 outputs")

	// Check final result
	finalOutput := outputs[len(outputs)-1]
	assert.True(t, finalOutput.Success, "Expected successful final execution")

	expected := "FINAL: prefix-data-suffix"
	assert.Equal(t, expected, finalOutput.Result, "Expected final result mismatch")
}

// TestExtensionFactory tests extension factory registration and creation
func TestExtensionFactory(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	registry := NewExtensionRegistry()

	// Register a factory
	factory := func(config map[string]any) (interfaces.Extension, error) {
		name, ok := config["name"].(string)
		if !ok {
			return nil, fmt.Errorf("name not found in config")
		}
		// Create mock extension
		ext := mocks.NewMockExtension(ctrl)
		ext.EXPECT().GetName().Return(name).AnyTimes()
		ext.EXPECT().GetType().Return(interfaces.ExtensionTypeValidator).AnyTimes()
		ext.EXPECT().GetMetadata().Return(interfaces.ExtensionMetadata{
			Name:        name,
			Version:     "1.0.0",
			Description: "Factory-created mock extension",
		}).AnyTimes()
		return ext, nil
	}

	registry.RegisterFactory(interfaces.ExtensionTypeValidator, factory)

	// Create extension using factory
	config := map[string]any{
		"name": "factory-created",
	}

	ext, err := registry.CreateExtension(interfaces.ExtensionTypeValidator, config)
	require.NoError(t, err, "Failed to create extension")

	assert.Equal(t, "factory-created", ext.GetName(), "Expected name 'factory-created'")

	// Test creating with missing factory
	_, err = registry.CreateExtension(interfaces.ExtensionTypeWorker, config)
	assert.Error(t, err, "Expected error for missing factory")
}
