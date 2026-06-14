package application

// Tests in this file are written to kill mutation survivors reported in
// subagent-results/task-08-final-verify.md: the 0.703704 mutation score
// for game-catalog/internal/application/{get_game.go, search_games.go}
// was below the 0.90 threshold set in game-catalog/Makefile. Each test
// exercises a single surviving mutant (boundary, operator, arithmetic,
// statement-removal, or fmt.Printf debug-log). Tests rely on
// testify/mock and stdlib only, matching the existing test patterns.

import (
	"context"
	"errors"
	"io"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/lorebase/lorebase-backend/game-catalog/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// readPrivateDuration uses reflection to read a private time.Duration
// field on a *GetGameUseCase. The constructor's stalenessThreshold and
// backgroundTimeout are package-private; reflection keeps the test
// surface in this file (production code stays untouched).
func readPrivateDuration(t *testing.T, uc *GetGameUseCase, name string) time.Duration {
	t.Helper()
	v := reflect.ValueOf(uc).Elem().FieldByName(name)
	require.True(t, v.IsValid(), "field %s not found on GetGameUseCase", name)
	require.Equal(t, reflect.Int64, v.Kind(), "field %s is not int64", name)
	return time.Duration(v.Int())
}

// TestNewGetGameUseCase_StalenessThresholdCalculation pins the
// constructor's staleness window. With ttlDays=7 the threshold must be
// 7*24h. The surviving mutants `time.Duration(ttlDays) / 24 * time.Hour`,
// `time.Duration(ttlDays) * 23 * time.Hour`, and
// `time.Duration(ttlDays) * 25 * time.Hour` all produce a different
// value, so the assertion kills them.
func TestNewGetGameUseCase_StalenessThresholdCalculation(t *testing.T) {
	uc := NewGetGameUseCase(new(MockGameRepository), new(MockGameProvider), 7)
	assert.Equal(t, 7*24*time.Hour, readPrivateDuration(t, uc, "stalenessThreshold"))
}

// TestNewGetGameUseCase_BackgroundTimeout pins the constructor's
// background refresh timeout. The surviving mutants
// `10 / time.Second`, `9 * time.Second`, and `11 * time.Second` all
// produce a different value, so the assertion kills them.
func TestNewGetGameUseCase_BackgroundTimeout(t *testing.T) {
	uc := NewGetGameUseCase(new(MockGameRepository), new(MockGameProvider), 7)
	assert.Equal(t, 10*time.Second, readPrivateDuration(t, uc, "backgroundTimeout"))
}

// TestGetGameUseCase_StalenessThresholdOneDay pins the threshold for
// ttlDays=1 (= 24h). Kills the `/ 24 * time.Hour` mutant: the mutant
// would compute `1/24 * time.Hour ≈ 2.5 minutes`, far from 24h.
func TestGetGameUseCase_StalenessThresholdOneDay(t *testing.T) {
	uc := NewGetGameUseCase(new(MockGameRepository), new(MockGameProvider), 1)
	assert.Equal(t, 24*time.Hour, readPrivateDuration(t, uc, "stalenessThreshold"))
}

// TestGetGameUseCase_StalenessThresholdZeroDays pins the threshold for
// ttlDays=0 (= 0h). Kills the `/ 24 * time.Hour` mutant: it would
// compute `0/24 * time.Hour = 0` either way for ttlDays=0, but the
// `* 23` and `* 25` mutants would compute 0 as well, so this is mainly
// a sanity check. The real test for those mutants is in the next two.
func TestGetGameUseCase_StalenessThresholdZeroDays(t *testing.T) {
	uc := NewGetGameUseCase(new(MockGameRepository), new(MockGameProvider), 0)
	assert.Equal(t, time.Duration(0), readPrivateDuration(t, uc, "stalenessThreshold"))
}

// TestGetGameUseCase_CacheWithinStalenessThreshold_Arithmetic pins
// the constructor against the `* 23` arithmetic mutant. With
// ttlDays=7, the original threshold is 7*24h = 168h. A cached game
// last updated 100h ago is well within the original 168h window but
// the `* 23` mutant (7*23h = 161h) treats 100h as fresh too — to
// distinguish we use 165h which is within 168h but beyond 161h.
func TestGetGameUseCase_CacheWithinStalenessThreshold_Arithmetic(t *testing.T) {
	repo := new(MockGameRepository)
	provider := new(MockGameProvider)
	// ttlDays=7: original threshold = 168h, * 23 mutant = 161h.
	uc := NewGetGameUseCase(repo, provider, 7)

	id := "1020"
	// 165h old: within 168h (original = fresh) but past 161h (mutant = stale).
	cached := newTestGame(t, id, "Within", time.Now().Add(-165*time.Hour).UTC())
	repo.On("GetById", mock.Anything, domain.NewGameId(id)).Return(cached, nil)

	got, err := uc.Execute(context.Background(), id, "en-US")
	require.NoError(t, err)
	assert.Equal(t, "Within", got.Title)
	// Provider must not be called: the cache is fresh in the original.
	provider.AssertNotCalled(t, "GetGameDetails", mock.Anything, mock.Anything)
	repo.AssertExpectations(t)
}

// TestGetGameUseCase_CacheBeyondStalenessThreshold_Arithmetic pins
// the constructor against the `* 25` arithmetic mutant. With
// ttlDays=7, the original threshold is 7*24h = 168h. A cached game
// last updated 172h ago is stale in the original (172h > 168h) but
// the `* 25` mutant (7*25h = 175h) treats 172h as fresh.
func TestGetGameUseCase_CacheBeyondStalenessThreshold_Arithmetic(t *testing.T) {
	repo := new(MockGameRepository)
	provider := new(MockGameProvider)
	// ttlDays=7: original threshold = 168h, * 25 mutant = 175h.
	uc := NewGetGameUseCase(repo, provider, 7)

	id := "1020"
	cached := newTestGame(t, id, "Beyond", time.Now().Add(-172*time.Hour).UTC())
	fresh := newTestGame(t, id, "Refreshed", time.Now().UTC())
	repo.On("GetById", mock.Anything, domain.NewGameId(id)).Return(cached, nil)
	provider.On("GetGameDetails", mock.Anything, id).Return(fresh, nil)
	repo.On("Save", mock.Anything, fresh).Return(nil)

	got, err := uc.Execute(context.Background(), id, "en-US")
	require.NoError(t, err)
	// The mutant returns the stale cached value (mutant threshold = 175h,
	// 172h < 175h → cacheFresh == true → return cached). The original
	// refreshes from the provider, so the returned title must be the
	// refreshed one.
	assert.Equal(t, "Refreshed", got.Title)
	repo.AssertExpectations(t)
	provider.AssertExpectations(t)
}

// TestGetGameUseCase_FalseCacheBranch exercises the `cacheErr == nil
// && cached != nil → && true` mutant. When the repository returns
// (nil, nil) (success with no data), the original treats this as a
// cache miss and calls the provider. The mutant treats it as a cache
// hit and then dereferences the nil *Game to compute time.Since,
// which panics in Go. The panic fails the test and kills the mutant.
func TestGetGameUseCase_FalseCacheBranch(t *testing.T) {
	repo := new(MockGameRepository)
	provider := new(MockGameProvider)
	uc := NewGetGameUseCase(repo, provider, 30)

	id := "1020"
	// Repository returns (nil, nil) — no error, no data.
	repo.On("GetById", mock.Anything, domain.NewGameId(id)).Return(nil, nil)
	fresh := newTestGame(t, id, "FromProvider", time.Now().UTC())
	provider.On("GetGameDetails", mock.Anything, id).Return(fresh, nil)
	repo.On("Save", mock.Anything, fresh).Return(nil)

	got, err := uc.Execute(context.Background(), id, "en-US")
	require.NoError(t, err)
	assert.Equal(t, "FromProvider", got.Title)
	repo.AssertExpectations(t)
	provider.AssertExpectations(t)
}

// TestGetGameUseCase_StaleCacheProviderFails_LogsAndReturnsStale
// captures stdout to verify the stale-cache-fallback log path is
// exercised. The surviving mutant replaces the
// `fmt.Printf("[get_game] provider fetch failed …")` call with
// `_, _, _ = fmt.Printf, id, providerErr`, which is a no-op and
// produces no stdout output. Without the log assertion the mutant
// is invisible.
func TestGetGameUseCase_StaleCacheProviderFails_LogsAndReturnsStale(t *testing.T) {
	repo := new(MockGameRepository)
	provider := new(MockGameProvider)
	uc := NewGetGameUseCase(repo, provider, 30)

	id := "1020"
	stale := newTestGame(t, id, "Stale", time.Time{}) // zero LastUpdated → very stale
	repo.On("GetById", mock.Anything, domain.NewGameId(id)).Return(stale, nil)
	provider.On("GetGameDetails", mock.Anything, id).Return(nil, errors.New("igdb error"))

	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	got, err := uc.Execute(context.Background(), id, "en-US")

	w.Close()
	os.Stdout = old
	out, _ := io.ReadAll(r)

	require.NoError(t, err)
	assert.Equal(t, "Stale", got.Title)
	assert.Contains(t, string(out), "[get_game] provider fetch failed, returning stale cache")
	repo.AssertExpectations(t)
	provider.AssertExpectations(t)
}

// TestGetGameUseCase_SaveErrorAfterRefresh_LogsError captures stdout
// to verify the save-error log path is exercised. The surviving
// mutant replaces the `fmt.Printf("[get_game] Save error after
// provider fetch …")` call with `_, _, _ = fmt.Printf, …`, a no-op.
func TestGetGameUseCase_SaveErrorAfterRefresh_LogsError(t *testing.T) {
	repo := new(MockGameRepository)
	provider := new(MockGameProvider)
	uc := NewGetGameUseCase(repo, provider, 30)

	id := "1020"
	repo.On("GetById", mock.Anything, domain.NewGameId(id)).Return(nil, errors.New("not found"))
	fresh := newTestGame(t, id, "Fresh", time.Now().UTC())
	provider.On("GetGameDetails", mock.Anything, id).Return(fresh, nil)
	repo.On("Save", mock.Anything, fresh).Return(errors.New("save error"))

	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	got, err := uc.Execute(context.Background(), id, "en-US")

	w.Close()
	os.Stdout = old
	out, _ := io.ReadAll(r)

	require.Error(t, err)
	assert.Nil(t, got)
	assert.Contains(t, string(out), "[get_game] Save error after provider fetch")
	repo.AssertExpectations(t)
	provider.AssertExpectations(t)
}

// TestGetGameUseCase_GetGamesByIDs_Empty_NoEarlyReturn ensures that
// the `if len(ids) == 0 { return … }` early-return branch is
// reachable only when ids is truly empty. The surviving statement-
// removal mutant for the early-return adds a blank line in place of
// the `if` (i.e. no behavioural change), so this test acts as a
// belt-and-braces check that the empty path is still guarded. The
// real value of this test is documenting the empty-input contract
// alongside the new non-empty multi-id tests below.
func TestGetGameUseCase_GetGamesByIDs_Empty_NoEarlyReturn(t *testing.T) {
	repo := new(MockGameRepository)
	provider := new(MockGameProvider)
	uc := NewGetGameUseCase(repo, provider, 30)

	got, err := uc.GetGamesByIDs(context.Background(), []string{}, "en-US")
	require.NoError(t, err)
	assert.Empty(t, got)
	repo.AssertNotCalled(t, "BatchGetByIDs", mock.Anything, mock.Anything)
	provider.AssertNotCalled(t, "GetGameDetails", mock.Anything, mock.Anything)
}

// TestGetGameUseCase_GetGamesByIDs_MissingThenPresent exercises the
// `continue` → `break` mutant on the missing-row branch (line 89 of
// get_game.go). With ids=["1","2"] where "1" is missing (provider
// fetch fails) and "2" is present in the cache, the original loops
// over both ids and adds "2" to the result. The mutant breaks out
// of the loop after the missing "1", so "2" is never processed and
// result["2"] is absent.
func TestGetGameUseCase_GetGamesByIDs_MissingThenPresent(t *testing.T) {
	repo := new(MockGameRepository)
	provider := new(MockGameProvider)
	uc := NewGetGameUseCase(repo, provider, 30)

	cached2 := newTestGame(t, "2", "TwoCached", time.Now().UTC())
	repo.On("BatchGetByIDs", mock.Anything, []domain.GameId{
		domain.NewGameId("1"), domain.NewGameId("2"),
	}).Return(map[domain.GameId]*domain.Game{
		domain.NewGameId("2"): cached2,
	}, nil)
	// Provider fails for the missing "1". Original continues to "2";
	// mutant breaks and skips "2".
	provider.On("GetGameDetails", mock.Anything, "1").Return(nil, errors.New("igdb error"))

	got, err := uc.GetGamesByIDs(context.Background(), []string{"1", "2"}, "en-US")
	require.NoError(t, err)
	// Mutant: result is empty (break after "1"). Original: result has "2".
	assert.Equal(t, cached2, got["2"])
	repo.AssertExpectations(t)
	provider.AssertExpectations(t)
}

// TestGetGameUseCase_GetGamesByIDs_MissingFetchedThenMissing exercises
// the `continue` → `break` mutant on the hit-row branch (line 92 of
// get_game.go, after `result[id] = fetched`). With ids=["1","2"]
// where both are missing and the provider succeeds for both, the
// original adds both to the result. The mutant breaks after the first
// fetch, so "2" is absent.
func TestGetGameUseCase_GetGamesByIDs_MissingFetchedThenMissing(t *testing.T) {
	repo := new(MockGameRepository)
	provider := new(MockGameProvider)
	uc := NewGetGameUseCase(repo, provider, 30)

	fetched1 := newTestGame(t, "1", "OneFetched", time.Now().UTC())
	fetched2 := newTestGame(t, "2", "TwoFetched", time.Now().UTC())
	repo.On("BatchGetByIDs", mock.Anything, []domain.GameId{
		domain.NewGameId("1"), domain.NewGameId("2"),
	}).Return(map[domain.GameId]*domain.Game{}, nil)
	provider.On("GetGameDetails", mock.Anything, "1").Return(fetched1, nil)
	repo.On("Save", mock.Anything, fetched1).Return(nil)
	provider.On("GetGameDetails", mock.Anything, "2").Return(fetched2, nil)
	repo.On("Save", mock.Anything, fetched2).Return(nil)

	got, err := uc.GetGamesByIDs(context.Background(), []string{"1", "2"}, "en-US")
	require.NoError(t, err)
	// Mutant: result has only "1" (break after first fetch). Original: both present.
	assert.Equal(t, fetched1, got["1"])
	assert.Equal(t, fetched2, got["2"])
	repo.AssertExpectations(t)
	provider.AssertExpectations(t)
}

// TestGetGameUseCase_GetGamesByIDs_ZeroLastUpdatedThenFresh exercises
// the `continue` → `break` mutant on the zero-LastUpdated branch
// (line 99 of get_game.go, after `result[id] = cached`). With
// ids=["1","2"] where "1" has zero LastUpdated and "2" is fresh, the
// original adds both to the result. The mutant breaks after the
// zero-LastUpdated row, so "2" is absent.
func TestGetGameUseCase_GetGamesByIDs_ZeroLastUpdatedThenFresh(t *testing.T) {
	repo := new(MockGameRepository)
	provider := new(MockGameProvider)
	uc := NewGetGameUseCase(repo, provider, 30)

	empty := &domain.Game{
		GameId:      domain.NewGameId("1"),
		Title:       "Empty",
		LastUpdated: time.Time{},
	}
	fresh2 := newTestGame(t, "2", "TwoFresh", time.Now().UTC())
	repo.On("BatchGetByIDs", mock.Anything, []domain.GameId{
		domain.NewGameId("1"), domain.NewGameId("2"),
	}).Return(map[domain.GameId]*domain.Game{
		domain.NewGameId("1"): empty,
		domain.NewGameId("2"): fresh2,
	}, nil)

	got, err := uc.GetGamesByIDs(context.Background(), []string{"1", "2"}, "en-US")
	require.NoError(t, err)
	// Mutant: result has only "1" (break after zero-LastUpdated).
	// Original: both present.
	assert.Equal(t, empty, got["1"])
	assert.Equal(t, fresh2, got["2"])
	repo.AssertExpectations(t)
	provider.AssertNotCalled(t, "GetGameDetails", mock.Anything, mock.Anything)
}
