package handlers

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/aws/aws-lambda-go/events"
	"github.com/lorebase/lorebase-backend/experience-bff/internal/clients"
	sharederrors "github.com/lorebase/lorebase-backend/shared/pkg/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// MockSocialOperator is a mock implementation of clients.SocialOperator.
type MockSocialOperator struct {
	mock.Mock
}

func (m *MockSocialOperator) GetProfile(ctx context.Context, userId, authToken string) (*clients.ProfileResponse, error) {
	args := m.Called(ctx, userId, authToken)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*clients.ProfileResponse), args.Error(1)
}

func (m *MockSocialOperator) UpdateProfile(ctx context.Context, body clients.UpdateProfileBody, authToken string) (*clients.ProfileResponse, error) {
	args := m.Called(ctx, body, authToken)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*clients.ProfileResponse), args.Error(1)
}

func (m *MockSocialOperator) UpdateAvatar(ctx context.Context, body []byte, contentType, authToken string) (*clients.ProfileResponse, error) {
	args := m.Called(ctx, body, contentType, authToken)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*clients.ProfileResponse), args.Error(1)
}

func (m *MockSocialOperator) Follow(ctx context.Context, userId, authToken string) error {
	args := m.Called(ctx, userId, authToken)
	return args.Error(0)
}

func (m *MockSocialOperator) Unfollow(ctx context.Context, userId, authToken string) error {
	args := m.Called(ctx, userId, authToken)
	return args.Error(0)
}

func (m *MockSocialOperator) ListFollowing(ctx context.Context, userId string, limit int, cursor, authToken string) (*clients.ListResponse, error) {
	args := m.Called(ctx, userId, limit, cursor, authToken)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*clients.ListResponse), args.Error(1)
}

func (m *MockSocialOperator) ListFollowers(ctx context.Context, userId string, limit int, cursor, authToken string) (*clients.ListResponse, error) {
	args := m.Called(ctx, userId, limit, cursor, authToken)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*clients.ListResponse), args.Error(1)
}

func (m *MockSocialOperator) GetFeed(ctx context.Context, limit int, cursor, authToken string) (*clients.FeedResponse, error) {
	args := m.Called(ctx, limit, cursor, authToken)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*clients.FeedResponse), args.Error(1)
}

func (m *MockSocialOperator) Discover(ctx context.Context, limit int, cursor, authToken string) (*clients.DiscoveryResponse, error) {
	args := m.Called(ctx, limit, cursor, authToken)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*clients.DiscoveryResponse), args.Error(1)
}

func (m *MockSocialOperator) GetProfileActivity(ctx context.Context, userId string, limit int, cursor, authToken string) (*clients.ProfileActivityResponse, error) {
	args := m.Called(ctx, userId, limit, cursor, authToken)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*clients.ProfileActivityResponse), args.Error(1)
}

func (m *MockSocialOperator) GetProfileAffinity(ctx context.Context, userId, authToken string) (*clients.ProfileAffinityResponse, error) {
	args := m.Called(ctx, userId, authToken)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*clients.ProfileAffinityResponse), args.Error(1)
}

func (m *MockSocialOperator) GetProfileLists(ctx context.Context, userId, status, mediaType string, limit int, cursor, authToken string) (*clients.ProfileListsResponse, error) {
	args := m.Called(ctx, userId, status, mediaType, limit, cursor, authToken)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*clients.ProfileListsResponse), args.Error(1)
}

func assertUnauthorizedWithoutClientCall(t *testing.T, name string, run func(*SocialHandler) (events.APIGatewayV2HTTPResponse, error)) {
	t.Helper()
	mockClient := new(MockSocialOperator)
	h := &SocialHandler{client: mockClient, log: &mockLogger{}}

	resp, err := run(h)
	require.NoError(t, err, name)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode, name)
	mockClient.AssertExpectations(t)
}

func authRequest(rawPath string) events.APIGatewayV2HTTPRequest {
	return events.APIGatewayV2HTTPRequest{
		RawPath: rawPath,
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{
				JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{
					Claims: map[string]string{"authToken": "tok", "sub": "auth-user"},
				},
			},
		},
	}
}

