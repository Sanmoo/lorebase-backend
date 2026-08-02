package application

// Tests in this file are written to kill the 7 surviving mutation
// survivors in search_games.go reported in
// subagent-results/task-08-final-verify.md. Each test exercises a
// single surviving mutant (operator, statement-removal, or fmt.Printf
// debug-log). Tests rely on testify/mock and stdlib only, matching
// the existing test patterns.

import (
	"context"
	"errors"
	"io"
	"os"
	"testing"

	"github.com/lorebase/lorebase-backend/game-catalog/internal/domain"
	"github.com/lorebase/lorebase-backend/game-catalog/internal/ports"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// captureStdout redirects os.Stdout to a pipe for the duration of fn
// and returns whatever was written. Used to verify fmt.Printf
// debug-log statements in the use cases.
func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	fn()

	w.Close()
	os.Stdout = old
	out, _ := io.ReadAll(r)
	return string(out)
}

// TestSearchGamesUseCase_CacheErrorLogsDiagnostic captures stdout to
// verify the cache-error log path is exercised. The surviving mutant
// at search_games.go:49 replaces
// `fmt.Printf("[search_games] cache SearchByTitle error: %v\n", err)`
// with `_, _ = fmt.Printf, err`, which is a no-op. Without the log
// assertion the mutant is invisible.
func TestSearchGamesUseCase_CacheErrorLogsDiagnostic(t *testing.T) {
	repo := new(MockGameRepository)
	provider := new(MockGameProvider)

	// Cache returns an error → log path exercised.
	repo.On("SearchByTitle", mock.Anything, "q", 5).Return(nil, errors.New("dynamo error"))
	// Provider is called next (cache returned 0 results) and returns
	// one valid result so the use case does not return an empty
	// slice for the wrong reason.
	provider.On("SearchGames", mock.Anything, "q", 1, 5).Return([]ports.GameSearchResult{
		{GameId: "1", Title: "P", IgdbId: "1"},
	}, nil)
	// The provider hit is persisted (cache-as-you-go).
	repo.On("Save", mock.Anything, mock.MatchedBy(func(g *domain.Game) bool {
		return g.GameId.String() == "1"
	})).Return(nil)

	uc := NewSearchGamesUseCase(repo, provider)
	out := captureStdout(t, func() {
		got, err := uc.Execute(context.Background(), "q", 1, 5)
		require.NoError(t, err)
		require.Len(t, got, 1)
	})

	// Original: log written. Mutant: no log.
	assert.Contains(t, out, "[search_games] cache SearchByTitle error")
	repo.AssertExpectations(t)
	provider.AssertExpectations(t)
}

// TestSearchGamesUseCase_ProviderErrorLogsDiagnostic captures stdout
// to verify the provider-error log path is exercised. The surviving
// mutant at search_games.go:59 replaces
// `fmt.Printf("[search_games] provider SearchGames error: %v\n", err)`
// with `_, _ = fmt.Printf, err`, a no-op.
func TestSearchGamesUseCase_ProviderErrorLogsDiagnostic(t *testing.T) {
	repo := new(MockGameRepository)
	provider := new(MockGameProvider)

	repo.On("SearchByTitle", mock.Anything, "q", 5).Return([]*domain.Game{}, nil)
	// Provider returns an error → log path exercised.
	provider.On("SearchGames", mock.Anything, "q", 1, 5).Return(nil, errors.New("igdb error"))

	uc := NewSearchGamesUseCase(repo, provider)
	out := captureStdout(t, func() {
		got, err := uc.Execute(context.Background(), "q", 1, 5)
		require.NoError(t, err)
		assert.Empty(t, got)
	})

	// Original: log written. Mutant: no log.
	assert.Contains(t, out, "[search_games] provider SearchGames error")
	repo.AssertExpectations(t)
	provider.AssertExpectations(t)
}

