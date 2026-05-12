package main

import (
	"context"
	"encoding/json"
	stderrors "errors"
	"fmt"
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
	"github.com/lorebase/lorebase-backend/shared/pkg/auth"
	"github.com/lorebase/lorebase-backend/shared/pkg/errors"
	sharedhttp "github.com/lorebase/lorebase-backend/shared/pkg/http"
	"github.com/lorebase/lorebase-backend/shared/pkg/logger"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/application"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/entity"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/infrastructure"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/ports"
)

// Global dependencies initialized in init()
var (
	startTrackingUseCase  *application.StartTrackingUseCase
	updateProgressUseCase *application.UpdateProgressUseCase
	rateSeriesUseCase     *application.RateSeriesUseCase
	listTrackingUseCase   *application.ListTrackingUseCase
	trackingRepo          ports.TrackingRepository
	seriesCatalogClient   ports.SeriesCatalogClient
	trackingCache         *infrastructure.TrackingCache
	log                   *logger.Logger
)

func init() {
	log = logger.New("user-tracking")

	ctx := context.Background()

	// AWS region
	awsRegion := os.Getenv("AWS_REGION")
	if awsRegion == "" {
		awsRegion = "us-east-1"
	}

	// Load AWS config with optional local endpoint support
	cfgOpts := []func(*config.LoadOptions) error{
		config.WithRegion(awsRegion),
	}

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
		panic("failed to load AWS config: " + err.Error())
	}

	// Initialize DynamoDB client
	dynamoClient := dynamodb.NewFromConfig(cfg)

	// Get table name from environment
	tableName := os.Getenv("TABLE_NAME")
	if tableName == "" {
		tableName = "user-tracking" // default
	}

	// Initialize repository
	trackingRepo = infrastructure.NewTrackingDynamoRepository(dynamoClient, tableName)

	// Initialize SeriesCatalogClient
	var errClient error
	seriesCatalogClient, errClient = infrastructure.NewSeriesCatalogClient()
	if errClient != nil {
		// Log warning but don't panic - client will validate at runtime
		seriesCatalogClient = nil
	}

	trackingCache = infrastructure.NewTrackingCache()

	// Initialize use cases
	startTrackingUseCase = application.NewStartTrackingUseCase(trackingRepo, seriesCatalogClient)
	updateProgressUseCase = application.NewUpdateProgressUseCase(trackingRepo)
	rateSeriesUseCase = application.NewRateSeriesUseCase(trackingRepo)
	listTrackingUseCase = application.NewListTrackingUseCase(trackingRepo)
}

// Handler is the main Lambda handler
func Handler(ctx context.Context, request events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	// Extract user ID from request context (provided by Cognito Authorizer)
	userId, err := extractUserId(request)
	if err != nil {
		log.Error("auth failed", err, nil)
		return sharedhttp.ErrorResponseV2(http.StatusUnauthorized, "UNAUTHORIZED", "Invalid or expired token"), nil
	}

	// Route based on HTTP method and path
	path := request.RawPath
	method := request.RequestContext.HTTP.Method

	// Remove base path if present
	path = strings.TrimPrefix(path, "/tracking")
	path = strings.TrimPrefix(path, "/")

	switch method {
	case "GET":
		if path == "" {
			return handleListTracking(ctx, userId, request)
		}
		return handleGetTracking(ctx, userId, path)
	case "POST":
		if path == "" {
			return handleStartTracking(ctx, userId, request)
		}
	case "PUT":
		if path != "" {
			return handleUpdateProgress(ctx, userId, path, request)
		}
	case "DELETE":
		if path != "" {
			return handleDeleteTracking(ctx, userId, path)
		}
	}

	return sharedhttp.ErrorResponseV2(http.StatusNotFound, "NOT_FOUND", "endpoint not found"), nil
}

