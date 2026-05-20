package infrastructure

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	sharedaws "github.com/lorebase/lorebase-backend/shared/pkg/aws"
	"github.com/lorebase/lorebase-backend/social-context/internal/ports"
)

type MediaCatalogClient struct {
	lambdaClient     *sharedaws.LambdaClient
	seriesCatalogURL string
	movieCatalogURL  string
}

func NewMediaCatalogClient(lambdaClient *sharedaws.LambdaClient, seriesCatalogURL, movieCatalogURL string) ports.MediaCatalogClient {
	return &MediaCatalogClient{lambdaClient: lambdaClient, seriesCatalogURL: seriesCatalogURL, movieCatalogURL: movieCatalogURL}
}

func (c *MediaCatalogClient) BatchGetMedia(ctx context.Context, refs []ports.MediaReference) (map[string]ports.MediaDetails, error) {
	out := make(map[string]ports.MediaDetails)
	seriesIDs := uniqueIDs(refs, "SERIES")
	movieIDs := uniqueIDs(refs, "MOVIE")
	if len(seriesIDs) > 0 && c.seriesCatalogURL != "" {
		if err := c.fetchSeries(ctx, seriesIDs, out); err != nil {
			return nil, err
		}
	}
	if len(movieIDs) > 0 && c.movieCatalogURL != "" {
		if err := c.fetchMovies(ctx, movieIDs, out); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func uniqueIDs(refs []ports.MediaReference, mediaType string) []string {
	seen := map[string]bool{}
	ids := []string{}
	for _, ref := range refs {
		if strings.EqualFold(ref.MediaType, mediaType) && ref.MediaId != "" && !seen[ref.MediaId] {
			seen[ref.MediaId] = true
			ids = append(ids, ref.MediaId)
		}
	}
	return ids
}

func (c *MediaCatalogClient) fetchSeries(ctx context.Context, ids []string, out map[string]ports.MediaDetails) error {
	body, err := c.lambdaClient.Invoke(ctx, c.seriesCatalogURL, http.MethodGet, "/series", map[string]string{"ids": strings.Join(ids, ",")}, nil, nil)
	if err != nil {
		return fmt.Errorf("failed to batch get series: %w", err)
	}
	var resp struct {
		Series []struct {
			SeriesID   string `json:"seriesId"`
			Title      string `json:"title"`
			PosterPath string `json:"posterPath"`
		} `json:"series"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return fmt.Errorf("failed to parse series batch: %w", err)
	}
	for _, s := range resp.Series {
		out[ports.MediaKey("SERIES", s.SeriesID)] = ports.MediaDetails{MediaId: s.SeriesID, MediaType: "SERIES", Title: s.Title, PosterUrl: s.PosterPath}
	}
	return nil
}

func (c *MediaCatalogClient) fetchMovies(ctx context.Context, ids []string, out map[string]ports.MediaDetails) error {
	body, err := c.lambdaClient.Invoke(ctx, c.movieCatalogURL, http.MethodGet, "/movies", map[string]string{"ids": strings.Join(ids, ",")}, nil, nil)
	if err != nil {
		return fmt.Errorf("failed to batch get movies: %w", err)
	}
	var resp struct {
		Movies []struct {
			MovieID    string `json:"movieId"`
			Title      string `json:"title"`
			PosterPath string `json:"posterPath"`
		} `json:"movies"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return fmt.Errorf("failed to parse movie batch: %w", err)
	}
	for _, m := range resp.Movies {
		out[ports.MediaKey("MOVIE", m.MovieID)] = ports.MediaDetails{MediaId: m.MovieID, MediaType: "MOVIE", Title: m.Title, PosterUrl: m.PosterPath}
	}
	return nil
}
