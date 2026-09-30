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

// intPtr returns a pointer to v for optional numeric response fields.
func intPtr(v int) *int { return &v }

func TestUserTrackingClient_ListTracking(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/tracking", r.URL.Path)
		assert.Equal(t, "WATCHING", r.URL.Query().Get("status"))
		assert.Equal(t, "1", r.URL.Query().Get("page"))
		assert.Equal(t, "10", r.URL.Query().Get("pageSize"))

		resp := ListTrackingResponse{
			Items: []TrackedMedia{
				{TrackingId: "t-1", MediaId: "m-1", Status: "WATCHING"},
			},
			TotalCount: intPtr(1),
			Page:       1,
			PageSize:   10,
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewUserTrackingClient(lambdaClient, ts.URL)

	result, err := client.ListTracking(context.Background(), "user-1", "WATCHING", "", 1, 10, "token", "")
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Len(t, result.Items, 1)
	require.NotNil(t, result.TotalCount)
	assert.Equal(t, 1, *result.TotalCount)
}

func TestUserTrackingClient_ListTracking_WithAuthHeader(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "Bearer my-token", r.Header.Get("Authorization"))
		resp := ListTrackingResponse{Items: []TrackedMedia{}, TotalCount: intPtr(0), Page: 1, PageSize: 10}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewUserTrackingClient(lambdaClient, ts.URL)

	result, err := client.ListTracking(context.Background(), "user-1", "", "", 1, 10, "my-token", "")
	require.NoError(t, err)
	assert.NotNil(t, result)
}

func TestUserTrackingClient_ListTracking_WithMediaType(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "MOVIE", r.URL.Query().Get("mediaType"))
		resp := ListTrackingResponse{Items: []TrackedMedia{}, TotalCount: intPtr(0), Page: 1, PageSize: 10}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewUserTrackingClient(lambdaClient, ts.URL)

	result, err := client.ListTracking(context.Background(), "user-1", "", "MOVIE", 1, 10, "", "")
	require.NoError(t, err)
	assert.NotNil(t, result)
}

func TestUserTrackingClient_ListTracking_WithIncludeMedia(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "true", r.URL.Query().Get("includeMedia"))
		resp := ListTrackingResponse{Items: []TrackedMedia{}, TotalCount: intPtr(0), Page: 1, PageSize: 10}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewUserTrackingClient(lambdaClient, ts.URL)

	result, err := client.ListTracking(context.Background(), "user-1", "WATCHING", "", 1, 10, "token", "", ListTrackingOptions{IncludeMedia: true})
	require.NoError(t, err)
	assert.NotNil(t, result)
}

func TestUserTrackingClient_StartTracking(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/tracking", r.URL.Path)

		var req StartTrackingRequest
		json.NewDecoder(r.Body).Decode(&req)
		assert.Equal(t, "m-1", req.MediaId)
		assert.Equal(t, "SERIES", req.MediaType)
		assert.Equal(t, "WATCHING", req.Status)

		resp := TrackedMedia{
			TrackingId: "t-new",
			MediaId:    "m-1",
			MediaType:  "SERIES",
			Status:     "WATCHING",
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewUserTrackingClient(lambdaClient, ts.URL)

	result, err := client.StartTracking(context.Background(), "user-1", "m-1", "SERIES", "WATCHING", nil, nil, nil, nil, "token", "")
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "m-1", result.MediaId)
	assert.Equal(t, "SERIES", result.MediaType)
	assert.Equal(t, "WATCHING", result.Status)
}

func TestUserTrackingClient_StartTracking_WithHoursPlayed(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/tracking", r.URL.Path)

		var req StartTrackingRequest
		json.NewDecoder(r.Body).Decode(&req)
		assert.Equal(t, "m-1", req.MediaId)
		assert.Equal(t, "GAME", req.MediaType)
		assert.Equal(t, "WANT_TO_PLAY", req.Status)
		require.NotNil(t, req.SelectedPlatform)
		assert.Equal(t, "Switch", *req.SelectedPlatform)
		require.NotNil(t, req.HoursPlayed)
		assert.Equal(t, 10.0, *req.HoursPlayed)

		resp := TrackedMedia{
			TrackingId:       "t-new",
			MediaId:          "m-1",
			MediaType:        "GAME",
			Status:           "WANT_TO_PLAY",
			SelectedPlatform: "Switch",
			HoursPlayed:      req.HoursPlayed,
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewUserTrackingClient(lambdaClient, ts.URL)

	platform := "Switch"
	hours := 10.0
	result, err := client.StartTracking(context.Background(), "user-1", "m-1", "GAME", "WANT_TO_PLAY", &platform, &hours, nil, nil, "token", "")
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "WANT_TO_PLAY", result.Status)
	assert.Equal(t, "Switch", result.SelectedPlatform)
	require.NotNil(t, result.HoursPlayed)
	assert.Equal(t, 10.0, *result.HoursPlayed)
}

