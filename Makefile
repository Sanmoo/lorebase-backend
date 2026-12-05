SERVICES := game-catalog series-catalog user-tracking recommendation experience-bff movie-catalog social-context book-catalog
ALL_MODULES := $(SERVICES) shared
MUTATION_MODULES := shared game-catalog series-catalog user-tracking recommendation experience-bff movie-catalog social-context book-catalog
MUTATION_JOBS ?= 2

DYNAMODB_CONTAINER := dynamodb-local
DYNAMODB_PORT      := 8000
DYNAMODB_DATA_DIR  := .dynamodb-data
DYNAMODB_ENDPOINT  := http://localhost:8000
AWS_REGION         := us-east-1
TERRAFORM_DIRS     := $(addsuffix /terraform,$(SERVICES))
TF_PLUGIN_CACHE_DIR ?= $(CURDIR)/.terraform-plugin-cache
TF_TMPDIR          ?= $(CURDIR)/.tmp/terraform

.PHONY: test test-unit test-integration test-all test-coverage test-mutation verify build clean deps deploy deploy-parallel deploy-qa deploy-qa-parallel help stop test-e2e-qa
.PHONY: dynamo-start dynamo-create-tables dynamo-stop dynamo-clean start-all stop-all
.PHONY: $(addprefix test/,$(ALL_MODULES))
.PHONY: $(addprefix build/,$(SERVICES))
.PHONY: build-all _validate-deploy-env
.PHONY: $(addprefix deploy-,$(SERVICES))
.PHONY: deploy-movie-catalog deploy-game-catalog terraform-init-all terraform-clean-local

# Run all unit tests (coverage gate applies)
test-unit:
	@echo "=== Running shared unit tests ==="
	cd shared && $(MAKE) test-unit
	@echo "=== Running game-catalog unit tests ==="
	cd game-catalog && $(MAKE) test-unit
	@echo "=== Running series-catalog unit tests ==="
	cd series-catalog && $(MAKE) test-unit
	@echo "=== Running user-tracking unit tests ==="
	cd user-tracking && $(MAKE) test-unit
	@echo "=== Running recommendation unit tests ==="
	cd recommendation && $(MAKE) test-unit
	@echo "=== Running experience-bff unit tests ==="
	cd experience-bff && $(MAKE) test-unit
	@echo "=== Running movie-catalog unit tests ==="
	cd movie-catalog && $(MAKE) test-unit
	@echo "=== Running social-context unit tests ==="
	cd social-context && $(MAKE) test-unit
	@echo "=== Running book-catalog unit tests ==="
	cd book-catalog && $(MAKE) test-unit

# Run integration tests (requires DynamoDB Local)
test-integration:
	@echo "=== Running series-catalog integration tests ==="
	cd series-catalog && $(MAKE) test-integration
	@echo "=== Running user-tracking integration tests ==="
	cd user-tracking && $(MAKE) test-integration

# Run e2e tests against QA environment
test-e2e-qa:
	cd e2e && $(MAKE) test-e2e-qa

# Full test suite (unit only by default; use `make test-all` to include integration tests)
test: test-unit

# Full test suite including integration tests (requires DynamoDB Local)
test-all: test-unit test-integration

.PHONY: test-mutation
test-mutation:
	@$(MAKE) -j$(MUTATION_JOBS) --output-sync=target \
		$(addprefix _mut/,$(MUTATION_MODULES))

_mut/%:
	@echo "=== Running $* mutation tests ==="
	@$(MAKE) -C $* test-mutation

# Full verification: unit + integration + mutation
.PHONY: verify
verify: test-unit test-integration test-mutation
	@echo "=== All verifications passed ==="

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

test/movie-catalog:
	cd movie-catalog && $(MAKE) test-unit

test/social-context:
	cd social-context && $(MAKE) test-unit

test/game-catalog:
	cd game-catalog && $(MAKE) test-unit

test/book-catalog:
	cd book-catalog && $(MAKE) test-unit

# Build specific service
build/game-catalog:
	$(MAKE) -C game-catalog build

build/series-catalog:
	$(MAKE) -C series-catalog build

build/user-tracking:
	$(MAKE) -C user-tracking build

build/recommendation:
	$(MAKE) -C recommendation build

