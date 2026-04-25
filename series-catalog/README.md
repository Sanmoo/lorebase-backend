# Series Catalog Service - Local Testing

This service provides series search and catalog management using SAM CLI for local testing.

## Prerequisites

- [AWS SAM CLI](https://docs.aws.amazon.com/serverless-application-model/latest/developerguide/install-sam-cli.html)
- [Go 1.26.1+](https://golang.org/doc/install)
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
       "AWS_REGION": "us-east-1",
       "DYNAMODB_ENDPOINT": "http://172.17.0.1:8000"
     }
   }
   ```

   **TMDB API Key formats:**
   - **v3 API Key**: A 32-character hex string (e.g., `1a2b3c4d5e6f7g8h9i0j1k2l3m4n5o6p`)
   - **v4 Access Token**: A JWT token starting with `eyJ` (longer string)

   The code auto-detects the format and uses the appropriate authentication method.

3. (Optional) Start local DynamoDB with persistent storage:
   ```bash
   make dynamo-up        # Start container with volume mount
   make dynamo-create-table  # Create table with GSIs
   ```
   Data persists between container restarts in `.dynamodb-data/`.

## Local Development Commands

### Build the Service
```bash
make build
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
| `make build` | Build for local testing |
| `make start-local` | Start local API Gateway |
| `make start-local-debug` | Start with debug support |
| `make test-local` | Run local API tests |
| `make test` | Run unit tests |
| `make test-coverage` | Run tests with coverage |
| `make validate-template` | Validate SAM template |
| `make invoke-local` | Invoke function locally |
| `make dynamo-up` | Start local DynamoDB (with persistent storage) |
| `make dynamo-down` | Stop local DynamoDB |
| `make dynamo-create-table` | Create DynamoDB table with GSIs |
| `make dynamo-delete-table` | Delete DynamoDB table |
| `make dynamo-list` | List all items in table |
| `make dynamo-count` | Count items in table |
| `make dynamo-describe` | Describe table schema |
| `make dynamo-clean-data` | Remove persisted DynamoDB data |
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
Verify your TMDB_API_KEY is correctly set in `env.json`. The key can be either:
- A v3 API Key (32-character hex string)
- A v4 Access Token (JWT starting with `eyJ`)

### DynamoDB data lost after restart
The DynamoDB local container now uses persistent storage via Docker volume mount. Data is stored in `.dynamodb-data/` directory. If data is still lost:
1. Ensure you used `make dynamo-up` (not manual `docker run`)
2. Check that `.dynamodb-data/` directory exists and has write permissions
3. To start completely fresh: `make dynamo-down && make dynamo-clean-data`

### ResourceNotFoundException on search
The DynamoDB table doesn't exist. Run:
```bash
make dynamo-create-table
```

### "Cannot do operations on a non-existent table"
Either DynamoDB local is not running (`make dynamo-up`) or the table wasn't created (`make dynamo-create-table`).

## Deployment

To deploy to AWS (requires AWS credentials):
```bash
sam build
sam deploy --guided
```
