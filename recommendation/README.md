# Recommendation Service - Local Testing

This service provides personalized series recommendations using SAM CLI for local testing.

## Prerequisites

- [AWS SAM CLI](https://docs.aws.amazon.com/serverless-application-model/latest/developerguide/install-sam-cli.html)
- [Go 1.21+](https://golang.org/doc/install)
- [Docker](https://docs.docker.com/get-docker/) (for local Lambda runtime)

## Setup

1. Copy the environment variables template:
   ```bash
   cp env.json.example env.json
   ```

2. (Optional) Edit `env.json` for custom configuration:
   ```json
   {
     "RecommendationApi": {
       "AWS_REGION": "us-east-1",
       "USER_TRACKING_URL": "http://host.docker.internal:3001"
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

This starts the API on http://localhost:3002

### Test the Local API
```bash
make test-local
```

Or manually with curl:

```bash
# Get next recommendation (requires x-user-id header)
curl -H "x-user-id: test-user" http://localhost:3002/recommendation/next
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
| `make clean` | Clean build artifacts |

## API Endpoints

| Method | Path | Description |
|--------|------|-------------|
| GET | /recommendation/next | Get next series recommendation |

Requires the `x-user-id` header for local testing (simulates Cognito authorizer).

## Project Structure

```
recommendation/
├── cmd/api/           # Lambda entry point
├── internal/          # Internal packages
│   ├── clients/       # Service clients
│   └── handlers/      # HTTP handlers
├── bin/               # Build output
├── template.yaml      # SAM template
├── samconfig.toml     # SAM configuration
├── Makefile           # Build commands
├── env.json           # Local env vars (not in git)
└── env.json.example   # Env vars template
```

## Multi-Service Testing

To test with user-tracking integration:
1. Start user-tracking first: `cd ../user-tracking && make start-local`
2. Start recommendation: `make start-local`
3. The USER_TRACKING_URL uses Docker host networking

## Troubleshooting

### SAM CLI not found
Install SAM CLI following the [official guide](https://docs.aws.amazon.com/serverless-application-model/latest/developerguide/install-sam-cli.html)

### Docker not running
SAM CLI requires Docker to be running for the local Lambda runtime.

### Connection refused to user-tracking
Ensure user-tracking is running and using the correct port (3001).

## Deployment

To deploy to AWS (requires AWS credentials):
```bash
sam build
sam deploy --guided
```
