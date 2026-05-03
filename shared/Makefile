.PHONY: test deps

# Testing
COVERAGE_MIN = 100
include ../scripts/coverage-gate.mk

# Dependencies
deps:
	@echo "Installing shared dependencies..."
	go mod download
	go mod verify
