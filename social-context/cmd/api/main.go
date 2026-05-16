package main

import (
	"context"
	"encoding/json"
	stderrors "errors"
	"fmt"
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
	"github.com/lorebase/lorebase-backend/shared/pkg/auth"
	sharedaws "github.com/lorebase/lorebase-backend/shared/pkg/aws"
	sharperrors "github.com/lorebase/lorebase-backend/shared/pkg/errors"
	httputil "github.com/lorebase/lorebase-backend/shared/pkg/http"
	"github.com/lorebase/lorebase-backend/shared/pkg/logger"
	"github.com/lorebase/lorebase-backend/social-context/internal/application"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/aggregate"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/entity"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/service"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/valueobject"
	"github.com/lorebase/lorebase-backend/social-context/internal/infrastructure"
	"github.com/lorebase/lorebase-backend/social-context/internal/ports"
)

var (
	log                *logger.Logger
	repo               ports.SocialRepository
	getProfileUC       *application.GetProfileUseCase
	updateProfileUC    *application.UpdateProfileUseCase
	followUserUC       *application.FollowUserUseCase
	listFollowingUC    *application.ListFollowingUseCase
	listFollowersUC    *application.ListFollowersUseCase
	getFeedUC          *application.GetFeedUseCase
	discoverUsersUC    *application.DiscoverUsersUseCase
	ingestActivityUC   *application.IngestActivityUseCase
)

func init() {
	log = logger.New("social-context")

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
		tableName = "social-context"
	}

	repo = infrastructure.NewSocialDynamoRepository(dynamoClient, tableName)

	lambdaClient, err := sharedaws.NewLambdaClient(cfg)
	if err != nil {
		lambdaClient = nil
	}

	userTrackingURL := os.Getenv("USER_TRACKING_URL")
	var userTrackingClient ports.UserTrackingSummaryClient
	if lambdaClient != nil && userTrackingURL != "" {
		userTrackingClient = infrastructure.NewUserTrackingClient(lambdaClient, userTrackingURL)
	}

	discoverySvc := service.NewDiscoveryService()

	getProfileUC = application.NewGetProfileUseCase(repo)
	updateProfileUC = application.NewUpdateProfileUseCase(repo)
	followUserUC = application.NewFollowUserUseCase(repo)
	listFollowingUC = application.NewListFollowingUseCase(repo)
	listFollowersUC = application.NewListFollowersUseCase(repo)
	getFeedUC = application.NewGetFeedUseCase(repo)
	ingestActivityUC = application.NewIngestActivityUseCase(repo)

	if userTrackingClient != nil {
		discoverUsersUC = application.NewDiscoverUsersUseCase(repo, userTrackingClient, discoverySvc)
	}

	log.Info("Dependencies initialized successfully", nil)
}

func handler(ctx context.Context, event interface{}) (interface{}, error) {
	switch e := event.(type) {
	case events.APIGatewayV2HTTPRequest:
		return handleHTTP(ctx, e), nil
	case events.EventBridgeEvent:
		resp, err := handleEventBridge(ctx, e)
		return resp, err
	default:
		return httputil.ErrorResponseV2(400, "BAD_REQUEST", "unexpected event type"), nil
	}
}

