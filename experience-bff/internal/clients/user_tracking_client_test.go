package clients

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	sharedaws "github.com/lorebase/lorebase-backend/shared/pkg/aws"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUserTrackingClient_ListTracking(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/tracking", r.URL.Path)
		assert.Equal(t, "WATCHING", r.URL.Query().Get("status"))
		assert.Equal(t, "1", r.URL.Query().Get("page"))
		assert.Equal(t, "10", r.URL.Query().Get("pageSize"))

		resp := ListTrackingResponse{
			Items: []TrackedSeries{
				{TrackingID: "t-1", SeriesID: "s-1", Status: "WATCHING"},
			},
			TotalCount: 1,
			Page:       1,
			PageSize:   10,
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewUserTrackingClient(lambdaClient, ts.URL)

	result, err := client.ListTracking(context.Background(), "user-1", "WATCHING", 1, 10, "token")
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Len(t, result.Items, 1)
	assert.Equal(t, 1, result.TotalCount)
}

func TestUserTrackingClient_ListTracking_WithAuthHeader(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "Bearer my-token", r.Header.Get("Authorization"))
		resp := ListTrackingResponse{Items: []TrackedSeries{}, TotalCount: 0, Page: 1, PageSize: 10}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewUserTrackingClient(lambdaClient, ts.URL)

	result, err := client.ListTracking(context.Background(), "user-1", "", 1, 10, "my-token")
	require.NoError(t, err)
	assert.NotNil(t, result)
}

func TestUserTrackingClient_StartTracking(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/tracking", r.URL.Path)

		var req StartTrackingRequest
		json.NewDecoder(r.Body).Decode(&req)
		assert.Equal(t, "s-1", req.SeriesID)
		assert.Equal(t, "WATCHING", req.Status)

		resp := TrackedSeries{
			TrackingID: "t-new",
			SeriesID:   "s-1",
			Status:     "WATCHING",
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewUserTrackingClient(lambdaClient, ts.URL)

	result, err := client.StartTracking(context.Background(), "user-1", "s-1", "WATCHING", "token")
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "s-1", result.SeriesID)
	assert.Equal(t, "WATCHING", result.Status)
}

func TestUserTrackingClient_StartTracking_Error(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"message":"invalid request"}`))
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewUserTrackingClient(lambdaClient, ts.URL)

	_, err := client.StartTracking(context.Background(), "user-1", "s-1", "INVALID", "token")
	assert.Error(t, err)
}
