package clients

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	sharedaws "github.com/lorebase/lorebase-backend/shared/pkg/aws"
	sharederrors "github.com/lorebase/lorebase-backend/shared/pkg/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSocialClient_GetProfile(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/profiles/user-1", r.URL.Path)

		resp := ProfileResponse{
			UserId:         "user-1",
			Username:       "johndoe",
			DisplayName:    "John Doe",
			AvatarURL:      "https://example.com/avatar.jpg",
			Bio:            "Bio text",
			FollowingCount: 10,
			FollowerCount:  20,
			IsFollowedByMe: true,
			FollowsMe:      true,
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewSocialClient(lambdaClient, ts.URL)

	result, err := client.GetProfile(context.Background(), "user-1", "token")
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "user-1", result.UserId)
	assert.Equal(t, "johndoe", result.Username)
	assert.Equal(t, "John Doe", result.DisplayName)
	assert.Equal(t, "https://example.com/avatar.jpg", result.AvatarURL)
	assert.Equal(t, "Bio text", result.Bio)
	assert.Equal(t, 10, result.FollowingCount)
	assert.Equal(t, 20, result.FollowerCount)
	assert.True(t, result.IsFollowedByMe)
	assert.True(t, result.FollowsMe)
}

func TestSocialClient_GetProfile_WithAuthHeader(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "Bearer my-token", r.Header.Get("Authorization"))
		resp := ProfileResponse{UserId: "user-1", Username: "test"}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewSocialClient(lambdaClient, ts.URL)

	result, err := client.GetProfile(context.Background(), "user-1", "my-token")
	require.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "user-1", result.UserId)
}

func TestSocialClient_GetProfile_Error(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":{"code":"NOT_FOUND","message":"user not found"}}`))
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewSocialClient(lambdaClient, ts.URL)

	_, err := client.GetProfile(context.Background(), "nonexistent", "token")
	assert.Error(t, err)
}

func TestSocialClient_UpdateProfile(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPut, r.Method)
		assert.Equal(t, "/profiles/me", r.URL.Path)

		var body UpdateProfileBody
		json.NewDecoder(r.Body).Decode(&body)
		assert.Equal(t, "New Name", body.DisplayName)
		assert.Equal(t, "New bio", body.Bio)

		resp := ProfileResponse{
			UserId:      "user-1",
			Username:    "johndoe",
			DisplayName: "New Name",
			Bio:         "New bio",
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewSocialClient(lambdaClient, ts.URL)

	result, err := client.UpdateProfile(context.Background(), UpdateProfileBody{
		DisplayName: "New Name",
		Bio:         "New bio",
	}, "token")
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "New Name", result.DisplayName)
	assert.Equal(t, "New bio", result.Bio)
}

func TestSocialClient_UpdateProfile_Error(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewSocialClient(lambdaClient, ts.URL)

	_, err := client.UpdateProfile(context.Background(), UpdateProfileBody{}, "token")
	assert.Error(t, err)
}

func TestSocialClient_UpdateAvatar(t *testing.T) {
	body := []byte("avatar-bytes")
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPut, r.Method)
		assert.Equal(t, "/profiles/me/avatar", r.URL.Path)
		assert.Equal(t, "image/png", r.Header.Get("Content-Type"))
		assert.Equal(t, "Bearer my-token", r.Header.Get("Authorization"))
		received, err := io.ReadAll(r.Body)
		require.NoError(t, err)
		assert.Equal(t, body, received)

		resp := ProfileResponse{UserId: "user-1", AvatarURL: "https://example.com/avatar.png"}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewSocialClient(lambdaClient, ts.URL)

	result, err := client.UpdateAvatar(context.Background(), body, "image/png", "my-token")
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "user-1", result.UserId)
	assert.Equal(t, "https://example.com/avatar.png", result.AvatarURL)
}

