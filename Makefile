.PHONY: build test clean deps deploy
.PHONY: build/series-catalog build/user-tracking build/recommendation build/experience-bff
.PHONY: test/series-catalog test/user-tracking test/recommendation test/experience-bff test/shared

# Services with Lambda binaries
SERVICES := series-catalog user-tracking recommendation experience-bff

# All Go modules including shared library
ALL_MODULES := $(SERVICES) shared

# Terraform deployment order (dependency order for remote state)
DEPLOY_ORDER := series-catalog user-tracking recommendation experience-bff

# Terraform workspace (override with TF_WORKSPACE env var)
TF_WORKSPACE ?= dev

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

# Deploy all services to AWS using Terraform
# Prerequisites: AWS credentials and required env vars
# Usage: make deploy TMDB_API_KEY=xxx COGNITO_USER_POOL_ID=yyy COGNITO_CLIENT_ID=zzz
deploy:
	@# Validate required environment variables
	@if [ -z "$(TMDB_API_KEY)" ]; then \
		echo "ERROR: TMDB_API_KEY is required"; \
		echo "  export TMDB_API_KEY=<your-tmdb-api-key>"; \
		exit 1; \
	fi
	@if [ -z "$(COGNITO_USER_POOL_ID)" ]; then \
		echo "ERROR: COGNITO_USER_POOL_ID is required"; \
		echo "  export COGNITO_USER_POOL_ID=<your-cognito-pool-id>"; \
		exit 1; \
	fi
	@if [ -z "$(COGNITO_CLIENT_ID)" ]; then \
		echo "ERROR: COGNITO_CLIENT_ID is required"; \
		echo "  export COGNITO_CLIENT_ID=<your-cognito-client-id>"; \
		exit 1; \
	fi
	@# Build all Lambda binaries and create deployment packages
	@echo "=== Building all services ==="
	@for svc in $(SERVICES); do \
		echo "Building $$svc..."; \
		$(MAKE) -C $$svc build || exit 1; \
	done
	@echo "=== Starting deployment (workspace: $(TF_WORKSPACE)) ==="
	@# series-catalog (no dependencies)
	@echo "=== Deploying series-catalog ==="
	cd series-catalog/terraform && \
		terraform init -input=false && \
		(terraform workspace select $(TF_WORKSPACE) 2>/dev/null || terraform workspace new $(TF_WORKSPACE)) && \
		terraform plan -out=tfplan -input=false -var="tmdb_api_key=$(TMDB_API_KEY)" && \
		terraform apply -input=false tfplan && \
		rm -f tfplan
	@# user-tracking (depends on series-catalog)
	@echo "=== Deploying user-tracking ==="
	cd user-tracking/terraform && \
		terraform init -input=false && \
		(terraform workspace select $(TF_WORKSPACE) 2>/dev/null || terraform workspace new $(TF_WORKSPACE)) && \
		terraform plan -out=tfplan -input=false \
			-var="frontend_cognito_user_pool_id=$(COGNITO_USER_POOL_ID)" \
			-var="frontend_cognito_client_id=$(COGNITO_CLIENT_ID)" && \
		terraform apply -input=false tfplan && \
		rm -f tfplan
	@# recommendation (depends on user-tracking)
	@echo "=== Deploying recommendation ==="
	cd recommendation/terraform && \
		terraform init -input=false && \
		(terraform workspace select $(TF_WORKSPACE) 2>/dev/null || terraform workspace new $(TF_WORKSPACE)) && \
		terraform plan -out=tfplan -input=false \
			-var="frontend_cognito_user_pool_id=$(COGNITO_USER_POOL_ID)" \
			-var="frontend_cognito_client_id=$(COGNITO_CLIENT_ID)" && \
		terraform apply -input=false tfplan && \
		rm -f tfplan
	@# experience-bff (depends on all three)
	@echo "=== Deploying experience-bff ==="
	cd experience-bff/terraform && \
		terraform init -input=false && \
		(terraform workspace select $(TF_WORKSPACE) 2>/dev/null || terraform workspace new $(TF_WORKSPACE)) && \
		terraform plan -out=tfplan -input=false \
			-var="frontend_cognito_user_pool_id=$(COGNITO_USER_POOL_ID)" \
			-var="frontend_cognito_client_id=$(COGNITO_CLIENT_ID)" && \
		terraform apply -input=false tfplan && \
		rm -f tfplan
	@echo "=== All services deployed successfully ==="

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
	@echo "  Deploy:"
	@echo "    make deploy             Build and deploy all services via Terraform"
	@echo "                            Required env: TMDB_API_KEY, COGNITO_USER_POOL_ID, COGNITO_CLIENT_ID"
	@echo "                            Optional env: TF_WORKSPACE (default: dev)"
	@echo ""
	@echo "  Maintenance:"
	@echo "    make clean              Clean build artifacts from all services"
	@echo "    make deps               Download Go dependencies for all modules"
	@echo "    make help               Show this help message"