func TestSocialHandler_RequiresAuthForSocialEndpoints(t *testing.T) {
	tests := []struct {
		name string
		run  func(*SocialHandler) (events.APIGatewayV2HTTPResponse, error)
	}{
		{"get profile", func(h *SocialHandler) (events.APIGatewayV2HTTPResponse, error) {
			return h.HandleGetProfile(context.Background(), events.APIGatewayV2HTTPRequest{RawPath: "/users/user-1"}, "pt-BR")
		}},
		{"update profile", func(h *SocialHandler) (events.APIGatewayV2HTTPResponse, error) {
			return h.HandleUpdateProfile(context.Background(), events.APIGatewayV2HTTPRequest{Body: `{"displayName":"Name"}`}, "pt-BR")
		}},
		{"follow", func(h *SocialHandler) (events.APIGatewayV2HTTPResponse, error) {
			return h.HandleFollow(context.Background(), events.APIGatewayV2HTTPRequest{RawPath: "/users/user-1/follow"}, "pt-BR")
		}},
		{"unfollow", func(h *SocialHandler) (events.APIGatewayV2HTTPResponse, error) {
			return h.HandleUnfollow(context.Background(), events.APIGatewayV2HTTPRequest{RawPath: "/users/user-1/follow"}, "pt-BR")
		}},
		{"list following", func(h *SocialHandler) (events.APIGatewayV2HTTPResponse, error) {
			return h.HandleListFollowing(context.Background(), events.APIGatewayV2HTTPRequest{RawPath: "/users/user-1/following"}, "pt-BR")
		}},
		{"list followers", func(h *SocialHandler) (events.APIGatewayV2HTTPResponse, error) {
			return h.HandleListFollowers(context.Background(), events.APIGatewayV2HTTPRequest{RawPath: "/users/user-1/followers"}, "pt-BR")
		}},
		{"feed", func(h *SocialHandler) (events.APIGatewayV2HTTPResponse, error) {
			return h.HandleGetFeed(context.Background(), events.APIGatewayV2HTTPRequest{}, "pt-BR")
		}},
		{"discover", func(h *SocialHandler) (events.APIGatewayV2HTTPResponse, error) {
			return h.HandleDiscover(context.Background(), events.APIGatewayV2HTTPRequest{}, "pt-BR")
		}},
		{"profile activity", func(h *SocialHandler) (events.APIGatewayV2HTTPResponse, error) {
			return h.HandleGetProfileActivity(context.Background(), events.APIGatewayV2HTTPRequest{RawPath: "/profiles/user-1/activity"}, "pt-BR")
		}},
		{"profile affinity", func(h *SocialHandler) (events.APIGatewayV2HTTPResponse, error) {
			return h.HandleGetProfileAffinity(context.Background(), events.APIGatewayV2HTTPRequest{RawPath: "/profiles/user-1/affinity"}, "pt-BR")
		}},
		{"profile lists", func(h *SocialHandler) (events.APIGatewayV2HTTPResponse, error) {
			return h.HandleGetProfileLists(context.Background(), events.APIGatewayV2HTTPRequest{RawPath: "/profiles/user-1/lists"}, "pt-BR")
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertUnauthorizedWithoutClientCall(t, tt.name, tt.run)
		})
	}
}

// ── GetProfile tests ────────────────────────────────

func TestSocialHandler_HandleGetProfile_Success(t *testing.T) {
	mockClient := new(MockSocialOperator)
	mockClient.On("GetProfile", mock.Anything, "target-1", "tok").
		Return(&clients.ProfileResponse{
			UserId: "target-1", Username: "janedoe", DisplayName: "Jane Doe",
			IsFollowedByMe: true,
			FollowsMe:      true,
		}, nil)
	h := &SocialHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{
				JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{
					Claims: map[string]string{"authToken": "tok"},
				},
			},
		},
		RawPath: "/users/target-1",
	}
	resp, err := h.HandleGetProfile(context.Background(), req, "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	var profile clients.ProfileResponse
	json.Unmarshal([]byte(resp.Body), &profile)
	assert.Equal(t, "janedoe", profile.Username)
	assert.True(t, profile.IsFollowedByMe)
	assert.True(t, profile.FollowsMe)
	assert.NotContains(t, resp.Body, "isFollowing")
}

func TestSocialHandler_HandleGetProfile_MissingID(t *testing.T) {
	h := &SocialHandler{log: &mockLogger{}}
	req := authRequest("/users/")
	resp, _ := h.HandleGetProfile(context.Background(), req, "pt-BR")
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestSocialHandler_HandleGetProfile_ClientError(t *testing.T) {
	mockClient := new(MockSocialOperator)
	mockClient.On("GetProfile", mock.Anything, "target-1", "tok").Return(nil, assert.AnError)
	h := &SocialHandler{client: mockClient, log: &mockLogger{}}
	req := authRequest("/users/target-1")
	resp, _ := h.HandleGetProfile(context.Background(), req, "pt-BR")
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}

// ── UpdateProfile tests ─────────────────────────────

func TestSocialHandler_HandleUpdateProfile_Success(t *testing.T) {
	mockClient := new(MockSocialOperator)
	body := clients.UpdateProfileBody{DisplayName: "New Name", Bio: "New bio"}
	mockClient.On("UpdateProfile", mock.Anything, body, "tok").
		Return(&clients.ProfileResponse{UserId: "u1", DisplayName: "New Name", Bio: "New bio"}, nil)
	h := &SocialHandler{client: mockClient, log: &mockLogger{}}
	reqBody, _ := json.Marshal(body)
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{
				JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{
					Claims: map[string]string{"authToken": "tok"},
				},
			},
		},
		Body: string(reqBody),
	}
	resp, err := h.HandleUpdateProfile(context.Background(), req, "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	var profile clients.ProfileResponse
	json.Unmarshal([]byte(resp.Body), &profile)
	assert.Equal(t, "New Name", profile.DisplayName)
}

