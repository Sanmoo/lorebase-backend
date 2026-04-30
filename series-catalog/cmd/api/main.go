package main

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	sharedaws "github.com/lorebase/lorebase-backend/shared/pkg/aws"
	"github.com/lorebase/lorebase-backend/shared/pkg/errors"
	httputil "github.com/lorebase/lorebase-backend/shared/pkg/http"
	"github.com/lorebase/lorebase-backend/shared/pkg/logger"
	"github.com/lorebase/lorebase-backend/series-catalog/internal/application"
	"github.com/lorebase/lorebase-backend/series-catalog/internal/dto"
	"github.com/lorebase/lorebase-backend/series-catalog/internal/infrastructure"
)

var (
	log                 *logger.Logger
	searchUseCase       *application.SearchSeriesUseCase
	createSeriesUseCase *application.CreateSeriesUseCase
	getSeriesUseCase    *application.GetSeriesUseCase
)

func init() {
	log = logger.New("series-catalog")

	ctx := context.Background()

	// Load AWS config
	awsRegion := getEnv("AWS_REGION", "us-east-1")
	cfgOpts := []func(*config.LoadOptions) error{
		config.WithRegion(awsRegion),
	}

	// Support local DynamoDB endpoint for development
	if dynamoEndpoint := os.Getenv("DYNAMODB_ENDPOINT"); dynamoEndpoint != "" {
		cfgOpts = append(cfgOpts,
			config.WithEndpointResolverWithOptions(
				aws.EndpointResolverWithOptionsFunc(
					func(service, region string, options ...interface{}) (aws.Endpoint, error) {
						return aws.Endpoint{
							URL:           dynamoEndpoint,
							SigningRegion: awsRegion,
						}, nil
					},
				),
			),
			config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(
				"dummy", "dummy", "dummy",
			)),
		)
		log.Info("Using local DynamoDB endpoint", map[string]interface{}{
			"endpoint": dynamoEndpoint,
		})
	}

	cfg, err := config.LoadDefaultConfig(ctx, cfgOpts...)
	if err != nil {
		log.Error("Failed to load AWS config", err, nil)
		os.Exit(1)
	}

	// Initialize DynamoDB client
	dynamoClient := dynamodb.NewFromConfig(cfg)

	// Get table name
	tableName := sharedaws.LoadTableName()
	if tableName == "" || tableName == "default-table" {
		tableName = os.Getenv("TABLE_NAME")
	}
	if tableName == "" {
		log.Error("TABLE_NAME environment variable is required", nil, nil)
		os.Exit(1)
	}

	// Initialize TMDB API key
	tmdbAPIKey := os.Getenv("TMDB_API_KEY")
	if tmdbAPIKey == "" {
		log.Error("TMDB_API_KEY environment variable is required", nil, nil)
		os.Exit(1)
	}

	// Initialize repository
	repository := infrastructure.NewSeriesDynamoRepository(dynamoClient, tableName)

	// Initialize TMDB client
	tmdbClient := infrastructure.NewHttpTmdbClient(tmdbAPIKey)

	// Initialize use cases
	searchUseCase = application.NewSearchSeriesUseCase(tmdbClient, repository)
	createSeriesUseCase = application.NewCreateSeriesUseCase(tmdbClient, repository)
	cacheTTLDays, _ := strconv.Atoi(getEnv("CACHE_TTL_DAYS", "30"))
	getSeriesUseCase = application.NewGetSeriesUseCase(tmdbClient, repository, cacheTTLDays)

	log.Info("Dependencies initialized successfully", map[string]interface{}{
		"tableName": tableName,
	})
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func handler(ctx context.Context, request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	log.Info("Received request", map[string]interface{}{
		"path":   request.Path,
		"method": request.HTTPMethod,
	})

	// Route handling
	switch request.HTTPMethod {
	case "GET":
		if request.Path == "/search" {
			return handleSearch(ctx, request)
		}
		return handleGetSeries(ctx, request)
	case "POST":
		return handleCreateSeries(ctx, request)
	default:
		return httputil.ErrorResponse(http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Method not allowed"), nil
	}
}

func handleSearch(ctx context.Context, request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	query := request.QueryStringParameters["q"]
	if query == "" {
		return httputil.ErrorResponse(http.StatusBadRequest, "VALIDATION_ERROR", "Query parameter 'q' is required"), nil
	}

	// Parse limit parameter (default to 20)
	limit := 20
	if limitStr := request.QueryStringParameters["limit"]; limitStr != "" {
		if parsedLimit, err := strconv.Atoi(limitStr); err == nil && parsedLimit > 0 {
			limit = parsedLimit
			if limit > 50 {
				limit = 50 // Max limit
			}
		}
	}

	// Execute search use case
	results, err := searchUseCase.Execute(ctx, query, limit)
	if err != nil {
		log.Error("Search failed", err, map[string]interface{}{
			"query": query,
		})
		return httputil.ErrorResponse(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to search series"), nil
	}

	// Build response using DTO
	items := make([]dto.SearchResultResponse, len(results))
	for i, r := range results {
		tmdbID, _ := strconv.Atoi(r.Series.TmdbId)
		genres := []string{}
		if r.Series.Genre != "" {
			genres = []string{string(r.Series.Genre)}
		}
		items[i] = dto.SearchResultResponse{
			TmdbID:     tmdbID,
			Title:      r.Title,
			Overview:   r.Series.Description,
			PosterPath: r.Series.PosterUrl,
			Genres:     genres,
		}
	}
	response := dto.SearchResponse{
		Items: items,
		Query: query,
		Count: len(results),
	}

	body, err := json.Marshal(response)
	if err != nil {
		return httputil.ErrorResponse(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to encode response"), nil
	}

	return events.APIGatewayProxyResponse{
		StatusCode: http.StatusOK,
		Body:       string(body),
	}, nil
}

func handleGetSeries(ctx context.Context, request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	id := strings.TrimPrefix(request.Path, "/")
	if id == "" {
		return httputil.ErrorResponse(http.StatusBadRequest, "VALIDATION_ERROR", "series ID is required"), nil
	}

	series, err := getSeriesUseCase.Execute(ctx, id)
	if err != nil {
		if errors.IsNotFound(err) {
			return httputil.ErrorResponse(http.StatusNotFound, "NOT_FOUND", "Series not found"), nil
		}
		log.Error("Get series failed", err, nil)
		return httputil.ErrorResponse(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to get series"), nil
	}

	body, err := json.Marshal(dto.FromDomain(series))
	if err != nil {
		return httputil.ErrorResponse(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to encode response"), nil
	}

	return events.APIGatewayProxyResponse{
		StatusCode: http.StatusOK,
		Body:       string(body),
	}, nil
}

type createSeriesRequest struct {
	TmdbId int `json:"tmdbId"`
}

func handleCreateSeries(ctx context.Context, request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	// Parse request body
	var req createSeriesRequest
	if err := json.Unmarshal([]byte(request.Body), &req); err != nil {
		return httputil.ErrorResponse(http.StatusBadRequest, "VALIDATION_ERROR", "Invalid JSON body: "+err.Error()), nil
	}

	if req.TmdbId == 0 {
		return httputil.ErrorResponse(http.StatusBadRequest, "VALIDATION_ERROR", "tmdbId is required"), nil
	}

	// Execute create series use case
	series, err := createSeriesUseCase.Execute(ctx, req.TmdbId)
	if err != nil {
		log.Error("Create series failed", err, map[string]interface{}{
			"tmdbId": req.TmdbId,
		})
		return httputil.ErrorResponse(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to create series: "+err.Error()), nil
	}

	// Build response
	body, err := json.Marshal(dto.FromDomain(series))
	if err != nil {
		return httputil.ErrorResponse(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to encode response"), nil
	}

	return events.APIGatewayProxyResponse{
		StatusCode: http.StatusCreated,
		Body:       string(body),
	}, nil
}

func main() {
	lambda.Start(handler)
}