func extractUserId(request events.APIGatewayV2HTTPRequest) (string, error) {
	authHeader := request.Headers["authorization"]
	if authHeader == "" {
		authHeader = request.Headers["Authorization"]
	}

	if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") && !strings.HasPrefix(authHeader, "bearer ") {
		if xfa := request.Headers["x-forwarded-authorization"]; xfa != "" {
			authHeader = xfa
		}
	}

	if authHeader != "" {
		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		tokenString = strings.TrimPrefix(tokenString, "bearer ")
		claims, err := auth.ValidateToken(tokenString)
		if err != nil {
			return "", fmt.Errorf("invalid token: %w", err)
		}
		return claims.Sub, nil
	}

	// In production with API Gateway + Cognito Authorizer, the authorizer context is populated
	if request.RequestContext.Authorizer != nil {
		if request.RequestContext.Authorizer.JWT != nil {
			if sub, ok := request.RequestContext.Authorizer.JWT.Claims["sub"]; ok {
				return sub, nil
			}
		}
	}

	return "", stderrors.New("missing authorization header")
}

// handleListTracking handles GET /tracking
func handleListTracking(ctx context.Context, userId string, request events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	userIdVo := valueobject.NewUserId(userId)
	params := parseQueryParams(request.RawQueryString)

	// Parse optional status filter
	var statusFilter *domain.TrackingStatus
	if statusParam := params["status"]; statusParam != "" {
		status := domain.TrackingStatus(statusParam)
		if status.IsValid() {
			statusFilter = &status
		}
	}

	page := 1
	pageSize := 20
	if p, err := strconv.Atoi(params["page"]); err == nil && p > 0 {
		page = p
	}
	if ps, err := strconv.Atoi(params["pageSize"]); err == nil && ps > 0 {
		pageSize = ps
	}

	includeSeries := params["includeSeries"] == "true"

	locale := resolveLocale(request)

	cacheKey := fmt.Sprintf("%s:%s:%t:%s", userId, params["status"], includeSeries, locale)
	if shouldUseTrackingCache() {
		if cached := trackingCache.Get(cacheKey); cached != nil {
			return successResponseFromBytes(cached)
		}
	}

	input := application.ListTrackingInput{
		UserId:   userIdVo,
		Status:   statusFilter,
		Page:     page,
		PageSize: pageSize,
	}

	output, err := listTrackingUseCase.Execute(ctx, input)
	if err != nil {
		return mapErrorToResponse(err), nil
	}

	// Build series map if enrichment requested
	var seriesMap map[string]ports.SeriesDTO
	if includeSeries && len(output.Items) > 0 && seriesCatalogClient != nil {
		ids := make([]valueobject.SeriesId, len(output.Items))
		for i, tracking := range output.Items {
			ids[i] = tracking.SeriesId
		}
		seriesList, err := seriesCatalogClient.GetSeriesByIDs(ctx, ids, locale)
		if err != nil {
			log.Error("failed to enrich series", err, nil)
		} else {
			seriesMap = make(map[string]ports.SeriesDTO, len(seriesList))
			for _, s := range seriesList {
				seriesMap[strconv.Itoa(s.TmdbID)] = s
			}
		}
	}

	// Convert entities to DTOs
	items := make([]map[string]interface{}, len(output.Items))
	for i, tracking := range output.Items {
		items[i] = trackingResponseDTO(tracking)
		if seriesMap != nil {
			if s, ok := seriesMap[tracking.SeriesId.String()]; ok {
				items[i]["series"] = s
			} else {
				items[i]["series"] = nil
			}
		}
	}

	response := map[string]interface{}{
		"items":      items,
		"totalCount": output.TotalCount,
		"page":       output.Page,
		"pageSize":   output.PageSize,
	}

	responseBody, marshalErr := json.Marshal(response)
	if marshalErr == nil && output.TotalCount > 0 && shouldUseTrackingCache() {
		trackingCache.Set(cacheKey, responseBody)
	}

	return successResponseFromBytes(responseBody)
}

// handleGetTracking handles GET /tracking/{seriesId}
func handleGetTracking(ctx context.Context, userId string, seriesId string) (events.APIGatewayV2HTTPResponse, error) {
	userIdVo := valueobject.NewUserId(userId)
	seriesIdVo := valueobject.NewSeriesId(seriesId)

	// Get tracking from repository
	tracking, err := trackingRepo.GetByUserAndSeries(ctx, userIdVo, seriesIdVo)
	if err != nil {
		return mapErrorToResponse(err), nil
	}

	return successResponse(trackingResponseDTO(tracking))
}