build/experience-bff:
	$(MAKE) -C experience-bff build

build/movie-catalog:
	$(MAKE) -C movie-catalog build

build/social-context:
	$(MAKE) -C social-context build

build/book-catalog:
	$(MAKE) -C book-catalog build

# Build all services
build:
	cd game-catalog && $(MAKE) build
	cd series-catalog && $(MAKE) build
	cd user-tracking && $(MAKE) build
	cd recommendation && $(MAKE) build
	cd experience-bff && $(MAKE) build
	cd movie-catalog && $(MAKE) build
	cd social-context && $(MAKE) build
	cd book-catalog && $(MAKE) build

# Build all services in parallel (via make -j)
build-all: $(addprefix build/,$(SERVICES))
	@echo "=== All services built ==="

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
	@echo "=== Installing goreman ==="
	@which goreman >/dev/null 2>&1 || go install github.com/mattn/goreman@latest
	@echo "=== Installing go-mutesting ==="
	@which go-mutesting >/dev/null 2>&1 || go install github.com/avito-tech/go-mutesting/cmd/go-mutesting@latest
	@echo "=== All dependencies installed ==="

# ── Local Dev: DynamoDB ───────────────────────────────────
dynamo-start:
	@echo "=== Starting DynamoDB Local ==="
	@docker rm -f $(DYNAMODB_CONTAINER) 2>/dev/null || true
	@mkdir -p $(DYNAMODB_DATA_DIR)
	@docker run --rm -d \
		--name $(DYNAMODB_CONTAINER) \
		-p $(DYNAMODB_PORT):8000 \
		-v $$(pwd)/$(DYNAMODB_DATA_DIR):/home/dynamodblocal/data \
		amazon/dynamodb-local:latest \
		-jar DynamoDBLocal.jar -sharedDb -dbPath /home/dynamodblocal/data
	@bash scripts/wait-for-dynamodb.sh $(DYNAMODB_ENDPOINT)
	@echo "=== DynamoDB Local ready on port $(DYNAMODB_PORT) ==="

