package ports

import (
	"context"
	"github.com/lorebase/lorebase-backend/series-catalog/internal/domain"
)

type SeriesRepository interface {
	GetById(ctx context.Context, id domain.SeriesId) (*domain.Series, error)
	SearchByTitle(ctx context.Context, query string, limit int) ([]*domain.Series, error)
	SearchByGenre(ctx context.Context, genre domain.Genre, limit int) ([]*domain.Series, error)
	Save(ctx context.Context, series *domain.Series) error
	Delete(ctx context.Context, id domain.SeriesId) error
}
