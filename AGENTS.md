# AGENTS.md — lorebase-backend

## Repo Shape

- This is a multi-module Go repo with no root `go.mod` or `go.work`; do not run
  `go test ./...` from the repo root.
- Modules are the eight Lambda services `game-catalog`, `series-catalog`,
  `user-tracking`, `movie-catalog`, `social-context`, `recommendation`,
  `experience-bff`, and `book-catalog`, plus `shared` and the separate `e2e`
  module.
- Service entrypoints are `<service>/cmd/api/main.go`; Lambda builds write
  `<service>/bin/bootstrap` and `bootstrap.zip`.
- Service modules import `shared` through `replace ../shared`; services do not
  import each other directly.
- Cross-service calls go through HTTP/Lambda clients. Put reusable cross-service
  code in `shared`, not in another service module.

## Development Workflow

- Every new development task must start in a dedicated Git worktree under
  `.worktrees/`. Create the worktree and its branch from `main` before editing
  any project files, then perform all development and validation in that
  worktree; do not develop directly in the main checkout.
- Before integration, update the worktree branch by rebasing it onto the
  latest `main` (for example, `git fetch origin main && git rebase main`).
- Integrate completed branches into `main` only with a fast-forward merge from
  the main checkout: `git merge --ff-only <branch>`. If that command fails,
  rebase the branch again; do not create a merge commit.

## Architecture Shortcuts

- DDD layout (`internal/domain`, `internal/application`, `internal/ports`,
  `internal/infrastructure`, plus `internal/dto` where used):
  `series-catalog`, `user-tracking`, `movie-catalog`, `game-catalog`,
  `social-context`, and `book-catalog`.
- `experience-bff` is the client-facing aggregator under `internal/aggregator`,
  `internal/clients`, `internal/handlers`, `internal/dto`, and
  `internal/middleware`.
- `recommendation` is smaller and lives under `internal/application`,
  `internal/clients`, and `internal/handlers`.

## Commands That Matter

- Root `Makefile` is the source of truth; README/service README command prose is
  partially stale.
- `make deps` installs dependencies for the eight services plus `shared`, then
  installs `goreman` and `go-mutesting` if missing. It does not install `e2e`
  deps.
- `make build-all` builds the eight Lambda services in parallel; use
  `make build/<service>` for one service.
- `make start-all` runs `build-all -> dynamo-create-tables -> goreman start`
  and keeps all eight SAM APIs in the foreground.
- `make stop-all` stops local SAM APIs and DynamoDB Local; `make stop` only
  stops SAM Lambdas.
- `make clean` removes `bin/` from every service.
- `make test` is `make test-unit`. Unit targets use `scripts/coverage-gate.mk`
  with a default `100%` executable coverage gate; trust that file over README or
  `make help` coverage prose. (The `make help` "90%" line is stale.)
- Focused root unit runs use `make test/<module>` for `shared` or one of the
  eight services; focused `go test` package runs must use the module directory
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
  `game-catalog`, `series-catalog`, `user-tracking`, `recommendation`,
  `experience-bff`, `movie-catalog`, `social-context`, and `book-catalog`.
  Tune fan-out with
  `MUTATION_JOBS=<n>`. Each service has its own `MUTATION_THRESHOLD` (commonly
  `0.90`; `user-tracking` is currently `0.70`); trust the service Makefile
  over any root-level docs.

## Local Runtime Gotchas

- Local SAM uses tracked `*/env.json` files despite `.gitignore`; `sam local`
  is always invoked with `--env-vars env.json` by the Makefiles/`Procfile`.
- On Linux, local `env.json` service URLs intentionally use
  `http://172.17.0.1:<port>` for Lambda containers to reach host services and
  DynamoDB. Do not replace them with `localhost` unless container networking is
  changed too.
- Ports are fixed by `Procfile`: catalog `3000`, tracking `3001`,
  recommendation `3002`, BFF `3003`, movie-catalog `3004`, social-context
  `3005`, game-catalog `3006`, book-catalog `3007`, DynamoDB `8000`.
- `book-catalog` uses port `3007` and table `book-catalog-local` locally;
  deploys require `GOOGLE_BOOKS_API_KEY`.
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
- `make dynamo-create-tables` starts DynamoDB and creates
  `series-catalog-local`, `user-tracking-local`, `movie-catalog-local`,
  `game-catalog-local`, `social-context-local`, and `book-catalog-local`
  (each with the GSIs declared in the root `Makefile`). Reset broken local/E2E
  state with `make dynamo-clean && make dynamo-create-tables`.

## E2E

- Run local E2E from the `e2e` module with `make test-e2e-local`.
- `make test-e2e-local` injects base URLs and table names (including the new
  `E2E_GAME_TABLE_NAME`) only. Export `E2E_COGNITO_POOL_ID`,
  `E2E_COGNITO_CLIENT_ID`, `E2E_COGNITO_USERNAME`, and `E2E_COGNITO_PASSWORD`
  before running it.
