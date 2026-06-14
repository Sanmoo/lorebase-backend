package ports

import (
	"context"

	"github.com/lorebase/lorebase-backend/game-catalog/internal/domain"
)

// GameRepository is the persistence port for game aggregates. It abstracts
// the underlying storage (DynamoDB) from the application layer so use
// cases can be unit-tested with in-memory fakes.
type GameRepository interface {
	// GetById returns the cached game for the given id, or
	// errors.NewNotFound("Game") when no record exists.
	GetById(ctx context.Context, id domain.GameId) (*domain.Game, error)

	// SearchByTitle performs a best-effort title prefix/substring search
	// against the cached catalogue. Implementations apply the requested
	// limit; a limit of zero is treated as the implementation default.
	SearchByTitle(ctx context.Context, query string, limit int) ([]*domain.Game, error)

	// BatchGetByIDs fetches multiple games in a single round-trip. The
	// returned map is keyed by GameId; missing ids are simply absent
	// from the map. An empty input slice yields an empty (non-nil) map
	// with no error.
	BatchGetByIDs(ctx context.Context, ids []domain.GameId) (map[domain.GameId]*domain.Game, error)

	// Save persists the game aggregate, replacing any existing record
	// with the same id.
	Save(ctx context.Context, game *domain.Game) error
}
