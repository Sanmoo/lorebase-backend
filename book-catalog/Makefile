.PHONY: build start-local clean deps validate-template invoke-local

build:
	@echo "Building book-catalog..."
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/bootstrap ./cmd/api
	chmod +x bin/bootstrap
	@echo "Creating bootstrap.zip for Lambda deployment..."
	cd bin && zip bootstrap.zip bootstrap

clean:
	@echo "Cleaning build artifacts..."
	rm -rf bin/
	mkdir -p bin

deps:
	@echo "Installing Go dependencies..."
	go mod download
	go mod verify

validate-template:
	@echo "Validating SAM template..."
	sam validate --lint

start-local: build
	@echo "Starting local API Gateway..."
	sam local start-api --env-vars env.json --port 3007 --host 0.0.0.0

COVERAGE_MIN = 100
include ../scripts/coverage-gate.mk

# cmd/api init() requires these env vars for its test file
test-unit: export TABLE_NAME = test-table
test-unit: export GOOGLE_BOOKS_API_KEY = test-key

test-integration: export TABLE_NAME = test-table
test-integration: export GOOGLE_BOOKS_API_KEY = test-key

MUTATION_THRESHOLD := 0.90
.PHONY: test-mutation
test-mutation:
	@echo "Running mutation tests for book-catalog..."
	@go-mutesting --config=.go-mutesting.yml ./internal/domain/... ./internal/application/... 2>&1 | tee /tmp/go-mutesting-book-catalog.out; \
	SCORE=$$(grep -oP 'The mutation score is \K[0-9.]+' /tmp/go-mutesting-book-catalog.out); \
	if [ -z "$$SCORE" ]; then \
		echo "FAIL: Could not extract mutation score"; exit 1; \
	elif awk "BEGIN {exit !($$SCORE < $(MUTATION_THRESHOLD))}"; then \
		echo "FAIL: Mutation score $$SCORE is below threshold $(MUTATION_THRESHOLD)"; exit 1; \
	else \
		echo "PASS: Mutation score $$SCORE meets threshold $(MUTATION_THRESHOLD)"; \
	fi
