package infrastructure

import (
	"context"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/lorebase/lorebase-backend/movie-catalog/internal/domain"
	"github.com/lorebase/lorebase-backend/shared/pkg/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func makeMovieItem(movieId, title, genre string) map[string]types.AttributeValue {
	now := time.Now().UTC().Format(time.RFC3339)
	return map[string]types.AttributeValue{
		"PK":            &types.AttributeValueMemberS{Value: "MOVIE#" + movieId},
		"SK":            &types.AttributeValueMemberS{Value: "META#" + movieId},
		"movieId":       &types.AttributeValueMemberS{Value: movieId},
		"title":         &types.AttributeValueMemberS{Value: title},
		"overview":      &types.AttributeValueMemberS{Value: "desc"},
		"genre":         &types.AttributeValueMemberS{Value: genre},
		"runtime":       &types.AttributeValueMemberN{Value: "120"},
		"releaseDate":   &types.AttributeValueMemberS{Value: "2020-01-01"},
		"posterUrl":     &types.AttributeValueMemberS{Value: "/p.jpg"},
		"backdropUrl":   &types.AttributeValueMemberS{Value: "/b.jpg"},
		"tmdbId":        &types.AttributeValueMemberS{Value: movieId},
		"language":      &types.AttributeValueMemberS{Value: "en"},
		"voteAverage":   &types.AttributeValueMemberN{Value: "8.4"},
		"voteCount":     &types.AttributeValueMemberN{Value: "35000"},
		"popularity":    &types.AttributeValueMemberN{Value: "85.5"},
		"originCountry": &types.AttributeValueMemberL{Value: []types.AttributeValue{&types.AttributeValueMemberS{Value: "US"}, &types.AttributeValueMemberS{Value: "GB"}}},
		"status":        &types.AttributeValueMemberS{Value: "Released"},
		"lastUpdated":   &types.AttributeValueMemberS{Value: now},
		"GSI1PK":        &types.AttributeValueMemberS{Value: "GENRE#" + genre},
		"GSI1SK":        &types.AttributeValueMemberS{Value: title},
		"GSI2PK":        &types.AttributeValueMemberS{Value: "TITLE_PREFIX#" + title[:min(len(title), 3)]},
		"GSI2SK":        &types.AttributeValueMemberS{Value: title},
	}
}

func assertNumberAttribute(t *testing.T, item map[string]types.AttributeValue, name, want string) bool {
	t.Helper()
	attr, ok := item[name].(*types.AttributeValueMemberN)
	return assert.True(t, ok, "expected %s to be a number attribute", name) && assert.Equal(t, want, attr.Value)
}

func assertStringAttribute(t *testing.T, item map[string]types.AttributeValue, name, want string) bool {
	t.Helper()
	attr, ok := item[name].(*types.AttributeValueMemberS)
	return assert.True(t, ok, "expected %s to be a string attribute", name) && assert.Equal(t, want, attr.Value)
}

func assertStringListAttribute(t *testing.T, item map[string]types.AttributeValue, name string, want []string) bool {
	t.Helper()
	attr, ok := item[name].(*types.AttributeValueMemberL)
	if !assert.True(t, ok, "expected %s to be a list attribute", name) {
		return false
	}
	got := make([]string, 0, len(attr.Value))
	for _, value := range attr.Value {
		stringValue, ok := value.(*types.AttributeValueMemberS)
		if !assert.True(t, ok, "expected %s item to be a string attribute", name) {
			return false
		}
		got = append(got, stringValue.Value)
	}
	return assert.Equal(t, want, got)
}

func TestNewMovieDynamoRepository(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewMovieDynamoRepository(mc, "table")
	assert.NotNil(t, repo)
}

func TestMovieRepository_GetById_Success(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewMovieDynamoRepository(mc, "t")

	mc.On("GetItem", mock.Anything, mock.MatchedBy(func(in *dynamodb.GetItemInput) bool {
		return in.TableName != nil && *in.TableName == "t"
	})).Return(&dynamodb.GetItemOutput{
		Item: makeMovieItem("1", "Inception", "Sci-Fi"),
	}, nil)

	m, err := repo.GetById(context.Background(), domain.NewMovieId("1"))
	require.NoError(t, err)
	assert.Equal(t, "Inception", m.Title)
	assert.InDelta(t, 8.4, m.VoteAverage, 0.0001)
	assert.Equal(t, 35000, m.VoteCount)
	assert.InDelta(t, 85.5, m.Popularity, 0.0001)
	assert.Equal(t, []string{"US", "GB"}, m.OriginCountry)
	assert.Equal(t, "Released", m.Status)
}

func TestMovieRepository_GetById_NotFound(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewMovieDynamoRepository(mc, "t")

	mc.On("GetItem", mock.Anything, mock.Anything).
		Return(&dynamodb.GetItemOutput{Item: nil}, nil)

	_, err := repo.GetById(context.Background(), domain.NewMovieId("x"))
	assert.True(t, errors.IsNotFound(err))
}

