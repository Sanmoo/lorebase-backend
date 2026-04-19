.PHONY: build build-local start-local test-local clean deps validate-template invoke-local

# Build targets
build:
	@echo "Building user-tracking for deployment..."
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/bootstrap ./cmd/api
	chmod +x bin/bootstrap

build-local:
	@echo "Building user-tracking for local testing (CGO disabled for Lambda compatibility)..."
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/bootstrap ./cmd/api
	chmod +x bin/bootstrap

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

start-local: build-local
	@echo "Starting local API Gateway on port 3001..."
	sam local start-api --env-vars env.json --port 3001

start-local-debug: build-local
	@echo "Starting local API Gateway in debug mode..."
	sam local start-api --env-vars env.json --port 3001 --debug-port 9230 --debugger-path ./.debug

invoke-local: build-local
	@echo "Invoking function locally..."
	sam local invoke UserTrackingApi --event events/api-event.json --env-vars env.json

test-local: start-local-bg
	@echo "Running local tests..."
	@sleep 2
	@echo "Testing tracking list..."
	curl -s -H "x-user-id: test-user" http://localhost:3001/tracking || echo "List test failed"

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
test:
	@echo "Running unit tests..."
	go test -v ./...

test-coverage:
	@echo "Running tests with coverage..."
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

# Local DynamoDB for integration testing
dynamo-up:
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
		--attribute-definitions AttributeName=pk,AttributeType=S \
		--key-schema AttributeName=pk,KeyType=HASH \
		--billing-mode PAY_PER_REQUEST \
		--endpoint-url http://localhost:8000 \
		--region us-east-1 || echo "Table may already exist"

# Default target
all: build
