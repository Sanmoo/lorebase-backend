.PHONY: build start-local start-local-bg test-local clean deps validate-template invoke-local

# Build targets
build:
	@echo "Building recommendation..."
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/bootstrap ./cmd/api
	chmod +x bin/bootstrap
	@echo "Creating bootstrap.zip for Lambda deployment..."
	cd bin && zip bootstrap.zip bootstrap
	cp ../scripts/dev-auth/local-dev.pub bin/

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

test-local: start-local-bg
	@echo "Running local tests..."
	@sleep 2
	@echo "Testing next recommendation..."
	@TOKEN="$$(cd ../scripts/dev-auth && go run generate-token.go test-user)"; \
	curl -s -H "Authorization: Bearer $$TOKEN" "http://localhost:3002/recommendation/next" || echo "Recommendation test failed"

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

# Default target
all: build
