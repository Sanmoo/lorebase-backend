package infrastructure

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/lorebase/lorebase-backend/movie-catalog/internal/domain"
	"github.com/lorebase/lorebase-backend/movie-catalog/internal/ports"
	sharedaws "github.com/lorebase/lorebase-backend/shared/pkg/aws"
	"github.com/lorebase/lorebase-backend/shared/pkg/errors"
)

type MovieDynamoRepository struct {
	client    sharedaws.DynamoDBClient
	tableName string
}

func NewMovieDynamoRepository(client sharedaws.DynamoDBClient, tableName string) ports.MovieRepository {
	return &MovieDynamoRepository{
		client:    client,
		tableName: tableName,
	}
}

type movieRecord struct {
	PK            string    `dynamodbav:"PK"`
	SK            string    `dynamodbav:"SK"`
	MovieId       string    `dynamodbav:"movieId"`
	Title         string    `dynamodbav:"title"`
	Overview      string    `dynamodbav:"overview"`
	Genre         string    `dynamodbav:"genre"`
	Runtime       int       `dynamodbav:"runtime"`
	ReleaseDate   string    `dynamodbav:"releaseDate"`
	PosterUrl     string    `dynamodbav:"posterUrl"`
	BackdropUrl   string    `dynamodbav:"backdropUrl"`
	TmdbId        string    `dynamodbav:"tmdbId"`
	Language      string    `dynamodbav:"language"`
	VoteAverage   float64   `dynamodbav:"voteAverage"`
	VoteCount     int       `dynamodbav:"voteCount"`
	Popularity    float64   `dynamodbav:"popularity"`
	OriginCountry []string  `dynamodbav:"originCountry"`
	Status        string    `dynamodbav:"status"`
	LastUpdated   time.Time `dynamodbav:"lastUpdated"`
	GSI1PK        string    `dynamodbav:"GSI1PK"`
	GSI1SK        string    `dynamodbav:"GSI1SK"`
	GSI2PK        string    `dynamodbav:"GSI2PK"`
	GSI2SK        string    `dynamodbav:"GSI2SK"`
}

func (r *MovieDynamoRepository) GetById(ctx context.Context, id domain.MovieId) (*domain.Movie, error) {
	result, err := r.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: strPtr(r.tableName),
		Key: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: fmt.Sprintf("MOVIE#%s", id.String())},
			"SK": &types.AttributeValueMemberS{Value: fmt.Sprintf("META#%s", id.String())},
		},
	})
	if err != nil {
		return nil, err
	}

	if result.Item == nil {
		return nil, errors.NewNotFound("Movie")
	}

	var record movieRecord
	err = attributevalue.UnmarshalMap(result.Item, &record)
	if err != nil {
		return nil, err
	}

	return recordToMovie(record), nil
}

func (r *MovieDynamoRepository) SearchByTitle(ctx context.Context, query string, limit int) ([]*domain.Movie, error) {
	if limit == 0 {
		limit = 20
	}

	prefix := titlePrefix(query)
	result, err := r.client.Query(ctx, &dynamodb.QueryInput{
		TableName:              strPtr(r.tableName),
		IndexName:              strPtr("title-index"),
		KeyConditionExpression: strPtr("GSI2PK = :pk AND begins_with(GSI2SK, :prefix)"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pk":     &types.AttributeValueMemberS{Value: fmt.Sprintf("TITLE_PREFIX#%s", prefix)},
			":prefix": &types.AttributeValueMemberS{Value: fmt.Sprintf("TITLE#%s", strings.ToLower(query))},
		},
		Limit: int32Ptr(int32(limit)),
	})
	if err != nil {
		return nil, err
	}

	return recordsToMovies(result.Items), nil
}

func (r *MovieDynamoRepository) SearchByGenre(ctx context.Context, genre domain.Genre, limit int) ([]*domain.Movie, error) {
	if limit == 0 {
		limit = 20
	}

	result, err := r.client.Query(ctx, &dynamodb.QueryInput{
		TableName:              strPtr(r.tableName),
		IndexName:              strPtr("genre-index"),
		KeyConditionExpression: strPtr("GSI1PK = :genre"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":genre": &types.AttributeValueMemberS{Value: fmt.Sprintf("GENRE#%s", genre)},
		},
		Limit: int32Ptr(int32(limit)),
	})
	if err != nil {
		return nil, err
	}

	return recordsToMovies(result.Items), nil
}

