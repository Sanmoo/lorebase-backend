package application

// Tests in this file are written to kill mutation survivors in
// search_books.go, mirroring game-catalog's search_games_mutation_test.go.
// Each test exercises a single surviving mutant (boundary, expression
// removal, or fmt.Printf debug-log). Tests rely on testify/mock and
// stdlib only, matching the existing test patterns.

import (
	"context"
	"errors"
	"io"
	"os"
	"testing"

	"github.com/lorebase/lorebase-backend/book-catalog/internal/domain"
	"github.com/lorebase/lorebase-backend/book-catalog/internal/ports"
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

// TestSearchBooksUseCase_CacheErrorLogsDiagnostic captures stdout to
// verify the cache-error log path is exercised. The surviving mutant
// replaces `fmt.Printf("[search_books] cache SearchByTitle error: %v\n", err)`
// with `_, _ = fmt.Printf, err`, which is a no-op. Without the log
// assertion the mutant is invisible.
func TestSearchBooksUseCase_CacheErrorLogsDiagnostic(t *testing.T) {
	repo := new(MockBookRepository)
	provider := new(MockBookProvider)

	// Cache returns an error → log path exercised.
	repo.On("SearchByTitle", mock.Anything, "q", 5).Return(nil, errors.New("dynamo error"))
	// Provider is called next (cache returned 0 results) and returns
	// one valid result so the use case does not return an empty
	// slice for the wrong reason.
	provider.On("SearchBooks", mock.Anything, "q", 1, 5).Return([]ports.BookSearchResult{
		{BookId: "vol-1", Title: "P"},
	}, nil)
	// The provider hit is persisted (cache-as-you-go).
	repo.On("Save", mock.Anything, mock.MatchedBy(func(b *domain.Book) bool {
		return b.BookId.String() == "vol-1"
	})).Return(nil)

	uc := NewSearchBooksUseCase(repo, provider)
	out := captureStdout(t, func() {
		got, err := uc.Execute(context.Background(), "q", 1, 5)
		require.NoError(t, err)
		require.Len(t, got, 1)
	})

	// Original: log written. Mutant: no log.
	assert.Contains(t, out, "[search_books] cache SearchByTitle error")
	repo.AssertExpectations(t)
	provider.AssertExpectations(t)
}

// TestSearchBooksUseCase_ProviderErrorLogsDiagnostic captures stdout
// to verify the provider-error log path is exercised. The surviving
// mutant replaces `fmt.Printf("[search_books] provider SearchBooks error: %v\n", err)`
// with `_, _ = fmt.Printf, err`, a no-op.
func TestSearchBooksUseCase_ProviderErrorLogsDiagnostic(t *testing.T) {
	repo := new(MockBookRepository)
	provider := new(MockBookProvider)

	repo.On("SearchByTitle", mock.Anything, "q", 5).Return([]*domain.Book{}, nil)
	// Provider returns an error → log path exercised.
	provider.On("SearchBooks", mock.Anything, "q", 1, 5).Return(nil, errors.New("google books error"))

	uc := NewSearchBooksUseCase(repo, provider)
	out := captureStdout(t, func() {
		got, err := uc.Execute(context.Background(), "q", 1, 5)
		require.NoError(t, err)
		assert.Empty(t, got)
	})

	// Original: log written. Mutant: no log.
	assert.Contains(t, out, "[search_books] provider SearchBooks error")
	repo.AssertExpectations(t)
	provider.AssertExpectations(t)
}

// TestSearchBooksUseCase_EmptyBookIdUsesFastPath verifies the
// fast-path skip is used for empty BookId/Title. The surviving
// mutants (the `continue` line and the `r.BookId == ""` /
// `r.Title == ""` boundaries) all cause the use case to fall
// through to domain.NewBook, which rejects the invalid value and
// writes a "[search_books] provider result rejected" log line. By
// asserting that log line is NOT written, this test kills all
// three mutants in one go.
func TestSearchBooksUseCase_EmptyBookIdUsesFastPath(t *testing.T) {
	repo := new(MockBookRepository)
	provider := new(MockBookProvider)

	repo.On("SearchByTitle", mock.Anything, "q", 5).Return([]*domain.Book{}, nil)
	provider.On("SearchBooks", mock.Anything, "q", 1, 5).Return([]ports.BookSearchResult{
		{BookId: "", Title: "No Id"},
	}, nil)

	uc := NewSearchBooksUseCase(repo, provider)
	out := captureStdout(t, func() {
		got, err := uc.Execute(context.Background(), "q", 1, 5)
		require.NoError(t, err)
		assert.Empty(t, got)
	})

	assert.NotContains(t, out, "[search_books] provider result rejected")
	repo.AssertExpectations(t)
	provider.AssertExpectations(t)
}

// TestSearchBooksUseCase_EmptyTitleUsesFastPath mirrors the empty-id
// case for a missing title: the fast path must skip silently instead
// of falling through to NewBook's rejection log.
func TestSearchBooksUseCase_EmptyTitleUsesFastPath(t *testing.T) {
	repo := new(MockBookRepository)
	provider := new(MockBookProvider)

	repo.On("SearchByTitle", mock.Anything, "q", 5).Return([]*domain.Book{}, nil)
	provider.On("SearchBooks", mock.Anything, "q", 1, 5).Return([]ports.BookSearchResult{
		{BookId: "vol-x", Title: ""},
	}, nil)

	uc := NewSearchBooksUseCase(repo, provider)
	out := captureStdout(t, func() {
		got, err := uc.Execute(context.Background(), "q", 1, 5)
		require.NoError(t, err)
		assert.Empty(t, got)
	})

	assert.NotContains(t, out, "[search_books] provider result rejected")
	repo.AssertExpectations(t)
	provider.AssertExpectations(t)
}

// TestSearchBooksUseCase_WhitespaceBookIdLogsRejection pins the
// rejection log for a whitespace-only id: NewBookId trims, so the id
// becomes empty and NewBook rejects it. The original logs the
// rejection; a mutant that removes the log line is visible because the
// log is asserted to be present.
func TestSearchBooksUseCase_WhitespaceBookIdLogsRejection(t *testing.T) {
	repo := new(MockBookRepository)
	provider := new(MockBookProvider)

	repo.On("SearchByTitle", mock.Anything, "q", 5).Return([]*domain.Book{}, nil)
	provider.On("SearchBooks", mock.Anything, "q", 1, 5).Return([]ports.BookSearchResult{
		{BookId: "   ", Title: "Whitespace Id"},
	}, nil)

	uc := NewSearchBooksUseCase(repo, provider)
	out := captureStdout(t, func() {
		got, err := uc.Execute(context.Background(), "q", 1, 5)
		require.NoError(t, err)
		assert.Empty(t, got)
	})

	assert.Contains(t, out, "[search_books] provider result rejected")
	repo.AssertExpectations(t)
	provider.AssertExpectations(t)
}

// TestSearchBooksUseCase_ProviderSaveErrorLogsDiagnostic captures
// stdout to verify the cache-as-you-go save-error log path is
// exercised. The surviving mutant replaces
// `fmt.Printf("[search_books] failed to cache provider result …")`
// with a no-op.
func TestSearchBooksUseCase_ProviderSaveErrorLogsDiagnostic(t *testing.T) {
	repo := new(MockBookRepository)
	provider := new(MockBookProvider)

	repo.On("SearchByTitle", mock.Anything, "q", 5).Return([]*domain.Book{}, nil)
	provider.On("SearchBooks", mock.Anything, "q", 1, 5).Return([]ports.BookSearchResult{
		{BookId: "vol-1", Title: "P"},
	}, nil)
	repo.On("Save", mock.Anything, mock.Anything).Return(errors.New("dynamo error"))

	uc := NewSearchBooksUseCase(repo, provider)
	out := captureStdout(t, func() {
		got, err := uc.Execute(context.Background(), "q", 1, 5)
		require.NoError(t, err)
		require.Len(t, got, 1)
	})

	assert.Contains(t, out, "[search_books] failed to cache provider result")
	repo.AssertExpectations(t)
	provider.AssertExpectations(t)
}
