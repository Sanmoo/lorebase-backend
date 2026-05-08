package infrastructure

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	sharedaws "github.com/lorebase/lorebase-backend/shared/pkg/aws"
	"github.com/lorebase/lorebase-backend/shared/pkg/errors"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/entity"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/ports"
)

type TrackingDynamoRepository struct {
	client    sharedaws.DynamoDBClient
	tableName string
}

func NewTrackingDynamoRepository(client sharedaws.DynamoDBClient, tableName string) ports.TrackingRepository {
	return &TrackingDynamoRepository{
		client:    client,
		tableName: tableName,
	}
}

// trackingRecord represents the DynamoDB record structure
type trackingRecord struct {
	PK            string            `dynamodbav:"PK"`            // USER#<userId>
	SK            string            `dynamodbav:"SK"`            // TRACKING#<seriesId>
	GSI1PK        string            `dynamodbav:"GSI1PK"`        // SERIES#<seriesId>
	GSI1SK        string            `dynamodbav:"GSI1SK"`        // USER#<userId>
	GSI2PK        string            `dynamodbav:"GSI2PK"`        // STATUS#<status>
	GSI2SK        string            `dynamodbav:"GSI2SK"`        // USER#<userId>#SERIES#<seriesId>
	TrackingId    string            `dynamodbav:"trackingId"`
	UserId        string            `dynamodbav:"userId"`
	SeriesId      string            `dynamodbav:"seriesId"`
	Status        string            `dynamodbav:"status"`
	SeriesRating  *int              `dynamodbav:"seriesRating,omitempty"`
	SeriesReview  string            `dynamodbav:"seriesReview,omitempty"`
	SeasonRatings []seasonRatingRecord `dynamodbav:"seasonRatings,omitempty"`
	AddedAt       time.Time         `dynamodbav:"addedAt"`
	LastUpdated   time.Time         `dynamodbav:"lastUpdated"`
}

type seasonRatingRecord struct {
	SeasonNumber int       `dynamodbav:"seasonNumber"`
	Rating       int       `dynamodbav:"rating"`
	RatedAt      time.Time `dynamodbav:"ratedAt"`
}

func (r *TrackingDynamoRepository) GetById(ctx context.Context, id valueobject.TrackingId) (*entity.TrackedSeries, error) {
	// Scan is required because TrackingId is not the primary key
	// In production, consider adding a GSI for tracking ID lookups
	result, err := r.client.Scan(ctx, &dynamodb.ScanInput{
		TableName:        aws.String(r.tableName),
		FilterExpression: aws.String("trackingId = :trackingId"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":trackingId": &types.AttributeValueMemberS{Value: id.String()},
		},
	})
	if err != nil {
		return nil, err
	}

	if len(result.Items) == 0 {
		return nil, errors.NewNotFound("TrackedSeries")
	}

	var record trackingRecord
	err = attributevalue.UnmarshalMap(result.Items[0], &record)
	if err != nil {
		return nil, err
	}

	return r.toDomain(record), nil
}

func (r *TrackingDynamoRepository) GetByUserAndSeries(ctx context.Context, userId valueobject.UserId, seriesId valueobject.SeriesId) (*entity.TrackedSeries, error) {
	result, err := r.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(r.tableName),
		Key: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: fmt.Sprintf("USER#%s", userId.String())},
			"SK": &types.AttributeValueMemberS{Value: fmt.Sprintf("TRACKING#%s", seriesId.String())},
		},
	})
	if err != nil {
		return nil, err
	}

	if result.Item == nil {
		return nil, errors.NewNotFound("TrackedSeries")
	}

	var record trackingRecord
	err = attributevalue.UnmarshalMap(result.Item, &record)
	if err != nil {
		return nil, err
	}

	return r.toDomain(record), nil
}

func (r *TrackingDynamoRepository) ListByUser(ctx context.Context, userId valueobject.UserId, status domain.TrackingStatus, limit int) ([]*entity.TrackedSeries, error) {
	if limit == 0 {
		limit = 20
	}

	var result *dynamodb.QueryOutput
	var err error

	if status.IsValid() {
		// Query by status using GSI2
		result, err = r.client.Query(ctx, &dynamodb.QueryInput{
			TableName:              aws.String(r.tableName),
			IndexName:              aws.String("status-index"),
			KeyConditionExpression: aws.String("GSI2PK = :status AND begins_with(GSI2SK, :userPrefix)"),
			ExpressionAttributeValues: map[string]types.AttributeValue{
				":status":      &types.AttributeValueMemberS{Value: fmt.Sprintf("STATUS#%s", status)},
				":userPrefix":  &types.AttributeValueMemberS{Value: fmt.Sprintf("USER#%s#", userId.String())},
			},
			Limit: aws.Int32(int32(limit)),
		})
	} else {
		// Query all user tracking entries by PK
		result, err = r.client.Query(ctx, &dynamodb.QueryInput{
			TableName:              aws.String(r.tableName),
			KeyConditionExpression: aws.String("PK = :pk"),
			ExpressionAttributeValues: map[string]types.AttributeValue{
				":pk": &types.AttributeValueMemberS{Value: fmt.Sprintf("USER#%s", userId.String())},
			},
			Limit: aws.Int32(int32(limit)),
		})
	}

	if err != nil {
		return nil, err
	}

	var trackings []*entity.TrackedSeries
	for _, item := range result.Items {
		var record trackingRecord
		err := attributevalue.UnmarshalMap(item, &record)
		if err != nil {
			continue
		}
		trackings = append(trackings, r.toDomain(record))
	}

	return trackings, nil
}

