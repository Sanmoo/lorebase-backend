package handlers

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/aws/aws-lambda-go/events"
	"github.com/lorebase/lorebase-backend/experience-bff/internal/clients"
	sharederrors "github.com/lorebase/lorebase-backend/shared/pkg/errors"
	httputil "github.com/lorebase/lorebase-backend/shared/pkg/http"
)

// SocialHandler handles social-related requests (profiles, feed, discover).
type SocialHandler struct {
	client clients.SocialOperator
	log    httputil.Logger
}

// NewSocialHandler creates a new SocialHandler.
func NewSocialHandler(client clients.SocialOperator, log httputil.Logger) *SocialHandler {
	return &SocialHandler{client: client, log: log}
}

// HandleGetProfile handles GET /users/{targetUserId} requests.
func (h *SocialHandler) HandleGetProfile(ctx context.Context, request events.APIGatewayV2HTTPRequest, locale string) (events.APIGatewayV2HTTPResponse, error) {
	authToken := ""
	if request.RequestContext.Authorizer != nil && request.RequestContext.Authorizer.JWT != nil {
		authToken = request.RequestContext.Authorizer.JWT.Claims["authToken"]
	}

	targetUserId := strings.TrimPrefix(request.RawPath, "/users/")
	// Remove any trailing path segments (e.g. /follow, /following, /followers)
	if idx := strings.Index(targetUserId, "/"); idx > 0 {
		targetUserId = targetUserId[:idx]
	}
	if targetUserId == "" {
		return httputil.ErrorResponseV2(http.StatusBadRequest, "BAD_REQUEST", "missing user ID"), nil
	}

	profile, err := h.client.GetProfile(ctx, targetUserId, authToken)
	if err != nil {
		return h.serviceError("get profile failed", err), nil
	}

	body, _ := json.Marshal(profile)
	return events.APIGatewayV2HTTPResponse{
		StatusCode: http.StatusOK,
		Body:       string(body),
		Headers:    map[string]string{"Content-Type": "application/json"},
	}, nil
}

// HandleUpdateProfile handles PUT /users requests.
func (h *SocialHandler) HandleUpdateProfile(ctx context.Context, request events.APIGatewayV2HTTPRequest, locale string) (events.APIGatewayV2HTTPResponse, error) {
	authToken := ""
	if request.RequestContext.Authorizer != nil && request.RequestContext.Authorizer.JWT != nil {
		authToken = request.RequestContext.Authorizer.JWT.Claims["authToken"]
	}
	if authToken == "" {
		return httputil.ErrorResponseV2(http.StatusUnauthorized, "UNAUTHORIZED", "missing user identification"), nil
	}

	var body clients.UpdateProfileBody
	if err := json.Unmarshal([]byte(request.Body), &body); err != nil {
		return httputil.ErrorResponseV2(http.StatusBadRequest, "BAD_REQUEST", "Invalid request body"), nil
	}

	profile, err := h.client.UpdateProfile(ctx, body, authToken)
	if err != nil {
		return h.serviceError("update profile failed", err), nil
	}

	resp, _ := json.Marshal(profile)
	return events.APIGatewayV2HTTPResponse{
		StatusCode: http.StatusOK,
		Body:       string(resp),
		Headers:    map[string]string{"Content-Type": "application/json"},
	}, nil
}

// HandleUpdateAvatar handles PUT /users/me/avatar requests.
func (h *SocialHandler) HandleUpdateAvatar(ctx context.Context, request events.APIGatewayV2HTTPRequest, locale string) (events.APIGatewayV2HTTPResponse, error) {
	authToken := authTokenFromRequest(request)
	if authToken == "" {
		return httputil.ErrorResponseV2(http.StatusUnauthorized, "UNAUTHORIZED", "missing user identification"), nil
	}

	body := []byte(request.Body)
	if request.IsBase64Encoded {
		decoded, err := base64.StdEncoding.DecodeString(request.Body)
		if err != nil {
			return httputil.ErrorResponseV2(http.StatusBadRequest, "BAD_REQUEST", "Invalid request body"), nil
		}
		body = decoded
	}

	profile, err := h.client.UpdateAvatar(ctx, body, contentTypeFromHeaders(request.Headers), authToken)
	if err != nil {
		if de := avatarDomainError(err); de != nil {
			return httputil.ErrorResponseV2(de.StatusCode, de.Code, de.Message), nil
		}
		return h.serviceError("update avatar failed", err), nil
	}

	resp, _ := json.Marshal(profile)
	return events.APIGatewayV2HTTPResponse{
		StatusCode: http.StatusOK,
		Body:       string(resp),
		Headers:    map[string]string{"Content-Type": "application/json"},
	}, nil
}

