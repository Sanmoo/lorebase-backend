package infrastructure

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	sharedaws "github.com/lorebase/lorebase-backend/shared/pkg/aws"
	"github.com/lorebase/lorebase-backend/shared/pkg/errors"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/aggregate"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/entity"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/event"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/ports"
)

type TrackingDynamoRepository struct {
	client    sharedaws.DynamoDBClient
	tableName string
	publisher ports.TrackingActionPublisher
}

func NewTrackingDynamoRepository(client sharedaws.DynamoDBClient, tableName string) ports.TrackingRepository {
	return NewTrackingDynamoRepositoryWithPublisher(client, tableName, nil)
}

func NewTrackingDynamoRepositoryWithPublisher(client sharedaws.DynamoDBClient, tableName string, publisher ports.TrackingActionPublisher) ports.TrackingRepository {
	return &TrackingDynamoRepository{
		client:    client,
		tableName: tableName,
		publisher: publisher,
	}
}

type outboxRecord struct {
	PK        string `dynamodbav:"PK"`
	SK        string `dynamodbav:"SK"`
	EventId   string `dynamodbav:"eventId"`
	EventType string `dynamodbav:"eventType"`
	UserId    string `dynamodbav:"userId"`
	MediaId   string `dynamodbav:"mediaId"`
	MediaType string `dynamodbav:"mediaType"`
	Metadata  string `dynamodbav:"metadata"`
	CreatedAt string `dynamodbav:"createdAt"`
	ExpiresAt int64  `dynamodbav:"expiresAt"`
}

type trackingRecord struct {
	PK               string               `dynamodbav:"PK"`
	SK               string               `dynamodbav:"SK"`
	GSI1PK           string               `dynamodbav:"GSI1PK"`
	GSI1SK           string               `dynamodbav:"GSI1SK"`
	GSI2PK           string               `dynamodbav:"GSI2PK"`
	GSI2SK           string               `dynamodbav:"GSI2SK"`
	GSI3PK           string               `dynamodbav:"GSI3PK"`
	GSI3SK           string               `dynamodbav:"GSI3SK"`
	TrackingId       string               `dynamodbav:"trackingId"`
	UserId           string               `dynamodbav:"userId"`
	MediaId          string               `dynamodbav:"mediaId"`
	MediaType        string               `dynamodbav:"mediaType"`
	Status           string               `dynamodbav:"status"`
	Rating           *int                 `dynamodbav:"rating,omitempty"`
	Review           string               `dynamodbav:"review,omitempty"`
	SelectedPlatform string               `dynamodbav:"selectedPlatform,omitempty"`
	HoursPlayed      *float64             `dynamodbav:"hoursPlayed,omitempty"`
	SeasonRatings    []seasonRatingRecord `dynamodbav:"seasonRatings,omitempty"`
	AddedAt          time.Time            `dynamodbav:"addedAt"`
	LastUpdated      time.Time            `dynamodbav:"lastUpdated"`
}

type seasonRatingRecord struct {
	SeasonNumber int       `dynamodbav:"seasonNumber"`
	Rating       int       `dynamodbav:"rating"`
	RatedAt      time.Time `dynamodbav:"ratedAt"`
}

func (r *TrackingDynamoRepository) GetById(ctx context.Context, id valueobject.TrackingId) (*entity.TrackedMedia, error) {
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
		return nil, errors.NewNotFound("TrackedMedia")
	}

	var record trackingRecord
	err = attributevalue.UnmarshalMap(result.Items[0], &record)
	if err != nil {
		return nil, err
	}

	return r.toDomain(record), nil
}

func trackingSK(mediaType valueobject.MediaType, mediaId valueobject.MediaId) string {
	if mediaType.IsValid() {
		return fmt.Sprintf("TRACKING#%s#%s", mediaType.String(), mediaId.String())
	}
	return fmt.Sprintf("TRACKING#%s", mediaId.String())
}

