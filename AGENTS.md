# AGENTS.md — lorebase-backend

## Repo shape

- Root is `Makefile`-driven. It is not a root Go module, so do not run
  `go test ./...` from the repo root.
- Main modules are `series-catalog`, `user-tracking`, `recommendation`,
  `experience-bff`, `shared`, and `e2e`.
- Service entrypoints are `cmd/api` in each service module.

## Commands that matter

- `make deps` installs Go deps for every module and installs `goreman` if
  missing.
- `make build-all` builds the four Lambda services in parallel.
- `make start-all` builds services, starts DynamoDB Local, creates tables, and
  runs all four SAM APIs through `goreman` in the foreground.
- `make stop-all` stops the SAM APIs and DynamoDB Local.
- `make test` and `make test-unit` run unit tests through
  `scripts/coverage-gate.mk`.
- The executable coverage gate is `100%` by default. Trust
  `scripts/coverage-gate.mk` over stale prose or help text.
- `make test-integration` only runs the integration suites for
  `series-catalog` and `user-tracking`.
- `make test-mutation` fans out across `shared`, `series-catalog`,
  `user-tracking`, `recommendation`, and `experience-bff`. Tune parallelism
  with `MUTATION_JOBS=<n>`.
- `make verify` runs `test-unit -> test-integration -> test-mutation`.
- Focused unit runs from root use `make test/<module>`.
- Focused package runs must be executed inside the module directory, for
  example `cd shared && go test -v -count=1 ./pkg/aws/`.

## Local runtime gotchas

- Local SAM wiring relies on checked-in `env.json` files. On Linux, those files
  intentionally use `http://172.17.0.1:<port>` for service-to-service and
  DynamoDB access. Do not replace those with `localhost` unless you also change
  how the containers reach the host.
- Lambda-to-Lambda HTTP signing is gated in `shared/pkg/aws/lambda_client.go`.
  Real Lambda is detected by `AWS_EXECUTION_ENV` starting with `AWS_Lambda_`.
  `sam local` must stay on plain HTTP with the bearer token preserved.
  If local authenticated flows start returning downstream `401`s, inspect this
  file first.
- Lambda builds must keep `CGO_ENABLED=0`. Use the service `make build` targets
  instead of ad-hoc `go build` commands.

## E2E

- Local E2E runs from `e2e`: `cd e2e && make test-e2e-local`.
- `make test-e2e-local` only injects base URLs and table names. It still
  requires these exported env vars before the test process starts:
  `E2E_COGNITO_POOL_ID`, `E2E_COGNITO_CLIENT_ID`,
  `E2E_COGNITO_USERNAME`, and `E2E_COGNITO_PASSWORD`.
- The target only checks that the BFF answers on `http://localhost:3003`; it
  assumes the whole local stack is already running.

## DynamoDB and integration tests

- DynamoDB Local listens on port `8000` and uses persistent storage in the root
  `.dynamodb-data/` directory.
- If local integration tests fail around missing tables or broken local state,
  reset with `make dynamo-clean && make dynamo-create-tables`.

## Architecture shortcuts

- `series-catalog` and `user-tracking` use DDD layering under
  `internal/domain`, `internal/application`, `internal/ports`, and
  `internal/infrastructure`.
- `experience-bff` is the client-facing aggregator. `recommendation` and
  `experience-bff` use simpler `internal/handlers` and `internal/clients`
  layouts.
- Cross-service communication happens over HTTP/Lambda calls. Shared code goes
  in `shared`; services do not import each other directly.

## Deploy

- Root deploy entrypoints are `make deploy` and `make deploy-parallel`.
- Required env for deploys: `TMDB_API_KEY`, `COGNITO_USER_POOL_ID`, and
  `COGNITO_CLIENT_ID`.
- `TF_WORKSPACE` is optional and defaults to `dev`.