dynamo-create-tables: dynamo-start
	@echo "=== Creating series-catalog-local table ==="
	@aws dynamodb create-table --table-name series-catalog-local \
		--attribute-definitions \
			AttributeName=PK,AttributeType=S \
			AttributeName=SK,AttributeType=S \
			AttributeName=GSI1PK,AttributeType=S \
			AttributeName=GSI1SK,AttributeType=S \
			AttributeName=GSI2PK,AttributeType=S \
			AttributeName=GSI2SK,AttributeType=S \
		--key-schema \
			AttributeName=PK,KeyType=HASH \
			AttributeName=SK,KeyType=RANGE \
		--billing-mode PAY_PER_REQUEST \
		--global-secondary-indexes \
			"[{\"IndexName\":\"genre-index\",\"KeySchema\":[{\"AttributeName\":\"GSI1PK\",\"KeyType\":\"HASH\"},{\"AttributeName\":\"GSI1SK\",\"KeyType\":\"RANGE\"}],\"Projection\":{\"ProjectionType\":\"ALL\"}},{\"IndexName\":\"title-index\",\"KeySchema\":[{\"AttributeName\":\"GSI2PK\",\"KeyType\":\"HASH\"},{\"AttributeName\":\"GSI2SK\",\"KeyType\":\"RANGE\"}],\"Projection\":{\"ProjectionType\":\"ALL\"}}]" \
		--endpoint-url $(DYNAMODB_ENDPOINT) --region $(AWS_REGION) 2>/dev/null || true
	@echo "=== Creating user-tracking-local table ==="
	@aws dynamodb create-table --table-name user-tracking-local \
		--attribute-definitions \
			AttributeName=GSI4PK,AttributeType=S \
			AttributeName=GSI4SK,AttributeType=S \
			AttributeName=PK,AttributeType=S \
			AttributeName=SK,AttributeType=S \
			AttributeName=GSI2PK,AttributeType=S \
			AttributeName=GSI2SK,AttributeType=S \
			AttributeName=GSI3PK,AttributeType=S \
			AttributeName=GSI3SK,AttributeType=S \
		--key-schema \
			AttributeName=PK,KeyType=HASH \
			AttributeName=SK,KeyType=RANGE \
		--billing-mode PAY_PER_REQUEST \
		--global-secondary-indexes \
			"[{\"IndexName\":\"status-index\",\"KeySchema\":[{\"AttributeName\":\"GSI2PK\",\"KeyType\":\"HASH\"},{\"AttributeName\":\"GSI2SK\",\"KeyType\":\"RANGE\"}],\"Projection\":{\"ProjectionType\":\"ALL\"}},{\"IndexName\":\"public-user-updated-index\",\"KeySchema\":[{\"AttributeName\":\"GSI3PK\",\"KeyType\":\"HASH\"},{\"AttributeName\":\"GSI3SK\",\"KeyType\":\"RANGE\"}],\"Projection\":{\"ProjectionType\":\"ALL\"}},{\"IndexName\":\"rating-index\",\"KeySchema\":[{\"AttributeName\":\"GSI4PK\",\"KeyType\":\"HASH\"},{\"AttributeName\":\"GSI4SK\",\"KeyType\":\"RANGE\"}],\"Projection\":{\"ProjectionType\":\"ALL\"}}]" \
		--endpoint-url $(DYNAMODB_ENDPOINT) --region $(AWS_REGION) 2>/dev/null || true
	@echo "=== Creating movie-catalog-local table ==="
	@aws dynamodb create-table --table-name movie-catalog-local \
		--attribute-definitions \
			AttributeName=PK,AttributeType=S \
			AttributeName=SK,AttributeType=S \
			AttributeName=GSI1PK,AttributeType=S \
			AttributeName=GSI1SK,AttributeType=S \
		--key-schema \
			AttributeName=PK,KeyType=HASH \
			AttributeName=SK,KeyType=RANGE \
		--billing-mode PAY_PER_REQUEST \
		--global-secondary-indexes \
			"[{\"IndexName\":\"title-index\",\"KeySchema\":[{\"AttributeName\":\"GSI1PK\",\"KeyType\":\"HASH\"},{\"AttributeName\":\"GSI1SK\",\"KeyType\":\"RANGE\"}],\"Projection\":{\"ProjectionType\":\"ALL\"}}]" \
		--endpoint-url $(DYNAMODB_ENDPOINT) --region $(AWS_REGION) 2>/dev/null || true
	@echo "=== Creating game-catalog-local table ==="
	@aws dynamodb create-table --table-name game-catalog-local \
		--attribute-definitions \
			AttributeName=PK,AttributeType=S \
			AttributeName=SK,AttributeType=S \
			AttributeName=GSI1PK,AttributeType=S \
			AttributeName=GSI1SK,AttributeType=S \
			AttributeName=GSI2PK,AttributeType=S \
			AttributeName=GSI2SK,AttributeType=S \
			AttributeName=GSI3PK,AttributeType=S \
			AttributeName=GSI3SK,AttributeType=S \
		--key-schema \
			AttributeName=PK,KeyType=HASH \
			AttributeName=SK,KeyType=RANGE \
		--billing-mode PAY_PER_REQUEST \
		--global-secondary-indexes \
			"[{\"IndexName\":\"genre-index\",\"KeySchema\":[{\"AttributeName\":\"GSI1PK\",\"KeyType\":\"HASH\"},{\"AttributeName\":\"GSI1SK\",\"KeyType\":\"RANGE\"}],\"Projection\":{\"ProjectionType\":\"ALL\"}},{\"IndexName\":\"title-index\",\"KeySchema\":[{\"AttributeName\":\"GSI2PK\",\"KeyType\":\"HASH\"},{\"AttributeName\":\"GSI2SK\",\"KeyType\":\"RANGE\"}],\"Projection\":{\"ProjectionType\":\"ALL\"}},{\"IndexName\":\"platform-index\",\"KeySchema\":[{\"AttributeName\":\"GSI3PK\",\"KeyType\":\"HASH\"},{\"AttributeName\":\"GSI3SK\",\"KeyType\":\"RANGE\"}],\"Projection\":{\"ProjectionType\":\"ALL\"}}]" \
		--endpoint-url $(DYNAMODB_ENDPOINT) --region $(AWS_REGION) 2>/dev/null || true
	@echo "=== Creating social-context-local table ==="
	@aws dynamodb create-table --table-name social-context-local \
		--attribute-definitions \
			AttributeName=PK,AttributeType=S \
			AttributeName=SK,AttributeType=S \
			AttributeName=GSI1PK,AttributeType=S \
			AttributeName=GSI1SK,AttributeType=S \
			AttributeName=GSI2PK,AttributeType=S \
			AttributeName=GSI2SK,AttributeType=S \
		--key-schema \
			AttributeName=PK,KeyType=HASH \
			AttributeName=SK,KeyType=RANGE \
		--billing-mode PAY_PER_REQUEST \
		--global-secondary-indexes \
			"[{\"IndexName\":\"followed-index\",\"KeySchema\":[{\"AttributeName\":\"GSI1PK\",\"KeyType\":\"HASH\"},{\"AttributeName\":\"GSI1SK\",\"KeyType\":\"RANGE\"}],\"Projection\":{\"ProjectionType\":\"ALL\"}},{\"IndexName\":\"activity-by-user-index\",\"KeySchema\":[{\"AttributeName\":\"GSI2PK\",\"KeyType\":\"HASH\"},{\"AttributeName\":\"GSI2SK\",\"KeyType\":\"RANGE\"}],\"Projection\":{\"ProjectionType\":\"ALL\"}}]" \
		--endpoint-url $(DYNAMODB_ENDPOINT) --region $(AWS_REGION) 2>/dev/null || true
	@echo "=== Creating book-catalog-local table ==="
	@aws dynamodb create-table --table-name book-catalog-local \
		--attribute-definitions \
			AttributeName=PK,AttributeType=S \
			AttributeName=SK,AttributeType=S \
			AttributeName=GSI1PK,AttributeType=S \
			AttributeName=GSI1SK,AttributeType=S \
			AttributeName=GSI2PK,AttributeType=S \
			AttributeName=GSI2SK,AttributeType=S \
		--key-schema \
			AttributeName=PK,KeyType=HASH \
			AttributeName=SK,KeyType=RANGE \
		--billing-mode PAY_PER_REQUEST \
		--global-secondary-indexes \
			"[{\"IndexName\":\"genre-index\",\"KeySchema\":[{\"AttributeName\":\"GSI1PK\",\"KeyType\":\"HASH\"},{\"AttributeName\":\"GSI1SK\",\"KeyType\":\"RANGE\"}],\"Projection\":{\"ProjectionType\":\"ALL\"}},{\"IndexName\":\"title-index\",\"KeySchema\":[{\"AttributeName\":\"GSI2PK\",\"KeyType\":\"HASH\"},{\"AttributeName\":\"GSI2SK\",\"KeyType\":\"RANGE\"}],\"Projection\":{\"ProjectionType\":\"ALL\"}}]" \
		--endpoint-url $(DYNAMODB_ENDPOINT) --region $(AWS_REGION) 2>/dev/null || true
	@echo "=== All tables ready ==="