func (r *TrackingDynamoRepository) GetByUserAndMedia(ctx context.Context, userId valueobject.UserId, mediaId valueobject.MediaId, mediaType valueobject.MediaType) (*entity.TrackedMedia, error) {
	pk := fmt.Sprintf("USER#%s", userId.String())
	keys := []string{trackingSK(mediaType, mediaId)}
	legacySK := trackingSK(valueobject.MediaType(""), mediaId)
	if keys[0] != legacySK {
		keys = append(keys, legacySK)
	}

	for _, sk := range keys {
		result, err := r.client.GetItem(ctx, &dynamodb.GetItemInput{
			TableName: aws.String(r.tableName),
			Key: map[string]types.AttributeValue{
				"PK": &types.AttributeValueMemberS{Value: pk},
				"SK": &types.AttributeValueMemberS{Value: sk},
			},
		})
		if err != nil {
			return nil, err
		}
		if result.Item == nil {
			continue
		}

		var record trackingRecord
		err = attributevalue.UnmarshalMap(result.Item, &record)
		if err != nil {
			return nil, err
		}
		return r.toDomain(record), nil
	}

	return nil, errors.NewNotFound("TrackedMedia")
}

func (r *TrackingDynamoRepository) ListByUser(ctx context.Context, userId valueobject.UserId, status domain.TrackingStatus, mediaType *valueobject.MediaType, limit int) ([]*entity.TrackedMedia, error) {
	if limit <= 0 {
		limit = 20
	}

	var result *dynamodb.QueryOutput
	var err error

	if status.IsValid() {
		exprAttr := map[string]types.AttributeValue{
			":status": &types.AttributeValueMemberS{Value: fmt.Sprintf("STATUS#%s", status)},
		}
		keyCond := "GSI2PK = :status"

		if mediaType != nil {
			keyCond += " AND begins_with(GSI2SK, :mediaTypePrefix)"
			exprAttr[":mediaTypePrefix"] = &types.AttributeValueMemberS{
				Value: fmt.Sprintf("MEDIA_TYPE#%s#USER#%s#", mediaType.String(), userId.String()),
			}
		} else {
			exprAttr[":userId"] = &types.AttributeValueMemberS{Value: userId.String()}
		}

		var collected []*entity.TrackedMedia
		var startKey map[string]types.AttributeValue

		for {
			queryInput := &dynamodb.QueryInput{
				TableName:                 aws.String(r.tableName),
				IndexName:                 aws.String("status-index"),
				KeyConditionExpression:    aws.String(keyCond),
				ExpressionAttributeValues: exprAttr,
				Limit:                     aws.Int32(int32(limit - len(collected))),
				ExclusiveStartKey:         startKey,
			}
			if mediaType == nil {
				f := "userId = :userId"
				queryInput.FilterExpression = &f
			}

			result, err = r.client.Query(ctx, queryInput)
			if err != nil {
				return nil, err
			}

			for _, item := range result.Items {
				var record trackingRecord
				if unmarshalErr := attributevalue.UnmarshalMap(item, &record); unmarshalErr != nil {
					continue
				}
				collected = append(collected, r.toDomain(record))
				if len(collected) >= limit {
					break
				}
			}

			if len(result.LastEvaluatedKey) == 0 || len(collected) >= limit {
				break
			}
			startKey = result.LastEvaluatedKey
		}

		return collected, nil
	} else {
		// When a FilterExpression is present (e.g. mediaType filter), DynamoDB applies
		// it AFTER fetching up to Limit items. Items matching the filter that fall
		// beyond the Limit are silently dropped. To work around this, we loop via
		// ExclusiveStartKey until we collect enough matching items or exhaust the
		// partition.
		if mediaType != nil {
			var collected []*entity.TrackedMedia
			var startKey map[string]types.AttributeValue

			for {
				queryInput := &dynamodb.QueryInput{
					TableName:              aws.String(r.tableName),
					KeyConditionExpression: aws.String("PK = :pk AND begins_with(SK, :trackingPrefix)"),
					ExpressionAttributeValues: map[string]types.AttributeValue{
						":pk":             &types.AttributeValueMemberS{Value: fmt.Sprintf("USER#%s", userId.String())},
						":trackingPrefix": &types.AttributeValueMemberS{Value: "TRACKING#"},
						":mediaType":      &types.AttributeValueMemberS{Value: mediaType.String()},
					},
					FilterExpression:  aws.String("mediaType = :mediaType"),
					Limit:             aws.Int32(int32(limit)),
					ExclusiveStartKey: startKey,
				}
				result, err = r.client.Query(ctx, queryInput)
				if err != nil {
					return nil, err
				}

				for _, item := range result.Items {
					var record trackingRecord
					unmarshalErr := attributevalue.UnmarshalMap(item, &record)
					if unmarshalErr != nil {
						continue
					}
					// Client-side filter check for safety (DynamoDB FilterExpression
					// is also applied server-side, but we verify here for correctness
					// in pagination loops where the limit check depends on collected count).
					if record.MediaType != mediaType.String() {
						continue
					}
					collected = append(collected, r.toDomain(record))
					if len(collected) >= limit {
						break
					}
				}

				if len(result.LastEvaluatedKey) == 0 || len(collected) >= limit {
					break
				}
				startKey = result.LastEvaluatedKey
			}

			return collected, nil
		}

		// No FilterExpression: single query is sufficient
		queryInput := &dynamodb.QueryInput{
			TableName:              aws.String(r.tableName),
			KeyConditionExpression: aws.String("PK = :pk AND begins_with(SK, :trackingPrefix)"),
			ExpressionAttributeValues: map[string]types.AttributeValue{
				":pk":             &types.AttributeValueMemberS{Value: fmt.Sprintf("USER#%s", userId.String())},
				":trackingPrefix": &types.AttributeValueMemberS{Value: "TRACKING#"},
			},
			Limit: aws.Int32(int32(limit)),
		}
		result, err = r.client.Query(ctx, queryInput)
	}

	if err != nil {
		return nil, err
	}

	var trackings []*entity.TrackedMedia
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

func (r *TrackingDynamoRepository) ListPublicByUser(ctx context.Context, userId valueobject.UserId, status domain.TrackingStatus, mediaType *valueobject.MediaType, limit int, cursor string) (*ports.PublicTrackingRepositoryPage, error) {
	if limit <= 0 {
		limit = 20
	}
	expectedGSI3PK := fmt.Sprintf("USER#%s", userId.String())
	startKey, err := decodePublicUserCursor(cursor, expectedGSI3PK)
	if err != nil {
		return nil, errors.NewValidation("cursor", "invalid cursor")
	}
	exprAttr := map[string]types.AttributeValue{
		":pk": &types.AttributeValueMemberS{Value: fmt.Sprintf("USER#%s", userId.String())},
	}
	input := &dynamodb.QueryInput{
		TableName:                 aws.String(r.tableName),
		IndexName:                 aws.String("public-user-updated-index"),
		KeyConditionExpression:    aws.String("GSI3PK = :pk"),
		ExpressionAttributeValues: exprAttr,
		ScanIndexForward:          aws.Bool(false),
		Limit:                     aws.Int32(int32(limit)),
		ExclusiveStartKey:         startKey,
	}
	filters := make([]string, 0, 2)
	if status.IsValid() {
		exprAttr[":status"] = &types.AttributeValueMemberS{Value: string(status)}
		filters = append(filters, "#status = :status")
		input.ExpressionAttributeNames = map[string]string{"#status": "status"}
	}
	if mediaType != nil {
		exprAttr[":mediaType"] = &types.AttributeValueMemberS{Value: mediaType.String()}
		filters = append(filters, "mediaType = :mediaType")
	}
	if len(filters) > 0 {
		filter := filters[0]
		for _, f := range filters[1:] {
			filter += " AND " + f
		}
		input.FilterExpression = aws.String(filter)
	}
	items := make([]*entity.TrackedMedia, 0, limit)
	var lastEvaluatedKey map[string]types.AttributeValue
	for len(items) < limit {
		input.Limit = aws.Int32(int32(limit - len(items)))
		result, err := r.client.Query(ctx, input)
		if err != nil {
			return nil, err
		}
		lastEvaluatedKey = result.LastEvaluatedKey
		for _, item := range result.Items {
			var record trackingRecord
			if err := attributevalue.UnmarshalMap(item, &record); err != nil {
				return nil, err
			}
			items = append(items, r.toDomain(record))
			if len(items) == limit {
				break
			}
		}
		if len(items) == limit || len(lastEvaluatedKey) == 0 {
			break
		}
		input.ExclusiveStartKey = lastEvaluatedKey
	}
	next, err := encodeCursor(lastEvaluatedKey)
	if err != nil {
		return nil, err
	}
	return &ports.PublicTrackingRepositoryPage{Items: items, NextCursor: next}, nil
}

func (r *TrackingDynamoRepository) ListByStatus(ctx context.Context, status domain.TrackingStatus, limit int) ([]*entity.TrackedMedia, error) {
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

	var trackings []*entity.TrackedMedia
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

var marshalCursorJSON = json.Marshal

func encodeCursor(key map[string]types.AttributeValue) (string, error) {
	if len(key) == 0 {
		return "", nil
	}
	plain := make(map[string]string, len(key))
	for k, v := range key {
		if s, ok := v.(*types.AttributeValueMemberS); ok {
			plain[k] = s.Value
		}
	}
	b, err := marshalCursorJSON(plain)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func decodeCursor(cursor string) (map[string]types.AttributeValue, error) {
	if cursor == "" {
		return nil, nil
	}
	b, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return nil, err
	}
	var plain map[string]string
	if err := json.Unmarshal(b, &plain); err != nil {
		return nil, err
	}
	key := make(map[string]types.AttributeValue, len(plain))
	for k, v := range plain {
		key[k] = &types.AttributeValueMemberS{Value: v}
	}
	return key, nil
}

func decodePublicUserCursor(cursor, expectedGSI3PK string) (map[string]types.AttributeValue, error) {
	key, err := decodeCursor(cursor)
	if err != nil || key == nil {
		return key, err
	}
	gsi3pk, ok := key["GSI3PK"].(*types.AttributeValueMemberS)
	if !ok || gsi3pk.Value != expectedGSI3PK {
		return nil, fmt.Errorf("cursor GSI3PK mismatch")
	}
	gsi3sk, ok := key["GSI3SK"].(*types.AttributeValueMemberS)
	if !ok || gsi3sk.Value == "" {
		return nil, fmt.Errorf("cursor missing GSI3SK")
	}
	return key, nil
}

func (r *TrackingDynamoRepository) queryCountAllPages(ctx context.Context, input *dynamodb.QueryInput) (int, error) {
	total := 0
	for {
		result, err := r.client.Query(ctx, input)
		if err != nil {
			return 0, err
		}
		total += int(result.Count)
		if len(result.LastEvaluatedKey) == 0 {
			return total, nil
		}
		input.ExclusiveStartKey = result.LastEvaluatedKey
	}
}

func (r *TrackingDynamoRepository) CountByUserAndStatus(ctx context.Context, userId valueobject.UserId, status domain.TrackingStatus, mediaType *valueobject.MediaType) (int, error) {
	var queryInput *dynamodb.QueryInput

	if status.IsValid() {
		exprAttr := map[string]types.AttributeValue{
			":status": &types.AttributeValueMemberS{Value: fmt.Sprintf("STATUS#%s", status)},
		}
		keyCond := "GSI2PK = :status"

		if mediaType != nil {
			keyCond += " AND begins_with(GSI2SK, :mediaTypePrefix)"
			exprAttr[":mediaTypePrefix"] = &types.AttributeValueMemberS{
				Value: fmt.Sprintf("MEDIA_TYPE#%s#USER#%s#", mediaType.String(), userId.String()),
			}
		} else {
			exprAttr[":userId"] = &types.AttributeValueMemberS{Value: userId.String()}
		}

		queryInput = &dynamodb.QueryInput{
			TableName:                 aws.String(r.tableName),
			IndexName:                 aws.String("status-index"),
			Select:                    types.SelectCount,
			KeyConditionExpression:    aws.String(keyCond),
			ExpressionAttributeValues: exprAttr,
		}
		if mediaType == nil {
			queryInput.FilterExpression = aws.String("userId = :userId")
		}
	} else {
		queryInput = &dynamodb.QueryInput{
			TableName:              aws.String(r.tableName),
			Select:                 types.SelectCount,
			KeyConditionExpression: aws.String("PK = :pk AND begins_with(SK, :trackingPrefix)"),
			ExpressionAttributeValues: map[string]types.AttributeValue{
				":pk":             &types.AttributeValueMemberS{Value: fmt.Sprintf("USER#%s", userId.String())},
				":trackingPrefix": &types.AttributeValueMemberS{Value: "TRACKING#"},
			},
		}
		if mediaType != nil {
			queryInput.FilterExpression = aws.String("mediaType = :mediaType")
			queryInput.ExpressionAttributeValues[":mediaType"] = &types.AttributeValueMemberS{
				Value: mediaType.String(),
			}
		}
	}

	count, err := r.queryCountAllPages(ctx, queryInput)
	if err != nil {
		return 0, fmt.Errorf("failed to count tracking by status: %w", err)
	}

	return count, nil
}

func (r *TrackingDynamoRepository) Save(ctx context.Context, agg *aggregate.UserMediaTracking) error {
	if len(agg.Tracking) == 0 {
		return errors.NewValidation("tracking", "no tracked media to save")
	}

	// Build transact write items
	var transactItems []types.TransactWriteItem

	// Add tracking record for the first tracked media
	tracking := agg.Tracking[0]
	record := r.toRecord(&tracking)
	trackingItem, _ := attributevalue.MarshalMap(record)
	transactItems = append(transactItems, types.TransactWriteItem{
		Put: &types.Put{
			TableName: aws.String(r.tableName),
			Item:      trackingItem,
		},
	})

	// Add outbox records for each domain event
	for _, dEvent := range agg.DomainEvents() {
		outbox := r.toOutboxRecord(agg.UserId, dEvent)
		outboxItem, _ := attributevalue.MarshalMap(outbox)
		transactItems = append(transactItems, types.TransactWriteItem{
			Put: &types.Put{
				TableName: aws.String(r.tableName),
				Item:      outboxItem,
			},
		})
	}

	_, err := r.client.TransactWriteItems(ctx, &dynamodb.TransactWriteItemsInput{
		TransactItems: transactItems,
	})
	if err != nil {
		return err
	}

	if r.publisher != nil {
		for _, dEvent := range agg.DomainEvents() {
			if tac, ok := dEvent.(*event.TrackingActionCompleted); ok {
				_ = r.publisher.PublishTrackingActionCompleted(ctx, tac)
			}
		}
	}

	return nil
}

func (r *TrackingDynamoRepository) Delete(ctx context.Context, id valueobject.TrackingId) error {
	tracked, err := r.GetById(ctx, id)
	if err != nil {
		return err
	}

	_, err = r.client.DeleteItem(ctx, &dynamodb.DeleteItemInput{
		TableName: aws.String(r.tableName),
		Key: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: fmt.Sprintf("USER#%s", tracked.UserId.String())},
			"SK": &types.AttributeValueMemberS{Value: trackingSK(valueobject.MediaType(""), tracked.MediaId)},
		},
	})
	return err
}

