package domain

import (
	"testing"
	"time"

	"github.com/lorebase/lorebase-backend/shared/pkg/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewGame_Success(t *testing.T) {
	g, err := NewGame(
		NewGameId("1020"),
		"Example",
		"summary",
		"RPG",
		"cover",
		"2026-01-01",
		[]string{"PC", "Switch"},
		"Dev",
		"Pub",
		"Franchise",
		[]string{"Single player"},
		"1020",
	)
	require.NoError(t, err)
	require.NotNil(t, g)
	assert.Equal(t, NewGameId("1020"), g.GameId)
	assert.Equal(t, "Example", g.Title)
	assert.Equal(t, "summary", g.Summary)
	assert.Equal(t, "RPG", g.Genre)
	assert.Equal(t, "cover", g.CoverUrl)
	assert.Equal(t, "2026-01-01", g.ReleaseDate)
	assert.Equal(t, []string{"PC", "Switch"}, g.Platforms)
	assert.Equal(t, "Dev", g.Developer)
	assert.Equal(t, "Pub", g.Publisher)
	assert.Equal(t, "Franchise", g.Franchise)
	assert.Equal(t, []string{"Single player"}, g.GameModes)
	assert.Equal(t, "1020", g.IgdbId)
	assert.WithinDuration(t, time.Now().UTC(), g.LastUpdated, time.Second)
}

func TestNewGame_EmptyGameId(t *testing.T) {
	_, err := NewGame(
		NewGameId("   "),
		"Example",
		"summary",
		"RPG",
		"cover",
		"2026-01-01",
		[]string{"PC"},
		"Dev",
		"Pub",
		"Franchise",
		[]string{"Single player"},
		"1020",
	)
	require.Error(t, err)
	var de *errors.DomainError
	require.ErrorAs(t, err, &de)
	assert.Equal(t, "VALIDATION_ERROR", de.Code)
	assert.Contains(t, de.Message, "gameId")
	assert.Contains(t, de.Message, "cannot be empty")
}

func TestNewGame_EmptyTitle(t *testing.T) {
	_, err := NewGame(
		NewGameId("1020"),
		"",
		"summary",
		"RPG",
		"cover",
		"2026-01-01",
		[]string{"PC"},
		"Dev",
		"Pub",
		"Franchise",
		[]string{"Single player"},
		"1020",
	)
	require.Error(t, err)
	var de *errors.DomainError
	require.ErrorAs(t, err, &de)
	assert.Equal(t, "VALIDATION_ERROR", de.Code)
	assert.Contains(t, de.Message, "title")
	assert.Contains(t, de.Message, "cannot be empty")
}

func TestNewGame_DefensivelyCopiesSlices(t *testing.T) {
	platforms := []string{"PC"}
	modes := []string{"Co-op"}

	g, err := NewGame(
		NewGameId("1020"),
		"Example",
		"summary",
		"RPG",
		"cover",
		"2026-01-01",
		platforms,
		"Dev",
		"Pub",
		"Franchise",
		modes,
		"1020",
	)
	require.NoError(t, err)

	platforms[0] = "Mutated"
	modes[0] = "Mutated"

	assert.Equal(t, []string{"PC"}, g.Platforms)
	assert.Equal(t, []string{"Co-op"}, g.GameModes)
}

func TestNewGame_DefensivelyCopiesNilSlices(t *testing.T) {
	g, err := NewGame(
		NewGameId("1020"),
		"Example",
		"summary",
		"RPG",
		"cover",
		"2026-01-01",
		nil,
		"Dev",
		"Pub",
		"Franchise",
		nil,
		"1020",
	)
	require.NoError(t, err)
	assert.Empty(t, g.Platforms)
	assert.Empty(t, g.GameModes)
}

func TestGame_UpdateMetadata_Success(t *testing.T) {
	g, err := NewGame(
		NewGameId("1020"),
		"Old Title",
		"old summary",
		"Old Genre",
		"old cover",
		"2020-01-01",
		[]string{"PC"},
		"Old Dev",
		"Old Pub",
		"Old Franchise",
		[]string{"Single player"},
		"1020",
	)
	require.NoError(t, err)
	previous := g.LastUpdated
	time.Sleep(time.Millisecond)

	err = g.UpdateMetadata(
		"New Title",
		"new summary",
		"New Genre",
		"new cover",
		"2026-01-01",
		[]string{"PS5"},
		"New Dev",
		"New Pub",
		"New Franchise",
		[]string{"Multiplayer"},
	)
	require.NoError(t, err)
	assert.Equal(t, "New Title", g.Title)
	assert.Equal(t, "new summary", g.Summary)
	assert.Equal(t, "New Genre", g.Genre)
	assert.Equal(t, "new cover", g.CoverUrl)
	assert.Equal(t, "2026-01-01", g.ReleaseDate)
	assert.Equal(t, []string{"PS5"}, g.Platforms)
	assert.Equal(t, "New Dev", g.Developer)
	assert.Equal(t, "New Pub", g.Publisher)
	assert.Equal(t, "New Franchise", g.Franchise)
	assert.Equal(t, []string{"Multiplayer"}, g.GameModes)
	assert.True(t, g.LastUpdated.After(previous))
}

func TestGame_UpdateMetadata_EmptyTitle(t *testing.T) {
	g, err := NewGame(
		NewGameId("1020"),
		"Example",
		"summary",
		"RPG",
		"cover",
		"2026-01-01",
		[]string{"PC"},
		"Dev",
		"Pub",
		"Franchise",
		[]string{"Single player"},
		"1020",
	)
	require.NoError(t, err)

	err = g.UpdateMetadata(
		"",
		"summary",
		"RPG",
		"cover",
		"2026-01-01",
		[]string{"PC"},
		"Dev",
		"Pub",
		"Franchise",
		[]string{"Single player"},
	)
	require.Error(t, err)
	var de *errors.DomainError
	require.ErrorAs(t, err, &de)
	assert.Equal(t, "VALIDATION_ERROR", de.Code)
	assert.Contains(t, de.Message, "title")
}

func TestGame_UpdateMetadata_DefensivelyCopiesSlices(t *testing.T) {
	g, err := NewGame(
		NewGameId("1020"),
		"Example",
		"summary",
		"RPG",
		"cover",
		"2026-01-01",
		[]string{"PC"},
		"Dev",
		"Pub",
		"Franchise",
		[]string{"Single player"},
		"1020",
	)
	require.NoError(t, err)

	platforms := []string{"PS5"}
	modes := []string{"Multiplayer"}

	err = g.UpdateMetadata(
		"New Title",
		"new summary",
		"New Genre",
		"new cover",
		"2026-01-01",
		platforms,
		"New Dev",
		"New Pub",
		"New Franchise",
		modes,
	)
	require.NoError(t, err)

	platforms[0] = "Mutated"
	modes[0] = "Mutated"

	assert.Equal(t, []string{"PS5"}, g.Platforms)
	assert.Equal(t, []string{"Multiplayer"}, g.GameModes)
}
