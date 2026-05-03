# AGENTS.md — lorebase-backend

## Quick Start (Local)

```bash
# 1. Start DynamoDB local (with persistent storage)
cd series-catalog && make dynamo-up && make dynamo-create-table

# 2. Start all services (separate terminals or background)
cd series-catalog  && make build && make start-local  # port 3000
cd user-tracking   && make build && make start-local  # port 3001
cd recommendation  && make build && make start-local  # port 3002
cd experience-bff  && make build && make start-local  # port 3003
```

**Prerequisites:** Go 1.26.1+, Docker, SAM CLI, AWS CLI (dummy credentials for local).

---

## Architecture

### Services (separate Go modules, separate Lambda functions)

| Service | Module | Port | Purpose |
|---------|--------|------|---------|
| series-catalog | `github.com/lorebase/lorebase-backend/series-catalog` | 3000 | Search, cache, TMDB |
| user-tracking | `github.com/lorebase/lorebase-backend/user-tracking` | 3001 | Tracking, ratings |
| recommendation | `github.com/lorebase/lorebase-backend/recommendation` | 3002 | Recommendations |
| experience-bff | `github.com/lorebase/lorebase-backend/experience-bff` | 3003 | Aggregator, BFF |

Shared library: `github.com/lorebase/lorebase-backend/shared` — every service has a `replace` directive (`replace github.com/lorebase/lorebase-backend/shared => ../shared`).

### Build: always `CGO_ENABLED=0`

All Lambda binaries must be built cross-compiled for the Lambda runtime:

```
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/bootstrap ./cmd/api
```

Every service Makefile's `make build` does this. Skipping `CGO_ENABLED=0` causes `GLIBC_2.32 not found` at runtime.

### Lambda Client (BFF → services)

`shared/pkg/aws/lambda_client.go` — auto-detects environment:
- **In Lambda** (`AWS_EXECUTION_ENV` starts with `AWS_Lambda_`): plain HTTP calls with SigV4 signing to the target Lambda's Function URL.
- **Locally (SAM):** plain HTTP calls to the `_LOCAL_URL` env var, no SigV4.

### Series Catalog Cache

- **Search:** DynamoDB cache first → fallback to TMDB → auto-persists TMDB results as partial records (`TotalSeasons = 1` placeholder)
- **Create (POST):** Fetches full details from TMDB → upserts existing partial record
- **Deduplication:** TMDB ID is the consistent key

---

## Common Issues

### `ResourceNotFoundException` / empty search

```bash
cd series-catalog
make dynamo-up              # start container
make dynamo-create-table    # create table + GSIs
```

### DynamoDB data lost after restart

Remove and re-create: `make dynamo-clean-data && make dynamo-up && make dynamo-create-table`

### `Connection refused` (BFF → services on Linux)

Docker containers can't reach host `localhost`. Use `http://172.17.0.1:PORT` in `env.json`.

### Build errors referencing shared module

Run `make deps` in each service directory. The `replace` directive in each `go.mod` maps shared to `../shared`.

---

## Code Conventions

### Error Handling

- Use `shared/pkg/errors` — `errors.NewNotFound("Series")`, `errors.NewValidation(...)`, `errors.NewConflict(...)`
- **Never fail search** — TMDB and cache errors are always graceful fallbacks

### DDD Layering (series-catalog and user-tracking)

```
internal/
  domain/         # Entities, value objects, aggregates
  application/    # Use cases, orchestration
  ports/          # Interfaces (repository, external clients)
  infrastructure/ # DynamoDB repos, TMDB client, lambda clients
```

`experience-bff` and `recommendation` are simpler — they have `handlers/`, `clients/` directly under `internal/`.

### DynamoDB Schema (series-catalog)

```go
type seriesRecord struct {
    PK     string `dynamodbav:"PK"`     // "SERIES#<id>"
    SK     string `dynamodbav:"SK"`     // "META#<id>"
    GSI1PK string `dynamodbav:"GSI1PK"` // "GENRE#<genre>"
    GSI1SK string `dynamodbav:"GSI1SK"` // seriesId
    GSI2PK string `dynamodbav:"GSI2PK"` // "TITLE"
    GSI2SK string `dynamodbav:"GSI2SK"` // title (lowercase)
}
```

### Imports

All services import shared as `github.com/lorebase/lorebase-backend/shared/pkg/<pkg>`. Cross-service imports don't exist — services communicate via HTTP/Lambda invocation only.

---

## Testing

```bash
make test              # go test -v ./... in each service
make test-coverage     # with coverage HTML

make test/series-catalog    # test a single service from root
make test/shared
```

Integration tests require DynamoDB local on port 8000 (skipped if unavailable).

---

## Useful Commands

```bash
# Root-level
make build              # Build all services
make test               # Test all modules
make deps               # Install deps in all modules

# DynamoDB local (from series-catalog/)
make dynamo-up          # Start container with persistent storage
make dynamo-create-table
make dynamo-list        # Scan all items
make dynamo-count
make dynamo-describe
make dynamo-clean-data  # Nuke persisted data

# Rebuild and restart
make build && make start-local  # in the service directory
```

---

## Adding a Feature

1. **Domain layer** (`internal/domain/`): Entities, value objects
2. **Application layer** (`internal/application/`): Use cases
3. **Ports** (`internal/ports/`): Interfaces
4. **Infrastructure** (`internal/infrastructure/`): Implementations
5. **Handler** (`cmd/api/main.go` or `internal/handlers/`): Routing
6. **Tests**: Unit tests for domain + application, integration tests for infrastructure

Follow `series-catalog` as the reference implementation.
