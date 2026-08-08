package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/lorebase/lorebase-backend/book-catalog/internal/application"
	"github.com/lorebase/lorebase-backend/book-catalog/internal/domain"
	"github.com/lorebase/lorebase-backend/book-catalog/internal/dto"
	"github.com/lorebase/lorebase-backend/book-catalog/internal/infrastructure"
	"github.com/lorebase/lorebase-backend/book-catalog/internal/ports"
	"github.com/lorebase/lorebase-backend/shared/pkg/errors"
	httputil "github.com/lorebase/lorebase-backend/shared/pkg/http"
	"github.com/lorebase/lorebase-backend/shared/pkg/logger"
)

// Package-level dependencies. The variables are assigned in init() in
// production and overridden by tests via the withGlobals helper. The
// pattern mirrors game-catalog/cmd/api/main.go. The use cases and
// the port-typed repository are the only handles tests need; the
// concrete DynamoDB client and table name are kept local to init().
var (
	log            *logger.Logger
	searchUseCase  *application.SearchBooksUseCase
	getBookUseCase *application.GetBookUseCase
	bookPortRepo   ports.BookRepository
)

func init() {
	log = logger.New("book-catalog")

	ctx := context.Background()

	awsRegion := getEnv("AWS_REGION", "us-east-1")
	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(awsRegion))
	if err != nil {
		log.Error("Failed to load AWS config", err, nil)
		os.Exit(1)
	}

	var rawClient *dynamodb.Client
	if endpoint := os.Getenv("DYNAMODB_ENDPOINT"); endpoint != "" {
		rawClient = dynamodb.NewFromConfig(cfg, func(o *dynamodb.Options) {
			o.BaseEndpoint = &endpoint
		})
		log.Info("Using local DynamoDB endpoint", map[string]interface{}{
			"endpoint": endpoint,
		})
	} else {
		rawClient = dynamodb.NewFromConfig(cfg)
	}

	tableName := getEnv("TABLE_NAME", "book-catalog-local")

	repository := infrastructure.NewBookDynamoRepository(rawClient, tableName)
	bookPortRepo = repository

	apiKey := os.Getenv("GOOGLE_BOOKS_API_KEY")
	if apiKey == "" {
		log.Info("GOOGLE_BOOKS_API_KEY not set — Google Books-dependent endpoints (/search, /<id>, /books) will be unavailable; /validate will still work", nil)
	} else {
		booksClient := infrastructure.NewGoogleBooksClient(apiKey)

		ttlDays := 30
		if ttlStr := os.Getenv("BOOK_CACHE_TTL_DAYS"); ttlStr != "" {
			if parsed, err := strconv.Atoi(ttlStr); err == nil && parsed > 0 {
				ttlDays = parsed
			}
		}

		searchUseCase = application.NewSearchBooksUseCase(repository, booksClient)
		getBookUseCase = application.NewGetBookUseCase(repository, booksClient, ttlDays)
	}

	log.Info("Dependencies initialized successfully", map[string]interface{}{
		"tableName":          tableName,
		"googleBooksEnabled": apiKey != "",
	})
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// handler is the Lambda entrypoint. It dispatches based on the
// request method and path. The RawPath is the path component without
// the trailing slash; the only route that strips a prefix is the
// id-based GET /<id> fallback.
func handler(ctx context.Context, request events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	if log != nil {
		log.Info("Received request", map[string]interface{}{
			"path":   request.RawPath,
			"method": request.RequestContext.HTTP.Method,
		})
	}

	switch request.RequestContext.HTTP.Method {
	case http.MethodGet:
		switch request.RawPath {
		case "/search":
			return handleSearch(ctx, request)
		case "/books":
			return handleBatchGet(ctx, request)
		case "/validate":
			return handleValidate(ctx, request)
		}
		return handleGetBook(ctx, request)
	default:
		return httputil.ErrorResponseV2(http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Method not allowed"), nil
	}
}

func handleSearch(ctx context.Context, request events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	if searchUseCase == nil {
		return httputil.ErrorResponseV2(http.StatusInternalServerError, "INTERNAL_ERROR", "search not configured"), nil
	}
	params := parseQueryParams(request.RawQueryString)
	query := params["q"]
	if query == "" {
		return httputil.ErrorResponseV2(http.StatusBadRequest, "VALIDATION_ERROR", "Query parameter 'q' is required"), nil
	}

	page := 1
	if pageStr := params["page"]; pageStr != "" {
		if parsedPage, err := strconv.Atoi(pageStr); err == nil && parsedPage > 0 {
			page = parsedPage
		}
	}
	limit := 20
	if limitStr := params["limit"]; limitStr != "" {
		if parsedLimit, err := strconv.Atoi(limitStr); err == nil && parsedLimit > 0 {
			limit = parsedLimit
			if limit > 50 {
				limit = 50
			}
		}
	}

	results, err := searchUseCase.Execute(ctx, query, page, limit)
	if err != nil {
		if log != nil {
			log.Error("Search failed", err, map[string]interface{}{"query": query})
		}
		return httputil.ErrorResponseV2(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to search books"), nil
	}

	items := make([]dto.BookResponse, len(results))
	for i, b := range results {
		items[i] = *dto.FromDomain(b)
	}

	return jsonResponse(http.StatusOK, dto.SearchResponse{
		Items: items,
		Query: query,
		Count: len(results),
		Page:  page,
		Limit: limit,
	})
}

func handleGetBook(ctx context.Context, request events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	if getBookUseCase == nil {
		return httputil.ErrorResponseV2(http.StatusInternalServerError, "INTERNAL_ERROR", "get not configured"), nil
	}
	id := strings.TrimPrefix(request.RawPath, "/")
	if id == "" {
		return httputil.ErrorResponseV2(http.StatusBadRequest, "VALIDATION_ERROR", "book ID is required"), nil
	}

	book, err := getBookUseCase.Execute(ctx, id)
	if err != nil {
		if errors.IsNotFound(err) {
			return httputil.ErrorResponseV2(http.StatusNotFound, "NOT_FOUND", "Book not found"), nil
		}
		if log != nil {
			log.Error("Get book failed", err, nil)
		}
		return httputil.ErrorResponseV2(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to get book"), nil
	}

	return jsonResponse(http.StatusOK, dto.FromDomain(book))
}

func handleBatchGet(ctx context.Context, request events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	if getBookUseCase == nil {
		return httputil.ErrorResponseV2(http.StatusInternalServerError, "INTERNAL_ERROR", "get not configured"), nil
	}
	params := parseQueryParams(request.RawQueryString)
	idsParam := params["ids"]
	if idsParam == "" {
		return httputil.ErrorResponseV2(http.StatusBadRequest, "VALIDATION_ERROR", "query parameter 'ids' is required"), nil
	}

	rawIDs := strings.Split(idsParam, ",")
	if len(rawIDs) > 200 {
		return httputil.ErrorResponseV2(http.StatusBadRequest, "VALIDATION_ERROR", "too many ids, max 200"), nil
	}

	ids := make([]string, 0, len(rawIDs))
	for _, id := range rawIDs {
		id = strings.TrimSpace(id)
		if id != "" {
			ids = append(ids, id)
		}
	}

	bookMap, err := getBookUseCase.GetBooksByIDs(ctx, ids)
	if err != nil {
		if log != nil {
			log.Error("batch get books failed", err, nil)
		}
		return httputil.ErrorResponseV2(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to get books batch"), nil
	}

	bookList := make([]dto.BookResponse, 0, len(bookMap))
	for _, id := range ids {
		if b, ok := bookMap[id]; ok {
			bookList = append(bookList, *dto.FromDomain(b))
		}
	}

	return jsonResponse(http.StatusOK, dto.BookBatchResponse{Books: bookList})
}

func handleValidate(ctx context.Context, request events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	params := parseQueryParams(request.RawQueryString)
	mediaID := params["mediaId"]
	if mediaID == "" {
		return httputil.ErrorResponseV2(http.StatusBadRequest, "VALIDATION_ERROR", "query parameter 'mediaId' is required"), nil
	}

	exists := false
	if getBookUseCase != nil {
		// Provider-aware existence check: a missing cache row falls back
		// to the Google Books provider (and warms the cache), so a cold
		// catalog table does not make every book look nonexistent. Any
		// error (provider 404, provider outage) maps to exists=false,
		// keeping the endpoint's contract: it never 5xxes for an unknown
		// book.
		_, err := getBookUseCase.Execute(ctx, mediaID)
		exists = err == nil
	} else if bookPortRepo != nil {
		// No provider configured: fall back to the raw cache check.
		_, err := bookPortRepo.GetById(ctx, domain.NewBookId(mediaID))
		exists = err == nil
	}

	return jsonResponse(http.StatusOK, map[string]bool{"exists": exists})
}

func parseQueryParams(raw string) map[string]string {
	result := make(map[string]string)
	values, _ := url.ParseQuery(raw)
	for k, v := range values {
		if len(v) > 0 {
			result[k] = v[0]
		}
	}
	return result
}

func jsonResponse(status int, data interface{}) (events.APIGatewayV2HTTPResponse, error) {
	body, err := json.Marshal(data)
	if err != nil {
		return httputil.ErrorResponseV2(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to encode response"), nil
	}
	return events.APIGatewayV2HTTPResponse{
		StatusCode: status,
		Body:       string(body),
	}, nil
}

func main() {
	lambda.Start(handler)
}
