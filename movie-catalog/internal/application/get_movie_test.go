package application

import (
	"context"
	"errors"
	"io"
	"os"
	"testing"
	"time"

	"github.com/lorebase/lorebase-backend/movie-catalog/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestGetMovieUseCase_FromCache(t *testing.T) {
	mockRepo := new(MockMovieRepository)
	mockTmdb := new(MockTmdbClient)
	uc := NewGetMovieUseCase(mockRepo, mockTmdb, 30)

	ctx := context.Background()
	id := "27205"

	freshMovie := &domain.Movie{
		MovieId:     domain.NewMovieId(id),
		Title:       "Inception",
		Overview:    "A mind-bending thriller",
		Genre:       domain.GenreSciFi,
		Runtime:     148,
		ReleaseDate: "2010-07-16",
		PosterUrl:   "/inception.jpg",
		BackdropUrl: "/inception_bg.jpg",
		TmdbId:      id,
		LastUpdated: time.Now().UTC(),
	}

	mockRepo.On("GetById", mock.Anything, domain.NewMovieId(id)).Return(freshMovie, nil)

	result, err := uc.Execute(ctx, id, "en-US")
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "Inception", result.Title)

	mockTmdb.AssertNotCalled(t, "GetMovieDetails", mock.Anything, mock.Anything, mock.Anything)
	mockRepo.AssertExpectations(t)
}

func TestGetMovieUseCase_TMDBFetch(t *testing.T) {
	mockRepo := new(MockMovieRepository)
	mockTmdb := new(MockTmdbClient)
	uc := NewGetMovieUseCase(mockRepo, mockTmdb, 30)

	ctx := context.Background()
	id := "27205"

	mockRepo.On("GetById", mock.Anything, domain.NewMovieId(id)).Return(nil, errors.New("not found"))

	tmdbMovie := &domain.Movie{
		MovieId:     domain.NewMovieId(id),
		Title:       "Inception",
		Overview:    "From TMDB",
		Genre:       domain.GenreSciFi,
		Runtime:     148,
		ReleaseDate: "2010-07-16",
		PosterUrl:   "/inception.jpg",
		BackdropUrl: "/inception_bg.jpg",
		TmdbId:      id,
		LastUpdated: time.Now().UTC(),
	}
	mockTmdb.On("GetMovieDetails", mock.Anything, 27205, "en-US").Return(tmdbMovie, nil)
	mockRepo.On("Save", mock.Anything, tmdbMovie).Return(nil)

	result, err := uc.Execute(ctx, id, "en-US")
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "Inception", result.Title)

	mockTmdb.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

func TestGetMovieUseCase_TMDBError(t *testing.T) {
	mockRepo := new(MockMovieRepository)
	mockTmdb := new(MockTmdbClient)
	uc := NewGetMovieUseCase(mockRepo, mockTmdb, 30)

	ctx := context.Background()
	id := "27205"

	mockRepo.On("GetById", mock.Anything, domain.NewMovieId(id)).Return(nil, errors.New("not found"))
	mockTmdb.On("GetMovieDetails", mock.Anything, 27205, "en-US").Return(nil, errors.New("tmdb API error"))

	result, err := uc.Execute(ctx, id, "en-US")
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "tmdb API error")

	mockTmdb.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

func TestGetMovieUseCase_RefreshFromTmdb_InvalidID(t *testing.T) {
	mockRepo := new(MockMovieRepository)
	mockTmdb := new(MockTmdbClient)
	uc := NewGetMovieUseCase(mockRepo, mockTmdb, 30)

	ctx := context.Background()
	id := "not-a-number"

	mockRepo.On("GetById", mock.Anything, domain.NewMovieId(id)).Return(nil, errors.New("not found"))

	result, err := uc.Execute(ctx, id, "en-US")
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "invalid movie ID")

	mockRepo.AssertExpectations(t)
}

