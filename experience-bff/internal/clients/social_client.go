package clients

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	sharedaws "github.com/lorebase/lorebase-backend/shared/pkg/aws"
	sharederrors "github.com/lorebase/lorebase-backend/shared/pkg/errors"
)

// SocialClient provides access to the Social Context service.
type SocialClient struct {
	lambdaClient *sharedaws.LambdaClient
	serviceURL   string
}

// NewSocialClient creates a new SocialClient.
func NewSocialClient(lambdaClient *sharedaws.LambdaClient, serviceURL string) *SocialClient {
	return &SocialClient{
		lambdaClient: lambdaClient,
		serviceURL:   serviceURL,
	}
}

// GetProfile retrieves a user's profile.
func (c *SocialClient) GetProfile(ctx context.Context, userId, authToken string) (*ProfileResponse, error) {
	hdrs := map[string]string{}
	if authToken != "" {
		hdrs["Authorization"] = "Bearer " + authToken
	}

	responseBody, err := c.lambdaClient.Invoke(ctx, c.serviceURL, http.MethodGet, "/profiles/"+userId, nil, nil, hdrs)
	if err != nil {
		return nil, fmt.Errorf("failed to get profile: %w", err)
	}

	var profile ProfileResponse
	if err := json.Unmarshal(responseBody, &profile); err != nil {
		return nil, fmt.Errorf("failed to parse profile response: %w", err)
	}

	return &profile, nil
}

// UpdateProfile updates the authenticated user's profile.
func (c *SocialClient) UpdateProfile(ctx context.Context, body UpdateProfileBody, authToken string) (*ProfileResponse, error) {
	reqBody, _ := json.Marshal(body)

	hdrs := map[string]string{}
	if authToken != "" {
		hdrs["Authorization"] = "Bearer " + authToken
	}

	responseBody, err := c.lambdaClient.Invoke(ctx, c.serviceURL, http.MethodPut, "/profiles/me", nil, reqBody, hdrs)
	if err != nil {
		return nil, fmt.Errorf("failed to update profile: %w", err)
	}

	var profile ProfileResponse
	if err := json.Unmarshal(responseBody, &profile); err != nil {
		return nil, fmt.Errorf("failed to parse profile response: %w", err)
	}

	return &profile, nil
}

// UpdateAvatar updates the authenticated user's avatar.
func (c *SocialClient) UpdateAvatar(ctx context.Context, body []byte, contentType, authToken string) (*ProfileResponse, error) {
	hdrs := map[string]string{}
	if contentType != "" {
		hdrs["Content-Type"] = contentType
	}
	if authToken != "" {
		hdrs["Authorization"] = "Bearer " + authToken
	}

	responseBody, err := c.lambdaClient.Invoke(ctx, c.serviceURL, http.MethodPut, "/profiles/me/avatar", nil, body, hdrs)
	if err != nil {
		return nil, fmt.Errorf("failed to update avatar: %w", preserveAvatarError(err))
	}

	var profile ProfileResponse
	if err := json.Unmarshal(responseBody, &profile); err != nil {
		return nil, fmt.Errorf("failed to parse profile response: %w", err)
	}

	return &profile, nil
}

func preserveAvatarError(err error) error {
	var de *sharederrors.DomainError
	if !errors.As(err, &de) || de.Code != "LAMBDA_ERROR" {
		return err
	}

	var body struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if json.Unmarshal([]byte(de.Message), &body) != nil || body.Error.Code == "" || body.Error.Message == "" {
		return err
	}

	return &sharederrors.DomainError{Code: body.Error.Code, Message: body.Error.Message, StatusCode: de.StatusCode}
}

// Follow follows a user.
func (c *SocialClient) Follow(ctx context.Context, userId, authToken string) error {
	hdrs := map[string]string{}
	if authToken != "" {
		hdrs["Authorization"] = "Bearer " + authToken
	}

	_, err := c.lambdaClient.Invoke(ctx, c.serviceURL, http.MethodPost, "/follows/"+userId, nil, nil, hdrs)
	if err != nil {
		return fmt.Errorf("failed to follow user: %w", err)
	}

	return nil
}

// Unfollow unfollows a user.
func (c *SocialClient) Unfollow(ctx context.Context, userId, authToken string) error {
	hdrs := map[string]string{}
	if authToken != "" {
		hdrs["Authorization"] = "Bearer " + authToken
	}

	_, err := c.lambdaClient.Invoke(ctx, c.serviceURL, http.MethodDelete, "/follows/"+userId, nil, nil, hdrs)
	if err != nil {
		return fmt.Errorf("failed to unfollow user: %w", err)
	}

	return nil
}

// ListFollowing retrieves the list of users that a user follows.
func (c *SocialClient) ListFollowing(ctx context.Context, userId string, limit int, cursor, authToken string) (*ListResponse, error) {
	queryParams := map[string]string{}
	if limit > 0 {
		queryParams["limit"] = strconv.Itoa(limit)
	}
	if cursor != "" {
		queryParams["cursor"] = cursor
	}

	hdrs := map[string]string{}
	if authToken != "" {
		hdrs["Authorization"] = "Bearer " + authToken
	}

	responseBody, err := c.lambdaClient.Invoke(ctx, c.serviceURL, http.MethodGet, "/follows/"+userId+"/following", queryParams, nil, hdrs)
	if err != nil {
		return nil, fmt.Errorf("failed to list following: %w", err)
	}

	var response ListResponse
	if err := json.Unmarshal(responseBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse following list response: %w", err)
	}

	return &response, nil
}

