.PHONY: build start-local start-local-bg clean deps validate-template invoke-local start-all

# Build targets
build:
	@echo "Building experience-bff..."
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/bootstrap ./cmd/api
	chmod +x bin/bootstrap
	cd bin && zip bootstrap.zip bootstrap

clean:
	@echo "Cleaning build artifacts..."
	rm -rf bin/
	mkdir -p bin

# SAM CLI targets
deps:
	@echo "Installing Go dependencies..."
	go mod download
	go mod verify

validate-template:
	@echo "Validating SAM template..."
	sam validate --lint

start-local: build
	@echo "Starting local API Gateway on port 3003..."
	sam local start-api --env-vars env.json --port 3003 --host 0.0.0.0

start-local-bg: build
	@echo "Starting local API Gateway in background on port 3003..."
	@sam local start-api --env-vars env.json --port 3003 --host 0.0.0.0 &

start-local-debug: build
	@echo "Starting local API Gateway in debug mode..."
	sam local start-api --env-vars env.json --port 3003 --debug-port 9232 --debugger-path ./.debug --host 0.0.0.0

invoke-local: build
	@echo "Invoking function locally..."
	sam local invoke ExperienceBffApi --event events/api-event.json --env-vars env.json

stop-local:
	@echo "Stopping local API Gateway..."
	@pkill -f "sam local start-api" || true

# Development targets
dev-deps:
	@echo "Installing development dependencies..."
	go install github.com/air-verse/air@latest

watch: dev-deps
	@echo "Starting hot reload with Air..."
	air

# Testing
COVERAGE_MIN = 100
include ../scripts/coverage-gate.mk

# Multi-service orchestration
start-all-bg:
	@echo "Starting all backend services in background..."
	@echo "1. Starting series-catalog on port 3000..."
	@cd ../series-catalog && make start-local &
	@sleep 3
	@echo "2. Starting user-tracking on port 3001..."
	@cd ../user-tracking && make start-local &
	@sleep 3
	@echo "3. Starting recommendation on port 3002..."
	@cd ../recommendation && make start-local &
	@sleep 3
	@echo "4. Starting experience-bff on port 3003..."
	@make start-local &
	@echo "All services started. Check ports 3000-3003"

stop-all:
	@echo "Stopping all services..."
	@pkill -f "sam local start-api" || true

# Mutation testing (requires go-mutesting installed)
MUTATION_THRESHOLD := 0.70
.PHONY: test-mutation
test-mutation:
	@echo "Running mutation tests for experience-bff..."
	@go-mutesting --config=.go-mutesting.yml ./internal/aggregator/... 2>&1 | tee /tmp/go-mutesting-experience-bff.out; \
	SCORE=$$(grep -oP 'The mutation score is \K[0-9.]+' /tmp/go-mutesting-experience-bff.out); \
	if [ -z "$$SCORE" ]; then \
		echo "FAIL: Could not extract mutation score"; exit 1; \
	elif awk "BEGIN {exit !($$SCORE < $(MUTATION_THRESHOLD))}"; then \
		echo "FAIL: Mutation score $$SCORE is below threshold $(MUTATION_THRESHOLD)"; exit 1; \
	else \
		echo "PASS: Mutation score $$SCORE meets threshold $(MUTATION_THRESHOLD)"; \
	fi

# Default target
all: build
