.PHONY: build clean deps test-unit

build:
	@echo "Building social-context..."
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/bootstrap ./cmd/api
	chmod +x bin/bootstrap
	cd bin && zip bootstrap.zip bootstrap

clean:
	rm -rf bin/
	mkdir -p bin

deps:
	go mod download
	go mod verify

COVERAGE_MIN = 100
include ../scripts/coverage-gate.mk

# Mutation testing (requires go-mutesting installed)
MUTATION_THRESHOLD := 0.90
.PHONY: test-mutation
test-mutation:
	@echo "Running mutation tests for social-context..."
	@go-mutesting --config=.go-mutesting.yml ./internal/domain/... ./internal/application/... 2>&1 | tee /tmp/go-mutesting-social-context.out; \
	SCORE=$$(grep -oP 'The mutation score is \K[0-9.]+' /tmp/go-mutesting-social-context.out); \
	if [ -z "$$SCORE" ]; then \
		echo "FAIL: Could not extract mutation score"; exit 1; \
	elif awk "BEGIN {exit !($$SCORE < $(MUTATION_THRESHOLD))}"; then \
		echo "FAIL: Mutation score $$SCORE is below threshold $(MUTATION_THRESHOLD)"; exit 1; \
	else \
		echo "PASS: Mutation score $$SCORE meets threshold $(MUTATION_THRESHOLD)"; \
	fi