func TestUserTrackingClient_StartTracking_WithSelectedPlatform(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/tracking", r.URL.Path)

		var req StartTrackingRequest
		json.NewDecoder(r.Body).Decode(&req)
		assert.Equal(t, "m-1", req.MediaId)
		assert.Equal(t, "GAME", req.MediaType)
		assert.Equal(t, "WANT_TO_PLAY", req.Status)
		require.NotNil(t, req.SelectedPlatform)
		assert.Equal(t, "PC", *req.SelectedPlatform)

		resp := TrackedMedia{
			TrackingId:       "t-new",
			MediaId:          "m-1",
			MediaType:        "GAME",
			Status:           "WANT_TO_PLAY",
			SelectedPlatform: "PC",
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewUserTrackingClient(lambdaClient, ts.URL)

	platform := "PC"
	result, err := client.StartTracking(context.Background(), "user-1", "m-1", "GAME", "WANT_TO_PLAY", &platform, nil, nil, nil, "token", "")
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "WANT_TO_PLAY", result.Status)
	assert.Equal(t, "PC", result.SelectedPlatform)
}

func TestUserTrackingClient_GetTracking(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/tracking/m-1", r.URL.Path)
		assert.Equal(t, "series", r.URL.Query().Get("mediaType"))

		resp := TrackedMedia{
			TrackingId: "t-1",
			MediaId:    "m-1",
			Status:     "WATCHING",
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewUserTrackingClient(lambdaClient, ts.URL)

	result, err := client.GetTracking(context.Background(), "user-1", "m-1", "series", "token", "")
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "m-1", result.MediaId)
	assert.Equal(t, "WATCHING", result.Status)
}

func TestUserTrackingClient_GetTracking_WithAuthHeader(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "Bearer my-token", r.Header.Get("Authorization"))
		resp := TrackedMedia{TrackingId: "t-1", MediaId: "m-1", Status: "WATCHING"}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewUserTrackingClient(lambdaClient, ts.URL)

	result, err := client.GetTracking(context.Background(), "user-1", "m-1", "series", "my-token", "")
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

	_, err := client.GetTracking(context.Background(), "user-1", "m-1", "series", "token", "")
	assert.Error(t, err)
}

func TestUserTrackingClient_UpdateProgress(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPut, r.Method)
		assert.Equal(t, "/tracking/m-1", r.URL.Path)

		var req UpdateProgressRequest
		json.NewDecoder(r.Body).Decode(&req)
		require.NotNil(t, req.Status)
		assert.Equal(t, "COMPLETED", *req.Status)

		resp := TrackedMedia{
			TrackingId: "t-1",
			MediaId:    "m-1",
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
	result, err := client.UpdateProgress(context.Background(), "user-1", "m-1", req, "token", "")
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "COMPLETED", result.Status)
}

func TestUserTrackingClient_UpdateProgress_WithMediaType(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPut, r.Method)
		assert.Equal(t, "/tracking/m-1", r.URL.Path)
		assert.Equal(t, "GAME", r.URL.Query().Get("mediaType"))

		var req UpdateProgressRequest
		json.NewDecoder(r.Body).Decode(&req)
		require.NotNil(t, req.Status)
		assert.Equal(t, "COMPLETED", *req.Status)

		resp := TrackedMedia{
			TrackingId: "t-1",
			MediaId:    "m-1",
			Status:     "COMPLETED",
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewUserTrackingClient(lambdaClient, ts.URL)

	status := "COMPLETED"
	mediaType := "GAME"
	req := UpdateProgressRequest{MediaType: &mediaType, Status: &status}
	result, err := client.UpdateProgress(context.Background(), "user-1", "m-1", req, "token", "")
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
	_, err := client.UpdateProgress(context.Background(), "user-1", "m-1", req, "token", "")
	assert.Error(t, err)
}

