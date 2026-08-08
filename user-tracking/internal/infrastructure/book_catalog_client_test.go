package infrastructure

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	sharedaws "github.com/lorebase/lorebase-backend/shared/pkg/aws"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/ports"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewBookCatalogClient(t *testing.T) {
	assert.NotNil(t, NewBookCatalogClient(nil, ""))
}

func TestBookCatalogClient_MediaExists_BookType(t *testing.T) {
	for _, tc := range []struct {
		name string
		body string
		want bool
	}{
		{"exists true", `{"exists":true}`, true},
		{"exists false", `{"exists":false}`, false},
		{"malformed json", `{`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "/validate", r.URL.Path)
				assert.Equal(t, "mediaId=book-1", r.URL.RawQuery)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer ts.Close()
			c := &BookCatalogClient{lambdaClient: sharedaws.NewLambdaClientWithHTTP(ts.Client(), false), serviceURL: ts.URL}
			ok, err := c.MediaExists(context.Background(), valueobject.NewMediaId("book-1"), valueobject.MediaTypeBook)
			require.NoError(t, err)
			assert.Equal(t, tc.want, ok)
		})
	}
}

func TestBookCatalogClient_MediaExists_NonBookType(t *testing.T) {
	ok, err := (&BookCatalogClient{}).MediaExists(context.Background(), valueobject.NewMediaId("book-1"), valueobject.MediaTypeSeries)
	require.NoError(t, err)
	assert.False(t, ok)
}

func TestBookCatalogClient_MediaExists_NotFoundAndInvalidJSON(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		body   string
	}{{"not found", http.StatusNotFound, `{"error":"not found"}`}, {"invalid json", http.StatusOK, `{`}} {
		t.Run(tc.name, func(t *testing.T) {
			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(tc.status); w.Write([]byte(tc.body)) }))
			defer ts.Close()
			c := &BookCatalogClient{lambdaClient: sharedaws.NewLambdaClientWithHTTP(ts.Client(), false), serviceURL: ts.URL}
			ok, err := c.MediaExists(context.Background(), valueobject.NewMediaId("book-1"), valueobject.MediaTypeBook)
			require.NoError(t, err)
			assert.False(t, ok)
		})
	}
}

func TestBookCatalogClient_MediaExists_NetworkError(t *testing.T) {
	c := &BookCatalogClient{lambdaClient: sharedaws.NewLambdaClientWithHTTP(&http.Client{}, false), serviceURL: "http://127.0.0.1:1"}
	_, err := c.MediaExists(context.Background(), valueobject.NewMediaId("book-1"), valueobject.MediaTypeBook)
	assert.Error(t, err)
}

func TestBookCatalogClient_GetMediaByIDs_Success(t *testing.T) {
	var gotAcceptLanguage string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/books", r.URL.Path)
		assert.Equal(t, "ids=book-1%2Cbook-2", r.URL.RawQuery)
		gotAcceptLanguage = r.Header.Get("Accept-Language")
		json.NewEncoder(w).Encode(map[string]any{"books": []map[string]any{
			{"bookId": "book-1", "title": "Book One", "description": "Description one", "genre": "Fiction", "coverUrl": "cover", "publishedDate": "2020-01-01"},
			{"bookId": "book-2", "title": "Book Two", "description": "Description two"},
		}})
	}))
	defer ts.Close()
	c := &BookCatalogClient{lambdaClient: sharedaws.NewLambdaClientWithHTTP(ts.Client(), false), serviceURL: ts.URL}
	result, err := c.GetMediaByIDs(context.Background(), []valueobject.MediaId{valueobject.NewMediaId("book-1"), valueobject.NewMediaId("book-2")}, valueobject.MediaTypeBook, "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, "pt-BR", gotAcceptLanguage)
	assert.Equal(t, ports.CatalogDTO{MediaId: "book-1", Title: "Book One", PosterPath: "cover", Genres: []string{"Fiction"}, Overview: "Description one", ReleaseDate: "2020-01-01"}, result["book-1"])
	assert.Equal(t, ports.CatalogDTO{MediaId: "book-2", Title: "Book Two", Overview: "Description two"}, result["book-2"])
}

func TestBookCatalogClient_GetMediaByIDs_EdgeCases(t *testing.T) {
	c := &BookCatalogClient{}
	result, err := c.GetMediaByIDs(context.Background(), nil, valueobject.MediaTypeBook, "")
	require.NoError(t, err)
	assert.Nil(t, result)
	result, err = c.GetMediaByIDs(context.Background(), []valueobject.MediaId{valueobject.NewMediaId("1")}, valueobject.MediaTypeMovie, "")
	require.NoError(t, err)
	assert.Empty(t, result)
	ids := make([]valueobject.MediaId, 201)
	for i := range ids {
		ids[i] = valueobject.NewMediaId("1")
	}
	_, err = c.GetMediaByIDs(context.Background(), ids, valueobject.MediaTypeBook, "")
	assert.Error(t, err)
}

func TestBookCatalogClient_GetMediaByIDs_Errors(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(`{`)) }))
	defer ts.Close()
	c := &BookCatalogClient{lambdaClient: sharedaws.NewLambdaClientWithHTTP(ts.Client(), false), serviceURL: ts.URL}
	_, err := c.GetMediaByIDs(context.Background(), []valueobject.MediaId{valueobject.NewMediaId("1")}, valueobject.MediaTypeBook, "")
	assert.Error(t, err)
	c = &BookCatalogClient{lambdaClient: sharedaws.NewLambdaClientWithHTTP(&http.Client{}, false), serviceURL: "http://127.0.0.1:1"}
	_, err = c.GetMediaByIDs(context.Background(), []valueobject.MediaId{valueobject.NewMediaId("1")}, valueobject.MediaTypeBook, "")
	assert.Error(t, err)
}