func TestSocialHandler_HandleUpdateProfile_NoAuth(t *testing.T) {
	h := &SocialHandler{log: &mockLogger{}}
	resp, _ := h.HandleUpdateProfile(context.Background(), events.APIGatewayV2HTTPRequest{}, "pt-BR")
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestSocialHandler_HandleUpdateProfile_InvalidBody(t *testing.T) {
	h := &SocialHandler{log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{
				JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{
					Claims: map[string]string{"authToken": "tok"},
				},
			},
		},
		Body: "invalid json",
	}
	resp, _ := h.HandleUpdateProfile(context.Background(), req, "pt-BR")
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestSocialHandler_HandleUpdateProfile_ClientError(t *testing.T) {
	mockClient := new(MockSocialOperator)
	mockClient.On("UpdateProfile", mock.Anything, mock.Anything, "tok").Return(nil, assert.AnError)
	h := &SocialHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{
				JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{
					Claims: map[string]string{"authToken": "tok"},
				},
			},
		},
		Body: `{"displayName":"test"}`,
	}
	resp, _ := h.HandleUpdateProfile(context.Background(), req, "pt-BR")
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}

// ── UpdateAvatar tests ──────────────────────────────

func TestSocialHandler_HandleUpdateAvatar_Success(t *testing.T) {
	mockClient := new(MockSocialOperator)
	body := []byte("avatar-bytes")
	mockClient.On("UpdateAvatar", mock.Anything, body, "image/png", "tok").
		Return(&clients.ProfileResponse{UserId: "u1", AvatarURL: "https://example.com/avatar.png"}, nil)
	h := &SocialHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{
				JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{
					Claims: map[string]string{"authToken": "tok"},
				},
			},
		},
		Headers: map[string]string{"content-type": "image/png"},
		Body:    string(body),
	}
	resp, err := h.HandleUpdateAvatar(context.Background(), req, "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	var profile clients.ProfileResponse
	json.Unmarshal([]byte(resp.Body), &profile)
	assert.Equal(t, "https://example.com/avatar.png", profile.AvatarURL)
	mockClient.AssertExpectations(t)
}

func TestSocialHandler_HandleUpdateAvatar_Base64Body(t *testing.T) {
	mockClient := new(MockSocialOperator)
	body := []byte{0x89, 0x50, 0x4e, 0x47}
	mockClient.On("UpdateAvatar", mock.Anything, body, "image/png", "tok").
		Return(&clients.ProfileResponse{UserId: "u1"}, nil)
	h := &SocialHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext:  events.APIGatewayV2HTTPRequestContext{Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: map[string]string{"authToken": "tok"}}}},
		Headers:         map[string]string{"Content-Type": "image/png"},
		Body:            base64.StdEncoding.EncodeToString(body),
		IsBase64Encoded: true,
	}
	resp, _ := h.HandleUpdateAvatar(context.Background(), req, "pt-BR")
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockClient.AssertExpectations(t)
}

func TestSocialHandler_HandleUpdateAvatar_NoAuth(t *testing.T) {
	h := &SocialHandler{log: &mockLogger{}}
	resp, _ := h.HandleUpdateAvatar(context.Background(), events.APIGatewayV2HTTPRequest{}, "pt-BR")
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestSocialHandler_HandleUpdateAvatar_InvalidBase64Body(t *testing.T) {
	h := &SocialHandler{log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext:  events.APIGatewayV2HTTPRequestContext{Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: map[string]string{"authToken": "tok"}}}},
		Body:            "not base64",
		IsBase64Encoded: true,
	}
	resp, _ := h.HandleUpdateAvatar(context.Background(), req, "pt-BR")
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestSocialHandler_HandleUpdateAvatar_NoContentType(t *testing.T) {
	mockClient := new(MockSocialOperator)
	mockClient.On("UpdateAvatar", mock.Anything, []byte("avatar-bytes"), "", "tok").
		Return(&clients.ProfileResponse{UserId: "u1"}, nil)
	h := &SocialHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: map[string]string{"authToken": "tok"}}}},
		Headers:        map[string]string{"Accept": "application/json"},
		Body:           "avatar-bytes",
	}
	resp, _ := h.HandleUpdateAvatar(context.Background(), req, "pt-BR")
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockClient.AssertExpectations(t)
}

