package infrastructure

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/lorebase/lorebase-backend/series-catalog/internal/domain"
	"github.com/lorebase/lorebase-backend/series-catalog/internal/ports"
	sharedaws "github.com/lorebase/lorebase-backend/shared/pkg/aws"
	"github.com/lorebase/lorebase-backend/shared/pkg/errors"
)

type SeriesDynamoRepository struct {
	client    sharedaws.DynamoDBClient
	tableName string
}

func NewSeriesDynamoRepository(client sharedaws.DynamoDBClient, tableName string) ports.SeriesRepository {
	return &SeriesDynamoRepository{
		client:    client,
		tableName: tableName,
	}
}

type localizedRecord struct {
	Title       string `dynamodbav:"title"`
	Description string `dynamodbav:"description"`
	PosterUrl   string `dynamodbav:"posterUrl"`
}

type episodeAirRecord struct {
	AirDate       string `dynamodbav:"airDate,omitempty"`
	EpisodeNumber int    `dynamodbav:"episodeNumber,omitempty"`
	SeasonNumber  int    `dynamodbav:"seasonNumber,omitempty"`
	Name          string `dynamodbav:"name,omitempty"`
	Overview      string `dynamodbav:"overview,omitempty"`
}

type tmdbEnrichmentRecord struct {
	VoteAverage      float64           `dynamodbav:"voteAverage,omitempty"`
	VoteCount        int               `dynamodbav:"voteCount,omitempty"`
	Popularity       float64           `dynamodbav:"popularity,omitempty"`
	OriginCountry    []string          `dynamodbav:"originCountry,omitempty"`
	EpisodeRunTime   []int             `dynamodbav:"episodeRunTime,omitempty"`
	NumberOfEpisodes int               `dynamodbav:"numberOfEpisodes,omitempty"`
	CreatedBy        []string          `dynamodbav:"createdBy,omitempty"`
	Type             string            `dynamodbav:"type,omitempty"`
	LastEpisodeToAir *episodeAirRecord `dynamodbav:"lastEpisodeToAir,omitempty"`
	NextEpisodeToAir *episodeAirRecord `dynamodbav:"nextEpisodeToAir,omitempty"`
}

type seriesRecord struct {
	PK              string                     `dynamodbav:"PK"`
	SK              string                     `dynamodbav:"SK"`
	SeriesId        string                     `dynamodbav:"seriesId"`
	Title           string                     `dynamodbav:"title"`
	Description     string                     `dynamodbav:"description"`
	Genre           string                     `dynamodbav:"genre"`
	TotalSeasons    int                        `dynamodbav:"totalSeasons"`
	PosterUrl       string                     `dynamodbav:"posterUrl"`
	BackdropUrl     string                     `dynamodbav:"backdropUrl"`
	FirstAirDate    string                     `dynamodbav:"firstAirDate"`
	Networks        []string                   `dynamodbav:"networks"`
	TmdbId          string                     `dynamodbav:"tmdbId"`
	Status          string                     `dynamodbav:"status"`
	Language        string                     `dynamodbav:"language,omitempty"`
	TmdbEnrichment  *tmdbEnrichmentRecord      `dynamodbav:"tmdbEnrichment,omitempty"`
	LastUpdated     time.Time                  `dynamodbav:"lastUpdated"`
	SchemaVersion   int                        `dynamodbav:"schemaVersion"`
	GSI1PK          string                     `dynamodbav:"GSI1PK"`
	GSI1SK          string                     `dynamodbav:"GSI1SK"`
	GSI2PK          string                     `dynamodbav:"GSI2PK"`
	GSI2SK          string                     `dynamodbav:"GSI2SK"`
	Localized       map[string]localizedRecord `dynamodbav:"localized,omitempty"`
	LocaleFetchedAt map[string]time.Time       `dynamodbav:"localeFetchedAt,omitempty"`
}

