package infrastructure

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	sharedaws "github.com/lorebase/lorebase-backend/shared/pkg/aws"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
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
