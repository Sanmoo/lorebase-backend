package infrastructure

import (
	"context"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/lorebase/lorebase-backend/series-catalog/internal/domain"
	"github.com/lorebase/lorebase-backend/shared/pkg/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func makeSeriesItem(pk, sk, seriesId, title, genre string) map[string]types.AttributeValue {
	now := time.Now().UTC().Format(time.RFC3339)
	return map[string]types.AttributeValue{
		"PK":           &types.AttributeValueMemberS{Value: pk},
		"SK":           &types.AttributeValueMemberS{Value: sk},
		"seriesId":     &types.AttributeValueMemberS{Value: seriesId},
		"title":        &types.AttributeValueMemberS{Value: title},
		"description":  &types.AttributeValueMemberS{Value: "desc"},
		"genre":        &types.AttributeValueMemberS{Value: genre},
		"totalSeasons": &types.AttributeValueMemberN{Value: "3"},
		"posterUrl":    &types.AttributeValueMemberS{Value: "/p.jpg"},
		"tmdbId":       &types.AttributeValueMemberS{Value: "tmdb-" + seriesId},
		"lastUpdated":  &types.AttributeValueMemberS{Value: now},
		"GSI1PK":       &types.AttributeValueMemberS{Value: "GENRE#" + genre},
		"GSI1SK":       &types.AttributeValueMemberS{Value: seriesId},
		"GSI2PK":       &types.AttributeValueMemberS{Value: "TITLE"},
		"GSI2SK":       &types.AttributeValueMemberS{Value: title},
	}
}

func TestNewSeriesDynamoRepository(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewSeriesDynamoRepository(mc, "table")
	assert.NotNil(t, repo)
}

func TestSeriesDynamoRepository_GetById_Success(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewSeriesDynamoRepository(mc, "t")

	mc.On("GetItem", mock.Anything, mock.MatchedBy(func(in *dynamodb.GetItemInput) bool {
		return in.TableName != nil && *in.TableName == "t"
	})).Return(&dynamodb.GetItemOutput{
		Item: makeSeriesItem("SERIES#1", "META#1", "1", "Show", "Drama"),
	}, nil)

	s, err := repo.GetById(context.Background(), domain.NewSeriesId("1"))
	require.NoError(t, err)
	assert.Equal(t, "Show", s.Title)
}

func TestSeriesDynamoRepository_GetById_NotFound(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewSeriesDynamoRepository(mc, "t")

	mc.On("GetItem", mock.Anything, mock.Anything).
		Return(&dynamodb.GetItemOutput{Item: nil}, nil)

	_, err := repo.GetById(context.Background(), domain.NewSeriesId("x"))
	assert.True(t, errors.IsNotFound(err))
}

func TestSeriesDynamoRepository_GetById_Error(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewSeriesDynamoRepository(mc, "t")

	mc.On("GetItem", mock.Anything, mock.Anything).Return(nil, assert.AnError)

	_, err := repo.GetById(context.Background(), domain.NewSeriesId("e"))
	assert.Error(t, err)
}

func TestSeriesDynamoRepository_GetById_UnmarshalError(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewSeriesDynamoRepository(mc, "t")

	item := map[string]types.AttributeValue{
		"PK":      &types.AttributeValueMemberS{Value: "SERIES#1"},
		"SK":      &types.AttributeValueMemberS{Value: "META#1"},
		"lastUpdated": &types.AttributeValueMemberS{Value: "not-a-valid-time"},
	}

	mc.On("GetItem", mock.Anything, mock.Anything).
		Return(&dynamodb.GetItemOutput{Item: item}, nil)

	_, err := repo.GetById(context.Background(), domain.NewSeriesId("1"))
	assert.Error(t, err)
}

func TestSeriesDynamoRepository_Save_Success(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewSeriesDynamoRepository(mc, "t")

	s, _ := domain.NewSeries(domain.NewSeriesId("1"), "S", "d", domain.GenreDrama, 1, "", "", "", []string{}, "tmdb-1", "")
	mc.On("PutItem", mock.Anything, mock.MatchedBy(func(in *dynamodb.PutItemInput) bool {
		return in.TableName != nil && *in.TableName == "t"
	})).Return(&dynamodb.PutItemOutput{}, nil)

	assert.NoError(t, repo.Save(context.Background(), s))
}

func TestSeriesDynamoRepository_Save_Error(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewSeriesDynamoRepository(mc, "t")

	s, _ := domain.NewSeries(domain.NewSeriesId("1"), "S", "d", domain.GenreDrama, 1, "", "", "", []string{}, "tmdb-1", "")
	mc.On("PutItem", mock.Anything, mock.Anything).Return(nil, assert.AnError)

	assert.Error(t, repo.Save(context.Background(), s))
}

