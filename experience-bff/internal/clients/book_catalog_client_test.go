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

func TestNewBookCatalogClient(t *testing.T) {
	lambdaClient := sharedaws.NewLambdaClientWithHTTP(http.DefaultClient, false)
	client := NewBookCatalogClient(lambdaClient, "http://example.com")
	require.NotNil(t, client)
	assert.Equal(t, lambdaClient, client.lambdaClient)
	assert.Equal(t, "http://example.com", client.serviceURL)
}

func TestBookCatalogClient_Search(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/search", r.URL.Path)
		assert.Equal(t, "tolkien", r.URL.Query().Get("q"))
		assert.Equal(t, "2", r.URL.Query().Get("page"))
		assert.Equal(t, "20", r.URL.Query().Get("limit"))

		resp := bookSearchResponse{
			Items: []Book{{
				BookId:        "zyTCAlFPjgYC",
				Title:         "The Hobbit",
				Authors:       []string{"J.R.R. Tolkien"},
				Isbn:          "9780547928227",
				PageCount:     300,
				CoverUrl:      "https://books.google.com/c.jpg",
				Publisher:     "Houghton Mifflin",
				PublishedDate: "1937-09-21",
				Description:   "Bilbo Baggins is a hobbit.",
				Genre:         "Fantasy",
			}},
			Query: "tolkien",
			Count: 1,
			Page:  2,
			Limit: 20,
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewBookCatalogClient(lambdaClient, ts.URL)

	result, err := client.Search(context.Background(), "tolkien", 2, 20, "")
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Len(t, result.Items, 1)
	assert.Equal(t, "zyTCAlFPjgYC", result.Items[0].BookId)
	assert.Equal(t, "The Hobbit", result.Items[0].Title)
	assert.Equal(t, []string{"J.R.R. Tolkien"}, result.Items[0].Authors)
	assert.Equal(t, "9780547928227", result.Items[0].Isbn)
	assert.Equal(t, 300, result.Items[0].PageCount)
	assert.Equal(t, "https://books.google.com/c.jpg", result.Items[0].CoverUrl)
	assert.Equal(t, "Houghton Mifflin", result.Items[0].Publisher)
	assert.Equal(t, "1937-09-21", result.Items[0].PublishedDate)
	assert.Equal(t, "Bilbo Baggins is a hobbit.", result.Items[0].Description)
	assert.Equal(t, "Fantasy", result.Items[0].Genre)
	assert.Equal(t, "tolkien", result.Query)
	assert.Equal(t, 1, result.Count)
	assert.Equal(t, 2, result.Page)
	assert.Equal(t, 20, result.Limit)
}

func TestBookCatalogClient_Search_WithLanguage(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "en-US", r.Header.Get("Accept-Language"))
		assert.Equal(t, "/search", r.URL.Path)
		resp := bookSearchResponse{Items: []Book{{BookId: "zyTCAlFPjgYC", Title: "Test"}}, Query: "test", Count: 1, Page: 1, Limit: 10}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewBookCatalogClient(lambdaClient, ts.URL)

	result, err := client.Search(context.Background(), "test", 1, 10, "en-US")
	require.NoError(t, err)
	require.Len(t, result.Items, 1)
	assert.Equal(t, "zyTCAlFPjgYC", result.Items[0].BookId)
	assert.Equal(t, "Test", result.Items[0].Title)
}

func TestBookCatalogClient_Search_DefaultsPageLimit(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "1", r.URL.Query().Get("page"))
		assert.Equal(t, "10", r.URL.Query().Get("limit"))
		resp := bookSearchResponse{Items: []Book{}, Query: "test", Count: 0, Page: 1, Limit: 10}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewBookCatalogClient(lambdaClient, ts.URL)

	result, err := client.Search(context.Background(), "test", 0, 0, "")
	require.NoError(t, err)
	assert.NotNil(t, result)
	assert.Empty(t, result.Items)
	assert.Equal(t, 1, result.Page)
	assert.Equal(t, 10, result.Limit)
}

func TestBookCatalogClient_Search_ErrorResponse(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("server error"))
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewBookCatalogClient(lambdaClient, ts.URL)

	_, err := client.Search(context.Background(), "test", 1, 10, "")
	assert.Error(t, err)
}

func TestBookCatalogClient_Search_InvalidJSON(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{invalid json`))
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewBookCatalogClient(lambdaClient, ts.URL)

	_, err := client.Search(context.Background(), "test", 1, 10, "")
	assert.Error(t, err)
}

func TestBookCatalogClient_Get(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/zyTCAlFPjgYC", r.URL.Path)
		resp := Book{
			BookId:        "zyTCAlFPjgYC",
			Title:         "The Hobbit",
			Authors:       []string{"J.R.R. Tolkien"},
			Isbn:          "9780547928227",
			PageCount:     300,
			CoverUrl:      "https://books.google.com/c.jpg",
			Publisher:     "Houghton Mifflin",
			PublishedDate: "1937-09-21",
			Description:   "Bilbo Baggins is a hobbit.",
			Genre:         "Fantasy",
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewBookCatalogClient(lambdaClient, ts.URL)

	result, err := client.Get(context.Background(), "zyTCAlFPjgYC", "")
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "zyTCAlFPjgYC", result.BookId)
	assert.Equal(t, "The Hobbit", result.Title)
	assert.Equal(t, []string{"J.R.R. Tolkien"}, result.Authors)
	assert.Equal(t, "9780547928227", result.Isbn)
	assert.Equal(t, "Fantasy", result.Genre)
}

func TestBookCatalogClient_Get_WithLanguage(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "pt-BR", r.Header.Get("Accept-Language"))
		resp := Book{BookId: "zyTCAlFPjgYC", Title: "O Hobbit"}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewBookCatalogClient(lambdaClient, ts.URL)

	result, err := client.Get(context.Background(), "zyTCAlFPjgYC", "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, "O Hobbit", result.Title)
}

func TestBookCatalogClient_Get_ErrorResponse(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte("not found"))
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewBookCatalogClient(lambdaClient, ts.URL)

	_, err := client.Get(context.Background(), "unknown-id", "")
	assert.Error(t, err)
}

func TestBookCatalogClient_Get_InvalidJSON(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{invalid json`))
	}))
	defer ts.Close()

	lambdaClient := sharedaws.NewLambdaClientWithHTTP(ts.Client(), false)
	client := NewBookCatalogClient(lambdaClient, ts.URL)

	_, err := client.Get(context.Background(), "zyTCAlFPjgYC", "")
	assert.Error(t, err)
}
