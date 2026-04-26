# Experience BFF Service - Local Testing

This Backend-for-Frontend service aggregates data from other services using SAM CLI for local testing.

## Prerequisites

- [AWS SAM CLI](https://docs.aws.amazon.com/serverless-application-model/latest/developerguide/install-sam-cli.html)
- [Go 1.26.1+](https://golang.org/doc/install)
- [Docker](https://docs.docker.com/get-docker/) (for local Lambda runtime)
- Running backend services (series-catalog, user-tracking, recommendation)
- Local DynamoDB running (for series-catalog cache)

## Setup

1. Copy the environment variables template:
   ```bash
   cp env.json.example env.json
   ```

2. (Optional) Edit `env.json` for custom configuration:
   ```json
   {
     "ExperienceBffApi": {
       "AWS_REGION": "us-east-1",
        "SERIES_CATALOG_LOCAL_URL": "http://localhost:3000",
        "USER_TRACKING_LOCAL_URL": "http://localhost:3001",
        "RECOMMENDATION_LOCAL_URL": "http://localhost:3002"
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

This starts the API on http://localhost:3003

### Test the Local API
```bash
make test-local
```

Or manually with curl:

```bash
# Generate a local dev JWT token
TOKEN=$(cd ../scripts/dev-auth && go run generate-token.go test-user)

# Dashboard (aggregates tracking + recommendations)
curl -H "Authorization: Bearer $TOKEN" http://localhost:3003/dashboard

# Search series
curl -H "Authorization: Bearer $TOKEN" "http://localhost:3003/series?q=breaking+bad"

# List tracking
curl -H "Authorization: Bearer $TOKEN" http://localhost:3003/tracking

# Start tracking
curl -X POST http://localhost:3003/tracking \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"seriesId": "12345", "status": "watching"}'

# Get recommendation
curl -H "Authorization: Bearer $TOKEN" http://localhost:3003/recommendation/next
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
| `make start-all-bg` | Start all services |
| `make stop-all` | Stop all services |
| `make clean` | Clean build artifacts |

## API Endpoints

| Method | Path | Description |
|--------|------|-------------|
| GET | /dashboard | User dashboard with tracking & recommendations |
| GET | /series?q={query} | Search series |
| GET | /series/{id} | Get series details |
| GET | /tracking | List user's tracked series |
| POST | /tracking | Start tracking |
| PUT | /tracking/{id} | Update tracking |
| DELETE | /tracking/{id} | Delete tracking |
| GET | /recommendation/next | Get recommendation |

All endpoints require an `Authorization: Bearer <token>` header for local testing. Generate a token with `cd ../scripts/dev-auth && go run generate-token.go <user-id>`.

## Project Structure

```
experience-bff/
├── cmd/api/           # Lambda entry point
├── internal/          # Internal packages
│   ├── aggregator/    # Data aggregation logic
│   ├── clients/       # Service clients
│   ├── handlers/      # HTTP handlers
│   └── middleware/    # Auth middleware
├── bin/               # Build output
├── template.yaml      # SAM template
├── samconfig.toml     # SAM configuration
├── Makefile           # Build commands
├── env.json           # Local env vars (not in git)
└── env.json.example   # Env vars template
```

## Multi-Service Testing

### Option 1: Start all services manually
```bash
# Terminal 1
cd ../series-catalog && make start-local

# Terminal 2
cd ../user-tracking && make start-local

# Terminal 3
cd ../recommendation && make start-local

# Terminal 4
cd ../experience-bff && make start-local
```

### Option 2: Use background mode (experimental)
```bash
cd ../experience-bff
make start-all-bg
```

### Stop all services
```bash
make stop-all
```

## Service Port Mapping

| Service | Port |
|---------|------|
| series-catalog | 3000 |
| user-tracking | 3001 |
| recommendation | 3002 |
| experience-bff | 3003 |

## Troubleshooting

### SAM CLI not found
Install SAM CLI following the [official guide](https://docs.aws.amazon.com/serverless-application-model/latest/developerguide/install-sam-cli.html)

### Docker not running
SAM CLI requires Docker to be running for the local Lambda runtime.

### Connection refused to backend services
Ensure all dependent services are running on their correct ports before starting experience-bff.

### Docker networking issues (Linux)
On Linux, Docker doesn't support `host.docker.internal` by default. The Makefile uses `--docker-network host` flag to allow containers to access services running on the host machine via `localhost`.

If you're on Mac/Windows with Docker Desktop, you can optionally revert to `host.docker.internal`:
1. Update `env.json` to use `http://host.docker.internal:PORT` instead of `http://localhost:PORT`
2. Remove `--docker-network host` from the Makefile commands

## Deployment

To deploy to AWS (requires AWS credentials):
```bash
sam build
sam deploy --guided
```