func TestGetMovieUseCase_RefreshFromTmdb_SaveError(t *testing.T) {
	mockRepo := new(MockMovieRepository)
	mockTmdb := new(MockTmdbClient)
	uc := NewGetMovieUseCase(mockRepo, mockTmdb, 30)

	ctx := context.Background()
	id := "27205"

	mockRepo.On("GetById", mock.Anything, domain.NewMovieId(id)).Return(nil, errors.New("not found"))

	tmdbMovie := &domain.Movie{
		MovieId:     domain.NewMovieId(id),
		Title:       "Inception",
		Overview:    "From TMDB",
		Genre:       domain.GenreSciFi,
		Runtime:     148,
		ReleaseDate: "2010-07-16",
		PosterUrl:   "/inception.jpg",
		BackdropUrl: "/inception_bg.jpg",
		TmdbId:      id,
		LastUpdated: time.Now().UTC(),
	}
	mockTmdb.On("GetMovieDetails", mock.Anything, 27205, "en-US").Return(tmdbMovie, nil)
	mockRepo.On("Save", mock.Anything, tmdbMovie).Return(errors.New("save error"))

	// Capture stdout to verify the log message
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	result, err := uc.Execute(ctx, id, "en-US")

	w.Close()
	os.Stdout = old
	out, _ := io.ReadAll(r)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "save error")
	assert.Contains(t, string(out), "[get_movie] Save error after TMDB fetch")

	mockTmdb.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

func TestGetMovieUseCase_RefreshFromTmdb_SaveErrorStaleFallback(t *testing.T) {
	mockRepo := new(MockMovieRepository)
	mockTmdb := new(MockTmdbClient)
	uc := NewGetMovieUseCase(mockRepo, mockTmdb, 30)

	ctx := context.Background()
	id := "27205"

	staleMovie := &domain.Movie{
		MovieId:     domain.NewMovieId(id),
		Title:       "Stale Inception",
		Overview:    "Stale overview",
		Genre:       domain.GenreSciFi,
		Runtime:     148,
		ReleaseDate: "2010-07-16",
		PosterUrl:   "/inception.jpg",
		BackdropUrl: "/inception_bg.jpg",
		TmdbId:      id,
		LastUpdated: time.Time{},
	}

	mockRepo.On("GetById", mock.Anything, domain.NewMovieId(id)).Return(staleMovie, nil)

	tmdbMovie := &domain.Movie{
		MovieId:     domain.NewMovieId(id),
		Title:       "Inception",
		Overview:    "From TMDB",
		Genre:       domain.GenreSciFi,
		Runtime:     148,
		ReleaseDate: "2010-07-16",
		PosterUrl:   "/inception.jpg",
		BackdropUrl: "/inception_bg.jpg",
		TmdbId:      id,
		LastUpdated: time.Now().UTC(),
	}
	mockTmdb.On("GetMovieDetails", mock.Anything, 27205, "en-US").Return(tmdbMovie, nil)
	mockRepo.On("Save", mock.Anything, tmdbMovie).Return(errors.New("save error"))

	result, err := uc.Execute(ctx, id, "en-US")
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "Stale Inception", result.Title)

	mockTmdb.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

func TestGetMovieUseCase_CacheWithinStalenessThreshold(t *testing.T) {
	mockRepo := new(MockMovieRepository)
	mockTmdb := new(MockTmdbClient)
	// ttlDays=1 gives threshold=24h original, 0h (mutant .1) or 23h (mutant .12)
	uc := NewGetMovieUseCase(mockRepo, mockTmdb, 1)

	ctx := context.Background()
	id := "27205"

	// Movie last updated ~23h ago — still within the 24h threshold
	staleMovie := &domain.Movie{
		MovieId:     domain.NewMovieId(id),
		Title:       "Borderline Inception",
		Overview:    "Just within threshold",
		Genre:       domain.GenreSciFi,
		Runtime:     148,
		ReleaseDate: "2010-07-16",
		PosterUrl:   "/inception.jpg",
		BackdropUrl: "/inception_bg.jpg",
		TmdbId:      id,
		LastUpdated: time.Now().Add(-23 * time.Hour).UTC(),
	}

	mockRepo.On("GetById", mock.Anything, domain.NewMovieId(id)).Return(staleMovie, nil)

	result, err := uc.Execute(ctx, id, "en-US")
	assert.NoError(t, err)
	assert.Equal(t, "Borderline Inception", result.Title)

	// Must be served from cache — TMDB should NOT be called
	mockTmdb.AssertNotCalled(t, "GetMovieDetails", mock.Anything, mock.Anything, mock.Anything)
	mockRepo.AssertExpectations(t)
}