// TestSearchGamesUseCase_EmptyGameIdUsesFastPath verifies the
// fast-path skip is used for empty GameId/Title. The surviving
// mutants 6, 11, and 12 (the `continue` line and the
// `r.GameId == ""` / `r.Title == ""` boundaries) all cause the
// use case to fall through to domain.NewGame, which rejects the
// invalid value and writes a "[search_games] provider result
// rejected" log line. By asserting that log line is NOT written,
// this test kills all three mutants in one go.
//
// Setup: cache returns 0 results, provider returns one item with
// an empty GameId. Original fast-path skips silently. Mutants
// fall through to NewGame which rejects the empty id, writing
// the slow-path log.
func TestSearchGamesUseCase_EmptyGameIdUsesFastPath(t *testing.T) {
	repo := new(MockGameRepository)
	provider := new(MockGameProvider)

	repo.On("SearchByTitle", mock.Anything, "q", 5).Return([]*domain.Game{}, nil)
	provider.On("SearchGames", mock.Anything, "q", 1, 5).Return([]ports.GameSearchResult{
		{GameId: "", Title: "No Id", IgdbId: ""},
	}, nil)

	uc := NewSearchGamesUseCase(repo, provider)
	out := captureStdout(t, func() {
		got, err := uc.Execute(context.Background(), "q", 1, 5)
		require.NoError(t, err)
		assert.Empty(t, got)
	})

	// Original: fast-path skip, no log.
	// Mutants (6, 11, 12): fall through to NewGame, log is written.
	assert.NotContains(t, out, "[search_games] provider result rejected")
	repo.AssertExpectations(t)
	provider.AssertExpectations(t)
}

// TestSearchGamesUseCase_EmptyTitleUsesFastPath complements the
// empty-GameId test: with an empty Title but a non-empty GameId,
// the fast-path skip is what keeps the result out of the merged
// slice. The mutants 11 and 12 (which flip the
// `r.GameId == ""` / `r.Title == ""` conditions to `false`) cause
// the item to be processed by NewGame, which rejects the empty
// title and writes the slow-path log.
func TestSearchGamesUseCase_EmptyTitleUsesFastPath(t *testing.T) {
	repo := new(MockGameRepository)
	provider := new(MockGameProvider)

	repo.On("SearchByTitle", mock.Anything, "q", 5).Return([]*domain.Game{}, nil)
	provider.On("SearchGames", mock.Anything, "q", 1, 5).Return([]ports.GameSearchResult{
		{GameId: "x", Title: "", IgdbId: "x"},
	}, nil)

	uc := NewSearchGamesUseCase(repo, provider)
	out := captureStdout(t, func() {
		got, err := uc.Execute(context.Background(), "q", 1, 5)
		require.NoError(t, err)
		assert.Empty(t, got)
	})

	// Original: fast-path skip, no log.
	// Mutants (11, 12): fall through to NewGame, log is written.
	assert.NotContains(t, out, "[search_games] provider result rejected")
	repo.AssertExpectations(t)
	provider.AssertExpectations(t)
}

// TestSearchGamesUseCase_WhitespaceGameIdLogsRejection captures
// stdout to verify the slow-path rejection log path is exercised.
// A whitespace-only GameId passes the fast-path `r.GameId == ""`
// check (since "   " != ""), but `domain.NewGameId` trims it and
// the resulting GameId is empty, causing `domain.NewGame` to
// return a validation error. The use case then logs
// "[search_games] provider result rejected: %v" and skips the
// item. The surviving mutant at search_games.go:81 replaces
// the `fmt.Printf` with a no-op, so the log is not written.
func TestSearchGamesUseCase_WhitespaceGameIdLogsRejection(t *testing.T) {
	repo := new(MockGameRepository)
	provider := new(MockGameProvider)

	repo.On("SearchByTitle", mock.Anything, "q", 5).Return([]*domain.Game{}, nil)
	provider.On("SearchGames", mock.Anything, "q", 1, 5).Return([]ports.GameSearchResult{
		// Whitespace GameId passes the fast-path empty-string check
		// (since "   " != ""), but NewGameId trims and IsEmpty
		// rejects it. Slow-path log is written.
		{GameId: "   ", Title: "Whitespace Id", IgdbId: "ws"},
	}, nil)

	uc := NewSearchGamesUseCase(repo, provider)
	out := captureStdout(t, func() {
		got, err := uc.Execute(context.Background(), "q", 1, 5)
		require.NoError(t, err)
		assert.Empty(t, got)
	})

	// Original: slow-path log written. Mutant: no log.
	assert.Contains(t, out, "[search_games] provider result rejected")
	repo.AssertExpectations(t)
	provider.AssertExpectations(t)
}
