package infrastructure

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/lorebase/lorebase-backend/series-catalog/internal/domain"
	"github.com/lorebase/lorebase-backend/series-catalog/internal/ports"
)

const (
	tmdbBaseURL       = "https://api.themoviedb.org/3"
	tmdbPosterBaseURL = "https://image.tmdb.org/t/p/w500"
)

type HttpTmdbClient struct {
	apiKey     string
	httpClient *http.Client
}

func NewHttpTmdbClient(apiKey string) ports.TmdbClient {
	return &HttpTmdbClient{
		apiKey: apiKey,
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

type tmdbSearchResult struct {
	Id          int    `json:"id"`
	Title       string `json:"name"`
	Description string `json:"overview"`
	GenreIds    []int  `json:"genre_ids"`
	PosterPath  string `json:"poster_path"`
}

type tmdbSearchResponse struct {
	Results []tmdbSearchResult `json:"results"`
}

type tmdbSeriesDetails struct {
	Id           int    `json:"id"`
	Title        string `json:"name"`
	Description  string `json:"overview"`
	Genres       []struct {
		Id   int    `json:"id"`
		Name string `json:"name"`
	} `json:"genres"`
	NumberOfSeasons int    `json:"number_of_seasons"`
	PosterPath      string `json:"poster_path"`
}

// isJWT detects if the key is a TMDB v4 access token (JWT format)
func (c *HttpTmdbClient) isJWT() bool {
	return strings.HasPrefix(c.apiKey, "eyJ")
}

// newTmdbRequest creates an HTTP request for TMDB, handling both v3 (api_key) and v4 (Bearer token) auth
func (c *HttpTmdbClient) newTmdbRequest(ctx context.Context, path string, queryParams map[string]string) (*http.Request, error) {
	var url string
	if c.isJWT() {
		// v4 auth: use Bearer token header, no api_key in query
		url = fmt.Sprintf("%s%s?language=pt-BR", tmdbBaseURL, path)
		for k, v := range queryParams {
			url = url + "&" + k + "=" + v
		}
	} else {
		// v3 auth: api_key in query string
		url = fmt.Sprintf("%s%s?api_key=%s&language=pt-BR", tmdbBaseURL, path, c.apiKey)
		for k, v := range queryParams {
			url = url + "&" + k + "=" + v
		}
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	if c.isJWT() {
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
		req.Header.Set("Content-Type", "application/json;charset=utf-8")
	}

	return req, nil
}

func (c *HttpTmdbClient) SearchSeries(ctx context.Context, query string) ([]ports.TmdbSearchResult, error) {
	req, err := c.newTmdbRequest(ctx, "/search/tv", map[string]string{
		"query": query,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("TMDB API returned status %d", resp.StatusCode)
	}

	var tmdbResp tmdbSearchResponse
	if err := json.NewDecoder(resp.Body).Decode(&tmdbResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	results := make([]ports.TmdbSearchResult, len(tmdbResp.Results))
	for i, r := range tmdbResp.Results {
		results[i] = ports.TmdbSearchResult{
			Id:          r.Id,
			Title:       r.Title,
			Description: r.Description,
			Genre:       c.mapGenreIds(r.GenreIds),
			PosterUrl:   c.buildPosterUrl(r.PosterPath),
		}
	}

	return results, nil
}

func (c *HttpTmdbClient) GetSeriesDetails(ctx context.Context, tmdbId int) (*domain.Series, error) {
	req, err := c.newTmdbRequest(ctx, fmt.Sprintf("/tv/%d", tmdbId), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("TMDB API returned status %d", resp.StatusCode)
	}

	var details tmdbSeriesDetails
	if err := json.NewDecoder(resp.Body).Decode(&details); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	genre := domain.GenreOther
	if len(details.Genres) > 0 {
		genre = c.mapGenreName(details.Genres[0].Name)
	}

	seriesId := domain.NewSeriesId(fmt.Sprintf("tmdb-%d", details.Id))
	posterUrl := c.buildPosterUrl(details.PosterPath)
	tmdbIdStr := fmt.Sprintf("%d", details.Id)

	return domain.NewSeries(
		seriesId,
		details.Title,
		details.Description,
		genre,
		details.NumberOfSeasons,
		posterUrl,
		tmdbIdStr,
	)
}

func (c *HttpTmdbClient) mapGenreIds(ids []int) string {
	if len(ids) == 0 {
		return "Other"
	}
	return string(c.mapGenreId(ids[0]))
}

func (c *HttpTmdbClient) mapGenreId(id int) domain.Genre {
	switch id {
	case 18: // Drama
		return domain.GenreDrama
	case 35: // Comedy
		return domain.GenreComedy
	case 10759: // Action & Adventure
		return domain.GenreAction
	case 10765: // Sci-Fi & Fantasy
		return domain.GenreSciFi
	case 27, 53: // Horror, Thriller
		return domain.GenreHorror
	case 10749: // Romance
		return domain.GenreRomance
	default:
		return domain.GenreOther
	}
}

func (c *HttpTmdbClient) mapGenreName(name string) domain.Genre {
	switch name {
	case "Drama":
		return domain.GenreDrama
	case "Comedy":
		return domain.GenreComedy
	case "Action", "Action & Adventure":
		return domain.GenreAction
	case "Science Fiction", "Sci-Fi & Fantasy":
		return domain.GenreSciFi
	case "Horror", "Thriller":
		return domain.GenreHorror
	case "Romance":
		return domain.GenreRomance
	default:
		return domain.GenreOther
	}
}

func (c *HttpTmdbClient) buildPosterUrl(posterPath string) string {
	if posterPath == "" {
		return ""
	}
	return tmdbPosterBaseURL + posterPath
}
