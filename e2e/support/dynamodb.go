package support

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

type DynamoHelper struct {
	cfg    *Config
	client *dynamodb.Client
}

type SeriesSeedRecord struct {
	PK            string    `dynamodbav:"PK"`
	SK            string    `dynamodbav:"SK"`
	SeriesId      string    `dynamodbav:"seriesId"`
	Title         string    `dynamodbav:"title"`
	Description   string    `dynamodbav:"description"`
	Genre         string    `dynamodbav:"genre"`
	TotalSeasons  int       `dynamodbav:"totalSeasons"`
	PosterUrl     string    `dynamodbav:"posterUrl"`
	BackdropUrl   string    `dynamodbav:"backdropUrl"`
	FirstAirDate  string    `dynamodbav:"firstAirDate"`
	Networks      []string  `dynamodbav:"networks"`
	TmdbId        string    `dynamodbav:"tmdbId"`
	LastUpdated   time.Time `dynamodbav:"lastUpdated"`
	SchemaVersion int       `dynamodbav:"schemaVersion"`
	Status        string    `dynamodbav:"status"`
	GSI1PK        string    `dynamodbav:"GSI1PK"`
	GSI1SK        string    `dynamodbav:"GSI1SK"`
	GSI2PK        string    `dynamodbav:"GSI2PK"`
	GSI2SK        string    `dynamodbav:"GSI2SK"`
}

type SeasonRatingRecord struct {
	SeasonNumber int       `dynamodbav:"seasonNumber"`
	Rating       int       `dynamodbav:"rating"`
	RatedAt      time.Time `dynamodbav:"ratedAt"`
}

type TrackingSeedRecord struct {
	PK            string                `dynamodbav:"PK"`
	SK            string                `dynamodbav:"SK"`
	GSI1PK        string                `dynamodbav:"GSI1PK"`
	GSI1SK        string                `dynamodbav:"GSI1SK"`
	GSI2PK        string                `dynamodbav:"GSI2PK"`
	GSI2SK        string                `dynamodbav:"GSI2SK"`
	TrackingId    string                `dynamodbav:"trackingId"`
	UserId        string                `dynamodbav:"userId"`
	SeriesId      string                `dynamodbav:"seriesId"`
	Status        string                `dynamodbav:"status"`
	SeriesRating  *int                  `dynamodbav:"seriesRating,omitempty"`
	SeriesReview  string                `dynamodbav:"seriesReview,omitempty"`
	SeasonRatings []SeasonRatingRecord  `dynamodbav:"seasonRatings,omitempty"`
	AddedAt       time.Time             `dynamodbav:"addedAt"`
	LastUpdated   time.Time             `dynamodbav:"lastUpdated"`
}

func NewDynamoHelper(cfg *Config) *DynamoHelper {
	return &DynamoHelper{cfg: cfg}
}

func (d *DynamoHelper) ensureClient() error {
	if d.client != nil {
		return nil
	}

	var opts []func(*config.LoadOptions) error
	if d.cfg.AWSRegion != "" {
		opts = append(opts, config.WithRegion(d.cfg.AWSRegion))
	}

	awsCfg, err := config.LoadDefaultConfig(context.Background(), opts...)
	if err != nil {
		return fmt.Errorf("failed to load AWS config: %w", err)
	}

	var dynaOpts []func(*dynamodb.Options)
	if d.cfg.DynamoEndpoint != "" {
		dynaOpts = append(dynaOpts, func(o *dynamodb.Options) {
			o.BaseEndpoint = aws.String(d.cfg.DynamoEndpoint)
		})
	}

	d.client = dynamodb.NewFromConfig(awsCfg, dynaOpts...)
	return nil
}

