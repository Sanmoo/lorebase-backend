package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/lorebase/lorebase-backend/game-catalog/internal/domain"
	sharederrors "github.com/lorebase/lorebase-backend/shared/pkg/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func newTestGame(t *testing.T, id, title string, lastUpdated time.Time) *domain.Game {
	t.Helper()
	g, err := domain.NewGame(
		domain.NewGameId(id),
		title,
		"summary",
		"RPG",
		"cover",
		"2026-01-01",
		[]string{"PC"},
		"Dev",
		"Pub",
		"Franchise",
		[]string{"Single player"},
		id,
	)
	require.NoError(t, err)
	g.BackdropResolved = true
	g.LastUpdated = lastUpdated
	return g
}

func TestGetGameUseCase_FreshCache(t *testing.T) {
	repo := new(MockGameRepository)
	provider := new(MockGameProvider)
	uc := NewGetGameUseCase(repo, provider, 30)

	id := "1020"
	fresh := newTestGame(t, id, "Cached", time.Now().UTC())
	repo.On("GetById", mock.Anything, domain.NewGameId(id)).Return(fresh, nil)

	got, err := uc.Execute(context.Background(), id, "en-US")
	require.NoError(t, err)
	assert.Equal(t, "Cached", got.Title)
	provider.AssertNotCalled(t, "GetGameDetails", mock.Anything, mock.Anything)
	repo.AssertExpectations(t)
}

func TestGetGameUseCase_UnresolvedBackdropRefreshesFreshCache(t *testing.T) {
	repo := new(MockGameRepository)
	provider := new(MockGameProvider)
	uc := NewGetGameUseCase(repo, provider, 30)

	id := "1020"
	cached := newTestGame(t, id, "Cached", time.Now().UTC())
	cached.BackdropResolved = false
	fresh := newTestGame(t, id, "Refreshed", time.Now().UTC())
	fresh.BackdropUrl = "https://images.igdb.com/igdb/image/upload/t_1080p/screenshot.jpg"
	repo.On("GetById", mock.Anything, domain.NewGameId(id)).Return(cached, nil)
	provider.On("GetGameDetails", mock.Anything, id).Return(fresh, nil)
	repo.On("Save", mock.Anything, fresh).Return(nil)

	got, err := uc.Execute(context.Background(), id, "en-US")
	require.NoError(t, err)
	assert.Equal(t, fresh, got)
	repo.AssertExpectations(t)
	provider.AssertExpectations(t)
}

func TestGetGameUseCase_CacheMissingRefreshesFromProvider(t *testing.T) {
	repo := new(MockGameRepository)
	provider := new(MockGameProvider)
	uc := NewGetGameUseCase(repo, provider, 30)

	id := "1020"
	repo.On("GetById", mock.Anything, domain.NewGameId(id)).Return(nil, errors.New("not found"))
	fresh := newTestGame(t, id, "Provider", time.Now().UTC())
	provider.On("GetGameDetails", mock.Anything, id).Return(fresh, nil)
	repo.On("Save", mock.Anything, fresh).Return(nil)

	got, err := uc.Execute(context.Background(), id, "en-US")
	require.NoError(t, err)
	assert.Equal(t, "Provider", got.Title)
	repo.AssertExpectations(t)
	provider.AssertExpectations(t)
}

func TestGetGameUseCase_StaleCacheRefreshesFromProvider(t *testing.T) {
	repo := new(MockGameRepository)
	provider := new(MockGameProvider)
	// ttlDays=1, threshold=24h; cached game is 25h old -> stale
	uc := NewGetGameUseCase(repo, provider, 1)

	id := "1020"
	stale := newTestGame(t, id, "Stale", time.Now().Add(-25*time.Hour).UTC())
	fresh := newTestGame(t, id, "Fresh", time.Now().UTC())

	repo.On("GetById", mock.Anything, domain.NewGameId(id)).Return(stale, nil)
	provider.On("GetGameDetails", mock.Anything, id).Return(fresh, nil)
	repo.On("Save", mock.Anything, fresh).Return(nil)

	got, err := uc.Execute(context.Background(), id, "en-US")
	require.NoError(t, err)
	assert.Equal(t, "Fresh", got.Title)
	repo.AssertExpectations(t)
	provider.AssertExpectations(t)
}

