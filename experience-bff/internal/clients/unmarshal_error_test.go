package clients

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	sharedaws "github.com/lorebase/lorebase-backend/shared/pkg/aws"
	"github.com/stretchr/testify/assert"
)

func TestSeriesCatalogClient_Search_UnmarshalError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`invalid json`))
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewSeriesCatalogClient(lambdaClient, ts.URL)

	_, err := client.Search(context.Background(), "q", 10, "")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "parse series catalog response")
}

func TestSeriesCatalogClient_Get_UnmarshalError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`invalid json`))
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewSeriesCatalogClient(lambdaClient, ts.URL)

	_, err := client.Get(context.Background(), "s-1", "")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "parse series response")
}

func TestRecommendationClient_GetNextRecommendation_UnmarshalError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`invalid json`))
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewRecommendationClient(lambdaClient, ts.URL)

	_, err := client.GetNextRecommendation(context.Background(), "u1", "tok", "")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "parse recommendation response")
}

func TestUserTrackingClient_ListTracking_UnmarshalError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`invalid json`))
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewUserTrackingClient(lambdaClient, ts.URL)

	_, err := client.ListTracking(context.Background(), "u1", "", "", 1, 10, "tok", "")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "parse user tracking response")
}

func TestUserTrackingClient_GetTracking_UnmarshalError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`invalid json`))
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewUserTrackingClient(lambdaClient, ts.URL)

	_, err := client.GetTracking(context.Background(), "u1", "s-1", "series", "tok", "")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "parse tracking response")
}

func TestUserTrackingClient_StartTracking_UnmarshalError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`invalid json`))
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewUserTrackingClient(lambdaClient, ts.URL)

	_, err := client.StartTracking(context.Background(), "u1", "m-1", "SERIES", "WATCHING", nil, nil, nil, nil, "tok", "")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "parse tracking response")
}

func TestUserTrackingClient_UpdateProgress_UnmarshalError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`invalid json`))
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewUserTrackingClient(lambdaClient, ts.URL)

	req := UpdateProgressRequest{}
	_, err := client.UpdateProgress(context.Background(), "u1", "s-1", req, "tok", "")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "parse tracking response")
}

func TestUserTrackingClient_GetWantToWatchList_Error(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewUserTrackingClient(lambdaClient, ts.URL)

	_, err := client.GetWantToWatchList(context.Background(), "u1", "tok", "")
	assert.Error(t, err)
}

func TestUserTrackingClient_RateSeason_GetError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewUserTrackingClient(lambdaClient, ts.URL)

	_, err := client.RateSeason(context.Background(), "u1", "s-missing", 1, 8, "tok", "")
	assert.Error(t, err)
}