func (d *DynamoHelper) SeedSeries(ctx context.Context, seriesId, title, description, genre, tmdbId string, totalSeasons int, status string, posterUrl string) error {
	if err := d.ensureClient(); err != nil {
		return err
	}

	now := time.Now().UTC()

	record := SeriesSeedRecord{
		PK:            "SERIES#" + seriesId,
		SK:            "META#" + seriesId,
		SeriesId:      seriesId,
		Title:         title,
		Description:   description,
		Genre:         genre,
		TotalSeasons:  totalSeasons,
		PosterUrl:     posterUrl,
		BackdropUrl:   "",
		FirstAirDate:  "",
		Networks:      []string{},
		TmdbId:        tmdbId,
		LastUpdated:   now,
		SchemaVersion: 3,
		Status:        status,
		GSI1PK:        "GENRE#" + genre,
		GSI1SK:        seriesId,
		GSI2PK:        "TITLE",
		GSI2SK:        strings.ToLower(title),
	}

	item, err := attributevalue.MarshalMap(record)
	if err != nil {
		return fmt.Errorf("failed to marshal series record: %w", err)
	}

	_, err = d.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(d.cfg.SeriesTableName),
		Item:      item,
	})
	if err != nil {
		return fmt.Errorf("failed to seed series: %w", err)
	}

	return nil
}

func (d *DynamoHelper) SeedLegacySeries(ctx context.Context, seriesId, title, description, genre, tmdbId string, totalSeasons int) error {
	if err := d.ensureClient(); err != nil {
		return err
	}

	now := time.Now().UTC()

	record := SeriesSeedRecord{
		PK:            "SERIES#" + seriesId,
		SK:            "META#" + seriesId,
		SeriesId:      seriesId,
		Title:         title,
		Description:   description,
		Genre:         genre,
		TotalSeasons:  totalSeasons,
		PosterUrl:     "",
		BackdropUrl:   "",
		FirstAirDate:  "",
		Networks:      []string{},
		TmdbId:        tmdbId,
		LastUpdated:   now,
		SchemaVersion: 0,
		GSI1PK:        "GENRE#" + genre,
		GSI1SK:        seriesId,
		GSI2PK:        "TITLE",
		GSI2SK:        strings.ToLower(title),
	}

	item, err := attributevalue.MarshalMap(record)
	if err != nil {
		return fmt.Errorf("failed to marshal legacy series record: %w", err)
	}

	_, err = d.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(d.cfg.SeriesTableName),
		Item:      item,
	})
	if err != nil {
		return fmt.Errorf("failed to seed legacy series: %w", err)
	}

	return nil
}

func (d *DynamoHelper) SeedTracking(ctx context.Context, userId, seriesId, status string) error {
	if err := d.ensureClient(); err != nil {
		return err
	}

	now := time.Now().UTC()
	trackingId := "TRACKING#e2e-" + seriesId + "-" + userId

	record := TrackingSeedRecord{
		PK:            "USER#" + userId,
		SK:            "TRACKING#" + seriesId,
		GSI1PK:        "SERIES#" + seriesId,
		GSI1SK:        "USER#" + userId,
		GSI2PK:        "STATUS#" + status,
		GSI2SK:        "USER#" + userId + "#SERIES#" + seriesId,
		TrackingId:    trackingId,
		UserId:        userId,
		SeriesId:      seriesId,
		Status:        status,
		SeasonRatings: []SeasonRatingRecord{},
		AddedAt:       now,
		LastUpdated:   now,
	}

	item, err := attributevalue.MarshalMap(record)
	if err != nil {
		return fmt.Errorf("failed to marshal tracking record: %w", err)
	}

	_, err = d.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(d.cfg.TrackingTableName),
		Item:      item,
	})
	if err != nil {
		return fmt.Errorf("failed to seed tracking: %w", err)
	}

	return nil
}

func (d *DynamoHelper) Cleanup(ctx context.Context, keys []CleanupKey) {
	if err := d.ensureClient(); err != nil {
		return
	}

	for _, k := range keys {
		tableName := d.cfg.SeriesTableName
		if k.Table == "tracking" {
			tableName = d.cfg.TrackingTableName
		}

		_, _ = d.client.DeleteItem(ctx, &dynamodb.DeleteItemInput{
			TableName: aws.String(tableName),
			Key: map[string]types.AttributeValue{
				"PK": &types.AttributeValueMemberS{Value: k.PK},
				"SK": &types.AttributeValueMemberS{Value: k.SK},
			},
		})
	}
}

