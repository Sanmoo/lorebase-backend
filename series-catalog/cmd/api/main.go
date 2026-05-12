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
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/lorebase/lorebase-backend/series-catalog/internal/application"
	"github.com/lorebase/lorebase-backend/series-catalog/internal/dto"
	"github.com/lorebase/lorebase-backend/series-catalog/internal/infrastructure"
	sharedaws "github.com/lorebase/lorebase-backend/shared/pkg/aws"
	"github.com/lorebase/lorebase-backend/shared/pkg/errors"
	httputil "github.com/lorebase/lorebase-backend/shared/pkg/http"
	"github.com/lorebase/lorebase-backend/shared/pkg/i18n"
	"github.com/lorebase/lorebase-backend/shared/pkg/logger"
)

var (
	log              *logger.Logger
	searchUseCase    *application.SearchSeriesUseCase
	getSeriesUseCase *application.GetSeriesUseCase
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
	ttlDays := sharedaws.LoadCacheTTLDays()
	getSeriesUseCase = application.NewGetSeriesUseCase(tmdbClient, repository, ttlDays)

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

func handler(ctx context.Context, request events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	log.Info("Received request", map[string]interface{}{
		"path":   request.RawPath,
		"method": request.RequestContext.HTTP.Method,
	})

	// Route handling
	switch request.RequestContext.HTTP.Method {
	case "GET":
		if request.RawPath == "/search" {
			return handleSearch(ctx, request)
		}
		if request.RawPath == "/series" {
			return handleGetSeriesBatch(ctx, request)
		}
		return handleGetSeries(ctx, request)
	default:
		return httputil.ErrorResponseV2(http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Method not allowed"), nil
	}
}

func handleSearch(ctx context.Context, request events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	params := parseQueryParams(request.RawQueryString)
	query := params["q"]
	if query == "" {
		return httputil.ErrorResponseV2(http.StatusBadRequest, "VALIDATION_ERROR", "Query parameter 'q' is required"), nil
	}

	// Parse limit parameter (default to 20)
	limit := 20
	if limitStr := params["limit"]; limitStr != "" {
		if parsedLimit, err := strconv.Atoi(limitStr); err == nil && parsedLimit > 0 {
			limit = parsedLimit
			if limit > 50 {
				limit = 50 // Max limit
			}
		}
	}

	// Execute search use case
	locale := resolveLocale(request)
	results, err := searchUseCase.Execute(ctx, query, limit, locale)
	if err != nil {
		log.Error("Search failed", err, map[string]interface{}{
			"query": query,
		})
		return httputil.ErrorResponseV2(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to search series"), nil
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
			TmdbID:       tmdbID,
			Title:        r.Title,
			Overview:     r.Series.Description,
			PosterPath:   r.Series.PosterUrl,
			BackdropPath: r.Series.BackdropUrl,
			FirstAirDate: r.Series.FirstAirDate,
			Genres:       genres,
			Networks:     r.Series.Networks,
			SeasonCount:  r.Series.TotalSeasons,
		}
		if r.Series.TmdbEnrichment != nil {
			e := r.Series.TmdbEnrichment
			items[i].VoteAverage = e.VoteAverage
			items[i].VoteCount = e.VoteCount
			items[i].Popularity = e.Popularity
			items[i].OriginCountry = e.OriginCountry
		}
	}
	response := dto.SearchResponse{
		Items: items,
		Query: query,
		Count: len(results),
	}

	body, err := json.Marshal(response)
	if err != nil {
		return httputil.ErrorResponseV2(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to encode response"), nil
	}

	return events.APIGatewayV2HTTPResponse{
		StatusCode: http.StatusOK,
		Body:       string(body),
	}, nil
}

func handleGetSeriesBatch(ctx context.Context, request events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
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

	seriesMap, err := getSeriesUseCase.GetSeriesByIDs(ctx, ids, resolveLocale(request))
	if err != nil {
		log.Error("batch get series failed", err, nil)
		return httputil.ErrorResponseV2(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to get series batch"), nil
	}

	seriesList := make([]dto.SeriesResponse, 0, len(seriesMap))
	for _, id := range ids {
		if series, ok := seriesMap[id]; ok {
			seriesList = append(seriesList, *dto.FromDomain(series))
		}
	}

	response := dto.SeriesBatchResponse{Series: seriesList}
	body, err := json.Marshal(response)
	if err != nil {
		return httputil.ErrorResponseV2(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to encode response"), nil
	}

	return events.APIGatewayV2HTTPResponse{
		StatusCode: http.StatusOK,
		Body:       string(body),
	}, nil
}

func handleGetSeries(ctx context.Context, request events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	id := strings.TrimPrefix(request.RawPath, "/")
	if id == "" {
		return httputil.ErrorResponseV2(http.StatusBadRequest, "VALIDATION_ERROR", "series ID is required"), nil
	}

	series, err := getSeriesUseCase.Execute(ctx, id, resolveLocale(request))
	if err != nil {
		if errors.IsNotFound(err) {
			return httputil.ErrorResponseV2(http.StatusNotFound, "NOT_FOUND", "Series not found"), nil
		}
		log.Error("Get series failed", err, nil)
		return httputil.ErrorResponseV2(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to get series"), nil
	}

	body, err := json.Marshal(dto.FromDomain(series))
	if err != nil {
		return httputil.ErrorResponseV2(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to encode response"), nil
	}

	return events.APIGatewayV2HTTPResponse{
		StatusCode: http.StatusOK,
		Body:       string(body),
	}, nil
}

func resolveLocale(request events.APIGatewayV2HTTPRequest) string {
	if locale := request.QueryStringParameters["locale"]; locale != "" {
		return i18n.ParseAcceptLanguage(locale, "pt-BR", "pt-BR", "en-US", "es")
	}
	if headers := request.Headers; headers != nil {
		locale := headers["accept-language"]
		if locale == "" {
			locale = headers["Accept-Language"]
		}
		if locale != "" {
			return i18n.ParseAcceptLanguage(locale, "pt-BR", "pt-BR", "en-US", "es")
		}
	}
	return "pt-BR"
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

func main() {
	lambda.Start(handler)
}
