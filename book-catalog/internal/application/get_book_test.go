package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/lorebase/lorebase-backend/book-catalog/internal/domain"
	sharederrors "github.com/lorebase/lorebase-backend/shared/pkg/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func newTestBook(t *testing.T, id, title string, lastUpdated time.Time) *domain.Book {
	t.Helper()
	b, err := domain.NewBook(
		domain.NewBookId(id),
		title,
		[]string{"Author"},
		"9780547928227",
		300,
		"https://books.google.com/c.jpg",
		"Publisher",
		"2020-01-01",
		"description",
		"Fantasy",
	)
	require.NoError(t, err)
	b.LastUpdated = lastUpdated
	return b
}

func TestGetBookUseCase_FreshCache(t *testing.T) {
	repo := new(MockBookRepository)
	provider := new(MockBookProvider)
	uc := NewGetBookUseCase(repo, provider, 30)

	id := "vol-1"
	fresh := newTestBook(t, id, "The Hobbit", time.Now().UTC())
	repo.On("GetById", mock.Anything, domain.NewBookId(id)).Return(fresh, nil)

	got, err := uc.Execute(context.Background(), id)
	require.NoError(t, err)
	assert.Equal(t, "The Hobbit", got.Title)
	provider.AssertNotCalled(t, "GetBookDetails", mock.Anything, mock.Anything)
	repo.AssertExpectations(t)
}

func TestGetBookUseCase_CacheMissingRefreshesFromProvider(t *testing.T) {
	repo := new(MockBookRepository)
	provider := new(MockBookProvider)
	uc := NewGetBookUseCase(repo, provider, 30)

	id := "vol-1"
	repo.On("GetById", mock.Anything, domain.NewBookId(id)).Return(nil, sharederrors.NewNotFound("Book"))
	fresh := newTestBook(t, id, "From Provider", time.Now().UTC())
	provider.On("GetBookDetails", mock.Anything, id).Return(fresh, nil)
	repo.On("Save", mock.Anything, fresh).Return(nil)

	got, err := uc.Execute(context.Background(), id)
	require.NoError(t, err)
	assert.Equal(t, "From Provider", got.Title)
	repo.AssertExpectations(t)
	provider.AssertExpectations(t)
}

func TestGetBookUseCase_StaleCacheRefreshesFromProvider(t *testing.T) {
	repo := new(MockBookRepository)
	provider := new(MockBookProvider)
	uc := NewGetBookUseCase(repo, provider, 1)

	id := "vol-1"
	stale := newTestBook(t, id, "Stale", time.Now().Add(-25*time.Hour).UTC())
	fresh := newTestBook(t, id, "Fresh", time.Now().UTC())
	repo.On("GetById", mock.Anything, domain.NewBookId(id)).Return(stale, nil)
	provider.On("GetBookDetails", mock.Anything, id).Return(fresh, nil)
	repo.On("Save", mock.Anything, fresh).Return(nil)

	got, err := uc.Execute(context.Background(), id)
	require.NoError(t, err)
	assert.Equal(t, "Fresh", got.Title)
	repo.AssertExpectations(t)
	provider.AssertExpectations(t)
}

func TestGetBookUseCase_StaleCacheProviderFailsReturnsStale(t *testing.T) {
	repo := new(MockBookRepository)
	provider := new(MockBookProvider)
	uc := NewGetBookUseCase(repo, provider, 1)

	id := "vol-1"
	stale := newTestBook(t, id, "Stale", time.Now().Add(-25*time.Hour).UTC())
	repo.On("GetById", mock.Anything, domain.NewBookId(id)).Return(stale, nil)
	provider.On("GetBookDetails", mock.Anything, id).Return(nil, errors.New("google books error"))

	got, err := uc.Execute(context.Background(), id)
	require.NoError(t, err)
	assert.Equal(t, "Stale", got.Title)
	repo.AssertExpectations(t)
	provider.AssertExpectations(t)
}

func TestGetBookUseCase_CacheMissingProviderFailsPropagatesError(t *testing.T) {
	repo := new(MockBookRepository)
	provider := new(MockBookProvider)
	uc := NewGetBookUseCase(repo, provider, 30)

	id := "vol-1"
	repo.On("GetById", mock.Anything, domain.NewBookId(id)).Return(nil, sharederrors.NewNotFound("Book"))
	provider.On("GetBookDetails", mock.Anything, id).Return(nil, errors.New("google books error"))

	got, err := uc.Execute(context.Background(), id)
	require.Error(t, err)
	assert.Nil(t, got)
	repo.AssertExpectations(t)
	provider.AssertExpectations(t)
}

