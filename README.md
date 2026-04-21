# lorebase Backend

[![Go Version](https://img.shields.io/badge/go-1.26.1-blue.svg)](https://golang.org/)
[![AWS Lambda](https://img.shields.io/badge/AWS-Lambda-orange.svg)](https://aws.amazon.com/lambda/)
[![Terraform](https://img.shields.io/badge/Terraform-1.5+-purple.svg)](https://www.terraform.io/)

## Overview

**lorebase** is a TV series tracking and recommendation platform that helps users discover, track, and rate their favorite TV series. The backend is built using a Domain-Driven Design (DDD) approach with AWS serverless architecture.

### MVP Features

- **Series Catalog**: Search and browse TV series with TMDB integration
- **User Tracking**: Track series status (Want to Watch, Watching, Completed, Dropped)
- **Ratings & Reviews**: Rate series and individual seasons, write reviews
- **Recommendations**: AI-powered personalized series recommendations
- **Dashboard**: Aggregated view of user's tracking across all statuses

### Architecture Overview

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                              AWS Cloud                                        │
│                                                                              │
│  ┌──────────────────────────────────────────────────────────────────────┐   │
│  │                        API Gateway (HTTP API)                        │   │
│  │                         experience-bff-api                           │   │
│  └───────────────────────────────┬──────────────────────────────────────────┘   │
│                                  │                                          │
│  ┌───────────────────────────────▼──────────────────────────────────────────┐   │
│  │                     Experience BFF (Lambda)                            │   │
│  │              ┌─────────────────────────────────────┐                   │   │
│  │              │  • JWT Authentication (Cognito)   │                   │   │
│  │              │  • Request Aggregation              │                   │   │
│  │              │  • API Gateway Integration          │                   │   │
│  │              └──────────────────┬──────────────────┘                   │   │
│  └─────────────────────────────────┼──────────────────────────────────────┘   │
│                                    │                                         │
│     ┌──────────────┬───────────────┼───────────────┬──────────────┐          │
│     │              │               │               │              │          │
│     ▼              ▼               ▼               ▼              ▼          │
│  ┌──────┐    ┌────────┐    ┌────────────┐  ┌──────────┐  ┌──────────┐       │
│  │/dash-│    │/series │    │  /tracking │  │/recom-   │  │  Auth    │       │
│  │board  │    │(search)│    │ (CRUD)   │  │mendation │  │(Cognito) │       │
│  └────┬──┘    └───┬────┘    └─────┬──────┘  └────┬─────┘  └────┬─────┘       │
│       │           │               │               │             │            │
│       └───────────┴───────┬───────┴───────────────┘             │            │
│                           │                                     │            │
│                           ▼                                     │            │
│  ┌──────────────────────────────────────────────────────────────┐         │
│  │                    Lambda-to-Lambda Invocation                 │         │
│  │                   (AWS Signature V4 Signed Requests)             │         │
│  └──────────────────────┬─────────────────┬─────────────────────┘         │
│                         │                 │                                 │
│            ┌────────────┴────────┐ ┌──────┴────────┐                       │
│            ▼                     ▼ ▼             │                       │
│  ┌─────────────────────┐  ┌─────────────────────┐                       │
│  │  Series Catalog     │  │  User Tracking      │                       │
│  │     Context         │  │     Context         │                       │
│  │  ┌───────────────┐  │  │  ┌───────────────┐  │                       │
│  │  │ /search       │  │  │  │ /tracking     │  │                       │
│  │  │ /series/{id}  │  │  │  │ GET/POST/PUT/ │  │                       │
│  │  └───────────────┘  │  │  │ DELETE        │  │                       │
│  │                     │  │  └───────────────┘  │                       │
│  │  DDD Architecture:  │  │  DDD Architecture:  │                       │
│  │  • Domain Layer     │  │  • Aggregate Root   │                       │
│  │  • Application Layer│  │  • Value Objects    │                       │
│  │  • Infrastructure   │  │  • Domain Events    │                       │
│  │                     │  │                     │                       │
│  │  Data: DynamoDB     │  │  Data: DynamoDB     │                       │
│  │  External: TMDB API │  │  External: Series   │                       │
│  └─────────────────────┘  │        Catalog      │                       │
│                           └─────────────────────┘                       │
│                                    │                                     │
│                                    ▼                                     │
│                           ┌─────────────────┐                           │
│                           │ Recommendation  │                           │
│                           │    Context      │                           │
│                           │  ┌───────────┐  │                           │
│                           │  │ /next     │  │                           │
│                           │  └───────────┘  │                           │
│                           └─────────────────┘                           │
└─────────────────────────────────────────────────────────────────────────────┘
```

## Tech Stack

| Layer | Technology | Purpose |
|-------|-----------|---------|
| **Runtime** | Go 1.26.1 | Primary language |
| **Compute** | AWS Lambda (provided.al2) | Serverless functions |
| **API Gateway** | API Gateway HTTP API | REST API endpoints |
| **Database** | Amazon DynamoDB | NoSQL data storage |
| **Authentication** | Amazon Cognito | JWT-based auth |
| **Infrastructure** | Terraform | IaC deployment |
| **External API** | TMDB API | Series metadata |
| **Testing** | Go test + Selfie | Snapshot testing |

## Quick Start

### Prerequisites

- [Go 1.26+](https://golang.org/dl/)
- [AWS CLI v2](https://docs.aws.amazon.com/cli/latest/userguide/install-cliv2.html)
- [Terraform 1.5+](https://www.terraform.io/downloads.html)
- [SAM CLI](https://docs.aws.amazon.com/serverless-application-model/latest/developerguide/serverless-sam-cli-install.html) (for local testing)
- [Docker](https://docs.docker.com/get-docker/) (for local DynamoDB and Lambda runtime)
- TMDB API Key (get from [themoviedb.org](https://www.themoviedb.org/settings/api))

### Installation

1. **Clone the repository**
   ```bash
   git clone https://github.com/lorebase/lorebase-backend.git
   cd lorebase-backend
   ```

2. **Configure AWS credentials**
   ```bash
   aws configure
   # Enter your AWS Access Key ID, Secret Access Key, and default region
   ```

3. **Set up environment variables**
   ```bash
   export AWS_REGION=us-east-1
   export TMDB_API_KEY=your_tmdb_api_key_here
   ```

4. **Build all Lambda functions** (with CGO disabled for Lambda compatibility)
   ```bash
   # Build series-catalog
   cd series-catalog
   GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/bootstrap ./cmd/api
   cd ..

   # Build user-tracking
   cd user-tracking
   GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/bootstrap ./cmd/api
   cd ..

   # Build recommendation
   cd recommendation
   GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/bootstrap ./cmd/api
   cd ..

   # Build experience-bff
   cd experience-bff
   GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/bootstrap ./cmd/api
   ```

   Or use Makefiles (recommended):
   ```bash
   cd series-catalog && make build
   cd ../user-tracking && make build
   cd ../recommendation && make build
   cd ../experience-bff && make build
   zip -j bin/bootstrap.zip bin/bootstrap
   cd ..
   ```

## Architecture

### Bounded Contexts

The system is divided into four bounded contexts following Domain-Driven Design principles:

```
┌─────────────────────────────────────────────────────────────────────────┐
│                         Bounded Contexts                                │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                         │
│  ┌──────────────────┐  ┌──────────────────┐  ┌──────────────────┐     │
│  │  Series Catalog  │  │  User Tracking   │  │  Recommendation  │     │
│  │                  │  │                  │  │                  │     │
│  │  Domain: Series  │  │  Domain: User    │  │  Domain: Rec   │     │
│  │  • Entities      │  │  • Aggregates    │  │  • Strategies  │     │
│  │  • Value Objects │  │  • Value Objects │  │  • Algorithms  │     │
│  │  • Repository    │  │  • Repository    │  │  • ML Models   │     │
│  │                  │  │                  │  │                  │     │
│  │  API:            │  │  API:            │  │  API:            │     │
│  │  • /search       │  │  • /tracking     │  │  • /next         │     │
│  │  • /series/{id}  │  │  • CRUD ops      │  │                  │     │
│  │                  │  │                  │  │                  │     │
│  └──────────────────┘  └──────────────────┘  └──────────────────┘     │
│           │                     │                     │               │
│           └─────────────────────┴─────────────────────┘               │
│                                 │                                     │
│                                 ▼                                     │
│                    ┌─────────────────────────┐                        │
│                    │   Experience BFF      │                        │
│                    │   (Aggregator Layer)    │                        │
│                    │                         │                        │
│                    │  • JWT Auth             │                        │
│                    │  • Request Routing      │                        │
│                    │  • Response Aggregation │                        │
│                    │  • Dashboard Builder    │                        │
│                    └─────────────────────────┘                        │
│                                                                         │
└─────────────────────────────────────────────────────────────────────────┘
```

### Communication Patterns

| Pattern | From | To | Mechanism |
|---------|------|-----|-----------|
| Synchronous | Experience BFF | Domain Contexts | Lambda Invocation (Signed) |
| Synchronous | User Tracking | Series Catalog | Lambda Invocation |
| Synchronous | Recommendation | User Tracking | Lambda Invocation |
| External | Series Catalog | TMDB API | HTTPS REST |

### Data Flow

1. **Search Flow**
   ```
   Client → API Gateway → BFF → Series Catalog → TMDB API
                                               ↓
                              DynamoDB (cache) ←┘ (auto-populated)
   ```
   
   Search results from TMDB are automatically persisted to the local DynamoDB cache as partial records (`TotalSeasons = 1` placeholder). Full enrichment happens via `POST /series` with the TMDB ID.

2. **Tracking Flow**
   ```
   Client → API Gateway → BFF → User Tracking → DynamoDB
                                      ↓
                              Series Catalog (validate)
   ```

3. **Dashboard Flow** (Aggregation)
   ```
   Client → API Gateway → BFF ──┬──→ User Tracking ──┐
                                │   (get tracking)   │
                                └──→ Series Catalog ─┴──→ Aggregated Response
                                     (get series details)
   ```

4. **Recommendation Flow**
   ```
   Client → API Gateway → BFF → Recommendation ──┬──→ User Tracking
                                               │    (get history)
                                               └──→ Series Catalog
                                                    (get details)
   ```

## API Documentation

### Base URL

```
https://{api-gateway-id}.execute-api.{region}.amazonaws.com
```

### Authentication

All endpoints (except health checks) require a valid JWT token from Cognito:

```bash
# Get token using AWS CLI
aws cognito-idp initiate-auth \
  --auth-flow USER_PASSWORD_AUTH \
  --client-id {COGNITO_CLIENT_ID} \
  --auth-parameters USERNAME={email},PASSWORD={password}

# Use token in requests
curl -H "Authorization: Bearer {id_token}" \
     https://api.lorebase.com/dashboard
```

### Endpoints

#### 1. Dashboard

**GET /dashboard**

Returns aggregated dashboard data with series organized by status.

**Response:**
```json
{
  "watching": {
    "items": [
      {
        "seriesId": "550e8400-e29b-41d4-a716-446655440000",
        "title": "Breaking Bad",
        "posterPath": "/poster.jpg",
        "status": "WATCHING",
        "trackingRating": 9,
        "seasonCount": 5,
        "addedAt": "2026-01-15T10:30:00Z"
      }
    ],
    "total": 1,
    "hasMore": false
  },
  "wantToWatch": { ... },
  "completed": { ... },
  "dropped": { ... },
  "stats": {
    "watchingCount": 1,
    "wantToWatchCount": 5,
    "completedCount": 12,
    "droppedCount": 2,
    "totalTracked": 20
  }
}
```

**Example:**
```bash
curl -H "Authorization: Bearer $TOKEN" \
     https://api.lorebase.com/dashboard
```

#### 2. Series Search

**GET /series?q={query}&limit={limit}**

Search for TV series by title.

**Parameters:**
| Name | Type | Required | Description |
|------|------|----------|-------------|
| q | string | Yes | Search query |
| limit | integer | No | Max results (default: 10, max: 50) |

**Response:**
```json
{
  "items": [
    {
      "seriesId": "550e8400-e29b-41d4-a716-446655440000",
      "title": "Breaking Bad",
      "description": "A high school chemistry teacher...",
      "posterPath": "/poster.jpg",
      "genre": "DRAMA",
      "seasonCount": 5,
      "tmdbId": "1396"
    }
  ],
  "query": "breaking",
  "count": 1
}
```

**Example:**
```bash
curl -H "Authorization: Bearer $TOKEN" \
     "https://api.lorebase.com/series?q=breaking&limit=10"
```

#### 3. Get Series by ID

**GET /series/{id}**

Get detailed information about a specific series.

**Example:**
```bash
curl -H "Authorization: Bearer $TOKEN" \
     https://api.lorebase.com/series/550e8400-e29b-41d4-a716-446655440000
```

#### 4. List Tracking

**GET /tracking?status={status}&page={page}&pageSize={pageSize}**

List all tracked series for the authenticated user.

**Parameters:**
| Name | Type | Required | Description |
|------|------|----------|-------------|
| status | string | No | Filter by status: `WANT_TO_WATCH`, `WATCHING`, `COMPLETED`, `DROPPED` |
| page | integer | No | Page number (default: 1) |
| pageSize | integer | No | Items per page (default: 10) |

**Response:**
```json
{
  "items": [
    {
      "trackingId": "660e8400-e29b-41d4-a716-446655440001",
      "userId": "user123",
      "seriesId": "550e8400-e29b-41d4-a716-446655440000",
      "status": "WATCHING",
      "seriesRating": 9,
      "seriesReview": "Amazing series!",
      "seasonRatings": [
        {
          "seasonNumber": 1,
          "rating": 9,
          "ratedAt": "2026-01-15T10:30:00Z"
        }
      ],
      "addedAt": "2026-01-15T10:30:00Z",
      "lastUpdated": "2026-01-20T14:22:00Z"
    }
  ],
  "totalCount": 1,
  "page": 1,
  "pageSize": 10
}
```

**Example:**
```bash
curl -H "Authorization: Bearer $TOKEN" \
     "https://api.lorebase.com/tracking?status=WATCHING"
```

#### 5. Start Tracking

**POST /tracking**

Add a series to the user's tracking list.

**Request Body:**
```json
{
  "seriesId": "550e8400-e29b-41d4-a716-446655440000",
  "status": "WANT_TO_WATCH"
}
```

**Status Values:**
- `WANT_TO_WATCH` - Plan to watch
- `WATCHING` - Currently watching
- `COMPLETED` - Finished watching
- `DROPPED` - Stopped watching

**Example:**
```bash
curl -X POST \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"seriesId":"550e8400...","status":"WANT_TO_WATCH"}' \
  https://api.lorebase.com/tracking
```

#### 6. Update Tracking

**PUT /tracking/{seriesId}**

Update tracking progress, rating, or review.

**Request Body:**
```json
{
  "status": "COMPLETED",
  "seriesRating": 10,
  "seriesReview": "One of the best series ever!",
  "seasonRatings": [
    {
      "seasonNumber": 1,
      "rating": 9
    },
    {
      "seasonNumber": 2,
      "rating": 10
    }
  ]
}
```

**Example:**
```bash
curl -X PUT \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"status":"COMPLETED","seriesRating":10}' \
  https://api.lorebase.com/tracking/550e8400-e29b-41d4-a716-446655440000
```

#### 7. Delete Tracking

**DELETE /tracking/{seriesId}**

Remove a series from the user's tracking list.

**Example:**
```bash
curl -X DELETE \
  -H "Authorization: Bearer $TOKEN" \
  https://api.lorebase.com/tracking/550e8400-e29b-41d4-a716-446655440000
```

#### 8. Get Recommendation

**GET /recommendation/next**

Get the next series recommendation based on user's tracking history.

**Response:**
```json
{
  "seriesId": "770e8400-e29b-41d4-a716-446655440002",
  "recommendedAt": "2026-04-18T10:00:00Z",
  "reason": "Based on your interest in crime dramas",
  "series": {
    "seriesId": "770e8400-e29b-41d4-a716-446655440002",
    "title": "Better Call Saul",
    "description": "The trials and tribulations of criminal lawyer...",
    "posterPath": "/poster2.jpg",
    "genre": "CRIME",
    "seasonCount": 6
  }
}
```

**Example:**
```bash
curl -H "Authorization: Bearer $TOKEN" \
     https://api.lorebase.com/recommendation/next
```

### Error Responses

All errors follow a consistent format:

```json
{
  "error": {
    "code": "NOT_FOUND",
    "message": "Series not found"
  }
}
```

**Common HTTP Status Codes:**
| Code | Meaning | When |
|------|---------|------|
| 200 | OK | Successful GET/PUT |
| 201 | Created | Successful POST |
| 204 | No Content | Successful DELETE |
| 400 | Bad Request | Invalid input |
| 401 | Unauthorized | Missing/invalid token |
| 404 | Not Found | Resource doesn't exist |
| 409 | Conflict | Resource already exists |
| 500 | Internal Error | Server error |

## Deployment

### Prerequisites

1. AWS account with appropriate permissions
2. Terraform backend configured (optional, for team collaboration)
3. TMDB API key

### Deployment Checklist

- [ ] AWS CLI configured with credentials
- [ ] Terraform installed (1.5+)
- [ ] TMDB_API_KEY environment variable set
- [ ] All Lambda functions built
- [ ] Terraform backend configured (optional)

### Step-by-Step Deployment

#### 1. Deploy Domain Contexts First

**Series Catalog:**
```bash
cd series-catalog/terraform
terraform init
terraform workspace select dev || terraform workspace new dev
terraform plan -var="tmdb_api_key=$TMDB_API_KEY"
terraform apply -var="tmdb_api_key=$TMDB_API_KEY"
cd ../..
```

**User Tracking:**
```bash
cd user-tracking/terraform
terraform init
terraform workspace select dev || terraform workspace new dev
terraform plan -var="series_catalog_url=$(cd ../../series-catalog/terraform && terraform output -raw lambda_function_url)"
terraform apply -var="series_catalog_url=$(cd ../../series-catalog/terraform && terraform output -raw lambda_function_url)"
cd ../..
```

**Recommendation:**
```bash
cd recommendation/terraform
terraform init
terraform workspace select dev || terraform workspace new dev
terraform plan -var="user_tracking_url=$(cd ../../user-tracking/terraform && terraform output -raw lambda_function_url)"
terraform apply -var="user_tracking_url=$(cd ../../user-tracking/terraform && terraform output -raw lambda_function_url)"
cd ../..
```

#### 2. Deploy Experience BFF

```bash
cd experience-bff/terraform
terraform init
terraform workspace select dev || terraform workspace new dev

# Get URLs from domain contexts
SERIES_URL=$(cd ../../series-catalog/terraform && terraform output -raw lambda_function_url)
TRACKING_URL=$(cd ../../user-tracking/terraform && terraform output -raw lambda_function_url)
REC_URL=$(cd ../../recommendation/terraform && terraform output -raw lambda_function_url)

terraform plan \
  -var="series_catalog_url=$SERIES_URL" \
  -var="user_tracking_url=$TRACKING_URL" \
  -var="recommendation_url=$REC_URL"

terraform apply \
  -var="series_catalog_url=$SERIES_URL" \
  -var="user_tracking_url=$TRACKING_URL" \
  -var="recommendation_url=$REC_URL"
```

#### 3. Configure Cognito (First Time Only)

```bash
# Get Cognito outputs
POOL_ID=$(terraform output -raw cognito_user_pool_id)
CLIENT_ID=$(terraform output -raw cognito_user_pool_client_id)

# Create a test user
aws cognito-idp sign-up \
  --client-id $CLIENT_ID \
  --username test@example.com \
  --password TestPassword123!

# Confirm user
aws cognito-idp admin-confirm-sign-up \
  --user-pool-id $POOL_ID \
  --username test@example.com
```

#### 4. Verify Deployment

```bash
# Get API Gateway URL
API_URL=$(terraform output -raw api_gateway_url)
echo "API URL: $API_URL"

# Test search endpoint
curl "https://$API_URL/series?q=breaking"
```

### Environment Workspaces

The project supports multiple environments using Terraform workspaces:

```bash
# Create production workspace
cd experience-bff/terraform
terraform workspace new prod

# Deploy to production
terraform apply -var="environment=prod"
```

## Development

### Running Tests

```bash
# Run all unit tests
cd series-catalog
go test ./...

cd ../user-tracking
go test ./...

cd ../recommendation
go test ./...

cd ../experience-bff
go test ./...

# Run with coverage
go test -cover ./...

# Run specific test
go test -run TestSearchSeries ./internal/application/...
```

### Local Development with SAM CLI

#### Prerequisites

1. **Install SAM CLI**: https://docs.aws.amazon.com/serverless-application-model/latest/developerguide/install-sam-cli.html
2. **Install Docker**: Required for Lambda runtime containers
3. **AWS Credentials**: Set up fake credentials for local testing:
   ```bash
   export AWS_ACCESS_KEY_ID=AKIAIOSFODNN7EXAMPLE
   export AWS_SECRET_ACCESS_KEY=wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY
   export AWS_DEFAULT_REGION=us-east-1
   ```

#### Building for Local Testing

**IMPORTANT**: Build with `CGO_ENABLED=0` to create standalone binaries compatible with Lambda containers:

```bash
# Build each service
cd series-catalog
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o bin/bootstrap ./cmd/api

cd ../user-tracking
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o bin/bootstrap ./cmd/api

cd ../recommendation
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o bin/bootstrap ./cmd/api

cd ../experience-bff
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o bin/bootstrap ./cmd/api
```

Or use the Makefiles (recommended):
```bash
cd series-catalog && make build
cd user-tracking && make build
cd recommendation && make build
cd experience-bff && make build
```

#### Starting Services Locally

Each service runs on a different port. Start them in separate terminals:

**Terminal 1 - Series Catalog (Port 3000):**
```bash
cd series-catalog
export AWS_ACCESS_KEY_ID=AKIAIOSFODNN7EXAMPLE
export AWS_SECRET_ACCESS_KEY=wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY
sam local start-api --env-vars env.json --port 3000
```

**Terminal 2 - User Tracking (Port 3001):**
```bash
cd user-tracking
export AWS_ACCESS_KEY_ID=AKIAIOSFODNN7EXAMPLE
export AWS_SECRET_ACCESS_KEY=wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY
sam local start-api --env-vars env.json --port 3001
```

**Terminal 3 - Recommendation (Port 3002):**
```bash
cd recommendation
export AWS_ACCESS_KEY_ID=AKIAIOSFODNN7EXAMPLE
export AWS_SECRET_ACCESS_KEY=wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY
sam local start-api --env-vars env.json --port 3002
```

**Terminal 4 - Experience BFF (Port 3003):**
```bash
cd experience-bff
export AWS_ACCESS_KEY_ID=AKIAIOSFODNN7EXAMPLE
export AWS_SECRET_ACCESS_KEY=wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY
sam local start-api --env-vars env.json --port 3003
```

#### Testing the API

Use `x-user-id` header for local development (bypasses JWT authentication):

```bash
# Dashboard (aggregated view)
curl http://localhost:3003/dashboard \
  -H "x-user-id: test-user-123"

# Search series
curl "http://localhost:3003/series?q=stranger+things" \
  -H "x-user-id: test-user-123"

# List tracking
curl "http://localhost:3003/tracking?status=WATCHING" \
  -H "x-user-id: test-user-123"

# Start tracking a series
curl -X POST http://localhost:3003/tracking \
  -H "Content-Type: application/json" \
  -H "x-user-id: test-user-123" \
  -d '{"seriesId": "12345", "status": "WANT_TO_WATCH"}'

# Get recommendation
curl http://localhost:3003/recommendation/next \
  -H "x-user-id: test-user-123"
```

#### Environment Configuration

Each service has an `env.json` file for local configuration:

**series-catalog/env.json:**
```json
{
  "SeriesCatalogApi": {
    "TABLE_NAME": "series-catalog-local",
    "TMDB_API_KEY": "your-tmdb-api-key",
    "AWS_REGION": "us-east-1",
    "DYNAMODB_ENDPOINT": "http://172.17.0.1:8000"
  }
}
```

**experience-bff/env.json:**
```json
{
  "ExperienceBffApi": {
    "AWS_REGION": "us-east-1",
    "COGNITO_USER_POOL_ID": "local-dev-pool",
    "COGNITO_CLIENT_ID": "local-dev-client",
    "SERIES_CATALOG_URL": "http://host.docker.internal:3000",
    "USER_TRACKING_URL": "http://host.docker.internal:3001",
    "RECOMMENDATION_URL": "http://host.docker.internal:3002"
  }
}
```

Copy from `env.json.example` files and customize as needed.

#### Troubleshooting

**Error: `GLIBC_2.32' not found**
```
/var/task/bootstrap: /lib64/libc.so.6: version `GLIBC_2.32' not found
```

**Solution**: Rebuild with CGO disabled:
```bash
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o bin/bootstrap ./cmd/api
```

**Error: `missing authorization header`**
```json
{"error":{"code":"UNAUTHORIZED","message":"missing authorization header"}}
```

**Solution**: Add `x-user-id` header to bypass JWT auth in local development:
```bash
curl http://localhost:3003/dashboard -H "x-user-id: test-user"
```

**Error: Containers fail to start**
- Ensure Docker is running
- Check port availability (3000-3003 must be free)
- Clear Docker cache if needed: `docker system prune`

**Error: `ResourceNotFoundException: Cannot do operations on a non-existent table`**
The DynamoDB local table doesn't exist. In the series-catalog directory:
```bash
make dynamo-up           # Start DynamoDB local
make dynamo-create-table # Create table with GSIs
```

**Error: `Invalid API key: You must be granted a valid key`** (TMDB)
Your TMDB API key format may be wrong. The app supports:
- **v3 API Key**: 32-character hex string
- **v4 Access Token**: JWT token starting with `eyJ`

### Environment Variables

#### Experience BFF

| Variable | Required | Description |
|----------|----------|-------------|
| `COGNITO_USER_POOL_ID` | Yes | Cognito User Pool ID |
| `COGNITO_CLIENT_ID` | Yes | Cognito Client ID |
| `SERIES_CATALOG_URL` | Yes | Series Catalog Lambda URL |
| `USER_TRACKING_URL` | Yes | User Tracking Lambda URL |
| `RECOMMENDATION_URL` | Yes | Recommendation Lambda URL |
| `AWS_REGION` | No | AWS Region (default: us-east-1) |

#### Series Catalog

| Variable | Required | Description |
|----------|----------|-------------|
| `TABLE_NAME` | Yes | DynamoDB table name |
| `TMDB_API_KEY` | Yes | TMDB API key or v4 access token |
| `AWS_REGION` | No | AWS Region (default: us-east-1) |
| `DYNAMODB_ENDPOINT` | No | DynamoDB local endpoint (e.g., `http://172.17.0.1:8000` for local dev) |

#### User Tracking

| Variable | Required | Description |
|----------|----------|-------------|
| `TABLE_NAME` | Yes | DynamoDB table name |
| `SERIES_CATALOG_URL` | No | Series Catalog Lambda URL (for validation) |
| `AWS_REGION` | No | AWS Region (default: us-east-1) |

#### Recommendation

| Variable | Required | Description |
|----------|----------|-------------|
| `USER_TRACKING_URL` | Yes | User Tracking Lambda URL |
| `AWS_REGION` | No | AWS Region (default: us-east-1) |

## Project Structure

```
lorebase-backend/
├── README.md                          # This file
├── .gitignore                         # Git ignore rules
│
├── experience-bff/                    # Backend-for-Frontend API
│   ├── cmd/api/
│   │   └── main.go                    # Lambda handler & routing
│   ├── internal/
│   │   ├── aggregator/
│   │   │   └── dashboard_builder.go   # Dashboard data aggregation
│   │   ├── clients/
│   │   │   ├── series_catalog_client.go
│   │   │   ├── user_tracking_client.go
│   │   │   └── recommendation_client.go
│   │   ├── dto/
│   │   │   └── dashboard.go           # Dashboard response DTOs
│   │   ├── handlers/
│   │   │   ├── dashboard.go           # GET /dashboard
│   │   │   ├── series.go              # GET /series
│   │   │   ├── tracking.go            # CRUD /tracking
│   │   │   └── recommendation.go      # GET /recommendation/next
│   │   └── middleware/
│   │       └── auth.go                # JWT validation
│   ├── terraform/
│   │   ├── main.tf                    # API Gateway, Lambda, Cognito
│   │   ├── variables.tf
│   │   └── outputs.tf
│   └── go.mod
│
├── series-catalog/                    # Domain Context: Series Catalog
│   ├── cmd/api/
│   │   └── main.go                    # Lambda handler
│   ├── internal/
│   │   ├── domain/
│   │   │   ├── series.go              # Series entity
│   │   │   └── value_objects.go       # SeriesId, Genre
│   │   ├── application/
│   │   │   ├── search_series.go       # Search use case
│   │   │   └── create_series.go       # Create use case
│   │   ├── infrastructure/
│   │   │   ├── series_repository.go   # DynamoDB repository
│   │   │   └── tmdb_client.go         # TMDB API client
│   │   └── ports/
│   │       ├── repository.go          # Repository interface
│   │       └── tmdb.go                # TMDB client interface
│   ├── terraform/
│   │   ├── main.tf                    # Lambda, DynamoDB
│   │   ├── variables.tf
│   │   └── outputs.tf
│   └── go.mod
│
├── user-tracking/                     # Domain Context: User Tracking
│   ├── cmd/api/
│   │   └── main.go                    # Lambda handler
│   ├── internal/
│   │   ├── domain/
│   │   │   ├── aggregate/
│   │   │   │   └── user_series_tracking.go
│   │   │   ├── entity/
│   │   │   │   └── tracked_series.go  # TrackedSeries entity
│   │   │   ├── valueobject/
│   │   │   │   ├── user_id.go
│   │   │   │   ├── series_id.go
│   │   │   │   ├── tracking_id.go
│   │   │   │   └── season_rating.go
│   │   │   └── tracking_status.go     # Status enum
│   │   ├── application/
│   │   │   ├── start_tracking.go      # Start tracking use case
│   │   │   ├── update_progress.go     # Update progress use case
│   │   │   ├── rate_series.go         # Rate series use case
│   │   │   └── list_tracking.go       # List tracking use case
│   │   ├── infrastructure/
│   │   │   ├── tracking_repository.go # DynamoDB repository
│   │   │   └── series_catalog_client.go
│   │   └── ports/
│   │       └── repository.go          # Repository interface
│   ├── terraform/
│   │   ├── main.tf                    # Lambda, DynamoDB
│   │   ├── variables.tf
│   │   └── outputs.tf
│   └── go.mod
│
├── recommendation/                  # Domain Context: Recommendations
│   ├── cmd/api/
│   │   └── main.go                    # Lambda handler
│   ├── internal/
│   │   ├── clients/
│   │   │   └── user_tracking_client.go
│   │   └── handlers/
│   │       └── recommendation.go      # Recommendation handler
│   ├── terraform/
│   │   ├── main.tf
│   │   ├── variables.tf
│   │   └── outputs.tf
│   └── go.mod
│
├── shared/                            # Shared packages
│   ├── pkg/
│   │   ├── aws/
│   │   │   ├── config.go              # AWS config helpers
│   │   │   └── lambda_client.go       # Lambda invocation client
│   │   ├── errors/
│   │   │   └── errors.go              # Domain error types
│   │   ├── http/
│   │   │   └── response.go            # HTTP response helpers
│   │   └── logger/
│   │       └── logger.go              # Structured logging
│   └── go.mod
│
└── terraform/                         # Global infrastructure
    ├── main.tf                        # Provider, locals
    ├── variables.tf
    ├── workspaces.tf                  # Workspace config
    └── environments/
        └── dev/
            ├── backend.tf             # S3 backend (optional)
            └── variables.tf
```

## Contributing

### Code Style

- Follow [Standard Go Project Layout](https://github.com/golang-standards/project-layout)
- Use [gofmt](https://golang.org/cmd/gofmt/) for formatting
- Run [golint](https://github.com/golang/lint) for linting
- Follow [Effective Go](https://golang.org/doc/effective_go.html)

### Testing Guidelines

- Write unit tests for all domain logic
- Use table-driven tests for multiple test cases
- Mock external dependencies (AWS, TMDB)
- Aim for >70% test coverage

### Commit Message Format

```
<type>: <description>

[optional body]

[optional footer]
```

**Types:**
- `feat`: New feature
- `fix`: Bug fix
- `docs`: Documentation only
- `refactor`: Code refactoring
- `test`: Adding tests
- `chore`: Build/tooling changes

**Example:**
```
feat: add season rating to tracking update

Implements the ability to rate individual seasons when updating
series progress. Updates the aggregate root and adds validation
for season numbers.

Closes #123
```

### Pull Request Process

1. Create a feature branch from `main`
2. Make your changes with tests
3. Run all tests locally
4. Update documentation if needed
5. Submit PR with clear description
6. Address review comments
7. Merge after approval

## License

MIT License - see [LICENSE](LICENSE) file for details

---

## Support

For questions or issues, please open a GitHub issue or contact the maintainers.

**Built with ❤️ by the lorebase team.**
