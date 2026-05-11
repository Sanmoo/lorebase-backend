.PHONY: build start-local start-local-bg clean deps validate-template invoke-local

# Build targets
build:
	@echo "Building recommendation..."
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/bootstrap ./cmd/api
	chmod +x bin/bootstrap
	@echo "Creating bootstrap.zip for Lambda deployment..."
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
	@echo "Starting local API Gateway on port 3002..."
	sam local start-api --env-vars env.json --port 3002 --host 0.0.0.0

start-local-bg: build
	@echo "Starting local API Gateway in background on port 3002..."
	@sam local start-api --env-vars env.json --port 3002 --host 0.0.0.0 &

start-local-debug: build
	@echo "Starting local API Gateway in debug mode..."
	sam local start-api --env-vars env.json --port 3002 --debug-port 9231 --debugger-path ./.debug --host 0.0.0.0

invoke-local: build
	@echo "Invoking function locally..."
	sam local invoke RecommendationApi --event events/api-event.json --env-vars env.json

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

# Mutation testing (requires go-mutesting installed)
MUTATION_THRESHOLD := 0.70
.PHONY: test-mutation
test-mutation:
	@echo "Running mutation tests for recommendation..."
	@go-mutesting --config=.go-mutesting.yml ./internal/application/... 2>&1 | tee /tmp/go-mutesting-recommendation.out; \
	SCORE=$$(grep -oP 'The mutation score is \K[0-9.]+' /tmp/go-mutesting-recommendation.out); \
	if [ -z "$$SCORE" ]; then \
		echo "FAIL: Could not extract mutation score"; exit 1; \
	elif awk "BEGIN {exit !($$SCORE < $(MUTATION_THRESHOLD))}"; then \
		echo "FAIL: Mutation score $$SCORE is below threshold $(MUTATION_THRESHOLD)"; exit 1; \
	else \
		echo "PASS: Mutation score $$SCORE meets threshold $(MUTATION_THRESHOLD)"; \
	fi

# Default target
all: build
