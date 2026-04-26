# AGENTS.md — lorebase-backend

Agent-focused guide for developing, debugging, and extending the lorebase backend.

---

## Quick Start (Local Development)

```bash
# 1. Start DynamoDB local (with persistent storage)
cd series-catalog && make dynamo-up && make dynamo-create-table

# 2. Start all services (in separate terminals or background)
cd series-catalog      && make start-local  # port 3000
cd user-tracking       && make start-local  # port 3001
cd recommendation      && make start-local  # port 3002
cd experience-bff      && make start-local  # port 3003

# 3. Test
TOKEN=$(cd scripts/dev-auth && go run generate-token.go test-user-123)
curl "http://localhost:3003/series?q=stranger+things" -H "Authorization: Bearer $TOKEN"
```

**Prerequisites:** Go 1.26.1+, Docker, SAM CLI, AWS CLI (with dummy credentials for local).

---

## Architecture Decisions

### Service Ports

| Service | Port | Purpose |
|---------|------|---------|
| series-catalog | 3000 | Search, cache, TMDB integration |
| user-tracking | 3001 | User series tracking, ratings |
| recommendation | 3002 | Personalized recommendations |
| experience-bff | 3003 | Aggregator, client-facing API |

### DynamoDB Local

- **Container:** `dynamodb-local` with volume mount to `.dynamodb-data/`
- **Persistence:** Data survives container restarts
- **Endpoint:** `http://localhost:8000` (host) → `http://172.17.0.1:8000` (from Docker containers)
- **Table schema:** PK (HASH) + SK (RANGE) + GSI1 (`genre-index`) + GSI2 (`title-index`)

### TMDB Authentication

The app auto-detects TMDB key format:
- **v3 API Key** (32-char hex): Passed as `api_key` query parameter
- **v4 Access Token** (JWT starting with `eyJ`): Passed as `Authorization: Bearer <token>` header

### Lambda Client (BFF → Services)

`shared/pkg/aws/lambda_client.go` uses direct Lambda SDK invocation (`lambda.Invoke`) in AWS, or plain HTTP in local development. Auto-detects the environment via the `AWS_LAMBDA_FUNCTION_NAME` env var — when running in Lambda, it calls the target function via the SDK; when running locally (SAM), it makes plain HTTP calls to `_LOCAL_URL` endpoints without SigV4 signing.

### Series Catalog Cache Behavior

- **Search:** Queries DynamoDB cache first → falls back to TMDB → **auto-persists TMDB results as partial records** (`TotalSeasons = 1` placeholder)
- **Create (POST /series):** Fetches full details from TMDB → updates existing partial record or creates new
- **Deduplication:** Uses TMDB ID as consistent key across cache and TMDB results

---

## Common Debugging

### `ResourceNotFoundException: Cannot do operations on a non-existent table`

**Cause:** DynamoDB local table doesn't exist.
**Fix:**
```bash
cd series-catalog
make dynamo-up
make dynamo-create-table
```

### `Invalid API key: You must be granted a valid key` (TMDB)

**Cause:** Wrong key format or using v4 token as v3 key.
**Fix:** Check your `TMDB_API_KEY` in `env.json`. The app auto-detects format, but verify:
- v3 key: 32 hex chars (e.g., `5dc81b166cbaff9340fc9d01bef7343f`)
- v4 token: JWT starting with `eyJ` (much longer)

### Search returns empty results but no error

**Cause 1:** DynamoDB query failed silently (fallback to TMDB also failed).
**Check:** `make dynamo-list` — if table exists but is empty, TMDB fallback may have failed.

**Cause 2:** SAM local not passing `DYNAMODB_ENDPOINT` to Lambda.
**Check:** `template.yaml` must declare `DYNAMODB_ENDPOINT` in `Environment.Variables`.

### DynamoDB data lost after container restart

**Cause:** Used old `make dynamo-up` without volume mount.
**Fix:** Current `make dynamo-up` uses `-v $(PWD)/.dynamodb-data:/home/dynamodblocal/data`. If data is still lost, check `.dynamodb-data/` exists.

