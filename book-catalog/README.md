# Book Catalog Service

The Book Catalog owns book metadata sourced from Google Books. It exposes search,
book details, batch metadata, and the internal validation endpoint used by
UserTracking.

## Local development

The service runs on port `3007` and uses the `book-catalog-local` DynamoDB table.
From the repository root, create the local tables with:

```bash
make dynamo-create-tables
```

Configure the service from `env.json.example`, then start it with:

```bash
cd book-catalog
make build
make start-local
```

`GOOGLE_BOOKS_API_KEY` is required for search and book-detail requests. The
validation endpoint can still check cached records without the provider key.

## Deployment

The service is deployed through the root Terraform flow. Set the required
provider key before deploying:

```bash
export GOOGLE_BOOKS_API_KEY=<your-google-books-api-key>
TF_WORKSPACE=dev make deploy-book-catalog
```

The Terraform module (`terraform/`) creates the `book-catalog-${TF_WORKSPACE}`
DynamoDB table, Lambda execution role, IAM permissions, and an IAM-authenticated
Lambda Function URL. The Lambda receives `GOOGLE_BOOKS_API_KEY` and
`BOOK_CACHE_TTL_DAYS` as environment variables.

## API endpoints

| Method | Path | Purpose |
| --- | --- | --- |
| `GET` | `/search?q=<query>` | Search Google Books by free text |
| `GET` | `/<bookId>` | Get one book by Google Books volume ID |
| `GET` | `/books?ids=<id>,<id>` | Get cached/provider metadata in a batch |
| `GET` | `/validate?mediaId=<id>` | Validate a book ID for UserTracking |
