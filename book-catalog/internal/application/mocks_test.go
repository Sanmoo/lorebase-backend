package application

import (
	"context"

	"github.com/lorebase/lorebase-backend/book-catalog/internal/domain"
	"github.com/lorebase/lorebase-backend/book-catalog/internal/ports"
	"github.com/stretchr/testify/mock"
)

// MockBookRepository is a testify mock of ports.BookRepository used by
// the use-case unit tests.
type MockBookRepository struct {
	mock.Mock
}

func (m *MockBookRepository) GetById(ctx context.Context, id domain.BookId) (*domain.Book, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Book), args.Error(1)
}

func (m *MockBookRepository) SearchByTitle(ctx context.Context, query string, limit int) ([]*domain.Book, error) {
	args := m.Called(ctx, query, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.Book), args.Error(1)
}

func (m *MockBookRepository) BatchGetByIDs(ctx context.Context, ids []domain.BookId) (map[domain.BookId]*domain.Book, error) {
	args := m.Called(ctx, ids)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[domain.BookId]*domain.Book), args.Error(1)
}

func (m *MockBookRepository) Save(ctx context.Context, book *domain.Book) error {
	args := m.Called(ctx, book)
	return args.Error(0)
}

// MockBookProvider is a testify mock of ports.BookMetadataProvider used
// by the use-case unit tests.
type MockBookProvider struct {
	mock.Mock
}

func (m *MockBookProvider) SearchBooks(ctx context.Context, query string, page, limit int) ([]ports.BookSearchResult, error) {
	args := m.Called(ctx, query, page, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]ports.BookSearchResult), args.Error(1)
}

func (m *MockBookProvider) GetBookDetails(ctx context.Context, providerBookId string) (*domain.Book, error) {
	args := m.Called(ctx, providerBookId)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Book), args.Error(1)
}
