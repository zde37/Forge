# Makefile for Forge consensus framework

.PHONY: all test mocks clean test-race test-coverage refresh lint fmt vet

# Default target
all: test

# Generate all mocks
mocks:
	@echo "Generating mocks for interfaces..."
	mockgen -source=interfaces/block.go -package=mocks -destination=mocks/block.go
	mockgen -source=interfaces/common.go -package=mocks -destination=mocks/common.go
	mockgen -source=interfaces/consensus.go -package=mocks -destination=mocks/consensus.go
	mockgen -source=interfaces/difficulty.go -package=mocks -destination=mocks/difficulty.go
	mockgen -source=interfaces/hashable.go -package=mocks -destination=mocks/hashable.go
	mockgen -source=interfaces/validator.go -package=mocks -destination=mocks/validator.go
	mockgen -source=interfaces/worker.go -package=mocks -destination=mocks/worker.go
	mockgen -source=interfaces/plugin.go -package=mocks -destination=mocks/plugin.go
	@echo "Mock generation complete!"

# Run tests
test:
	@echo "Running tests..."
	go test ./... -count=1 -v

# Run tests with race detection
test-race:
	@go test -count=1 -v -race ./...

# Run tests with coverage
test-coverage:
	go test ./... -coverprofile=coverage.out
	go tool cover -html=coverage.out

# Clean generated files
clean:
	rm -f mocks/*.go
	rm -f coverage.out

# Regenerate mocks and run tests
refresh: clean mocks test

lint:
	@echo "Running linter..."
	golangci-lint run

fmt:
	@echo "Formatting code..."
	@go fmt ./...

vet:
	@go vet ./...