func (r *TrackingDynamoRepository) ListByStatus(ctx context.Context, status domain.TrackingStatus, limit int) ([]*entity.TrackedSeries, error) {
	if limit == 0 {
		limit = 20
	}

	if !status.IsValid() {
		return nil, errors.NewValidation("status", "invalid tracking status")
	}

	result, err := r.client.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(r.tableName),
		IndexName:              aws.String("status-index"),
		KeyConditionExpression: aws.String("GSI2PK = :status"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":status": &types.AttributeValueMemberS{Value: fmt.Sprintf("STATUS#%s", status)},
		},
		Limit: aws.Int32(int32(limit)),
	})
	if err != nil {
		return nil, err
	}

	var trackings []*entity.TrackedSeries
	for _, item := range result.Items {
		var record trackingRecord
		err := attributevalue.UnmarshalMap(item, &record)
		if err != nil {
			continue
		}
		trackings = append(trackings, r.toDomain(record))
	}

	return trackings, nil
}

func (r *TrackingDynamoRepository) CountByUserAndStatus(ctx context.Context, userId valueobject.UserId, status domain.TrackingStatus) (int, error) {
	var result *dynamodb.QueryOutput
	var err error

	if status.IsValid() {
		result, err = r.client.Query(ctx, &dynamodb.QueryInput{
			TableName:              aws.String(r.tableName),
			IndexName:              aws.String("status-index"),
			Select:                 types.SelectCount,
			KeyConditionExpression: aws.String("GSI2PK = :status AND begins_with(GSI2SK, :userPrefix)"),
			ExpressionAttributeValues: map[string]types.AttributeValue{
				":status":     &types.AttributeValueMemberS{Value: fmt.Sprintf("STATUS#%s", status)},
				":userPrefix": &types.AttributeValueMemberS{Value: fmt.Sprintf("USER#%s#", userId.String())},
			},
		})
	} else {
		result, err = r.client.Query(ctx, &dynamodb.QueryInput{
			TableName:              aws.String(r.tableName),
			Select:                 types.SelectCount,
			KeyConditionExpression: aws.String("PK = :pk"),
			ExpressionAttributeValues: map[string]types.AttributeValue{
				":pk": &types.AttributeValueMemberS{Value: fmt.Sprintf("USER#%s", userId.String())},
			},
		})
	}
	if err != nil {
		return 0, fmt.Errorf("failed to count tracking by status: %w", err)
	}

	return int(result.Count), nil
}

func (r *TrackingDynamoRepository) Save(ctx context.Context, tracking *entity.TrackedSeries) error {
	record := r.toRecord(tracking)
	item, _ := attributevalue.MarshalMap(record)

	_, err := r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(r.tableName),
		Item:      item,
	})
	return err
}

func (r *TrackingDynamoRepository) Delete(ctx context.Context, id valueobject.TrackingId) error {
	// First need to find the record by trackingId to get PK and SK
	tracked, err := r.GetById(ctx, id)
	if err != nil {
		return err
	}

	_, err = r.client.DeleteItem(ctx, &dynamodb.DeleteItemInput{
		TableName: aws.String(r.tableName),
		Key: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: fmt.Sprintf("USER#%s", tracked.UserId.String())},
			"SK": &types.AttributeValueMemberS{Value: fmt.Sprintf("TRACKING#%s", tracked.SeriesId.String())},
		},
	})
	return err
}

func (r *TrackingDynamoRepository) toRecord(t *entity.TrackedSeries) trackingRecord {
	var seasonRatings []seasonRatingRecord
	for _, sr := range t.SeasonRatings {
		seasonRatings = append(seasonRatings, seasonRatingRecord{
			SeasonNumber: sr.SeasonNumber,
			Rating:       sr.Rating,
			RatedAt:      sr.RatedAt,
		})
	}

	return trackingRecord{
		PK:            fmt.Sprintf("USER#%s", t.UserId.String()),
		SK:            fmt.Sprintf("TRACKING#%s", t.SeriesId.String()),
		GSI1PK:        fmt.Sprintf("SERIES#%s", t.SeriesId.String()),
		GSI1SK:        fmt.Sprintf("USER#%s", t.UserId.String()),
		GSI2PK:        fmt.Sprintf("STATUS#%s", t.Status),
		GSI2SK:        fmt.Sprintf("USER#%s#SERIES#%s", t.UserId.String(), t.SeriesId.String()),
		TrackingId:    t.TrackingId.String(),
		UserId:        t.UserId.String(),
		SeriesId:      t.SeriesId.String(),
		Status:        string(t.Status),
		SeriesRating:  t.SeriesRating,
		SeriesReview:  t.SeriesReview,
		SeasonRatings: seasonRatings,
		AddedAt:       t.AddedAt,
		LastUpdated:   t.LastUpdated,
	}
}

func (r *TrackingDynamoRepository) toDomain(record trackingRecord) *entity.TrackedSeries {
	var seasonRatings []valueobject.SeasonRating
	for _, sr := range record.SeasonRatings {
		seasonRatings = append(seasonRatings, valueobject.SeasonRating{
			SeasonNumber: sr.SeasonNumber,
			Rating:       sr.Rating,
			RatedAt:      sr.RatedAt,
		})
	}

	return &entity.TrackedSeries{
		TrackingId:    valueobject.NewTrackingId(record.TrackingId),
		UserId:        valueobject.NewUserId(record.UserId),
		SeriesId:      valueobject.NewSeriesId(record.SeriesId),
		Status:        domain.TrackingStatus(record.Status),
		SeriesRating:  record.SeriesRating,
		SeriesReview:  record.SeriesReview,
		SeasonRatings: seasonRatings,
		AddedAt:       record.AddedAt,
		LastUpdated:   record.LastUpdated,
	}
}
