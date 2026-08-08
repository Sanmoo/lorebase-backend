package ports

import (
	"context"

	"github.com/lorebase/lorebase-backend/book-catalog/internal/domain"
)

// BookRepository is the persistence port for book aggregates. It
// abstracts the underlying storage (DynamoDB) from the application layer
// so use cases can be unit-tested with in-memory fakes.
type BookRepository interface {
	// GetById returns the cached book for the given id, or
	// errors.NewNotFound("Book") when no record exists.
	GetById(ctx context.Context, id domain.BookId) (*domain.Book, error)

	// SearchByTitle performs a best-effort title prefix/substring search
	// against the cached catalogue. Implementations apply the requested
	// limit; a limit of zero is treated as the implementation default.
	SearchByTitle(ctx context.Context, query string, limit int) ([]*domain.Book, error)

	// BatchGetByIDs fetches multiple books in a single round-trip. The
	// returned map is keyed by BookId; missing ids are simply absent
	// from the map. An empty input slice yields an empty (non-nil) map
	// with no error.
	BatchGetByIDs(ctx context.Context, ids []domain.BookId) (map[domain.BookId]*domain.Book, error)

	// Save persists the book aggregate, replacing any existing record
	// with the same id.
	Save(ctx context.Context, book *domain.Book) error
}
