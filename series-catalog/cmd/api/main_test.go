package main

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/lorebase/lorebase-backend/series-catalog/internal/application"
	"github.com/lorebase/lorebase-backend/series-catalog/internal/domain"
	"github.com/lorebase/lorebase-backend/series-catalog/internal/ports"
	"github.com/lorebase/lorebase-backend/shared/pkg/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type stubTmdbClient struct{ mock.Mock }

func (s *stubTmdbClient) SearchSeries(ctx context.Context, query string, locale string) ([]ports.TmdbSearchResult, error) {
	args := s.Called(ctx, query, locale)
	return args.Get(0).([]ports.TmdbSearchResult), args.Error(1)
}
func (s *stubTmdbClient) GetSeriesDetails(ctx context.Context, tmdbId int, locale string) (*domain.Series, error) {
	args := s.Called(ctx, tmdbId, locale)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Series), args.Error(1)
}

type stubRepo struct{ mock.Mock }

func (s *stubRepo) GetById(ctx context.Context, id domain.SeriesId) (*domain.Series, error) {
	args := s.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Series), args.Error(1)
}
func (s *stubRepo) SearchByTitle(ctx context.Context, query string, limit int) ([]*domain.Series, error) {
	args := s.Called(ctx, query, limit)
	return args.Get(0).([]*domain.Series), args.Error(1)
}
func (s *stubRepo) SearchByGenre(ctx context.Context, genre domain.Genre, limit int) ([]*domain.Series, error) {
	args := s.Called(ctx, genre, limit)
	return args.Get(0).([]*domain.Series), args.Error(1)
}
func (s *stubRepo) BatchGetByIDs(ctx context.Context, ids []domain.SeriesId) (map[domain.SeriesId]*domain.Series, error) {
	args := s.Called(ctx, ids)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[domain.SeriesId]*domain.Series), args.Error(1)
}
func (s *stubRepo) Save(ctx context.Context, series *domain.Series) error {
	return s.Called(ctx, series).Error(0)
}
func (s *stubRepo) Delete(ctx context.Context, id domain.SeriesId) error {
	return s.Called(ctx, id).Error(0)
}
func (s *stubRepo) SaveLocalized(ctx context.Context, id domain.SeriesId, locale string, data domain.LocalizedData) error {
	return s.Called(ctx, id, locale, data).Error(0)
}

func TestHandleGetSeriesBatch_LocaleMissTmdbFailsServesCached(t *testing.T) {
	oldUC := getSeriesUseCase
	defer func() { getSeriesUseCase = oldUC }()

	mockRepo := new(stubRepo)
	mockTmdb := new(stubTmdbClient)
	getSeriesUseCase = application.NewGetSeriesUseCase(mockTmdb, mockRepo, 30)

	log = logger.New("series-catalog-test")

	mockRepo.On("BatchGetByIDs", mock.Anything, mock.Anything).Return(map[domain.SeriesId]*domain.Series{
		domain.NewSeriesId("1"): {
			SeriesId:      domain.NewSeriesId("1"),
			Title:         "Original Title",
			TotalSeasons:  5,
			LastUpdated:   time.Now().UTC(),
			SchemaVersion: domain.CurrentSchemaVersion,
			Localized: map[string]domain.LocalizedData{
				"pt-BR": {Title: "Título PT", Description: "Desc PT", PosterUrl: "/pt.jpg"},
			},
		},
	}, nil)
	mockTmdb.On("GetSeriesDetails", mock.Anything, 1, "en-US").Return(nil, errors.New("tmdb error"))

	req := events.APIGatewayV2HTTPRequest{
		RawQueryString: "ids=1",
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			HTTP: events.APIGatewayV2HTTPRequestContextHTTPDescription{Method: "GET"},
		},
		Headers: map[string]string{"accept-language": "en-US"},
	}

	resp, err := handleGetSeriesBatch(context.Background(), req)
	assert.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)
	assert.Contains(t, resp.Body, `"title":"Original Title"`)
}
