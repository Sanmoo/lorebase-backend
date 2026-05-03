SERVICES := series-catalog user-tracking recommendation experience-bff
ALL_MODULES := $(SERVICES) shared

.PHONY: test test-unit test-integration test-all test-coverage build clean deps deploy help
.PHONY: $(addprefix test/,$(ALL_MODULES))
.PHONY: $(addprefix build/,$(SERVICES))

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

# Build specific service
build/%:
	$(MAKE) -C $* build

# Clean build artifacts from all services
clean:
	@for svc in $(SERVICES); do \
		$(MAKE) -C $$svc clean; \
	done

# Install dependencies for all modules
deps:
	@for mod in $(ALL_MODULES); do \
		echo "=== Installing deps for $$mod ==="; \
		$(MAKE) -C $$mod deps; \
	done
	@echo "=== All dependencies installed ==="

# Deploy all services to AWS using Terraform
TF_WORKSPACE ?= dev
DEPLOY_ORDER := series-catalog user-tracking recommendation experience-bff

deploy:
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
	@echo "=== Building all services ==="
	@for svc in $(SERVICES); do \
		echo "Building $$svc..."; \
		$(MAKE) -C $$svc build || exit 1; \
	done
	@echo "=== Starting deployment (workspace: $(TF_WORKSPACE)) ==="
	@echo "=== Deploying series-catalog ==="
	cd series-catalog/terraform && \
		terraform init -input=false && \
		(terraform workspace select $(TF_WORKSPACE) 2>/dev/null || terraform workspace new $(TF_WORKSPACE)) && \
		terraform plan -out=tfplan -input=false -var="tmdb_api_key=$(TMDB_API_KEY)" && \
		terraform apply -input=false tfplan && \
		rm -f tfplan
	@echo "=== Deploying user-tracking ==="
	cd user-tracking/terraform && \
		terraform init -input=false && \
		(terraform workspace select $(TF_WORKSPACE) 2>/dev/null || terraform workspace new $(TF_WORKSPACE)) && \
		terraform plan -out=tfplan -input=false \
			-var="frontend_cognito_user_pool_id=$(COGNITO_USER_POOL_ID)" \
			-var="frontend_cognito_client_id=$(COGNITO_CLIENT_ID)" && \
		terraform apply -input=false tfplan && \
		rm -f tfplan
	@echo "=== Deploying recommendation ==="
	cd recommendation/terraform && \
		terraform init -input=false && \
		(terraform workspace select $(TF_WORKSPACE) 2>/dev/null || terraform workspace new $(TF_WORKSPACE)) && \
		terraform plan -out=tfplan -input=false \
			-var="frontend_cognito_user_pool_id=$(COGNITO_USER_POOL_ID)" \
			-var="frontend_cognito_client_id=$(COGNITO_CLIENT_ID)" && \
		terraform apply -input=false tfplan && \
		rm -f tfplan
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
	@echo "    make test               Run unit tests in all modules (80% coverage gate)"
	@echo "    make test-all           Run unit + integration tests"
	@echo "    make test-unit          Run unit tests only"
	@echo "    make test-integration   Run integration tests (requires DynamoDB Local)"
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