func TestMovieRepository_GetById_Error(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewMovieDynamoRepository(mc, "t")

	mc.On("GetItem", mock.Anything, mock.Anything).Return(nil, assert.AnError)

	_, err := repo.GetById(context.Background(), domain.NewMovieId("e"))
	assert.Error(t, err)
}

func TestMovieRepository_GetById_UnmarshalError(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewMovieDynamoRepository(mc, "t")

	item := map[string]types.AttributeValue{
		"PK":          &types.AttributeValueMemberS{Value: "MOVIE#1"},
		"SK":          &types.AttributeValueMemberS{Value: "META#1"},
		"lastUpdated": &types.AttributeValueMemberS{Value: "not-a-valid-time"},
	}

	mc.On("GetItem", mock.Anything, mock.Anything).
		Return(&dynamodb.GetItemOutput{Item: item}, nil)

	_, err := repo.GetById(context.Background(), domain.NewMovieId("1"))
	assert.Error(t, err)
}

func TestMovieRepository_SearchByTitle_Success(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewMovieDynamoRepository(mc, "t")

	mc.On("Query", mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
		return in.IndexName != nil && *in.IndexName == "title-index"
	})).Return(&dynamodb.QueryOutput{
		Items: []map[string]types.AttributeValue{makeMovieItem("1", "Inception", "Sci-Fi")},
	}, nil)

	r, err := repo.SearchByTitle(context.Background(), "inception", 10)
	require.NoError(t, err)
	assert.Len(t, r, 1)
}

func TestMovieRepository_SearchByTitle_Error(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewMovieDynamoRepository(mc, "t")

	mc.On("Query", mock.Anything, mock.Anything).Return(nil, assert.AnError)

	_, err := repo.SearchByTitle(context.Background(), "q", 10)
	assert.Error(t, err)
}

func TestMovieRepository_SearchByTitle_LimitZero(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewMovieDynamoRepository(mc, "t")

	mc.On("Query", mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
		return in.Limit != nil && *in.Limit == 20
	})).Return(&dynamodb.QueryOutput{Items: []map[string]types.AttributeValue{}}, nil)

	_, err := repo.SearchByTitle(context.Background(), "q", 0)
	assert.NoError(t, err)
}

func TestMovieRepository_SearchByGenre_Success(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewMovieDynamoRepository(mc, "t")

	mc.On("Query", mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
		return in.IndexName != nil && *in.IndexName == "genre-index"
	})).Return(&dynamodb.QueryOutput{
		Items: []map[string]types.AttributeValue{makeMovieItem("1", "Inception", "Sci-Fi")},
	}, nil)

	r, err := repo.SearchByGenre(context.Background(), domain.GenreSciFi, 10)
	require.NoError(t, err)
	assert.Len(t, r, 1)
}

func TestMovieRepository_SearchByGenre_Error(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewMovieDynamoRepository(mc, "t")

	mc.On("Query", mock.Anything, mock.Anything).Return(nil, assert.AnError)

	_, err := repo.SearchByGenre(context.Background(), domain.GenreDrama, 10)
	assert.Error(t, err)
}

func TestMovieRepository_SearchByGenre_LimitZero(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewMovieDynamoRepository(mc, "t")

	mc.On("Query", mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
		return in.Limit != nil && *in.Limit == 20
	})).Return(&dynamodb.QueryOutput{Items: []map[string]types.AttributeValue{}}, nil)

	_, err := repo.SearchByGenre(context.Background(), domain.GenreDrama, 0)
	assert.NoError(t, err)
}

func TestMovieRepository_Save_Success(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewMovieDynamoRepository(mc, "t")

	movie, _ := domain.NewMovie(domain.NewMovieId("1"), "Inception", "desc", domain.GenreSciFi, 148, "2010-07-16", "/p.jpg", "/b.jpg", "1")
	movie.UpdateTmdbMetrics(8.4, 35000, 85.5, []string{"US", "GB"}, "Released")
	mc.On("PutItem", mock.Anything, mock.MatchedBy(func(in *dynamodb.PutItemInput) bool {
		return in.TableName != nil && *in.TableName == "t" &&
			assertNumberAttribute(t, in.Item, "voteAverage", "8.4") &&
			assertNumberAttribute(t, in.Item, "voteCount", "35000") &&
			assertNumberAttribute(t, in.Item, "popularity", "85.5") &&
			assertStringAttribute(t, in.Item, "status", "Released") &&
			assertStringListAttribute(t, in.Item, "originCountry", []string{"US", "GB"})
	})).Return(&dynamodb.PutItemOutput{}, nil)

	assert.NoError(t, repo.Save(context.Background(), movie))
}

func TestMovieRepository_Save_Error(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewMovieDynamoRepository(mc, "t")

	movie, _ := domain.NewMovie(domain.NewMovieId("1"), "Inception", "desc", domain.GenreSciFi, 148, "2010-07-16", "/p.jpg", "/b.jpg", "1")
	mc.On("PutItem", mock.Anything, mock.Anything).Return(nil, assert.AnError)

	assert.Error(t, repo.Save(context.Background(), movie))
}

