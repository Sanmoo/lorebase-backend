package application

import (
	"context"
	"fmt"
	"time"

	"github.com/lorebase/lorebase-backend/game-catalog/internal/domain"
	"github.com/lorebase/lorebase-backend/game-catalog/internal/ports"
)

// SearchGamesUseCase implements the cache-first search flow: it asks the
// local repository for hits, supplements with the upstream game metadata
// provider when the cache does not yield enough results, dedupes by
// GameId, and finally truncates to the requested limit. Errors from
// either source are tolerated (logged) so a partial degradation still
// returns whatever results are available.
type SearchGamesUseCase struct {
	repository ports.GameRepository
	provider   ports.GameMetadataProvider
}

// NewSearchGamesUseCase wires a SearchGamesUseCase to its dependencies.
// Both ports are required.
func NewSearchGamesUseCase(repository ports.GameRepository, provider ports.GameMetadataProvider) *SearchGamesUseCase {
	return &SearchGamesUseCase{
		repository: repository,
		provider:   provider,
	}
}

// Execute runs a search for games matching the given query. page and
// limit are passed through to the upstream provider. The returned slice
// is trimmed to at most limit entries. Errors from the cache or the
// provider are logged and never propagated; an error-free response with
// an empty slice is returned when both sources fail.
func (uc *SearchGamesUseCase) Execute(ctx context.Context, query string, page, limit int) ([]*domain.Game, error) {
	results := make(map[string]*domain.Game)
	order := make([]string, 0, limit)

	add := func(g *domain.Game) {
		key := g.GameId.String()
		if _, exists := results[key]; exists {
			return
		}
		results[key] = g
		order = append(order, key)
	}

	cached, err := uc.repository.SearchByTitle(ctx, query, limit)
	if err != nil {
		fmt.Printf("[search_games] cache SearchByTitle error: %v\n", err)
	} else {
		for _, g := range cached {
			add(g)
		}
	}

	if len(order) < limit {
		providerResults, err := uc.provider.SearchGames(ctx, query, page, limit)
		if err != nil {
			fmt.Printf("[search_games] provider SearchGames error: %v\n", err)
		} else {
			for _, r := range providerResults {
				if r.GameId == "" || r.Title == "" {
					continue
				}
				now := time.Now().UTC()
				g, err := domain.NewGame(
					domain.NewGameId(r.GameId),
					r.Title,
					r.Summary,
					r.Genre,
					r.CoverUrl,
					r.ReleaseDate,
					r.Platforms,
					r.Developer,
					r.Publisher,
					r.Franchise,
					r.GameModes,
					r.IgdbId,
				)
				if err != nil {
					fmt.Printf("[search_games] provider result rejected: %v\n", err)
					continue
				}
				g.LastUpdated = now
				// Cache-as-you-go: persist provider hits so the id
				// materializes as a detail-able row (search and detail share
				// the same id space). Ids already served from the cache are
				// not overwritten. Save failures are tolerated: the result
				// is still returned to the caller.
				if _, exists := results[g.GameId.String()]; !exists {
					if saveErr := uc.repository.Save(ctx, g); saveErr != nil {
						fmt.Printf("[search_games] failed to cache provider result gameId=%s: %v\n", g.GameId.String(), saveErr)
					}
				}
				add(g)
			}
		}
	}

	merged := make([]*domain.Game, 0, len(order))
	for _, key := range order {
		merged = append(merged, results[key])
	}
	if len(merged) > limit {
		merged = merged[:limit]
	}
	return merged, nil
}
