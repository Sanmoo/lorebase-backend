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

	result, err := client.GetNextRecommendation(context.Background(), "user-1", "token")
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

	result, err := client.GetNextRecommendation(context.Background(), "user-1", "auth-token")
	require.NoError(t, err)
	require.NotNil(t, result)
}

func TestRecommendationClient_GetNextRecommendation_Error(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("service error"))
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewRecommendationClient(lambdaClient, ts.URL)

	_, err := client.GetNextRecommendation(context.Background(), "user-1", "token")
	assert.Error(t, err)
}