func TestGetGameUseCase_StaleCacheProviderFailsReturnsStale(t *testing.T) {
	repo := new(MockGameRepository)
	provider := new(MockGameProvider)
	uc := NewGetGameUseCase(repo, provider, 30)

	id := "1020"
	stale := newTestGame(t, id, "Stale", time.Time{})
	repo.On("GetById", mock.Anything, domain.NewGameId(id)).Return(stale, nil)
	provider.On("GetGameDetails", mock.Anything, id).Return(nil, errors.New("igdb error"))

	got, err := uc.Execute(context.Background(), id, "en-US")
	require.NoError(t, err)
	assert.Equal(t, "Stale", got.Title)
	repo.AssertExpectations(t)
	provider.AssertExpectations(t)
}

func TestGetGameUseCase_CacheMissingProviderFailsPropagatesError(t *testing.T) {
	repo := new(MockGameRepository)
	provider := new(MockGameProvider)
	uc := NewGetGameUseCase(repo, provider, 30)

	id := "1020"
	repo.On("GetById", mock.Anything, domain.NewGameId(id)).Return(nil, errors.New("not found"))
	provider.On("GetGameDetails", mock.Anything, id).Return(nil, errors.New("igdb error"))

	got, err := uc.Execute(context.Background(), id, "en-US")
	assert.Error(t, err)
	assert.Nil(t, got)
	repo.AssertExpectations(t)
	provider.AssertExpectations(t)
}

func TestGetGameUseCase_CacheNotFoundFallsBackToProvider(t *testing.T) {
	repo := new(MockGameRepository)
	provider := new(MockGameProvider)
	uc := NewGetGameUseCase(repo, provider, 30)

	id := "1020"
	// A NotFound from the repository means "not cached yet" — the
	// repository never persists negative entries. Treating it as
	// authoritative would 404 every detail request on a cold/empty
	// table forever, so the use case must consult the provider.
	repo.On("GetById", mock.Anything, domain.NewGameId(id)).Return(nil, sharederrors.NewNotFound("Game"))
	fresh := newTestGame(t, id, "Provider", time.Now().UTC())
	provider.On("GetGameDetails", mock.Anything, id).Return(fresh, nil)
	repo.On("Save", mock.Anything, fresh).Return(nil)

	got, err := uc.Execute(context.Background(), id, "en-US")
	require.NoError(t, err)
	assert.Equal(t, "Provider", got.Title)
	repo.AssertExpectations(t)
	provider.AssertExpectations(t)
}

func TestGetGameUseCase_CacheNotFoundProviderNotFoundReturnsNotFound(t *testing.T) {
	repo := new(MockGameRepository)
	provider := new(MockGameProvider)
	uc := NewGetGameUseCase(repo, provider, 30)

	id := "1020"
	repo.On("GetById", mock.Anything, domain.NewGameId(id)).Return(nil, sharederrors.NewNotFound("Game"))
	// The upstream really has no such game: the typed NotFound from
	// the provider must propagate so callers still see a clean 404.
	provider.On("GetGameDetails", mock.Anything, id).Return(nil, sharederrors.NewNotFound("Game"))

	got, err := uc.Execute(context.Background(), id, "en-US")
	assert.Error(t, err)
	assert.True(t, sharederrors.IsNotFound(err))
	assert.Nil(t, got)
	repo.AssertExpectations(t)
	provider.AssertExpectations(t)
}

func TestGetGameUseCase_SaveErrorAfterRefreshReturnsFresh(t *testing.T) {
	repo := new(MockGameRepository)
	provider := new(MockGameProvider)
	uc := NewGetGameUseCase(repo, provider, 30)

	id := "1020"
	repo.On("GetById", mock.Anything, domain.NewGameId(id)).Return(nil, errors.New("not found"))
	fresh := newTestGame(t, id, "Fresh", time.Now().UTC())
	provider.On("GetGameDetails", mock.Anything, id).Return(fresh, nil)
	repo.On("Save", mock.Anything, fresh).Return(errors.New("save error"))

	got, err := uc.Execute(context.Background(), id, "en-US")
	require.Error(t, err)
	assert.Nil(t, got)
	repo.AssertExpectations(t)
	provider.AssertExpectations(t)
}

func TestGetGameUseCase_SaveErrorAfterRefreshStaleFallback(t *testing.T) {
	repo := new(MockGameRepository)
	provider := new(MockGameProvider)
	uc := NewGetGameUseCase(repo, provider, 30)

	id := "1020"
	stale := newTestGame(t, id, "Stale", time.Time{})
	repo.On("GetById", mock.Anything, domain.NewGameId(id)).Return(stale, nil)
	fresh := newTestGame(t, id, "Fresh", time.Now().UTC())
	provider.On("GetGameDetails", mock.Anything, id).Return(fresh, nil)
	repo.On("Save", mock.Anything, fresh).Return(errors.New("save error"))

	got, err := uc.Execute(context.Background(), id, "en-US")
	require.NoError(t, err)
	assert.Equal(t, "Stale", got.Title)
	repo.AssertExpectations(t)
	provider.AssertExpectations(t)
}

