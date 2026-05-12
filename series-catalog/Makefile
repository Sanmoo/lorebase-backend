.PHONY: build start-local clean deps validate-template invoke-local

# Build target (used for both deployment and local testing)
build:
	@echo "Building series-catalog..."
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
	@echo "Starting local API Gateway..."
	sam local start-api --env-vars env.json --port 3000 --host 0.0.0.0

start-local-debug: build
	@echo "Starting local API Gateway in debug mode..."
	sam local start-api --env-vars env.json --port 3000 --debug-port 9229 --debugger-path ./.debug --host 0.0.0.0

invoke-local: build
	@echo "Invoking function locally..."
	sam local invoke SeriesCatalogApi --event events/api-event.json --env-vars env.json

test-local: start-local-bg
	@echo "Running local tests..."
	@sleep 2
	@echo "Testing health endpoint..."
	curl -s http://localhost:3000/health || echo "Health check failed"
	@echo "Testing search endpoint..."
	curl -s "http://localhost:3000/search?q=breaking+bad" || echo "Search test failed"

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

# cmd/api init() requires these env vars for its test file
test-unit: export TABLE_NAME = test-table
test-unit: export TMDB_API_KEY = test-key
test-integration: export TABLE_NAME = test-table
test-integration: export TMDB_API_KEY = test-key

# Local DynamoDB for integration testing
dynamo-up:
	@echo "Note: Prefer 'make dynamo-start' from project root (shared infrastructure)"
	@echo "Starting local DynamoDB container with persistent storage..."
	@mkdir -p .dynamodb-data
	docker run -d \
		--name dynamodb-local \
		--rm \
		-p 8000:8000 \
		-v "$(PWD)/.dynamodb-data:/home/dynamodblocal/data" \
		amazon/dynamodb-local:latest \
		-jar DynamoDBLocal.jar -sharedDb -dbPath /home/dynamodblocal/data \
		|| true

dynamo-down:
	@echo "Stopping local DynamoDB container..."
	docker stop dynamodb-local || true
	docker rm dynamodb-local || true

dynamo-clean-data:
	@echo "Removing local DynamoDB data directory..."
	rm -rf .dynamodb-data
	@echo "Data removed. Run 'make dynamo-up dynamo-create-table' to start fresh."

dynamo-create-table:
	@echo "Creating local DynamoDB table with GSIs..."
	aws dynamodb create-table \
		--table-name series-catalog-local \
		--attribute-definitions \
			AttributeName=PK,AttributeType=S \
			AttributeName=SK,AttributeType=S \
			AttributeName=GSI1PK,AttributeType=S \
			AttributeName=GSI1SK,AttributeType=S \
			AttributeName=GSI2PK,AttributeType=S \
			AttributeName=GSI2SK,AttributeType=S \
		--key-schema \
			AttributeName=PK,KeyType=HASH \
			AttributeName=SK,KeyType=RANGE \
		--billing-mode PAY_PER_REQUEST \
		--global-secondary-indexes \
			"IndexName=genre-index,KeySchema=[{AttributeName=GSI1PK,KeyType=HASH},{AttributeName=GSI1SK,KeyType=RANGE}],Projection={ProjectionType=ALL}" \
			"IndexName=title-index,KeySchema=[{AttributeName=GSI2PK,KeyType=HASH},{AttributeName=GSI2SK,KeyType=RANGE}],Projection={ProjectionType=ALL}" \
		--endpoint-url http://localhost:8000 \
		--region us-east-1 || echo "Table may already exist"

dynamo-delete-table:
	@echo "Deleting local DynamoDB table..."
	aws dynamodb delete-table \
		--table-name series-catalog-local \
		--endpoint-url http://localhost:8000 \
		--region us-east-1 || echo "Table may not exist"

dynamo-list:
	@echo "Listing items in local DynamoDB table..."
	aws dynamodb scan \
		--table-name series-catalog-local \
		--endpoint-url http://localhost:8000 \
		--region us-east-1 \
		--output table

dynamo-count:
	@echo "Counting items in local DynamoDB table..."
	aws dynamodb scan \
		--table-name series-catalog-local \
		--endpoint-url http://localhost:8000 \
		--region us-east-1 \
		--select COUNT

dynamo-describe:
	@echo "Describing local DynamoDB table..."
	aws dynamodb describe-table \
		--table-name series-catalog-local \
		--endpoint-url http://localhost:8000 \
		--region us-east-1

# Mutation testing (requires go-mutesting installed)
MUTATION_THRESHOLD := 0.90
.PHONY: test-mutation
test-mutation:
	@echo "Running mutation tests for series-catalog..."
	@go-mutesting --config=.go-mutesting.yml ./internal/domain/... ./internal/application/... 2>&1 | tee /tmp/go-mutesting-series-catalog.out; \
	SCORE=$$(grep -oP 'The mutation score is \K[0-9.]+' /tmp/go-mutesting-series-catalog.out); \
	if [ -z "$$SCORE" ]; then \
		echo "FAIL: Could not extract mutation score"; exit 1; \
	elif awk "BEGIN {exit !($$SCORE < $(MUTATION_THRESHOLD))}"; then \
		echo "FAIL: Mutation score $$SCORE is below threshold $(MUTATION_THRESHOLD)"; exit 1; \
	else \
		echo "PASS: Mutation score $$SCORE meets threshold $(MUTATION_THRESHOLD)"; \
	fi

# Default target
all: build