func TestSocialClient_UpdateAvatar_PreservesAvatarError(t *testing.T) {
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
			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "/profiles/me/avatar", r.URL.Path)
				w.WriteHeader(tt.statusCode)
				w.Write([]byte(`{"error":{"code":"` + tt.code + `","message":"` + tt.message + `"}}`))
			}))
			defer ts.Close()

			lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
			client := NewSocialClient(lambdaClient, ts.URL)

			_, err := client.UpdateAvatar(context.Background(), []byte("bad"), "image/png", "token")
			require.Error(t, err)
			var de *sharederrors.DomainError
			require.True(t, errors.As(err, &de), "expected DomainError, got %T", err)
			assert.Equal(t, tt.statusCode, de.StatusCode)
			assert.Equal(t, tt.code, de.Code)
			assert.Equal(t, tt.message, de.Message)
		})
	}
}

func TestSocialClient_UpdateAvatar_MalformedErrorFallsBackToLambdaError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`not-json`))
	}))
	defer ts.Close()

	client := NewSocialClient(sharedaws.NewLambdaClientWithHTTP(ts.Client(), false), ts.URL)

	_, err := client.UpdateAvatar(context.Background(), []byte("bad"), "image/png", "token")
	require.Error(t, err)
	var de *sharederrors.DomainError
	require.True(t, errors.As(err, &de))
	assert.Equal(t, "LAMBDA_ERROR", de.Code)
	assert.Equal(t, "not-json", de.Message)
}

func TestSocialClient_UpdateAvatar_EmptyParsedErrorFallsBackToLambdaError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error":{"code":"VALIDATION_ERROR"}}`))
	}))
	defer ts.Close()

	client := NewSocialClient(sharedaws.NewLambdaClientWithHTTP(ts.Client(), false), ts.URL)

	_, err := client.UpdateAvatar(context.Background(), []byte("bad"), "image/png", "token")
	require.Error(t, err)
	var de *sharederrors.DomainError
	require.True(t, errors.As(err, &de))
	assert.Equal(t, "LAMBDA_ERROR", de.Code)
}

func TestPreserveAvatarError_NonDomainErrorReturnsOriginal(t *testing.T) {
	err := assert.AnError
	assert.Same(t, err, preserveAvatarError(err))
}

func TestSocialClient_UpdateAvatar_ParseError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`not-json`))
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewSocialClient(lambdaClient, ts.URL)

	_, err := client.UpdateAvatar(context.Background(), []byte("avatar"), "image/png", "token")
	assert.Error(t, err)
}

func TestSocialClient_Follow(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/follows/target-1", r.URL.Path)
		assert.Equal(t, "Bearer my-token", r.Header.Get("Authorization"))
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{}`))
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewSocialClient(lambdaClient, ts.URL)

	err := client.Follow(context.Background(), "target-1", "my-token")
	assert.NoError(t, err)
}

func TestSocialClient_Follow_Error(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusConflict)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewSocialClient(lambdaClient, ts.URL)

	err := client.Follow(context.Background(), "target-1", "token")
	assert.Error(t, err)
}

func TestSocialClient_Unfollow(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodDelete, r.Method)
		assert.Equal(t, "/follows/target-1", r.URL.Path)
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{}`))
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewSocialClient(lambdaClient, ts.URL)

	err := client.Unfollow(context.Background(), "target-1", "token")
	assert.NoError(t, err)
}

func TestSocialClient_Unfollow_Error(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewSocialClient(lambdaClient, ts.URL)

	err := client.Unfollow(context.Background(), "target-1", "token")
	assert.Error(t, err)
}