// handleStartTracking handles POST /tracking
func handleStartTracking(ctx context.Context, userId string, request events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	var body struct {
		SeriesId string `json:"seriesId"`
		Status   string `json:"status"`
	}

	if err := json.Unmarshal([]byte(request.Body), &body); err != nil {
		return sharedhttp.ErrorResponseV2(http.StatusBadRequest, "VALIDATION_ERROR", "Invalid request body"), nil
	}

	if body.SeriesId == "" {
		return sharedhttp.ErrorResponseV2(http.StatusBadRequest, "VALIDATION_ERROR", "seriesId is required"), nil
	}

	status := domain.TrackingStatus(body.Status)
	if !status.IsValid() {
		return sharedhttp.ErrorResponseV2(http.StatusBadRequest, "VALIDATION_ERROR", "invalid status"), nil
	}

	input := application.StartTrackingInput{
		UserId:   valueobject.NewUserId(userId),
		SeriesId: valueobject.NewSeriesId(body.SeriesId),
		Status:   status,
	}

	output, err := startTrackingUseCase.Execute(ctx, input)
	if err != nil {
		return mapErrorToResponse(err), nil
	}

	trackingCache.InvalidateByUser(userId)
	return successResponseWithStatus(trackingResponseDTO(output.Tracking), http.StatusCreated)
}

// handleUpdateProgress handles PUT /tracking/{seriesId}
func handleUpdateProgress(ctx context.Context, userId string, seriesId string, request events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	userIdVo := valueobject.NewUserId(userId)
	seriesIdVo := valueobject.NewSeriesId(seriesId)

	// First, find the tracking entry to get its ID
	existing, err := trackingRepo.GetByUserAndSeries(ctx, userIdVo, seriesIdVo)
	if err != nil {
		return mapErrorToResponse(err), nil
	}

	var body struct {
		Status        *string                  `json:"status,omitempty"`
		SeriesRating  *int                     `json:"seriesRating,omitempty"`
		SeriesReview  *string                  `json:"seriesReview,omitempty"`
		SeasonRatings []map[string]interface{} `json:"seasonRatings,omitempty"`
	}

	if err := json.Unmarshal([]byte(request.Body), &body); err != nil {
		return sharedhttp.ErrorResponseV2(http.StatusBadRequest, "VALIDATION_ERROR", "Invalid request body"), nil
	}

	input := application.UpdateProgressInput{
		TrackingId: valueobject.NewTrackingId(existing.TrackingId.String()),
	}

	// Parse optional status
	if body.Status != nil {
		status := domain.TrackingStatus(*body.Status)
		if !status.IsValid() {
			return sharedhttp.ErrorResponseV2(http.StatusBadRequest, "VALIDATION_ERROR", "invalid status"), nil
		}
		input.Status = &status
	}

	// Parse series rating
	if body.SeriesRating != nil {
		input.SeriesRating = body.SeriesRating
	}

	// Parse series review
	if body.SeriesReview != nil {
		input.SeriesReview = body.SeriesReview
	}

	// Parse season ratings
	for _, sr := range body.SeasonRatings {
		seasonNum, ok1 := sr["seasonNumber"].(float64)
		rating, ok2 := sr["rating"].(float64)
		if ok1 && ok2 {
			seasonRating, err := valueobject.NewSeasonRating(int(seasonNum), int(rating))
			if err != nil {
				return sharedhttp.ErrorResponseV2(http.StatusBadRequest, "VALIDATION_ERROR", "Invalid season rating"), nil
			}
			input.SeasonRatings = append(input.SeasonRatings, *seasonRating)
		}
	}

	output, err := updateProgressUseCase.Execute(ctx, input)
	if err != nil {
		return mapErrorToResponse(err), nil
	}

	trackingCache.InvalidateByUser(userId)
	return successResponse(trackingResponseDTO(output.Tracking))
}