func handleHTTP(ctx context.Context, request events.APIGatewayV2HTTPRequest) events.APIGatewayV2HTTPResponse {
	userID, err := extractAuth(request)
	if err != nil {
		log.Error("auth failed", err, nil)
		return httputil.ErrorResponseV2(http.StatusUnauthorized, "UNAUTHORIZED", "Invalid or expired token")
	}

	path := request.RawPath
	method := request.RequestContext.HTTP.Method

	log.Info("Received request", map[string]interface{}{
		"path":   path,
		"method": method,
		"userId": userID,
	})

	parts := strings.Split(strings.Trim(path, "/"), "/")

	switch {
	// ---- Exact-match routes ----

	// GET /profiles/me  — self profile
	case path == "/profiles/me":
		if method == "GET" {
			return handleGetProfile(ctx, userID, userID, request)
		}
		if method == "PUT" {
			return handleUpdateProfile(ctx, userID, request)
		}
		return methodNotAllowed()

	// GET /feed
	case path == "/feed":
		if method == "GET" {
			return handleGetFeed(ctx, userID, request)
		}
		return methodNotAllowed()

	// GET /discover
	case path == "/discover":
		if method == "GET" {
			return handleDiscoverUsers(ctx, userID, request)
		}
		return methodNotAllowed()

	// POST /internal/events/tracking-action-completed
	case path == "/internal/events/tracking-action-completed":
		if method == "POST" {
			return handleIngestActivity(ctx, request)
		}
		return methodNotAllowed()

	// GET /follows/me/following
	case path == "/follows/me/following":
		if method == "GET" {
			return handleListFollowing(ctx, userID, userID, request)
		}
		return methodNotAllowed()

	// GET /follows/me/followers
	case path == "/follows/me/followers":
		if method == "GET" {
			return handleListFollowers(ctx, userID, userID, request)
		}
		return methodNotAllowed()

	// ---- Pattern-matched routes ----

	// GET /profiles/{userId}
	case len(parts) == 2 && parts[0] == "profiles":
		if method == "GET" {
			return handleGetProfile(ctx, userID, parts[1], request)
		}
		return methodNotAllowed()

	// POST /follows/{userId}
	case len(parts) == 2 && parts[0] == "follows":
		if method == "POST" {
			return handleFollow(ctx, userID, parts[1])
		}
		if method == "DELETE" {
			return handleUnfollow(ctx, userID, parts[1])
		}
		return methodNotAllowed()

	// GET /follows/{userId}/following
	case len(parts) == 3 && parts[0] == "follows" && parts[2] == "following":
		if method == "GET" {
			return handleListFollowing(ctx, userID, parts[1], request)
		}
		return methodNotAllowed()

	// GET /follows/{userId}/followers
	case len(parts) == 3 && parts[0] == "follows" && parts[2] == "followers":
		if method == "GET" {
			return handleListFollowers(ctx, userID, parts[1], request)
		}
		return methodNotAllowed()
	}

	return httputil.ErrorResponseV2(http.StatusNotFound, "NOT_FOUND", "endpoint not found")
}

func handleEventBridge(ctx context.Context, event events.EventBridgeEvent) (events.APIGatewayV2HTTPResponse, error) {
	if ingestActivityUC == nil {
		return httputil.ErrorResponseV2(http.StatusInternalServerError, "INTERNAL_ERROR", "ingest activity use case not available"), nil
	}

	var detail struct {
		UserId       string                 `json:"userId"`
		ActivityType string                 `json:"activityType"`
		MediaId      string                 `json:"mediaId"`
		MediaType    string                 `json:"mediaType"`
		MediaTitle   string                 `json:"mediaTitle"`
		Metadata     map[string]interface{} `json:"metadata"`
	}

	if err := json.Unmarshal([]byte(event.Detail), &detail); err != nil {
		log.Error("failed to unmarshal event detail", err, nil)
		return httputil.ErrorResponseV2(http.StatusBadRequest, "VALIDATION_ERROR", "invalid event detail"), nil
	}

	input := application.IngestActivityInput{
		UserId:       valueobject.NewUserId(detail.UserId),
		ActivityType: valueobject.ActivityType(detail.ActivityType),
		MediaId:      valueobject.NewMediaId(detail.MediaId),
		MediaType:    valueobject.MediaType(detail.MediaType),
		MediaTitle:   detail.MediaTitle,
		Metadata:     detail.Metadata,
	}

	if err := ingestActivityUC.Execute(ctx, input); err != nil {
		log.Error("failed to ingest activity", err, nil)
		return httputil.ErrorResponseV2(http.StatusInternalServerError, "INTERNAL_ERROR", "failed to ingest activity"), nil
	}

	return httputil.ErrorResponseV2(http.StatusOK, "OK", "activity ingested"), nil
}

