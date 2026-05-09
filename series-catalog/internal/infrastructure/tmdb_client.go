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
	tmdbBaseURL         = "https://api.themoviedb.org/3"
	tmdbPosterBaseURL   = "https://image.tmdb.org/t/p/w500"
	tmdbBackdropBaseURL = "https://image.tmdb.org/t/p/w1280"
)

type HttpTmdbClient struct {
	apiKey     string
	httpClient *http.Client
	baseURL    string
}

func NewHttpTmdbClient(apiKey string) ports.TmdbClient {
	return &HttpTmdbClient{
		apiKey:  apiKey,
		baseURL: tmdbBaseURL,
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

type tmdbSearchResult struct {
	Id            int      `json:"id"`
	Title         string   `json:"name"`
	Description   string   `json:"overview"`
	GenreIds      []int    `json:"genre_ids"`
	PosterPath    string   `json:"poster_path"`
	BackdropPath  string   `json:"backdrop_path"`
	FirstAirDate  string   `json:"first_air_date"`
	VoteAverage   float64  `json:"vote_average"`
	VoteCount     int      `json:"vote_count"`
	Popularity    float64  `json:"popularity"`
	OriginCountry []string `json:"origin_country"`
}

type tmdbSearchResponse struct {
	Results []tmdbSearchResult `json:"results"`
}

type tmdbSeriesDetails struct {
	Id          int    `json:"id"`
	Title       string `json:"name"`
	Description string `json:"overview"`
	Genres      []struct {
		Id   int    `json:"id"`
		Name string `json:"name"`
	} `json:"genres"`
	NumberOfSeasons int    `json:"number_of_seasons"`
	PosterPath      string `json:"poster_path"`
	BackdropPath    string `json:"backdrop_path"`
	FirstAirDate    string `json:"first_air_date"`
	Networks        []struct {
		Name string `json:"name"`
	} `json:"networks"`
	Status           string   `json:"status"`
	VoteAverage      float64  `json:"vote_average"`
	VoteCount        int      `json:"vote_count"`
	Popularity       float64  `json:"popularity"`
	OriginCountry    []string `json:"origin_country"`
	EpisodeRunTime   []int    `json:"episode_run_time"`
	NumberOfEpisodes int      `json:"number_of_episodes"`
	CreatedBy        []struct {
		Name string `json:"name"`
	} `json:"created_by"`
	Type             string              `json:"type"`
	LastEpisodeToAir *tmdbEpisodeAirInfo `json:"last_episode_to_air"`
	NextEpisodeToAir *tmdbEpisodeAirInfo `json:"next_episode_to_air"`
}

type tmdbEpisodeAirInfo struct {
	AirDate       string `json:"air_date"`
	EpisodeNumber int    `json:"episode_number"`
	SeasonNumber  int    `json:"season_number"`
	Name          string `json:"name"`
	Overview      string `json:"overview"`
}

// isJWT detects if the key is a TMDB v4 access token (JWT format)
func (c *HttpTmdbClient) isJWT() bool {
	return strings.HasPrefix(c.apiKey, "eyJ")
}

// newTmdbRequest creates an HTTP request for TMDB, handling both v3 (api_key) and v4 (Bearer token) auth
func (c *HttpTmdbClient) resolveLanguage(locale string) string {
	if locale == "" {
		return "pt-BR"
	}
	return locale
}

func (c *HttpTmdbClient) newTmdbRequest(ctx context.Context, path string, queryParams map[string]string, locale string) *http.Request {
	var url string
	if c.isJWT() {
		// v4 auth: use Bearer token header, no api_key in query
		url = fmt.Sprintf("%s%s?language=%s", c.baseURL, path, locale)
		for k, v := range queryParams {
			url = url + "&" + k + "=" + v
		}
	} else {
		// v3 auth: api_key in query string
		url = fmt.Sprintf("%s%s?api_key=%s&language=%s", c.baseURL, path, c.apiKey, locale)
		for k, v := range queryParams {
			url = url + "&" + k + "=" + v
		}
	}

	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)

	if c.isJWT() {
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
		req.Header.Set("Content-Type", "application/json;charset=utf-8")
	}

	return req
}

func (c *HttpTmdbClient) SearchSeries(ctx context.Context, query string, locale string) ([]ports.TmdbSearchResult, error) {
	lang := c.resolveLanguage(locale)
	req := c.newTmdbRequest(ctx, "/search/tv", map[string]string{
		"query": query,
	}, lang)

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
			Id:            r.Id,
			Title:         r.Title,
			Description:   r.Description,
			Genre:         c.mapGenreIds(r.GenreIds),
			PosterUrl:     c.buildPosterUrl(r.PosterPath),
			BackdropUrl:   c.buildBackdropUrl(r.BackdropPath),
			FirstAirDate:  r.FirstAirDate,
			VoteAverage:   r.VoteAverage,
			VoteCount:     r.VoteCount,
			Popularity:    r.Popularity,
			OriginCountry: r.OriginCountry,
		}
	}

	return results, nil
}