func TestSocialClient_ListFollowing(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/follows/user-1/following", r.URL.Path)
		assert.Equal(t, "", r.URL.Query().Get("page"))
		assert.Equal(t, "10", r.URL.Query().Get("limit"))
		assert.Equal(t, "cursor-1", r.URL.Query().Get("cursor"))

		resp := ListResponse{
			Items: []FollowItem{
				{UserId: "u-2", Username: "user2", IsFollowing: true},
			},
			NextCursor: "cursor-2",
			HasMore:    true,
			Limit:      10,
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewSocialClient(lambdaClient, ts.URL)

	result, err := client.ListFollowing(context.Background(), "user-1", 10, "cursor-1", "token")
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Len(t, result.Items, 1)
	assert.Equal(t, "u-2", result.Items[0].UserId)
	assert.Equal(t, "cursor-2", result.NextCursor)
	assert.True(t, result.HasMore)
}

func TestSocialClient_ListFollowing_DefaultPagination(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/follows/user-1/following", r.URL.Path)
		// When limit/cursor are empty, no query params should be set
		assert.Equal(t, "", r.URL.Query().Get("page"))
		assert.Equal(t, "", r.URL.Query().Get("limit"))
		assert.Equal(t, "", r.URL.Query().Get("cursor"))
		resp := ListResponse{Items: []FollowItem{}, Limit: 10}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewSocialClient(lambdaClient, ts.URL)

	result, err := client.ListFollowing(context.Background(), "user-1", 0, "", "token")
	require.NoError(t, err)
	assert.NotNil(t, result)
}

func TestSocialClient_ListFollowers(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/follows/user-1/followers", r.URL.Path)
		assert.Equal(t, "", r.URL.Query().Get("page"))
		assert.Equal(t, "20", r.URL.Query().Get("limit"))
		assert.Equal(t, "cursor-1", r.URL.Query().Get("cursor"))

		resp := ListResponse{
			Items: []FollowItem{
				{UserId: "u-3", Username: "user3", IsFollowing: false},
			},
			NextCursor: "cursor-2",
			HasMore:    true,
			Limit:      20,
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewSocialClient(lambdaClient, ts.URL)

	result, err := client.ListFollowers(context.Background(), "user-1", 20, "cursor-1", "token")
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Len(t, result.Items, 1)
	assert.Equal(t, "u-3", result.Items[0].UserId)
}

func TestSocialClient_ListFollowers_DefaultPagination(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/follows/user-1/followers", r.URL.Path)
		assert.Equal(t, "", r.URL.Query().Get("page"))
		assert.Equal(t, "", r.URL.Query().Get("limit"))
		resp := ListResponse{Items: []FollowItem{}, Limit: 10}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewSocialClient(lambdaClient, ts.URL)

	result, err := client.ListFollowers(context.Background(), "user-1", 0, "", "token")
	require.NoError(t, err)
	assert.NotNil(t, result)
}

func TestSocialClient_ListFollowing_Error(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewSocialClient(lambdaClient, ts.URL)

	_, err := client.ListFollowing(context.Background(), "user-1", 10, "", "token")
	assert.Error(t, err)
}

func TestSocialClient_ListFollowers_Error(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewSocialClient(lambdaClient, ts.URL)

	_, err := client.ListFollowers(context.Background(), "user-1", 10, "", "token")
	assert.Error(t, err)
}

func TestSocialClient_GetFeed(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/feed", r.URL.Path)
		assert.Equal(t, "10", r.URL.Query().Get("limit"))
		assert.Equal(t, "cursor-1", r.URL.Query().Get("cursor"))

		resp := FeedResponse{
			Items: []FeedItem{
				{
					ID:        "feed-1",
					User:      FeedUser{UserId: "u-1", Username: "alice"},
					Action:    "WATCHED",
					CreatedAt: "2026-05-16T00:00:00Z",
				},
			},
			TotalCount: 1,
			Page:       1,
			Limit:      10,
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewSocialClient(lambdaClient, ts.URL)

	result, err := client.GetFeed(context.Background(), 10, "cursor-1", "token")
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Len(t, result.Items, 1)
	assert.Equal(t, "feed-1", result.Items[0].ID)
	assert.Equal(t, "alice", result.Items[0].User.Username)
	assert.Equal(t, "WATCHED", result.Items[0].Action)
}

func TestSocialClient_GetFeed_Error(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewSocialClient(lambdaClient, ts.URL)

	_, err := client.GetFeed(context.Background(), 10, "cursor-1", "token")
	assert.Error(t, err)
}

func TestSocialClient_GetFeed_WithAuthHeader(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "Bearer auth-token", r.Header.Get("Authorization"))
		resp := FeedResponse{Items: []FeedItem{}, TotalCount: 0}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewSocialClient(lambdaClient, ts.URL)

	result, err := client.GetFeed(context.Background(), 0, "", "auth-token")
	require.NoError(t, err)
	assert.NotNil(t, result)
}

func TestSocialClient_Discover(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/discover", r.URL.Path)
		assert.Equal(t, "5", r.URL.Query().Get("limit"))
		assert.Equal(t, "next", r.URL.Query().Get("cursor"))

		resp := DiscoveryResponse{
			Items: []DiscoveryItem{
				{
					UserId:      "u-new",
					Username:    "newuser",
					DisplayName: "New User",
					Bio:         "Hello!",
					IsFollowing: false,
				},
			},
			Total: 1,
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewSocialClient(lambdaClient, ts.URL)

	result, err := client.Discover(context.Background(), 5, "next", "token")
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Len(t, result.Items, 1)
	assert.Equal(t, "newuser", result.Items[0].Username)
	assert.Equal(t, "Hello!", result.Items[0].Bio)
	assert.Equal(t, 1, result.Total)
}

func TestSocialClient_Discover_Error(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewSocialClient(lambdaClient, ts.URL)

	_, err := client.Discover(context.Background(), 5, "", "token")
	assert.Error(t, err)
}

func TestSocialClient_GetProfile_UnmarshalError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`invalid json`))
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewSocialClient(lambdaClient, ts.URL)

	_, err := client.GetProfile(context.Background(), "user-1", "token")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to parse profile response")
}

