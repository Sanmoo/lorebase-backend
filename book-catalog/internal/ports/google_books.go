package ports

import (
	"context"

	"github.com/lorebase/lorebase-backend/book-catalog/internal/domain"
)

// BookSearchResult is the lightweight projection returned by an upstream
// book metadata provider (Google Books). The fields are designed to map
// directly onto a domain.Book so that search and detail providers can
// share the same shape.
type BookSearchResult struct {
	BookId        string
	Title         string
	Authors       []string
	Isbn          string
	PageCount     int
	CoverUrl      string
	Publisher     string
	PublishedDate string
	Description   string
	Genre         string
}

// BookMetadataProvider abstracts the external book metadata source. The
// book-catalog service uses Google Books in production, but the
// application layer depends only on this interface so use cases can be
// unit-tested with in-memory fakes.
type BookMetadataProvider interface {
	// SearchBooks queries the upstream provider for books matching the
	// supplied free-text query (title, author, ISBN, subject). page is
	// one-indexed and limit bounds the number of results returned.
	SearchBooks(ctx context.Context, query string, page, limit int) ([]BookSearchResult, error)

	// GetBookDetails fetches a full domain.Book by the provider's id
	// (the Google Books volume id). Implementations are expected to
	// return a not-found error for unknown ids and to copy any returned
	// slices so the result is safe for the caller to mutate.
	GetBookDetails(ctx context.Context, providerBookId string) (*domain.Book, error)
}