func TestSocialHandler_HandleUpdateAvatar_ClientError(t *testing.T) {
	mockClient := new(MockSocialOperator)
	mockClient.On("UpdateAvatar", mock.Anything, []byte("avatar-bytes"), "image/jpeg", "tok").Return(nil, assert.AnError)
	h := &SocialHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: map[string]string{"authToken": "tok"}}}},
		Headers:        map[string]string{"Content-Type": "image/jpeg"},
		Body:           "avatar-bytes",
	}
	resp, _ := h.HandleUpdateAvatar(context.Background(), req, "pt-BR")
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}

func TestSocialHandler_HandleUpdateAvatar_PreservesAvatarErrorContracts(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		code       string
		message    string
	}{
		{name: "payload too large", statusCode: http.StatusRequestEntityTooLarge, code: "PAYLOAD_TOO_LARGE", message: "avatar image must be 5MB or smaller"},
		{name: "unsupported media type", statusCode: http.StatusUnsupportedMediaType, code: "UNSUPPORTED_MEDIA_TYPE", message: "avatar image must be JPEG, PNG, or WebP"},
		{name: "upload failed", statusCode: http.StatusBadGateway, code: "UPLOAD_FAILED", message: "failed to upload avatar"},
		{name: "profile update failed", statusCode: http.StatusInternalServerError, code: "PROFILE_UPDATE_FAILED", message: "failed to update profile avatar"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := new(MockSocialOperator)
			mockClient.On("UpdateAvatar", mock.Anything, []byte("avatar-bytes"), "image/png", "tok").Return(nil, &sharederrors.DomainError{Code: tt.code, Message: tt.message, StatusCode: tt.statusCode})
			h := &SocialHandler{client: mockClient, log: &mockLogger{}}
			req := events.APIGatewayV2HTTPRequest{
				RequestContext: events.APIGatewayV2HTTPRequestContext{Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: map[string]string{"authToken": "tok"}}}},
				Headers:        map[string]string{"Content-Type": "image/png"},
				Body:           "avatar-bytes",
			}

			resp, err := h.HandleUpdateAvatar(context.Background(), req, "pt-BR")
			require.NoError(t, err)
			assert.Equal(t, tt.statusCode, resp.StatusCode)
			var body map[string]map[string]string
			require.NoError(t, json.Unmarshal([]byte(resp.Body), &body))
			assert.Equal(t, tt.code, body["error"]["code"])
			assert.Equal(t, tt.message, body["error"]["message"])
			mockClient.AssertExpectations(t)
		})
	}
}

func TestSocialHandler_HandleUpdateAvatar_NonAvatarDomainErrorUsesServiceError(t *testing.T) {
	mockClient := new(MockSocialOperator)
	mockClient.On("UpdateAvatar", mock.Anything, []byte("avatar-bytes"), "image/png", "tok").Return(nil, &sharederrors.DomainError{Code: "OTHER_ERROR", Message: "other", StatusCode: http.StatusBadGateway})
	h := &SocialHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: map[string]string{"authToken": "tok"}}}},
		Headers:        map[string]string{"Content-Type": "image/png"},
		Body:           "avatar-bytes",
	}

	resp, err := h.HandleUpdateAvatar(context.Background(), req, "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	mockClient.AssertExpectations(t)
}

// ── Follow tests ────────────────────────────────────

func TestSocialHandler_HandleFollow_Success(t *testing.T) {
	mockClient := new(MockSocialOperator)
	mockClient.On("Follow", mock.Anything, "target-1", "tok").Return(nil)
	h := &SocialHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{
				JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{
					Claims: map[string]string{"authToken": "tok"},
				},
			},
		},
		RawPath: "/users/target-1/follow",
	}
	resp, err := h.HandleFollow(context.Background(), req, "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
	assert.Contains(t, resp.Body, "followed")
}

func TestSocialHandler_HandleFollow_NoAuth(t *testing.T) {
	h := &SocialHandler{log: &mockLogger{}}
	resp, _ := h.HandleFollow(context.Background(), events.APIGatewayV2HTTPRequest{}, "pt-BR")
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestSocialHandler_HandleFollow_ClientError(t *testing.T) {
	mockClient := new(MockSocialOperator)
	mockClient.On("Follow", mock.Anything, "target-1", "tok").Return(assert.AnError)
	h := &SocialHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{
				JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{
					Claims: map[string]string{"authToken": "tok"},
				},
			},
		},
		RawPath: "/users/target-1/follow",
	}
	resp, _ := h.HandleFollow(context.Background(), req, "pt-BR")
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}

// ── Unfollow tests ──────────────────────────────────

func TestSocialHandler_HandleUnfollow_Success(t *testing.T) {
	mockClient := new(MockSocialOperator)
	mockClient.On("Unfollow", mock.Anything, "target-1", "tok").Return(nil)
	h := &SocialHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{
				JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{
					Claims: map[string]string{"authToken": "tok"},
				},
			},
		},
		RawPath: "/users/target-1/follow",
	}
	resp, err := h.HandleUnfollow(context.Background(), req, "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, http.StatusNoContent, resp.StatusCode)
}

