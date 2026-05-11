package infrastructure

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	sharedaws "github.com/lorebase/lorebase-backend/shared/pkg/aws"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/ports"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewSeriesCatalogClient_EnvMissing(t *testing.T) {
	t.Setenv("SERIES_CATALOG_URL", "")
	_, err := NewSeriesCatalogClient()
	assert.Error(t, err)
}

func TestNewSeriesCatalogClient_Success(t *testing.T) {
	t.Setenv("SERIES_CATALOG_URL", "http://localhost:8080")
	client, err := NewSeriesCatalogClient()
	require.NoError(t, err)
	assert.NotNil(t, client)
}

func TestSeriesCatalogClient_ValidateSeries_Exists(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(SeriesResponse{SeriesID: "s-1", Title: "Test"})
	}))
	defer ts.Close()

	c := &SeriesCatalogClient{lambdaClient: sharedaws.NewLambdaClientWithHTTP(ts.Client(), false), serviceURL: ts.URL}

	ok, err := c.ValidateSeries(context.Background(), "s-1")
	require.NoError(t, err)
	assert.True(t, ok)
}

func TestSeriesCatalogClient_ValidateSeries_EmptyID(t *testing.T) {
	c := &SeriesCatalogClient{}
	_, err := c.ValidateSeries(context.Background(), "")
	assert.Error(t, err)
}

func TestSeriesCatalogClient_SeriesExists(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(SeriesResponse{SeriesID: "s-1", Title: "Test"})
	}))
	defer ts.Close()

	c := &SeriesCatalogClient{lambdaClient: sharedaws.NewLambdaClientWithHTTP(ts.Client(), false), serviceURL: ts.URL}

	ok, err := c.SeriesExists(context.Background(), valueobject.NewSeriesId("s-1"))
	require.NoError(t, err)
	assert.True(t, ok)
}

func TestSeriesCatalogClient_ValidateSeries_NotFound(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"error": "not found"})
	}))
	defer ts.Close()

	c := &SeriesCatalogClient{lambdaClient: sharedaws.NewLambdaClientWithHTTP(ts.Client(), false), serviceURL: ts.URL}

	ok, err := c.ValidateSeries(context.Background(), "s-1")
	require.NoError(t, err)
	assert.False(t, ok)
}

func TestSeriesCatalogClient_ValidateSeries_NetworkError(t *testing.T) {
	c := &SeriesCatalogClient{
		lambdaClient: sharedaws.NewLambdaClientWithHTTP(&http.Client{}, false),
		serviceURL:   "http://127.0.0.1:1",
	}

	_, err := c.ValidateSeries(context.Background(), "s-1")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to validate series")
}

