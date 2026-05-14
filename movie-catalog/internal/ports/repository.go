package ports

import (
	"context"
	"github.com/lorebase/lorebase-backend/movie-catalog/internal/domain"
)

type MovieRepository interface {
	GetById(ctx context.Context, id domain.MovieId) (*domain.Movie, error)
	SearchByTitle(ctx context.Context, query string, limit int) ([]*domain.Movie, error)
	SearchByGenre(ctx context.Context, genre domain.Genre, limit int) ([]*domain.Movie, error)
	BatchGetByIDs(ctx context.Context, ids []domain.MovieId) (map[domain.MovieId]*domain.Movie, error)
	Save(ctx context.Context, movie *domain.Movie) error
	Delete(ctx context.Context, id domain.MovieId) error
}