func TestSocialHandler_HandleUnfollow_NoAuth(t *testing.T) {
	h := &SocialHandler{log: &mockLogger{}}
	resp, _ := h.HandleUnfollow(context.Background(), events.APIGatewayV2HTTPRequest{}, "pt-BR")
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestSocialHandler_HandleUnfollow_ClientError(t *testing.T) {
	mockClient := new(MockSocialOperator)
	mockClient.On("Unfollow", mock.Anything, "target-1", "tok").Return(assert.AnError)
	h := &SocialHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{
				JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{
					Claims: map[string]string{"authToken": "tok"},
				},
			},
		},
		RawPath: "/users/target-1/follow",
	}
	resp, _ := h.HandleUnfollow(context.Background(), req, "pt-BR")
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}

// ── ListFollowing tests ─────────────────────────────

func TestSocialHandler_HandleListFollowing_Success(t *testing.T) {
	mockClient := new(MockSocialOperator)
	mockClient.On("ListFollowing", mock.Anything, "user-1", 10, "", "tok").
		Return(&clients.ListResponse{
			Items:      []clients.FollowItem{{UserId: "u-2", Username: "user2"}},
			NextCursor: "cursor-2", HasMore: true, Limit: 10,
		}, nil)
	h := &SocialHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{
				JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{
					Claims: map[string]string{"authToken": "tok"},
				},
			},
		},
		RawPath: "/users/user-1/following",
	}
	resp, err := h.HandleListFollowing(context.Background(), req, "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	var list clients.ListResponse
	json.Unmarshal([]byte(resp.Body), &list)
	assert.Len(t, list.Items, 1)
	assert.Equal(t, "cursor-2", list.NextCursor)
	assert.True(t, list.HasMore)
}

func TestSocialHandler_HandleListFollowing_MissingID(t *testing.T) {
	h := &SocialHandler{log: &mockLogger{}}
	req := authRequest("/users//following")
	resp, _ := h.HandleListFollowing(context.Background(), req, "pt-BR")
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestSocialHandler_HandleListFollowing_WithPagination(t *testing.T) {
	mockClient := new(MockSocialOperator)
	mockClient.On("ListFollowing", mock.Anything, "user-1", 20, "cursor-1", "tok").
		Return(&clients.ListResponse{Items: []clients.FollowItem{}, NextCursor: "cursor-2", HasMore: true, Limit: 20}, nil)
	h := &SocialHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{
				JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{
					Claims: map[string]string{"authToken": "tok"},
				},
			},
		},
		RawPath:               "/users/user-1/following",
		QueryStringParameters: map[string]string{"cursor": "cursor-1", "limit": "20"},
	}
	resp, _ := h.HandleListFollowing(context.Background(), req, "pt-BR")
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

// ── ListFollowers tests ─────────────────────────────

func TestSocialHandler_HandleListFollowers_Success(t *testing.T) {
	mockClient := new(MockSocialOperator)
	mockClient.On("ListFollowers", mock.Anything, "user-1", 10, "", "tok").
		Return(&clients.ListResponse{
			Items:      []clients.FollowItem{{UserId: "u-3", Username: "user3"}},
			NextCursor: "cursor-2", HasMore: true, Limit: 10,
		}, nil)
	h := &SocialHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{
				JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{
					Claims: map[string]string{"authToken": "tok"},
				},
			},
		},
		RawPath: "/users/user-1/followers",
	}
	resp, err := h.HandleListFollowers(context.Background(), req, "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestSocialHandler_HandleListFollowers_MissingID(t *testing.T) {
	h := &SocialHandler{log: &mockLogger{}}
	req := authRequest("/users//followers")
	resp, _ := h.HandleListFollowers(context.Background(), req, "pt-BR")
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestSocialHandler_HandleListFollowing_MeUsesAuthenticatedUser(t *testing.T) {
	mockClient := new(MockSocialOperator)
	mockClient.On("ListFollowing", mock.Anything, "auth-user", 10, "", "tok").
		Return(&clients.ListResponse{Items: []clients.FollowItem{}, Limit: 10}, nil)
	h := &SocialHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{
				JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{
					Claims: map[string]string{"authToken": "tok", "sub": "auth-user"},
				},
			},
		},
		RawPath: "/users/me/following",
	}
	resp, _ := h.HandleListFollowing(context.Background(), req, "pt-BR")
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockClient.AssertExpectations(t)
}

func TestSocialHandler_HandleListFollowers_MeUsesAuthenticatedUser(t *testing.T) {
	mockClient := new(MockSocialOperator)
	mockClient.On("ListFollowers", mock.Anything, "auth-user", 10, "", "tok").
		Return(&clients.ListResponse{Items: []clients.FollowItem{}, Limit: 10}, nil)
	h := &SocialHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{
				JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{
					Claims: map[string]string{"authToken": "tok", "sub": "auth-user"},
				},
			},
		},
		RawPath: "/users/me/followers",
	}
	resp, _ := h.HandleListFollowers(context.Background(), req, "pt-BR")
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockClient.AssertExpectations(t)
}

