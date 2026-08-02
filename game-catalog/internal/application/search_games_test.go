package application

import (
	"context"
	"errors"
	"testing"

	"github.com/lorebase/lorebase-backend/game-catalog/internal/domain"
	"github.com/lorebase/lorebase-backend/game-catalog/internal/ports"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestSearchGamesUseCase_CacheHitsOnly(t *testing.T) {
	repo := new(MockGameRepository)
	provider := new(MockGameProvider)

	cached := []*domain.Game{
		{GameId: domain.NewGameId("1"), Title: "Cached One"},
		{GameId: domain.NewGameId("2"), Title: "Cached Two"},
	}
	repo.On("SearchByTitle", mock.Anything, "zelda", 2).Return(cached, nil)

	uc := NewSearchGamesUseCase(repo, provider)
	got, err := uc.Execute(context.Background(), "zelda", 1, 2)

	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.Equal(t, "Cached One", got[0].Title)
	assert.Equal(t, "Cached Two", got[1].Title)
	repo.AssertExpectations(t)
	provider.AssertNotCalled(t, "SearchGames", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func TestSearchGamesUseCase_CacheFallsBackToProvider(t *testing.T) {
	repo := new(MockGameRepository)
	provider := new(MockGameProvider)

	repo.On("SearchByTitle", mock.Anything, "metroid", 5).Return([]*domain.Game{}, nil)
	providerResults := []ports.GameSearchResult{
		{GameId: "1", Title: "Metroid Prime", IgdbId: "1"},
		{GameId: "2", Title: "Metroid Dread", IgdbId: "2"},
	}
	provider.On("SearchGames", mock.Anything, "metroid", 1, 5).Return(providerResults, nil)
	repo.On("Save", mock.Anything, mock.MatchedBy(func(g *domain.Game) bool {
		return g.GameId.String() == "1" && g.Title == "Metroid Prime"
	})).Return(nil)
	repo.On("Save", mock.Anything, mock.MatchedBy(func(g *domain.Game) bool {
		return g.GameId.String() == "2" && g.Title == "Metroid Dread"
	})).Return(nil)

	uc := NewSearchGamesUseCase(repo, provider)
	got, err := uc.Execute(context.Background(), "metroid", 1, 5)

	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.Equal(t, "Metroid Prime", got[0].Title)
	assert.Equal(t, "Metroid Dread", got[1].Title)
	repo.AssertExpectations(t)
	provider.AssertExpectations(t)
}

func TestSearchGamesUseCase_DedupesByGameId(t *testing.T) {
	repo := new(MockGameRepository)
	provider := new(MockGameProvider)

	cached := []*domain.Game{
		{GameId: domain.NewGameId("1"), Title: "Cached One"},
	}
	repo.On("SearchByTitle", mock.Anything, "zelda", 10).Return(cached, nil)
	providerResults := []ports.GameSearchResult{
		{GameId: "1", Title: "Provider Duplicate", IgdbId: "1"},
		{GameId: "2", Title: "Provider New", IgdbId: "2"},
	}
	provider.On("SearchGames", mock.Anything, "zelda", 1, 10).Return(providerResults, nil)
	// Only the id NOT already served from the cache is persisted;
	// cached rows are never overwritten by a search.
	repo.On("Save", mock.Anything, mock.MatchedBy(func(g *domain.Game) bool {
		return g.GameId.String() == "2"
	})).Return(nil)

	uc := NewSearchGamesUseCase(repo, provider)
	got, err := uc.Execute(context.Background(), "zelda", 1, 10)

	require.NoError(t, err)
	require.Len(t, got, 2)
	// First result should be the cached one (cache-first wins)
	assert.Equal(t, "Cached One", got[0].Title)
	// Second result is the new provider entry
	assert.Equal(t, "Provider New", got[1].Title)
	repo.AssertNumberOfCalls(t, "Save", 1)
	repo.AssertExpectations(t)
	provider.AssertExpectations(t)
}

func TestSearchGamesUseCase_TrimsToLimit(t *testing.T) {
	repo := new(MockGameRepository)
	provider := new(MockGameProvider)

	cached := []*domain.Game{
		{GameId: domain.NewGameId("1"), Title: "One"},
		{GameId: domain.NewGameId("2"), Title: "Two"},
		{GameId: domain.NewGameId("3"), Title: "Three"},
		{GameId: domain.NewGameId("4"), Title: "Four"},
		{GameId: domain.NewGameId("5"), Title: "Five"},
	}
	repo.On("SearchByTitle", mock.Anything, "q", 3).Return(cached, nil)

	uc := NewSearchGamesUseCase(repo, provider)
	got, err := uc.Execute(context.Background(), "q", 1, 3)

	require.NoError(t, err)
	require.Len(t, got, 3)
	assert.Equal(t, "One", got[0].Title)
	assert.Equal(t, "Two", got[1].Title)
	assert.Equal(t, "Three", got[2].Title)
	repo.AssertExpectations(t)
	provider.AssertNotCalled(t, "SearchGames", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func TestSearchGamesUseCase_QueryStringAndPagePassedToProvider(t *testing.T) {
	repo := new(MockGameRepository)
	provider := new(MockGameProvider)

	repo.On("SearchByTitle", mock.Anything, "halo", 20).Return([]*domain.Game{}, nil)
	provider.On("SearchGames", mock.Anything, "halo", 3, 20).Return([]ports.GameSearchResult{
		{GameId: "1", Title: "Halo"},
	}, nil)
	repo.On("Save", mock.Anything, mock.MatchedBy(func(g *domain.Game) bool {
		return g.GameId.String() == "1"
	})).Return(nil)

	uc := NewSearchGamesUseCase(repo, provider)
	got, err := uc.Execute(context.Background(), "halo", 3, 20)

	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, "Halo", got[0].Title)
	repo.AssertExpectations(t)
	provider.AssertExpectations(t)
}

func TestSearchGamesUseCase_CacheErrorToleratedAndProviderUsed(t *testing.T) {
	repo := new(MockGameRepository)
	provider := new(MockGameProvider)

	repo.On("SearchByTitle", mock.Anything, "q", 5).Return(nil, errors.New("dynamo error"))
	provider.On("SearchGames", mock.Anything, "q", 1, 5).Return([]ports.GameSearchResult{
		{GameId: "1", Title: "Provider Only", IgdbId: "1"},
	}, nil)
	repo.On("Save", mock.Anything, mock.MatchedBy(func(g *domain.Game) bool {
		return g.GameId.String() == "1"
	})).Return(nil)

	uc := NewSearchGamesUseCase(repo, provider)
	got, err := uc.Execute(context.Background(), "q", 1, 5)

	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, "Provider Only", got[0].Title)
	repo.AssertExpectations(t)
	provider.AssertExpectations(t)
}

func TestSearchGamesUseCase_ProviderErrorToleratedAndCacheUsed(t *testing.T) {
	repo := new(MockGameRepository)
	provider := new(MockGameProvider)

	cached := []*domain.Game{
		{GameId: domain.NewGameId("1"), Title: "Cached"},
	}
	repo.On("SearchByTitle", mock.Anything, "q", 5).Return(cached, nil)
	provider.On("SearchGames", mock.Anything, "q", 1, 5).Return(nil, errors.New("igdb error"))

	uc := NewSearchGamesUseCase(repo, provider)
	got, err := uc.Execute(context.Background(), "q", 1, 5)

	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, "Cached", got[0].Title)
	repo.AssertExpectations(t)
	provider.AssertExpectations(t)
}

func TestSearchGamesUseCase_BothErrorReturnsEmpty(t *testing.T) {
	repo := new(MockGameRepository)
	provider := new(MockGameProvider)

	repo.On("SearchByTitle", mock.Anything, "q", 5).Return(nil, errors.New("dynamo error"))
	provider.On("SearchGames", mock.Anything, "q", 1, 5).Return(nil, errors.New("igdb error"))

	uc := NewSearchGamesUseCase(repo, provider)
	got, err := uc.Execute(context.Background(), "q", 1, 5)

	require.NoError(t, err)
	assert.Empty(t, got)
	repo.AssertExpectations(t)
	provider.AssertExpectations(t)
}

func TestSearchGamesUseCase_ProviderSupplementsWhenCacheBelowLimit(t *testing.T) {
	repo := new(MockGameRepository)
	provider := new(MockGameProvider)

	// Cache returns 1 result, limit is 3 -> fall back to provider
	cached := []*domain.Game{
		{GameId: domain.NewGameId("1"), Title: "Cached"},
	}
	repo.On("SearchByTitle", mock.Anything, "q", 3).Return(cached, nil)
	provider.On("SearchGames", mock.Anything, "q", 1, 3).Return([]ports.GameSearchResult{
		{GameId: "2", Title: "Provider Two", IgdbId: "2"},
		{GameId: "3", Title: "Provider Three", IgdbId: "3"},
	}, nil)
	repo.On("Save", mock.Anything, mock.MatchedBy(func(g *domain.Game) bool {
		return g.GameId.String() == "2"
	})).Return(nil)
	repo.On("Save", mock.Anything, mock.MatchedBy(func(g *domain.Game) bool {
		return g.GameId.String() == "3"
	})).Return(nil)

	uc := NewSearchGamesUseCase(repo, provider)
	got, err := uc.Execute(context.Background(), "q", 1, 3)

	require.NoError(t, err)
	require.Len(t, got, 3)
	assert.Equal(t, "Cached", got[0].Title)
	assert.Equal(t, "Provider Two", got[1].Title)
	assert.Equal(t, "Provider Three", got[2].Title)
	repo.AssertExpectations(t)
	provider.AssertExpectations(t)
}

func TestSearchGamesUseCase_ProviderSkipsEmptyIdAndTitle(t *testing.T) {
	repo := new(MockGameRepository)
	provider := new(MockGameProvider)

	repo.On("SearchByTitle", mock.Anything, "q", 5).Return([]*domain.Game{}, nil)
	provider.On("SearchGames", mock.Anything, "q", 1, 5).Return([]ports.GameSearchResult{
		{GameId: "", Title: "No Id", IgdbId: ""},
		{GameId: "x", Title: "", IgdbId: "x"},
		{GameId: "1", Title: "Valid", IgdbId: "1"},
	}, nil)
	repo.On("Save", mock.Anything, mock.MatchedBy(func(g *domain.Game) bool {
		return g.GameId.String() == "1"
	})).Return(nil)

	uc := NewSearchGamesUseCase(repo, provider)
	got, err := uc.Execute(context.Background(), "q", 1, 5)

	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, "Valid", got[0].Title)
	repo.AssertNumberOfCalls(t, "Save", 1)
	repo.AssertExpectations(t)
	provider.AssertExpectations(t)
}

func TestSearchGamesUseCase_ProviderSaveErrorTolerated(t *testing.T) {
	// Persisting provider hits is best-effort: a Save failure must not
	// degrade the search response.
	repo := new(MockGameRepository)
	provider := new(MockGameProvider)

	repo.On("SearchByTitle", mock.Anything, "q", 5).Return([]*domain.Game{}, nil)
	provider.On("SearchGames", mock.Anything, "q", 1, 5).Return([]ports.GameSearchResult{
		{GameId: "1", Title: "Provider Only", IgdbId: "1"},
	}, nil)
	repo.On("Save", mock.Anything, mock.MatchedBy(func(g *domain.Game) bool {
		return g.GameId.String() == "1"
	})).Return(errors.New("dynamo error"))

	uc := NewSearchGamesUseCase(repo, provider)
	got, err := uc.Execute(context.Background(), "q", 1, 5)

	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, "Provider Only", got[0].Title)
	repo.AssertExpectations(t)
	provider.AssertExpectations(t)
}

func TestSearchGamesUseCase_ProviderSkipsWhitespaceOnlyId(t *testing.T) {
	repo := new(MockGameRepository)
	provider := new(MockGameProvider)

	repo.On("SearchByTitle", mock.Anything, "q", 5).Return([]*domain.Game{}, nil)
	provider.On("SearchGames", mock.Anything, "q", 1, 5).Return([]ports.GameSearchResult{
		// Whitespace-only id passes the != "" check, but NewGameId trims
		// and IsEmpty rejects it, so the result is dropped.
		{GameId: "   ", Title: "Whitespace Id", IgdbId: "ws"},
		{GameId: "1", Title: "Valid", IgdbId: "1"},
	}, nil)
	repo.On("Save", mock.Anything, mock.MatchedBy(func(g *domain.Game) bool {
		return g.GameId.String() == "1"
	})).Return(nil)

	uc := NewSearchGamesUseCase(repo, provider)
	got, err := uc.Execute(context.Background(), "q", 1, 5)

	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, "Valid", got[0].Title)
	repo.AssertNumberOfCalls(t, "Save", 1)
	repo.AssertExpectations(t)
	provider.AssertExpectations(t)
}