func TestSocialClient_UpdateProfile_UnmarshalError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`not json`))
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewSocialClient(lambdaClient, ts.URL)

	_, err := client.UpdateProfile(context.Background(), UpdateProfileBody{}, "token")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to parse profile response")
}

func TestSocialClient_ListFollowing_UnmarshalError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{invalid`))
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewSocialClient(lambdaClient, ts.URL)

	_, err := client.ListFollowing(context.Background(), "user-1", 10, "", "token")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to parse following list response")
}

func TestSocialClient_ListFollowers_UnmarshalError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{invalid`))
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewSocialClient(lambdaClient, ts.URL)

	_, err := client.ListFollowers(context.Background(), "user-1", 10, "", "token")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to parse followers list response")
}

func TestSocialClient_GetFeed_UnmarshalError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`not json`))
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewSocialClient(lambdaClient, ts.URL)

	_, err := client.GetFeed(context.Background(), 10, "cursor-1", "token")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to parse feed response")
}

func TestSocialClient_Discover_UnmarshalError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`not json`))
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewSocialClient(lambdaClient, ts.URL)

	_, err := client.Discover(context.Background(), 10, "", "token")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to parse discover response")
}

func TestSocialClient_GetProfileActivity_ForwardsPathAndQuery(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/profiles/user-1/activity", r.URL.Path)
		assert.Equal(t, "15", r.URL.Query().Get("limit"))
		assert.Equal(t, "next", r.URL.Query().Get("cursor"))
		json.NewEncoder(w).Encode(ProfileActivityResponse{Items: []ProfileActivityItem{{EventId: "e1", MediaTitle: "Title"}}, NextCursor: "next2", HasMore: true})
	}))
	defer ts.Close()
	client := NewSocialClient(sharedaws.NewLambdaClientWithHTTP(ts.Client(), false), ts.URL)
	result, err := client.GetProfileActivity(context.Background(), "user-1", 15, "next", "token")
	require.NoError(t, err)
	assert.Equal(t, "e1", result.Items[0].EventId)
	assert.True(t, result.HasMore)
}