dynamo-stop:
	@echo "=== Stopping DynamoDB Local ==="
	@docker rm -f $(DYNAMODB_CONTAINER) 2>/dev/null || true

dynamo-clean: dynamo-stop
	@echo "=== Removing DynamoDB data ==="
	@rm -rf $(DYNAMODB_DATA_DIR)

# ── Local Dev: Orchestration ───────────────────────────────
start-all: build-all dynamo-create-tables
	@echo "=== Starting all services with goreman ==="
	@which goreman >/dev/null 2>&1 || { \
		echo "ERROR: goreman not found. Run: go install github.com/mattn/goreman@latest"; \
		exit 1; \
	}
	@goreman start

stop-all:
	@echo "=== Stopping all services ==="
	@-pkill -f "sam local start-api"
	@$(MAKE) dynamo-stop
	@echo "=== All services stopped ==="

# Deploy all services to AWS using Terraform
TF_WORKSPACE ?= dev

# Bucket do state remoto. Fica fora do código para não expor o ID da conta AWS:
# defina TF_STATE_BUCKET no ambiente antes de qualquer alvo que rode o Terraform.
TF_STATE_BUCKET ?=
export TF_CLI_ARGS_init = -backend-config=bucket=$(TF_STATE_BUCKET)
export TF_VAR_tf_state_bucket = $(TF_STATE_BUCKET)

