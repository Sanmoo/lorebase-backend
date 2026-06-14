package dto

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/lorebase/lorebase-backend/game-catalog/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestDomainGame(t *testing.T) *domain.Game {
	t.Helper()
	g, err := domain.NewGame(
		domain.NewGameId("1020"),
		"Example Game",
		"summary text",
		"RPG",
		"https://example.com/cover.jpg",
		"2026-01-01",
		[]string{"PC", "PS5"},
		"Dev Studio",
		"Pub Co",
		"Example Franchise",
		[]string{"Single player", "Co-op"},
		"1020",
	)
	require.NoError(t, err)
	g.LastUpdated = time.Now().UTC()
	return g
}

func TestFromDomain_NilGame(t *testing.T) {
	assert.Nil(t, FromDomain(nil))
}

func TestFromDomain_FullData(t *testing.T) {
	g := newTestDomainGame(t)
	resp := FromDomain(g)

	require.NotNil(t, resp)
	assert.Equal(t, "1020", resp.GameId)
	assert.Equal(t, "Example Game", resp.Title)
	assert.Equal(t, "summary text", resp.Summary)
	assert.Equal(t, "RPG", resp.Genre)
	assert.Equal(t, "https://example.com/cover.jpg", resp.CoverUrl)
	assert.Equal(t, "2026-01-01", resp.ReleaseDate)
	assert.Equal(t, []string{"PC", "PS5"}, resp.Platforms)
	assert.Equal(t, "Dev Studio", resp.Developer)
	assert.Equal(t, "Pub Co", resp.Publisher)
	assert.Equal(t, "Example Franchise", resp.Franchise)
	assert.Equal(t, []string{"Single player", "Co-op"}, resp.GameModes)
}

func TestFromDomain_DefensivelyCopiesPlatforms(t *testing.T) {
	g := newTestDomainGame(t)
	resp := FromDomain(g)
	require.NotNil(t, resp)
	resp.Platforms[0] = "Mutated"

	assert.Equal(t, "PC", g.Platforms[0])
	assert.Equal(t, "Mutated", resp.Platforms[0])
}

func TestFromDomain_DefensivelyCopiesGameModes(t *testing.T) {
	g := newTestDomainGame(t)
	resp := FromDomain(g)
	require.NotNil(t, resp)
	resp.GameModes[0] = "Mutated"

	assert.Equal(t, "Single player", g.GameModes[0])
	assert.Equal(t, "Mutated", resp.GameModes[0])
}

func TestFromDomain_NilSlicesBecomeEmpty(t *testing.T) {
	g, err := domain.NewGame(
		domain.NewGameId("1"),
		"Empty",
		"summary",
		"RPG",
		"cover",
		"2026-01-01",
		nil,
		"Dev",
		"Pub",
		"Franchise",
		nil,
		"1",
	)
	require.NoError(t, err)

	resp := FromDomain(g)
	require.NotNil(t, resp)
	assert.Empty(t, resp.Platforms)
	assert.Empty(t, resp.GameModes)
}

func TestSearchResponse_JSONShape(t *testing.T) {
	sr := SearchResponse{
		Items: []GameResponse{
			{GameId: "1", Title: "Game One"},
			{GameId: "2", Title: "Game Two"},
		},
		Query: "zelda",
		Count: 2,
		Page:  1,
		Limit: 20,
	}

	raw, err := json.Marshal(sr)
	require.NoError(t, err)

	var decoded map[string]any
	require.NoError(t, json.Unmarshal(raw, &decoded))

	assert.EqualValues(t, "zelda", decoded["query"])
	assert.EqualValues(t, 2, decoded["count"])
	assert.EqualValues(t, 1, decoded["page"])
	assert.EqualValues(t, 20, decoded["limit"])

	items, ok := decoded["items"].([]any)
	require.True(t, ok)
	assert.Len(t, items, 2)
}

func TestGameBatchResponse_JSONShape(t *testing.T) {
	br := GameBatchResponse{
		Games: []GameResponse{
			{GameId: "1", Title: "One"},
		},
	}

	raw, err := json.Marshal(br)
	require.NoError(t, err)

	var decoded map[string]any
	require.NoError(t, json.Unmarshal(raw, &decoded))

	games, ok := decoded["games"].([]any)
	require.True(t, ok)
	assert.Len(t, games, 1)
}

func TestValidateResponse_JSONShape(t *testing.T) {
	vr := ValidateResponse{Exists: true}
	raw, err := json.Marshal(vr)
	require.NoError(t, err)
	assert.JSONEq(t, `{"exists":true}`, string(raw))
}

func TestGameResponse_OmitsEmptySlicesAndStrings(t *testing.T) {
	gr := GameResponse{GameId: "1", Title: "X"}
	raw, err := json.Marshal(gr)
	require.NoError(t, err)

	decoded := map[string]any{}
	require.NoError(t, json.Unmarshal(raw, &decoded))
	_, hasPlatforms := decoded["platforms"]
	_, hasGameModes := decoded["gameModes"]
	_, hasSummary := decoded["summary"]
	_, hasGenre := decoded["genre"]
	assert.False(t, hasPlatforms)
	assert.False(t, hasGameModes)
	assert.False(t, hasSummary)
	assert.False(t, hasGenre)
}
