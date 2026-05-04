# scripts/coverage-gate.mk
# Shared coverage gate — included by each service Makefile.
# Requires the including Makefile to define COVERAGE_MIN (default 80).

COVERAGE_MIN ?= 100
COVERAGE_OUT ?= coverage.out
COVERAGE_HTML ?= coverage.html
EXCLUDE_PKG ?= cmd/api
# Override COVER_PKG to exclude packages only tested via integration tests
# (default: ./... includes all packages)
COVER_PKG ?= ./...

.PHONY: test-unit
test-unit:
	@echo "Running unit tests with coverage for $$(basename $$(pwd))..."
	COVERPKG=$$(go list ./... | grep -v '$(EXCLUDE_PKG)' | tr '\n' ',' | sed 's/,$$//'); \
	go test -v -count=1 -coverprofile=$(COVERAGE_OUT) -coverpkg="$$COVERPKG" ./...
	@echo ""
	@echo "Coverage breakdown:"
	@go tool cover -func=$(COVERAGE_OUT) | grep -v '$(EXCLUDE_PKG)' | tail -n 1 || true
	@TOTAL=$$(go tool cover -func=$(COVERAGE_OUT) | grep -v '$(EXCLUDE_PKG)' | tail -n 1 | awk '{print $$NF}' | sed 's/%//'); \
	if [ -z "$$TOTAL" ]; then \
		echo "ERROR: No coverage data found"; \
		exit 1; \
	fi; \
	if awk "BEGIN {exit !($$TOTAL < $(COVERAGE_MIN))}"; then \
		echo ""; \
		echo "FAIL: Coverage $$TOTAL% is below minimum $(COVERAGE_MIN)%"; \
		echo "Files below threshold:"; \
		go tool cover -func=$(COVERAGE_OUT) | grep -v '$(EXCLUDE_PKG)' | grep -v 'total:' | awk -v min=$(COVERAGE_MIN) '{ gsub(/%/, "", $$NF); if ($$NF+0 < min) print $$0 }'; \
		exit 1; \
	else \
		echo "PASS: Coverage $$TOTAL% meets minimum $(COVERAGE_MIN)%"; \
	fi

.PHONY: test-coverage
test-coverage:
	@echo "Generating coverage HTML report..."
	go test -v -count=1 -coverprofile=$(COVERAGE_OUT) -coverpkg=$(COVER_PKG) ./...
	go tool cover -html=$(COVERAGE_OUT) -o $(COVERAGE_HTML)
	@echo "Coverage report: $(COVERAGE_HTML)"

.PHONY: test-integration
test-integration:
	@echo "Running integration tests..."
	go test -v -tags=integration ./...
