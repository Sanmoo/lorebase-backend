package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	stderrors "errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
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
	"github.com/aws/aws-sdk-go-v2/service/s3"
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

const (
	maxAvatarUploadBytes          int64 = 10 * 1024 * 1024
	maxMultipartFormOverheadBytes int64 = 1 * 1024 * 1024
)

type updateAvatarExecutor interface {
	Execute(context.Context, application.UpdateAvatarInput) (*application.UpdateAvatarOutput, error)
}

var (
	log                    *logger.Logger
	repo                   ports.SocialRepository
	getProfileUC           *application.GetProfileUseCase
	updateProfileUC        *application.UpdateProfileUseCase
	followUserUC           *application.FollowUserUseCase
	listFollowingUC        *application.ListFollowingUseCase
	listFollowersUC        *application.ListFollowersUseCase
	getFeedUC              *application.GetFeedUseCase
	discoverUsersUC        *application.DiscoverUsersUseCase
	ingestActivityUC       *application.IngestActivityUseCase
	listProfileActivityUC  *application.ListProfileActivityUseCase
	getProfileAffinityUC   *application.GetProfileAffinityUseCase
	updateAvatarUC         updateAvatarExecutor
	userTrackingListClient ports.UserTrackingPublicListClient
	mediaCatalogClient     ports.MediaCatalogClient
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

	if bucket := os.Getenv("AVATAR_BUCKET_NAME"); bucket != "" {
		if publicBaseURL := os.Getenv("AVATAR_PUBLIC_BASE_URL"); publicBaseURL != "" {
			s3Endpoint := os.Getenv("S3_ENDPOINT")
			if s3Endpoint != "" {
				log.Info("Using local S3 endpoint", map[string]interface{}{
					"endpoint": s3Endpoint,
				})
			}
			avatarStorage := infrastructure.NewS3AvatarStorage(s3.NewFromConfig(cfg, s3ClientOptionsFromEndpoint(s3Endpoint)...), bucket, publicBaseURL, nil)
			updateAvatarUC = application.NewUpdateAvatarUseCase(repo, avatarStorage)
		}
	}

	lambdaClient, err := sharedaws.NewLambdaClient(cfg)
	if err != nil {
		lambdaClient = nil
	}

	userTrackingURL := os.Getenv("USER_TRACKING_URL")
	var userTrackingClient ports.UserTrackingSummaryClient
	if lambdaClient != nil && userTrackingURL != "" {
		client := infrastructure.NewUserTrackingClient(lambdaClient, userTrackingURL)
		userTrackingClient = client
		userTrackingListClient = client
	}
	if lambdaClient != nil {
		mediaCatalogClient = infrastructure.NewMediaCatalogClient(lambdaClient, os.Getenv("SERIES_CATALOG_URL"), os.Getenv("MOVIE_CATALOG_URL"))
	}

	discoverySvc := service.NewDiscoveryService()

	getProfileUC = application.NewGetProfileUseCase(repo)
	updateProfileUC = application.NewUpdateProfileUseCase(repo)
	followUserUC = application.NewFollowUserUseCase(repo)
	listFollowingUC = application.NewListFollowingUseCase(repo)
	listFollowersUC = application.NewListFollowersUseCase(repo)
	getFeedUC = application.NewGetFeedUseCase(repo)
	ingestActivityUC = application.NewIngestActivityUseCase(repo)
	listProfileActivityUC = application.NewListProfileActivityUseCase(repo, mediaCatalogClient)

	if userTrackingClient != nil {
		discoverUsersUC = application.NewDiscoverUsersUseCase(repo, userTrackingClient, discoverySvc)
		getProfileAffinityUC = application.NewGetProfileAffinityUseCase(repo, userTrackingClient, discoverySvc, mediaCatalogClient)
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
		var request events.APIGatewayV2HTTPRequest
		if marshalErr := remarshal(event, &request); marshalErr == nil && request.Version == "2.0" {
			return handleHTTP(ctx, request), nil
		}

		var eventBridge events.EventBridgeEvent
		if marshalErr := remarshal(event, &eventBridge); marshalErr == nil && eventBridge.DetailType != "" {
			resp, err := handleEventBridge(ctx, eventBridge)
			return resp, err
		}

		return httputil.ErrorResponseV2(400, "BAD_REQUEST", "unexpected event type"), nil
	}
}