func TestSocialClient_GetProfileAffinity_ForwardsPath(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/profiles/user-1/affinity", r.URL.Path)
		json.NewEncoder(w).Encode(ProfileAffinityResponse{AffinityScore: 0.75, CommonMediaIds: []string{"m1"}, CommonMedia: []DiscoverMedia{{MediaId: "m1", Title: "Movie"}}})
	}))
	defer ts.Close()
	client := NewSocialClient(sharedaws.NewLambdaClientWithHTTP(ts.Client(), false), ts.URL)
	result, err := client.GetProfileAffinity(context.Background(), "user-1", "token")
	require.NoError(t, err)
	assert.Equal(t, []string{"m1"}, result.CommonMediaIds)
	assert.Equal(t, "Movie", result.CommonMedia[0].Title)
}

func TestSocialClient_GetProfileLists_ForwardsPathAndQuery(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/profiles/user-1/lists", r.URL.Path)
		assert.Equal(t, "COMPLETED", r.URL.Query().Get("status"))
		assert.Equal(t, "MOVIE", r.URL.Query().Get("mediaType"))
		assert.Equal(t, "25", r.URL.Query().Get("limit"))
		assert.Equal(t, "cur", r.URL.Query().Get("cursor"))
		json.NewEncoder(w).Encode(ProfileListsResponse{Items: []ProfileListItem{{MediaId: "m1", Title: "Movie"}}})
	}))
	defer ts.Close()
	client := NewSocialClient(sharedaws.NewLambdaClientWithHTTP(ts.Client(), false), ts.URL)
	result, err := client.GetProfileLists(context.Background(), "user-1", "COMPLETED", "MOVIE", 25, "cur", "token")
	require.NoError(t, err)
	assert.Equal(t, "m1", result.Items[0].MediaId)
}

func TestSocialClient_GetFeed_ParsesNestedUserAndMedia(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/feed", r.URL.Path)
		w.Write([]byte(`{"items":[{"eventId":"e1","user":{"userId":"u1","displayName":"Alice"},"media":{"mediaId":"m1","mediaType":"MOVIE","title":"Movie","posterUrl":"poster"},"createdAt":"now"}],"nextCursor":"next","hasMore":true}`))
	}))
	defer ts.Close()
	client := NewSocialClient(sharedaws.NewLambdaClientWithHTTP(ts.Client(), false), ts.URL)
	result, err := client.GetFeed(context.Background(), 0, "", "token")
	require.NoError(t, err)
	assert.Equal(t, "Alice", result.Items[0].User.DisplayName)
	require.NotNil(t, result.Items[0].Media)
	assert.Equal(t, "Movie", result.Items[0].Media.Title)
	assert.Equal(t, "next", result.NextCursor)
	assert.True(t, result.HasMore)
}

func TestSocialClient_Discover_ParsesCommonMedia(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/discover", r.URL.Path)
		w.Write([]byte(`{"items":[{"userId":"u1","displayName":"Alice","commonMediaIds":["m1"],"commonMedia":[{"mediaId":"m1","mediaType":"MOVIE","title":"Movie"}]}],"nextCursor":"next","hasMore":true}`))
	}))
	defer ts.Close()
	client := NewSocialClient(sharedaws.NewLambdaClientWithHTTP(ts.Client(), false), ts.URL)
	result, err := client.Discover(context.Background(), 0, "", "token")
	require.NoError(t, err)
	assert.Equal(t, []string{"m1"}, result.Items[0].CommonMediaIds)
	assert.Equal(t, "Movie", result.Items[0].CommonMedia[0].Title)
	assert.Equal(t, "next", result.NextCursor)
	assert.True(t, result.HasMore)
}

func TestSocialClient_GetProfileActivity_DefaultQueryNoAuth(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/profiles/user-1/activity", r.URL.Path)
		assert.Empty(t, r.URL.Query().Get("limit"))
		assert.Empty(t, r.URL.Query().Get("cursor"))
		assert.Empty(t, r.Header.Get("Authorization"))
		json.NewEncoder(w).Encode(ProfileActivityResponse{})
	}))
	defer ts.Close()
	client := NewSocialClient(sharedaws.NewLambdaClientWithHTTP(ts.Client(), false), ts.URL)
	_, err := client.GetProfileActivity(context.Background(), "user-1", 0, "", "")
	require.NoError(t, err)
}