// ListFollowers retrieves the list of followers for a user.
func (c *SocialClient) ListFollowers(ctx context.Context, userId string, limit int, cursor, authToken string) (*ListResponse, error) {
	queryParams := map[string]string{}
	if limit > 0 {
		queryParams["limit"] = strconv.Itoa(limit)
	}
	if cursor != "" {
		queryParams["cursor"] = cursor
	}

	hdrs := map[string]string{}
	if authToken != "" {
		hdrs["Authorization"] = "Bearer " + authToken
	}

	responseBody, err := c.lambdaClient.Invoke(ctx, c.serviceURL, http.MethodGet, "/follows/"+userId+"/followers", queryParams, nil, hdrs)
	if err != nil {
		return nil, fmt.Errorf("failed to list followers: %w", err)
	}

	var response ListResponse
	if err := json.Unmarshal(responseBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse followers list response: %w", err)
	}

	return &response, nil
}

// GetFeed retrieves the feed for the authenticated user.
func (c *SocialClient) GetFeed(ctx context.Context, limit int, cursor, authToken string) (*FeedResponse, error) {
	queryParams := map[string]string{}
	if limit > 0 {
		queryParams["limit"] = strconv.Itoa(limit)
	}
	if cursor != "" {
		queryParams["cursor"] = cursor
	}

	hdrs := map[string]string{}
	if authToken != "" {
		hdrs["Authorization"] = "Bearer " + authToken
	}

	responseBody, err := c.lambdaClient.Invoke(ctx, c.serviceURL, http.MethodGet, "/feed", queryParams, nil, hdrs)
	if err != nil {
		return nil, fmt.Errorf("failed to get feed: %w", err)
	}

	var feed FeedResponse
	if err := json.Unmarshal(responseBody, &feed); err != nil {
		return nil, fmt.Errorf("failed to parse feed response: %w", err)
	}

	return &feed, nil
}

// Discover retrieves user discovery results.
func (c *SocialClient) Discover(ctx context.Context, limit int, cursor, authToken string) (*DiscoveryResponse, error) {
	queryParams := map[string]string{}
	if limit > 0 {
		queryParams["limit"] = strconv.Itoa(limit)
	}
	if cursor != "" {
		queryParams["cursor"] = cursor
	}

	hdrs := map[string]string{}
	if authToken != "" {
		hdrs["Authorization"] = "Bearer " + authToken
	}

	responseBody, err := c.lambdaClient.Invoke(ctx, c.serviceURL, http.MethodGet, "/discover", queryParams, nil, hdrs)
	if err != nil {
		return nil, fmt.Errorf("failed to discover users: %w", err)
	}

	var discovery DiscoveryResponse
	if err := json.Unmarshal(responseBody, &discovery); err != nil {
		return nil, fmt.Errorf("failed to parse discover response: %w", err)
	}

	return &discovery, nil
}

// GetProfileActivity retrieves public activity for a profile.
func (c *SocialClient) GetProfileActivity(ctx context.Context, userId string, limit int, cursor, authToken string) (*ProfileActivityResponse, error) {
	queryParams := map[string]string{}
	if limit > 0 {
		queryParams["limit"] = strconv.Itoa(limit)
	}
	if cursor != "" {
		queryParams["cursor"] = cursor
	}

	hdrs := map[string]string{}
	if authToken != "" {
		hdrs["Authorization"] = "Bearer " + authToken
	}

	responseBody, err := c.lambdaClient.Invoke(ctx, c.serviceURL, http.MethodGet, "/profiles/"+userId+"/activity", queryParams, nil, hdrs)
	if err != nil {
		return nil, fmt.Errorf("failed to get profile activity: %w", err)
	}

	var response ProfileActivityResponse
	if err := json.Unmarshal(responseBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse profile activity response: %w", err)
	}
	return &response, nil
}

// GetProfileAffinity retrieves affinity between the authenticated user and a profile.
func (c *SocialClient) GetProfileAffinity(ctx context.Context, userId, authToken string) (*ProfileAffinityResponse, error) {
	hdrs := map[string]string{}
	if authToken != "" {
		hdrs["Authorization"] = "Bearer " + authToken
	}

	responseBody, err := c.lambdaClient.Invoke(ctx, c.serviceURL, http.MethodGet, "/profiles/"+userId+"/affinity", nil, nil, hdrs)
	if err != nil {
		return nil, fmt.Errorf("failed to get profile affinity: %w", err)
	}

	var response ProfileAffinityResponse
	if err := json.Unmarshal(responseBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse profile affinity response: %w", err)
	}
	return &response, nil
}

// GetProfileLists retrieves public lists for a profile.
func (c *SocialClient) GetProfileLists(ctx context.Context, userId, status, mediaType string, limit int, cursor, authToken string) (*ProfileListsResponse, error) {
	queryParams := map[string]string{}
	if status != "" {
		queryParams["status"] = status
	}
	if mediaType != "" {
		queryParams["mediaType"] = mediaType
	}
	if limit > 0 {
		queryParams["limit"] = strconv.Itoa(limit)
	}
	if cursor != "" {
		queryParams["cursor"] = cursor
	}

	hdrs := map[string]string{}
	if authToken != "" {
		hdrs["Authorization"] = "Bearer " + authToken
	}

	responseBody, err := c.lambdaClient.Invoke(ctx, c.serviceURL, http.MethodGet, "/profiles/"+userId+"/lists", queryParams, nil, hdrs)
	if err != nil {
		return nil, fmt.Errorf("failed to get profile lists: %w", err)
	}

	var response ProfileListsResponse
	if err := json.Unmarshal(responseBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse profile lists response: %w", err)
	}
	return &response, nil
}
