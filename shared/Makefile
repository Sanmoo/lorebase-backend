.PHONY: test deps

# Testing
test:
	@echo "Running shared tests..."
	go test -v ./...

# Dependencies
deps:
	@echo "Installing shared dependencies..."
	go mod download
	go mod verify