func (r *MovieDynamoRepository) BatchGetByIDs(ctx context.Context, ids []domain.MovieId) (map[domain.MovieId]*domain.Movie, error) {
	if len(ids) == 0 {
		return map[domain.MovieId]*domain.Movie{}, nil
	}

	const maxBatchSize = 100
	result := make(map[domain.MovieId]*domain.Movie, len(ids))

	for i := 0; i < len(ids); i += maxBatchSize {
		end := i + maxBatchSize
		if end > len(ids) {
			end = len(ids)
		}
		batch := ids[i:end]

		keys := make([]map[string]types.AttributeValue, 0, len(batch))
		for _, id := range batch {
			keys = append(keys, map[string]types.AttributeValue{
				"PK": &types.AttributeValueMemberS{Value: fmt.Sprintf("MOVIE#%s", id.String())},
				"SK": &types.AttributeValueMemberS{Value: fmt.Sprintf("META#%s", id.String())},
			})
		}

		input := &dynamodb.BatchGetItemInput{
			RequestItems: map[string]types.KeysAndAttributes{
				r.tableName: {
					Keys: keys,
				},
			},
		}

		output, err := r.client.BatchGetItem(ctx, input)
		if err != nil {
			return nil, fmt.Errorf("failed to batch get movies: %w", err)
		}

		responses := output.Responses[r.tableName]
		for _, item := range responses {
			var record movieRecord
			if err := attributevalue.UnmarshalMap(item, &record); err != nil {
				return nil, fmt.Errorf("failed to unmarshal movie record: %w", err)
			}
			movie := recordToMovie(record)
			if movie != nil {
				result[movie.MovieId] = movie
			}
		}
	}

	return result, nil
}

func (r *MovieDynamoRepository) Save(ctx context.Context, movie *domain.Movie) error {
	record := movieToRecord(movie)
	item, _ := attributevalue.MarshalMap(record)

	_, err := r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: strPtr(r.tableName),
		Item:      item,
	})
	return err
}

func (r *MovieDynamoRepository) Delete(ctx context.Context, id domain.MovieId) error {
	_, err := r.client.DeleteItem(ctx, &dynamodb.DeleteItemInput{
		TableName: strPtr(r.tableName),
		Key: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: fmt.Sprintf("MOVIE#%s", id.String())},
			"SK": &types.AttributeValueMemberS{Value: fmt.Sprintf("META#%s", id.String())},
		},
	})
	return err
}

func movieToRecord(m *domain.Movie) movieRecord {
	return movieRecord{
		PK:            fmt.Sprintf("MOVIE#%s", m.MovieId.String()),
		SK:            fmt.Sprintf("META#%s", m.MovieId.String()),
		MovieId:       m.MovieId.String(),
		Title:         m.Title,
		Overview:      m.Overview,
		Genre:         string(m.Genre),
		Runtime:       m.Runtime,
		ReleaseDate:   m.ReleaseDate,
		PosterUrl:     m.PosterUrl,
		BackdropUrl:   m.BackdropUrl,
		TmdbId:        m.TmdbId,
		Language:      m.Language,
		VoteAverage:   m.VoteAverage,
		VoteCount:     m.VoteCount,
		Popularity:    m.Popularity,
		OriginCountry: append([]string(nil), m.OriginCountry...),
		Status:        m.Status,
		LastUpdated:   m.LastUpdated,
		GSI1PK:        fmt.Sprintf("GENRE#%s", m.Genre),
		GSI1SK:        fmt.Sprintf("TITLE#%s", strings.ToLower(m.Title)),
		GSI2PK:        fmt.Sprintf("TITLE_PREFIX#%s", titlePrefix(m.Title)),
		GSI2SK:        fmt.Sprintf("TITLE#%s", strings.ToLower(m.Title)),
	}
}

func recordToMovie(record movieRecord) *domain.Movie {
	return &domain.Movie{
		MovieId:       domain.NewMovieId(record.MovieId),
		Title:         record.Title,
		Overview:      record.Overview,
		Genre:         domain.Genre(record.Genre),
		Runtime:       record.Runtime,
		ReleaseDate:   record.ReleaseDate,
		PosterUrl:     record.PosterUrl,
		BackdropUrl:   record.BackdropUrl,
		TmdbId:        record.TmdbId,
		Language:      record.Language,
		VoteAverage:   record.VoteAverage,
		VoteCount:     record.VoteCount,
		Popularity:    record.Popularity,
		OriginCountry: append([]string(nil), record.OriginCountry...),
		Status:        record.Status,
		LastUpdated:   record.LastUpdated,
	}
}

func recordsToMovies(items []map[string]types.AttributeValue) []*domain.Movie {
	var movies []*domain.Movie
	for _, item := range items {
		var record movieRecord
		if err := attributevalue.UnmarshalMap(item, &record); err != nil {
			continue
		}
		movies = append(movies, recordToMovie(record))
	}
	return movies
}

func strPtr(s string) *string {
	return &s
}

func int32Ptr(i int32) *int32 {
	return &i
}

func titlePrefix(title string) string {
	if len(title) < 3 {
		return strings.ToLower(title)
	}
	return strings.ToLower(title[:3])
}