// HandleFollow handles POST /users/{targetUserId}/follow requests.
func (h *SocialHandler) HandleFollow(ctx context.Context, request events.APIGatewayV2HTTPRequest, locale string) (events.APIGatewayV2HTTPResponse, error) {
	authToken := ""
	if request.RequestContext.Authorizer != nil && request.RequestContext.Authorizer.JWT != nil {
		authToken = request.RequestContext.Authorizer.JWT.Claims["authToken"]
	}
	if authToken == "" {
		return httputil.ErrorResponseV2(http.StatusUnauthorized, "UNAUTHORIZED", "missing user identification"), nil
	}

	targetUserId := extractUserIDFromPath(request.RawPath, "/users/", "/follow")
	if targetUserId == "" {
		return httputil.ErrorResponseV2(http.StatusBadRequest, "BAD_REQUEST", "missing target user ID"), nil
	}

	if err := h.client.Follow(ctx, targetUserId, authToken); err != nil {
		return h.serviceError("follow failed", err), nil
	}

	return events.APIGatewayV2HTTPResponse{
		StatusCode: http.StatusCreated,
		Body:       `{"message":"followed"}`,
		Headers:    map[string]string{"Content-Type": "application/json"},
	}, nil
}

// HandleUnfollow handles DELETE /users/{targetUserId}/follow requests.
func (h *SocialHandler) HandleUnfollow(ctx context.Context, request events.APIGatewayV2HTTPRequest, locale string) (events.APIGatewayV2HTTPResponse, error) {
	authToken := ""
	if request.RequestContext.Authorizer != nil && request.RequestContext.Authorizer.JWT != nil {
		authToken = request.RequestContext.Authorizer.JWT.Claims["authToken"]
	}
	if authToken == "" {
		return httputil.ErrorResponseV2(http.StatusUnauthorized, "UNAUTHORIZED", "missing user identification"), nil
	}

	targetUserId := extractUserIDFromPath(request.RawPath, "/users/", "/follow")
	if targetUserId == "" {
		return httputil.ErrorResponseV2(http.StatusBadRequest, "BAD_REQUEST", "missing target user ID"), nil
	}

	if err := h.client.Unfollow(ctx, targetUserId, authToken); err != nil {
		return h.serviceError("unfollow failed", err), nil
	}

	return events.APIGatewayV2HTTPResponse{
		StatusCode: http.StatusNoContent,
		Headers:    map[string]string{"Content-Type": "application/json"},
	}, nil
}

// HandleListFollowing handles GET /users/{userId}/following requests.
func (h *SocialHandler) HandleListFollowing(ctx context.Context, request events.APIGatewayV2HTTPRequest, locale string) (events.APIGatewayV2HTTPResponse, error) {
	authToken := ""
	if request.RequestContext.Authorizer != nil && request.RequestContext.Authorizer.JWT != nil {
		authToken = request.RequestContext.Authorizer.JWT.Claims["authToken"]
	}

	userId := extractUserIDFromPath(request.RawPath, "/users/", "/following")
	if userId == "" {
		return httputil.ErrorResponseV2(http.StatusBadRequest, "BAD_REQUEST", "missing user ID"), nil
	}
	if userId == "me" && request.RequestContext.Authorizer != nil && request.RequestContext.Authorizer.JWT != nil {
		userId = request.RequestContext.Authorizer.JWT.Claims["sub"]
	}

	limit := parseLimit(request, 10)
	result, err := h.client.ListFollowing(ctx, userId, limit, request.QueryStringParameters["cursor"], authToken)
	if err != nil {
		return h.serviceError("list following failed", err), nil
	}

	body, _ := json.Marshal(result)
	return events.APIGatewayV2HTTPResponse{
		StatusCode: http.StatusOK,
		Body:       string(body),
		Headers:    map[string]string{"Content-Type": "application/json"},
	}, nil
}