_validate-deploy-env:
	@if [ -z "$(TMDB_API_KEY)" ]; then \
		echo "ERROR: TMDB_API_KEY is required"; \
		echo "  export TMDB_API_KEY=<your-tmdb-api-key>"; \
		exit 1; \
	fi
	@if [ -z "$(GOOGLE_BOOKS_API_KEY)" ]; then \
		echo "ERROR: GOOGLE_BOOKS_API_KEY is required"; \
		echo "  export GOOGLE_BOOKS_API_KEY=<your-google-books-api-key>"; \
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

# Sequential deployment (safe, dependency order respected)
deploy: _validate-deploy-env
	@echo "=== Building all services ==="
	@$(MAKE) -j4 build-all
	@echo "=== Starting deployment (workspace: $(TF_WORKSPACE)) ==="
	@$(MAKE) deploy-game-catalog
	@$(MAKE) deploy-series-catalog
	@$(MAKE) deploy-book-catalog
	@$(MAKE) deploy-user-tracking
	@$(MAKE) deploy-movie-catalog
	@$(MAKE) deploy-social-context
	@$(MAKE) deploy-recommendation
	@$(MAKE) deploy-experience-bff
	@echo "=== All services deployed successfully ==="

# Deploy QA environment (manual trigger) — 2-pass: first creates resources, second applies cross-service permissions
deploy-qa: _validate-deploy-env
	@echo "=== Building all services ==="
	@$(MAKE) -j4 build-all
	@echo "=== Deploying to QA (workspace: qa) — PASS 1/2: creating resources ==="
	@TF_WORKSPACE=qa $(MAKE) deploy-game-catalog || true
	@TF_WORKSPACE=qa $(MAKE) deploy-series-catalog || true
	@TF_WORKSPACE=qa $(MAKE) deploy-book-catalog || true
	@TF_WORKSPACE=qa $(MAKE) deploy-user-tracking || true
	@TF_WORKSPACE=qa $(MAKE) deploy-movie-catalog || true
	@TF_WORKSPACE=qa $(MAKE) deploy-social-context || true
	@TF_WORKSPACE=qa $(MAKE) deploy-recommendation || true
	@TF_WORKSPACE=qa $(MAKE) deploy-experience-bff || true
	@echo "=== Deploying to QA (workspace: qa) — PASS 2/2: applying cross-service permissions ==="
	@TF_WORKSPACE=qa $(MAKE) deploy-game-catalog
	@TF_WORKSPACE=qa $(MAKE) deploy-series-catalog
	@TF_WORKSPACE=qa $(MAKE) deploy-book-catalog
	@TF_WORKSPACE=qa $(MAKE) deploy-user-tracking
	@TF_WORKSPACE=qa $(MAKE) deploy-movie-catalog
	@TF_WORKSPACE=qa $(MAKE) deploy-social-context
	@TF_WORKSPACE=qa $(MAKE) deploy-recommendation
	@TF_WORKSPACE=qa $(MAKE) deploy-experience-bff
	@echo "=== QA deployment complete ==="

deploy-qa-parallel: _validate-deploy-env
	@echo "=== Deploying to QA in parallel (workspace: qa) ==="
	@TF_WORKSPACE=qa $(MAKE) deploy-parallel

terraform-init-all:
	@echo "=== Initializing Terraform directories sequentially ==="
	@mkdir -p "$(TF_PLUGIN_CACHE_DIR)" "$(TF_TMPDIR)"
	@for dir in $(TERRAFORM_DIRS); do \
		echo "=== terraform init $$dir ==="; \
		TF_PLUGIN_CACHE_DIR="$(TF_PLUGIN_CACHE_DIR)" TMPDIR="$(TF_TMPDIR)" terraform -chdir=$$dir init -input=false; \
	done

terraform-clean-local:
	@echo "=== Removing local Terraform working directories and plans ==="
	@for dir in $(TERRAFORM_DIRS); do \
		rm -rf "$$dir/.terraform" "$$dir/tfplan"; \
	done