func (d *DynamoHelper) GetSeries(ctx context.Context, seriesId string) (map[string]interface{}, error) {
	if err := d.ensureClient(); err != nil {
		return nil, err
	}

	result, err := d.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(d.cfg.SeriesTableName),
		Key: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: "SERIES#" + seriesId},
			"SK": &types.AttributeValueMemberS{Value: "META#" + seriesId},
		},
		ConsistentRead: aws.Bool(true),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get series %q: %w", seriesId, err)
	}
	if result.Item == nil {
		return nil, nil
	}

	item := make(map[string]interface{})
	for k, v := range result.Item {
		switch attr := v.(type) {
		case *types.AttributeValueMemberS:
			item[k] = attr.Value
		case *types.AttributeValueMemberN:
			item[k] = attr.Value
		case *types.AttributeValueMemberSS:
			item[k] = attr.Value
		case *types.AttributeValueMemberNS:
			item[k] = attr.Value
		case *types.AttributeValueMemberBOOL:
			item[k] = attr.Value
		default:
			item[k] = fmt.Sprintf("%v", v)
		}
	}
	return item, nil
}

func (d *DynamoHelper) ClearSeriesCatalog(ctx context.Context) error {
	if err := d.ensureClient(); err != nil {
		return err
	}

	const maxBatchSize = 25
	var lastKey map[string]types.AttributeValue

	for {
		result, err := d.client.Scan(ctx, &dynamodb.ScanInput{
			TableName: aws.String(d.cfg.SeriesTableName),
			FilterExpression: aws.String("begins_with(PK, :prefix)"),
			ExpressionAttributeValues: map[string]types.AttributeValue{
				":prefix": &types.AttributeValueMemberS{Value: "SERIES#"},
			},
			ExclusiveStartKey: lastKey,
		})
		if err != nil {
			return err
		}

		items := result.Items
		for i := 0; i < len(items); i += maxBatchSize {
			end := i + maxBatchSize
			if end > len(items) {
				end = len(items)
			}
			batch := items[i:end]

			deleteReqs := make([]types.WriteRequest, len(batch))
			for j, item := range batch {
				deleteReqs[j] = types.WriteRequest{
					DeleteRequest: &types.DeleteRequest{
						Key: map[string]types.AttributeValue{
							"PK": item["PK"],
							"SK": item["SK"],
						},
					},
				}
			}

			_, err = d.client.BatchWriteItem(ctx, &dynamodb.BatchWriteItemInput{
				RequestItems: map[string][]types.WriteRequest{
					d.cfg.SeriesTableName: deleteReqs,
				},
			})
			if err != nil {
				return fmt.Errorf("failed to batch delete series: %w", err)
			}
		}

		lastKey = result.LastEvaluatedKey
		if lastKey == nil {
			break
		}
	}

	return nil
}

func (d *DynamoHelper) ClearUserTracking(ctx context.Context, userId string) error {
	if err := d.ensureClient(); err != nil {
		return err
	}

	result, err := d.client.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(d.cfg.TrackingTableName),
		KeyConditionExpression: aws.String("PK = :pk AND begins_with(SK, :sk)"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pk": &types.AttributeValueMemberS{Value: "USER#" + userId},
			":sk": &types.AttributeValueMemberS{Value: "TRACKING#"},
		},
	})
	if err != nil {
		return err
	}

	for _, item := range result.Items {
		pk := item["PK"].(*types.AttributeValueMemberS).Value
		sk := item["SK"].(*types.AttributeValueMemberS).Value
		_, _ = d.client.DeleteItem(ctx, &dynamodb.DeleteItemInput{
			TableName: aws.String(d.cfg.TrackingTableName),
			Key: map[string]types.AttributeValue{
				"PK": &types.AttributeValueMemberS{Value: pk},
				"SK": &types.AttributeValueMemberS{Value: sk},
			},
		})
	}

	return nil
}