// handleDeleteTracking handles DELETE /tracking/{seriesId}
func handleDeleteTracking(ctx context.Context, userId string, seriesId string) (events.APIGatewayV2HTTPResponse, error) {
	userIdVo := valueobject.NewUserId(userId)
	seriesIdVo := valueobject.NewSeriesId(seriesId)

	// First, find the tracking entry to get its ID
	existing, err := trackingRepo.GetByUserAndSeries(ctx, userIdVo, seriesIdVo)
	if err != nil {
		return mapErrorToResponse(err), nil
	}

	// Delete the tracking entry
	if err := trackingRepo.Delete(ctx, existing.TrackingId); err != nil {
		return mapErrorToResponse(err), nil
	}

	trackingCache.InvalidateByUser(userId)
	return successResponseWithStatus(map[string]string{"message": "deleted"}, http.StatusOK)
}

// mapErrorToResponse maps domain errors to HTTP responses
func mapErrorToResponse(err error) events.APIGatewayV2HTTPResponse {
	if domainErr, ok := err.(*errors.DomainError); ok {
		switch domainErr.Code {
		case "NOT_FOUND":
			return sharedhttp.ErrorResponseV2(http.StatusNotFound, domainErr.Code, domainErr.Message)
		case "VALIDATION_ERROR":
			return sharedhttp.ErrorResponseV2(http.StatusBadRequest, domainErr.Code, domainErr.Message)
		case "CONFLICT":
			return sharedhttp.ErrorResponseV2(http.StatusConflict, domainErr.Code, domainErr.Message)
		default:
			return sharedhttp.ErrorResponseV2(http.StatusInternalServerError, domainErr.Code, domainErr.Message)
		}
	}
	log.Error("internal error", err, nil)
	return sharedhttp.ErrorResponseV2(http.StatusInternalServerError, "INTERNAL_ERROR", "Internal server error")
}

// successResponse returns a successful response with 200 OK
func successResponseFromBytes(body []byte) (events.APIGatewayV2HTTPResponse, error) {
	return events.APIGatewayV2HTTPResponse{
		StatusCode: http.StatusOK,
		Body:       string(body),
		Headers: map[string]string{
			"Content-Type": "application/json",
		},
	}, nil
}

func successResponse(data interface{}) (events.APIGatewayV2HTTPResponse, error) {
	return successResponseWithStatus(data, http.StatusOK)
}

// successResponseWithStatus returns a successful response with specified status
func successResponseWithStatus(data interface{}, status int) (events.APIGatewayV2HTTPResponse, error) {
	body, err := json.Marshal(data)
	if err != nil {
		return sharedhttp.ErrorResponseV2(http.StatusInternalServerError, "INTERNAL_ERROR", "failed to marshal response"), nil
	}

	return events.APIGatewayV2HTTPResponse{
		StatusCode: status,
		Body:       string(body),
		Headers: map[string]string{
			"Content-Type": "application/json",
		},
	}, nil
}

// trackingResponseDTO converts a TrackedSeries entity to a response DTO
func trackingResponseDTO(t *entity.TrackedSeries) map[string]interface{} {
	seasonRatings := make([]map[string]interface{}, len(t.SeasonRatings))
	for i, sr := range t.SeasonRatings {
		seasonRatings[i] = map[string]interface{}{
			"seasonNumber": sr.SeasonNumber,
			"rating":       sr.Rating,
			"ratedAt":      sr.RatedAt,
		}
	}

	response := map[string]interface{}{
		"trackingId":    t.TrackingId.String(),
		"userId":        t.UserId.String(),
		"seriesId":      t.SeriesId.String(),
		"status":        string(t.Status),
		"seriesReview":  t.SeriesReview,
		"seasonRatings": seasonRatings,
		"addedAt":       t.AddedAt,
		"lastUpdated":   t.LastUpdated,
	}

	if t.SeriesRating != nil {
		response["seriesRating"] = *t.SeriesRating
	}

	return response
}

func shouldUseTrackingCache() bool {
	return os.Getenv("AWS_LAMBDA_FUNCTION_NAME") == ""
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

func resolveLocale(request events.APIGatewayV2HTTPRequest) string {
	locale := request.Headers["accept-language"]
	if locale == "" {
		locale = request.Headers["Accept-Language"]
	}
	if locale == "" {
		return "pt-BR"
	}
	return locale
}

func main() {
	lambda.Start(Handler)
}