// HandleListFollowers handles GET /users/{userId}/followers requests.
func (h *SocialHandler) HandleListFollowers(ctx context.Context, request events.APIGatewayV2HTTPRequest, locale string) (events.APIGatewayV2HTTPResponse, error) {
	authToken := ""
	if request.RequestContext.Authorizer != nil && request.RequestContext.Authorizer.JWT != nil {
		authToken = request.RequestContext.Authorizer.JWT.Claims["authToken"]
	}

	userId := extractUserIDFromPath(request.RawPath, "/users/", "/followers")
	if userId == "" {
		return httputil.ErrorResponseV2(http.StatusBadRequest, "BAD_REQUEST", "missing user ID"), nil
	}
	if userId == "me" && request.RequestContext.Authorizer != nil && request.RequestContext.Authorizer.JWT != nil {
		userId = request.RequestContext.Authorizer.JWT.Claims["sub"]
	}

	limit := parseLimit(request, 10)
	result, err := h.client.ListFollowers(ctx, userId, limit, request.QueryStringParameters["cursor"], authToken)
	if err != nil {
		return h.serviceError("list followers failed", err), nil
	}

	body, _ := json.Marshal(result)
	return events.APIGatewayV2HTTPResponse{
		StatusCode: http.StatusOK,
		Body:       string(body),
		Headers:    map[string]string{"Content-Type": "application/json"},
	}, nil
}

// HandleGetFeed handles GET /feed requests.
func (h *SocialHandler) HandleGetFeed(ctx context.Context, request events.APIGatewayV2HTTPRequest, locale string) (events.APIGatewayV2HTTPResponse, error) {
	authToken := ""
	if request.RequestContext.Authorizer != nil && request.RequestContext.Authorizer.JWT != nil {
		authToken = request.RequestContext.Authorizer.JWT.Claims["authToken"]
	}
	if authToken == "" {
		return httputil.ErrorResponseV2(http.StatusUnauthorized, "UNAUTHORIZED", "missing user identification"), nil
	}

	limit := parseLimit(request, 20)
	result, err := h.client.GetFeed(ctx, limit, request.QueryStringParameters["cursor"], authToken)
	if err != nil {
		return h.serviceError("get feed failed", err), nil
	}

	body, _ := json.Marshal(result)
	return events.APIGatewayV2HTTPResponse{
		StatusCode: http.StatusOK,
		Body:       string(body),
		Headers:    map[string]string{"Content-Type": "application/json"},
	}, nil
}

// HandleDiscover handles GET /discover requests.
func (h *SocialHandler) HandleDiscover(ctx context.Context, request events.APIGatewayV2HTTPRequest, locale string) (events.APIGatewayV2HTTPResponse, error) {
	authToken := ""
	if request.RequestContext.Authorizer != nil && request.RequestContext.Authorizer.JWT != nil {
		authToken = request.RequestContext.Authorizer.JWT.Claims["authToken"]
	}
	if authToken == "" {
		return httputil.ErrorResponseV2(http.StatusUnauthorized, "UNAUTHORIZED", "missing user identification"), nil
	}

	limit := 10
	if limitStr := request.QueryStringParameters["limit"]; limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	result, err := h.client.Discover(ctx, limit, request.QueryStringParameters["cursor"], authToken)
	if err != nil {
		return h.serviceError("discover failed", err), nil
	}

	body, _ := json.Marshal(result)
	return events.APIGatewayV2HTTPResponse{
		StatusCode: http.StatusOK,
		Body:       string(body),
		Headers:    map[string]string{"Content-Type": "application/json"},
	}, nil
}

// HandleGetProfileActivity handles GET /profiles/{userId}/activity requests.
func (h *SocialHandler) HandleGetProfileActivity(ctx context.Context, request events.APIGatewayV2HTTPRequest, locale string) (events.APIGatewayV2HTTPResponse, error) {
	authToken := authTokenFromRequest(request)
	userId := extractProfileUserIDFromPath(request.RawPath, "/activity")
	if userId == "" {
		return httputil.ErrorResponseV2(http.StatusBadRequest, "BAD_REQUEST", "missing user ID"), nil
	}
	limit := parseLimit(request, 20)
	result, err := h.client.GetProfileActivity(ctx, userId, limit, request.QueryStringParameters["cursor"], authToken)
	if err != nil {
		return h.serviceError("get profile activity failed", err), nil
	}
	body, _ := json.Marshal(result)
	return events.APIGatewayV2HTTPResponse{StatusCode: http.StatusOK, Body: string(body), Headers: map[string]string{"Content-Type": "application/json"}}, nil
}

