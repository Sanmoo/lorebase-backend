# AGENTS.md — lorebase-backend

## Repo Shape

- This is a multi-module Go repo with no root `go.mod` or `go.work`; do not run
  `go test ./...` from the repo root.
- Modules are the Lambda services `series-catalog`, `user-tracking`,
  `recommendation`, `experience-bff`, plus `shared` and the separate `e2e`
  module.
- Service entrypoints are `<service>/cmd/api/main.go`; Lambda builds write
  `<service>/bin/bootstrap` and `bootstrap.zip`.
- Service modules import `shared` through `replace ../shared`; services do not
  import each other directly.
- Cross-service calls go through HTTP/Lambda clients. Put reusable cross-service
  code in `shared`, not in another service module.

## Architecture Shortcuts

- `series-catalog` and `user-tracking` use DDD folders: `internal/domain`,
  `internal/application`, `internal/ports`, and `internal/infrastructure`.
- `experience-bff` is the client-facing aggregator under `internal/aggregator`,
  `internal/clients`, and `internal/handlers`.
- `recommendation` is smaller but still has `internal/application`,
  `internal/clients`, and `internal/handlers`.

## Commands That Matter

- Root `Makefile` is the source of truth; README/service README command prose is
  partially stale.
- `make deps` installs dependencies for the four services plus `shared`, then
  installs `goreman` if missing. It does not install `e2e` deps.
- `make build-all` builds the four Lambda services in parallel; use
  `make build/<service>` for one service.
- `make start-all` runs `build-all -> dynamo-create-tables -> goreman start`
  and keeps all four SAM APIs in the foreground.
- `make stop-all` stops local SAM APIs and DynamoDB Local; `make stop` only
  stops SAM Lambdas.
- `make test` is `make test-unit`. Unit targets use `scripts/coverage-gate.mk`
  with a default `100%` executable coverage gate; trust that file over README or
  `make help` coverage prose.
- Focused root unit runs use `make test/<module>` for `shared` or one of the
  four services; focused `go test` package runs must use the module directory
  as working dir.
- Inside a module, use `make test-unit` or direct `go test`; service READMEs
  that mention `make test` are stale.
- `make test-all` runs unit then integration tests. `make verify` runs
  `test-unit -> test-integration -> test-mutation`.
- Treat root `make verify` as the baseline completion gate for any repo change;
  do not call a change complete until it passes, or explicitly report why it
  could not be run or is failing.
- `make test-integration` only delegates to `series-catalog` and
  `user-tracking`; the tagged integration tests use `http://localhost:8000` and
  skip if DynamoDB Local is unavailable unless `FORCE_DYNAMODB_LOCAL=1`.
- `make test-mutation` requires `go-mutesting` and fans out across `shared`,
  `series-catalog`, `user-tracking`, `recommendation`, and `experience-bff`.
  Tune fan-out with `MUTATION_JOBS=<n>`.

## Local Runtime Gotchas

- Local SAM uses tracked `*/env.json` files despite `.gitignore`; `sam local`
  is always invoked with `--env-vars env.json` by the Makefiles/`Procfile`.
- On Linux, local `env.json` service URLs intentionally use
  `http://172.17.0.1:<port>` for Lambda containers to reach host services and
  DynamoDB. Do not replace them with `localhost` unless container networking is
  changed too.
- Ports are fixed by `Procfile`: catalog `3000`, tracking `3001`, recommendation
  `3002`, BFF `3003`, DynamoDB `8000`.
- Lambda-to-Lambda signing is in `shared/pkg/aws/lambda_client.go`. Real Lambda
  uses SigV4 and forwards bearer auth as `X-Forwarded-Authorization`; SAM local
  must stay plain HTTP with the original bearer token preserved.
- If local authenticated flows start returning downstream `401`s, inspect
  `shared/pkg/aws/lambda_client.go` and auth header propagation first.
- Lambda builds must keep `CGO_ENABLED=0`; prefer service `make build` targets
  over ad-hoc `go build` commands.

## DynamoDB

- Root DynamoDB Local runs as Docker container `dynamodb-local` on port `8000`
  with persistent data in root `.dynamodb-data/`.
- Prefer root Dynamo targets over service-local `dynamo-up` targets to avoid
  split persistent data directories.
- `make dynamo-create-tables` starts DynamoDB and creates `series-catalog-local`
  and `user-tracking-local`. Reset broken local/E2E state with
  `make dynamo-clean && make dynamo-create-tables`.

## E2E

- Run local E2E from the `e2e` module with `make test-e2e-local`.
- `make test-e2e-local` injects base URLs and table names only. Export
  `E2E_COGNITO_POOL_ID`, `E2E_COGNITO_CLIENT_ID`, `E2E_COGNITO_USERNAME`, and
  `E2E_COGNITO_PASSWORD` before running it.
- The local E2E target only checks that BFF answers on `http://localhost:3003`;
  it assumes the whole local stack and DynamoDB tables are already running.

## Deploy

- Root deploy entrypoints are `make deploy` and `make deploy-parallel`; both
  build services and run Terraform from each service `terraform/` directory.
- Required deploy env: `TMDB_API_KEY`, `COGNITO_USER_POOL_ID`, and
  `COGNITO_CLIENT_ID`.
- `TF_WORKSPACE` is optional and defaults to `dev`.
