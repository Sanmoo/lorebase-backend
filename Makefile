.PHONY: test test-unit test-integration test-all test-coverage test/series-catalog test/user-tracking test/recommendation test/experience-bff test/shared build deps

# Run all unit tests (coverage gate applies)
test-unit:
	@echo "=== Running shared unit tests ==="
	cd shared && $(MAKE) test-unit
	@echo "=== Running series-catalog unit tests ==="
	cd series-catalog && $(MAKE) test-unit
	@echo "=== Running user-tracking unit tests ==="
	cd user-tracking && $(MAKE) test-unit
	@echo "=== Running recommendation unit tests ==="
	cd recommendation && $(MAKE) test-unit
	@echo "=== Running experience-bff unit tests ==="
	cd experience-bff && $(MAKE) test-unit

# Run integration tests (requires DynamoDB Local)
test-integration:
	@echo "=== Running series-catalog integration tests ==="
	cd series-catalog && $(MAKE) test-integration
	@echo "=== Running user-tracking integration tests ==="
	cd user-tracking && $(MAKE) test-integration

# Full test suite (unit only by default; use `make test-all` to include integration tests)
test: test-unit

# Full test suite including integration tests (requires DynamoDB Local)
test-all: test-unit test-integration

# Run tests for specific service (unit only)
test/shared:
	cd shared && $(MAKE) test-unit

test/series-catalog:
	cd series-catalog && $(MAKE) test-unit

test/user-tracking:
	cd user-tracking && $(MAKE) test-unit

test/recommendation:
	cd recommendation && $(MAKE) test-unit

test/experience-bff:
	cd experience-bff && $(MAKE) test-unit

# Build all services
build:
	cd series-catalog && $(MAKE) build
	cd user-tracking && $(MAKE) build
	cd recommendation && $(MAKE) build
	cd experience-bff && $(MAKE) build

# Install dependencies for all modules
deps:
	cd shared && $(MAKE) deps
	cd series-catalog && $(MAKE) deps
	cd user-tracking && $(MAKE) deps
	cd recommendation && $(MAKE) deps
	cd experience-bff && $(MAKE) deps