# Per-service deploy targets (reused by both deploy and deploy-parallel)
deploy-series-catalog:
	@echo "=== Deploying series-catalog ==="
	cd series-catalog/terraform && \
		[ -d .terraform ] || terraform init -input=false && \
		TF_WORKSPACE= terraform workspace select $(TF_WORKSPACE) 2>/dev/null || TF_WORKSPACE= terraform workspace new $(TF_WORKSPACE) && \
		terraform plan -out=tfplan -input=false -var="tmdb_api_key=$(TMDB_API_KEY)" && \
		terraform apply -input=false tfplan && \
		rm -f tfplan

deploy-user-tracking:
	@echo "=== Deploying user-tracking ==="
	cd user-tracking/terraform && \
		[ -d .terraform ] || terraform init -input=false && \
		TF_WORKSPACE= terraform workspace select $(TF_WORKSPACE) 2>/dev/null || TF_WORKSPACE= terraform workspace new $(TF_WORKSPACE) && \
		terraform plan -out=tfplan -input=false \
			-var="frontend_cognito_user_pool_id=$(COGNITO_USER_POOL_ID)" \
			-var="frontend_cognito_client_id=$(COGNITO_CLIENT_ID)" && \
		terraform apply -input=false tfplan && \
		rm -f tfplan

deploy-recommendation:
	@echo "=== Deploying recommendation ==="
	cd recommendation/terraform && \
		[ -d .terraform ] || terraform init -input=false && \
		TF_WORKSPACE= terraform workspace select $(TF_WORKSPACE) 2>/dev/null || TF_WORKSPACE= terraform workspace new $(TF_WORKSPACE) && \
		terraform plan -out=tfplan -input=false \
			-var="frontend_cognito_user_pool_id=$(COGNITO_USER_POOL_ID)" \
			-var="frontend_cognito_client_id=$(COGNITO_CLIENT_ID)" && \
		terraform apply -input=false tfplan && \
		rm -f tfplan

deploy-experience-bff:
	@echo "=== Deploying experience-bff ==="
	cd experience-bff/terraform && \
		[ -d .terraform ] || terraform init -input=false && \
		TF_WORKSPACE= terraform workspace select $(TF_WORKSPACE) 2>/dev/null || TF_WORKSPACE= terraform workspace new $(TF_WORKSPACE) && \
		terraform plan -out=tfplan -input=false \
			-var="frontend_cognito_user_pool_id=$(COGNITO_USER_POOL_ID)" \
			-var="frontend_cognito_client_id=$(COGNITO_CLIENT_ID)" && \
		terraform apply -input=false tfplan && \
		rm -f tfplan

deploy-movie-catalog:
	@echo "=== Deploying movie-catalog ==="
	cd movie-catalog/terraform && \
		[ -d .terraform ] || terraform init -input=false && \
		TF_WORKSPACE= terraform workspace select $(TF_WORKSPACE) 2>/dev/null || TF_WORKSPACE= terraform workspace new $(TF_WORKSPACE) && \
		terraform plan -out=tfplan -input=false -var="tmdb_api_key=$(TMDB_API_KEY)" && \
		terraform apply -input=false tfplan && \
		rm -f tfplan

deploy-game-catalog:
	@echo "=== Deploying game-catalog ==="
	cd game-catalog/terraform && \
		[ -d .terraform ] || terraform init -input=false && \
		TF_WORKSPACE= terraform workspace select $(TF_WORKSPACE) 2>/dev/null || TF_WORKSPACE= terraform workspace new $(TF_WORKSPACE) && \
		terraform plan -out=tfplan -input=false \
			-var="twitch_client_id=$(TWITCH_CLIENT_ID)" \
			-var="twitch_client_secret=$(TWITCH_CLIENT_SECRET)" && \
		terraform apply -input=false tfplan && \
		rm -f tfplan

deploy-book-catalog:
	@echo "=== Deploying book-catalog ==="
	cd book-catalog/terraform && \
		[ -d .terraform ] || terraform init -input=false && \
		TF_WORKSPACE= terraform workspace select $(TF_WORKSPACE) 2>/dev/null || TF_WORKSPACE= terraform workspace new $(TF_WORKSPACE) && \
		terraform plan -out=tfplan -input=false \
			-var="google_books_api_key=$(GOOGLE_BOOKS_API_KEY)" && \
		terraform apply -input=false tfplan && \
		rm -f tfplan

