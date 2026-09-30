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
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/lorebase/lorebase-backend/shared/pkg/auth"
	sharedaws "github.com/lorebase/lorebase-backend/shared/pkg/aws"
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

const maxSummaryBatchSize = 50

var (
	updateProgressUseCase     *application.UpdateProgressUseCase
	listTrackingUseCase       *application.ListTrackingUseCase
	listPublicTrackingUseCase *application.ListPublicTrackingUseCase
	getSummaryUseCase         *application.GetSummaryUseCase
	trackingRepo              ports.TrackingRepository
	summaryRepo               ports.SummaryRepository
	summaryQueue              ports.SummaryRefreshQueue
	summaryDebounceSeconds    int
	seriesCatalogClient       ports.CatalogClient
	movieCatalogClient        ports.CatalogClient
	gameCatalogClient         ports.CatalogClient
	bookCatalogClient         ports.CatalogClient
	trackingCache             *infrastructure.TrackingCache
	log                       *logger.Logger
)

func init() {
	log = logger.New("user-tracking")

	ctx := context.Background()

	awsRegion := os.Getenv("AWS_REGION")
	if awsRegion == "" {
		awsRegion = "us-east-1"
	}

	cfgOpts := []func(*config.LoadOptions) error{
		config.WithRegion(awsRegion),
	}

	if dynamoEndpoint := os.Getenv("DYNAMODB_ENDPOINT"); dynamoEndpoint != "" {
		cfgOpts = append(cfgOpts,
			config.WithEndpointResolverWithOptions(
				aws.EndpointResolverWithOptionsFunc(
					func(service, region string, options ...interface{}) (aws.Endpoint, error) {
						if service != dynamodb.ServiceID {
							return aws.Endpoint{}, &aws.EndpointNotFoundError{}
						}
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

	dynamoClient := dynamodb.NewFromConfig(cfg)

	tableName := os.Getenv("TABLE_NAME")
	if tableName == "" {
		tableName = "user-tracking"
	}

	trackingRepo = infrastructure.NewTrackingDynamoRepository(dynamoClient, tableName)
	summaryDebounceSeconds = envSQSDelaySeconds("SUMMARY_DEBOUNCE_SECONDS", 30)
	summaryRepo = infrastructure.NewSummaryDynamoRepository(dynamoClient, tableName)
	if queueURL := os.Getenv("SUMMARY_REFRESH_QUEUE_URL"); queueURL != "" {
		summaryQueue = infrastructure.NewSQSSummaryRefreshQueue(sqs.NewFromConfig(cfg), queueURL)
	}

	lambdaClient, err := sharedaws.NewLambdaClient(cfg)
	if err != nil {
		lambdaClient = nil
	}

	seriesCatalogURL := os.Getenv("SERIES_CATALOG_URL")
	if seriesCatalogURL != "" && lambdaClient != nil {
		seriesCatalogClient = infrastructure.NewSeriesCatalogClient(lambdaClient, seriesCatalogURL)
	}

	movieCatalogURL := os.Getenv("MOVIE_CATALOG_URL")
	if movieCatalogURL != "" && lambdaClient != nil {
		movieCatalogClient = infrastructure.NewMovieCatalogClient(lambdaClient, movieCatalogURL)
	}

	gameCatalogURL := os.Getenv("GAME_CATALOG_URL")
	if gameCatalogURL != "" && lambdaClient != nil {
		gameCatalogClient = infrastructure.NewGameCatalogClient(lambdaClient, gameCatalogURL)
	}

	bookCatalogURL := os.Getenv("BOOK_CATALOG_URL")
	if bookCatalogURL != "" && lambdaClient != nil {
		bookCatalogClient = infrastructure.NewBookCatalogClient(lambdaClient, bookCatalogURL)
	}

	if socialContextURL := os.Getenv("SOCIAL_CONTEXT_URL"); socialContextURL != "" && lambdaClient != nil {
		trackingRepo = infrastructure.NewTrackingDynamoRepositoryWithPublisher(
			dynamoClient,
			tableName,
			infrastructure.NewSocialContextPublisher(lambdaClient, socialContextURL),
		)
	}

	trackingCache = infrastructure.NewTrackingCache()

	updateProgressUseCase = application.NewUpdateProgressUseCase(trackingRepo)
	listTrackingUseCase = application.NewListTrackingUseCase(trackingRepo)
	listPublicTrackingUseCase = application.NewListPublicTrackingUseCase(trackingRepo)
	getSummaryUseCase = application.NewGetSummaryUseCase(trackingRepo, seriesCatalogClient, movieCatalogClient, gameCatalogClient, bookCatalogClient, summaryRepo, summaryQueue, summaryDebounceSeconds)
}

func envInt(name string, fallback int) int {
	if v, err := strconv.Atoi(os.Getenv(name)); err == nil && v > 0 {
		return v
	}
	return fallback
}

func envSQSDelaySeconds(name string, fallback int) int {
	return sqsDelaySecondsFromValue(name, os.Getenv(name), fallback)
}

func sqsDelaySecondsFromValue(name, raw string, fallback int) int {
	const (
		defaultFallback = 30
		maxDelay        = 900
	)
	if fallback <= 0 {
		fallback = defaultFallback
	}
	if fallback > maxDelay {
		fallback = maxDelay
	}
	if raw == "" {
		return fallback
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value <= 0 {
		logInvalidSQSDelay(name, raw, fallback)
		return fallback
	}
	if value > maxDelay {
		logInvalidSQSDelay(name, raw, maxDelay)
		return maxDelay
	}
	return value
}

func logInvalidSQSDelay(name, raw string, using int) {
	if log == nil {
		return
	}
	log.Info("invalid SQS delay seconds; using safe value", map[string]interface{}{
		"name":  name,
		"value": raw,
		"using": using,
	})
}

func scheduleSummaryRefresh(ctx context.Context, userId string) {
	if summaryRepo == nil || summaryQueue == nil {
		return
	}
	now := time.Now().UTC()
	delay := sqsDelaySecondsFromValue("SUMMARY_DEBOUNCE_SECONDS", strconv.Itoa(summaryDebounceSeconds), 30)
	userIdVo := valueobject.NewUserId(userId)
	if err := summaryRepo.MarkDirty(ctx, userIdVo, now, now.Add(time.Duration(delay)*time.Second)); err != nil {
		log.Error("failed to mark summary dirty", err, map[string]interface{}{"userId": userId})
		return
	}
	if err := summaryQueue.EnqueueSummaryRefresh(ctx, userIdVo, int32(delay)); err != nil {
		log.Error("failed to enqueue summary refresh", err, map[string]interface{}{"userId": userId})
	}
}

func Handler(ctx context.Context, request events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	path := request.RawPath
	method := request.RequestContext.HTTP.Method

	path = strings.TrimPrefix(path, "/tracking")
	path = strings.TrimPrefix(path, "/")

	if path == "internal/summaries" && method == http.MethodPost {
		return handleGetSummaries(ctx, request)
	}

	if strings.HasPrefix(path, "internal/summary/") {
		targetUserId := strings.TrimPrefix(path, "internal/summary/")
		return handleGetSummary(ctx, targetUserId)
	}

	userId, err := extractUserId(request)
	if err != nil {
		log.Error("auth failed", err, nil)
		return sharedhttp.ErrorResponseV2(http.StatusUnauthorized, "UNAUTHORIZED", "Invalid or expired token"), nil
	}

	// Internal public tracking route — check BEFORE the general /tracking routing
	if strings.HasPrefix(path, "users/") && strings.HasSuffix(path, "/tracking") && method == "GET" {
		parts := strings.Split(path, "/")
		if len(parts) == 3 {
			return handleListPublicTracking(ctx, parts[1], request)
		}
	}

	switch method {
	case "GET":
		if path == "" {
			return handleListTracking(ctx, userId, request)
		}
		return handleGetTracking(ctx, userId, path, request)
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
			return handleDeleteTracking(ctx, userId, path, request)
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
		} else if xfa := request.Headers["X-Forwarded-Authorization"]; xfa != "" {
			authHeader = xfa
		} else if xla := request.Headers["x-lorebase-authorization"]; xla != "" {
			authHeader = xla
		} else if xla := request.Headers["X-Lorebase-Authorization"]; xla != "" {
			authHeader = xla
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

	if request.RequestContext.Authorizer != nil {
		if request.RequestContext.Authorizer.JWT != nil {
			if sub, ok := request.RequestContext.Authorizer.JWT.Claims["sub"]; ok {
				return sub, nil
			}
		}
	}

	return "", stderrors.New("missing authorization header")
}

func handleListTracking(ctx context.Context, userId string, request events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	userIdVo := valueobject.NewUserId(userId)
	params := parseQueryParams(request.RawQueryString)
	if sortBy, present := params["sortBy"]; present && sortBy == "" {
		return sharedhttp.ErrorResponseV2(http.StatusBadRequest, "VALIDATION_ERROR", "sortBy must be rating when provided"), nil
	}

	var statusFilter *domain.TrackingStatus
	if statusParam := params["status"]; statusParam != "" {
		status := domain.TrackingStatus(strings.ToUpper(strings.TrimSpace(statusParam)))
		if status.IsValid() {
			statusFilter = &status
		}
	}

	var mediaTypeFilter *valueobject.MediaType
	if mediaTypeParam := params["mediaType"]; mediaTypeParam != "" {
		mt, ok := valueobject.ParseMediaType(mediaTypeParam)
		if ok {
			mediaTypeFilter = &mt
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

	cursor := params["cursor"]

	if statusFilter != nil && mediaTypeFilter != nil && !statusFilter.IsValidForMediaType(*mediaTypeFilter) {
		return sharedhttp.ErrorResponseV2(http.StatusBadRequest, "VALIDATION_ERROR", "invalid status for mediaType"), nil
	}

	includeMedia := params["includeMedia"] == "true"

	locale := resolveLocale(request)

	cacheKey := fmt.Sprintf("%s:%s:%t:%s:%s:%s:%d:%d:%s", userId, params["status"], includeMedia, locale, params["mediaType"], params["sortBy"], page, pageSize, cursor)
	if shouldUseTrackingCache() {
		if cached := trackingCache.Get(cacheKey); cached != nil {
			return successResponseFromBytes(cached)
		}
	}

	input := application.ListTrackingInput{
		SortBy:    params["sortBy"],
		UserId:    userIdVo,
		Status:    statusFilter,
		MediaType: mediaTypeFilter,
		Cursor:    cursor,
		Page:      page,
		PageSize:  pageSize,
	}

	output, err := listTrackingUseCase.Execute(ctx, input)
	if err != nil {
		return mapErrorToResponse(err), nil
	}

	var mediaMap map[string]ports.CatalogDTO
	if includeMedia && len(output.Items) > 0 {
		seriesIDs := make([]valueobject.MediaId, 0)
		movieIDs := make([]valueobject.MediaId, 0)
		gameIDs := make([]valueobject.MediaId, 0)
		bookIDs := make([]valueobject.MediaId, 0)
		for _, tracking := range output.Items {
			switch tracking.MediaType {
			case valueobject.MediaTypeSeries:
				seriesIDs = append(seriesIDs, tracking.MediaId)
			case valueobject.MediaTypeMovie:
				movieIDs = append(movieIDs, tracking.MediaId)
			case valueobject.MediaTypeGame:
				gameIDs = append(gameIDs, tracking.MediaId)
			case valueobject.MediaTypeBook:
				bookIDs = append(bookIDs, tracking.MediaId)
			}
		}

		// Duplicated tracking rows for the same media (legacy SK + new SK)
		// would send duplicate ids to the catalog batch endpoints, which
		// reject duplicate DynamoDB keys and fail the whole enrichment —
		// blanking the entire dashboard section. Collapse them first.
		seriesIDs = dedupeMediaIds(seriesIDs)
		movieIDs = dedupeMediaIds(movieIDs)
		gameIDs = dedupeMediaIds(gameIDs)
		bookIDs = dedupeMediaIds(bookIDs)

		mediaMap = make(map[string]ports.CatalogDTO)

		if len(seriesIDs) > 0 && seriesCatalogClient != nil {
			result, err := seriesCatalogClient.GetMediaByIDs(ctx, seriesIDs, valueobject.MediaTypeSeries, locale)
			if err != nil {
				log.Error("failed to enrich series", err, nil)
			} else {
				for k, v := range result {
					mediaMap[k] = v
				}
			}
		}

		if len(movieIDs) > 0 && movieCatalogClient != nil {
			result, err := movieCatalogClient.GetMediaByIDs(ctx, movieIDs, valueobject.MediaTypeMovie, locale)
			if err != nil {
				log.Error("failed to enrich movies", err, nil)
			} else {
				for k, v := range result {
					mediaMap[k] = v
				}
			}
		}

		if len(gameIDs) > 0 && gameCatalogClient != nil {
			result, err := gameCatalogClient.GetMediaByIDs(ctx, gameIDs, valueobject.MediaTypeGame, locale)
			if err != nil {
				log.Error("failed to enrich games", err, nil)
			} else {
				for k, v := range result {
					mediaMap[k] = v
				}
			}
		}

		if len(bookIDs) > 0 && bookCatalogClient != nil {
			result, err := bookCatalogClient.GetMediaByIDs(ctx, bookIDs, valueobject.MediaTypeBook, locale)
			if err != nil {
				log.Error("failed to enrich books", err, nil)
			} else {
				for k, v := range result {
					mediaMap[k] = v
				}
			}
		}
	}

	items := make([]map[string]interface{}, len(output.Items))
	for i, tracking := range output.Items {
		items[i] = trackingResponseDTO(tracking)
		if mediaMap != nil {
			if s, ok := mediaMap[tracking.MediaId.String()]; ok {
				items[i]["media"] = s
			} else {
				items[i]["media"] = nil
			}
		}
	}

	response := listTrackingResponse{
		Items:      items,
		TotalCount: output.TotalCount,
		NextCursor: output.NextCursor,
		Page:       output.Page,
		PageSize:   output.PageSize,
	}

	responseBody, marshalErr := json.Marshal(response)
	if marshalErr == nil && output.TotalCount != nil && *output.TotalCount > 0 && shouldUseTrackingCache() {
		trackingCache.Set(cacheKey, responseBody)
	}

	return successResponseFromBytes(responseBody)
}

func handleListPublicTracking(ctx context.Context, targetUserId string, request events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	params := parseQueryParams(request.RawQueryString)
	if params["visibility"] != "public" {
		return sharedhttp.ErrorResponseV2(http.StatusBadRequest, "VALIDATION_ERROR", "visibility must be public"), nil
	}
	limit := 20
	if v, err := strconv.Atoi(params["limit"]); err == nil && v > 0 {
		limit = v
	}
	if listPublicTrackingUseCase == nil {
		listPublicTrackingUseCase = application.NewListPublicTrackingUseCase(trackingRepo)
	}
	output, err := listPublicTrackingUseCase.Execute(ctx, application.ListPublicTrackingInput{
		UserId:    targetUserId,
		Status:    params["status"],
		MediaType: params["mediaType"],
		Limit:     limit,
		Cursor:    params["cursor"],
	})
	if err != nil {
		return mapErrorToResponse(err), nil
	}
	return successResponse(output)
}

func handleGetTracking(ctx context.Context, userId string, mediaId string, request events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	params := parseQueryParams(request.RawQueryString)
	mediaTypeParam := params["mediaType"]
	if mediaTypeParam == "" {
		return sharedhttp.ErrorResponseV2(http.StatusBadRequest, "VALIDATION_ERROR", "mediaType is required"), nil
	}

	mediaType, ok := parseMediaTypeParam(mediaTypeParam)
	if !ok {
		return sharedhttp.ErrorResponseV2(http.StatusBadRequest, "VALIDATION_ERROR", "invalid mediaType"), nil
	}

	userIdVo := valueobject.NewUserId(userId)
	mediaIdVo := valueobject.NewMediaId(mediaId)

	tracking, err := trackingRepo.GetByUserAndMedia(ctx, userIdVo, mediaIdVo, mediaType)
	if err != nil {
		return mapErrorToResponse(err), nil
	}

	if tracking.MediaType != mediaType {
		return sharedhttp.ErrorResponseV2(http.StatusNotFound, "NOT_FOUND", "TrackedMedia not found"), nil
	}

	return successResponse(trackingResponseDTO(tracking))
}

func parseMediaTypeParam(raw string) (valueobject.MediaType, bool) {
	return valueobject.ParseMediaType(raw)
}

func handleStartTracking(ctx context.Context, userId string, request events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	var body struct {
		MediaId          string   `json:"mediaId"`
		MediaType        string   `json:"mediaType"`
		Status           string   `json:"status"`
		SelectedPlatform *string  `json:"selectedPlatform"`
		HoursPlayed      *float64 `json:"hoursPlayed"`
		Rating           *int     `json:"rating"`
		Review           *string  `json:"review"`
		SeriesRating     *int     `json:"seriesRating"`
		SeriesReview     *string  `json:"seriesReview"`
	}

	if err := json.Unmarshal([]byte(request.Body), &body); err != nil {
		return sharedhttp.ErrorResponseV2(http.StatusBadRequest, "VALIDATION_ERROR", "Invalid request body"), nil
	}

	if body.MediaId == "" {
		return sharedhttp.ErrorResponseV2(http.StatusBadRequest, "VALIDATION_ERROR", "mediaId is required"), nil
	}

	mediaType, ok := valueobject.ParseMediaType(body.MediaType)
	if !ok {
		return sharedhttp.ErrorResponseV2(http.StatusBadRequest, "VALIDATION_ERROR", "invalid mediaType"), nil
	}

	status := domain.TrackingStatus(strings.ToUpper(strings.TrimSpace(body.Status)))
	if !status.IsValid() || !status.IsValidForMediaType(mediaType) {
		return sharedhttp.ErrorResponseV2(http.StatusBadRequest, "VALIDATION_ERROR", "invalid status"), nil
	}

	var catalogClient ports.CatalogClient
	switch mediaType {
	case valueobject.MediaTypeSeries:
		catalogClient = seriesCatalogClient
	case valueobject.MediaTypeMovie:
		catalogClient = movieCatalogClient
	case valueobject.MediaTypeGame:
		catalogClient = gameCatalogClient
	case valueobject.MediaTypeBook:
		catalogClient = bookCatalogClient
	}

	if catalogClient == nil {
		return sharedhttp.ErrorResponseV2(http.StatusBadRequest, "VALIDATION_ERROR", "catalog client unavailable for media type"), nil
	}

	startTrackingUseCase := application.NewStartTrackingUseCase(trackingRepo, catalogClient)

	input := application.StartTrackingInput{
		UserId:           valueobject.NewUserId(userId),
		MediaId:          valueobject.NewMediaId(body.MediaId),
		MediaType:        mediaType,
		Status:           status,
		SelectedPlatform: body.SelectedPlatform,
		HoursPlayed:      body.HoursPlayed,
	}

	// Merge rating/review: prefer modern field names, fall back to legacy
	// aliases (same precedence as handleUpdateProgress).
	if body.Rating != nil {
		input.Rating = body.Rating
	} else {
		input.Rating = body.SeriesRating
	}
	if body.Review != nil {
		input.Review = body.Review
	} else {
		input.Review = body.SeriesReview
	}

	output, err := startTrackingUseCase.Execute(ctx, input)
	if err != nil {
		return mapErrorToResponse(err), nil
	}

	trackingCache.InvalidateByUser(userId)
	scheduleSummaryRefresh(ctx, userId)
	return successResponseWithStatus(trackingResponseDTO(output.Tracking), http.StatusCreated)
}

func handleUpdateProgress(ctx context.Context, userId string, mediaId string, request events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	userIdVo := valueobject.NewUserId(userId)
	mediaIdVo := valueobject.NewMediaId(mediaId)

	var body struct {
		MediaType        *string                  `json:"mediaType,omitempty"`
		Status           *string                  `json:"status,omitempty"`
		SeriesRating     *int                     `json:"seriesRating,omitempty"`
		SeriesReview     *string                  `json:"seriesReview,omitempty"`
		Rating           *int                     `json:"rating,omitempty"`
		Review           *string                  `json:"review,omitempty"`
		SelectedPlatform *string                  `json:"selectedPlatform,omitempty"`
		HoursPlayed      *float64                 `json:"hoursPlayed,omitempty"`
		SeasonRatings    []map[string]interface{} `json:"seasonRatings,omitempty"`
	}

	if err := json.Unmarshal([]byte(request.Body), &body); err != nil {
		return sharedhttp.ErrorResponseV2(http.StatusBadRequest, "VALIDATION_ERROR", "Invalid request body"), nil
	}

	input := application.UpdateProgressInput{
		UserId:  userIdVo,
		MediaId: mediaIdVo,
	}
	params := parseQueryParams(request.RawQueryString)
	mediaTypeParam := ""
	if body.MediaType != nil {
		mediaTypeParam = *body.MediaType
	}
	if params["mediaType"] != "" {
		mediaTypeParam = params["mediaType"]
	}
	if mediaTypeParam != "" {
		mediaType, ok := valueobject.ParseMediaType(mediaTypeParam)
		if !ok {
			return sharedhttp.ErrorResponseV2(http.StatusBadRequest, "VALIDATION_ERROR", "invalid mediaType"), nil
		}
		input.MediaType = &mediaType
	}

	if body.Status != nil {
		status := domain.TrackingStatus(strings.ToUpper(strings.TrimSpace(*body.Status)))
		if !status.IsValid() {
			return sharedhttp.ErrorResponseV2(http.StatusBadRequest, "VALIDATION_ERROR", "invalid status"), nil
		}
		input.Status = &status
	}

	if body.SeriesRating != nil {
		input.SeriesRating = body.SeriesRating
	}
	if body.Rating != nil {
		input.SeriesRating = body.Rating
	}

	if body.SeriesReview != nil {
		input.SeriesReview = body.SeriesReview
	}
	if body.Review != nil {
		input.SeriesReview = body.Review
	}
	input.SelectedPlatform = body.SelectedPlatform
	input.HoursPlayed = body.HoursPlayed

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
	scheduleSummaryRefresh(ctx, userId)
	return successResponse(trackingResponseDTO(output.Tracking))
}

func handleDeleteTracking(ctx context.Context, userId string, mediaId string, request events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	userIdVo := valueobject.NewUserId(userId)
	mediaIdVo := valueobject.NewMediaId(mediaId)

	params := parseQueryParams(request.RawQueryString)
	mediaType, ok := parseMediaTypeParam(params["mediaType"])
	if !ok {
		return sharedhttp.ErrorResponseV2(http.StatusBadRequest, "VALIDATION_ERROR", "mediaType is required"), nil
	}

	if _, err := trackingRepo.GetByUserAndMedia(ctx, userIdVo, mediaIdVo, mediaType); err != nil {
		return mapErrorToResponse(err), nil
	}

	if err := trackingRepo.DeleteByUserAndMedia(ctx, userIdVo, mediaIdVo, mediaType); err != nil {
		return mapErrorToResponse(err), nil
	}

	trackingCache.InvalidateByUser(userId)
	scheduleSummaryRefresh(ctx, userId)
	return successResponseWithStatus(map[string]string{"message": "deleted"}, http.StatusOK)
}

func handleGetSummary(ctx context.Context, userId string) (events.APIGatewayV2HTTPResponse, error) {
	userIdVo := valueobject.NewUserId(userId)

	if getSummaryUseCase == nil {
		return sharedhttp.ErrorResponseV2(http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", "summary not available"), nil
	}

	output, err := getSummaryUseCase.Execute(ctx, userIdVo)
	if err != nil {
		return mapErrorToResponse(err), nil
	}

	return successResponse(output)
}

func handleGetSummaries(ctx context.Context, request events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	var body struct {
		UserIds []string `json:"userIds"`
	}

	if err := json.Unmarshal([]byte(request.Body), &body); err != nil {
		return sharedhttp.ErrorResponseV2(http.StatusBadRequest, "VALIDATION_ERROR", "Invalid request body"), nil
	}

	if getSummaryUseCase == nil {
		return sharedhttp.ErrorResponseV2(http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", "summary not available"), nil
	}

	userIDs := make([]valueobject.UserId, 0, len(body.UserIds))
	seenUserIDs := make(map[string]struct{}, len(body.UserIds))
	for _, userID := range body.UserIds {
		userID = strings.TrimSpace(userID)
		if userID == "" {
			continue
		}
		if len(userID) > 128 {
			return sharedhttp.ErrorResponseV2(http.StatusBadRequest, "VALIDATION_ERROR", "invalid userId"), nil
		}
		if _, seen := seenUserIDs[userID]; seen {
			continue
		}
		seenUserIDs[userID] = struct{}{}
		userIDs = append(userIDs, valueobject.NewUserId(userID))
	}

	if len(userIDs) == 0 {
		return sharedhttp.ErrorResponseV2(http.StatusBadRequest, "VALIDATION_ERROR", "userIds must not be empty"), nil
	}
	if len(userIDs) > maxSummaryBatchSize {
		return sharedhttp.ErrorResponseV2(http.StatusBadRequest, "VALIDATION_ERROR", "too many userIds"), nil
	}

	output, err := getSummaryUseCase.ExecuteBatch(ctx, userIDs)
	if err != nil {
		return mapErrorToResponse(err), nil
	}

	return successResponse(map[string]interface{}{"summaries": output})
}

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

// listTrackingResponse is the GET /tracking body. totalCount is only present on
// the first page (a cursor page omits it), while nextCursor is only present while
// more items remain — so an absent nextCursor is the authoritative end of list.
// page is deprecated: it is echoed for compatibility and does not move the window.
// The field order keeps the body of the first page byte-identical to the response
// that was built from a map before cursor pagination.
type listTrackingResponse struct {
	Items      []map[string]interface{} `json:"items"`
	Page       int                      `json:"page"`
	PageSize   int                      `json:"pageSize"`
	TotalCount *int                     `json:"totalCount,omitempty"`
	NextCursor string                   `json:"nextCursor,omitempty"`
}

func trackingResponseDTO(t *entity.TrackedMedia) map[string]interface{} {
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
		"mediaId":       t.MediaId.String(),
		"mediaType":     t.MediaType.String(),
		"status":        string(t.Status),
		"review":        t.Review,
		"seasonRatings": seasonRatings,
		"addedAt":       t.AddedAt,
		"lastUpdated":   t.LastUpdated,
	}

	if t.Rating != nil {
		response["rating"] = *t.Rating
	}
	response["selectedPlatform"] = t.SelectedPlatform
	if t.HoursPlayed != nil {
		response["hoursPlayed"] = *t.HoursPlayed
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

// dedupeMediaIds returns a copy of ids without duplicates, preserving the
// first-occurrence order.
func dedupeMediaIds(ids []valueobject.MediaId) []valueobject.MediaId {
	seen := make(map[valueobject.MediaId]struct{}, len(ids))
	unique := make([]valueobject.MediaId, 0, len(ids))
	for _, id := range ids {
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		unique = append(unique, id)
	}
	return unique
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
