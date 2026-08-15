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

func TestNewGameCatalogClient(t *testing.T) {
	lambdaClient := sharedaws.NewLambdaClientWithHTTP(http.DefaultClient, false)
	client := NewGameCatalogClient(lambdaClient, "http://example.com")
	require.NotNil(t, client)
	assert.Equal(t, lambdaClient, client.lambdaClient)
	assert.Equal(t, "http://example.com", client.serviceURL)
}

func TestGameCatalogClient_Search(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/search", r.URL.Path)
		assert.Equal(t, "test-query", r.URL.Query().Get("q"))
		assert.Equal(t, "2", r.URL.Query().Get("page"))
		assert.Equal(t, "20", r.URL.Query().Get("limit"))

		resp := gameSearchResponse{
			Items: []Game{{
				GameId:      "1020",
				Title:       "Example Game",
				Genre:       "RPG",
				CoverUrl:    "https://example.com/cover.jpg",
				Platforms:   []string{"PC"},
				Developer:   "Dev",
				Publisher:   "Pub",
				Franchise:   "Franchise",
				GameModes:   []string{"Single player"},
				ReleaseDate: "2026-01-01",
			}},
			Query: "test-query",
			Count: 1,
			Page:  2,
			Limit: 20,
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewGameCatalogClient(lambdaClient, ts.URL)

	result, err := client.Search(context.Background(), "test-query", 2, 20, "")
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Len(t, result.Items, 1)
	assert.Equal(t, "1020", result.Items[0].GameId)
	assert.Equal(t, "Example Game", result.Items[0].Title)
	assert.Equal(t, "RPG", result.Items[0].Genre)
	assert.Equal(t, "https://example.com/cover.jpg", result.Items[0].CoverUrl)
	assert.Equal(t, "PC", result.Items[0].Platforms[0])
	assert.Equal(t, "Dev", result.Items[0].Developer)
	assert.Equal(t, "Pub", result.Items[0].Publisher)
	assert.Equal(t, "Franchise", result.Items[0].Franchise)
	assert.NotEmpty(t, result.Items[0].GameModes)
	assert.Equal(t, 2, result.Page)
	assert.Equal(t, 20, result.Limit)
}

func TestGameCatalogClient_Search_WithLanguage(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "en-US", r.Header.Get("Accept-Language"))
		assert.Equal(t, "/search", r.URL.Path)
		resp := gameSearchResponse{Items: []Game{{GameId: "1020", Title: "Test"}}, Query: "test", Count: 1, Page: 1, Limit: 10}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewGameCatalogClient(lambdaClient, ts.URL)

	result, err := client.Search(context.Background(), "test", 1, 10, "en-US")
	require.NoError(t, err)
	require.Len(t, result.Items, 1)
	assert.Equal(t, "1020", result.Items[0].GameId)
	assert.Equal(t, "Test", result.Items[0].Title)
}

func TestGameCatalogClient_Search_DefaultsPageLimit(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "1", r.URL.Query().Get("page"))
		assert.Equal(t, "10", r.URL.Query().Get("limit"))
		resp := gameSearchResponse{Items: []Game{}, Query: "test", Count: 0, Page: 1, Limit: 10}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewGameCatalogClient(lambdaClient, ts.URL)

	result, err := client.Search(context.Background(), "test", 0, 0, "")
	require.NoError(t, err)
	assert.NotNil(t, result)
	assert.Empty(t, result.Items)
	assert.Equal(t, 1, result.Page)
	assert.Equal(t, 10, result.Limit)
}

func TestGameCatalogClient_Search_ErrorResponse(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("server error"))
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewGameCatalogClient(lambdaClient, ts.URL)

	_, err := client.Search(context.Background(), "test", 1, 10, "")
	assert.Error(t, err)
}

func TestGameCatalogClient_Search_InvalidJSON(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{invalid json`))
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewGameCatalogClient(lambdaClient, ts.URL)

	_, err := client.Search(context.Background(), "test", 1, 10, "")
	assert.Error(t, err)
}

func TestGameCatalogClient_Get(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/1020", r.URL.Path)
		resp := Game{
			GameId:      "1020",
			Title:       "Test Game",
			Genre:       "RPG",
			BackdropUrl: "https://images.igdb.com/igdb/image/upload/t_1080p/screenshot.jpg",
			Platforms:   []string{"PC", "PlayStation 5"},
			GameModes:   []string{"Single player"},
			Developer:   "Dev Studio",
			Publisher:   "Pub Co",
			Franchise:   "Test Franchise",
			ReleaseDate: "2026-01-01",
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewGameCatalogClient(lambdaClient, ts.URL)

	result, err := client.Get(context.Background(), "1020", "")
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "1020", result.GameId)
	assert.Equal(t, "Test Game", result.Title)
	assert.Equal(t, "https://images.igdb.com/igdb/image/upload/t_1080p/screenshot.jpg", result.BackdropUrl)
	assert.Equal(t, []string{"PC", "PlayStation 5"}, result.Platforms)
}

func TestGameCatalogClient_Get_WithLanguage(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "pt-BR", r.Header.Get("Accept-Language"))
		resp := Game{GameId: "1020", Title: "Jogo"}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewGameCatalogClient(lambdaClient, ts.URL)

	result, err := client.Get(context.Background(), "1020", "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, "Jogo", result.Title)
}

func TestGameCatalogClient_Get_ErrorResponse(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte("not found"))
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewGameCatalogClient(lambdaClient, ts.URL)

	_, err := client.Get(context.Background(), "1020", "")
	assert.Error(t, err)
}

func TestGameCatalogClient_Get_InvalidJSON(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{invalid json`))
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewGameCatalogClient(lambdaClient, ts.URL)

	_, err := client.Get(context.Background(), "1020", "")
	assert.Error(t, err)
}