func TestSeriesCatalogClient_ValidateSeries_InvalidJSON(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{invalid json}`))
	}))
	defer ts.Close()

	c := &SeriesCatalogClient{lambdaClient: sharedaws.NewLambdaClientWithHTTP(ts.Client(), false), serviceURL: ts.URL}

	ok, err := c.ValidateSeries(context.Background(), "s-1")
	require.NoError(t, err)
	assert.True(t, ok)
}

func TestNewSeriesCatalogClient_AwsConfigFails(t *testing.T) {
	t.Setenv("SERIES_CATALOG_URL", "http://localhost:8080")
	t.Setenv("AWS_EC2_METADATA_DISABLED", "true")
	t.Setenv("AWS_CONFIG_FILE", "/dev/null/nonexistent")
	t.Setenv("AWS_PROFILE", "nonexistent-profile-xyz")
	_, err := NewSeriesCatalogClient()
	assert.Error(t, err)
}

func TestSeriesCatalogClient_GetSeriesByIDs_Success(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/series", r.URL.Path)
		assert.Equal(t, "ids=1%2C2", r.URL.RawQuery)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(batchSeriesResponse{
			Series: []ports.SeriesDTO{
				{TmdbID: 1, Title: "Series One"},
				{TmdbID: 2, Title: "Series Two"},
			},
		})
	}))
	defer ts.Close()

	c := &SeriesCatalogClient{lambdaClient: sharedaws.NewLambdaClientWithHTTP(ts.Client(), false), serviceURL: ts.URL}

	ids := []valueobject.SeriesId{valueobject.NewSeriesId("1"), valueobject.NewSeriesId("2")}
	result, err := c.GetSeriesByIDs(context.Background(), ids, "")
	require.NoError(t, err)
	assert.Len(t, result, 2)
	assert.Equal(t, "Series One", result[0].Title)
}

func TestSeriesCatalogClient_GetSeriesByIDs_WithLocale(t *testing.T) {
	var gotAcceptLanguage string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAcceptLanguage = r.Header.Get("Accept-Language")
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(batchSeriesResponse{
			Series: []ports.SeriesDTO{
				{TmdbID: 1, Title: "Série Um"},
			},
		})
	}))
	defer ts.Close()

	c := &SeriesCatalogClient{lambdaClient: sharedaws.NewLambdaClientWithHTTP(ts.Client(), false), serviceURL: ts.URL}

	ids := []valueobject.SeriesId{valueobject.NewSeriesId("1")}
	result, err := c.GetSeriesByIDs(context.Background(), ids, "pt-BR")
	require.NoError(t, err)
	assert.Len(t, result, 1)
	assert.Equal(t, "pt-BR", gotAcceptLanguage)
}

func TestSeriesCatalogClient_GetSeriesByIDs_EmptyLocale(t *testing.T) {
	var gotAcceptLanguage string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAcceptLanguage = r.Header.Get("Accept-Language")
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(batchSeriesResponse{Series: []ports.SeriesDTO{}})
	}))
	defer ts.Close()

	c := &SeriesCatalogClient{lambdaClient: sharedaws.NewLambdaClientWithHTTP(ts.Client(), false), serviceURL: ts.URL}
	ids := []valueobject.SeriesId{valueobject.NewSeriesId("1")}
	_, err := c.GetSeriesByIDs(context.Background(), ids, "")
	require.NoError(t, err)
	assert.Empty(t, gotAcceptLanguage)
}

func TestSeriesCatalogClient_GetSeriesByIDs_Empty(t *testing.T) {
	c := &SeriesCatalogClient{}
	result, err := c.GetSeriesByIDs(context.Background(), []valueobject.SeriesId{}, "")
	require.NoError(t, err)
	assert.Nil(t, result)
}

func TestSeriesCatalogClient_GetSeriesByIDs_TooMany(t *testing.T) {
	c := &SeriesCatalogClient{}
	ids := make([]valueobject.SeriesId, 201)
	for i := range ids {
		ids[i] = valueobject.NewSeriesId(strconv.Itoa(i))
	}
	_, err := c.GetSeriesByIDs(context.Background(), ids, "")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "too many ids")
}

func TestSeriesCatalogClient_GetSeriesByIDs_UnmarshalError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{invalid json}`))
	}))
	defer ts.Close()

	c := &SeriesCatalogClient{lambdaClient: sharedaws.NewLambdaClientWithHTTP(ts.Client(), false), serviceURL: ts.URL}
	ids := []valueobject.SeriesId{valueobject.NewSeriesId("1")}
	_, err := c.GetSeriesByIDs(context.Background(), ids, "")
	assert.Error(t, err)
}

func TestSeriesCatalogClient_GetSeriesByIDs_Error(t *testing.T) {
	c := &SeriesCatalogClient{
		lambdaClient: sharedaws.NewLambdaClientWithHTTP(&http.Client{}, false),
		serviceURL:   "http://127.0.0.1:1",
	}
	ids := []valueobject.SeriesId{valueobject.NewSeriesId("1")}
	_, err := c.GetSeriesByIDs(context.Background(), ids, "")
	assert.Error(t, err)
}