func TestGetGameUseCase_GetGamesByIDs_Empty(t *testing.T) {
	repo := new(MockGameRepository)
	provider := new(MockGameProvider)
	uc := NewGetGameUseCase(repo, provider, 30)

	got, err := uc.GetGamesByIDs(context.Background(), nil, "en-US")
	require.NoError(t, err)
	assert.Empty(t, got)
	repo.AssertNotCalled(t, "BatchGetByIDs", mock.Anything, mock.Anything)
}

// Regression test for the dashboard issue where duplicated tracking rows
// (legacy SK + new SK for the same media) sent duplicate ids to the batch
// endpoint. DynamoDB BatchGetItem rejects duplicate keys, which failed the
// whole batch and blanked the entire dashboard section. Duplicates must be
// collapsed before querying.
func TestGetGameUseCase_GetGamesByIDs_DuplicateIdsSucceed(t *testing.T) {
	repo := new(MockGameRepository)
	provider := new(MockGameProvider)
	uc := NewGetGameUseCase(repo, provider, 30)

	now := time.Now().UTC()
	game1 := newTestGame(t, "1", "Game One", now)
	game2 := newTestGame(t, "2", "Game Two", now)

	repo.On("BatchGetByIDs", mock.Anything, []domain.GameId{domain.NewGameId("1"), domain.NewGameId("2")}).Return(map[domain.GameId]*domain.Game{
		domain.NewGameId("1"): game1,
		domain.NewGameId("2"): game2,
	}, nil)

	got, err := uc.GetGamesByIDs(context.Background(), []string{"1", "1", "2"}, "en-US")
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Len(t, got, 2)
	assert.Equal(t, "Game One", got["1"].Title)
	assert.Equal(t, "Game Two", got["2"].Title)
	repo.AssertExpectations(t)
}

func TestGetGameUseCase_GetGamesByIDs_BatchError(t *testing.T) {
	repo := new(MockGameRepository)
	provider := new(MockGameProvider)
	uc := NewGetGameUseCase(repo, provider, 30)

	ids := []string{"1"}
	repo.On("BatchGetByIDs", mock.Anything, []domain.GameId{domain.NewGameId("1")}).Return(nil, errors.New("db error"))

	got, err := uc.GetGamesByIDs(context.Background(), ids, "en-US")
	assert.Error(t, err)
	assert.Nil(t, got)
	repo.AssertExpectations(t)
}

func TestGetGameUseCase_GetGamesByIDs_AllCached(t *testing.T) {
	repo := new(MockGameRepository)
	provider := new(MockGameProvider)
	uc := NewGetGameUseCase(repo, provider, 30)

	id := "1"
	cached := newTestGame(t, id, "Cached", time.Now().UTC())
	repo.On("BatchGetByIDs", mock.Anything, []domain.GameId{domain.NewGameId(id)}).Return(map[domain.GameId]*domain.Game{
		domain.NewGameId(id): cached,
	}, nil)

	got, err := uc.GetGamesByIDs(context.Background(), []string{id}, "en-US")
	require.NoError(t, err)
	assert.Equal(t, cached, got[id])
	provider.AssertNotCalled(t, "GetGameDetails", mock.Anything, mock.Anything)
	repo.AssertExpectations(t)
}

func TestGetGameUseCase_GetGamesByIDs_MissingFetchedFromProvider(t *testing.T) {
	repo := new(MockGameRepository)
	provider := new(MockGameProvider)
	uc := NewGetGameUseCase(repo, provider, 30)

	id := "1"
	fetched := newTestGame(t, id, "Fetched", time.Now().UTC())
	repo.On("BatchGetByIDs", mock.Anything, []domain.GameId{domain.NewGameId(id)}).Return(map[domain.GameId]*domain.Game{}, nil)
	provider.On("GetGameDetails", mock.Anything, id).Return(fetched, nil)
	repo.On("Save", mock.Anything, fetched).Return(nil)

	got, err := uc.GetGamesByIDs(context.Background(), []string{id}, "en-US")
	require.NoError(t, err)
	assert.Equal(t, fetched, got[id])
	repo.AssertExpectations(t)
	provider.AssertExpectations(t)
}

