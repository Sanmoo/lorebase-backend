package application

import (
	"context"
	"errors"
	"testing"

	"github.com/lorebase/lorebase-backend/book-catalog/internal/domain"
	"github.com/lorebase/lorebase-backend/book-catalog/internal/ports"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestSearchBooksUseCase_CacheHitsOnly(t *testing.T) {
	repo := new(MockBookRepository)
	provider := new(MockBookProvider)

	cached := []*domain.Book{
		{BookId: domain.NewBookId("vol-1"), Title: "Cached One"},
		{BookId: domain.NewBookId("vol-2"), Title: "Cached Two"},
	}
	repo.On("SearchByTitle", mock.Anything, "hobbit", 2).Return(cached, nil)

	uc := NewSearchBooksUseCase(repo, provider)
	got, err := uc.Execute(context.Background(), "hobbit", 1, 2)

	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.Equal(t, "Cached One", got[0].Title)
	assert.Equal(t, "Cached Two", got[1].Title)
	repo.AssertExpectations(t)
	provider.AssertNotCalled(t, "SearchBooks", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func TestSearchBooksUseCase_CacheFallsBackToProvider(t *testing.T) {
	repo := new(MockBookRepository)
	provider := new(MockBookProvider)

	repo.On("SearchByTitle", mock.Anything, "dune", 5).Return([]*domain.Book{}, nil)
	providerResults := []ports.BookSearchResult{
		{BookId: "vol-1", Title: "Dune"},
		{BookId: "vol-2", Title: "Dune Messiah"},
	}
	provider.On("SearchBooks", mock.Anything, "dune", 1, 5).Return(providerResults, nil)
	repo.On("Save", mock.Anything, mock.MatchedBy(func(b *domain.Book) bool {
		return b.BookId.String() == "vol-1" && b.Title == "Dune"
	})).Return(nil)
	repo.On("Save", mock.Anything, mock.MatchedBy(func(b *domain.Book) bool {
		return b.BookId.String() == "vol-2" && b.Title == "Dune Messiah"
	})).Return(nil)

	uc := NewSearchBooksUseCase(repo, provider)
	got, err := uc.Execute(context.Background(), "dune", 1, 5)

	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.Equal(t, "Dune", got[0].Title)
	assert.Equal(t, "Dune Messiah", got[1].Title)
	repo.AssertExpectations(t)
	provider.AssertExpectations(t)
}

func TestSearchBooksUseCase_DedupesByBookId(t *testing.T) {
	repo := new(MockBookRepository)
	provider := new(MockBookProvider)

	cached := []*domain.Book{
		{BookId: domain.NewBookId("vol-1"), Title: "Cached One"},
	}
	repo.On("SearchByTitle", mock.Anything, "hobbit", 10).Return(cached, nil)
	providerResults := []ports.BookSearchResult{
		{BookId: "vol-1", Title: "Provider Duplicate"},
		{BookId: "vol-2", Title: "Provider New"},
	}
	provider.On("SearchBooks", mock.Anything, "hobbit", 1, 10).Return(providerResults, nil)
	// Only the id NOT already served from the cache is persisted;
	// cached rows are never overwritten by a search.
	repo.On("Save", mock.Anything, mock.MatchedBy(func(b *domain.Book) bool {
		return b.BookId.String() == "vol-2"
	})).Return(nil)

	uc := NewSearchBooksUseCase(repo, provider)
	got, err := uc.Execute(context.Background(), "hobbit", 1, 10)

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

func TestSearchBooksUseCase_TrimsToLimit(t *testing.T) {
	repo := new(MockBookRepository)
	provider := new(MockBookProvider)

	cached := []*domain.Book{
		{BookId: domain.NewBookId("1"), Title: "One"},
		{BookId: domain.NewBookId("2"), Title: "Two"},
		{BookId: domain.NewBookId("3"), Title: "Three"},
		{BookId: domain.NewBookId("4"), Title: "Four"},
		{BookId: domain.NewBookId("5"), Title: "Five"},
	}
	repo.On("SearchByTitle", mock.Anything, "q", 3).Return(cached, nil)

	uc := NewSearchBooksUseCase(repo, provider)
	got, err := uc.Execute(context.Background(), "q", 1, 3)

	require.NoError(t, err)
	require.Len(t, got, 3)
	assert.Equal(t, "One", got[0].Title)
	assert.Equal(t, "Two", got[1].Title)
	assert.Equal(t, "Three", got[2].Title)
	repo.AssertExpectations(t)
	provider.AssertNotCalled(t, "SearchBooks", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func TestSearchBooksUseCase_QueryStringAndPagePassedToProvider(t *testing.T) {
	repo := new(MockBookRepository)
	provider := new(MockBookProvider)

	repo.On("SearchByTitle", mock.Anything, "9780547928227", 20).Return([]*domain.Book{}, nil)
	provider.On("SearchBooks", mock.Anything, "9780547928227", 3, 20).Return([]ports.BookSearchResult{
		{BookId: "vol-1", Title: "Isbn Hit"},
	}, nil)
	repo.On("Save", mock.Anything, mock.MatchedBy(func(b *domain.Book) bool {
		return b.BookId.String() == "vol-1"
	})).Return(nil)

	uc := NewSearchBooksUseCase(repo, provider)
	got, err := uc.Execute(context.Background(), "9780547928227", 3, 20)

	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, "Isbn Hit", got[0].Title)
	repo.AssertExpectations(t)
	provider.AssertExpectations(t)
}

func TestSearchBooksUseCase_CacheErrorToleratedAndProviderUsed(t *testing.T) {
	repo := new(MockBookRepository)
	provider := new(MockBookProvider)

	repo.On("SearchByTitle", mock.Anything, "q", 5).Return(nil, errors.New("dynamo error"))
	provider.On("SearchBooks", mock.Anything, "q", 1, 5).Return([]ports.BookSearchResult{
		{BookId: "vol-1", Title: "Provider Only"},
	}, nil)
	repo.On("Save", mock.Anything, mock.MatchedBy(func(b *domain.Book) bool {
		return b.BookId.String() == "vol-1"
	})).Return(nil)

	uc := NewSearchBooksUseCase(repo, provider)
	got, err := uc.Execute(context.Background(), "q", 1, 5)

	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, "Provider Only", got[0].Title)
	repo.AssertExpectations(t)
	provider.AssertExpectations(t)
}

func TestSearchBooksUseCase_ProviderErrorToleratedAndCacheUsed(t *testing.T) {
	repo := new(MockBookRepository)
	provider := new(MockBookProvider)

	cached := []*domain.Book{
		{BookId: domain.NewBookId("vol-1"), Title: "Cached"},
	}
	repo.On("SearchByTitle", mock.Anything, "q", 5).Return(cached, nil)
	provider.On("SearchBooks", mock.Anything, "q", 1, 5).Return(nil, errors.New("google books error"))

	uc := NewSearchBooksUseCase(repo, provider)
	got, err := uc.Execute(context.Background(), "q", 1, 5)

	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, "Cached", got[0].Title)
	repo.AssertExpectations(t)
	provider.AssertExpectations(t)
}

func TestSearchBooksUseCase_BothErrorReturnsEmpty(t *testing.T) {
	repo := new(MockBookRepository)
	provider := new(MockBookProvider)

	repo.On("SearchByTitle", mock.Anything, "q", 5).Return(nil, errors.New("dynamo error"))
	provider.On("SearchBooks", mock.Anything, "q", 1, 5).Return(nil, errors.New("google books error"))

	uc := NewSearchBooksUseCase(repo, provider)
	got, err := uc.Execute(context.Background(), "q", 1, 5)

	require.NoError(t, err)
	assert.Empty(t, got)
	repo.AssertExpectations(t)
	provider.AssertExpectations(t)
}

func TestSearchBooksUseCase_ProviderSupplementsWhenCacheBelowLimit(t *testing.T) {
	repo := new(MockBookRepository)
	provider := new(MockBookProvider)

	// Cache returns 1 result, limit is 3 -> fall back to provider
	cached := []*domain.Book{
		{BookId: domain.NewBookId("vol-1"), Title: "Cached"},
	}
	repo.On("SearchByTitle", mock.Anything, "q", 3).Return(cached, nil)
	provider.On("SearchBooks", mock.Anything, "q", 1, 3).Return([]ports.BookSearchResult{
		{BookId: "vol-2", Title: "Provider Two"},
		{BookId: "vol-3", Title: "Provider Three"},
	}, nil)
	repo.On("Save", mock.Anything, mock.MatchedBy(func(b *domain.Book) bool {
		return b.BookId.String() == "vol-2"
	})).Return(nil)
	repo.On("Save", mock.Anything, mock.MatchedBy(func(b *domain.Book) bool {
		return b.BookId.String() == "vol-3"
	})).Return(nil)

	uc := NewSearchBooksUseCase(repo, provider)
	got, err := uc.Execute(context.Background(), "q", 1, 3)

	require.NoError(t, err)
	require.Len(t, got, 3)
	assert.Equal(t, "Cached", got[0].Title)
	assert.Equal(t, "Provider Two", got[1].Title)
	assert.Equal(t, "Provider Three", got[2].Title)
	repo.AssertExpectations(t)
	provider.AssertExpectations(t)
}

func TestSearchBooksUseCase_ProviderSkipsEmptyIdAndTitle(t *testing.T) {
	repo := new(MockBookRepository)
	provider := new(MockBookProvider)

	repo.On("SearchByTitle", mock.Anything, "q", 5).Return([]*domain.Book{}, nil)
	provider.On("SearchBooks", mock.Anything, "q", 1, 5).Return([]ports.BookSearchResult{
		{BookId: "", Title: "No Id"},
		{BookId: "x", Title: ""},
		{BookId: "vol-1", Title: "Valid"},
	}, nil)
	repo.On("Save", mock.Anything, mock.MatchedBy(func(b *domain.Book) bool {
		return b.BookId.String() == "vol-1"
	})).Return(nil)

	uc := NewSearchBooksUseCase(repo, provider)
	got, err := uc.Execute(context.Background(), "q", 1, 5)

	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, "Valid", got[0].Title)
	repo.AssertNumberOfCalls(t, "Save", 1)
	repo.AssertExpectations(t)
	provider.AssertExpectations(t)
}

func TestSearchBooksUseCase_ProviderSaveErrorTolerated(t *testing.T) {
	// Persisting provider hits is best-effort: a Save failure must not
	// degrade the search response.
	repo := new(MockBookRepository)
	provider := new(MockBookProvider)

	repo.On("SearchByTitle", mock.Anything, "q", 5).Return([]*domain.Book{}, nil)
	provider.On("SearchBooks", mock.Anything, "q", 1, 5).Return([]ports.BookSearchResult{
		{BookId: "vol-1", Title: "Provider Only"},
	}, nil)
	repo.On("Save", mock.Anything, mock.MatchedBy(func(b *domain.Book) bool {
		return b.BookId.String() == "vol-1"
	})).Return(errors.New("dynamo error"))

	uc := NewSearchBooksUseCase(repo, provider)
	got, err := uc.Execute(context.Background(), "q", 1, 5)

	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, "Provider Only", got[0].Title)
	repo.AssertExpectations(t)
	provider.AssertExpectations(t)
}

func TestSearchBooksUseCase_ProviderSkipsWhitespaceOnlyId(t *testing.T) {
	repo := new(MockBookRepository)
	provider := new(MockBookProvider)

	repo.On("SearchByTitle", mock.Anything, "q", 5).Return([]*domain.Book{}, nil)
	provider.On("SearchBooks", mock.Anything, "q", 1, 5).Return([]ports.BookSearchResult{
		// Whitespace-only id passes the != "" check, but NewBookId trims
		// and IsEmpty rejects it, so the result is dropped.
		{BookId: "   ", Title: "Whitespace Id"},
		{BookId: "vol-1", Title: "Valid"},
	}, nil)
	repo.On("Save", mock.Anything, mock.MatchedBy(func(b *domain.Book) bool {
		return b.BookId.String() == "vol-1"
	})).Return(nil)

	uc := NewSearchBooksUseCase(repo, provider)
	got, err := uc.Execute(context.Background(), "q", 1, 5)

	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, "Valid", got[0].Title)
	repo.AssertNumberOfCalls(t, "Save", 1)
	repo.AssertExpectations(t)
	provider.AssertExpectations(t)
}