func remarshal(input interface{}, output interface{}) error {
	data, err := json.Marshal(input)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, output)
}

func s3ClientOptionsFromEndpoint(endpoint string) []func(*s3.Options) {
	if endpoint == "" {
		return nil
	}

	return []func(*s3.Options){
		func(options *s3.Options) {
			options.BaseEndpoint = aws.String(endpoint)
			options.UsePathStyle = true
		},
	}
}

func handleHTTP(ctx context.Context, request events.APIGatewayV2HTTPRequest) events.APIGatewayV2HTTPResponse {
	path := request.RawPath
	method := request.RequestContext.HTTP.Method

	if path == "/internal/events/tracking-action-completed" {
		log.Info("Received internal request", map[string]interface{}{
			"path":   path,
			"method": method,
		})
		if method == "POST" {
			return handleIngestActivity(ctx, request)
		}
		return methodNotAllowed()
	}

	userID, err := extractAuth(request)
	if err != nil {
		log.Error("auth failed", err, nil)
		return httputil.ErrorResponseV2(http.StatusUnauthorized, "UNAUTHORIZED", "Invalid or expired token")
	}

	if bearer := bearerHeader(request); bearer != "" {
		ctx = context.WithValue(ctx, infrastructure.BearerTokenContextKey{}, bearer)
	}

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

	// PUT /profiles/me/avatar — self avatar upload
	case path == "/profiles/me/avatar":
		if method == "PUT" {
			return handleUpdateAvatar(ctx, userID, request)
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

	// GET /profiles/{userId}/activity
	case len(parts) == 3 && parts[0] == "profiles" && parts[2] == "activity":
		if method == "GET" {
			return handleGetProfileActivity(ctx, userID, parts[1], request)
		}
		return methodNotAllowed()

	// GET /profiles/{userId}/affinity
	case len(parts) == 3 && parts[0] == "profiles" && parts[2] == "affinity":
		if method == "GET" {
			return handleGetProfileAffinity(ctx, userID, parts[1])
		}
		return methodNotAllowed()

	// GET /profiles/{userId}/lists
	case len(parts) == 3 && parts[0] == "profiles" && parts[2] == "lists":
		if method == "GET" {
			return handleGetProfileLists(ctx, userID, parts[1], request)
		}
		return methodNotAllowed()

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

func bearerHeader(request events.APIGatewayV2HTTPRequest) string {
	authHeader := request.Headers["authorization"]
	if authHeader == "" {
		authHeader = request.Headers["Authorization"]
	}
	if authHeader == "" {
		authHeader = request.Headers["x-forwarded-authorization"]
	}
	if authHeader == "" {
		authHeader = request.Headers["x-lorebase-authorization"]
	}
	return authHeader
}

func extractAuth(request events.APIGatewayV2HTTPRequest) (string, error) {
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
	if authenticatedUserID != targetUserID && !output.Profile.IsPublic {
		return httputil.ErrorResponseV2(http.StatusNotFound, "NOT_FOUND", "profile not found")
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
	followsMe := false
	if authenticatedUserID != targetUserID {
		authUserIDVo := valueobject.NewUserId(authenticatedUserID)
		isFollowedByMe, err = repo.IsFollowing(ctx, authUserIDVo, userIDVo)
		if err != nil {
			return mapErrorResponse(err)
		}
		followsMe, err = repo.IsFollowing(ctx, userIDVo, authUserIDVo)
		if err != nil {
			return mapErrorResponse(err)
		}
	}

	response := profileResponseDTO(output.Profile, followingCount, followerCount, isFollowedByMe, followsMe)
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

	return successResponse(profileResponseDTO(output.Profile, followingCount, followerCount, false, false))
}

func handleUpdateAvatar(ctx context.Context, userID string, request events.APIGatewayV2HTTPRequest) events.APIGatewayV2HTTPResponse {
	if updateAvatarUC == nil {
		return httputil.ErrorResponseV2(http.StatusInternalServerError, "INTERNAL_ERROR", "avatar upload is not configured")
	}

	contentType := request.Headers["content-type"]
	if contentType == "" {
		contentType = request.Headers["Content-Type"]
	}
	mediaType, params, err := mime.ParseMediaType(contentType)
	if err != nil || mediaType != "multipart/form-data" || params["boundary"] == "" {
		return httputil.ErrorResponseV2(http.StatusBadRequest, "VALIDATION_ERROR", "Invalid multipart form data")
	}

	body := []byte(request.Body)
	if request.IsBase64Encoded {
		body, err = base64.StdEncoding.DecodeString(request.Body)
		if err != nil {
			return httputil.ErrorResponseV2(http.StatusBadRequest, "VALIDATION_ERROR", "Invalid request body")
		}
	}
	if int64(len(body)) > maxAvatarUploadBytes+maxMultipartFormOverheadBytes {
		return httputil.ErrorResponseV2(http.StatusRequestEntityTooLarge, "PAYLOAD_TOO_LARGE", "avatar must be at most 10 MB")
	}

	reader := multipart.NewReader(bytes.NewReader(body), params["boundary"])
	form, err := reader.ReadForm(maxAvatarUploadBytes)
	if err != nil {
		return httputil.ErrorResponseV2(http.StatusBadRequest, "VALIDATION_ERROR", "Invalid multipart form data")
	}
	defer form.RemoveAll()

	files := form.File["avatar"]
	if len(files) == 0 {
		return httputil.ErrorResponseV2(http.StatusBadRequest, "VALIDATION_ERROR", "avatar file is required")
	}
	fileHeader := files[0]
	if fileHeader.Size <= 0 {
		return httputil.ErrorResponseV2(http.StatusBadRequest, "VALIDATION_ERROR", "avatar file is required")
	}
	if fileHeader.Size > maxAvatarUploadBytes {
		return httputil.ErrorResponseV2(http.StatusRequestEntityTooLarge, "PAYLOAD_TOO_LARGE", "avatar must be at most 10 MB")
	}

	file, err := fileHeader.Open()
	if err != nil {
		return httputil.ErrorResponseV2(http.StatusBadRequest, "VALIDATION_ERROR", "Invalid avatar file")
	}
	defer file.Close()
	content, err := io.ReadAll(io.LimitReader(file, maxAvatarUploadBytes+1))
	if err != nil {
		return httputil.ErrorResponseV2(http.StatusBadRequest, "VALIDATION_ERROR", "Invalid avatar file")
	}
	if int64(len(content)) > maxAvatarUploadBytes {
		return httputil.ErrorResponseV2(http.StatusRequestEntityTooLarge, "PAYLOAD_TOO_LARGE", "avatar must be at most 10 MB")
	}
	avatarContentType, extension, ok := supportedAvatarContent(content)
	if !ok {
		return httputil.ErrorResponseV2(http.StatusUnsupportedMediaType, "UNSUPPORTED_MEDIA_TYPE", "avatar must be JPEG, PNG, or WebP")
	}

	output, err := updateAvatarUC.Execute(ctx, application.UpdateAvatarInput{
		UserId:      valueobject.NewUserId(userID),
		Content:     bytes.NewReader(content),
		ContentType: avatarContentType,
		Extension:   extension,
		Size:        int64(len(content)),
	})
	if err != nil {
		return mapAvatarErrorResponse(err)
	}

	followingCount, _ := repo.CountFollowing(ctx, valueobject.NewUserId(userID))
	followerCount, _ := repo.CountFollowers(ctx, valueobject.NewUserId(userID))
	return successResponse(profileResponseDTO(output.Profile, followingCount, followerCount, false, false))
}

func supportedAvatarContent(content []byte) (string, string, bool) {
	if isWebP(content) {
		return "image/webp", ".webp", true
	}
	switch http.DetectContentType(content) {
	case "image/jpeg":
		return "image/jpeg", ".jpg", true
	case "image/png":
		return "image/png", ".png", true
	default:
		return "", "", false
	}
}

func isWebP(content []byte) bool {
	return len(content) >= 12 && string(content[0:4]) == "RIFF" && string(content[8:12]) == "WEBP"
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
		Cursor: params["cursor"],
	}

	output, err := listFollowingUC.Execute(ctx, input)
	if err != nil {
		return mapErrorResponse(err)
	}

	items := make([]map[string]interface{}, len(output.Items))
	for i, rel := range output.Items {
		items[i] = followListItemDTO(ctx, authenticatedUserID, rel.FollowedId)
	}

	return successResponse(map[string]interface{}{
		"items":      items,
		"nextCursor": output.NextCursor,
		"hasMore":    output.HasMore,
		"limit":      limit,
	})
}

func handleListFollowers(ctx context.Context, authenticatedUserID, targetUserID string, request events.APIGatewayV2HTTPRequest) events.APIGatewayV2HTTPResponse {
	params := parseQueryParams(request.RawQueryString)
	limit := parseLimit(params, 20)

	input := application.ListFollowersInput{
		UserId: valueobject.NewUserId(targetUserID),
		Limit:  limit,
		Cursor: params["cursor"],
	}

	output, err := listFollowersUC.Execute(ctx, input)
	if err != nil {
		return mapErrorResponse(err)
	}

	items := make([]map[string]interface{}, len(output.Items))
	for i, rel := range output.Items {
		items[i] = followListItemDTO(ctx, authenticatedUserID, rel.FollowerId)
	}

	return successResponse(map[string]interface{}{
		"items":      items,
		"nextCursor": output.NextCursor,
		"hasMore":    output.HasMore,
		"limit":      limit,
	})
}

func handleGetFeed(ctx context.Context, userID string, request events.APIGatewayV2HTTPRequest) events.APIGatewayV2HTTPResponse {
	params := parseQueryParams(request.RawQueryString)
	limit := parseLimit(params, 20)

	offset := 0
	if params["cursor"] != "" {
		if parsed, err := strconv.Atoi(params["cursor"]); err == nil && parsed > 0 {
			offset = parsed
		}
	}
	input := application.GetFeedInput{
		UserId: valueobject.NewUserId(userID),
		Limit:  limit,
		Offset: offset,
	}

	output, err := getFeedUC.Execute(ctx, input)
	if err != nil {
		return mapErrorResponse(err)
	}

	refs := make([]ports.MediaReference, 0, len(output.Items))
	for _, event := range output.Items {
		refs = append(refs, ports.MediaReference{MediaId: event.MediaId.String(), MediaType: event.MediaType.String(), FallbackTitle: event.MediaTitle})
	}
	mediaDetails := map[string]ports.MediaDetails{}
	if mediaCatalogClient != nil && len(refs) > 0 {
		if details, err := mediaCatalogClient.BatchGetMedia(ctx, refs); err == nil {
			mediaDetails = details
		}
	}
	items := make([]map[string]interface{}, len(output.Items))
	for i, event := range output.Items {
		item := activityEventResponseDTO(event)
		if profile, err := repo.GetProfile(ctx, event.UserId); err == nil {
			item["user"] = map[string]interface{}{"userId": profile.UserId.String(), "displayName": profile.DisplayName, "avatarUrl": profile.AvatarUrl}
		}
		detail := mediaDetailsWithFeedFallback(event, mediaDetails)
		item["media"] = detail
		items[i] = item
	}

	nextCursor := ""
	if output.HasMore {
		nextCursor = strconv.Itoa(offset + limit)
	}
	return successResponse(map[string]interface{}{
		"items":      items,
		"nextCursor": nextCursor,
		"hasMore":    output.HasMore,
	})
}

func handleDiscoverUsers(ctx context.Context, userID string, request events.APIGatewayV2HTTPRequest) events.APIGatewayV2HTTPResponse {
	if discoverUsersUC == nil {
		return httputil.ErrorResponseV2(http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", "discovery is not available: user-tracking client not configured")
	}

	params := parseQueryParams(request.RawQueryString)
	limit := parseLimit(params, 20)

	offset := 0
	if params["cursor"] != "" {
		if parsed, err := strconv.Atoi(params["cursor"]); err == nil && parsed > 0 {
			offset = parsed
		}
	}
	input := application.DiscoverUsersInput{
		UserId: valueobject.NewUserId(userID),
		Limit:  limit,
		Offset: offset,
	}

	output, err := discoverUsersUC.Execute(ctx, input)
	if err != nil {
		return mapErrorResponse(err)
	}

	refs := []ports.MediaReference{}
	for _, item := range output.Items {
		refs = append(refs, item.CommonMedia...)
	}
	found := map[string]ports.MediaDetails{}
	if mediaCatalogClient != nil && len(refs) > 0 {
		if details, err := mediaCatalogClient.BatchGetMedia(ctx, refs); err == nil {
			found = details
		}
	}
	items := make([]map[string]interface{}, len(output.Items))
	for i, item := range output.Items {
		common := []ports.MediaDetails{}
		details := mediaDetailsWithFallbackForMain(item.CommonMedia, found)
		for _, ref := range item.CommonMedia {
			common = append(common, details[ports.MediaKey(ref.MediaType, ref.MediaId)])
		}
		items[i] = map[string]interface{}{
			"userId":         item.UserId.String(),
			"displayName":    item.DisplayName,
			"avatarUrl":      item.AvatarUrl,
			"affinityScore":  item.AffinityScore,
			"commonGenres":   item.CommonGenres,
			"commonMediaIds": item.CommonMediaIds,
			"commonMedia":    common,
			"isFollowedByMe": false,
		}
	}

	nextCursor := ""
	if output.HasMore {
		nextCursor = strconv.Itoa(offset + limit)
	}
	return successResponse(map[string]interface{}{
		"items":      items,
		"nextCursor": nextCursor,
		"hasMore":    output.HasMore,
	})
}

func handleGetProfileActivity(ctx context.Context, authenticatedUserID, targetUserID string, request events.APIGatewayV2HTTPRequest) events.APIGatewayV2HTTPResponse {
	if listProfileActivityUC == nil {
		return httputil.ErrorResponseV2(http.StatusInternalServerError, "INTERNAL_ERROR", "profile activity use case not available")
	}
	params := parseQueryParams(request.RawQueryString)
	output, err := listProfileActivityUC.Execute(ctx, application.ListProfileActivityInput{ViewerId: valueobject.NewUserId(authenticatedUserID), UserId: valueobject.NewUserId(targetUserID), Limit: parseLimit(params, 20), Cursor: params["cursor"]})
	if err != nil {
		return mapErrorResponse(err)
	}
	return successResponse(output)
}

func handleGetProfileAffinity(ctx context.Context, authenticatedUserID, targetUserID string) events.APIGatewayV2HTTPResponse {
	if getProfileAffinityUC == nil {
		return httputil.ErrorResponseV2(http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", "affinity is not available: user-tracking client not configured")
	}
	output, err := getProfileAffinityUC.Execute(ctx, application.GetProfileAffinityInput{ViewerId: valueobject.NewUserId(authenticatedUserID), UserId: valueobject.NewUserId(targetUserID)})
	if err != nil {
		return mapErrorResponse(err)
	}
	return successResponse(output)
}

func handleGetProfileLists(ctx context.Context, authenticatedUserID, targetUserID string, request events.APIGatewayV2HTTPRequest) events.APIGatewayV2HTTPResponse {
	if userTrackingListClient == nil {
		return httputil.ErrorResponseV2(http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", "profile lists are not available: user-tracking client not configured")
	}
	target := valueobject.NewUserId(targetUserID)
	profile, err := repo.GetProfile(ctx, target)
	if err != nil {
		return mapErrorResponse(err)
	}
	if !profile.IsPublic && authenticatedUserID != targetUserID {
		return httputil.ErrorResponseV2(http.StatusNotFound, "NOT_FOUND", "UserProfile not found")
	}
	params := parseQueryParams(request.RawQueryString)
	output, err := userTrackingListClient.ListPublicTracking(ctx, ports.PublicTrackingListInput{UserId: target, Status: params["status"], MediaType: params["mediaType"], Limit: parseLimit(params, 20), Cursor: params["cursor"]})
	if err != nil {
		return mapErrorResponse(err)
	}
	refs := make([]ports.MediaReference, 0, len(output.Items))
	for _, item := range output.Items {
		refs = append(refs, ports.MediaReference{MediaId: item.MediaId, MediaType: item.MediaType, FallbackTitle: item.Title})
	}
	found := map[string]ports.MediaDetails{}
	if mediaCatalogClient != nil && len(refs) > 0 {
		if details, err := mediaCatalogClient.BatchGetMedia(ctx, refs); err == nil {
			found = details
		}
	}
	for i := range output.Items {
		detail := mediaDetailsWithFallbackForMain([]ports.MediaReference{{MediaId: output.Items[i].MediaId, MediaType: output.Items[i].MediaType, FallbackTitle: output.Items[i].Title}}, found)[ports.MediaKey(output.Items[i].MediaType, output.Items[i].MediaId)]
		if detail.Title != "" {
			output.Items[i].Title = detail.Title
		}
		output.Items[i].PosterUrl = detail.PosterUrl
	}
	return successResponse(output)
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
		EventId      string                 `json:"eventId"`
		OccurredAt   string                 `json:"occurredAt"`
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
		EventId:      body.EventId,
	}
	if body.OccurredAt != "" {
		occurredAt, err := time.Parse(time.RFC3339Nano, body.OccurredAt)
		if err != nil {
			return httputil.ErrorResponseV2(http.StatusBadRequest, "VALIDATION_ERROR", "Invalid occurredAt")
		}
		input.OccurredAt = &occurredAt
	}

	if err := ingestActivityUC.Execute(ctx, input); err != nil {
		return mapErrorResponse(err)
	}

	return successResponse(map[string]string{"message": "ingested"})
}

// ---------------------------------------------------------------------------
// Response helpers
// ---------------------------------------------------------------------------

func profileResponseDTO(p *aggregate.UserProfile, followingCount, followerCount int, isFollowedByMe, followsMe bool) map[string]interface{} {
	return map[string]interface{}{
		"userId":         p.UserId.String(),
		"displayName":    p.DisplayName,
		"avatarUrl":      p.AvatarUrl,
		"isPublic":       p.IsPublic,
		"followingCount": followingCount,
		"followerCount":  followerCount,
		"isFollowedByMe": isFollowedByMe,
		"followsMe":      followsMe,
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

func followListItemDTO(ctx context.Context, authenticatedUserID string, listedUserID valueobject.UserId) map[string]interface{} {
	item := map[string]interface{}{
		"userId":      listedUserID.String(),
		"username":    "",
		"displayName": "",
		"avatarUrl":   "",
		"isFollowing": false,
	}

	profile, err := repo.GetProfile(ctx, listedUserID)
	if err == nil && (profile.IsPublic || listedUserID.String() == authenticatedUserID) {
		item["displayName"] = profile.DisplayName
		item["avatarUrl"] = profile.AvatarUrl
	}

	isFollowing, err := repo.IsFollowing(ctx, valueobject.NewUserId(authenticatedUserID), listedUserID)
	if err == nil {
		item["isFollowing"] = isFollowing
	}
	return item
}

func mediaDetailsWithFeedFallback(event *entity.ActivityEvent, found map[string]ports.MediaDetails) ports.MediaDetails {
	key := ports.MediaKey(event.MediaType.String(), event.MediaId.String())
	if detail, ok := found[key]; ok {
		if detail.Title == "" {
			detail.Title = event.MediaTitle
		}
		return detail
	}
	return ports.MediaDetails{MediaId: event.MediaId.String(), MediaType: event.MediaType.String(), Title: event.MediaTitle}
}

func mediaDetailsWithFallbackForMain(refs []ports.MediaReference, found map[string]ports.MediaDetails) map[string]ports.MediaDetails {
	out := make(map[string]ports.MediaDetails, len(refs))
	for _, ref := range refs {
		key := ports.MediaKey(ref.MediaType, ref.MediaId)
		detail, ok := found[key]
		if !ok {
			detail = ports.MediaDetails{MediaId: ref.MediaId, MediaType: ref.MediaType, Title: ref.FallbackTitle, PosterUrl: ref.FallbackPosterUrl}
		}
		if detail.Title == "" {
			detail.Title = ref.FallbackTitle
		}
		if detail.PosterUrl == "" {
			detail.PosterUrl = ref.FallbackPosterUrl
		}
		out[key] = detail
	}
	return out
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

func mapAvatarErrorResponse(err error) events.APIGatewayV2HTTPResponse {
	message := err.Error()
	if strings.HasPrefix(message, "upload avatar:") {
		return httputil.ErrorResponseV2(http.StatusBadGateway, "UPLOAD_FAILED", "failed to upload avatar")
	}
	if strings.HasPrefix(message, "update profile avatar:") {
		return httputil.ErrorResponseV2(http.StatusInternalServerError, "PROFILE_UPDATE_FAILED", "failed to update profile avatar")
	}
	return mapErrorResponse(err)
}

func mapErrorResponse(err error) events.APIGatewayV2HTTPResponse {
	if strings.Contains(err.Error(), "invalid follow cursor") {
		return httputil.ErrorResponseV2(http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
	}

	var de *sharperrors.DomainError
	if errors.As(err, &de) {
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
