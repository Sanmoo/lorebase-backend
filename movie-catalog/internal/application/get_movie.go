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
	if cacheErr == nil && !movie.NeedsMetadataEnrichment(locale) && time.Since(movie.LastUpdated) <= uc.stalenessThreshold {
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

func (uc *GetMovieUseCase) GetMoviesByIDs(ctx context.Context, ids []string, locale string) (map[string]*domain.Movie, error) {
	if len(ids) == 0 {
		return map[string]*domain.Movie{}, nil
	}

	// Duplicate ids (e.g. duplicated tracking rows for the same movie)
	// would otherwise reach DynamoDB BatchGetItem, which rejects duplicate
	// keys and fails the whole batch — blanking the entire dashboard
	// section. Collapse them before querying.
	ids = dedupeStrings(ids)

	domainIDs := make([]domain.MovieId, len(ids))
	for i, id := range ids {
		domainIDs[i] = domain.NewMovieId(id)
	}

	dbResults, err := uc.repository.BatchGetByIDs(ctx, domainIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to batch get movies: %w", err)
	}

	result := make(map[string]*domain.Movie, len(ids))
	for _, id := range ids {
		movieID := domain.NewMovieId(id)
		movie, found := dbResults[movieID]
		if !found {
			fetched, err := uc.refreshFromTmdb(ctx, id, locale)
			if err != nil {
				continue
			}
			result[id] = fetched
			continue
		}

		if movie.NeedsMetadataEnrichment(locale) {
			enriched, enrichErr := uc.refreshFromTmdb(ctx, id, locale)
			if enrichErr == nil {
				result[id] = enriched
				continue
			}
			result[id] = movie
			continue
		}

		if time.Since(movie.LastUpdated) > uc.stalenessThreshold {
			go func(mid string) {
				bgCtx, cancel := context.WithTimeout(context.Background(), uc.backgroundTimeout)
				defer cancel()
				uc.refreshFromTmdb(bgCtx, mid, locale)
			}(id)
		}

		result[id] = movie
	}

	return result, nil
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

// dedupeStrings returns a copy of ids without duplicates, preserving the
// first-occurrence order.
func dedupeStrings(ids []string) []string {
	seen := make(map[string]struct{}, len(ids))
	unique := make([]string, 0, len(ids))
	for _, id := range ids {
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		unique = append(unique, id)
	}
	return unique
}
