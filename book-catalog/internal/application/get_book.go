package application

import (
	"context"
	"fmt"
	"time"

	"github.com/lorebase/lorebase-backend/book-catalog/internal/domain"
	"github.com/lorebase/lorebase-backend/book-catalog/internal/ports"
)

// GetBookUseCase returns a single book by id, consulting the cache first
// and falling back to the upstream provider when the cache is missing or
// stale. When the cache is stale and the provider fails, the stale cache
// is returned as a best-effort response. GetBooksByIDs is the bulk
// counterpart: it batches reads from the cache and, for missing or
// stale rows, refreshes from the provider in the background.
type GetBookUseCase struct {
	repository         ports.BookRepository
	provider           ports.BookMetadataProvider
	stalenessThreshold time.Duration
	backgroundTimeout  time.Duration
}

// NewGetBookUseCase wires the use case. ttlDays controls the staleness
// window: cached records older than ttlDays are considered stale and
// trigger a refresh.
func NewGetBookUseCase(repository ports.BookRepository, provider ports.BookMetadataProvider, ttlDays int) *GetBookUseCase {
	return &GetBookUseCase{
		repository:         repository,
		provider:           provider,
		stalenessThreshold: time.Duration(ttlDays) * 24 * time.Hour,
		backgroundTimeout:  10 * time.Second,
	}
}

// Execute returns the book with the given id, refreshing from the
// provider when the cache is missing or stale. When both the cache and
// provider fail, the cache error (if any) is reported; otherwise the
// provider error is propagated.
func (uc *GetBookUseCase) Execute(ctx context.Context, id string) (*domain.Book, error) {
	bookID := domain.NewBookId(id)

	cached, cacheErr := uc.repository.GetById(ctx, bookID)
	cacheOK := cacheErr == nil && cached != nil
	cacheFresh := cacheOK && time.Since(cached.LastUpdated) <= uc.stalenessThreshold

	if cacheOK && cacheFresh {
		return cached, nil
	}

	// Cache miss (including a repository that has no row for this id):
	// fall back to the provider. A NotFound from the repository means
	// "not cached yet" — the repository never persists negative entries,
	// so honouring it as authoritative would 404 every detail request on
	// a cold/empty table forever. The provider returns a typed NotFound
	// only when the upstream really has no such book, which then
	// propagates as a 404.
	refreshed, providerErr := uc.refreshFromProvider(ctx, id)
	if providerErr != nil {
		if cacheOK {
			fmt.Printf("[get_book] provider fetch failed, returning stale cache for bookId=%s: %v\n", id, providerErr)
			return cached, nil
		}
		return nil, providerErr
	}
	return refreshed, nil
}

// GetBooksByIDs returns a map of book id to *domain.Book for the given
// ids. Missing rows are fetched from the provider inline; stale rows
// are refreshed in the background. The returned map is keyed by the
// original (string) id so callers can look up directly.
func (uc *GetBookUseCase) GetBooksByIDs(ctx context.Context, ids []string) (map[string]*domain.Book, error) {
	if len(ids) == 0 {
		return map[string]*domain.Book{}, nil
	}

	// Duplicate ids (e.g. duplicated tracking rows for the same book)
	// would otherwise reach DynamoDB BatchGetItem, which rejects duplicate
	// keys and fails the whole batch — blanking the entire dashboard
	// section. Collapse them before querying.
	ids = dedupeStrings(ids)

	domainIDs := make([]domain.BookId, len(ids))
	for i, id := range ids {
		domainIDs[i] = domain.NewBookId(id)
	}

	dbResults, err := uc.repository.BatchGetByIDs(ctx, domainIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to batch get books: %w", err)
	}

	result := make(map[string]*domain.Book, len(ids))
	for _, id := range ids {
		bookID := domain.NewBookId(id)
		cached, found := dbResults[bookID]
		if !found {
			fetched, err := uc.refreshFromProvider(ctx, id)
			if err != nil {
				continue
			}
			result[id] = fetched
			continue
		}

		// Cached records with a zero LastUpdated are treated as
		// "no data"; serve them as-is and do not trigger a refresh.
		if cached.LastUpdated.IsZero() {
			result[id] = cached
			continue
		}

		if time.Since(cached.LastUpdated) > uc.stalenessThreshold {
			// Stale: kick off a background refresh, but serve the
			// cached value now.
			go func(mid string) {
				bgCtx, cancel := context.WithTimeout(context.Background(), uc.backgroundTimeout)
				defer cancel()
				_, _ = uc.refreshFromProvider(bgCtx, mid)
			}(id)
		}

		result[id] = cached
	}

	return result, nil
}

func (uc *GetBookUseCase) refreshFromProvider(ctx context.Context, providerBookID string) (*domain.Book, error) {
	book, err := uc.provider.GetBookDetails(ctx, providerBookID)
	if err != nil {
		return nil, err
	}
	if saveErr := uc.repository.Save(ctx, book); saveErr != nil {
		fmt.Printf("[get_book] Save error after provider fetch for bookId=%s: %v\n", providerBookID, saveErr)
		return nil, saveErr
	}
	return book, nil
}

// dedupeStrings returns a copy of ids without duplicates, preserving the
// first-occurrence order.
func dedupeStrings(ids []string) []string {
	seen := make(map[string]struct{}, len(ids))
	unique := make([]string, 0, len(ids))
	for _, id := range ids {
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		unique = append(unique, id)
	}
	return unique
}
