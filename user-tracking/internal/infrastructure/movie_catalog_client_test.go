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

func TestNewMovieCatalogClient(t *testing.T) {
	c := NewMovieCatalogClient(nil, "")
	assert.NotNil(t, c)
}

func TestMovieCatalogClient_MediaExists_MovieType(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/validate", r.URL.Path)
		assert.Equal(t, "mediaId=m-1", r.URL.RawQuery)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"movieId": "m-1", "title": "Test"})
	}))
	defer ts.Close()

	c := &MovieCatalogClient{lambdaClient: sharedaws.NewLambdaClientWithHTTP(ts.Client(), false), serviceURL: ts.URL}

	ok, err := c.MediaExists(context.Background(), valueobject.NewMediaId("m-1"), valueobject.MediaTypeMovie)
	require.NoError(t, err)
	assert.True(t, ok)
}

func TestMovieCatalogClient_MediaExists_SeriesType(t *testing.T) {
	c := &MovieCatalogClient{}
	ok, err := c.MediaExists(context.Background(), valueobject.NewMediaId("s-1"), valueobject.MediaTypeSeries)
	require.NoError(t, err)
	assert.False(t, ok)
}

func TestMovieCatalogClient_MediaExists_NotFound(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"error": "not found"})
	}))
	defer ts.Close()

	c := &MovieCatalogClient{lambdaClient: sharedaws.NewLambdaClientWithHTTP(ts.Client(), false), serviceURL: ts.URL}

	ok, err := c.MediaExists(context.Background(), valueobject.NewMediaId("m-1"), valueobject.MediaTypeMovie)
	require.NoError(t, err)
	assert.False(t, ok)
}

func TestMovieCatalogClient_MediaExists_NetworkError(t *testing.T) {
	c := &MovieCatalogClient{
		lambdaClient: sharedaws.NewLambdaClientWithHTTP(&http.Client{}, false),
		serviceURL:   "http://127.0.0.1:1",
	}

	_, err := c.MediaExists(context.Background(), valueobject.NewMediaId("m-1"), valueobject.MediaTypeMovie)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "validate movie exists")
}

func TestMovieCatalogClient_MediaExists_InvalidJSON(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{invalid json}`))
	}))
	defer ts.Close()

	c := &MovieCatalogClient{lambdaClient: sharedaws.NewLambdaClientWithHTTP(ts.Client(), false), serviceURL: ts.URL}

	ok, err := c.MediaExists(context.Background(), valueobject.NewMediaId("m-1"), valueobject.MediaTypeMovie)
	require.NoError(t, err)
	assert.False(t, ok)
}

func TestMovieCatalogClient_GetMediaByIDs_Success(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/series", r.URL.Path)
		assert.Equal(t, "ids=1%2C2", r.URL.RawQuery)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(struct {
			Movies []ports.CatalogDTO `json:"movies"`
		}{
			Movies: []ports.CatalogDTO{
				{TmdbID: 1, Title: "Movie One"},
				{TmdbID: 2, Title: "Movie Two"},
			},
		})
	}))
	defer ts.Close()

	c := &MovieCatalogClient{lambdaClient: sharedaws.NewLambdaClientWithHTTP(ts.Client(), false), serviceURL: ts.URL}

	ids := []valueobject.MediaId{valueobject.NewMediaId("1"), valueobject.NewMediaId("2")}
	result, err := c.GetMediaByIDs(context.Background(), ids, valueobject.MediaTypeMovie, "")
	require.NoError(t, err)
	assert.Len(t, result, 2)
	assert.Equal(t, "Movie One", result["1"].Title)
}

func TestMovieCatalogClient_GetMediaByIDs_WithLocale(t *testing.T) {
	var gotAcceptLanguage string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAcceptLanguage = r.Header.Get("Accept-Language")
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(struct {
			Movies []ports.CatalogDTO `json:"movies"`
		}{
			Movies: []ports.CatalogDTO{
				{TmdbID: 1, Title: "Filme Um"},
			},
		})
	}))
	defer ts.Close()

	c := &MovieCatalogClient{lambdaClient: sharedaws.NewLambdaClientWithHTTP(ts.Client(), false), serviceURL: ts.URL}

	ids := []valueobject.MediaId{valueobject.NewMediaId("1")}
	result, err := c.GetMediaByIDs(context.Background(), ids, valueobject.MediaTypeMovie, "pt-BR")
	require.NoError(t, err)
	assert.Len(t, result, 1)
	assert.Equal(t, "pt-BR", gotAcceptLanguage)
}

func TestMovieCatalogClient_GetMediaByIDs_EmptyLocale(t *testing.T) {
	var gotAcceptLanguage string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAcceptLanguage = r.Header.Get("Accept-Language")
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(struct {
			Movies []ports.CatalogDTO `json:"movies"`
		}{Movies: []ports.CatalogDTO{}})
	}))
	defer ts.Close()

	c := &MovieCatalogClient{lambdaClient: sharedaws.NewLambdaClientWithHTTP(ts.Client(), false), serviceURL: ts.URL}
	ids := []valueobject.MediaId{valueobject.NewMediaId("1")}
	_, err := c.GetMediaByIDs(context.Background(), ids, valueobject.MediaTypeMovie, "")
	require.NoError(t, err)
	assert.Empty(t, gotAcceptLanguage)
}

func TestMovieCatalogClient_GetMediaByIDs_Empty(t *testing.T) {
	c := &MovieCatalogClient{}
	result, err := c.GetMediaByIDs(context.Background(), []valueobject.MediaId{}, valueobject.MediaTypeMovie, "")
	require.NoError(t, err)
	assert.Nil(t, result)
}

func TestMovieCatalogClient_GetMediaByIDs_WrongType(t *testing.T) {
	c := &MovieCatalogClient{}
	ids := []valueobject.MediaId{valueobject.NewMediaId("1")}
	result, err := c.GetMediaByIDs(context.Background(), ids, valueobject.MediaTypeSeries, "")
	require.NoError(t, err)
	assert.Empty(t, result)
}

func TestMovieCatalogClient_GetMediaByIDs_TooMany(t *testing.T) {
	c := &MovieCatalogClient{}
	ids := make([]valueobject.MediaId, 201)
	for i := range ids {
		ids[i] = valueobject.NewMediaId(string(rune(i)))
	}
	_, err := c.GetMediaByIDs(context.Background(), ids, valueobject.MediaTypeMovie, "")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "too many ids")
}

func TestMovieCatalogClient_GetMediaByIDs_UnmarshalError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{invalid json}`))
	}))
	defer ts.Close()

	c := &MovieCatalogClient{lambdaClient: sharedaws.NewLambdaClientWithHTTP(ts.Client(), false), serviceURL: ts.URL}
	ids := []valueobject.MediaId{valueobject.NewMediaId("1")}
	_, err := c.GetMediaByIDs(context.Background(), ids, valueobject.MediaTypeMovie, "")
	assert.Error(t, err)
}

func TestMovieCatalogClient_GetMediaByIDs_Error(t *testing.T) {
	c := &MovieCatalogClient{
		lambdaClient: sharedaws.NewLambdaClientWithHTTP(&http.Client{}, false),
		serviceURL:   "http://127.0.0.1:1",
	}
	ids := []valueobject.MediaId{valueobject.NewMediaId("1")}
	_, err := c.GetMediaByIDs(context.Background(), ids, valueobject.MediaTypeMovie, "")
	assert.Error(t, err)
}
