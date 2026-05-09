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

	result, err := client.ListTracking(context.Background(), "user-1", "WATCHING", 1, 10, "token", "")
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

	result, err := client.ListTracking(context.Background(), "user-1", "", 1, 10, "my-token", "")
	require.NoError(t, err)
	assert.NotNil(t, result)
}

func TestUserTrackingClient_ListTracking_WithIncludeSeries(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "true", r.URL.Query().Get("includeSeries"))
		resp := ListTrackingResponse{Items: []TrackedSeries{}, TotalCount: 0, Page: 1, PageSize: 10}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewUserTrackingClient(lambdaClient, ts.URL)

	result, err := client.ListTracking(context.Background(), "user-1", "WATCHING", 1, 10, "token", "", true)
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

	result, err := client.StartTracking(context.Background(), "user-1", "s-1", "WATCHING", "token", "")
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "s-1", result.SeriesID)
	assert.Equal(t, "WATCHING", result.Status)
}

func TestUserTrackingClient_GetTracking(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/tracking/s-1", r.URL.Path)

		resp := TrackedSeries{
			TrackingID: "t-1",
			SeriesID:   "s-1",
			Status:     "WATCHING",
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewUserTrackingClient(lambdaClient, ts.URL)

	result, err := client.GetTracking(context.Background(), "user-1", "s-1", "token", "")
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "s-1", result.SeriesID)
	assert.Equal(t, "WATCHING", result.Status)
}

func TestUserTrackingClient_GetTracking_WithAuthHeader(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "Bearer my-token", r.Header.Get("Authorization"))
		resp := TrackedSeries{TrackingID: "t-1", SeriesID: "s-1", Status: "WATCHING"}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewUserTrackingClient(lambdaClient, ts.URL)

	result, err := client.GetTracking(context.Background(), "user-1", "s-1", "my-token", "")
	require.NoError(t, err)
	assert.NotNil(t, result)
}

func TestUserTrackingClient_GetTracking_Error(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewUserTrackingClient(lambdaClient, ts.URL)

	_, err := client.GetTracking(context.Background(), "user-1", "s-1", "token", "")
	assert.Error(t, err)
}

func TestUserTrackingClient_UpdateProgress(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPut, r.Method)
		assert.Equal(t, "/tracking/s-1", r.URL.Path)

		var req UpdateProgressRequest
		json.NewDecoder(r.Body).Decode(&req)
		require.NotNil(t, req.Status)
		assert.Equal(t, "COMPLETED", *req.Status)

		resp := TrackedSeries{
			TrackingID: "t-1",
			SeriesID:   "s-1",
			Status:     "COMPLETED",
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewUserTrackingClient(lambdaClient, ts.URL)

	status := "COMPLETED"
	req := UpdateProgressRequest{Status: &status}
	result, err := client.UpdateProgress(context.Background(), "user-1", "s-1", req, "token", "")
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "COMPLETED", result.Status)
}

func TestUserTrackingClient_UpdateProgress_Error(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewUserTrackingClient(lambdaClient, ts.URL)

	req := UpdateProgressRequest{}
	_, err := client.UpdateProgress(context.Background(), "user-1", "s-1", req, "token", "")
	assert.Error(t, err)
}

func TestUserTrackingClient_DeleteTracking(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodDelete, r.Method)
		assert.Equal(t, "/tracking/s-1", r.URL.Path)
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{}`))
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewUserTrackingClient(lambdaClient, ts.URL)

	err := client.DeleteTracking(context.Background(), "user-1", "s-1", "token", "")
	assert.NoError(t, err)
}

func TestUserTrackingClient_DeleteTracking_Error(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewUserTrackingClient(lambdaClient, ts.URL)

	err := client.DeleteTracking(context.Background(), "user-1", "s-1", "token", "")
	assert.Error(t, err)
}

func TestUserTrackingClient_RateSeries(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPut, r.Method)
		assert.Equal(t, "/tracking/s-1", r.URL.Path)

		var req UpdateProgressRequest
		json.NewDecoder(r.Body).Decode(&req)
		require.NotNil(t, req.SeriesRating)
		assert.Equal(t, 8, *req.SeriesRating)

		resp := TrackedSeries{
			TrackingID:   "t-1",
			SeriesID:     "s-1",
			SeriesRating: req.SeriesRating,
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewUserTrackingClient(lambdaClient, ts.URL)

	result, err := client.RateSeries(context.Background(), "user-1", "s-1", 8, "token", "")
	require.NoError(t, err)
	require.NotNil(t, result)
	require.NotNil(t, result.SeriesRating)
	assert.Equal(t, 8, *result.SeriesRating)
}

func TestUserTrackingClient_RateSeries_Error(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewUserTrackingClient(lambdaClient, ts.URL)

	_, err := client.RateSeries(context.Background(), "user-1", "s-1", 8, "token", "")
	assert.Error(t, err)
}

func TestUserTrackingClient_StartTracking_Error(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"message":"invalid request"}`))
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewUserTrackingClient(lambdaClient, ts.URL)

	_, err := client.StartTracking(context.Background(), "user-1", "s-1", "INVALID", "token", "")
	assert.Error(t, err)
}

