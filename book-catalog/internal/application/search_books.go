package application

import (
	"context"
	"fmt"
	"time"

	"github.com/lorebase/lorebase-backend/book-catalog/internal/domain"
	"github.com/lorebase/lorebase-backend/book-catalog/internal/ports"
)

// SearchBooksUseCase implements the cache-first search flow: it asks the
// local repository for hits, supplements with the upstream book metadata
// provider when the cache does not yield enough results, dedupes by
// BookId, and finally truncates to the requested limit. Errors from
// either source are tolerated (logged) so a partial degradation still
// returns whatever results are available.
type SearchBooksUseCase struct {
	repository ports.BookRepository
	provider   ports.BookMetadataProvider
}

// NewSearchBooksUseCase wires a SearchBooksUseCase to its dependencies.
// Both ports are required.
func NewSearchBooksUseCase(repository ports.BookRepository, provider ports.BookMetadataProvider) *SearchBooksUseCase {
	return &SearchBooksUseCase{
		repository: repository,
		provider:   provider,
	}
}

// Execute runs a search for books matching the given free-text query
// (title, author, ISBN, subject). page and limit are passed through to
// the upstream provider. The returned slice is trimmed to at most limit
// entries. Errors from the cache or the provider are logged and never
// propagated; an error-free response with an empty slice is returned
// when both sources fail.
func (uc *SearchBooksUseCase) Execute(ctx context.Context, query string, page, limit int) ([]*domain.Book, error) {
	results := make(map[string]*domain.Book)
	order := make([]string, 0, limit)

	add := func(b *domain.Book) {
		key := b.BookId.String()
		if _, exists := results[key]; exists {
			return
		}
		results[key] = b
		order = append(order, key)
	}

	cached, err := uc.repository.SearchByTitle(ctx, query, limit)
	if err != nil {
		fmt.Printf("[search_books] cache SearchByTitle error: %v\n", err)
	} else {
		for _, b := range cached {
			add(b)
		}
	}

	if len(order) < limit {
		providerResults, err := uc.provider.SearchBooks(ctx, query, page, limit)
		if err != nil {
			fmt.Printf("[search_books] provider SearchBooks error: %v\n", err)
		} else {
			for _, r := range providerResults {
				if r.BookId == "" || r.Title == "" {
					continue
				}
				now := time.Now().UTC()
				b, err := domain.NewBook(
					domain.NewBookId(r.BookId),
					r.Title,
					r.Authors,
					r.Isbn,
					r.PageCount,
					r.CoverUrl,
					r.Publisher,
					r.PublishedDate,
					r.Description,
					r.Genre,
				)
				if err != nil {
					fmt.Printf("[search_books] provider result rejected: %v\n", err)
					continue
				}
				b.LastUpdated = now
				// Cache-as-you-go: persist provider hits so the id
				// materializes as a detail-able row (search and detail share
				// the same id space). Ids already served from the cache are
				// not overwritten. Save failures are tolerated: the result
				// is still returned to the caller.
				if _, exists := results[b.BookId.String()]; !exists {
					if saveErr := uc.repository.Save(ctx, b); saveErr != nil {
						fmt.Printf("[search_books] failed to cache provider result bookId=%s: %v\n", b.BookId.String(), saveErr)
					}
				}
				add(b)
			}
		}
	}

	merged := make([]*domain.Book, 0, len(order))
	for _, key := range order {
		merged = append(merged, results[key])
	}
	if len(merged) > limit {
		merged = merged[:limit]
	}
	return merged, nil
}