func TestUserTrackingClient_DeleteTracking(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodDelete, r.Method)
		assert.Equal(t, "/tracking/m-1", r.URL.Path)
		assert.Equal(t, "game", r.URL.Query().Get("mediaType"))
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{}`))
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewUserTrackingClient(lambdaClient, ts.URL)

	err := client.DeleteTracking(context.Background(), "user-1", "m-1", "game", "token", "")
	assert.NoError(t, err)
}

func TestUserTrackingClient_DeleteTracking_Error(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewUserTrackingClient(lambdaClient, ts.URL)

	err := client.DeleteTracking(context.Background(), "user-1", "m-1", "game", "token", "")
	assert.Error(t, err)
}

func TestUserTrackingClient_RateSeries(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPut, r.Method)
		assert.Equal(t, "/tracking/m-1", r.URL.Path)

		var req UpdateProgressRequest
		json.NewDecoder(r.Body).Decode(&req)
		require.NotNil(t, req.SeriesRating)
		assert.Equal(t, 8, *req.SeriesRating)

		resp := TrackedMedia{
			TrackingId: "t-1",
			MediaId:    "m-1",
			Rating:     req.SeriesRating,
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewUserTrackingClient(lambdaClient, ts.URL)

	result, err := client.RateSeries(context.Background(), "user-1", "m-1", 8, "token", "")
	require.NoError(t, err)
	require.NotNil(t, result)
	require.NotNil(t, result.Rating)
	assert.Equal(t, 8, *result.Rating)
}

func TestUserTrackingClient_RateSeries_Error(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewUserTrackingClient(lambdaClient, ts.URL)

	_, err := client.RateSeries(context.Background(), "user-1", "m-1", 8, "token", "")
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

	_, err := client.StartTracking(context.Background(), "user-1", "m-1", "SERIES", "INVALID", nil, nil, nil, nil, "token", "")
	assert.Error(t, err)
}

func TestUserTrackingClient_GetWantToWatchList(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := ListTrackingResponse{
			Items: []TrackedMedia{
				{MediaId: "m-10"},
				{MediaId: "m-20"},
			},
			TotalCount: intPtr(2),
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewUserTrackingClient(lambdaClient, ts.URL)
	ids, err := client.GetWantToWatchList(context.Background(), "user-1", "token", "")
	require.NoError(t, err)
	assert.Equal(t, []string{"m-10", "m-20"}, ids)
}

func TestUserTrackingClient_GetWantToWatchList_Empty(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := ListTrackingResponse{Items: []TrackedMedia{}, TotalCount: intPtr(0)}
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
			json.NewEncoder(w).Encode(TrackedMedia{
				TrackingId: "t-1",
				MediaId:    "m-season",
				Status:     "WATCHING",
			})
		} else {
			json.NewEncoder(w).Encode(TrackedMedia{
				TrackingId:    "t-1",
				MediaId:       "m-season",
				Status:        "WATCHING",
				SeasonRatings: []SeasonRating{{SeasonNumber: 1, Rating: 8}},
			})
		}
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewUserTrackingClient(lambdaClient, ts.URL)
	result, err := client.RateSeason(context.Background(), "user-1", "m-season", 1, 8, "", "")
	require.NoError(t, err)
	assert.Equal(t, "m-season", result.MediaId)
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
	_, err := client.RateSeason(context.Background(), "user-1", "m-nonexistent", 1, 8, "", "")
	assert.Error(t, err)
}

func TestUserTrackingClient_RateSeason_ReplaceExisting(t *testing.T) {
	var requestCount int
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestCount++
		w.Header().Set("Content-Type", "application/json")
		if requestCount == 1 {
			json.NewEncoder(w).Encode(TrackedMedia{
				TrackingId: "t-1",
				MediaId:    "m-season",
				Status:     "WATCHING",
				SeasonRatings: []SeasonRating{
					{SeasonNumber: 1, Rating: 5},
					{SeasonNumber: 2, Rating: 7},
				},
			})
		} else {
			json.NewEncoder(w).Encode(TrackedMedia{
				TrackingId: "t-1",
				MediaId:    "m-season",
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
	result, err := client.RateSeason(context.Background(), "user-1", "m-season", 1, 9, "", "")
	require.NoError(t, err)
	assert.Len(t, result.SeasonRatings, 2)
	assert.Equal(t, 9, result.SeasonRatings[0].Rating)
	assert.Equal(t, 7, result.SeasonRatings[1].Rating)
}

func TestUserTrackingClient_StartTracking_WithRatingAndReview(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/tracking", r.URL.Path)

		var req StartTrackingRequest
		json.NewDecoder(r.Body).Decode(&req)
		require.NotNil(t, req.Rating)
		assert.Equal(t, 9, *req.Rating)
		require.NotNil(t, req.Review)
		assert.Equal(t, "Combate fluido.", *req.Review)
		require.NotNil(t, req.HoursPlayed)
		assert.Equal(t, 12.5, *req.HoursPlayed)
		// No legacy mirror for games.
		assert.Nil(t, req.SeriesRating)
		assert.Nil(t, req.SeriesReview)

		resp := TrackedMedia{
			TrackingId:  "t-new",
			MediaId:     "m-1",
			MediaType:   "GAME",
			Status:      "WANT_TO_PLAY",
			Rating:      req.Rating,
			Review:      *req.Review,
			HoursPlayed: req.HoursPlayed,
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewUserTrackingClient(lambdaClient, ts.URL)

	hours := 12.5
	rating := 9
	review := "Combate fluido."
	result, err := client.StartTracking(context.Background(), "user-1", "m-1", "GAME", "WANT_TO_PLAY", nil, &hours, &rating, &review, "token", "")
	require.NoError(t, err)
	require.NotNil(t, result)
	require.NotNil(t, result.Rating)
	assert.Equal(t, 9, *result.Rating)
}

func TestUserTrackingClient_StartTracking_MirrorsLegacyAliasesForNonGame(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req StartTrackingRequest
		json.NewDecoder(r.Body).Decode(&req)
		require.NotNil(t, req.Rating)
		assert.Equal(t, 8, *req.Rating)
		require.NotNil(t, req.SeriesRating)
		assert.Equal(t, 8, *req.SeriesRating)
		require.NotNil(t, req.Review)
		assert.Equal(t, "Ótima obra.", *req.Review)
		require.NotNil(t, req.SeriesReview)
		assert.Equal(t, "Ótima obra.", *req.SeriesReview)

		resp := TrackedMedia{TrackingId: "t-new", MediaId: "m-1", MediaType: "SERIES", Rating: req.Rating}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewUserTrackingClient(lambdaClient, ts.URL)

	rating := 8
	review := "Ótima obra."
	result, err := client.StartTracking(context.Background(), "user-1", "m-1", "SERIES", "WANT_TO_WATCH", nil, nil, &rating, &review, "token", "")
	require.NoError(t, err)
	require.NotNil(t, result)
}

func TestUserTrackingClient_ListTracking_ForwardsCursorAndParsesNextCursor(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "previous-token", r.URL.Query().Get("cursor"))
		assert.Equal(t, "WATCHING", r.URL.Query().Get("status"))

		resp := ListTrackingResponse{
			Items:      []TrackedMedia{{TrackingId: "t-6", MediaId: "m-6", Status: "WATCHING"}},
			NextCursor: "opaque-token",
			Page:       1,
			PageSize:   5,
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewUserTrackingClient(lambdaClient, ts.URL)

	result, err := client.ListTracking(context.Background(), "user-1", "WATCHING", "", 1, 5, "token", "", ListTrackingOptions{Cursor: "previous-token"})

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "opaque-token", result.NextCursor)
	assert.Nil(t, result.TotalCount, "the service omits totalCount on cursor pages")
}

func TestUserTrackingClient_ListTracking_OmitsEmptyCursor(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.False(t, r.URL.Query().Has("cursor"), "the first page must not send a cursor")

		resp := ListTrackingResponse{Items: []TrackedMedia{}, TotalCount: intPtr(0), Page: 1, PageSize: 10}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewUserTrackingClient(lambdaClient, ts.URL)

	result, err := client.ListTracking(context.Background(), "user-1", "", "", 1, 10, "token", "", ListTrackingOptions{})

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Empty(t, result.NextCursor)
	require.NotNil(t, result.TotalCount)
	assert.Equal(t, 0, *result.TotalCount)
}
