package application

import (
	"context"

	"github.com/lorebase/lorebase-backend/game-catalog/internal/domain"
	"github.com/lorebase/lorebase-backend/game-catalog/internal/ports"
	"github.com/stretchr/testify/mock"
)

// MockGameRepository is a testify mock of ports.GameRepository used by
// the use-case unit tests.
type MockGameRepository struct {
	mock.Mock
}

func (m *MockGameRepository) GetById(ctx context.Context, id domain.GameId) (*domain.Game, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Game), args.Error(1)
}

func (m *MockGameRepository) SearchByTitle(ctx context.Context, query string, limit int) ([]*domain.Game, error) {
	args := m.Called(ctx, query, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.Game), args.Error(1)
}

func (m *MockGameRepository) BatchGetByIDs(ctx context.Context, ids []domain.GameId) (map[domain.GameId]*domain.Game, error) {
	args := m.Called(ctx, ids)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[domain.GameId]*domain.Game), args.Error(1)
}

func (m *MockGameRepository) Save(ctx context.Context, game *domain.Game) error {
	args := m.Called(ctx, game)
	return args.Error(0)
}

// MockGameProvider is a testify mock of ports.GameMetadataProvider used
// by the use-case unit tests.
type MockGameProvider struct {
	mock.Mock
}

func (m *MockGameProvider) SearchGames(ctx context.Context, query string, page, limit int) ([]ports.GameSearchResult, error) {
	args := m.Called(ctx, query, page, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]ports.GameSearchResult), args.Error(1)
}

func (m *MockGameProvider) GetGameDetails(ctx context.Context, providerGameId string) (*domain.Game, error) {
	args := m.Called(ctx, providerGameId)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Game), args.Error(1)
}