// ── GetFeed tests ───────────────────────────────────

func TestSocialHandler_HandleGetFeed_Success(t *testing.T) {
	mockClient := new(MockSocialOperator)
	mockClient.On("GetFeed", mock.Anything, 20, "", "tok").
		Return(&clients.FeedResponse{
			Items: []clients.FeedItem{
				{ID: "f-1", User: clients.FeedUser{UserId: "u-1"}, Action: "WATCHED"},
			},
			TotalCount: 1, Page: 1, Limit: 10,
		}, nil)
	h := &SocialHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{
				JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{
					Claims: map[string]string{"authToken": "tok"},
				},
			},
		},
	}
	resp, err := h.HandleGetFeed(context.Background(), req, "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	var feed clients.FeedResponse
	json.Unmarshal([]byte(resp.Body), &feed)
	assert.Len(t, feed.Items, 1)
	assert.Equal(t, "f-1", feed.Items[0].ID)
}

func TestSocialHandler_HandleGetFeed_NoAuth(t *testing.T) {
	h := &SocialHandler{log: &mockLogger{}}
	resp, _ := h.HandleGetFeed(context.Background(), events.APIGatewayV2HTTPRequest{}, "pt-BR")
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestSocialHandler_HandleGetFeed_ClientError(t *testing.T) {
	mockClient := new(MockSocialOperator)
	mockClient.On("GetFeed", mock.Anything, 20, "", "tok").Return(nil, assert.AnError)
	h := &SocialHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{
				JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{
					Claims: map[string]string{"authToken": "tok"},
				},
			},
		},
	}
	resp, _ := h.HandleGetFeed(context.Background(), req, "pt-BR")
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}

// ── Discover tests ──────────────────────────────────

func TestSocialHandler_HandleDiscover_Success(t *testing.T) {
	mockClient := new(MockSocialOperator)
	mockClient.On("Discover", mock.Anything, 10, "", "tok").
		Return(&clients.DiscoveryResponse{
			Items: []clients.DiscoveryItem{
				{UserId: "u-new", Username: "newuser", Bio: "Hello!"},
			},
			Total: 1,
		}, nil)
	h := &SocialHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{
				JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{
					Claims: map[string]string{"authToken": "tok"},
				},
			},
		},
	}
	resp, err := h.HandleDiscover(context.Background(), req, "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	var disco clients.DiscoveryResponse
	json.Unmarshal([]byte(resp.Body), &disco)
	assert.Len(t, disco.Items, 1)
	assert.Equal(t, "newuser", disco.Items[0].Username)
}

func TestSocialHandler_HandleDiscover_NoAuth(t *testing.T) {
	h := &SocialHandler{log: &mockLogger{}}
	resp, _ := h.HandleDiscover(context.Background(), events.APIGatewayV2HTTPRequest{}, "pt-BR")
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestSocialHandler_HandleDiscover_ClientError(t *testing.T) {
	mockClient := new(MockSocialOperator)
	mockClient.On("Discover", mock.Anything, 10, "", "tok").Return(nil, assert.AnError)
	h := &SocialHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{
				JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{
					Claims: map[string]string{"authToken": "tok"},
				},
			},
		},
	}
	resp, _ := h.HandleDiscover(context.Background(), req, "pt-BR")
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}

func TestSocialHandler_HandleDiscover_CustomLimit(t *testing.T) {
	mockClient := new(MockSocialOperator)
	mockClient.On("Discover", mock.Anything, 5, "", "tok").
		Return(&clients.DiscoveryResponse{Items: []clients.DiscoveryItem{}, Total: 0}, nil)
	h := &SocialHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{
				JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{
					Claims: map[string]string{"authToken": "tok"},
				},
			},
		},
		QueryStringParameters: map[string]string{"limit": "5"},
	}
	resp, _ := h.HandleDiscover(context.Background(), req, "pt-BR")
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

// ── HandleGetProfile: Authorizer present but JWT is nil ──

func TestSocialHandler_HandleGetProfile_AuthorizerNoJWT(t *testing.T) {
	mockClient := new(MockSocialOperator)
	h := &SocialHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{
				JWT: nil, // Authorizer exists but JWT is nil
			},
		},
		RawPath: "/users/target-1",
	}
	resp, _ := h.HandleGetProfile(context.Background(), req, "pt-BR")
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	mockClient.AssertExpectations(t)
}

