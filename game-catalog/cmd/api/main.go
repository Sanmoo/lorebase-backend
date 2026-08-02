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
	"github.com/lorebase/lorebase-backend/game-catalog/internal/application"
	"github.com/lorebase/lorebase-backend/game-catalog/internal/domain"
	"github.com/lorebase/lorebase-backend/game-catalog/internal/dto"
	"github.com/lorebase/lorebase-backend/game-catalog/internal/infrastructure"
	"github.com/lorebase/lorebase-backend/game-catalog/internal/ports"
	"github.com/lorebase/lorebase-backend/shared/pkg/errors"
	httputil "github.com/lorebase/lorebase-backend/shared/pkg/http"
	"github.com/lorebase/lorebase-backend/shared/pkg/logger"
)

// Package-level dependencies. The variables are assigned in init() in
// production and overridden by tests via the withGlobals helper. The
// pattern mirrors movie-catalog/cmd/api/main.go. The use cases and
// the port-typed repository are the only handles tests need; the
// concrete DynamoDB client and table name are kept local to init().
var (
	log            *logger.Logger
	searchUseCase  *application.SearchGamesUseCase
	getGameUseCase *application.GetGameUseCase
	gamePortRepo   ports.GameRepository
)

func init() {
	log = logger.New("game-catalog")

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

	tableName := getEnv("TABLE_NAME", "game-catalog-local")

	repository := infrastructure.NewGameDynamoRepository(rawClient, tableName)
	gamePortRepo = repository

	clientID := os.Getenv("TWITCH_CLIENT_ID")
	clientSecret := os.Getenv("TWITCH_CLIENT_SECRET")
	if clientID == "" || clientSecret == "" {
		log.Info("TWITCH_CLIENT_ID and TWITCH_CLIENT_SECRET not set — IGDB-dependent endpoints (/search, /<id>, /games) will be unavailable; /validate will still work", nil)
	} else {
		igdbClient := infrastructure.NewIgdbClient(clientID, clientSecret)

		ttlDays := 30
		if ttlStr := os.Getenv("GAME_CACHE_TTL_DAYS"); ttlStr != "" {
			if parsed, err := strconv.Atoi(ttlStr); err == nil && parsed > 0 {
				ttlDays = parsed
			}
		}

		searchUseCase = application.NewSearchGamesUseCase(repository, igdbClient)
		getGameUseCase = application.NewGetGameUseCase(repository, igdbClient, ttlDays)
	}

	log.Info("Dependencies initialized successfully", map[string]interface{}{
		"tableName":     tableName,
		"igdbAvailable": clientID != "" && clientSecret != "",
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
		case "/games":
			return handleBatchGet(ctx, request)
		case "/validate":
			return handleValidate(ctx, request)
		}
		return handleGetGame(ctx, request)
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
		return httputil.ErrorResponseV2(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to search games"), nil
	}

	items := make([]dto.GameResponse, len(results))
	for i, g := range results {
		items[i] = *dto.FromDomain(g)
	}

	return jsonResponse(http.StatusOK, dto.SearchResponse{
		Items: items,
		Query: query,
		Count: len(results),
		Page:  page,
		Limit: limit,
	})
}

func handleGetGame(ctx context.Context, request events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	if getGameUseCase == nil {
		return httputil.ErrorResponseV2(http.StatusInternalServerError, "INTERNAL_ERROR", "get not configured"), nil
	}
	id := strings.TrimPrefix(request.RawPath, "/")
	if id == "" {
		return httputil.ErrorResponseV2(http.StatusBadRequest, "VALIDATION_ERROR", "game ID is required"), nil
	}

	game, err := getGameUseCase.Execute(ctx, id, "")
	if err != nil {
		if errors.IsNotFound(err) {
			return httputil.ErrorResponseV2(http.StatusNotFound, "NOT_FOUND", "Game not found"), nil
		}
		if log != nil {
			log.Error("Get game failed", err, nil)
		}
		return httputil.ErrorResponseV2(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to get game"), nil
	}

	return jsonResponse(http.StatusOK, dto.FromDomain(game))
}

func handleBatchGet(ctx context.Context, request events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	if getGameUseCase == nil {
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

	gameMap, err := getGameUseCase.GetGamesByIDs(ctx, ids, "")
	if err != nil {
		if log != nil {
			log.Error("batch get games failed", err, nil)
		}
		return httputil.ErrorResponseV2(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to get games batch"), nil
	}

	gameList := make([]dto.GameResponse, 0, len(gameMap))
	for _, id := range ids {
		if g, ok := gameMap[id]; ok {
			gameList = append(gameList, *dto.FromDomain(g))
		}
	}

	return jsonResponse(http.StatusOK, dto.GameBatchResponse{Games: gameList})
}

func handleValidate(ctx context.Context, request events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	params := parseQueryParams(request.RawQueryString)
	mediaID := params["mediaId"]
	if mediaID == "" {
		return httputil.ErrorResponseV2(http.StatusBadRequest, "VALIDATION_ERROR", "query parameter 'mediaId' is required"), nil
	}

	exists := false
	if getGameUseCase != nil {
		// Provider-aware existence check: a missing cache row falls back
		// to the IGDB provider (and warms the cache), so a cold catalog
		// table does not make every game look nonexistent. Any error
		// (provider 404, provider outage) maps to exists=false, keeping
		// the endpoint's contract: it never 5xxes for an unknown game.
		_, err := getGameUseCase.Execute(ctx, mediaID, "")
		exists = err == nil
	} else if gamePortRepo != nil {
		// No provider configured: fall back to the raw cache check.
		_, err := gamePortRepo.GetById(ctx, domain.NewGameId(mediaID))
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