func TestSocialClient_GetProfileActivity_ErrorAndUnmarshal(t *testing.T) {
	t.Run("invoke error", func(t *testing.T) {
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "boom", http.StatusInternalServerError)
		}))
		defer ts.Close()
		client := NewSocialClient(sharedaws.NewLambdaClientWithHTTP(ts.Client(), false), ts.URL)
		_, err := client.GetProfileActivity(context.Background(), "user-1", 0, "", "")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "failed to get profile activity")
	})

	t.Run("bad json", func(t *testing.T) {
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte(`{`))
		}))
		defer ts.Close()
		client := NewSocialClient(sharedaws.NewLambdaClientWithHTTP(ts.Client(), false), ts.URL)
		_, err := client.GetProfileActivity(context.Background(), "user-1", 0, "", "")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "failed to parse profile activity response")
	})
}

func TestSocialClient_GetProfileAffinity_NoAuthErrorAndUnmarshal(t *testing.T) {
	t.Run("no auth header", func(t *testing.T) {
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			assert.Empty(t, r.Header.Get("Authorization"))
			json.NewEncoder(w).Encode(ProfileAffinityResponse{})
		}))
		defer ts.Close()
		client := NewSocialClient(sharedaws.NewLambdaClientWithHTTP(ts.Client(), false), ts.URL)
		_, err := client.GetProfileAffinity(context.Background(), "user-1", "")
		require.NoError(t, err)
	})

	t.Run("invoke error", func(t *testing.T) {
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "boom", http.StatusInternalServerError)
		}))
		defer ts.Close()
		client := NewSocialClient(sharedaws.NewLambdaClientWithHTTP(ts.Client(), false), ts.URL)
		_, err := client.GetProfileAffinity(context.Background(), "user-1", "")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "failed to get profile affinity")
	})

	t.Run("bad json", func(t *testing.T) {
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte(`{`))
		}))
		defer ts.Close()
		client := NewSocialClient(sharedaws.NewLambdaClientWithHTTP(ts.Client(), false), ts.URL)
		_, err := client.GetProfileAffinity(context.Background(), "user-1", "")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "failed to parse profile affinity response")
	})
}

func TestSocialClient_GetProfileLists_DefaultQueryNoAuthErrorAndUnmarshal(t *testing.T) {
	t.Run("default query and no auth", func(t *testing.T) {
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, "/profiles/user-1/lists", r.URL.Path)
			assert.Empty(t, r.URL.RawQuery)
			assert.Empty(t, r.Header.Get("Authorization"))
			json.NewEncoder(w).Encode(ProfileListsResponse{})
		}))
		defer ts.Close()
		client := NewSocialClient(sharedaws.NewLambdaClientWithHTTP(ts.Client(), false), ts.URL)
		_, err := client.GetProfileLists(context.Background(), "user-1", "", "", 0, "", "")
		require.NoError(t, err)
	})

	t.Run("invoke error", func(t *testing.T) {
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "boom", http.StatusInternalServerError)
		}))
		defer ts.Close()
		client := NewSocialClient(sharedaws.NewLambdaClientWithHTTP(ts.Client(), false), ts.URL)
		_, err := client.GetProfileLists(context.Background(), "user-1", "", "", 0, "", "")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "failed to get profile lists")
	})

	t.Run("bad json", func(t *testing.T) {
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte(`{`))
		}))
		defer ts.Close()
		client := NewSocialClient(sharedaws.NewLambdaClientWithHTTP(ts.Client(), false), ts.URL)
		_, err := client.GetProfileLists(context.Background(), "user-1", "", "", 0, "", "")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "failed to parse profile lists response")
	})
}
