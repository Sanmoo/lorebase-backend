# Series Catalog Service - Local Testing

This service provides series search and catalog management using SAM CLI for local testing.

## Prerequisites

- [AWS SAM CLI](https://docs.aws.amazon.com/serverless-application-model/latest/developerguide/install-sam-cli.html)
- [Go 1.21+](https://golang.org/doc/install)
- [Docker](https://docs.docker.com/get-docker/) (for local Lambda runtime)
- TMDB API Key ([Get one here](https://www.themoviedb.org/settings/api))

## Setup

1. Copy the environment variables template:
   ```bash
   cp env.json.example env.json
   ```

2. Edit `env.json` and add your TMDB API key:
   ```json
   {
     "SeriesCatalogApi": {
       "TABLE_NAME": "series-catalog-local",
       "TMDB_API_KEY": "your-actual-tmdb-api-key",
       "AWS_REGION": "us-east-1"
     }
   }
   ```

## Local Development Commands

### Build the Service
```bash
make build-local
```

### Start Local API Gateway
```bash
make start-local
```

This starts the API on http://localhost:3000

### Test the Local API
```bash
make test-local
```

Or manually with curl:

```bash
# Health check
curl http://localhost:3000/health

# Search series
curl "http://localhost:3000/search?q=breaking+bad"

# Create series from TMDB
curl -X POST http://localhost:3000/series \
  -H "Content-Type: application/json" \
  -d '{"tmdbId": 1396}'
```

## Available Make Targets

| Target | Description |
|--------|-------------|
| `make build` | Build for deployment |
| `make build-local` | Build for local testing |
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
| GET | /health | Health check |
| GET | /search?q={query} | Search series on TMDB |
| POST | /series | Create series from TMDB ID |

## Project Structure

```
series-catalog/
├── cmd/api/           # Lambda entry point
├── internal/          # Internal packages
│   ├── application/   # Use cases
│   ├── domain/        # Domain models
│   └── infrastructure/# Repositories & clients
├── bin/               # Build output
├── template.yaml      # SAM template
├── samconfig.toml     # SAM configuration
├── Makefile           # Build commands
├── env.json           # Local env vars (not in git)
└── env.json.example   # Env vars template
```

## Troubleshooting

### SAM CLI not found
Install SAM CLI following the [official guide](https://docs.aws.amazon.com/serverless-application-model/latest/developerguide/install-sam-cli.html)

### Docker not running
SAM CLI requires Docker to be running for the local Lambda runtime.

### Permission errors on build
Ensure you have execute permissions:
```bash
chmod +x bin/bootstrap
```

### TMDB API errors
Verify your TMDB_API_KEY is correctly set in `env.json`.

## Deployment

To deploy to AWS (requires AWS credentials):
```bash
sam build
sam deploy --guided
```
