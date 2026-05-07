.PHONY: test-e2e-local test-e2e-aws test-e2e-scenario

ENV ?= local

E2E_LOCAL_ENV := E2E_ENVIRONMENT=local \
	E2E_BFF_BASE_URL=http://localhost:3003 \
	E2E_DYNAMODB_ENDPOINT=http://localhost:8000 \
	E2E_SERIES_TABLE_NAME=series-catalog-local \
	E2E_TRACKING_TABLE_NAME=user-tracking-local

E2E_AWS_ENV := E2E_ENVIRONMENT=aws \
	E2E_BFF_BASE_URL=https://mp3qfskis4.execute-api.us-east-1.amazonaws.com \
	E2E_DYNAMODB_ENDPOINT="" \
	E2E_SERIES_TABLE_NAME=series-catalog \
	E2E_TRACKING_TABLE_NAME=user-tracking

E2E_RUN_ENV = $(if $(filter aws,$(ENV)),$(E2E_AWS_ENV),$(E2E_LOCAL_ENV))

test-e2e-local: ENV=local
test-e2e-local:
	@curl -s -o /dev/null -w '' http://localhost:3003/ 2>/dev/null || \
		(echo "BFF not running at http://localhost:3003. Start services with: make start-all" && exit 1)
	$(E2E_LOCAL_ENV) go test -v -count=1 ./...

test-e2e-aws:
	$(E2E_AWS_ENV) go test -v -count=1 ./...

test-e2e-scenario:
	@if [ "$(ENV)" = "local" ]; then \
		curl -s -o /dev/null -w '' http://localhost:3003/ 2>/dev/null || \
			(echo "BFF not running at http://localhost:3003. Start services with: make start-all" && exit 1); \
	fi
	$(E2E_RUN_ENV) go test -v -count=1 -run "TestE2E/$(SCENARIO)" ./...