- The local E2E target only checks that BFF answers on `http://localhost:3003`;
  it assumes the whole local stack and DynamoDB tables are already running.
- Run a single scenario with `make test-e2e-scenario SCENARIO="<name>"`
  (from the `e2e` module; `ENV=local` by default).
- Run E2E against the QA AWS environment with `make test-e2e-qa` (root
  Makefile → `e2e/Makefile`). This sources `scripts/e2e-qa-env.sh`, which
  reads `terraform output` from each service to derive base URLs and table
  names, plus the S3 avatar bucket.
- **Default for QA E2E**: When the user asks to run E2E tests in QA,
  always use `make test-e2e-qa` (root Makefile).

## Deploy

- Root deploy entrypoints are `make deploy` and `make deploy-parallel`; both
  build services and run Terraform from each service `terraform/` directory.
- `make deploy` runs services sequentially in dependency order
  (`game-catalog`, `series-catalog`, `book-catalog`, `user-tracking`,
  `movie-catalog`, `social-context`, `recommendation`, `experience-bff`).
- `make deploy-parallel` builds in parallel (`make -j4 build-all`) and runs
  most Terraform applies in parallel; `deploy-social-context` is intentionally
  serialized after the parallel set so cross-service permissions settle.
- `make terraform-init-all` initializes every service's Terraform directory
  sequentially (uses `.terraform-plugin-cache/` and `.tmp/terraform`). Use
  `make terraform-clean-local` to drop `.terraform/` and `tfplan` artifacts.
- `make deploy-qa` and `make deploy-qa-parallel` deploy to the `qa`
  Terraform workspace using a deliberate 2-pass strategy: pass 1 creates
  resources (errors are tolerated for already-existing infra), pass 2 applies
  cross-service permissions that depend on pass 1's outputs.
- **Default deploy strategy for QA**: Always prefer `make deploy-qa-parallel`.
  Only fall back to sequential `make deploy-qa` if the parallel deploy fails
  specifically due to ordering/dependency issues between services.
- **Default deploy strategy for dev**: Similarly prefer parallel deploy
  (`make deploy-parallel`). Only fall back to sequential `make deploy` if
  ordering issues arise.
- Required deploy env for catalog services: `TMDB_API_KEY`,
  `GOOGLE_BOOKS_API_KEY`, `COGNITO_USER_POOL_ID`, and `COGNITO_CLIENT_ID`.
- `book-catalog` requires `GOOGLE_BOOKS_API_KEY` for Google Books metadata.
- `game-catalog` additionally requires `TWITCH_CLIENT_ID` and
  `TWITCH_CLIENT_SECRET` (IGDB/Twitch credentials).
- `TF_WORKSPACE` is optional and defaults to `dev`; QA deploys force
  `TF_WORKSPACE=qa`.

## Docs

- `docs/api/` — public API contracts (e.g. `avatar-upload.md`).
- `docs/runbooks/` — manual functional testing recipes and operational
  procedures (e.g. `functional-testing.md`).
- `book-catalog/CONTEXT.md` — book catalog glossary and identity rules.
- `docs/superpowers/plans/` and `docs/superpowers/specs/` — design and
  implementation plans produced by the `superpowers` workflow; read these
  before touching the corresponding feature area.

## Standalone Scripts

- `scripts/coverage-gate.mk` — shared coverage gate included by every service
  Makefile (default `COVERAGE_MIN=100`).
- `scripts/wait-for-dynamodb.sh` — used by `dynamo-start` to block until
  DynamoDB Local accepts connections.
- `scripts/e2e-qa-env.sh` — sourced by `make test-e2e-qa`; exports
  `E2E_*` env vars (BFF URL, table names, avatar bucket, Cognito creds) from
  Terraform outputs.
- `scripts/backfill-media-type/` — standalone Go module that backfills the
  `mediaType` attribute on `user-tracking` items; build/run from inside that
  directory.
- `scripts/clear-placeholder-movie-runtime/` — standalone Go module that
  clears placeholder runtime values from `movie-catalog` items.
- `scripts/dev-auth/local-dev.pem` — local dev-only Cognito JWT signing key
  used by SAM-local auth flows; never commit replacements of this file.

## Agent skills

### Issue tracker

Issues and specs live as markdown files under `.scratch/<feature-slug>/` — one directory per feature, one file per ticket. See `docs/agents/issue-tracker.md`.

### Triage labels

The five canonical triage roles with default label strings (`needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`), recorded as `Status:` lines in issue files. See `docs/agents/triage-labels.md`.

### Domain docs

Multi-context — root `CONTEXT-MAP.md` pointing at one `CONTEXT.md` per service (bounded context); system-wide ADRs in `docs/adr/`, context-scoped ADRs in `<service>/docs/adr/`. See `docs/agents/domain.md`.