func TestGetBookUseCase_CacheNotFoundFallsBackToProvider(t *testing.T) {
	// A plain (nil, nil) repository result is treated as a cache miss:
	// the provider must be consulted rather than dereferencing nil.
	repo := new(MockBookRepository)
	provider := new(MockBookProvider)
	uc := NewGetBookUseCase(repo, provider, 30)

	id := "vol-1"
	repo.On("GetById", mock.Anything, domain.NewBookId(id)).Return(nil, nil)
	fresh := newTestBook(t, id, "Fetched", time.Now().UTC())
	provider.On("GetBookDetails", mock.Anything, id).Return(fresh, nil)
	repo.On("Save", mock.Anything, fresh).Return(nil)

	got, err := uc.Execute(context.Background(), id)
	require.NoError(t, err)
	assert.Equal(t, "Fetched", got.Title)
	repo.AssertExpectations(t)
	provider.AssertExpectations(t)
}

func TestGetBookUseCase_CacheNotFoundProviderNotFoundReturnsNotFound(t *testing.T) {
	repo := new(MockBookRepository)
	provider := new(MockBookProvider)
	uc := NewGetBookUseCase(repo, provider, 30)

	id := "vol-1"
	repo.On("GetById", mock.Anything, domain.NewBookId(id)).Return(nil, sharederrors.NewNotFound("Book"))
	// The upstream really has no such book: the typed NotFound from
	// the provider must propagate so callers still see a clean 404.
	provider.On("GetBookDetails", mock.Anything, id).Return(nil, sharederrors.NewNotFound("Book"))

	got, err := uc.Execute(context.Background(), id)
	assert.Error(t, err)
	assert.True(t, sharederrors.IsNotFound(err))
	assert.Nil(t, got)
	repo.AssertExpectations(t)
	provider.AssertExpectations(t)
}

func TestGetBookUseCase_SaveErrorAfterRefresh(t *testing.T) {
	repo := new(MockBookRepository)
	provider := new(MockBookProvider)
	uc := NewGetBookUseCase(repo, provider, 30)

	id := "vol-1"
	repo.On("GetById", mock.Anything, domain.NewBookId(id)).Return(nil, errors.New("not found"))
	fresh := newTestBook(t, id, "Fresh", time.Now().UTC())
	provider.On("GetBookDetails", mock.Anything, id).Return(fresh, nil)
	repo.On("Save", mock.Anything, fresh).Return(errors.New("save error"))

	got, err := uc.Execute(context.Background(), id)
	require.Error(t, err)
	assert.Nil(t, got)
	repo.AssertExpectations(t)
	provider.AssertExpectations(t)
}

func TestGetBookUseCase_SaveErrorAfterRefreshStaleFallback(t *testing.T) {
	repo := new(MockBookRepository)
	provider := new(MockBookProvider)
	uc := NewGetBookUseCase(repo, provider, 30)

	id := "vol-1"
	stale := newTestBook(t, id, "Stale", time.Time{})
	repo.On("GetById", mock.Anything, domain.NewBookId(id)).Return(stale, nil)
	fresh := newTestBook(t, id, "Fresh", time.Now().UTC())
	provider.On("GetBookDetails", mock.Anything, id).Return(fresh, nil)
	repo.On("Save", mock.Anything, fresh).Return(errors.New("save error"))

	got, err := uc.Execute(context.Background(), id)
	require.NoError(t, err)
	assert.Equal(t, "Stale", got.Title)
	repo.AssertExpectations(t)
	provider.AssertExpectations(t)
}

func TestGetBookUseCase_GetBooksByIDs_Empty(t *testing.T) {
	repo := new(MockBookRepository)
	provider := new(MockBookProvider)
	uc := NewGetBookUseCase(repo, provider, 30)

	got, err := uc.GetBooksByIDs(context.Background(), nil)
	require.NoError(t, err)
	assert.Empty(t, got)
	repo.AssertNotCalled(t, "BatchGetByIDs", mock.Anything, mock.Anything)
	provider.AssertNotCalled(t, "GetBookDetails", mock.Anything, mock.Anything)
}

