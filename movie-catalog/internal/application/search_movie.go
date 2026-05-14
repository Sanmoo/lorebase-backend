package application

import (
	"context"
	"fmt"
	"strconv"

	"github.com/lorebase/lorebase-backend/movie-catalog/internal/domain"
	"github.com/lorebase/lorebase-backend/movie-catalog/internal/ports"
)

const placeholderRuntime = 60

type SearchMovieResult struct {
	Movie   *domain.Movie
	TmdbId  int
	Title   string
	InCache bool
}

type SearchMoviesUseCase struct {
	tmdbClient ports.TmdbClient
	repository ports.MovieRepository
}

func NewSearchMoviesUseCase(tmdb ports.TmdbClient, repo ports.MovieRepository) *SearchMoviesUseCase {
	return &SearchMoviesUseCase{
		tmdbClient: tmdb,
		repository: repo,
	}
}

func (uc *SearchMoviesUseCase) Execute(ctx context.Context, query string, limit int, locale string) ([]SearchMovieResult, error) {
	results := make(map[string]SearchMovieResult)

	cachedMovies, err := uc.repository.SearchByTitle(ctx, query, limit)
	if err != nil {
		fmt.Printf("[search_movie] SearchByTitle error: %v\n", err)
	} else {
		for _, movie := range cachedMovies {
			key := movie.MovieId.String()
			if movie.TmdbId != "" {
				key = movie.TmdbId
			}
			results[key] = SearchMovieResult{
				Movie:   movie,
				Title:   movie.Title,
				InCache: true,
			}
		}
	}

	if len(results) < limit {
		tmdbResults, err := uc.tmdbClient.SearchMovies(ctx, query, locale)
		if err != nil {
			fmt.Printf("[search_movie] TMDB search error: %v\n", err)
		} else {
			for _, tr := range tmdbResults {
				tmdbIdStr := strconv.Itoa(tr.Id)
				if _, exists := results[tmdbIdStr]; exists {
					continue
				}

				movieId := domain.NewMovieId(tmdbIdStr)
				runtime := tr.Runtime
				if runtime <= 0 {
					runtime = placeholderRuntime
				}
				movie, err := domain.NewMovie(
					movieId,
					tr.Title,
					tr.Overview,
					domain.Genre(tr.Genre),
					runtime,
					tr.ReleaseDate,
					tr.PosterUrl,
					tr.BackdropUrl,
					tmdbIdStr,
				)
				if err == nil {
					if saveErr := uc.repository.Save(ctx, movie); saveErr != nil {
						fmt.Printf("[search_movie] Save error for new movie tmdbId=%s: %v\n", tmdbIdStr, saveErr)
					}

					results[tmdbIdStr] = SearchMovieResult{
						Movie:   movie,
						TmdbId:  tr.Id,
						Title:   tr.Title,
						InCache: false,
					}
				}
			}
		}
	}

	searchResults := make([]SearchMovieResult, 0, len(results))
	for _, result := range results {
		searchResults = append(searchResults, result)
	}

	if len(searchResults) > limit {
		searchResults = searchResults[:limit]
	}

	return searchResults, nil
}