func extractAuth(request events.APIGatewayV2HTTPRequest) (string, error) {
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

	if request.RequestContext.Authorizer != nil {
		if request.RequestContext.Authorizer.JWT != nil {
			if sub, ok := request.RequestContext.Authorizer.JWT.Claims["sub"]; ok {
				return sub, nil
			}
		}
	}

	return "", stderrors.New("missing authorization header")
}

// ---------------------------------------------------------------------------
func methodNotAllowed() events.APIGatewayV2HTTPResponse {
	return httputil.ErrorResponseV2(http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Method not allowed")
}

// Route handlers
// ---------------------------------------------------------------------------

func handleGetProfile(ctx context.Context, authenticatedUserID, targetUserID string, request events.APIGatewayV2HTTPRequest) events.APIGatewayV2HTTPResponse {
	userIDVo := valueobject.NewUserId(targetUserID)

	output, err := getProfileUC.Execute(ctx, userIDVo)
	if err != nil {
		return mapErrorResponse(err)
	}

	followingCount, err := repo.CountFollowing(ctx, userIDVo)
	if err != nil {
		return mapErrorResponse(err)
	}

	followerCount, err := repo.CountFollowers(ctx, userIDVo)
	if err != nil {
		return mapErrorResponse(err)
	}

	isFollowedByMe := false
	if authenticatedUserID != targetUserID {
		authUserIDVo := valueobject.NewUserId(authenticatedUserID)
		isFollowedByMe, err = repo.IsFollowing(ctx, authUserIDVo, userIDVo)
		if err != nil {
			return mapErrorResponse(err)
		}
	}

	response := profileResponseDTO(output.Profile, followingCount, followerCount, isFollowedByMe)
	return successResponse(response)
}

func handleUpdateProfile(ctx context.Context, userID string, request events.APIGatewayV2HTTPRequest) events.APIGatewayV2HTTPResponse {
	var body struct {
		DisplayName string `json:"displayName"`
		AvatarUrl   string `json:"avatarUrl"`
		IsPublic    bool   `json:"isPublic"`
	}

	if err := json.Unmarshal([]byte(request.Body), &body); err != nil {
		return httputil.ErrorResponseV2(http.StatusBadRequest, "VALIDATION_ERROR", "Invalid request body")
	}

	input := application.UpdateProfileInput{
		UserId:      valueobject.NewUserId(userID),
		DisplayName: body.DisplayName,
		AvatarUrl:   body.AvatarUrl,
		IsPublic:    body.IsPublic,
	}

	output, err := updateProfileUC.Execute(ctx, input)
	if err != nil {
		return mapErrorResponse(err)
	}

	followingCount, _ := repo.CountFollowing(ctx, valueobject.NewUserId(userID))
	followerCount, _ := repo.CountFollowers(ctx, valueobject.NewUserId(userID))

	return successResponse(profileResponseDTO(output.Profile, followingCount, followerCount, false))
}

func handleFollow(ctx context.Context, followerID, followedID string) events.APIGatewayV2HTTPResponse {
	input := application.FollowUserInput{
		FollowerId: valueobject.NewUserId(followerID),
		FollowedId: valueobject.NewUserId(followedID),
		Unfollow:   false,
	}

	if err := followUserUC.Execute(ctx, input); err != nil {
		return mapErrorResponse(err)
	}

	return successResponse(map[string]string{"message": "followed"})
}

func handleUnfollow(ctx context.Context, followerID, followedID string) events.APIGatewayV2HTTPResponse {
	input := application.FollowUserInput{
		FollowerId: valueobject.NewUserId(followerID),
		FollowedId: valueobject.NewUserId(followedID),
		Unfollow:   true,
	}

	if err := followUserUC.Execute(ctx, input); err != nil {
		return mapErrorResponse(err)
	}

	return successResponse(map[string]string{"message": "unfollowed"})
}

func handleListFollowing(ctx context.Context, authenticatedUserID, targetUserID string, request events.APIGatewayV2HTTPRequest) events.APIGatewayV2HTTPResponse {
	params := parseQueryParams(request.RawQueryString)
	limit := parseLimit(params, 20)

	input := application.ListFollowingInput{
		UserId: valueobject.NewUserId(targetUserID),
		Limit:  limit,
	}

	output, err := listFollowingUC.Execute(ctx, input)
	if err != nil {
		return mapErrorResponse(err)
	}

	items := make([]map[string]interface{}, len(output.Items))
	for i, rel := range output.Items {
		items[i] = followRelationshipResponseDTO(rel)
	}

	hasMore := len(output.Items) >= limit
	return successResponse(map[string]interface{}{
		"items":   items,
		"hasMore": hasMore,
	})
}

func handleListFollowers(ctx context.Context, authenticatedUserID, targetUserID string, request events.APIGatewayV2HTTPRequest) events.APIGatewayV2HTTPResponse {
	params := parseQueryParams(request.RawQueryString)
	limit := parseLimit(params, 20)

	input := application.ListFollowersInput{
		UserId: valueobject.NewUserId(targetUserID),
		Limit:  limit,
	}

	output, err := listFollowersUC.Execute(ctx, input)
	if err != nil {
		return mapErrorResponse(err)
	}

	items := make([]map[string]interface{}, len(output.Items))
	for i, rel := range output.Items {
		items[i] = followRelationshipResponseDTO(rel)
	}

	hasMore := len(output.Items) >= limit
	return successResponse(map[string]interface{}{
		"items":   items,
		"hasMore": hasMore,
	})
}

func handleGetFeed(ctx context.Context, userID string, request events.APIGatewayV2HTTPRequest) events.APIGatewayV2HTTPResponse {
	params := parseQueryParams(request.RawQueryString)
	limit := parseLimit(params, 20)

	input := application.GetFeedInput{
		UserId: valueobject.NewUserId(userID),
		Limit:  limit,
	}

	output, err := getFeedUC.Execute(ctx, input)
	if err != nil {
		return mapErrorResponse(err)
	}

	items := make([]map[string]interface{}, len(output.Items))
	for i, event := range output.Items {
		items[i] = activityEventResponseDTO(event)
	}

	return successResponse(map[string]interface{}{
		"items":   items,
		"hasMore": output.HasMore,
	})
}

func handleDiscoverUsers(ctx context.Context, userID string, request events.APIGatewayV2HTTPRequest) events.APIGatewayV2HTTPResponse {
	if discoverUsersUC == nil {
		return httputil.ErrorResponseV2(http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", "discovery is not available: user-tracking client not configured")
	}

	params := parseQueryParams(request.RawQueryString)
	limit := parseLimit(params, 20)

	input := application.DiscoverUsersInput{
		UserId: valueobject.NewUserId(userID),
		Limit:  limit,
	}

	output, err := discoverUsersUC.Execute(ctx, input)
	if err != nil {
		return mapErrorResponse(err)
	}

	items := make([]map[string]interface{}, len(output.Items))
	for i, item := range output.Items {
		items[i] = map[string]interface{}{
			"userId":        item.UserId.String(),
			"displayName":   item.DisplayName,
			"avatarUrl":     item.AvatarUrl,
			"affinityScore": item.AffinityScore,
			"commonGenres":  item.CommonGenres,
			"commonMedia":   item.CommonMedia,
		}
	}

	return successResponse(map[string]interface{}{
		"items": items,
	})
}

func handleIngestActivity(ctx context.Context, request events.APIGatewayV2HTTPRequest) events.APIGatewayV2HTTPResponse {
	if ingestActivityUC == nil {
		return httputil.ErrorResponseV2(http.StatusInternalServerError, "INTERNAL_ERROR", "ingest activity use case not available")
	}

	var body struct {
		UserId       string                 `json:"userId"`
		ActivityType string                 `json:"activityType"`
		MediaId      string                 `json:"mediaId"`
		MediaType    string                 `json:"mediaType"`
		MediaTitle   string                 `json:"mediaTitle"`
		Metadata     map[string]interface{} `json:"metadata"`
	}

	if err := json.Unmarshal([]byte(request.Body), &body); err != nil {
		return httputil.ErrorResponseV2(http.StatusBadRequest, "VALIDATION_ERROR", "Invalid request body")
	}

	input := application.IngestActivityInput{
		UserId:       valueobject.NewUserId(body.UserId),
		ActivityType: valueobject.ActivityType(body.ActivityType),
		MediaId:      valueobject.NewMediaId(body.MediaId),
		MediaType:    valueobject.MediaType(body.MediaType),
		MediaTitle:   body.MediaTitle,
		Metadata:     body.Metadata,
	}

	if err := ingestActivityUC.Execute(ctx, input); err != nil {
		return mapErrorResponse(err)
	}

	return successResponse(map[string]string{"message": "ingested"})
}

// ---------------------------------------------------------------------------
// Response helpers
// ---------------------------------------------------------------------------

func profileResponseDTO(p *aggregate.UserProfile, followingCount, followerCount int, isFollowedByMe bool) map[string]interface{} {
	return map[string]interface{}{
		"userId":         p.UserId.String(),
		"displayName":    p.DisplayName,
		"avatarUrl":      p.AvatarUrl,
		"isPublic":       p.IsPublic,
		"followingCount": followingCount,
		"followerCount":  followerCount,
		"isFollowedByMe": isFollowedByMe,
		"createdAt":      p.CreatedAt,
		"updatedAt":      p.UpdatedAt,
	}
}

func followRelationshipResponseDTO(rel *entity.FollowRelationship) map[string]interface{} {
	return map[string]interface{}{
		"followerId": rel.FollowerId.String(),
		"followedId": rel.FollowedId.String(),
		"followedAt": rel.FollowedAt,
	}
}

func activityEventResponseDTO(event *entity.ActivityEvent) map[string]interface{} {
	return map[string]interface{}{
		"eventId":      event.EventId.String(),
		"userId":       event.UserId.String(),
		"activityType": event.ActivityType.String(),
		"mediaId":      event.MediaId.String(),
		"mediaType":    event.MediaType.String(),
		"mediaTitle":   event.MediaTitle,
		"metadata":     event.Metadata,
		"createdAt":    event.CreatedAt,
	}
}

func successResponse(data interface{}) events.APIGatewayV2HTTPResponse {
	body, err := json.Marshal(data)
	if err != nil {
		return httputil.ErrorResponseV2(http.StatusInternalServerError, "INTERNAL_ERROR", "failed to marshal response")
	}

	return events.APIGatewayV2HTTPResponse{
		StatusCode: http.StatusOK,
		Body:       string(body),
		Headers: map[string]string{
			"Content-Type": "application/json",
		},
	}
}

func mapErrorResponse(err error) events.APIGatewayV2HTTPResponse {
	if de, ok := err.(*sharperrors.DomainError); ok {
		switch de.Code {
		case "NOT_FOUND":
			return httputil.ErrorResponseV2(http.StatusNotFound, de.Code, de.Message)
		case "VALIDATION_ERROR":
			return httputil.ErrorResponseV2(http.StatusBadRequest, de.Code, de.Message)
		case "CONFLICT":
			return httputil.ErrorResponseV2(http.StatusConflict, de.Code, de.Message)
		default:
			return httputil.ErrorResponseV2(http.StatusInternalServerError, de.Code, de.Message)
		}
	}
	log.Error("internal error", err, nil)
	return httputil.ErrorResponseV2(http.StatusInternalServerError, "INTERNAL_ERROR", "Internal server error")
}

func parseQueryParams(raw string) map[string]string {
	result := make(map[string]string)
	if raw == "" {
		return result
	}
	for _, pair := range strings.Split(raw, "&") {
		kv := strings.SplitN(pair, "=", 2)
		if len(kv) == 2 {
			result[kv[0]] = kv[1]
		} else if len(kv) == 1 {
			result[kv[0]] = ""
		}
	}
	return result
}

func parseLimit(params map[string]string, defaultLimit int) int {
	if v, ok := params["limit"]; ok {
		limit, err := strconv.Atoi(v)
		if err == nil && limit > 0 {
			return limit
		}
	}
	return defaultLimit
}

func main() {
	lambda.Start(handler)
}
