package domain

import (
	"time"

	"github.com/lorebase/lorebase-backend/shared/pkg/errors"
)

// Game is the aggregate root for a single game record. It carries the
// metadata needed to present a game (title, summary, cover, etc.) along with
// platform/mode metadata required by the user-tracking flow.
type Game struct {
	GameId           GameId
	Title            string
	Summary          string
	Genre            string
	CoverUrl         string
	BackdropUrl      string
	BackdropResolved bool
	ReleaseDate      string
	Platforms        []string
	Developer        string
	Publisher        string
	Franchise        string
	GameModes        []string
	IgdbId           string
	LastUpdated      time.Time
}

// NewGame constructs a Game aggregate. The id and title are required.
// Platforms and GameModes are defensively copied so that the caller can
// safely reuse or mutate the input slices without affecting the aggregate.
func NewGame(
	id GameId,
	title, summary, genre, coverUrl, releaseDate string,
	platforms []string,
	developer, publisher, franchise string,
	gameModes []string,
	igdbId string,
) (*Game, error) {
	if id.IsEmpty() {
		return nil, errors.NewValidation("gameId", "cannot be empty")
	}
	if title == "" {
		return nil, errors.NewValidation("title", "cannot be empty")
	}
	return &Game{
		GameId:      id,
		Title:       title,
		Summary:     summary,
		Genre:       genre,
		CoverUrl:    coverUrl,
		ReleaseDate: releaseDate,
		Platforms:   append([]string(nil), platforms...),
		Developer:   developer,
		Publisher:   publisher,
		Franchise:   franchise,
		GameModes:   append([]string(nil), gameModes...),
		IgdbId:      igdbId,
		LastUpdated: time.Now().UTC(),
	}, nil
}

// UpdateMetadata applies a full set of metadata fields to the aggregate,
// defensively copying slice inputs and bumping LastUpdated. Title is
// required and a validation error is returned when empty.
func (g *Game) UpdateMetadata(
	title, summary, genre, coverUrl, releaseDate string,
	platforms []string,
	developer, publisher, franchise string,
	gameModes []string,
) error {
	if title == "" {
		return errors.NewValidation("title", "cannot be empty")
	}
	g.Title = title
	g.Summary = summary
	g.Genre = genre
	g.CoverUrl = coverUrl
	g.ReleaseDate = releaseDate
	g.Platforms = append([]string(nil), platforms...)
	g.Developer = developer
	g.Publisher = publisher
	g.Franchise = franchise
	g.GameModes = append([]string(nil), gameModes...)
	g.LastUpdated = time.Now().UTC()
	return nil
}
