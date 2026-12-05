# lorebase Backend

[![Go Version](https://img.shields.io/badge/go-1.26.1-blue.svg)](https://golang.org/)
[![AWS Lambda](https://img.shields.io/badge/AWS-Lambda-orange.svg)](https://aws.amazon.com/lambda/)
[![Terraform](https://img.shields.io/badge/Terraform-1.5+-purple.svg)](https://www.terraform.io/)

## Overview

**lorebase** is a TV series tracking and recommendation platform that helps users discover, track, and rate their favorite TV series. The backend is built using a Domain-Driven Design (DDD) approach with AWS serverless architecture.

### MVP Features

- **Series Catalog**: Search and browse TV series with TMDB integration
- **Book Catalog**: Search and browse books with Google Books integration
- **User Tracking**: Track series and books with media-specific statuses
- **Ratings & Reviews**: Rate series and individual seasons, write reviews
- **Recommendations**: AI-powered personalized series recommendations
- **Dashboard**: Aggregated view of user's tracking across all statuses

### Architecture Overview

```mermaid
flowchart TB
    subgraph AWS["AWS Cloud"]
        APIGW["API Gateway<br/>experience-bff-api"]

        subgraph BFF["Experience BFF (Lambda)"]
            JWT["JWT Authentication<br/>(Cognito)"]
            AGG["Request Aggregation"]
            API["API Gateway Integration"]
        end

        subgraph Endpoints["BFF Endpoints"]
            DASH["/dashboard"]
            SER["/series"]
            TRK["/tracking"]
            REC["/recommendation/next"]
            AUTH["Auth (Cognito)"]
        end

        LambdaInvoke["Lambda-to-Lambda Invocation<br/>(AWS Signature V4)"]

        subgraph SeriesCtx["Series Catalog Context"]
            SER_API["/search<br/>/series/{id}"]
            SER_DDD["DDD: Domain • Application • Infrastructure"]
            SER_DATA["DynamoDB"]
            SER_EXT["TMDB API"]
        end

        subgraph TrackingCtx["User Tracking Context"]
            TRK_API["/tracking<br/>GET/POST/PUT/DELETE"]
            TRK_DDD["DDD: Aggregate • Value Objects • Domain Events"]
            TRK_DATA["DynamoDB"]
            TRK_EXT["Series Catalog"]
        end

        subgraph RecCtx["Recommendation Context"]
            REC_API["/next"]
        end
    end

    Client["Client"] -->|HTTP| APIGW
    APIGW --> BFF
    BFF --> Endpoints

    DASH --> LambdaInvoke
    SER --> LambdaInvoke
    TRK --> LambdaInvoke
    REC --> LambdaInvoke

    LambdaInvoke --> SeriesCtx
    LambdaInvoke --> TrackingCtx
    LambdaInvoke --> RecCtx

    SER_EXT -->|HTTPS REST| TMDB["TMDB API"]

    style AWS fill:#f5f5f5,stroke:#333
    style BFF fill:#e1f5fe,stroke:#01579b
    style SeriesCtx fill:#e8f5e9,stroke:#2e7d32
    style TrackingCtx fill:#fff3e0,stroke:#ef6c00
    style RecCtx fill:#fce4ec,stroke:#c2185b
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
| **External APIs** | TMDB, Google Books | Series and book metadata |
| **Testing** | Go test + Selfie | Snapshot testing |

## Quick Start

### Prerequisites

- [Go 1.26.1+](https://golang.org/dl/)
- [AWS CLI v2](https://docs.aws.amazon.com/cli/latest/userguide/install-cliv2.html)
- [Terraform 1.5+](https://www.terraform.io/downloads.html)
- [SAM CLI](https://docs.aws.amazon.com/serverless-application-model/latest/developerguide/serverless-sam-cli-install.html) (for local testing)
- [Docker](https://docs.docker.com/get-docker/) (for local DynamoDB and Lambda runtime)
- TMDB API Key (get from [themoviedb.org](https://www.themoviedb.org/settings/api))
- Google Books API Key (get from [Google Cloud Console](https://console.cloud.google.com/))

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
   export TF_STATE_BUCKET=<bucket-do-state-remoto>
   export TMDB_API_KEY=your_tmdb_api_key_here
   export GOOGLE_BOOKS_API_KEY=your_google_books_api_key_here
   ```

4. **Build all Lambda functions** (with CGO disabled for Lambda compatibility)

   ```bash
   # Build series-catalog
   cd series-catalog
   GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/bootstrap ./cmd/api
   cd ..

   # Build movie-catalog
   cd movie-catalog
   GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/bootstrap ./cmd/api
   cd ..

   # Build user-tracking
   cd user-tracking
   GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/bootstrap ./cmd/api
   cd ..

   # Build social-context
   cd social-context
   GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/bootstrap ./cmd/api
   cd ..

   # Build recommendation
   cd recommendation
   GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/bootstrap ./cmd/api
   cd ..

   # Build experience-bff
   cd experience-bff
   GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/bootstrap ./cmd/api
   cd ..

   # Build book-catalog
   cd book-catalog
   GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/bootstrap ./cmd/api
   ```

   Or use Makefiles (recommended):

   ```bash
   cd series-catalog && make build
   cd ../movie-catalog && make build
   cd ../user-tracking && make build
   cd ../social-context && make build
   cd ../recommendation && make build
   cd ../experience-bff && make build
   cd ../book-catalog && make build
   cd ..
   ```

## Book Catalog

The Book Catalog is a DDD service backed by Google Books. It runs locally on
port `3007` and stores cached records in the `book-catalog-local` DynamoDB
table. Deployment requires `GOOGLE_BOOKS_API_KEY`:

```bash
export GOOGLE_BOOKS_API_KEY=<your-google-books-api-key>
TF_WORKSPACE=dev make deploy-book-catalog
```

Its Terraform module is `book-catalog/terraform/`, and the service Makefile
builds the Lambda artifact at `book-catalog/bin/bootstrap.zip`.

## Architecture

### Bounded Contexts

The system is divided into four bounded contexts following Domain-Driven Design principles:

```
┌─────────────────────────────────────────────────────────────────────────┐
│                         Bounded Contexts                                │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                         │
│  ┌──────────────────┐  ┌──────────────────┐  ┌──────────────────┐       │
│  │  Series Catalog  │  │  User Tracking   │  │  Recommendation  │       │
│  │                  │  │                  │  │                  │       │
│  │  Domain: Series  │  │  Domain: User    │  │  Domain: Rec     │       │
│  │  • Entities      │  │  • Aggregates    │  │  • Strategies    │       │
│  │  • Value Objects │  │  • Value Objects │  │  • Algorithms    │       │
│  │  • Repository    │  │  • Repository    │  │  • ML Models     │       │
│  │                  │  │                  │  │                  │       │
│  │  API:            │  │  API:            │  │  API:            │       │
│  │  • /search       │  │  • /tracking     │  │  • /next         │       │
│  │  • /series/{id}  │  │  • CRUD ops      │  │                  │       │
│  │                  │  │                  │  │                  │       │
│  └──────────────────┘  └──────────────────┘  └──────────────────┘       │
│           │                     │                     │                 │
│           └─────────────────────┴─────────────────────┘                 │
│                                 │                                       │
│                                 ▼                                       │
│                    ┌─────────────────────────┐                          │
│                    │   Experience BFF        │                          │
│                    │   (Aggregator Layer)    │                          │
│                    │                         │                          │
│                    │  • JWT Auth             │                          │
│                    │  • Request Routing      │                          │
│                    │  • Response Aggregation │                          │
│                    │  • Dashboard Builder    │                          │
│                    └─────────────────────────┘                          │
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

**GET /tracking?status={status}&mediaType={mediaType}&pageSize={pageSize}&cursor={cursor}**

List all tracked media for the authenticated user. The list is paginated by
cursor: repeat the request with the `nextCursor` from the previous response until
no `nextCursor` comes back.

**Parameters:**

| Name | Type | Required | Description |
|------|------|----------|-------------|
| status | string | No | Filter by status: `WANT_TO_WATCH`, `WATCHING`, `COMPLETED`, `DROPPED` |
| mediaType | string | No | Filter by media type: `SERIES`, `MOVIE`, `GAME`, `BOOK` |
| sortBy | string | No | `rating` orders by the user's rating, highest first (requires `status` and `mediaType`) |
| cursor | string | No | Opaque token from the previous response's `nextCursor`; resumes the same query |
| pageSize | integer | No | Items per page (default: 10) |
| page | integer | No | **Deprecated and ignored.** Accepted without error, echoed back, but it does not move the window |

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
  "nextCursor": "opaque-token-from-the-previous-response",
  "page": 1,
  "pageSize": 10
}
```

**Pagination contract:**

- `nextCursor` present means there is at least one more item; absent means the
  list is finished. That absence, not a count comparison, is the end-of-list
  signal.
- `totalCount` is only present on the first page (the request without `cursor`).
  It is a full partition scan, so pages resumed with a `cursor` omit it.
- The token is opaque, carries no server-side state, and is bound to the query
  that produced it (user, status, media type and ordering). A token sent to a
  different query, or a corrupted token, returns `400 VALIDATION_ERROR`.
- Known limitation: items added, removed, or re-rated between pages can repeat or
  disappear, because the cursor resumes at a key in the index rather than at a
  frozen snapshot. Clients should deduplicate by `trackingId` when appending.

**Example:**

```bash
curl -H "Authorization: Bearer $TOKEN" \
     "https://api.lorebase.com/tracking?status=WATCHING&pageSize=20"
curl -H "Authorization: Bearer $TOKEN" \
     "https://api.lorebase.com/tracking?status=WATCHING&pageSize=20&cursor=opaque-token-from-the-previous-response"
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

- AWS account with appropriate permissions
- Terraform installed (1.5+)
- TMDB API key
- Google Books API key

### Required Environment Variables

| Variable | Required For |
|----------|-------------|
| `TF_STATE_BUCKET` | todos (bucket S3 do state remoto do Terraform) |
| `TMDB_API_KEY` | series-catalog, movie-catalog |
| `GOOGLE_BOOKS_API_KEY` | book-catalog |
| `COGNITO_USER_POOL_ID` | user-tracking, social-context, recommendation, experience-bff |
| `COGNITO_CLIENT_ID` | user-tracking, social-context, recommendation, experience-bff |

### Service Dependency Graph

Cada serviço é um módulo Terraform independente. A ordem de deploy é determinada
por dois tipos de dependência:

1. **Remote state** (`data.terraform_remote_state`) — o Terraform de um serviço lê
o state de outro para obter a URL da Lambda upstream.
2. **IAM permissions** (`aws_lambda_permission`) — um serviço cria permissão para
que a IAM Role de outro serviço possa invocá-lo. A Role precisa existir primeiro.

| Serviço | Remote State Deps | Permissão IAM para Role de |
|---------|-------------------|---------------------------|
| series-catalog | Nenhuma | experience-bff |
| movie-catalog | Nenhuma | experience-bff, user-tracking |
| book-catalog | Nenhuma | experience-bff, user-tracking |
| user-tracking | series-catalog, movie-catalog | experience-bff, recommendation |
| social-context | user-tracking | experience-bff |
| recommendation | user-tracking | experience-bff |
| experience-bff | series-catalog, user-tracking, recommendation, movie-catalog, social-context, book-catalog | — (é o BFF, não dá permissão para ninguém) |

### Deployment Order (Camadas)

```mermaid
flowchart TD
    subgraph L0["Camada 0 — Foundation"]
        GC["game-catalog"]
        SC["series-catalog"]
        MC["movie-catalog"]
        BC["book-catalog"]
    end

    subgraph L1["Camada 1 — Domain Contexts"]
        UT["user-tracking<br/>lê: series-catalog, movie-catalog, game-catalog, book-catalog"]
        SX["social-context<br/>lê: user-tracking"]
    end

    subgraph L2["Camada 2 — Domain Context"]
        REC["recommendation<br/>lê: user-tracking"]
    end

    subgraph L3["Camada 3 — BFF (Aggregator)"]
        BFF["experience-bff<br/>lê: todos os 7 serviços"]
    end

    GC --> UT
    SC --> UT
    MC --> UT
    BC --> UT
    BC --> BFF
    UT --> SX
    UT --> REC
    GC --> BFF
    SC --> BFF
    MC --> BFF
    UT --> BFF
    SX --> BFF
    REC --> BFF
```

### Why This Order Matters

1. **Remote state**: `data.terraform_remote_state` no Terraform lê o state do
   serviço upstream do S3. Se o state não existe (serviço nunca foi deployado),
   o `terraform plan` falha.
2. **IAM Roles**: `aws_lambda_permission` referencia a IAM Role de outro serviço
   por ARN (ex.: `experience-bff-lambda-execution-role-dev`). Se a Role ainda
   não existe na conta, a criação da permissão falha.
3. **Sequencial seguro**: `make deploy` executa a ordem acima para garantir que
   cada serviço encontra suas dependências.
4. **Paralelo**: `make deploy-parallel` é mais rápido, mas assume que todas as
   Roles já existem (indicado para updates após o primeiro deploy completo).
5. **QA 2-pass**: `make deploy-qa` executa **duas passagens** — a primeira cria
   os recursos (algumas permissões IAM podem falhar), a segunda aplica as
   permissões restantes.

### Deployment Methods

#### A. Sequential Deploy (recomendado para primeira implantação)

```bash
make deploy
```

Isto executa internamente:

```
make build-all             # Build todos os 8 serviços em paralelo
make deploy-game-catalog   # Camada 0 — Foundation
make deploy-series-catalog # Camada 0 — Foundation
make deploy-book-catalog   # Camada 0 — Foundation
make deploy-user-tracking  # Camada 1 — Domain (lê series-catalog, movie-catalog, game-catalog, book-catalog)
make deploy-movie-catalog  # Camada 0 — Foundation (pode ser antes também)
make deploy-social-context # Camada 1 — Domain (lê user-tracking)
make deploy-recommendation # Camada 2 — Domain (lê user-tracking)
make deploy-experience-bff # Camada 3 — BFF (lê todos)
```

#### B. Parallel Deploy (para updates após tudo já existir)

```bash
make deploy-parallel
```

Deploya todos os 8 serviços simultaneamente. Mais rápido, mas requer que as
IAM Roles já existam na conta.

#### C. Deploy Manual (serviço por serviço)

Antes, aponte o Terraform para o bucket do state remoto:

```bash
export TF_STATE_BUCKET=<bucket-do-state-remoto>
export TF_CLI_ARGS_init="-backend-config=bucket=$TF_STATE_BUCKET"
export TF_VAR_tf_state_bucket="$TF_STATE_BUCKET"
```

Se preferir executar o Terraform manualmente, a ordem deve ser:

**1. Foundation — series-catalog**

```bash
cd series-catalog/terraform
export TF_WORKSPACE=dev
export TMDB_API_KEY=your_key
terraform init
terraform workspace select dev || terraform workspace new dev
terraform apply -auto-approve -var="tmdb_api_key=$TMDB_API_KEY"
cd ../..
```

**2. Foundation — movie-catalog**

```bash
cd movie-catalog/terraform
export TF_WORKSPACE=dev
export TMDB_API_KEY=your_key
terraform init
terraform workspace select dev || terraform workspace new dev
terraform apply -auto-approve -var="tmdb_api_key=$TMDB_API_KEY"
cd ../..
```

**3. Foundation — book-catalog** (lê remote state de ninguém; requer `GOOGLE_BOOKS_API_KEY`)

```bash
cd book-catalog/terraform
export TF_WORKSPACE=dev
export GOOGLE_BOOKS_API_KEY=your_key
terraform init
terraform workspace select dev || terraform workspace new dev
terraform apply -auto-approve -var="google_books_api_key=$GOOGLE_BOOKS_API_KEY"
cd ../..
```

**4. Domain — user-tracking** (lê remote state de series-catalog, movie-catalog, game-catalog e book-catalog)

```bash
cd user-tracking/terraform
export TF_WORKSPACE=dev
export COGNITO_USER_POOL_ID=your_pool_id
export COGNITO_CLIENT_ID=your_client_id
terraform init
terraform workspace select dev || terraform workspace new dev
terraform apply -auto-approve \
  -var="frontend_cognito_user_pool_id=$COGNITO_USER_POOL_ID" \
  -var="frontend_cognito_client_id=$COGNITO_CLIENT_ID"
cd ../..
```

**5. Domain — social-context** (lê remote state de user-tracking)

```bash
cd social-context/terraform
export TF_WORKSPACE=dev
export COGNITO_USER_POOL_ID=your_pool_id
export COGNITO_CLIENT_ID=your_client_id
terraform init
terraform workspace select dev || terraform workspace new dev
terraform apply -auto-approve \
  -var="frontend_cognito_user_pool_id=$COGNITO_USER_POOL_ID" \
  -var="frontend_cognito_client_id=$COGNITO_CLIENT_ID"
cd ../..
```

**6. Domain — recommendation** (lê remote state de user-tracking)

```bash
cd recommendation/terraform
export TF_WORKSPACE=dev
export COGNITO_USER_POOL_ID=your_pool_id
export COGNITO_CLIENT_ID=your_client_id
terraform init
terraform workspace select dev || terraform workspace new dev
terraform apply -auto-approve \
  -var="frontend_cognito_user_pool_id=$COGNITO_USER_POOL_ID" \
  -var="frontend_cognito_client_id=$COGNITO_CLIENT_ID"
cd ../..
```

**7. BFF — experience-bff** (lê remote state de TODOS os serviços acima)

```bash
cd experience-bff/terraform
export TF_WORKSPACE=dev
export COGNITO_USER_POOL_ID=your_pool_id
export COGNITO_CLIENT_ID=your_client_id
terraform init
terraform workspace select dev || terraform workspace new dev
terraform apply -auto-approve \
  -var="frontend_cognito_user_pool_id=$COGNITO_USER_POOL_ID" \
  -var="frontend_cognito_client_id=$COGNITO_CLIENT_ID"
cd ../..
```

### QA Deployment (2-pass)

Para o ambiente QA, o comando `make deploy-qa` executa **duas passagens**
para lidar com a criação inicial de IAM Roles:

```bash
make deploy-qa
# Passo 1: deploy de todos os serviços (algumas permissões IAM podem
#          falhar porque as Roles de destino ainda não existem)
# Passo 2: redeploy de todos os serviços (agora com todas as Roles
#          criadas, as permissões são aplicadas)
```

Equivalente paralelo:

```bash
make deploy-qa-parallel
```

### Testes E2E contra QA

Após o deploy de QA e a criação dos usuários de teste no Cognito, execute a suíte end-to-end a partir da raiz do repositório:

```bash
export E2E_COGNITO_POOL_ID=<qa-user-pool-id>
export E2E_COGNITO_CLIENT_ID=<qa-app-client-id>
export E2E_COGNITO_USERNAME=<usuario-teste-1>
export E2E_COGNITO_PASSWORD=<senha-usuario-teste-1>
export E2E_COGNITO_USERNAME_2=<usuario-teste-2>
export E2E_COGNITO_PASSWORD_2=<senha-usuario-teste-2>

make test-e2e-qa
```

O alvo carrega `scripts/e2e-qa-env.sh`, define `TF_WORKSPACE=qa`, lê os outputs do Terraform para descobrir a URL do BFF e os nomes das tabelas DynamoDB, e então executa `go test -v -count=1 ./...` no módulo `e2e`. Rode com credenciais AWS válidas para acessar o remote state do Terraform e as tabelas DynamoDB de QA.

Para executar um cenário específico contra QA:

```bash
cd e2e
ENV=qa SCENARIO='Nome_do_cenário' make test-e2e-scenario
```

### Post-Deploy: Configure Cognito (First Time Only)

```bash
# Get Cognito outputs
POOL_ID=us-east-1_NSpmTBhly
CLIENT_ID=4d8iqdtjs0umff820uq635p991

# Create a test user
aws cognito-idp sign-up \
  --client-id $CLIENT_ID \
  --username test@example.com \
  --password TestPassword123! \
  --region us-east-1

# Confirm user
aws cognito-idp admin-confirm-sign-up \
  --user-pool-id $POOL_ID \
  --username test@example.com \
  --region us-east-1
```

### Authenticate and Get Token

```bash
export ID_TOKEN=$(aws cognito-idp initiate-auth \
  --client-id $CLIENT_ID \
  --auth-flow USER_PASSWORD_AUTH \
  --auth-parameters USERNAME=test@example.com,PASSWORD=TestPassword123! \
  --region us-east-1 \
  --query 'AuthenticationResult.IdToken' \
  --output text)
```

### Verify Deployment

```bash
# Get API Gateway URL (from experience-bff output)
export API_URL=$(cd experience-bff/terraform && terraform output -raw api_gateway_endpoint)
echo "API URL: $API_URL"

# Test search endpoint
curl -H "Authorization: Bearer $ID_TOKEN" \
  "https://$API_URL/series?q=breaking"
```

### Environment Workspaces

The project supports multiple environments using Terraform workspaces (default: `dev`):

```bash
# Deploy to a specific workspace
TF_WORKSPACE=prod make deploy

# Or manually
cd experience-bff/terraform
terraform workspace new prod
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

#### Quality Gate

Run the full quality gate from the repo root with a single command:

```bash
make verify
```

This executes the complete pipeline in order:

| Step | Command | Description |
|------|---------|-------------|
| 1 | `make test-unit` | Unit tests with 100% executable coverage gate |
| 2 | `make test-integration` | Integration tests (requires DynamoDB Local) |
| 3 | `make test-mutation` | Mutation tests (requires `go-mutesting`) |

> Treat `make verify` as the baseline completion gate for any change — do not consider a change complete until it passes, or explicitly document why it could not be run.

### Local Development with SAM CLI

#### Prerequisites

1. **Install SAM CLI**: <https://docs.aws.amazon.com/serverless-application-model/latest/developerguide/install-sam-cli.html>
2. **Install Docker**: Required for Lambda runtime containers
3. **AWS Credentials**: Set up fake credentials for local testing:

   ```bash
   export AWS_ACCESS_KEY_ID=local-test-access-key
   export AWS_SECRET_ACCESS_KEY=local-test-secret-key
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
export AWS_ACCESS_KEY_ID=local-test-access-key
export AWS_SECRET_ACCESS_KEY=local-test-secret-key
sam local start-api --env-vars env.json --port 3000
```

**Terminal 2 - User Tracking (Port 3001):**

```bash
cd user-tracking
export AWS_ACCESS_KEY_ID=local-test-access-key
export AWS_SECRET_ACCESS_KEY=local-test-secret-key
sam local start-api --env-vars env.json --port 3001
```

**Terminal 3 - Recommendation (Port 3002):**

```bash
cd recommendation
export AWS_ACCESS_KEY_ID=local-test-access-key
export AWS_SECRET_ACCESS_KEY=local-test-secret-key
sam local start-api --env-vars env.json --port 3002
```

**Terminal 4 - Experience BFF (Port 3003):**

```bash
cd experience-bff
export AWS_ACCESS_KEY_ID=local-test-access-key
export AWS_SECRET_ACCESS_KEY=local-test-secret-key
sam local start-api --env-vars env.json --port 3003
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
    "COGNITO_USER_POOL_ID": "us-east-1_xxxxxxxxx",
    "COGNITO_CLIENT_ID": "xxxxxxxxxxxxxxxxxxxxx",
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

**Error: Containers fail to start**

- Ensure Docker is running
- Check port availability (3000-3007 must be free)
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
| `SERIES_CATALOG_URL` | Yes | Series Catalog Lambda Function URL |
| `USER_TRACKING_URL` | Yes | User Tracking Lambda Function URL |
| `RECOMMENDATION_URL` | Yes | Recommendation Lambda Function URL |
| `AWS_REGION` | No | AWS Region (default: us-east-1) |

#### Series Catalog

| Variable | Required | Description |
|----------|----------|-------------|
| `TABLE_NAME` | Yes | DynamoDB table name |
| `TMDB_API_KEY` | Yes | TMDB API key or v4 access token |
| `AWS_REGION` | No | AWS Region (default: us-east-1) |
| `DYNAMODB_ENDPOINT` | No | DynamoDB local endpoint (e.g., `http://172.17.0.1:8000` for local dev) |

#### Book Catalog

| Variable | Required | Description |
|----------|----------|-------------|
| `TABLE_NAME` | Yes | DynamoDB table name (`book-catalog-local` locally) |
| `GOOGLE_BOOKS_API_KEY` | Yes | Google Books API key |
| `BOOK_CACHE_TTL_DAYS` | No | Provider cache freshness window (default: 30) |
| `AWS_REGION` | No | AWS Region (default: us-east-1) |
| `DYNAMODB_ENDPOINT` | No | DynamoDB local endpoint (e.g., `http://172.17.0.1:8000` for local dev) |

The local Book Catalog API listens on `http://localhost:3007`.

#### User Tracking

| Variable | Required | Description |
|----------|----------|-------------|
| `TABLE_NAME` | Yes | DynamoDB table name |
| `SERIES_CATALOG_URL` | Yes | Series Catalog Lambda Function URL (for validation) |
| `COGNITO_USER_POOL_ID` | Yes | Cognito User Pool ID (JWT validation) |
| `COGNITO_CLIENT_ID` | Yes | Cognito App Client ID (JWT validation) |
| `AWS_REGION` | No | AWS Region (default: us-east-1) |

#### Recommendation

| Variable | Required | Description |
|----------|----------|-------------|
| `USER_TRACKING_URL` | Yes | User Tracking Lambda Function URL |
| `COGNITO_USER_POOL_ID` | Yes | Cognito User Pool ID (JWT validation) |
| `COGNITO_CLIENT_ID` | Yes | Cognito App Client ID (JWT validation) |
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
