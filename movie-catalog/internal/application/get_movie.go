package application

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/lorebase/lorebase-backend/movie-catalog/internal/domain"
	"github.com/lorebase/lorebase-backend/movie-catalog/internal/ports"
	"github.com/lorebase/lorebase-backend/shared/pkg/errors"
)

type GetMovieUseCase struct {
	repository         ports.MovieRepository
	tmdbClient         ports.TmdbClient
	stalenessThreshold time.Duration
	backgroundTimeout  time.Duration
}

func NewGetMovieUseCase(repo ports.MovieRepository, tmdb ports.TmdbClient, ttlDays int) *GetMovieUseCase {
	return &GetMovieUseCase{
		repository:         repo,
		tmdbClient:         tmdb,
		stalenessThreshold: time.Duration(ttlDays) * 24 * time.Hour,
		backgroundTimeout:  10 * time.Second,
	}
}

func (uc *GetMovieUseCase) Execute(ctx context.Context, id string, locale string) (*domain.Movie, error) {
	movieID := domain.NewMovieId(id)

	movie, cacheErr := uc.repository.GetById(ctx, movieID)
	if cacheErr == nil && time.Since(movie.LastUpdated) <= uc.stalenessThreshold {
		return movie, nil
	}

	refreshed, tmdbErr := uc.refreshFromTmdb(ctx, id, locale)
	if tmdbErr != nil {
		if cacheErr == nil {
			fmt.Printf("[get_movie] TMDB fetch failed, returning stale cache for movieId=%s: %v\n", id, tmdbErr)
			return movie, nil
		}
		return nil, tmdbErr
	}

	return refreshed, nil
}

func (uc *GetMovieUseCase) refreshFromTmdb(ctx context.Context, movieIdStr string, locale string) (*domain.Movie, error) {
	tmdbId, err := strconv.Atoi(movieIdStr)
	if err != nil {
		return nil, errors.NewValidation("id", "invalid movie ID")
	}

	movie, err := uc.tmdbClient.GetMovieDetails(ctx, tmdbId, locale)
	if err != nil {
		return nil, err
	}

	if saveErr := uc.repository.Save(ctx, movie); saveErr != nil {
		fmt.Printf("[get_movie] Save error after TMDB fetch for movieId=%s: %v\n", movieIdStr, saveErr)
		return movie, saveErr
	}
	return movie, nil
}
