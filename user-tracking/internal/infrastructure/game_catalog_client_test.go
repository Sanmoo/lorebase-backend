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

func TestNewGameCatalogClient(t *testing.T) {
	assert.NotNil(t, NewGameCatalogClient(nil, ""))
}

func TestGameCatalogClient_MediaExists_GameType(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/validate", r.URL.Path)
		assert.Equal(t, "mediaId=42", r.URL.RawQuery)
		json.NewEncoder(w).Encode(map[string]any{"gameId": 42})
	}))
	defer ts.Close()
	c := &GameCatalogClient{lambdaClient: sharedaws.NewLambdaClientWithHTTP(ts.Client(), false), serviceURL: ts.URL}
	ok, err := c.MediaExists(context.Background(), valueobject.NewMediaId("42"), valueobject.MediaTypeGame)
	require.NoError(t, err)
	assert.True(t, ok)
}

func TestGameCatalogClient_MediaExists_NonGameType(t *testing.T) {
	ok, err := (&GameCatalogClient{}).MediaExists(context.Background(), valueobject.NewMediaId("42"), valueobject.MediaTypeSeries)
	require.NoError(t, err)
	assert.False(t, ok)
}

func TestGameCatalogClient_MediaExists_NotFoundAndInvalidJSON(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		body   string
	}{{"not found", http.StatusNotFound, `{"error":"not found"}`}, {"invalid json", http.StatusOK, `{`}} {
		t.Run(tc.name, func(t *testing.T) {
			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(tc.status); w.Write([]byte(tc.body)) }))
			defer ts.Close()
			c := &GameCatalogClient{lambdaClient: sharedaws.NewLambdaClientWithHTTP(ts.Client(), false), serviceURL: ts.URL}
			ok, err := c.MediaExists(context.Background(), valueobject.NewMediaId("42"), valueobject.MediaTypeGame)
			require.NoError(t, err)
			assert.False(t, ok)
		})
	}
}

func TestGameCatalogClient_MediaExists_NetworkError(t *testing.T) {
	c := &GameCatalogClient{lambdaClient: sharedaws.NewLambdaClientWithHTTP(&http.Client{}, false), serviceURL: "http://127.0.0.1:1"}
	_, err := c.MediaExists(context.Background(), valueobject.NewMediaId("42"), valueobject.MediaTypeGame)
	assert.Error(t, err)
}

func TestGameCatalogClient_GetMediaByIDs_Success(t *testing.T) {
	var gotAcceptLanguage string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/games", r.URL.Path)
		assert.Equal(t, "ids=1%2C2", r.URL.RawQuery)
		gotAcceptLanguage = r.Header.Get("Accept-Language")
		json.NewEncoder(w).Encode(map[string]any{"games": []map[string]any{{"gameId": 1, "title": "Game One", "coverUrl": "cover", "genres": []string{"RPG"}, "description": "Desc", "releaseDate": "2020-01-01"}, {"gameId": 2, "title": "Game Two", "overview": "Overview"}}})
	}))
	defer ts.Close()
	c := &GameCatalogClient{lambdaClient: sharedaws.NewLambdaClientWithHTTP(ts.Client(), false), serviceURL: ts.URL}
	result, err := c.GetMediaByIDs(context.Background(), []valueobject.MediaId{valueobject.NewMediaId("1"), valueobject.NewMediaId("2")}, valueobject.MediaTypeGame, "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, "pt-BR", gotAcceptLanguage)
	assert.Equal(t, "Game One", result["1"].Title)
	assert.Equal(t, "cover", result["1"].PosterPath)
	assert.Equal(t, "Desc", result["1"].Overview)
	assert.Equal(t, "Overview", result["2"].Overview)
}

func TestGameCatalogClient_GetMediaByIDs_EdgeCases(t *testing.T) {
	c := &GameCatalogClient{}
	result, err := c.GetMediaByIDs(context.Background(), nil, valueobject.MediaTypeGame, "")
	require.NoError(t, err)
	assert.Nil(t, result)
	result, err = c.GetMediaByIDs(context.Background(), []valueobject.MediaId{valueobject.NewMediaId("1")}, valueobject.MediaTypeMovie, "")
	require.NoError(t, err)
	assert.Empty(t, result)
	ids := make([]valueobject.MediaId, 201)
	for i := range ids {
		ids[i] = valueobject.NewMediaId("1")
	}
	_, err = c.GetMediaByIDs(context.Background(), ids, valueobject.MediaTypeGame, "")
	assert.Error(t, err)
}

func TestGameCatalogClient_GetMediaByIDs_Errors(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(`{`)) }))
	defer ts.Close()
	c := &GameCatalogClient{lambdaClient: sharedaws.NewLambdaClientWithHTTP(ts.Client(), false), serviceURL: ts.URL}
	_, err := c.GetMediaByIDs(context.Background(), []valueobject.MediaId{valueobject.NewMediaId("1")}, valueobject.MediaTypeGame, "")
	assert.Error(t, err)
	c = &GameCatalogClient{lambdaClient: sharedaws.NewLambdaClientWithHTTP(&http.Client{}, false), serviceURL: "http://127.0.0.1:1"}
	_, err = c.GetMediaByIDs(context.Background(), []valueobject.MediaId{valueobject.NewMediaId("1")}, valueobject.MediaTypeGame, "")
	assert.Error(t, err)
}
