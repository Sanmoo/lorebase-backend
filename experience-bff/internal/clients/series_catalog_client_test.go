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

func TestBuildLocaleHeaders(t *testing.T) {
	h := buildLocaleHeaders("")
	assert.Nil(t, h)

	h = buildLocaleHeaders("pt-BR")
	assert.Equal(t, map[string]string{"Accept-Language": "pt-BR"}, h)

	h = buildLocaleHeaders("en-US")
	assert.Equal(t, map[string]string{"Accept-Language": "en-US"}, h)
}

func TestSeriesCatalogClient_Search(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/search", r.URL.Path)
		assert.Equal(t, "test-query", r.URL.Query().Get("q"))
		assert.Equal(t, "10", r.URL.Query().Get("limit"))

		resp := SearchResponse{
			Items: []SearchResult{
				{TmdbID: 123, Title: "Test Series", Overview: "A test", SeasonCount: 3},
			},
			Query: "test-query",
			Count: 1,
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewSeriesCatalogClient(lambdaClient, ts.URL)

	result, err := client.Search(context.Background(), "test-query", 10, "")
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Len(t, result.Items, 1)
	assert.Equal(t, "Test Series", result.Items[0].Title)
	assert.Equal(t, 3, result.Items[0].SeasonCount)
}

func TestSeriesCatalogClient_Search_ErrorResponse(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("server error"))
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewSeriesCatalogClient(lambdaClient, ts.URL)

	_, err := client.Search(context.Background(), "test-query", 10, "")
	assert.Error(t, err)
}

func TestSeriesCatalogClient_Get(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/series-1", r.URL.Path)

		resp := Series{
			SeriesID:    "series-1",
			Title:       "Test Series",
			SeasonCount: 3,
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewSeriesCatalogClient(lambdaClient, ts.URL)

	result, err := client.Get(context.Background(), "series-1", "")
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "Test Series", result.Title)
	assert.Equal(t, 3, result.SeasonCount)
}

func TestSeriesCatalogClient_Search_WithLanguage(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "en-US", r.Header.Get("Accept-Language"))
		assert.Equal(t, "/search", r.URL.Path)
		resp := SearchResponse{
			Items: []SearchResult{{TmdbID: 123, Title: "Test", VoteAverage: 8.0}},
			Query: "test", Count: 1,
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewSeriesCatalogClient(lambdaClient, ts.URL)

	result, err := client.Search(context.Background(), "test", 10, "en-US")
	require.NoError(t, err)
	require.Len(t, result.Items, 1)
	assert.Equal(t, 8.0, result.Items[0].VoteAverage)
}

func TestSeriesCatalogClient_Get_WithLanguage(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "pt-BR", r.Header.Get("Accept-Language"))
		resp := Series{
			SeriesID: "123", Title: "Test", VoteAverage: 9.0,
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewSeriesCatalogClient(lambdaClient, ts.URL)

	result, err := client.Get(context.Background(), "123", "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, 9.0, result.VoteAverage)
}

func TestSeriesCatalogClient_ValidateSeries(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := Series{SeriesID: "series-1", Title: "Test"}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewSeriesCatalogClient(lambdaClient, ts.URL)

	valid, err := client.ValidateSeries(context.Background(), "series-1", "")
	assert.NoError(t, err)
	assert.True(t, valid)
}

func TestSeriesCatalogClient_ValidateSeries_NotFound(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte("not found"))
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewSeriesCatalogClient(lambdaClient, ts.URL)

	valid, err := client.ValidateSeries(context.Background(), "series-1", "")
	assert.NoError(t, err)
	assert.False(t, valid)
}