func TestGetMovieUseCase_CacheBeyondStalenessThreshold(t *testing.T) {
	mockRepo := new(MockMovieRepository)
	mockTmdb := new(MockTmdbClient)
	// ttlDays=1 gives threshold=24h original, 25h (mutant .14)
	uc := NewGetMovieUseCase(mockRepo, mockTmdb, 1)

	ctx := context.Background()
	id := "27205"

	// Movie last updated ~24.5h ago — beyond the 24h threshold
	staleMovie := &domain.Movie{
		MovieId:     domain.NewMovieId(id),
		Title:       "Stale Inception",
		Overview:    "Beyond threshold",
		Genre:       domain.GenreSciFi,
		Runtime:     148,
		ReleaseDate: "2010-07-16",
		PosterUrl:   "/inception.jpg",
		BackdropUrl: "/inception_bg.jpg",
		TmdbId:      id,
		LastUpdated: time.Now().Add(-24*time.Hour - 30*time.Minute).UTC(),
	}

	mockRepo.On("GetById", mock.Anything, domain.NewMovieId(id)).Return(staleMovie, nil)

	tmdbMovie := &domain.Movie{
		MovieId:     domain.NewMovieId(id),
		Title:       "Fresh Inception",
		Overview:    "Refreshed from TMDB",
		Genre:       domain.GenreSciFi,
		Runtime:     148,
		ReleaseDate: "2010-07-16",
		PosterUrl:   "/inception.jpg",
		BackdropUrl: "/inception_bg.jpg",
		TmdbId:      id,
		LastUpdated: time.Now().UTC(),
	}
	mockTmdb.On("GetMovieDetails", mock.Anything, 27205, "en-US").Return(tmdbMovie, nil)
	mockRepo.On("Save", mock.Anything, tmdbMovie).Return(nil)

	result, err := uc.Execute(ctx, id, "en-US")
	assert.NoError(t, err)
	assert.Equal(t, "Fresh Inception", result.Title)

	mockTmdb.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

func TestGetMovieUseCase_RuntimeZeroTriggersRefresh(t *testing.T) {
	mockRepo := new(MockMovieRepository)
	mockTmdb := new(MockTmdbClient)
	uc := NewGetMovieUseCase(mockRepo, mockTmdb, 30)

	ctx := context.Background()
	id := "27205"

	cachedMovie := &domain.Movie{
		MovieId:     domain.NewMovieId(id),
		Title:       "Cached Inception",
		Genre:       domain.GenreSciFi,
		Runtime:     0,
		TmdbId:      id,
		LastUpdated: time.Now().UTC(),
	}
	tmdbMovie := &domain.Movie{
		MovieId:     domain.NewMovieId(id),
		Title:       "Fresh Inception",
		Genre:       domain.GenreSciFi,
		Runtime:     148,
		TmdbId:      id,
		LastUpdated: time.Now().UTC(),
	}

	mockRepo.On("GetById", mock.Anything, domain.NewMovieId(id)).Return(cachedMovie, nil)
	mockTmdb.On("GetMovieDetails", mock.Anything, 27205, "en-US").Return(tmdbMovie, nil)
	mockRepo.On("Save", mock.Anything, tmdbMovie).Return(nil)

	result, err := uc.Execute(ctx, id, "en-US")
	assert.NoError(t, err)
	assert.Equal(t, 148, result.Runtime)

	mockTmdb.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

func TestGetMovieUseCase_GetMoviesByIDs_RuntimeZeroTriggersRefresh(t *testing.T) {
	mockRepo := new(MockMovieRepository)
	mockTmdb := new(MockTmdbClient)
	uc := NewGetMovieUseCase(mockRepo, mockTmdb, 30)

	ctx := context.Background()
	id := "27205"
	cachedMovie := &domain.Movie{MovieId: domain.NewMovieId(id), Title: "Cached", Runtime: 0, TmdbId: id, LastUpdated: time.Now().UTC()}
	tmdbMovie := &domain.Movie{MovieId: domain.NewMovieId(id), Title: "Fresh", Runtime: 148, TmdbId: id, LastUpdated: time.Now().UTC()}

	mockRepo.On("BatchGetByIDs", mock.Anything, []domain.MovieId{domain.NewMovieId(id)}).Return(map[domain.MovieId]*domain.Movie{
		domain.NewMovieId(id): cachedMovie,
	}, nil)
	mockTmdb.On("GetMovieDetails", mock.Anything, 27205, "en-US").Return(tmdbMovie, nil)
	mockRepo.On("Save", mock.Anything, tmdbMovie).Return(nil)

	result, err := uc.GetMoviesByIDs(ctx, []string{id}, "en-US")
	assert.NoError(t, err)
	assert.Equal(t, 148, result[id].Runtime)

	mockTmdb.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

func TestGetMovieUseCase_GetMoviesByIDs_Empty(t *testing.T) {
	uc := NewGetMovieUseCase(new(MockMovieRepository), new(MockTmdbClient), 30)
	result, err := uc.GetMoviesByIDs(context.Background(), nil, "en-US")
	assert.NoError(t, err)
	assert.Empty(t, result)
}

// Regression test for the dashboard issue where duplicated tracking rows
// (legacy SK + new SK for the same media) sent duplicate ids to the batch
// endpoint. DynamoDB BatchGetItem rejects duplicate keys, which failed the
// whole batch and blanked the entire dashboard section. Duplicates must be
// collapsed before querying.
func TestGetMovieUseCase_GetMoviesByIDs_DuplicateIdsSucceed(t *testing.T) {
	mockRepo := new(MockMovieRepository)
	uc := NewGetMovieUseCase(mockRepo, new(MockTmdbClient), 30)

	now := time.Now().UTC()
	movie1 := &domain.Movie{MovieId: domain.NewMovieId("1"), Title: "Movie One", Runtime: 120, LastUpdated: now}
	movie2 := &domain.Movie{MovieId: domain.NewMovieId("2"), Title: "Movie Two", Runtime: 90, LastUpdated: now}

	mockRepo.On("BatchGetByIDs", mock.Anything, []domain.MovieId{domain.NewMovieId("1"), domain.NewMovieId("2")}).Return(map[domain.MovieId]*domain.Movie{
		domain.NewMovieId("1"): movie1,
		domain.NewMovieId("2"): movie2,
	}, nil)

	result, err := uc.GetMoviesByIDs(context.Background(), []string{"1", "1", "2"}, "en-US")
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Len(t, result, 2)
	assert.Equal(t, "Movie One", result["1"].Title)
	assert.Equal(t, "Movie Two", result["2"].Title)
	mockRepo.AssertExpectations(t)
}

func TestGetMovieUseCase_GetMoviesByIDs_BatchError(t *testing.T) {
	mockRepo := new(MockMovieRepository)
	uc := NewGetMovieUseCase(mockRepo, new(MockTmdbClient), 30)
	ids := []string{"1"}
	mockRepo.On("BatchGetByIDs", mock.Anything, []domain.MovieId{domain.NewMovieId("1")}).Return(nil, errors.New("db error"))
	result, err := uc.GetMoviesByIDs(context.Background(), ids, "en-US")
	assert.Error(t, err)
	assert.Nil(t, result)
	mockRepo.AssertExpectations(t)
}

func TestGetMovieUseCase_GetMoviesByIDs_MissingMovieFetches(t *testing.T) {
	mockRepo := new(MockMovieRepository)
	mockTmdb := new(MockTmdbClient)
	uc := NewGetMovieUseCase(mockRepo, mockTmdb, 30)
	id := "1"
	tmdbMovie := &domain.Movie{MovieId: domain.NewMovieId(id), Title: "Fresh", Runtime: 90, TmdbId: id, LastUpdated: time.Now().UTC()}
	mockRepo.On("BatchGetByIDs", mock.Anything, []domain.MovieId{domain.NewMovieId(id)}).Return(map[domain.MovieId]*domain.Movie{}, nil)
	mockTmdb.On("GetMovieDetails", mock.Anything, 1, "en-US").Return(tmdbMovie, nil)
	mockRepo.On("Save", mock.Anything, tmdbMovie).Return(nil)
	result, err := uc.GetMoviesByIDs(context.Background(), []string{id}, "en-US")
	assert.NoError(t, err)
	assert.Equal(t, tmdbMovie, result[id])
	mockRepo.AssertExpectations(t)
	mockTmdb.AssertExpectations(t)
}

func TestGetMovieUseCase_GetMoviesByIDs_MissingMovieFetchFailsSkips(t *testing.T) {
	mockRepo := new(MockMovieRepository)
	mockTmdb := new(MockTmdbClient)
	uc := NewGetMovieUseCase(mockRepo, mockTmdb, 30)
	id := "1"
	mockRepo.On("BatchGetByIDs", mock.Anything, []domain.MovieId{domain.NewMovieId(id)}).Return(map[domain.MovieId]*domain.Movie{}, nil)
	mockTmdb.On("GetMovieDetails", mock.Anything, 1, "en-US").Return(nil, errors.New("tmdb error"))
	result, err := uc.GetMoviesByIDs(context.Background(), []string{id}, "en-US")
	assert.NoError(t, err)
	assert.Empty(t, result)
	mockRepo.AssertExpectations(t)
	mockTmdb.AssertExpectations(t)
}

func TestGetMovieUseCase_GetMoviesByIDs_EnrichmentFailsReturnsCached(t *testing.T) {
	mockRepo := new(MockMovieRepository)
	mockTmdb := new(MockTmdbClient)
	uc := NewGetMovieUseCase(mockRepo, mockTmdb, 30)
	id := "1"
	cached := &domain.Movie{MovieId: domain.NewMovieId(id), Title: "Cached", Runtime: 0, TmdbId: id, LastUpdated: time.Now().UTC()}
	mockRepo.On("BatchGetByIDs", mock.Anything, []domain.MovieId{domain.NewMovieId(id)}).Return(map[domain.MovieId]*domain.Movie{domain.NewMovieId(id): cached}, nil)
	mockTmdb.On("GetMovieDetails", mock.Anything, 1, "en-US").Return(nil, errors.New("tmdb error"))
	result, err := uc.GetMoviesByIDs(context.Background(), []string{id}, "en-US")
	assert.NoError(t, err)
	assert.Equal(t, cached, result[id])
	mockRepo.AssertExpectations(t)
	mockTmdb.AssertExpectations(t)
}

func TestGetMovieUseCase_GetMoviesByIDs_FreshMovieReturnsCached(t *testing.T) {
	mockRepo := new(MockMovieRepository)
	uc := NewGetMovieUseCase(mockRepo, new(MockTmdbClient), 30)
	id := "1"
	cached := &domain.Movie{MovieId: domain.NewMovieId(id), Title: "Cached", Runtime: 90, TmdbId: id, LastUpdated: time.Now().UTC()}
	mockRepo.On("BatchGetByIDs", mock.Anything, []domain.MovieId{domain.NewMovieId(id)}).Return(map[domain.MovieId]*domain.Movie{domain.NewMovieId(id): cached}, nil)
	result, err := uc.GetMoviesByIDs(context.Background(), []string{id}, "en-US")
	assert.NoError(t, err)
	assert.Equal(t, cached, result[id])
	mockRepo.AssertExpectations(t)
}

func TestGetMovieUseCase_GetMoviesByIDs_ContinuesAfterMissingFetchFails(t *testing.T) {
	mockRepo := new(MockMovieRepository)
	mockTmdb := new(MockTmdbClient)
	uc := NewGetMovieUseCase(mockRepo, mockTmdb, 30)
	cached := &domain.Movie{MovieId: domain.NewMovieId("2"), Title: "Cached 2", Runtime: 90, TmdbId: "2", LastUpdated: time.Now().UTC()}
	ids := []string{"1", "2"}
	mockRepo.On("BatchGetByIDs", mock.Anything, []domain.MovieId{domain.NewMovieId("1"), domain.NewMovieId("2")}).Return(map[domain.MovieId]*domain.Movie{domain.NewMovieId("2"): cached}, nil)
	mockTmdb.On("GetMovieDetails", mock.Anything, 1, "en-US").Return(nil, errors.New("tmdb error"))

	result, err := uc.GetMoviesByIDs(context.Background(), ids, "en-US")
	assert.NoError(t, err)
	assert.NotContains(t, result, "1")
	assert.Equal(t, cached, result["2"])
	mockRepo.AssertExpectations(t)
	mockTmdb.AssertExpectations(t)
}

func TestGetMovieUseCase_GetMoviesByIDs_ContinuesAfterMissingFetchSucceeds(t *testing.T) {
	mockRepo := new(MockMovieRepository)
	mockTmdb := new(MockTmdbClient)
	uc := NewGetMovieUseCase(mockRepo, mockTmdb, 30)
	fetched := &domain.Movie{MovieId: domain.NewMovieId("1"), Title: "Fetched 1", Runtime: 100, TmdbId: "1", LastUpdated: time.Now().UTC()}
	cached := &domain.Movie{MovieId: domain.NewMovieId("2"), Title: "Cached 2", Runtime: 90, TmdbId: "2", LastUpdated: time.Now().UTC()}
	ids := []string{"1", "2"}
	mockRepo.On("BatchGetByIDs", mock.Anything, []domain.MovieId{domain.NewMovieId("1"), domain.NewMovieId("2")}).Return(map[domain.MovieId]*domain.Movie{domain.NewMovieId("2"): cached}, nil)
	mockTmdb.On("GetMovieDetails", mock.Anything, 1, "en-US").Return(fetched, nil)
	mockRepo.On("Save", mock.Anything, fetched).Return(nil)

	result, err := uc.GetMoviesByIDs(context.Background(), ids, "en-US")
	assert.NoError(t, err)
	assert.Equal(t, fetched, result["1"])
	assert.Equal(t, cached, result["2"])
	mockRepo.AssertExpectations(t)
	mockTmdb.AssertExpectations(t)
}

func TestGetMovieUseCase_GetMoviesByIDs_ContinuesAfterEnrichmentSuccess(t *testing.T) {
	mockRepo := new(MockMovieRepository)
	mockTmdb := new(MockTmdbClient)
	uc := NewGetMovieUseCase(mockRepo, mockTmdb, 30)
	needsEnrichment := &domain.Movie{MovieId: domain.NewMovieId("1"), Title: "Partial", Runtime: 0, TmdbId: "1", LastUpdated: time.Now().UTC()}
	enriched := &domain.Movie{MovieId: domain.NewMovieId("1"), Title: "Enriched", Runtime: 100, TmdbId: "1", LastUpdated: time.Now().UTC()}
	cached := &domain.Movie{MovieId: domain.NewMovieId("2"), Title: "Cached 2", Runtime: 90, TmdbId: "2", LastUpdated: time.Now().UTC()}
	ids := []string{"1", "2"}
	mockRepo.On("BatchGetByIDs", mock.Anything, []domain.MovieId{domain.NewMovieId("1"), domain.NewMovieId("2")}).Return(map[domain.MovieId]*domain.Movie{domain.NewMovieId("1"): needsEnrichment, domain.NewMovieId("2"): cached}, nil)
	mockTmdb.On("GetMovieDetails", mock.Anything, 1, "en-US").Return(enriched, nil)
	mockRepo.On("Save", mock.Anything, enriched).Return(nil)

	result, err := uc.GetMoviesByIDs(context.Background(), ids, "en-US")
	assert.NoError(t, err)
	assert.Equal(t, enriched, result["1"])
	assert.Equal(t, cached, result["2"])
	mockRepo.AssertExpectations(t)
	mockTmdb.AssertExpectations(t)
}

func TestGetMovieUseCase_GetMoviesByIDs_ContinuesAfterEnrichmentFailure(t *testing.T) {
	mockRepo := new(MockMovieRepository)
	mockTmdb := new(MockTmdbClient)
	uc := NewGetMovieUseCase(mockRepo, mockTmdb, 30)
	needsEnrichment := &domain.Movie{MovieId: domain.NewMovieId("1"), Title: "Partial", Runtime: 0, TmdbId: "1", LastUpdated: time.Now().UTC()}
	cached := &domain.Movie{MovieId: domain.NewMovieId("2"), Title: "Cached 2", Runtime: 90, TmdbId: "2", LastUpdated: time.Now().UTC()}
	ids := []string{"1", "2"}
	mockRepo.On("BatchGetByIDs", mock.Anything, []domain.MovieId{domain.NewMovieId("1"), domain.NewMovieId("2")}).Return(map[domain.MovieId]*domain.Movie{domain.NewMovieId("1"): needsEnrichment, domain.NewMovieId("2"): cached}, nil)
	mockTmdb.On("GetMovieDetails", mock.Anything, 1, "en-US").Return(nil, errors.New("tmdb error"))

	result, err := uc.GetMoviesByIDs(context.Background(), ids, "en-US")
	assert.NoError(t, err)
	assert.Equal(t, needsEnrichment, result["1"])
	assert.Equal(t, cached, result["2"])
	mockRepo.AssertExpectations(t)
	mockTmdb.AssertExpectations(t)
}

func TestGetMovieUseCase_GetMoviesByIDs_StaleRefreshesInBackground(t *testing.T) {
	mockRepo := new(MockMovieRepository)
	mockTmdb := new(MockTmdbClient)
	uc := NewGetMovieUseCase(mockRepo, mockTmdb, 1)
	id := "1"
	cached := &domain.Movie{MovieId: domain.NewMovieId(id), Title: "Cached", Runtime: 90, TmdbId: id, LastUpdated: time.Now().Add(-25 * time.Hour).UTC()}
	tmdbMovie := &domain.Movie{MovieId: domain.NewMovieId(id), Title: "Fresh", Runtime: 95, TmdbId: id, LastUpdated: time.Now().UTC()}
	mockRepo.On("BatchGetByIDs", mock.Anything, []domain.MovieId{domain.NewMovieId(id)}).Return(map[domain.MovieId]*domain.Movie{domain.NewMovieId(id): cached}, nil)
	mockTmdb.On("GetMovieDetails", mock.Anything, 1, "en-US").Return(tmdbMovie, nil)
	mockRepo.On("Save", mock.Anything, tmdbMovie).Return(nil)
	result, err := uc.GetMoviesByIDs(context.Background(), []string{id}, "en-US")
	assert.NoError(t, err)
	assert.Equal(t, cached, result[id])
	assert.Eventually(t, func() bool { return mockTmdb.AssertNumberOfCalls(t, "GetMovieDetails", 1) }, time.Second, 10*time.Millisecond)
	mockRepo.AssertExpectations(t)
}

func TestGetMovieUseCase_StaleFallback(t *testing.T) {
	mockRepo := new(MockMovieRepository)
	mockTmdb := new(MockTmdbClient)
	uc := NewGetMovieUseCase(mockRepo, mockTmdb, 30)

	ctx := context.Background()
	id := "27205"

	staleMovie := &domain.Movie{
		MovieId:     domain.NewMovieId(id),
		Title:       "Stale Inception",
		Overview:    "Stale overview",
		Genre:       domain.GenreSciFi,
		Runtime:     148,
		ReleaseDate: "2010-07-16",
		PosterUrl:   "/inception.jpg",
		BackdropUrl: "/inception_bg.jpg",
		TmdbId:      id,
		LastUpdated: time.Time{},
	}

	mockRepo.On("GetById", mock.Anything, domain.NewMovieId(id)).Return(staleMovie, nil)
	mockTmdb.On("GetMovieDetails", mock.Anything, 27205, "en-US").Return(nil, errors.New("tmdb API error"))

	// Capture stdout to verify the log message
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	result, err := uc.Execute(ctx, id, "en-US")

	w.Close()
	os.Stdout = old
	out, _ := io.ReadAll(r)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "Stale Inception", result.Title)
	assert.Contains(t, string(out), "[get_movie] TMDB fetch failed, returning stale cache")

	mockTmdb.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}