func TestSocialHandler_HandleGetProfile_WithTrailingPath(t *testing.T) {
	mockClient := new(MockSocialOperator)
	mockClient.On("GetProfile", mock.Anything, "target-1", "tok").
		Return(&clients.ProfileResponse{UserId: "target-1", Username: "test"}, nil)
	h := &SocialHandler{client: mockClient, log: &mockLogger{}}
	req := authRequest("/users/target-1/extra-path")
	resp, err := h.HandleGetProfile(context.Background(), req, "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

// ── HandleFollow missing targetUserId ─────────────────

func TestSocialHandler_HandleFollow_MissingTargetUserID(t *testing.T) {
	h := &SocialHandler{log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{
				JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{
					Claims: map[string]string{"authToken": "tok"},
				},
			},
		},
		RawPath: "/users/", // No user ID before /follow
	}
	resp, _ := h.HandleFollow(context.Background(), req, "pt-BR")
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

// ── HandleUnfollow missing targetUserId ───────────────

func TestSocialHandler_HandleUnfollow_MissingTargetUserID(t *testing.T) {
	h := &SocialHandler{log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{
				JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{
					Claims: map[string]string{"authToken": "tok"},
				},
			},
		},
		RawPath: "/users/",
	}
	resp, _ := h.HandleUnfollow(context.Background(), req, "pt-BR")
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

// ── HandleListFollowing client error ──────────────────

func TestSocialHandler_HandleListFollowing_ClientError(t *testing.T) {
	mockClient := new(MockSocialOperator)
	mockClient.On("ListFollowing", mock.Anything, "user-1", 10, "", "tok").
		Return(nil, assert.AnError)
	h := &SocialHandler{client: mockClient, log: &mockLogger{}}
	req := authRequest("/users/user-1/following")
	resp, _ := h.HandleListFollowing(context.Background(), req, "pt-BR")
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}

// ── HandleListFollowers client error ──────────────────

func TestSocialHandler_HandleListFollowers_ClientError(t *testing.T) {
	mockClient := new(MockSocialOperator)
	mockClient.On("ListFollowers", mock.Anything, "user-1", 10, "", "tok").
		Return(nil, assert.AnError)
	h := &SocialHandler{client: mockClient, log: &mockLogger{}}
	req := authRequest("/users/user-1/followers")
	resp, _ := h.HandleListFollowers(context.Background(), req, "pt-BR")
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}

// ── extractUserIDFromPath fallthrough ─────────────────

func TestExtractUserIDFromPath_Fallthrough(t *testing.T) {
	// Path without the suffix: trimmed doesn't contain "/follow" and doesn't start with it
	result := extractUserIDFromPath("/users/someUser", "/users/", "/follow")
	assert.Equal(t, "someUser", result)
}

// ── internalError ─────────────────────────────────────

func TestSocialHandler_InternalError(t *testing.T) {
	h := &SocialHandler{log: &mockLogger{}}
	resp := h.internalError("test error", assert.AnError)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}

// ── Constructor test ────────────────────────────────

func TestNewSocialHandler(t *testing.T) {
	h := NewSocialHandler(nil, &mockLogger{})
	assert.NotNil(t, h)
}

func TestSocialHandler_HandleGetProfileActivity_Success(t *testing.T) {
	mockClient := new(MockSocialOperator)
	mockClient.On("GetProfileActivity", mock.Anything, "user-1", 15, "cur", "tok").Return(&clients.ProfileActivityResponse{Items: []clients.ProfileActivityItem{{EventId: "e1"}}}, nil)
	h := &SocialHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{RawPath: "/profiles/user-1/activity", QueryStringParameters: map[string]string{"limit": "15", "cursor": "cur"}, RequestContext: events.APIGatewayV2HTTPRequestContext{Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: map[string]string{"authToken": "tok"}}}}}
	resp, err := h.HandleGetProfileActivity(context.Background(), req, "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestSocialHandler_HandleGetProfileAffinity_Success(t *testing.T) {
	mockClient := new(MockSocialOperator)
	mockClient.On("GetProfileAffinity", mock.Anything, "user-1", "tok").Return(&clients.ProfileAffinityResponse{CommonMediaIds: []string{"m1"}}, nil)
	h := &SocialHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{RawPath: "/profiles/user-1/affinity", RequestContext: events.APIGatewayV2HTTPRequestContext{Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: map[string]string{"authToken": "tok"}}}}}
	resp, err := h.HandleGetProfileAffinity(context.Background(), req, "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestSocialHandler_HandleGetProfileLists_Success(t *testing.T) {
	mockClient := new(MockSocialOperator)
	mockClient.On("GetProfileLists", mock.Anything, "user-1", "COMPLETED", "MOVIE", 20, "cur", "tok").Return(&clients.ProfileListsResponse{Items: []clients.ProfileListItem{{MediaId: "m1"}}}, nil)
	h := &SocialHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{RawPath: "/profiles/user-1/lists", QueryStringParameters: map[string]string{"status": "COMPLETED", "mediaType": "MOVIE", "cursor": "cur"}, RequestContext: events.APIGatewayV2HTTPRequestContext{Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: map[string]string{"authToken": "tok"}}}}}
	resp, err := h.HandleGetProfileLists(context.Background(), req, "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestSocialHandler_HandleGetProfileActivity_MissingIDAndClientError(t *testing.T) {
	t.Run("missing id", func(t *testing.T) {
		h := &SocialHandler{client: new(MockSocialOperator), log: &mockLogger{}}
		resp, err := h.HandleGetProfileActivity(context.Background(), authRequest("/profiles//activity"), "pt-BR")
		require.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("client error with defaults and no auth", func(t *testing.T) {
		mockClient := new(MockSocialOperator)
		mockClient.On("GetProfileActivity", mock.Anything, "user-1", 20, "", "tok").Return(nil, assert.AnError)
		h := &SocialHandler{client: mockClient, log: &mockLogger{}}
		resp, err := h.HandleGetProfileActivity(context.Background(), authRequest("/profiles/user-1/activity"), "pt-BR")
		require.NoError(t, err)
		assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
		mockClient.AssertExpectations(t)
	})
}

func TestSocialHandler_HandleGetProfileAffinity_NoAuthMissingIDAndClientError(t *testing.T) {
	t.Run("no authorizer", func(t *testing.T) {
		h := &SocialHandler{client: new(MockSocialOperator), log: &mockLogger{}}
		resp, err := h.HandleGetProfileAffinity(context.Background(), events.APIGatewayV2HTTPRequest{RawPath: "/profiles/user-1/affinity"}, "pt-BR")
		require.NoError(t, err)
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})

	t.Run("authorizer without jwt", func(t *testing.T) {
		h := &SocialHandler{client: new(MockSocialOperator), log: &mockLogger{}}
		req := events.APIGatewayV2HTTPRequest{RawPath: "/profiles/user-1/affinity", RequestContext: events.APIGatewayV2HTTPRequestContext{Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{}}}
		resp, err := h.HandleGetProfileAffinity(context.Background(), req, "pt-BR")
		require.NoError(t, err)
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})

	t.Run("missing id", func(t *testing.T) {
		h := &SocialHandler{client: new(MockSocialOperator), log: &mockLogger{}}
		req := events.APIGatewayV2HTTPRequest{RawPath: "/profiles//affinity", RequestContext: events.APIGatewayV2HTTPRequestContext{Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: map[string]string{"authToken": "tok"}}}}}
		resp, err := h.HandleGetProfileAffinity(context.Background(), req, "pt-BR")
		require.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("client error", func(t *testing.T) {
		mockClient := new(MockSocialOperator)
		mockClient.On("GetProfileAffinity", mock.Anything, "user-1", "tok").Return(nil, assert.AnError)
		h := &SocialHandler{client: mockClient, log: &mockLogger{}}
		req := events.APIGatewayV2HTTPRequest{RawPath: "/users/user-1/affinity", RequestContext: events.APIGatewayV2HTTPRequestContext{Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: map[string]string{"authToken": "tok"}}}}}
		resp, err := h.HandleGetProfileAffinity(context.Background(), req, "pt-BR")
		require.NoError(t, err)
		assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
		mockClient.AssertExpectations(t)
	})
}