// TestSearchBooksUseCase_ProviderResultMapsAllFields pins the provider
// result → aggregate mapping: every search-result field lands on the
// cached aggregate, including authors and page count.
func TestSearchBooksUseCase_ProviderResultMapsAllFields(t *testing.T) {
	repo := new(MockBookRepository)
	provider := new(MockBookProvider)

	repo.On("SearchByTitle", mock.Anything, "q", 5).Return([]*domain.Book{}, nil)
	provider.On("SearchBooks", mock.Anything, "q", 1, 5).Return([]ports.BookSearchResult{
		{
			BookId:        "vol-1",
			Title:         "The Hobbit",
			Authors:       []string{"J.R.R. Tolkien"},
			Isbn:          "9780547928227",
			PageCount:     300,
			CoverUrl:      "https://books.google.com/c.jpg",
			Publisher:     "Houghton Mifflin",
			PublishedDate: "1937-09-21",
			Description:   "Bilbo Baggins is a hobbit.",
			Genre:         "Fantasy",
		},
	}, nil)
	repo.On("Save", mock.Anything, mock.MatchedBy(func(b *domain.Book) bool {
		return b.BookId.String() == "vol-1" && b.Genre == "Fantasy" && len(b.Authors) == 1
	})).Return(nil)

	uc := NewSearchBooksUseCase(repo, provider)
	got, err := uc.Execute(context.Background(), "q", 1, 5)

	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, []string{"J.R.R. Tolkien"}, got[0].Authors)
	assert.Equal(t, "9780547928227", got[0].Isbn)
	assert.Equal(t, 300, got[0].PageCount)
	assert.Equal(t, "Houghton Mifflin", got[0].Publisher)
	assert.Equal(t, "1937-09-21", got[0].PublishedDate)
	assert.Equal(t, "Bilbo Baggins is a hobbit.", got[0].Description)
	assert.Equal(t, "Fantasy", got[0].Genre)
	repo.AssertExpectations(t)
	provider.AssertExpectations(t)
}