func (r *TrackingDynamoRepository) DeleteByUserAndMedia(ctx context.Context, userId valueobject.UserId, mediaId valueobject.MediaId, mediaType valueobject.MediaType) error {
	_, err := r.client.DeleteItem(ctx, &dynamodb.DeleteItemInput{
		TableName: aws.String(r.tableName),
		Key: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: fmt.Sprintf("USER#%s", userId.String())},
			"SK": &types.AttributeValueMemberS{Value: trackingSK(mediaType, mediaId)},
		},
	})
	return err
}

func (r *TrackingDynamoRepository) toOutboxRecord(userId valueobject.UserId, dEvent event.DomainEvent) outboxRecord {
	tac, ok := dEvent.(*event.TrackingActionCompleted)
	if !ok {
		return outboxRecord{
			PK:        fmt.Sprintf("USER#%s", userId.String()),
			SK:        fmt.Sprintf("OUTBOX#%d#%s", dEvent.OccurredOn().UnixNano(), dEvent.EventId()),
			EventId:   dEvent.EventId(),
			EventType: "UNKNOWN",
			UserId:    userId.String(),
			ExpiresAt: dEvent.OccurredOn().Unix() + 300,
		}
	}

	metaStr := fmt.Sprintf("%v", tac.Metadata)

	return outboxRecord{
		PK:        fmt.Sprintf("USER#%s", userId.String()),
		SK:        fmt.Sprintf("OUTBOX#%d#%s", dEvent.OccurredOn().UnixNano(), dEvent.EventId()),
		EventId:   dEvent.EventId(),
		EventType: string(tac.ActivityType),
		UserId:    userId.String(),
		MediaId:   tac.MediaId.String(),
		MediaType: string(tac.MediaType),
		Metadata:  metaStr,
		CreatedAt: dEvent.OccurredOn().Format(time.RFC3339),
		ExpiresAt: dEvent.OccurredOn().Unix() + 300,
	}
}