func TestSocialHandler_HandleGetProfileLists_MissingIDInvalidLimitAndClientError(t *testing.T) {
	t.Run("missing id", func(t *testing.T) {
		h := &SocialHandler{client: new(MockSocialOperator), log: &mockLogger{}}
		resp, err := h.HandleGetProfileLists(context.Background(), authRequest("/profiles//lists"), "pt-BR")
		require.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("invalid limit defaults and no auth", func(t *testing.T) {
		mockClient := new(MockSocialOperator)
		mockClient.On("GetProfileLists", mock.Anything, "user-1", "", "", 20, "", "tok").Return(&clients.ProfileListsResponse{}, nil)
		h := &SocialHandler{client: mockClient, log: &mockLogger{}}
		req := authRequest("/users/user-1/lists")
		req.QueryStringParameters = map[string]string{"limit": "not-a-number"}
		resp, err := h.HandleGetProfileLists(context.Background(), req, "pt-BR")
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		mockClient.AssertExpectations(t)
	})

	t.Run("client error", func(t *testing.T) {
		mockClient := new(MockSocialOperator)
		mockClient.On("GetProfileLists", mock.Anything, "user-1", "", "", 20, "", "tok").Return(nil, assert.AnError)
		h := &SocialHandler{client: mockClient, log: &mockLogger{}}
		resp, err := h.HandleGetProfileLists(context.Background(), authRequest("/profiles/user-1/lists"), "pt-BR")
		require.NoError(t, err)
		assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
		mockClient.AssertExpectations(t)
	})
}

func TestExtractProfileUserIDFromPathFallbacks(t *testing.T) {
	assert.Equal(t, "user-1", extractProfileUserIDFromPath("/users/user-1/activity", "/activity"))
	assert.Equal(t, "", extractProfileUserIDFromPath("/users//lists", "/lists"))
}