func TestUserTrackingClient_GetWantToWatchList(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := ListTrackingResponse{
			Items: []TrackedSeries{
				{SeriesID: "s-10"},
				{SeriesID: "s-20"},
			},
			TotalCount: 2,
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewUserTrackingClient(lambdaClient, ts.URL)
	ids, err := client.GetWantToWatchList(context.Background(), "user-1", "token", "")
	require.NoError(t, err)
	assert.Equal(t, []string{"s-10", "s-20"}, ids)
}

func TestUserTrackingClient_GetWantToWatchList_Empty(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := ListTrackingResponse{Items: []TrackedSeries{}, TotalCount: 0}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewUserTrackingClient(lambdaClient, ts.URL)
	ids, err := client.GetWantToWatchList(context.Background(), "user-1", "", "")
	require.NoError(t, err)
	assert.Empty(t, ids)
}

func TestUserTrackingClient_RateSeason_NewSeason(t *testing.T) {
	var requestCount int
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestCount++
		w.Header().Set("Content-Type", "application/json")
		if requestCount == 1 {
			json.NewEncoder(w).Encode(TrackedSeries{
				TrackingID: "t-1",
				SeriesID:   "s-season",
				Status:     "WATCHING",
			})
		} else {
			json.NewEncoder(w).Encode(TrackedSeries{
				TrackingID:    "t-1",
				SeriesID:      "s-season",
				Status:        "WATCHING",
				SeasonRatings: []SeasonRating{{SeasonNumber: 1, Rating: 8}},
			})
		}
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewUserTrackingClient(lambdaClient, ts.URL)
	result, err := client.RateSeason(context.Background(), "user-1", "s-season", 1, 8, "", "")
	require.NoError(t, err)
	assert.Equal(t, "s-season", result.SeriesID)
	assert.Len(t, result.SeasonRatings, 1)
	assert.Equal(t, 1, result.SeasonRatings[0].SeasonNumber)
	assert.Equal(t, 8, result.SeasonRatings[0].Rating)
}

func TestUserTrackingClient_RateSeason_GetTrackingError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewUserTrackingClient(lambdaClient, ts.URL)
	_, err := client.RateSeason(context.Background(), "user-1", "s-nonexistent", 1, 8, "", "")
	assert.Error(t, err)
}

func TestUserTrackingClient_RateSeason_ReplaceExisting(t *testing.T) {
	var requestCount int
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestCount++
		w.Header().Set("Content-Type", "application/json")
		if requestCount == 1 {
			json.NewEncoder(w).Encode(TrackedSeries{
				TrackingID: "t-1",
				SeriesID:   "s-season",
				Status:     "WATCHING",
				SeasonRatings: []SeasonRating{
					{SeasonNumber: 1, Rating: 5},
					{SeasonNumber: 2, Rating: 7},
				},
			})
		} else {
			json.NewEncoder(w).Encode(TrackedSeries{
				TrackingID: "t-1",
				SeriesID:   "s-season",
				Status:     "WATCHING",
				SeasonRatings: []SeasonRating{
					{SeasonNumber: 1, Rating: 9},
					{SeasonNumber: 2, Rating: 7},
				},
			})
		}
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewUserTrackingClient(lambdaClient, ts.URL)
	result, err := client.RateSeason(context.Background(), "user-1", "s-season", 1, 9, "", "")
	require.NoError(t, err)
	assert.Len(t, result.SeasonRatings, 2)
	assert.Equal(t, 9, result.SeasonRatings[0].Rating)
	assert.Equal(t, 7, result.SeasonRatings[1].Rating)
}