func (r *SeriesDynamoRepository) GetById(ctx context.Context, id domain.SeriesId) (*domain.Series, error) {
	result, err := r.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(r.tableName),
		Key: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: fmt.Sprintf("SERIES#%s", id.String())},
			"SK": &types.AttributeValueMemberS{Value: fmt.Sprintf("META#%s", id.String())},
		},
	})
	if err != nil {
		return nil, err
	}

	if result.Item == nil {
		return nil, errors.NewNotFound("Series")
	}

	var record seriesRecord
	err = attributevalue.UnmarshalMap(result.Item, &record)
	if err != nil {
		return nil, err
	}

	return r.toDomain(record), nil
}

func (r *SeriesDynamoRepository) SearchByTitle(ctx context.Context, query string, limit int) ([]*domain.Series, error) {
	if limit == 0 {
		limit = 20
	}

	// Query title-index GSI using GSI2PK = "TITLE" and begins_with on GSI2SK
	result, err := r.client.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(r.tableName),
		IndexName:              aws.String("title-index"),
		KeyConditionExpression: aws.String("GSI2PK = :pk AND begins_with(GSI2SK, :prefix)"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pk":     &types.AttributeValueMemberS{Value: "TITLE"},
			":prefix": &types.AttributeValueMemberS{Value: strings.ToLower(query)},
		},
		Limit: aws.Int32(int32(limit)),
	})
	if err != nil {
		return nil, err
	}

	var series []*domain.Series
	for _, item := range result.Items {
		var record seriesRecord
		err := attributevalue.UnmarshalMap(item, &record)
		if err != nil {
			continue
		}
		series = append(series, r.toDomain(record))
	}

	return series, nil
}

func (r *SeriesDynamoRepository) SearchByGenre(ctx context.Context, genre domain.Genre, limit int) ([]*domain.Series, error) {
	if limit == 0 {
		limit = 20
	}

	result, err := r.client.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(r.tableName),
		IndexName:              aws.String("genre-index"),
		KeyConditionExpression: aws.String("GSI1PK = :genre"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":genre": &types.AttributeValueMemberS{Value: fmt.Sprintf("GENRE#%s", genre)},
		},
		Limit: aws.Int32(int32(limit)),
	})
	if err != nil {
		return nil, err
	}

	var series []*domain.Series
	for _, item := range result.Items {
		var record seriesRecord
		err := attributevalue.UnmarshalMap(item, &record)
		if err != nil {
			continue
		}
		series = append(series, r.toDomain(record))
	}

	return series, nil
}

func (r *SeriesDynamoRepository) Save(ctx context.Context, series *domain.Series) error {
	record := r.toRecord(series)
	item, _ := attributevalue.MarshalMap(record)

	_, err := r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(r.tableName),
		Item:      item,
	})
	return err
}

func (r *SeriesDynamoRepository) SaveLocalized(ctx context.Context, id domain.SeriesId, locale string, data domain.LocalizedData) error {
	_, err := r.client.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName: aws.String(r.tableName),
		Key: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: fmt.Sprintf("SERIES#%s", id.String())},
			"SK": &types.AttributeValueMemberS{Value: fmt.Sprintf("META#%s", id.String())},
		},
		UpdateExpression: aws.String("SET localized.#locale = :data, localeFetchedAt.#locale = :time"),
		ExpressionAttributeNames: map[string]string{
			"#locale": locale,
		},
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":data": &types.AttributeValueMemberM{
				Value: map[string]types.AttributeValue{
					"title":       &types.AttributeValueMemberS{Value: data.Title},
					"description": &types.AttributeValueMemberS{Value: data.Description},
					"posterUrl":   &types.AttributeValueMemberS{Value: data.PosterUrl},
				},
			},
			":time": &types.AttributeValueMemberS{Value: time.Now().UTC().Format(time.RFC3339)},
		},
	})
	return err
}