func TestMovieRepository_Delete_Success(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewMovieDynamoRepository(mc, "t")

	mc.On("DeleteItem", mock.Anything, mock.Anything).Return(&dynamodb.DeleteItemOutput{}, nil)

	assert.NoError(t, repo.Delete(context.Background(), domain.NewMovieId("1")))
}

func TestMovieRepository_BatchGetByIDs_Success(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewMovieDynamoRepository(mc, "t")

	mc.On("BatchGetItem", mock.Anything, mock.MatchedBy(func(in *dynamodb.BatchGetItemInput) bool {
		_, ok := in.RequestItems["t"]
		return ok
	})).Return(&dynamodb.BatchGetItemOutput{
		Responses: map[string][]map[string]types.AttributeValue{
			"t": {
				makeMovieItem("1", "Movie One", "Action"),
				makeMovieItem("2", "Movie Two", "Comedy"),
			},
		},
	}, nil)

	ids := []domain.MovieId{domain.NewMovieId("1"), domain.NewMovieId("2")}
	result, err := repo.BatchGetByIDs(context.Background(), ids)
	require.NoError(t, err)
	assert.Len(t, result, 2)
	assert.Equal(t, "Movie One", result[domain.NewMovieId("1")].Title)
	assert.Equal(t, "Movie Two", result[domain.NewMovieId("2")].Title)
}

func TestMovieRepository_BatchGetByIDs_EmptyList(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewMovieDynamoRepository(mc, "t")

	result, err := repo.BatchGetByIDs(context.Background(), []domain.MovieId{})
	require.NoError(t, err)
	assert.Len(t, result, 0)
	mc.AssertNotCalled(t, "BatchGetItem", mock.Anything, mock.Anything)
}

func TestMovieRepository_BatchGetByIDs_Error(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewMovieDynamoRepository(mc, "t")

	mc.On("BatchGetItem", mock.Anything, mock.Anything).Return(nil, assert.AnError)

	_, err := repo.BatchGetByIDs(context.Background(), []domain.MovieId{domain.NewMovieId("1")})
	assert.Error(t, err)
}

func TestMovieRepository_BatchGetByIDs_UnmarshalError(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewMovieDynamoRepository(mc, "t")

	badItem := map[string]types.AttributeValue{
		"PK":          &types.AttributeValueMemberS{Value: "MOVIE#1"},
		"SK":          &types.AttributeValueMemberS{Value: "META#1"},
		"lastUpdated": &types.AttributeValueMemberS{Value: "not-a-valid-time"},
	}

	mc.On("BatchGetItem", mock.Anything, mock.Anything).Return(&dynamodb.BatchGetItemOutput{
		Responses: map[string][]map[string]types.AttributeValue{"t": {badItem}},
	}, nil)

	_, err := repo.BatchGetByIDs(context.Background(), []domain.MovieId{domain.NewMovieId("1")})
	assert.Error(t, err)
}

func TestRecordsToMovies_Success(t *testing.T) {
	now := time.Now().UTC()
	record := movieRecord{
		PK:          "MOVIE#1",
		SK:          "META#1",
		MovieId:     "1",
		Title:       "Inception",
		Overview:    "desc",
		Genre:       "Sci-Fi",
		Runtime:     148,
		ReleaseDate: "2010-07-16",
		PosterUrl:   "/p.jpg",
		BackdropUrl: "/b.jpg",
		TmdbId:      "1",
		Language:    "en",
		LastUpdated: now,
	}

	item, err := attributevalue.MarshalMap(record)
	require.NoError(t, err)

	movies := recordsToMovies([]map[string]types.AttributeValue{item})
	require.Len(t, movies, 1)
	assert.Equal(t, "Inception", movies[0].Title)
	assert.Equal(t, 148, movies[0].Runtime)
}

func TestRecordsToMovies_SkipInvalid(t *testing.T) {
	badItem := map[string]types.AttributeValue{
		"PK":          &types.AttributeValueMemberS{Value: "MOVIE#bad"},
		"SK":          &types.AttributeValueMemberS{Value: "META#bad"},
		"lastUpdated": &types.AttributeValueMemberS{Value: "not-a-valid-time"},
	}

	goodRecord := movieRecord{
		PK:          "MOVIE#2",
		SK:          "META#2",
		MovieId:     "2",
		Title:       "Good Movie",
		Overview:    "desc",
		Genre:       "Action",
		Runtime:     120,
		ReleaseDate: "2020-01-01",
		PosterUrl:   "/p.jpg",
		BackdropUrl: "/b.jpg",
		TmdbId:      "2",
		Language:    "en",
		LastUpdated: time.Now().UTC(),
	}
	goodItem, err := attributevalue.MarshalMap(goodRecord)
	require.NoError(t, err)

	items := []map[string]types.AttributeValue{badItem, goodItem}
	movies := recordsToMovies(items)
	require.Len(t, movies, 1)
	assert.Equal(t, "Good Movie", movies[0].Title)
}