// Regression test for the dashboard issue where duplicated tracking rows
// (legacy SK + new SK for the same media) sent duplicate ids to the batch
// endpoint. DynamoDB BatchGetItem rejects duplicate keys, which failed the
// whole batch and blanked the entire dashboard section. Duplicates must be
// collapsed before querying.
func TestGetBookUseCase_GetBooksByIDs_DuplicateIdsSucceed(t *testing.T) {
	repo := new(MockBookRepository)
	provider := new(MockBookProvider)
	uc := NewGetBookUseCase(repo, provider, 30)

	now := time.Now().UTC()
	book1 := newTestBook(t, "1", "Book One", now)
	book2 := newTestBook(t, "2", "Book Two", now)

	repo.On("BatchGetByIDs", mock.Anything, []domain.BookId{domain.NewBookId("1"), domain.NewBookId("2")}).Return(map[domain.BookId]*domain.Book{
		domain.NewBookId("1"): book1,
		domain.NewBookId("2"): book2,
	}, nil)

	got, err := uc.GetBooksByIDs(context.Background(), []string{"1", "1", "2"})
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Len(t, got, 2)
	assert.Equal(t, "Book One", got["1"].Title)
	assert.Equal(t, "Book Two", got["2"].Title)
	repo.AssertExpectations(t)
}

func TestGetBookUseCase_GetBooksByIDs_BatchError(t *testing.T) {
	repo := new(MockBookRepository)
	provider := new(MockBookProvider)
	uc := NewGetBookUseCase(repo, provider, 30)

	repo.On("BatchGetByIDs", mock.Anything, mock.Anything).Return(nil, errors.New("dynamo error"))

	_, err := uc.GetBooksByIDs(context.Background(), []string{"vol-1"})
	require.Error(t, err)
	repo.AssertExpectations(t)
}

func TestGetBookUseCase_GetBooksByIDs_AllCached(t *testing.T) {
	repo := new(MockBookRepository)
	provider := new(MockBookProvider)
	uc := NewGetBookUseCase(repo, provider, 30)

	id1 := "vol-1"
	id2 := "vol-2"
	cached1 := newTestBook(t, id1, "One", time.Now().UTC())
	cached2 := newTestBook(t, id2, "Two", time.Now().UTC())
	repo.On("BatchGetByIDs", mock.Anything, []domain.BookId{domain.NewBookId(id1), domain.NewBookId(id2)}).Return(map[domain.BookId]*domain.Book{
		domain.NewBookId(id1): cached1,
		domain.NewBookId(id2): cached2,
	}, nil)

	got, err := uc.GetBooksByIDs(context.Background(), []string{id1, id2})
	require.NoError(t, err)
	assert.Equal(t, cached1, got[id1])
	assert.Equal(t, cached2, got[id2])
	provider.AssertNotCalled(t, "GetBookDetails", mock.Anything, mock.Anything)
	repo.AssertExpectations(t)
}

func TestGetBookUseCase_GetBooksByIDs_MissingFetchedFromProvider(t *testing.T) {
	repo := new(MockBookRepository)
	provider := new(MockBookProvider)
	uc := NewGetBookUseCase(repo, provider, 30)

	id := "vol-1"
	fresh := newTestBook(t, id, "Fetched", time.Now().UTC())
	repo.On("BatchGetByIDs", mock.Anything, []domain.BookId{domain.NewBookId(id)}).Return(map[domain.BookId]*domain.Book{}, nil)
	provider.On("GetBookDetails", mock.Anything, id).Return(fresh, nil)
	repo.On("Save", mock.Anything, fresh).Return(nil)

	got, err := uc.GetBooksByIDs(context.Background(), []string{id})
	require.NoError(t, err)
	assert.Equal(t, fresh, got[id])
	repo.AssertExpectations(t)
	provider.AssertExpectations(t)
}

