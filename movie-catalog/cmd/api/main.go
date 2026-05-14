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
	"github.com/lorebase/lorebase-backend/movie-catalog/internal/application"
	"github.com/lorebase/lorebase-backend/movie-catalog/internal/domain"
	"github.com/lorebase/lorebase-backend/movie-catalog/internal/dto"
	"github.com/lorebase/lorebase-backend/movie-catalog/internal/infrastructure"
	sharedaws "github.com/lorebase/lorebase-backend/shared/pkg/aws"
	"github.com/lorebase/lorebase-backend/shared/pkg/errors"
	httputil "github.com/lorebase/lorebase-backend/shared/pkg/http"
	"github.com/lorebase/lorebase-backend/shared/pkg/i18n"
	"github.com/lorebase/lorebase-backend/shared/pkg/logger"
)

var (
	log               *logger.Logger
	searchUseCase     *application.SearchMoviesUseCase
	getMovieUseCase   *application.GetMovieUseCase
	movieRepository   sharedaws.DynamoDBClient
	movieTableName    string
)

func init() {
	log = logger.New("movie-catalog")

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
	movieRepository = rawClient

	tableName := getEnv("TABLE_NAME", "movie-catalog-local")
	movieTableName = tableName

	tmdbAPIKey := os.Getenv("TMDB_API_KEY")
	if tmdbAPIKey == "" {
		log.Error("TMDB_API_KEY environment variable is required", nil, nil)
		os.Exit(1)
	}

	repository := infrastructure.NewMovieDynamoRepository(movieRepository, tableName)
	tmdbClient := infrastructure.NewTmdbMovieClient(tmdbAPIKey)

	searchUseCase = application.NewSearchMoviesUseCase(tmdbClient, repository)

	ttlDays := 30
	if ttlStr := os.Getenv("MOVIE_CACHE_TTL_DAYS"); ttlStr != "" {
		if parsed, err := strconv.Atoi(ttlStr); err == nil && parsed > 0 {
			ttlDays = parsed
		}
	}
	getMovieUseCase = application.NewGetMovieUseCase(repository, tmdbClient, ttlDays)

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

	switch request.RequestContext.HTTP.Method {
	case "GET":
		if request.RawPath == "/search" {
			return handleSearch(ctx, request)
		}
		if request.RawPath == "/series" {
			return handleBatchGet(ctx, request)
		}
		if request.RawPath == "/validate" {
			return handleValidate(ctx, request)
		}
		return handleGetMovie(ctx, request)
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

	limit := 20
	if limitStr := params["limit"]; limitStr != "" {
		if parsedLimit, err := strconv.Atoi(limitStr); err == nil && parsedLimit > 0 {
			limit = parsedLimit
			if limit > 50 {
				limit = 50
			}
		}
	}

	locale := resolveLocale(request)
	results, err := searchUseCase.Execute(ctx, query, limit, locale)
	if err != nil {
		log.Error("Search failed", err, map[string]interface{}{
			"query": query,
		})
		return httputil.ErrorResponseV2(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to search movies"), nil
	}

	items := make([]dto.SearchResultResponse, len(results))
	for i, r := range results {
		tmdbID, _ := strconv.Atoi(r.Movie.TmdbId)
		items[i] = dto.SearchResultResponse{
			TmdbID:       tmdbID,
			Title:        r.Title,
			Overview:     r.Movie.Overview,
			PosterPath:   r.Movie.PosterUrl,
			BackdropPath: r.Movie.BackdropUrl,
			ReleaseDate:  r.Movie.ReleaseDate,
			Runtime:      r.Movie.Runtime,
		}
	}
	response := dto.SearchResponse{
		Items: items,
		Query: query,
		Count: len(results),
	}
	return jsonResponse(http.StatusOK, response)
}

func handleGetMovie(ctx context.Context, request events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	id := strings.TrimPrefix(request.RawPath, "/")
	if id == "" {
		return httputil.ErrorResponseV2(http.StatusBadRequest, "VALIDATION_ERROR", "movie ID is required"), nil
	}

	movie, err := getMovieUseCase.Execute(ctx, id, resolveLocale(request))
	if err != nil {
		if errors.IsNotFound(err) {
			return httputil.ErrorResponseV2(http.StatusNotFound, "NOT_FOUND", "Movie not found"), nil
		}
		log.Error("Get movie failed", err, nil)
		return httputil.ErrorResponseV2(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to get movie"), nil
	}

	return jsonResponse(http.StatusOK, dto.FromDomain(movie))
}

func handleBatchGet(ctx context.Context, request events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	params := parseQueryParams(request.RawQueryString)
	idsParam := params["ids"]
	if idsParam == "" {
		return httputil.ErrorResponseV2(http.StatusBadRequest, "VALIDATION_ERROR", "query parameter 'ids' is required"), nil
	}

	rawIDs := strings.Split(idsParam, ",")
	if len(rawIDs) > 200 {
		return httputil.ErrorResponseV2(http.StatusBadRequest, "VALIDATION_ERROR", "too many ids, max 200"), nil
	}

	ids := make([]domain.MovieId, 0, len(rawIDs))
	for _, id := range rawIDs {
		id = strings.TrimSpace(id)
		if id != "" {
			ids = append(ids, domain.NewMovieId(id))
		}
	}

	repository := infrastructure.NewMovieDynamoRepository(movieRepository, movieTableName)
	movieMap, err := repository.BatchGetByIDs(ctx, ids)
	if err != nil {
		log.Error("batch get movies failed", err, nil)
		return httputil.ErrorResponseV2(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to get movies batch"), nil
	}

	movieList := make([]dto.MovieResponse, 0, len(movieMap))
	for _, id := range ids {
		if movie, ok := movieMap[id]; ok {
			movieList = append(movieList, *dto.FromDomain(movie))
		}
	}

	return jsonResponse(http.StatusOK, dto.MovieBatchResponse{Movies: movieList})
}

func handleValidate(ctx context.Context, request events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	params := parseQueryParams(request.RawQueryString)
	mediaID := params["mediaId"]
	if mediaID == "" {
		return httputil.ErrorResponseV2(http.StatusBadRequest, "VALIDATION_ERROR", "query parameter 'mediaId' is required"), nil
	}

	repository := infrastructure.NewMovieDynamoRepository(movieRepository, movieTableName)
	_, err := repository.GetById(ctx, domain.NewMovieId(mediaID))
	exists := err == nil

	return jsonResponse(http.StatusOK, map[string]bool{"exists": exists})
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