// HandleGetProfileAffinity handles GET /profiles/{userId}/affinity requests.
func (h *SocialHandler) HandleGetProfileAffinity(ctx context.Context, request events.APIGatewayV2HTTPRequest, locale string) (events.APIGatewayV2HTTPResponse, error) {
	authToken := authTokenFromRequest(request)
	if authToken == "" {
		return httputil.ErrorResponseV2(http.StatusUnauthorized, "UNAUTHORIZED", "missing user identification"), nil
	}
	userId := extractProfileUserIDFromPath(request.RawPath, "/affinity")
	if userId == "" {
		return httputil.ErrorResponseV2(http.StatusBadRequest, "BAD_REQUEST", "missing user ID"), nil
	}
	result, err := h.client.GetProfileAffinity(ctx, userId, authToken)
	if err != nil {
		return h.serviceError("get profile affinity failed", err), nil
	}
	body, _ := json.Marshal(result)
	return events.APIGatewayV2HTTPResponse{StatusCode: http.StatusOK, Body: string(body), Headers: map[string]string{"Content-Type": "application/json"}}, nil
}

// HandleGetProfileLists handles GET /profiles/{userId}/lists requests.
func (h *SocialHandler) HandleGetProfileLists(ctx context.Context, request events.APIGatewayV2HTTPRequest, locale string) (events.APIGatewayV2HTTPResponse, error) {
	authToken := authTokenFromRequest(request)
	userId := extractProfileUserIDFromPath(request.RawPath, "/lists")
	if userId == "" {
		return httputil.ErrorResponseV2(http.StatusBadRequest, "BAD_REQUEST", "missing user ID"), nil
	}
	limit := parseLimit(request, 20)
	result, err := h.client.GetProfileLists(ctx, userId, request.QueryStringParameters["status"], request.QueryStringParameters["mediaType"], limit, request.QueryStringParameters["cursor"], authToken)
	if err != nil {
		return h.serviceError("get profile lists failed", err), nil
	}
	body, _ := json.Marshal(result)
	return events.APIGatewayV2HTTPResponse{StatusCode: http.StatusOK, Body: string(body), Headers: map[string]string{"Content-Type": "application/json"}}, nil
}

func authTokenFromRequest(request events.APIGatewayV2HTTPRequest) string {
	if request.RequestContext.Authorizer != nil && request.RequestContext.Authorizer.JWT != nil {
		return request.RequestContext.Authorizer.JWT.Claims["authToken"]
	}
	return ""
}

func contentTypeFromHeaders(headers map[string]string) string {
	for k, v := range headers {
		if strings.EqualFold(k, "Content-Type") {
			return v
		}
	}
	return ""
}

func avatarDomainError(err error) *sharederrors.DomainError {
	var de *sharederrors.DomainError
	if !errors.As(err, &de) || de.StatusCode < 400 {
		return nil
	}
	switch de.Code {
	case "VALIDATION_ERROR", "PAYLOAD_TOO_LARGE", "UNSUPPORTED_MEDIA_TYPE", "UPLOAD_FAILED", "PROFILE_UPDATE_FAILED":
		return de
	default:
		return nil
	}
}

func parseLimit(request events.APIGatewayV2HTTPRequest, defaultLimit int) int {
	limit := defaultLimit
	if limitStr := request.QueryStringParameters["limit"]; limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}
	return limit
}

func extractProfileUserIDFromPath(rawPath, suffix string) string {
	if strings.HasPrefix(rawPath, "/profiles/") {
		return extractUserIDFromPath(rawPath, "/profiles/", suffix)
	}
	return extractUserIDFromPath(rawPath, "/users/", suffix)
}

// extractUserIDFromPath extracts a user ID from a path between a prefix and a suffix.
// e.g. extractUserIDFromPath("/users/abc123/follow", "/users/", "/follow") -> "abc123"
func extractUserIDFromPath(rawPath, prefix, suffix string) string {
	trimmed := strings.TrimPrefix(rawPath, prefix)
	if idx := strings.Index(trimmed, suffix); idx > 0 {
		return trimmed[:idx]
	}
	// If the trimmed string starts with the suffix, there is no user ID
	if strings.HasPrefix(trimmed, suffix) || trimmed == "" {
		return ""
	}
	return trimmed
}

func (h *SocialHandler) internalError(msg string, err error) events.APIGatewayV2HTTPResponse {
	return httputil.InternalErrorResponseV2(h.log, msg, err)
}

func (h *SocialHandler) serviceError(msg string, err error) events.APIGatewayV2HTTPResponse {
	return httputil.ServiceErrorResponseV2(h.log, msg, err)
}
