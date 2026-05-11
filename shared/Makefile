.PHONY: test deps

# Testing
COVERAGE_MIN = 100
include ../scripts/coverage-gate.mk

# Mutation testing (requires go-mutesting installed)
MUTATION_THRESHOLD := 0.70
.PHONY: test-mutation
test-mutation:
	@echo "Running mutation tests for shared..."
	@go-mutesting --config=.go-mutesting.yml ./pkg/errors/ 2>&1 | tee /tmp/go-mutesting-shared.out; \
	SCORE=$$(grep -oP 'The mutation score is \K[0-9.]+' /tmp/go-mutesting-shared.out); \
	if [ -z "$$SCORE" ]; then \
		echo "FAIL: Could not extract mutation score"; exit 1; \
	elif awk "BEGIN {exit !($$SCORE < $(MUTATION_THRESHOLD))}"; then \
		echo "FAIL: Mutation score $$SCORE is below threshold $(MUTATION_THRESHOLD)"; exit 1; \
	else \
		echo "PASS: Mutation score $$SCORE meets threshold $(MUTATION_THRESHOLD)"; \
	fi

# Dependencies
deps:
	@echo "Installing shared dependencies..."
	go mod download
	go mod verify