func (r *SeriesDynamoRepository) Delete(ctx context.Context, id domain.SeriesId) error {
	_, err := r.client.DeleteItem(ctx, &dynamodb.DeleteItemInput{
		TableName: aws.String(r.tableName),
		Key: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: fmt.Sprintf("SERIES#%s", id.String())},
			"SK": &types.AttributeValueMemberS{Value: fmt.Sprintf("META#%s", id.String())},
		},
	})
	return err
}

func (r *SeriesDynamoRepository) BatchGetByIDs(ctx context.Context, ids []domain.SeriesId) (map[domain.SeriesId]*domain.Series, error) {
	if len(ids) == 0 {
		return map[domain.SeriesId]*domain.Series{}, nil
	}

	const maxBatchSize = 100
	result := make(map[domain.SeriesId]*domain.Series, len(ids))

	for i := 0; i < len(ids); i += maxBatchSize {
		end := i + maxBatchSize
		if end > len(ids) {
			end = len(ids)
		}
		batch := ids[i:end]

		keys := make([]map[string]types.AttributeValue, 0, len(batch))
		for _, id := range batch {
			keys = append(keys, map[string]types.AttributeValue{
				"PK": &types.AttributeValueMemberS{Value: fmt.Sprintf("SERIES#%s", id.String())},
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
			return nil, fmt.Errorf("failed to batch get series: %w", err)
		}

		responses := output.Responses[r.tableName]
		for _, item := range responses {
			var record seriesRecord
			if err := attributevalue.UnmarshalMap(item, &record); err != nil {
				return nil, fmt.Errorf("failed to unmarshal series record: %w", err)
			}
			series := r.toDomain(record)
			if series != nil {
				result[series.SeriesId] = series
			}
		}
	}

	return result, nil
}

func (r *SeriesDynamoRepository) toRecord(s *domain.Series) seriesRecord {
	rec := seriesRecord{
		PK:            fmt.Sprintf("SERIES#%s", s.SeriesId.String()),
		SK:            fmt.Sprintf("META#%s", s.SeriesId.String()),
		SeriesId:      s.SeriesId.String(),
		Title:         s.Title,
		Description:   s.Description,
		Genre:         string(s.Genre),
		TotalSeasons:  s.TotalSeasons,
		PosterUrl:     s.PosterUrl,
		BackdropUrl:   s.BackdropUrl,
		FirstAirDate:  s.FirstAirDate,
		Networks:      s.Networks,
		TmdbId:        s.TmdbId,
		Status:        s.Status,
		Language:      s.Language,
		LastUpdated:   s.LastUpdated,
		SchemaVersion: s.SchemaVersion,
		GSI1PK:        fmt.Sprintf("GENRE#%s", s.Genre),
		GSI1SK:        s.SeriesId.String(),
		GSI2PK:        "TITLE",
		GSI2SK:        strings.ToLower(s.Title),
	}

	if len(s.Localized) > 0 {
		rec.Localized = make(map[string]localizedRecord, len(s.Localized))
		for locale, ld := range s.Localized {
			rec.Localized[locale] = localizedRecord{
				Title:       ld.Title,
				Description: ld.Description,
				PosterUrl:   ld.PosterUrl,
			}
		}
	}

	if len(s.LocaleFetchedAt) > 0 {
		rec.LocaleFetchedAt = make(map[string]time.Time, len(s.LocaleFetchedAt))
		for locale, fetchedAt := range s.LocaleFetchedAt {
			rec.LocaleFetchedAt[locale] = fetchedAt
		}
	}

	if s.TmdbEnrichment != nil {
		e := s.TmdbEnrichment
		record := &tmdbEnrichmentRecord{
			VoteAverage:      e.VoteAverage,
			VoteCount:        e.VoteCount,
			Popularity:       e.Popularity,
			OriginCountry:    e.OriginCountry,
			EpisodeRunTime:   e.EpisodeRunTime,
			NumberOfEpisodes: e.NumberOfEpisodes,
			CreatedBy:        e.CreatedBy,
			Type:             e.Type,
		}
		if e.LastEpisodeToAir != nil {
			record.LastEpisodeToAir = &episodeAirRecord{
				AirDate:       e.LastEpisodeToAir.AirDate,
				EpisodeNumber: e.LastEpisodeToAir.EpisodeNumber,
				SeasonNumber:  e.LastEpisodeToAir.SeasonNumber,
				Name:          e.LastEpisodeToAir.Name,
				Overview:      e.LastEpisodeToAir.Overview,
			}
		}
		if e.NextEpisodeToAir != nil {
			record.NextEpisodeToAir = &episodeAirRecord{
				AirDate:       e.NextEpisodeToAir.AirDate,
				EpisodeNumber: e.NextEpisodeToAir.EpisodeNumber,
				SeasonNumber:  e.NextEpisodeToAir.SeasonNumber,
				Name:          e.NextEpisodeToAir.Name,
				Overview:      e.NextEpisodeToAir.Overview,
			}
		}
		rec.TmdbEnrichment = record
	}

	return rec
}

func (r *SeriesDynamoRepository) toDomain(record seriesRecord) *domain.Series {
	s := &domain.Series{
		SeriesId:      domain.NewSeriesId(record.SeriesId),
		Title:         record.Title,
		Description:   record.Description,
		Genre:         domain.Genre(record.Genre),
		TotalSeasons:  record.TotalSeasons,
		PosterUrl:     record.PosterUrl,
		BackdropUrl:   record.BackdropUrl,
		FirstAirDate:  record.FirstAirDate,
		Networks:      record.Networks,
		TmdbId:        record.TmdbId,
		Status:        record.Status,
		Language:      record.Language,
		LastUpdated:   record.LastUpdated,
		SchemaVersion: record.SchemaVersion,
	}

	if record.Localized != nil {
		s.Localized = make(map[string]domain.LocalizedData, len(record.Localized))
		for locale, lr := range record.Localized {
			s.Localized[locale] = domain.LocalizedData{
				Title:       lr.Title,
				Description: lr.Description,
				PosterUrl:   lr.PosterUrl,
			}
		}
	}

	if record.LocaleFetchedAt != nil {
		s.LocaleFetchedAt = record.LocaleFetchedAt
	}

	if record.TmdbEnrichment != nil {
		e := record.TmdbEnrichment
		enrich := &domain.TmdbEnrichment{
			VoteAverage:      e.VoteAverage,
			VoteCount:        e.VoteCount,
			Popularity:       e.Popularity,
			OriginCountry:    e.OriginCountry,
			EpisodeRunTime:   e.EpisodeRunTime,
			NumberOfEpisodes: e.NumberOfEpisodes,
			CreatedBy:        e.CreatedBy,
			Type:             e.Type,
		}
		if e.LastEpisodeToAir != nil {
			enrich.LastEpisodeToAir = &domain.EpisodeAirInfo{
				AirDate:       e.LastEpisodeToAir.AirDate,
				EpisodeNumber: e.LastEpisodeToAir.EpisodeNumber,
				SeasonNumber:  e.LastEpisodeToAir.SeasonNumber,
				Name:          e.LastEpisodeToAir.Name,
				Overview:      e.LastEpisodeToAir.Overview,
			}
		}
		if e.NextEpisodeToAir != nil {
			enrich.NextEpisodeToAir = &domain.EpisodeAirInfo{
				AirDate:       e.NextEpisodeToAir.AirDate,
				EpisodeNumber: e.NextEpisodeToAir.EpisodeNumber,
				SeasonNumber:  e.NextEpisodeToAir.SeasonNumber,
				Name:          e.NextEpisodeToAir.Name,
				Overview:      e.NextEpisodeToAir.Overview,
			}
		}
		s.TmdbEnrichment = enrich
	}

	return s
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