func (r *TrackingDynamoRepository) toRecord(t *entity.TrackedMedia) trackingRecord {
	var seasonRatings []seasonRatingRecord
	for _, sr := range t.SeasonRatings {
		seasonRatings = append(seasonRatings, seasonRatingRecord{
			SeasonNumber: sr.SeasonNumber,
			Rating:       sr.Rating,
			RatedAt:      sr.RatedAt,
		})
	}

	return trackingRecord{
		PK:               fmt.Sprintf("USER#%s", t.UserId.String()),
		SK:               trackingSK(t.MediaType, t.MediaId),
		GSI1PK:           fmt.Sprintf("MEDIA#%s", t.MediaId.String()),
		GSI1SK:           fmt.Sprintf("USER#%s", t.UserId.String()),
		GSI2PK:           fmt.Sprintf("STATUS#%s", t.Status),
		GSI2SK:           fmt.Sprintf("MEDIA_TYPE#%s#USER#%s#MEDIA#%s", t.MediaType.String(), t.UserId.String(), t.MediaId.String()),
		GSI3PK:           fmt.Sprintf("USER#%s", t.UserId.String()),
		GSI3SK:           fmt.Sprintf("UPDATED#%s#MEDIA#%s", t.LastUpdated.Format(time.RFC3339Nano), t.MediaId.String()),
		TrackingId:       t.TrackingId.String(),
		UserId:           t.UserId.String(),
		MediaId:          t.MediaId.String(),
		MediaType:        t.MediaType.String(),
		Status:           string(t.Status),
		Rating:           t.Rating,
		Review:           t.Review,
		SelectedPlatform: t.SelectedPlatform,
		HoursPlayed:      t.HoursPlayed,
		SeasonRatings:    seasonRatings,
		AddedAt:          t.AddedAt,
		LastUpdated:      t.LastUpdated,
	}
}

func (r *TrackingDynamoRepository) toDomain(record trackingRecord) *entity.TrackedMedia {
	var seasonRatings []valueobject.SeasonRating
	for _, sr := range record.SeasonRatings {
		seasonRatings = append(seasonRatings, valueobject.SeasonRating{
			SeasonNumber: sr.SeasonNumber,
			Rating:       sr.Rating,
			RatedAt:      sr.RatedAt,
		})
	}

	return &entity.TrackedMedia{
		TrackingId:       valueobject.NewTrackingId(record.TrackingId),
		UserId:           valueobject.NewUserId(record.UserId),
		MediaId:          valueobject.NewMediaId(record.MediaId),
		MediaType:        valueobject.MediaType(record.MediaType),
		Status:           domain.TrackingStatus(record.Status),
		Rating:           record.Rating,
		Review:           record.Review,
		SelectedPlatform: record.SelectedPlatform,
		HoursPlayed:      record.HoursPlayed,
		SeasonRatings:    seasonRatings,
		AddedAt:          record.AddedAt,
		LastUpdated:      record.LastUpdated,
	}
}
