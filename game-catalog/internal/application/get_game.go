package application

import (
	"context"
	"fmt"
	"time"

	"github.com/lorebase/lorebase-backend/game-catalog/internal/domain"
	"github.com/lorebase/lorebase-backend/game-catalog/internal/ports"
)

// GetGameUseCase returns a single game by id, consulting the cache first
// and falling back to the upstream provider when the cache is missing or
// stale. When the cache is stale and the provider fails, the stale cache
// is returned as a best-effort response. GetGamesByIDs is the bulk
// counterpart: it batches reads from the cache and, for missing or
// stale rows, refreshes from the provider in the background.
type GetGameUseCase struct {
	repository         ports.GameRepository
	provider           ports.GameMetadataProvider
	stalenessThreshold time.Duration
	backgroundTimeout  time.Duration
}

// NewGetGameUseCase wires the use case. ttlDays controls the staleness
// window: cached records older than ttlDays are considered stale and
// trigger a refresh.
func NewGetGameUseCase(repository ports.GameRepository, provider ports.GameMetadataProvider, ttlDays int) *GetGameUseCase {
	return &GetGameUseCase{
		repository:         repository,
		provider:           provider,
		stalenessThreshold: time.Duration(ttlDays) * 24 * time.Hour,
		backgroundTimeout:  10 * time.Second,
	}
}

// Execute returns the game with the given id, refreshing from the
// provider when the cache is missing or stale. When both the cache and
// provider fail, the cache error (if any) is reported; otherwise the
// provider error is propagated.
func (uc *GetGameUseCase) Execute(ctx context.Context, id string, locale string) (*domain.Game, error) {
	_ = locale // locale is accepted for symmetry with movie-catalog; the
	// provider interface used here does not yet accept it.
	gameID := domain.NewGameId(id)

	cached, cacheErr := uc.repository.GetById(ctx, gameID)
	cacheOK := cacheErr == nil && cached != nil
	cacheFresh := cacheOK && cached.BackdropResolved && time.Since(cached.LastUpdated) <= uc.stalenessThreshold

	if cacheOK && cacheFresh {
		return cached, nil
	}

	// Cache miss (including a repository that has no row for this id):
	// fall back to the provider. A NotFound from the repository means
	// "not cached yet" — the repository never persists negative entries,
	// so honouring it as authoritative would 404 every detail request on
	// a cold/empty table forever. The provider returns a typed NotFound
	// only when the upstream really has no such game, which then
	// propagates as a 404.
	refreshed, providerErr := uc.refreshFromProvider(ctx, id)
	if providerErr != nil {
		if cacheOK {
			fmt.Printf("[get_game] provider fetch failed, returning stale cache for gameId=%s: %v\n", id, providerErr)
			return cached, nil
		}
		return nil, providerErr
	}
	return refreshed, nil
}

// GetGamesByIDs returns a map of game id to *domain.Game for the given
// ids. Missing rows are fetched from the provider inline; stale rows
// are refreshed in the background. The returned map is keyed by the
// original (string) id so callers can look up directly.
func (uc *GetGameUseCase) GetGamesByIDs(ctx context.Context, ids []string, locale string) (map[string]*domain.Game, error) {
	_ = locale
	if len(ids) == 0 {
		return map[string]*domain.Game{}, nil
	}

	// Duplicate ids (e.g. duplicated tracking rows for the same game)
	// would otherwise reach DynamoDB BatchGetItem, which rejects duplicate
	// keys and fails the whole batch — blanking the entire dashboard
	// section. Collapse them before querying.
	ids = dedupeStrings(ids)

	domainIDs := make([]domain.GameId, len(ids))
	for i, id := range ids {
		domainIDs[i] = domain.NewGameId(id)
	}

	dbResults, err := uc.repository.BatchGetByIDs(ctx, domainIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to batch get games: %w", err)
	}

	result := make(map[string]*domain.Game, len(ids))
	for _, id := range ids {
		gameID := domain.NewGameId(id)
		cached, found := dbResults[gameID]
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

func (uc *GetGameUseCase) refreshFromProvider(ctx context.Context, providerGameID string) (*domain.Game, error) {
	game, err := uc.provider.GetGameDetails(ctx, providerGameID)
	if err != nil {
		return nil, err
	}
	if saveErr := uc.repository.Save(ctx, game); saveErr != nil {
		fmt.Printf("[get_game] Save error after provider fetch for gameId=%s: %v\n", providerGameID, saveErr)
		return nil, saveErr
	}
	return game, nil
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
