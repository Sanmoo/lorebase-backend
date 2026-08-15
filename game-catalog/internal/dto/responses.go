package dto

import "github.com/lorebase/lorebase-backend/game-catalog/internal/domain"

// GameResponse is the public projection of a single game record sent over
// the API. The struct uses `omitempty` for fields that are optional or
// may be missing for sparsely-populated games (e.g. no summary).
type GameResponse struct {
	GameId      string   `json:"gameId"`
	Title       string   `json:"title"`
	Summary     string   `json:"summary,omitempty"`
	Genre       string   `json:"genre,omitempty"`
	CoverUrl    string   `json:"coverUrl,omitempty"`
	BackdropUrl string   `json:"backdropUrl,omitempty"`
	ReleaseDate string   `json:"releaseDate,omitempty"`
	Platforms   []string `json:"platforms,omitempty"`
	Developer   string   `json:"developer,omitempty"`
	Publisher   string   `json:"publisher,omitempty"`
	Franchise   string   `json:"franchise,omitempty"`
	GameModes   []string `json:"gameModes,omitempty"`
}

// SearchResponse is the body returned for game search requests. Items is
// the list of hits, Query echoes the original query, Count is the number
// of items returned, and Page/Limit capture the pagination state used
// when querying the upstream provider.
type SearchResponse struct {
	Items []GameResponse `json:"items"`
	Query string         `json:"query"`
	Count int            `json:"count"`
	Page  int            `json:"page"`
	Limit int            `json:"limit"`
}

// GameBatchResponse wraps multiple GameResponses for batch-fetch
// endpoints (e.g. GET /games?ids=...). It is keyed by the JSON field
// "games" to keep the response shape stable across consumers.
type GameBatchResponse struct {
	Games []GameResponse `json:"games"`
}

// ValidateResponse is the body returned for media validation lookups
// (e.g. GET /validate?mediaId=...). Exists indicates whether the
// supplied id is known to the catalogue.
type ValidateResponse struct {
	Exists bool `json:"exists"`
}

// FromDomain projects a domain.Game onto its public GameResponse form.
// It returns nil for a nil game and defensively copies the Platforms
// and GameModes slices so the response can be safely mutated by the
// caller without leaking the domain's backing arrays.
func FromDomain(g *domain.Game) *GameResponse {
	if g == nil {
		return nil
	}
	return &GameResponse{
		GameId:      g.GameId.String(),
		Title:       g.Title,
		Summary:     g.Summary,
		Genre:       g.Genre,
		CoverUrl:    g.CoverUrl,
		BackdropUrl: g.BackdropUrl,
		ReleaseDate: g.ReleaseDate,
		Platforms:   append([]string(nil), g.Platforms...),
		Developer:   g.Developer,
		Publisher:   g.Publisher,
		Franchise:   g.Franchise,
		GameModes:   append([]string(nil), g.GameModes...),
	}
}
