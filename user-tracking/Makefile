# shellcheck shell=bash
# Make recipe lines contain GNU Make's escaped shell substitutions.
# shellcheck disable=SC1036,SC1088,SC2034,SC2157

.PHONY: build start-local start-local-bg clean deps validate-template invoke-local migrate-legacy-keys

# Build targets
build:
	@echo "Building user-tracking Lambda..."
	mkdir -p bin/summary-worker
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/bootstrap ./cmd/api
	chmod +x bin/bootstrap
	cd bin && zip -q bootstrap.zip bootstrap
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/summary-worker/bootstrap ./cmd/summary-worker
	chmod +x bin/summary-worker/bootstrap
	cd bin/summary-worker && zip -q ../summary-worker.zip bootstrap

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
	@echo "Starting local API Gateway on port 3001..."
	sam local start-api --env-vars env.json --port 3001 --host 0.0.0.0

start-local-bg: build
	@echo "Starting local API Gateway in background on port 3001..."
	@sam local start-api --env-vars env.json --port 3001 --host 0.0.0.0 &

start-local-debug: build
	@echo "Starting local API Gateway in debug mode..."
	sam local start-api --env-vars env.json --port 3001 --debug-port 9230 --debugger-path ./.debug --host 0.0.0.0

invoke-local: build
	@echo "Invoking function locally..."
	sam local invoke UserTrackingApi --event events/api-event.json --env-vars env.json

migrate-legacy-keys:
	go run ./cmd/migrate_legacy_tracking_keys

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
export COVERAGE_MIN=100
export EXCLUDE_PKG=cmd/api\|cmd/migrate_schema\|cmd/migrate_legacy_tracking_keys\|cmd/backfill_rating_index\|cmd/summary-worker
include ../scripts/coverage-gate.mk

# Local DynamoDB for integration testing
dynamo-up:
	@echo "Note: Prefer 'make dynamo-start' from project root (shared infrastructure)"
	@echo "Starting local DynamoDB container..."
	docker run -d --name dynamodb-local -p 8000:8000 amazon/dynamodb-local:latest || true

dynamo-down:
	@echo "Stopping local DynamoDB container..."
	docker stop dynamodb-local || true
	docker rm dynamodb-local || true

dynamo-create-table:
	@echo "Creating local DynamoDB table..."
	aws dynamodb create-table \
		--table-name user-tracking-local \
		--attribute-definitions \
			AttributeName=PK,AttributeType=S \
			AttributeName=SK,AttributeType=S \
			AttributeName=GSI2PK,AttributeType=S \
			AttributeName=GSI2SK,AttributeType=S \
			AttributeName=GSI3PK,AttributeType=S \
			AttributeName=GSI3SK,AttributeType=S \
			AttributeName=GSI4PK,AttributeType=S \
			AttributeName=GSI4SK,AttributeType=S \
		--key-schema \
			AttributeName=PK,KeyType=HASH \
			AttributeName=SK,KeyType=RANGE \
		--global-secondary-indexes \
			"IndexName=status-index,KeySchema=[{AttributeName=GSI2PK,KeyType=HASH},{AttributeName=GSI2SK,KeyType=RANGE}],Projection={ProjectionType=ALL}" \
			"IndexName=public-user-updated-index,KeySchema=[{AttributeName=GSI3PK,KeyType=HASH},{AttributeName=GSI3SK,KeyType=RANGE}],Projection={ProjectionType=ALL}" \
			"IndexName=rating-index,KeySchema=[{AttributeName=GSI4PK,KeyType=HASH},{AttributeName=GSI4SK,KeyType=RANGE}],Projection={ProjectionType=ALL}" \
		--billing-mode PAY_PER_REQUEST \
		--endpoint-url http://localhost:8000 \
		--region us-east-1 || echo "Table may already exist"

# Mutation testing (requires go-mutesting installed)
MUTATION_THRESHOLD := 0.70
.PHONY: test-mutation
test-mutation:
	@echo "Running mutation tests for user-tracking..."
	@go-mutesting --config=.go-mutesting.yml ./internal/domain/... ./internal/application/... 2>&1 | tee /tmp/go-mutesting-user-tracking.out; \
	SCORE=$$(awk '/The mutation score is/ {print $$5}' /tmp/go-mutesting-user-tracking.out); \
	if [ -z "$$SCORE" ]; then \
		echo "FAIL: Could not extract mutation score"; exit 1; \
	elif awk "BEGIN {exit !($$SCORE < $(MUTATION_THRESHOLD))}"; then \
		echo "FAIL: Mutation score $$SCORE is below threshold $(MUTATION_THRESHOLD)"; exit 1; \
	else \
		echo "PASS: Mutation score $$SCORE meets threshold $(MUTATION_THRESHOLD)"; \
	fi

# Default target
all: build
