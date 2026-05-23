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

func TestNewMovieCatalogClient(t *testing.T) {
	lambdaClient := sharedaws.NewLambdaClientWithHTTP(http.DefaultClient, false)
	client := NewMovieCatalogClient(lambdaClient, "http://example.com")
	require.NotNil(t, client)
	assert.Equal(t, lambdaClient, client.lambdaClient)
	assert.Equal(t, "http://example.com", client.serviceURL)
}

func TestMovieCatalogClient_Search(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/search", r.URL.Path)
		assert.Equal(t, "test-query", r.URL.Query().Get("q"))
		assert.Equal(t, "10", r.URL.Query().Get("limit"))

		resp := movieSearchResponse{
			Items: []movieSearchResult{
				{TmdbID: json.Number("123"), Title: "Test Movie", Overview: "A test", VoteAverage: 8.5, VoteCount: 100, Popularity: 50.0},
			},
			Query: "test-query",
			Count: 1,
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewMovieCatalogClient(lambdaClient, ts.URL)

	result, err := client.Search(context.Background(), "test-query", 10, "")
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Len(t, result.Items, 1)
	assert.Equal(t, "Test Movie", result.Items[0].Title)
	assert.Equal(t, 123, result.Items[0].TmdbID)
	assert.Equal(t, 8.5, result.Items[0].VoteAverage)
	assert.Equal(t, 100, result.Items[0].VoteCount)
	assert.Equal(t, 50.0, result.Items[0].Popularity)
}

func TestMovieCatalogClient_Search_ErrorResponse(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("server error"))
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewMovieCatalogClient(lambdaClient, ts.URL)

	_, err := client.Search(context.Background(), "test-query", 10, "")
	assert.Error(t, err)
}

func TestMovieCatalogClient_Search_WithLanguage(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "en-US", r.Header.Get("Accept-Language"))
		assert.Equal(t, "/search", r.URL.Path)
		resp := movieSearchResponse{
			Items: []movieSearchResult{{TmdbID: json.Number("123"), Title: "Test"}},
			Query: "test", Count: 1,
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewMovieCatalogClient(lambdaClient, ts.URL)

	result, err := client.Search(context.Background(), "test", 10, "en-US")
	require.NoError(t, err)
	require.Len(t, result.Items, 1)
}

func TestMovieCatalogClient_Get(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/movie-1", r.URL.Path)

		resp := Movie{
			MovieId:       "movie-1",
			Title:         "Test Movie",
			TmdbID:        123,
			VoteAverage:   8.4,
			VoteCount:     35000,
			Popularity:    85.0,
			OriginCountry: []string{"US", "UK"},
			Status:        "Released",
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewMovieCatalogClient(lambdaClient, ts.URL)

	result, err := client.Get(context.Background(), "movie-1", "")
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "Test Movie", result.Title)
	assert.InDelta(t, 8.4, result.VoteAverage, 0.0001)
	assert.Equal(t, 35000, result.VoteCount)
	assert.InDelta(t, 85.0, result.Popularity, 0.0001)
	assert.Equal(t, []string{"US", "UK"}, result.OriginCountry)
	assert.Equal(t, "Released", result.Status)
}

func TestMovieCatalogClient_Get_ErrorResponse(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte("not found"))
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewMovieCatalogClient(lambdaClient, ts.URL)

	_, err := client.Get(context.Background(), "movie-1", "")
	assert.Error(t, err)
}

func TestMovieCatalogClient_Search_InvalidJSON(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{invalid json`))
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewMovieCatalogClient(lambdaClient, ts.URL)

	_, err := client.Search(context.Background(), "test", 10, "")
	assert.Error(t, err)
}

func TestMovieCatalogClient_Get_InvalidJSON(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{invalid json`))
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewMovieCatalogClient(lambdaClient, ts.URL)

	_, err := client.Get(context.Background(), "movie-1", "")
	assert.Error(t, err)
}

func TestMovieCatalogClient_Get_WithLanguage(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "pt-BR", r.Header.Get("Accept-Language"))
		resp := Movie{
			MovieId: "movie-1", Title: "Test Movie",
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewMovieCatalogClient(lambdaClient, ts.URL)

	result, err := client.Get(context.Background(), "movie-1", "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, "Test Movie", result.Title)
}
