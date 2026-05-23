package infrastructure

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/lorebase/lorebase-backend/movie-catalog/internal/domain"
	"github.com/lorebase/lorebase-backend/movie-catalog/internal/ports"
)

const (
	tmdbMovieBaseURL   = "https://api.themoviedb.org/3"
	tmdbMovieImageBase = "https://image.tmdb.org/t/p/w500"
)

type TmdbMovieClient struct {
	apiKey     string
	httpClient *http.Client
	baseURL    string
}

func NewTmdbMovieClient(apiKey string) ports.TmdbClient {
	return &TmdbMovieClient{
		apiKey:  apiKey,
		baseURL: tmdbMovieBaseURL,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

type tmdbMovieResult struct {
	Id           int     `json:"id"`
	Title        string  `json:"title"`
	Overview     string  `json:"overview"`
	GenreIds     []int   `json:"genre_ids"`
	PosterPath   string  `json:"poster_path"`
	BackdropPath string  `json:"backdrop_path"`
	ReleaseDate  string  `json:"release_date"`
	VoteAverage  float64 `json:"vote_average"`
	VoteCount    int     `json:"vote_count"`
	Popularity   float64 `json:"popularity"`
}

type tmdbMovieSearchResponse struct {
	Results []tmdbMovieResult `json:"results"`
}

type tmdbMovieDetails struct {
	Id            int         `json:"id"`
	Title         string      `json:"title"`
	Overview      string      `json:"overview"`
	Genres        []tmdbGenre `json:"genres"`
	Runtime       int         `json:"runtime"`
	ReleaseDate   string      `json:"release_date"`
	PosterPath    string      `json:"poster_path"`
	BackdropPath  string      `json:"backdrop_path"`
	VoteAverage   float64     `json:"vote_average"`
	VoteCount     int         `json:"vote_count"`
	Popularity    float64     `json:"popularity"`
	OriginCountry []string    `json:"origin_country"`
	Status        string      `json:"status"`
}

type tmdbGenre struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
}

func (c *TmdbMovieClient) newRequest(ctx context.Context, path string, queryParams map[string]string, locale string) *http.Request {
	var url string
	if c.isJWT() {
		url = fmt.Sprintf("%s%s?language=%s", c.baseURL, path, locale)
		for k, v := range queryParams {
			url += "&" + k + "=" + v
		}
	} else {
		url = fmt.Sprintf("%s%s?api_key=%s&language=%s", c.baseURL, path, c.apiKey, locale)
		for k, v := range queryParams {
			url += "&" + k + "=" + v
		}
	}

	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if c.isJWT() {
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
		req.Header.Set("Content-Type", "application/json;charset=utf-8")
	}
	return req
}

func (c *TmdbMovieClient) isJWT() bool {
	return strings.HasPrefix(c.apiKey, "eyJ")
}

func (c *TmdbMovieClient) SearchMovies(ctx context.Context, query string, locale string) ([]ports.TmdbSearchResult, error) {
	if locale == "" {
		locale = "pt-BR"
	}

	req := c.newRequest(ctx, "/search/movie", map[string]string{"query": query}, locale)
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("TMDB API returned status %d", resp.StatusCode)
	}

	var tmdbResp tmdbMovieSearchResponse
	if err := json.NewDecoder(resp.Body).Decode(&tmdbResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	genreMap := buildGenreMap()
	results := make([]ports.TmdbSearchResult, len(tmdbResp.Results))
	for i, r := range tmdbResp.Results {
		results[i] = ports.TmdbSearchResult{
			Id:          r.Id,
			Title:       r.Title,
			Overview:    r.Overview,
			Genre:       mapGenreIdsToName(r.GenreIds, genreMap),
			PosterUrl:   imagePath(r.PosterPath),
			BackdropUrl: imagePath(r.BackdropPath),
			ReleaseDate: r.ReleaseDate,
			Runtime:     0,
			VoteAverage: r.VoteAverage,
			VoteCount:   r.VoteCount,
			Popularity:  r.Popularity,
		}
	}

	return results, nil
}

func (c *TmdbMovieClient) GetMovieDetails(ctx context.Context, tmdbId int, locale string) (*domain.Movie, error) {
	if locale == "" {
		locale = "pt-BR"
	}

	req := c.newRequest(ctx, fmt.Sprintf("/movie/%d", tmdbId), nil, locale)
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("TMDB API returned status %d", resp.StatusCode)
	}

	var details tmdbMovieDetails
	if err := json.NewDecoder(resp.Body).Decode(&details); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	genre := domain.GenreOther
	if len(details.Genres) > 0 {
		genre = domain.Genre(details.Genres[0].Name)
	}

	movieId := domain.NewMovieId(fmt.Sprintf("%d", details.Id))
	posterUrl := imagePath(details.PosterPath)
	backdropUrl := imagePath(details.BackdropPath)
	tmdbIdStr := fmt.Sprintf("%d", details.Id)

	movie, err := domain.NewMovie(
		movieId,
		details.Title,
		details.Overview,
		genre,
		details.Runtime,
		details.ReleaseDate,
		posterUrl,
		backdropUrl,
		tmdbIdStr,
	)
	if err != nil {
		return nil, err
	}

	movie.Language = locale
	movie.UpdateTmdbMetrics(details.VoteAverage, details.VoteCount, details.Popularity, details.OriginCountry, details.Status)

	return movie, nil
}

func imagePath(path string) string {
	if path == "" {
		return ""
	}
	return tmdbMovieImageBase + path
}

func buildGenreMap() map[int]string {
	return map[int]string{
		28:    "Action",
		12:    "Adventure",
		16:    "Animation",
		35:    "Comedy",
		80:    "Crime",
		99:    "Documentary",
		18:    "Drama",
		10751: "Family",
		14:    "Fantasy",
		36:    "History",
		27:    "Horror",
		10402: "Music",
		9648:  "Mystery",
		10749: "Romance",
		878:   "Sci-Fi",
		10770: "TV Movie",
		53:    "Thriller",
		10752: "War",
		37:    "Western",
	}
}

func mapGenreIdsToName(ids []int, genreMap map[int]string) string {
	if len(ids) == 0 {
		return "Other"
	}
	if name, ok := genreMap[ids[0]]; ok {
		return name
	}
	return "Other"
}