func TestGetBookUseCase_GetBooksByIDs_MissingFetchFailsSkips(t *testing.T) {
	repo := new(MockBookRepository)
	provider := new(MockBookProvider)
	uc := NewGetBookUseCase(repo, provider, 30)

	id := "vol-1"
	repo.On("BatchGetByIDs", mock.Anything, mock.Anything).Return(map[domain.BookId]*domain.Book{}, nil)
	provider.On("GetBookDetails", mock.Anything, id).Return(nil, sharederrors.NewNotFound("Book"))

	got, err := uc.GetBooksByIDs(context.Background(), []string{id})
	require.NoError(t, err)
	assert.NotContains(t, got, id)
	repo.AssertExpectations(t)
	provider.AssertExpectations(t)
}

func TestGetBookUseCase_GetBooksByIDs_StaleRefreshesInBackground(t *testing.T) {
	repo := new(MockBookRepository)
	provider := new(MockBookProvider)
	// ttlDays=1 → threshold=24h; cached book is 25h old → stale
	uc := NewGetBookUseCase(repo, provider, 1)

	id := "vol-1"
	stale := newTestBook(t, id, "Stale", time.Now().Add(-25*time.Hour).UTC())
	fresh := newTestBook(t, id, "Fresh", time.Now().UTC())
	repo.On("BatchGetByIDs", mock.Anything, []domain.BookId{domain.NewBookId(id)}).Return(map[domain.BookId]*domain.Book{
		domain.NewBookId(id): stale,
	}, nil)
	// The .Run callback signals the background refresh deterministically
	// instead of polling the mock's call log (which is timing-dependent).
	refreshed := make(chan struct{}, 1)
	provider.On("GetBookDetails", mock.Anything, id).Run(func(mock.Arguments) {
		refreshed <- struct{}{}
	}).Return(fresh, nil)
	repo.On("Save", mock.Anything, fresh).Return(nil)

	got, err := uc.GetBooksByIDs(context.Background(), []string{id})
	require.NoError(t, err)
	assert.Equal(t, stale, got[id])
	select {
	case <-refreshed:
	case <-time.After(time.Second):
		t.Fatal("background refresh never fetched from the provider")
	}
	repo.AssertExpectations(t)
}

func TestGetBookUseCase_GetBooksByIDs_StaleBackgroundRefreshSaveError(t *testing.T) {
	repo := new(MockBookRepository)
	provider := new(MockBookProvider)
	uc := NewGetBookUseCase(repo, provider, 1)

	id := "vol-1"
	stale := newTestBook(t, id, "Stale", time.Now().Add(-25*time.Hour).UTC())
	fresh := newTestBook(t, id, "Fresh", time.Now().UTC())
	repo.On("BatchGetByIDs", mock.Anything, []domain.BookId{domain.NewBookId(id)}).Return(map[domain.BookId]*domain.Book{
		domain.NewBookId(id): stale,
	}, nil)
	refreshed := make(chan struct{}, 1)
	provider.On("GetBookDetails", mock.Anything, id).Run(func(mock.Arguments) {
		refreshed <- struct{}{}
	}).Return(fresh, nil)
	repo.On("Save", mock.Anything, fresh).Return(errors.New("save error"))

	got, err := uc.GetBooksByIDs(context.Background(), []string{id})
	require.NoError(t, err)
	assert.Equal(t, stale, got[id])
	select {
	case <-refreshed:
	case <-time.After(time.Second):
		t.Fatal("background refresh never fetched from the provider")
	}
}

func TestGetBookUseCase_GetBooksByIDs_FetchedFromProviderMissingHasEmptyLastUpdated(t *testing.T) {
	// When the cache returns a record whose LastUpdated is the zero value,
	// the use case should NOT schedule a background refresh (it considers
	// such a record as effectively "no data").
	repo := new(MockBookRepository)
	provider := new(MockBookProvider)
	uc := NewGetBookUseCase(repo, provider, 30)

	id := "vol-1"
	cached := &domain.Book{
		BookId:      domain.NewBookId(id),
		Title:       "EmptyTime",
		LastUpdated: time.Time{},
	}
	repo.On("BatchGetByIDs", mock.Anything, []domain.BookId{domain.NewBookId(id)}).Return(map[domain.BookId]*domain.Book{
		domain.NewBookId(id): cached,
	}, nil)

	got, err := uc.GetBooksByIDs(context.Background(), []string{id})
	require.NoError(t, err)
	assert.Equal(t, cached, got[id])
	provider.AssertNotCalled(t, "GetBookDetails", mock.Anything, mock.Anything)
	repo.AssertExpectations(t)
}