func TestGetGameUseCase_GetGamesByIDs_MissingFetchFailsSkips(t *testing.T) {
	repo := new(MockGameRepository)
	provider := new(MockGameProvider)
	uc := NewGetGameUseCase(repo, provider, 30)

	id := "1"
	repo.On("BatchGetByIDs", mock.Anything, []domain.GameId{domain.NewGameId(id)}).Return(map[domain.GameId]*domain.Game{}, nil)
	provider.On("GetGameDetails", mock.Anything, id).Return(nil, errors.New("igdb error"))

	got, err := uc.GetGamesByIDs(context.Background(), []string{id}, "en-US")
	require.NoError(t, err)
	assert.Empty(t, got)
	repo.AssertExpectations(t)
	provider.AssertExpectations(t)
}

func TestGetGameUseCase_GetGamesByIDs_StaleRefreshesInBackground(t *testing.T) {
	repo := new(MockGameRepository)
	provider := new(MockGameProvider)
	// ttlDays=1 → threshold=24h; cached game is 25h old → stale
	uc := NewGetGameUseCase(repo, provider, 1)

	id := "1"
	stale := newTestGame(t, id, "Stale", time.Now().Add(-25*time.Hour).UTC())
	fresh := newTestGame(t, id, "Fresh", time.Now().UTC())
	repo.On("BatchGetByIDs", mock.Anything, []domain.GameId{domain.NewGameId(id)}).Return(map[domain.GameId]*domain.Game{
		domain.NewGameId(id): stale,
	}, nil)
	provider.On("GetGameDetails", mock.Anything, id).Return(fresh, nil)
	repo.On("Save", mock.Anything, fresh).Return(nil)

	got, err := uc.GetGamesByIDs(context.Background(), []string{id}, "en-US")
	require.NoError(t, err)
	assert.Equal(t, stale, got[id])
	assert.Eventually(t, func() bool {
		return provider.AssertNumberOfCalls(t, "GetGameDetails", 1)
	}, time.Second, 10*time.Millisecond)
	repo.AssertExpectations(t)
}

func TestGetGameUseCase_GetGamesByIDs_StaleBackgroundRefreshSaveError(t *testing.T) {
	repo := new(MockGameRepository)
	provider := new(MockGameProvider)
	uc := NewGetGameUseCase(repo, provider, 1)

	id := "1"
	stale := newTestGame(t, id, "Stale", time.Now().Add(-25*time.Hour).UTC())
	fresh := newTestGame(t, id, "Fresh", time.Now().UTC())
	repo.On("BatchGetByIDs", mock.Anything, []domain.GameId{domain.NewGameId(id)}).Return(map[domain.GameId]*domain.Game{
		domain.NewGameId(id): stale,
	}, nil)
	provider.On("GetGameDetails", mock.Anything, id).Return(fresh, nil)
	repo.On("Save", mock.Anything, fresh).Return(errors.New("save error"))

	got, err := uc.GetGamesByIDs(context.Background(), []string{id}, "en-US")
	require.NoError(t, err)
	assert.Equal(t, stale, got[id])
	assert.Eventually(t, func() bool {
		return provider.AssertNumberOfCalls(t, "GetGameDetails", 1)
	}, time.Second, 10*time.Millisecond)
}

func TestGetGameUseCase_GetGamesByIDs_FetchedFromProviderMissingHasEmptyLastUpdated(t *testing.T) {
	// When the cache returns a record whose LastUpdated is the zero value,
	// the use case should NOT schedule a background refresh (it considers
	// such a record as effectively "no data"). This is the same code path
	// as the movie-catalog use case to keep behaviour consistent.
	repo := new(MockGameRepository)
	provider := new(MockGameProvider)
	uc := NewGetGameUseCase(repo, provider, 30)

	id := "1"
	cached := &domain.Game{
		GameId:      domain.NewGameId(id),
		Title:       "EmptyTime",
		LastUpdated: time.Time{},
	}
	repo.On("BatchGetByIDs", mock.Anything, []domain.GameId{domain.NewGameId(id)}).Return(map[domain.GameId]*domain.Game{
		domain.NewGameId(id): cached,
	}, nil)

	got, err := uc.GetGamesByIDs(context.Background(), []string{id}, "en-US")
	require.NoError(t, err)
	assert.Equal(t, cached, got[id])
	provider.AssertNotCalled(t, "GetGameDetails", mock.Anything, mock.Anything)
	repo.AssertExpectations(t)
}