func (c *HttpTmdbClient) GetSeriesDetails(ctx context.Context, tmdbId int, locale string) (*domain.Series, error) {
	lang := c.resolveLanguage(locale)
	req := c.newTmdbRequest(ctx, fmt.Sprintf("/tv/%d", tmdbId), nil, lang)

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

	seriesId := domain.NewSeriesId(fmt.Sprintf("%d", details.Id))
	posterUrl := c.buildPosterUrl(details.PosterPath)
	backdropUrl := c.buildBackdropUrl(details.BackdropPath)
	tmdbIdStr := fmt.Sprintf("%d", details.Id)
	createdBy := make([]string, len(details.CreatedBy))
	for i, creator := range details.CreatedBy {
		createdBy[i] = creator.Name
	}

	networks := make([]string, len(details.Networks))
	for i, n := range details.Networks {
		networks[i] = n.Name
	}

	series, err := domain.NewSeries(
		seriesId,
		details.Title,
		details.Description,
		genre,
		details.NumberOfSeasons,
		posterUrl,
		backdropUrl,
		details.FirstAirDate,
		networks,
		tmdbIdStr,
		details.Status,
	)
	if err != nil {
		return nil, err
	}

	series.Language = lang
	series.UpdateEnrichment(&domain.TmdbEnrichment{
		VoteAverage:      details.VoteAverage,
		VoteCount:        details.VoteCount,
		Popularity:       details.Popularity,
		OriginCountry:    details.OriginCountry,
		EpisodeRunTime:   details.EpisodeRunTime,
		NumberOfEpisodes: details.NumberOfEpisodes,
		CreatedBy:        createdBy,
		Type:             details.Type,
	})
	if details.LastEpisodeToAir != nil {
		series.TmdbEnrichment.LastEpisodeToAir = &domain.EpisodeAirInfo{
			AirDate:       details.LastEpisodeToAir.AirDate,
			EpisodeNumber: details.LastEpisodeToAir.EpisodeNumber,
			SeasonNumber:  details.LastEpisodeToAir.SeasonNumber,
			Name:          details.LastEpisodeToAir.Name,
			Overview:      details.LastEpisodeToAir.Overview,
		}
	}
	if details.NextEpisodeToAir != nil {
		series.TmdbEnrichment.NextEpisodeToAir = &domain.EpisodeAirInfo{
			AirDate:       details.NextEpisodeToAir.AirDate,
			EpisodeNumber: details.NextEpisodeToAir.EpisodeNumber,
			SeasonNumber:  details.NextEpisodeToAir.SeasonNumber,
			Name:          details.NextEpisodeToAir.Name,
			Overview:      details.NextEpisodeToAir.Overview,
		}
	}

	return series, nil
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

func (c *HttpTmdbClient) buildBackdropUrl(backdropPath string) string {
	if backdropPath == "" {
		return ""
	}
	return tmdbBackdropBaseURL + backdropPath
}
