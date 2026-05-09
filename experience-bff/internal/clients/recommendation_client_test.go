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

func TestRecommendationClient_GetNextRecommendation(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/recommendation/next", r.URL.Path)
		assert.Equal(t, "user-1", r.URL.Query().Get("userId"))

		resp := Recommendation{
			SeriesID:      "s-rec",
			RecommendedAt: "2026-05-03T00:00:00Z",
			Reason:        "Because you liked similar shows",
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewRecommendationClient(lambdaClient, ts.URL)

	result, err := client.GetNextRecommendation(context.Background(), "user-1", "token", "")
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "s-rec", result.SeriesID)
	assert.Equal(t, "Because you liked similar shows", result.Reason)
}

func TestRecommendationClient_GetNextRecommendation_WithAuthHeader(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "Bearer auth-token", r.Header.Get("Authorization"))
		resp := Recommendation{SeriesID: "s-rec", RecommendedAt: "2026-05-03T00:00:00Z"}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewRecommendationClient(lambdaClient, ts.URL)

	result, err := client.GetNextRecommendation(context.Background(), "user-1", "auth-token", "")
	require.NoError(t, err)
	require.NotNil(t, result)
}

func TestRecommendationClient_GetRecommendations(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/recommendation/next", r.URL.Path)
		resp := Recommendation{
			SeriesID:      "s-rec",
			RecommendedAt: "2026-05-03T00:00:00Z",
			Reason:        "test reason",
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewRecommendationClient(lambdaClient, ts.URL)

	results, err := client.GetRecommendations(context.Background(), "user-1", 1, "token", "")
	require.NoError(t, err)
	require.Len(t, results, 1)
	assert.Equal(t, "s-rec", results[0].SeriesID)
	assert.Equal(t, "test reason", results[0].Reason)
}

func TestRecommendationClient_GetRecommendations_Error(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewRecommendationClient(lambdaClient, ts.URL)

	_, err := client.GetRecommendations(context.Background(), "user-1", 1, "token", "")
	assert.Error(t, err)
}

func TestRecommendationClient_GetRecommendationWithDetails(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/recommendation/next":
			resp := Recommendation{
				SeriesID:      "s-rec",
				RecommendedAt: "2026-05-03T00:00:00Z",
				Reason:        "test",
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(resp)
		default:
			resp := Series{
				SeriesID: "s-rec",
				Title:    "Recommended Series",
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(resp)
		}
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	recClient := NewRecommendationClient(lambdaClient, ts.URL)
	catClient := NewSeriesCatalogClient(lambdaClient, ts.URL)

	rec, series, err := recClient.GetRecommendationWithDetails(context.Background(), "user-1", catClient, "token", "")
	require.NoError(t, err)
	require.NotNil(t, rec)
	require.NotNil(t, series)
	assert.Equal(t, "s-rec", rec.SeriesID)
	assert.Equal(t, "Recommended Series", series.Title)
}

func TestRecommendationClient_GetRecommendationWithDetails_SeriesNotFound(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/recommendation/next":
			resp := Recommendation{
				SeriesID:      "s-rec",
				RecommendedAt: "2026-05-03T00:00:00Z",
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(resp)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	recClient := NewRecommendationClient(lambdaClient, ts.URL)
	catClient := NewSeriesCatalogClient(lambdaClient, ts.URL)

	rec, series, err := recClient.GetRecommendationWithDetails(context.Background(), "user-1", catClient, "token", "")
	require.NoError(t, err)
	require.NotNil(t, rec)
	assert.Nil(t, series)
}

func TestRecommendationClient_GetRecommendationWithDetails_RecError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	recClient := NewRecommendationClient(lambdaClient, ts.URL)
	catClient := NewSeriesCatalogClient(lambdaClient, ts.URL)

	rec, series, err := recClient.GetRecommendationWithDetails(context.Background(), "user-1", catClient, "token", "")
	assert.Error(t, err)
	assert.Nil(t, rec)
	assert.Nil(t, series)
}

func TestRecommendationClient_GetNextRecommendation_Error(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("service error"))
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewRecommendationClient(lambdaClient, ts.URL)

	_, err := client.GetNextRecommendation(context.Background(), "user-1", "token", "")
	assert.Error(t, err)
}
