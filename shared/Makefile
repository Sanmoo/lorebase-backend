.PHONY: test deps

# Testing
COVERAGE_MIN = 100
include ../scripts/coverage-gate.mk

# Mutation testing (requires go-mutesting installed)
.PHONY: test-mutation
test-mutation:
	@echo "Running mutation tests for shared..."
	go-mutesting --config=.go-mutesting.yml ./pkg/errors/

# Dependencies
deps:
	@echo "Installing shared dependencies..."
	go mod download
	go mod verify