deploy-social-context:
	@echo "=== Deploying social-context ==="
	cd social-context/terraform && \
		[ -d .terraform ] || terraform init -input=false && \
		TF_WORKSPACE= terraform workspace select $(TF_WORKSPACE) 2>/dev/null || TF_WORKSPACE= terraform workspace new $(TF_WORKSPACE) && \
		terraform plan -out=tfplan -input=false \
			-var="frontend_cognito_user_pool_id=$(COGNITO_USER_POOL_ID)" \
			-var="frontend_cognito_client_id=$(COGNITO_CLIENT_ID)" && \
		terraform apply -input=false tfplan && \
		rm -f tfplan

# Parallel deployment (fast, trusts stable Lambda Function URLs)
deploy-parallel: _validate-deploy-env
	@echo "=== Building all services in parallel ==="
	@$(MAKE) -j4 build-all
	@$(MAKE) terraform-init-all
	@echo "=== Starting parallel deployment (workspace: $(TF_WORKSPACE)) ==="
	@$(MAKE) -j4 deploy-game-catalog deploy-series-catalog deploy-book-catalog deploy-user-tracking deploy-recommendation deploy-experience-bff deploy-movie-catalog
	@$(MAKE) deploy-social-context
	@echo "=== All services deployed successfully ==="

# Stop all locally running SAM Lambdas
stop:
	@-pkill -f "sam local start-api"
	@echo "=== All local Lambdas stopped ==="

# Help
help:
	@echo "Available targets:"
	@echo ""
	@echo "  Local Dev (start everything with one command):"
	@echo "    make start-all          Build -> DynamoDB -> all 8 services (goreman)"
	@echo "    make stop-all           Stop all services + DynamoDB"
	@echo "    make dynamo-start       Start DynamoDB Local (persistent storage)"
	@echo "    make dynamo-create-tables  Create all tables + GSIs"
	@echo "    make dynamo-stop        Stop DynamoDB Local"
	@echo "    make dynamo-clean       Stop + delete persistent data"
	@echo ""
	@echo "  Build:"
	@echo "    make build              Build all Lambda services"
	@echo "    make build/<service>    Build specific service"
	@echo "                            Services: $(SERVICES)"
	@echo ""
	@echo "  Test:"
	@echo "    make test               Run unit tests in all modules (90% coverage gate)"
	@echo "    make test-all           Run unit + integration tests"
	@echo "    make test-unit          Run unit tests only"
	@echo "    make test-integration   Run integration tests (requires DynamoDB Local)"
	@echo "    make test-e2e-qa        Run e2e tests against QA environment"
	@echo "    make test-mutation      Run mutation tests on core packages"
	@echo "                            Optional env: MUTATION_JOBS (default: 2)"
	@echo "    make verify             Run unit + integration + mutation tests"
	@echo "    make test/<module>      Test specific module"
	@echo "                            Modules: $(ALL_MODULES)"
	@echo ""
	@echo "  Deploy:"
	@echo "    make deploy             Build and deploy all services via Terraform (sequential)"
	@echo "    make deploy-parallel    Build and deploy all services in parallel"
	@echo "    make deploy-qa          Build and deploy all services to QA (sequential)"
	@echo "    make deploy-qa-parallel  Build and deploy all services to QA (parallel)"
	@echo "    make terraform-init-all   Initialize Terraform service directories sequentially"
	@echo "    make terraform-clean-local Remove local Terraform .terraform dirs and plans"
	@echo "    make build-all          Build all Lambda services in parallel"
	@echo "                            Required env: TMDB_API_KEY, GOOGLE_BOOKS_API_KEY, COGNITO_USER_POOL_ID, COGNITO_CLIENT_ID"
	@echo "                            Optional env: TF_WORKSPACE (default: dev)"
	@echo ""
	@echo "  Maintenance:"
	@echo "    make clean              Clean build artifacts from all services"
	@echo "    make deps               Download Go dependencies for all modules + goreman"
	@echo "    make stop               Stop all locally running SAM Lambdas"
	@echo "    make help               Show this help message"
