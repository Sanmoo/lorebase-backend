.PHONY: test-e2e-local test-e2e-qa test-e2e-scenario

ENV ?= local

E2E_LOCAL_ENV := E2E_ENVIRONMENT=local \
	E2E_BFF_BASE_URL=http://localhost:3003 \
	E2E_DYNAMODB_ENDPOINT=http://localhost:8000 \
	E2E_SERIES_TABLE_NAME=series-catalog-local \
	E2E_MOVIE_TABLE_NAME=movie-catalog-local \
	E2E_GAME_TABLE_NAME=game-catalog-local \
	E2E_TRACKING_TABLE_NAME=user-tracking-local \
	E2E_SOCIAL_TABLE_NAME=social-context-local \
	GODOG_TAGS="~@aws-only"

test-e2e-local:
	@curl -s -o /dev/null -w '' http://localhost:3003/ 2>/dev/null || \
		(echo "BFF not running at http://localhost:3003. Start services with: make start-all" && exit 1)
	$(E2E_LOCAL_ENV) go test -v -count=1 ./...

test-e2e-qa:
	@cd .. && . scripts/e2e-qa-env.sh && cd e2e && \
		go test -v -count=1 . ./steps

test-e2e-scenario:
	@if [ "$(ENV)" = "local" ]; then \
		curl -s -o /dev/null -w '' http://localhost:3003/ 2>/dev/null || \
			(echo "BFF not running at http://localhost:3003. Start services with: make start-all" && exit 1); \
	elif [ "$(ENV)" = "qa" ]; then \
		cd .. && . scripts/e2e-qa-env.sh && cd e2e; \
	fi; \
	$(if $(filter qa,$(ENV)),,$(E2E_LOCAL_ENV)) go test -v -count=1 -run "TestE2E/$(SCENARIO)" ./...