func TestSeriesDynamoRepository_Delete_Success(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewSeriesDynamoRepository(mc, "t")

	mc.On("DeleteItem", mock.Anything, mock.Anything).Return(&dynamodb.DeleteItemOutput{}, nil)

	assert.NoError(t, repo.Delete(context.Background(), domain.NewSeriesId("1")))
}

func TestSeriesDynamoRepository_SearchByTitle(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewSeriesDynamoRepository(mc, "t")

	mc.On("Query", mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
		return in.IndexName != nil && *in.IndexName == "title-index"
	})).Return(&dynamodb.QueryOutput{
		Items: []map[string]types.AttributeValue{makeSeriesItem("SERIES#1", "META#1", "1", "Show", "Drama")},
	}, nil)

	r, err := repo.SearchByTitle(context.Background(), "show", 10)
	require.NoError(t, err)
	assert.Len(t, r, 1)
}

func TestSeriesDynamoRepository_SearchByTitle_UnmarshalContinue(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewSeriesDynamoRepository(mc, "t")

	validItem := makeSeriesItem("SERIES#1", "META#1", "1", "Show", "Drama")
	badItem := map[string]types.AttributeValue{
		"PK":         &types.AttributeValueMemberS{Value: "SERIES#2"},
		"SK":         &types.AttributeValueMemberS{Value: "META#2"},
		"lastUpdated": &types.AttributeValueMemberS{Value: "bad-time"},
	}

	mc.On("Query", mock.Anything, mock.Anything).Return(&dynamodb.QueryOutput{
		Items: []map[string]types.AttributeValue{badItem, validItem},
	}, nil)

	r, err := repo.SearchByTitle(context.Background(), "show", 10)
	require.NoError(t, err)
	assert.Len(t, r, 1)
	assert.Equal(t, "Show", r[0].Title)
}

func TestSeriesDynamoRepository_SearchByTitle_Error(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewSeriesDynamoRepository(mc, "t")

	mc.On("Query", mock.Anything, mock.Anything).Return(nil, assert.AnError)

	_, err := repo.SearchByTitle(context.Background(), "q", 10)
	assert.Error(t, err)
}

func TestSeriesDynamoRepository_SearchByGenre(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewSeriesDynamoRepository(mc, "t")

	mc.On("Query", mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
		return in.IndexName != nil && *in.IndexName == "genre-index"
	})).Return(&dynamodb.QueryOutput{
		Items: []map[string]types.AttributeValue{makeSeriesItem("SERIES#1", "META#1", "1", "Show", "Drama")},
	}, nil)

	r, err := repo.SearchByGenre(context.Background(), domain.GenreDrama, 10)
	require.NoError(t, err)
	assert.Len(t, r, 1)
}

func TestSeriesDynamoRepository_SearchByGenre_UnmarshalContinue(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewSeriesDynamoRepository(mc, "t")

	validItem := makeSeriesItem("SERIES#1", "META#1", "1", "Show", "Drama")
	badItem := map[string]types.AttributeValue{
		"PK":         &types.AttributeValueMemberS{Value: "SERIES#2"},
		"SK":         &types.AttributeValueMemberS{Value: "META#2"},
		"lastUpdated": &types.AttributeValueMemberS{Value: "bad-time"},
	}

	mc.On("Query", mock.Anything, mock.Anything).Return(&dynamodb.QueryOutput{
		Items: []map[string]types.AttributeValue{badItem, validItem},
	}, nil)

	r, err := repo.SearchByGenre(context.Background(), domain.GenreDrama, 10)
	require.NoError(t, err)
	assert.Len(t, r, 1)
	assert.Equal(t, "Show", r[0].Title)
}

func TestSeriesDynamoRepository_SearchByGenre_Error(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewSeriesDynamoRepository(mc, "t")

	mc.On("Query", mock.Anything, mock.Anything).Return(nil, assert.AnError)

	_, err := repo.SearchByGenre(context.Background(), domain.GenreDrama, 10)
	assert.Error(t, err)
}

func TestSeriesDynamoRepository_SearchByTitle_LimitZero(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewSeriesDynamoRepository(mc, "t")

	mc.On("Query", mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
		return in.Limit != nil && *in.Limit == 20
	})).Return(&dynamodb.QueryOutput{Items: []map[string]types.AttributeValue{}}, nil)

	_, err := repo.SearchByTitle(context.Background(), "q", 0)
	assert.NoError(t, err)
}

func TestSeriesDynamoRepository_SearchByGenre_LimitZero(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewSeriesDynamoRepository(mc, "t")

	mc.On("Query", mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
		return in.Limit != nil && *in.Limit == 20
	})).Return(&dynamodb.QueryOutput{Items: []map[string]types.AttributeValue{}}, nil)

	_, err := repo.SearchByGenre(context.Background(), domain.GenreDrama, 0)
	assert.NoError(t, err)
}
