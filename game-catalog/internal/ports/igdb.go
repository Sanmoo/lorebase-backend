package ports

import (
	"context"

	"github.com/lorebase/lorebase-backend/game-catalog/internal/domain"
)

// GameSearchResult is the lightweight projection returned by an upstream
// game metadata provider (IGDB/Twitch). The fields are designed to map
// directly onto a domain.Game so that search and detail providers can
// share the same shape.
type GameSearchResult struct {
	GameId      string
	Title       string
	Summary     string
	Genre       string
	CoverUrl    string
	ReleaseDate string
	Platforms   []string
	Developer   string
	Publisher   string
	Franchise   string
	GameModes   []string
	IgdbId      string
}

// GameMetadataProvider abstracts the external game metadata source. The
// game-catalog service uses IGDB in production, but the application layer
// depends only on this interface so use cases can be unit-tested with
// in-memory fakes.
type GameMetadataProvider interface {
	// SearchGames queries the upstream provider for games whose title
	// matches the supplied query. page is one-indexed and limit bounds
	// the number of results returned.
	SearchGames(ctx context.Context, query string, page, limit int) ([]GameSearchResult, error)

	// GetGameDetails fetches a full domain.Game by the provider's id
	// (e.g. the IGDB numeric id). Implementations are expected to
	// populate the LastUpdated timestamp and copy any returned slices
	// so the result is safe for the caller to mutate.
	GetGameDetails(ctx context.Context, providerGameId string) (*domain.Game, error)
}
