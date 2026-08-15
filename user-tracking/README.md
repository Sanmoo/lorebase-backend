# User Tracking Service - Local Testing

This service manages user series tracking and ratings using SAM CLI for local testing.

## Prerequisites

- [AWS SAM CLI](https://docs.aws.amazon.com/serverless-application-model/latest/developerguide/install-sam-cli.html)
- [Go 1.26.1+](https://golang.org/doc/install)
- [Docker](https://docs.docker.com/get-docker/) (for local Lambda runtime)

## Setup

1. Copy the environment variables template:

   ```bash
   cp env.json.example env.json
   ```

2. (Optional) Edit `env.json` for custom configuration:

   ```json
   {
     "UserTrackingApi": {
       "TABLE_NAME": "user-tracking-local",
       "AWS_REGION": "us-east-1",
        "SERIES_CATALOG_LOCAL_URL": "http://host.docker.internal:3000"
     }
   }
   ```

## Local Development Commands

### Build the Service

```bash
make build
```

### Start Local API Gateway

```bash
make start-local
```

This starts the API on <http://localhost:3001>

### Test the Local API

```bash
make test-local
```

Or manually with curl:

```bash
# Requires a valid Cognito ID token
curl -H "Authorization: Bearer <cognito-id-token>" http://localhost:3001/tracking

# Start tracking a series
curl -X POST http://localhost:3001/tracking \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"seriesId": "12345", "status": "watching"}'

# Update progress
curl -X PUT http://localhost:3001/tracking/12345 \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"status": "completed", "seriesRating": 5}'

# Delete tracking
curl -X DELETE http://localhost:3001/tracking/12345 \
  -H "Authorization: Bearer $TOKEN"
```

## Available Make Targets

| Target | Description |
|--------|-------------|
| `make build` | Build for deployment |
| `make build` | Build for local testing |
| `make start-local` | Start local API Gateway |
| `make start-local-debug` | Start with debug support |
| `make test-local` | Run local API tests |
| `make test` | Run unit tests |
| `make test-coverage` | Run tests with coverage |
| `make validate-template` | Validate SAM template |
| `make invoke-local` | Invoke function locally |
| `make dynamo-up` | Start local DynamoDB |
| `make dynamo-down` | Stop local DynamoDB |
| `make clean` | Clean build artifacts |

## API Endpoints

| Method | Path | Description |
|--------|------|-------------|
| GET | /tracking | List user's tracked series |
| GET | /tracking/{seriesId} | Get tracking for specific series |
| POST | /tracking | Start tracking a series |
| PUT | /tracking/{seriesId} | Update tracking progress |
| DELETE | /tracking/{seriesId} | Remove tracking |

All endpoints require an `Authorization: Bearer <token>` header with a valid Cognito ID token.

## Project Structure

```
user-tracking/
├── cmd/api/           # Lambda entry point
├── internal/          # Internal packages
│   ├── application/   # Use cases
│   ├── domain/        # Domain models
│   ├── infrastructure/# Repositories & clients
│   └── ports/         # Interfaces
├── bin/               # Build output
├── template.yaml      # SAM template
├── samconfig.toml     # SAM configuration
├── Makefile           # Build commands
├── env.json           # Local env vars (not in git)
└── env.json.example   # Env vars template
```

## Multi-Service Testing

To test with series-catalog integration:

1. Start series-catalog first: `cd ../series-catalog && make start-local`
2. Start user-tracking: `make start-local`
3. The SERIES_CATALOG_LOCAL_URL uses Docker host networking

## Troubleshooting

### SAM CLI not found

Install SAM CLI following the [official guide](https://docs.aws.amazon.com/serverless-application-model/latest/developerguide/install-sam-cli.html)

### Docker not running

SAM CLI requires Docker to be running for the local Lambda runtime.

### Connection refused to series-catalog

Ensure series-catalog is running and using the correct port (3000).

## Deployment

To deploy to AWS (requires AWS credentials):

```bash
sam build
sam deploy --guided
```

### Migrate legacy tracking keys

Records created before media-type-aware keys use `TRACKING#<mediaId>`. The
migration copies legacy-only records to `TRACKING#<mediaType>#<mediaId>` and
removes the old key transactionally. When both keys exist, it keeps the most
recent record (preferring the canonical key on a tie).

Run a dry run first, then repeat without `DRY_RUN`:

```bash
AWS_PROFILE=<profile> AWS_REGION=us-east-1 \
TABLE_NAME=user-tracking-dev DRY_RUN=1 make migrate-legacy-keys

AWS_PROFILE=<profile> AWS_REGION=us-east-1 \
TABLE_NAME=user-tracking-dev make migrate-legacy-keys
```

Take a DynamoDB backup before the write and run one environment at a time.