### `Connection refused` from BFF to series-catalog

**Cause:** Docker containers can't reach host services via `localhost`.
**Fix:** In `env.json`, use `http://172.17.0.1:PORT` (Linux) or `http://host.docker.internal:PORT` (Mac/Windows).

---

## Code Conventions

### Error Handling

- **Domain errors:** Use `shared/pkg/errors` (`DomainError`, `NotFoundError`, etc.)
- **Use case errors:** Return to caller unless explicitly non-fatal (e.g., cache fallback)
- **Never fail search:** TMDB and cache errors are always graceful fallbacks

### DynamoDB Schema

```go
type seriesRecord struct {
    PK          string `dynamodbav:"PK"`          // "SERIES#<id>"
    SK          string `dynamodbav:"SK"`          // "META#<id>"
    SeriesId    string `dynamodbav:"seriesId"`
    Title       string `dynamodbav:"title"`
    // ... other fields
    GSI1PK      string `dynamodbav:"GSI1PK"`      // "GENRE#<genre>"
    GSI1SK      string `dynamodbav:"GSI1SK"`      // seriesId
    GSI2PK      string `dynamodbav:"GSI2PK"`      // "TITLE"
    GSI2SK      string `dynamodbav:"GSI2SK"`      // title
}
```

### Testing

- Unit tests: `go test ./...` in each service directory
- Integration tests: Require DynamoDB local on port 8000 (skipped if unavailable)
- Local API tests: Use `curl` against running SAM local instances

---

## File Structure

```
lorebase-backend/
├── series-catalog/         # Search, TMDB integration, DynamoDB cache
│   ├── internal/application/search_series.go   # Cache-first search + auto-persist
│   ├── internal/application/create_series.go   # Full enrichment from TMDB
│   ├── internal/infrastructure/series_repository.go  # DynamoDB GSI queries
│   ├── internal/infrastructure/tmdb_client.go        # v3/v4 auth auto-detection
│   ├── Makefile            # Includes dynamo-* targets
│   └── env.json.example    # Reference for local config
├── experience-bff/         # Aggregator, routes to domain services
│   ├── internal/clients/   # LambdaClient-based service clients
│   └── internal/handlers/  # HTTP handlers
├── user-tracking/          # Tracking, ratings, progress
├── recommendation/         # Recommendation engine
├── shared/                 # Cross-service packages
│   ├── pkg/aws/lambda_client.go   # V4-signed HTTP requests
│   ├── pkg/errors/errors.go       # Domain error types
│   └── pkg/http/response.go       # Standard response format
└── terraform/              # Global infrastructure (workspaces, monitoring)
```

---

## Useful Commands

```bash
# DynamoDB local management
cd series-catalog
make dynamo-up              # Start with persistence
make dynamo-create-table    # Create table + GSIs
make dynamo-list            # View all items
make dynamo-count           # Count items
make dynamo-describe        # Table schema
make dynamo-clean-data      # Nuke persisted data

# Rebuild and restart a service
cd series-catalog && make build
# Then restart SAM local (Ctrl+C, then make start-local)

# Test full flow
TOKEN=$(cd scripts/dev-auth && go run generate-token.go test-user-123)
curl "http://localhost:3003/series?q=stranger+things" -H "Authorization: Bearer $TOKEN"
curl -X POST "http://localhost:3000/series" -H "Content-Type: application/json" -d '{"tmdbId":66732}'
make dynamo-list  # Verify cache
```

---

## Adding a New Feature

1. **Domain layer** (`internal/domain/`): Entities, value objects, validation
2. **Application layer** (`internal/application/`): Use cases, orchestration
3. **Infrastructure layer** (`internal/infrastructure/`): Repositories, external clients
4. **Ports** (`internal/ports/`): Interfaces for dependency injection
5. **Handler** (`cmd/api/main.go` or `internal/handlers/`): HTTP routing
6. **Tests**: Unit tests for domain + application, integration tests for infrastructure

Follow existing patterns in `series-catalog` as the reference implementation.
