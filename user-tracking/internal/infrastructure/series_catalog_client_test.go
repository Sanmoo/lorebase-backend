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

func TestNewSeriesCatalogClient(t *testing.T) {
	c := NewSeriesCatalogClient(nil, "")
	assert.NotNil(t, c)
}

func TestSeriesCatalogClient_MediaExists_SeriesType(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"seriesId": "s-1", "title": "Test"})
	}))
	defer ts.Close()

	c := &SeriesCatalogClient{lambdaClient: sharedaws.NewLambdaClientWithHTTP(ts.Client(), false), serviceURL: ts.URL}

	ok, err := c.MediaExists(context.Background(), valueobject.NewMediaId("s-1"), valueobject.MediaTypeSeries)
	require.NoError(t, err)
	assert.True(t, ok)
}

func TestSeriesCatalogClient_MediaExists_MovieType(t *testing.T) {
	c := &SeriesCatalogClient{}
	ok, err := c.MediaExists(context.Background(), valueobject.NewMediaId("m-1"), valueobject.MediaTypeMovie)
	require.NoError(t, err)
	assert.False(t, ok)
}

func TestSeriesCatalogClient_MediaExists_NotFound(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"error": "not found"})
	}))
	defer ts.Close()

	c := &SeriesCatalogClient{lambdaClient: sharedaws.NewLambdaClientWithHTTP(ts.Client(), false), serviceURL: ts.URL}

	ok, err := c.MediaExists(context.Background(), valueobject.NewMediaId("s-1"), valueobject.MediaTypeSeries)
	require.NoError(t, err)
	assert.False(t, ok)
}

func TestSeriesCatalogClient_MediaExists_NetworkError(t *testing.T) {
	c := &SeriesCatalogClient{
		lambdaClient: sharedaws.NewLambdaClientWithHTTP(&http.Client{}, false),
		serviceURL:   "http://127.0.0.1:1",
	}

	_, err := c.MediaExists(context.Background(), valueobject.NewMediaId("s-1"), valueobject.MediaTypeSeries)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "validate series exists")
}

func TestSeriesCatalogClient_MediaExists_InvalidJSON(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{invalid json}`))
	}))
	defer ts.Close()

	c := &SeriesCatalogClient{lambdaClient: sharedaws.NewLambdaClientWithHTTP(ts.Client(), false), serviceURL: ts.URL}

	ok, err := c.MediaExists(context.Background(), valueobject.NewMediaId("s-1"), valueobject.MediaTypeSeries)
	require.NoError(t, err)
	assert.False(t, ok)
}

func TestSeriesCatalogClient_GetMediaByIDs_Success(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/series", r.URL.Path)
		assert.Equal(t, "ids=1%2C2", r.URL.RawQuery)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(struct {
			Series []ports.CatalogDTO `json:"series"`
		}{
			Series: []ports.CatalogDTO{
				{TmdbID: 1, Title: "Series One"},
				{TmdbID: 2, Title: "Series Two"},
			},
		})
	}))
	defer ts.Close()

	c := &SeriesCatalogClient{lambdaClient: sharedaws.NewLambdaClientWithHTTP(ts.Client(), false), serviceURL: ts.URL}

	ids := []valueobject.MediaId{valueobject.NewMediaId("1"), valueobject.NewMediaId("2")}
	result, err := c.GetMediaByIDs(context.Background(), ids, valueobject.MediaTypeSeries, "")
	require.NoError(t, err)
	assert.Len(t, result, 2)
	assert.Equal(t, "Series One", result["1"].Title)
}

func TestSeriesCatalogClient_GetMediaByIDs_WithLocale(t *testing.T) {
	var gotAcceptLanguage string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAcceptLanguage = r.Header.Get("Accept-Language")
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(struct {
			Series []ports.CatalogDTO `json:"series"`
		}{
			Series: []ports.CatalogDTO{
				{TmdbID: 1, Title: "Série Um"},
			},
		})
	}))
	defer ts.Close()

	c := &SeriesCatalogClient{lambdaClient: sharedaws.NewLambdaClientWithHTTP(ts.Client(), false), serviceURL: ts.URL}

	ids := []valueobject.MediaId{valueobject.NewMediaId("1")}
	result, err := c.GetMediaByIDs(context.Background(), ids, valueobject.MediaTypeSeries, "pt-BR")
	require.NoError(t, err)
	assert.Len(t, result, 1)
	assert.Equal(t, "pt-BR", gotAcceptLanguage)
}

func TestSeriesCatalogClient_GetMediaByIDs_EmptyLocale(t *testing.T) {
	var gotAcceptLanguage string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAcceptLanguage = r.Header.Get("Accept-Language")
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(struct {
			Series []ports.CatalogDTO `json:"series"`
		}{Series: []ports.CatalogDTO{}})
	}))
	defer ts.Close()

	c := &SeriesCatalogClient{lambdaClient: sharedaws.NewLambdaClientWithHTTP(ts.Client(), false), serviceURL: ts.URL}
	ids := []valueobject.MediaId{valueobject.NewMediaId("1")}
	_, err := c.GetMediaByIDs(context.Background(), ids, valueobject.MediaTypeSeries, "")
	require.NoError(t, err)
	assert.Empty(t, gotAcceptLanguage)
}

func TestSeriesCatalogClient_GetMediaByIDs_Empty(t *testing.T) {
	c := &SeriesCatalogClient{}
	result, err := c.GetMediaByIDs(context.Background(), []valueobject.MediaId{}, valueobject.MediaTypeSeries, "")
	require.NoError(t, err)
	assert.Nil(t, result)
}

func TestSeriesCatalogClient_GetMediaByIDs_WrongType(t *testing.T) {
	c := &SeriesCatalogClient{}
	ids := []valueobject.MediaId{valueobject.NewMediaId("1")}
	result, err := c.GetMediaByIDs(context.Background(), ids, valueobject.MediaTypeMovie, "")
	require.NoError(t, err)
	assert.Empty(t, result)
}

func TestSeriesCatalogClient_GetMediaByIDs_TooMany(t *testing.T) {
	c := &SeriesCatalogClient{}
	ids := make([]valueobject.MediaId, 201)
	for i := range ids {
		ids[i] = valueobject.NewMediaId(string(rune(i)))
	}
	_, err := c.GetMediaByIDs(context.Background(), ids, valueobject.MediaTypeSeries, "")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "too many ids")
}

func TestSeriesCatalogClient_GetMediaByIDs_UnmarshalError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{invalid json}`))
	}))
	defer ts.Close()

	c := &SeriesCatalogClient{lambdaClient: sharedaws.NewLambdaClientWithHTTP(ts.Client(), false), serviceURL: ts.URL}
	ids := []valueobject.MediaId{valueobject.NewMediaId("1")}
	_, err := c.GetMediaByIDs(context.Background(), ids, valueobject.MediaTypeSeries, "")
	assert.Error(t, err)
}

func TestSeriesCatalogClient_GetMediaByIDs_Error(t *testing.T) {
	c := &SeriesCatalogClient{
		lambdaClient: sharedaws.NewLambdaClientWithHTTP(&http.Client{}, false),
		serviceURL:   "http://127.0.0.1:1",
	}
	ids := []valueobject.MediaId{valueobject.NewMediaId("1")}
	_, err := c.GetMediaByIDs(context.Background(), ids, valueobject.MediaTypeSeries, "")
	assert.Error(t, err)
}
