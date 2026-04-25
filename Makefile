.PHONY: build test clean deps
.PHONY: build/series-catalog build/user-tracking build/recommendation build/experience-bff
.PHONY: test/series-catalog test/user-tracking test/recommendation test/experience-bff test/shared

# Services with Lambda binaries
SERVICES := series-catalog user-tracking recommendation experience-bff

# All Go modules including shared library
ALL_MODULES := $(SERVICES) shared

# Default target
all: build

# Build all services
build:
	@for svc in $(SERVICES); do \
		echo "=== Building $$svc ==="; \
		$(MAKE) -C $$svc build || exit 1; \
	done
	@echo "=== All services built successfully ==="

# Build specific service
build/%:
	@if echo "$(SERVICES)" | grep -qw "$*"; then \
		$(MAKE) -C $* build; \
	else \
		echo "Unknown service: $*"; \
		echo "Available: $(SERVICES)"; \
		exit 1; \
	fi

# Test all modules
test:
	@for mod in $(ALL_MODULES); do \
		echo "=== Testing $$mod ==="; \
		$(MAKE) -C $$mod test || exit 1; \
	done
	@echo "=== All tests passed ==="

# Test specific module
test/%:
	@if echo "$(ALL_MODULES)" | grep -qw "$*"; then \
		$(MAKE) -C $* test; \
	else \
		echo "Unknown module: $*"; \
		echo "Available: $(ALL_MODULES)"; \
		exit 1; \
	fi

# Clean all services
clean:
	@for svc in $(SERVICES); do \
		echo "=== Cleaning $$svc ==="; \
		$(MAKE) -C $$svc clean; \
	done
	@echo "=== All services cleaned ==="

# Download dependencies for all modules
deps:
	@for mod in $(ALL_MODULES); do \
		echo "=== Installing deps for $$mod ==="; \
		$(MAKE) -C $$mod deps; \
	done
	@echo "=== All dependencies installed ==="

# Help
help:
	@echo "Available targets:"
	@echo ""
	@echo "  Build:"
	@echo "    make build              Build all Lambda services"
	@echo "    make build/<service>    Build specific service"
	@echo "                            Services: $(SERVICES)"
	@echo ""
	@echo "  Test:"
	@echo "    make test               Run tests in all modules"
	@echo "    make test/<module>      Test specific module"
	@echo "                            Modules: $(ALL_MODULES)"
	@echo ""
	@echo "  Maintenance:"
	@echo "    make clean              Clean build artifacts from all services"
	@echo "    make deps               Download Go dependencies for all modules"
	@echo "    make help               Show this help message"
