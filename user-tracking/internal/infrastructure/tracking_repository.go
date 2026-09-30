package infrastructure

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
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

const (
	// outboxTTLSeconds bounds how long an undrained outbox record lives.
	outboxTTLSeconds = 300
	// publishMaxAttempts is how many times a single outbox event is published
	// before giving up and leaving the record for a later drain.
	publishMaxAttempts = 3
	// publishAttemptTimeout bounds each publish attempt so retries fit within
	// the Lambda timeout (the user_tracking_api lambda has a 10s limit).
	publishAttemptTimeout = 2 * time.Second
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
	PK         string `dynamodbav:"PK"`
	SK         string `dynamodbav:"SK"`
	EventId    string `dynamodbav:"eventId"`
	EventType  string `dynamodbav:"eventType"`
	UserId     string `dynamodbav:"userId"`
	MediaId    string `dynamodbav:"mediaId"`
	MediaType  string `dynamodbav:"mediaType"`
	MediaTitle string `dynamodbav:"mediaTitle"`
	Metadata   string `dynamodbav:"metadata"`
	CreatedAt  string `dynamodbav:"createdAt"`
	ExpiresAt  int64  `dynamodbav:"expiresAt"`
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
	GSI4PK           string               `dynamodbav:"GSI4PK"`
	GSI4SK           string               `dynamodbav:"GSI4SK"`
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
	records, err := r.findByTrackingID(ctx, id)
	if err != nil {
		return nil, err
	}
	if len(records) == 0 {
		return nil, errors.NewNotFound("TrackedMedia")
	}

	return r.toDomain(preferredTrackingRecord(records)), nil
}

func (r *TrackingDynamoRepository) findByTrackingID(ctx context.Context, id valueobject.TrackingId) ([]trackingRecord, error) {
	input := &dynamodb.ScanInput{
		TableName:        aws.String(r.tableName),
		FilterExpression: aws.String("trackingId = :trackingId"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":trackingId": &types.AttributeValueMemberS{Value: id.String()},
		},
	}

	var records []trackingRecord
	for {
		result, err := r.client.Scan(ctx, input)
		if err != nil {
			return nil, err
		}

		for _, item := range result.Items {
			var record trackingRecord
			if err := attributevalue.UnmarshalMap(item, &record); err != nil {
				return nil, err
			}
			records = append(records, record)
		}

		if len(result.LastEvaluatedKey) == 0 {
			return records, nil
		}
		input.ExclusiveStartKey = result.LastEvaluatedKey
	}
}

func preferredTrackingRecord(records []trackingRecord) trackingRecord {
	preferred := records[0]
	for _, candidate := range records[1:] {
		candidateAware := isMediaTypeAwareTrackingRecord(candidate)
		preferredAware := isMediaTypeAwareTrackingRecord(preferred)
		if candidateAware != preferredAware {
			if candidateAware {
				preferred = candidate
			}
			continue
		}
		if candidate.LastUpdated.After(preferred.LastUpdated) ||
			(candidate.LastUpdated.Equal(preferred.LastUpdated) && candidate.SK > preferred.SK) {
			preferred = candidate
		}
	}
	return preferred
}

func isMediaTypeAwareTrackingRecord(record trackingRecord) bool {
	if record.MediaId == "" || record.MediaType == "" {
		return false
	}
	return record.SK == trackingSK(valueobject.MediaType(record.MediaType), valueobject.NewMediaId(record.MediaId)) &&
		record.SK != legacyTrackingSK(valueobject.NewMediaId(record.MediaId))
}

func legacyTrackingSK(mediaId valueobject.MediaId) string {
	return fmt.Sprintf("TRACKING#%s", mediaId.String())
}

func trackingSK(mediaType valueobject.MediaType, mediaId valueobject.MediaId) string {
	if mediaType.IsValid() {
		return fmt.Sprintf("TRACKING#%s#%s", mediaType.String(), mediaId.String())
	}
	return legacyTrackingSK(mediaId)
}

func trackingKeys(mediaType valueobject.MediaType, mediaId valueobject.MediaId) []string {
	primary := trackingSK(mediaType, mediaId)
	legacy := legacyTrackingSK(mediaId)
	if primary == legacy {
		return []string{primary}
	}
	return []string{primary, legacy}
}

type trackingItemKey struct {
	pk string
	sk string
}

func addTrackingItemKey(keys *[]trackingItemKey, seen map[string]struct{}, pk, sk string) {
	key := pk + "\x00" + sk
	if _, ok := seen[key]; ok {
		return
	}
	seen[key] = struct{}{}
	*keys = append(*keys, trackingItemKey{pk: pk, sk: sk})
}

func (r *TrackingDynamoRepository) deleteTrackingItems(ctx context.Context, keys []trackingItemKey) error {
	if len(keys) == 0 {
		return nil
	}
	if len(keys) > 100 {
		return fmt.Errorf("too many tracking records to delete in one transaction: %d", len(keys))
	}

	transactItems := make([]types.TransactWriteItem, 0, len(keys))
	for _, key := range keys {
		transactItems = append(transactItems, types.TransactWriteItem{
			Delete: &types.Delete{
				TableName: aws.String(r.tableName),
				Key: map[string]types.AttributeValue{
					"PK": &types.AttributeValueMemberS{Value: key.pk},
					"SK": &types.AttributeValueMemberS{Value: key.sk},
				},
			},
		})
	}

	_, err := r.client.TransactWriteItems(ctx, &dynamodb.TransactWriteItemsInput{
		TransactItems: transactItems,
	})
	return err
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

// ListByUser returns one page of a user's private tracking list plus the token
// that resumes it. Pagination is driven by DynamoDB's own continuation key: the
// token comes from the query the collection stopped at, so the next page resumes
// where this one stopped instead of re-scanning it.
func (r *TrackingDynamoRepository) ListByUser(ctx context.Context, userId valueobject.UserId, status domain.TrackingStatus, mediaType *valueobject.MediaType, limit int, cursor string) (*ports.TrackingRepositoryPage, error) {
	if limit <= 0 {
		limit = 20
	}

	fromStatusIndex := status.IsValid()
	scope := trackingCursorScope{
		userId: userId.String(),
		status: string(status),
	}
	if mediaType != nil {
		scope.mediaType = mediaType.String()
	}
	if fromStatusIndex {
		scope.keyAttributes = []string{"PK", "SK", "GSI2PK", "GSI2SK"}
	} else {
		scope.keyAttributes = []string{"PK", "SK"}
	}

	startKey, err := decodeTrackingCursor(cursor, scope)
	if err != nil {
		return nil, errors.NewValidation("cursor", "invalid cursor")
	}

	var (
		items   []*entity.TrackedMedia
		nextKey map[string]types.AttributeValue
	)
	if fromStatusIndex {
		items, nextKey, err = r.collectFromStatusIndex(ctx, userId, status, mediaType, limit, startKey)
	} else {
		items, nextKey, err = r.collectFromUserPartition(ctx, userId, mediaType, limit, startKey)
	}
	if err != nil {
		return nil, err
	}

	next, err := encodeTrackingCursor(scope, nextKey)
	if err != nil {
		return nil, err
	}
	return &ports.TrackingRepositoryPage{Items: items, NextCursor: next}, nil
}

// collectFromStatusIndex reads the user's items for one status from the status
// index, following the continuation key past pages the status filter emptied.
func (r *TrackingDynamoRepository) collectFromStatusIndex(ctx context.Context, userId valueobject.UserId, status domain.TrackingStatus, mediaType *valueobject.MediaType, limit int, startKey map[string]types.AttributeValue) ([]*entity.TrackedMedia, map[string]types.AttributeValue, error) {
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

	next := func(startKey map[string]types.AttributeValue, remaining int) *dynamodb.QueryInput {
		queryInput := &dynamodb.QueryInput{
			TableName:                 aws.String(r.tableName),
			IndexName:                 aws.String("status-index"),
			KeyConditionExpression:    aws.String(keyCond),
			ExpressionAttributeValues: exprAttr,
			Limit:                     aws.Int32(int32(remaining)),
			ExclusiveStartKey:         startKey,
		}
		if mediaType == nil {
			// The partition holds every user's items for this status, so the
			// collection filters by user and may have to read past pages that
			// matched nothing.
			queryInput.FilterExpression = aws.String("userId = :userId")
		}
		return queryInput
	}

	return r.collectTrackingPage(ctx, next, nil, limit, startKey)
}

// collectFromUserPartition reads the user's partition directly. A media type
// filter is applied by DynamoDB after reading up to Limit items, so the
// collection loops until it has enough matching items and reports the
// continuation key it stopped at; without a filter the partition ends the
// collection after the first query.
func (r *TrackingDynamoRepository) collectFromUserPartition(ctx context.Context, userId valueobject.UserId, mediaType *valueobject.MediaType, limit int, startKey map[string]types.AttributeValue) ([]*entity.TrackedMedia, map[string]types.AttributeValue, error) {
	next := func(startKey map[string]types.AttributeValue, remaining int) *dynamodb.QueryInput {
		queryInput := &dynamodb.QueryInput{
			TableName:              aws.String(r.tableName),
			KeyConditionExpression: aws.String("PK = :pk AND begins_with(SK, :trackingPrefix)"),
			ExpressionAttributeValues: map[string]types.AttributeValue{
				":pk":             &types.AttributeValueMemberS{Value: fmt.Sprintf("USER#%s", userId.String())},
				":trackingPrefix": &types.AttributeValueMemberS{Value: "TRACKING#"},
			},
			Limit:             aws.Int32(int32(remaining)),
			ExclusiveStartKey: startKey,
		}
		if mediaType != nil {
			queryInput.FilterExpression = aws.String("mediaType = :mediaType")
			queryInput.ExpressionAttributeValues[":mediaType"] = &types.AttributeValueMemberS{Value: mediaType.String()}
		}
		return queryInput
	}

	var accept func(trackingRecord) bool
	if mediaType != nil {
		// Client-side check for safety: the count that bounds Limit must only
		// include items the filter accepts.
		accept = func(record trackingRecord) bool { return record.MediaType == mediaType.String() }
	}

	return r.collectTrackingPage(ctx, next, accept, limit, startKey)
}

// collectTrackingPage follows a query's continuation key until the page holds up
// to limit accepted items or the partition ends. The returned key belongs to the
// query the collection stopped at, so the next page resumes where this one
// stopped instead of re-scanning it. A nil accept keeps every item the query
// returned.
func (r *TrackingDynamoRepository) collectTrackingPage(ctx context.Context, next func(startKey map[string]types.AttributeValue, remaining int) *dynamodb.QueryInput, accept func(trackingRecord) bool, limit int, startKey map[string]types.AttributeValue) ([]*entity.TrackedMedia, map[string]types.AttributeValue, error) {
	var collected []*entity.TrackedMedia
	var nextKey map[string]types.AttributeValue

	for {
		result, err := r.client.Query(ctx, next(startKey, limit-len(collected)))
		if err != nil {
			return nil, nil, err
		}
		nextKey = result.LastEvaluatedKey

		for _, item := range result.Items {
			var record trackingRecord
			if unmarshalErr := attributevalue.UnmarshalMap(item, &record); unmarshalErr != nil {
				continue
			}
			if accept != nil && !accept(record) {
				continue
			}
			collected = append(collected, r.toDomain(record))
			if len(collected) >= limit {
				break
			}
		}

		if len(nextKey) == 0 || len(collected) >= limit {
			break
		}
		startKey = nextKey
	}

	return collected, nextKey, nil
}

func (r *TrackingDynamoRepository) ListPublicByUser(ctx context.Context, userId valueobject.UserId, status domain.TrackingStatus, mediaType *valueobject.MediaType, limit int, cursor string) (*ports.TrackingRepositoryPage, error) {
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
	return &ports.TrackingRepositoryPage{Items: items, NextCursor: next}, nil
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

// plainCursorKey renders a DynamoDB key as the string map a cursor encodes.
func plainCursorKey(key map[string]types.AttributeValue) map[string]string {
	plain := make(map[string]string, len(key))
	for name, value := range key {
		if s, ok := value.(*types.AttributeValueMemberS); ok {
			plain[name] = s.Value
		}
	}
	return plain
}

// cursorKeyFromPlain rebuilds a DynamoDB key from a decoded cursor.
func cursorKeyFromPlain(plain map[string]string) map[string]types.AttributeValue {
	key := make(map[string]types.AttributeValue, len(plain))
	for name, value := range plain {
		key[name] = &types.AttributeValueMemberS{Value: value}
	}
	return key
}

// encodeCursorToken serializes a cursor payload as base64url JSON. Every cursor
// in this package shares this wire format.
func encodeCursorToken(payload interface{}) (string, error) {
	raw, err := marshalCursorJSON(payload)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}

// decodeCursorToken reverses encodeCursorToken.
func decodeCursorToken(cursor string, payload interface{}) error {
	raw, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, payload)
}

func encodeCursor(key map[string]types.AttributeValue) (string, error) {
	if len(key) == 0 {
		return "", nil
	}
	return encodeCursorToken(plainCursorKey(key))
}

func decodeCursor(cursor string) (map[string]types.AttributeValue, error) {
	if cursor == "" {
		return nil, nil
	}
	var plain map[string]string
	if err := decodeCursorToken(cursor, &plain); err != nil {
		return nil, err
	}
	return cursorKeyFromPlain(plain), nil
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

	// Remove the pre-media-type key in the same transaction. DynamoDB deletes
	// are idempotent, so this also safely cleans up records that were never
	// written with the legacy key.
	trackingKeysForMedia := trackingKeys(tracking.MediaType, tracking.MediaId)
	if len(trackingKeysForMedia) > 1 {
		transactItems = append(transactItems, types.TransactWriteItem{
			Delete: &types.Delete{
				TableName: aws.String(r.tableName),
				Key: map[string]types.AttributeValue{
					"PK": &types.AttributeValueMemberS{Value: fmt.Sprintf("USER#%s", tracking.UserId.String())},
					"SK": &types.AttributeValueMemberS{Value: trackingKeysForMedia[1]},
				},
			},
		})
	}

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

	// Publish pending outbox events (the ones just written plus any stale ones
	// from previous failed publishes). Never fail the Save on publish errors:
	// the tracking is already committed, and the outbox records stay behind for
	// a later drain (they expire via TTL).
	if r.publisher != nil {
		r.drainOutbox(ctx, agg.UserId)
	}

	return nil
}

func (r *TrackingDynamoRepository) Delete(ctx context.Context, id valueobject.TrackingId) error {
	records, err := r.findByTrackingID(ctx, id)
	if err != nil {
		return err
	}
	if len(records) == 0 {
		return errors.NewNotFound("TrackedMedia")
	}

	keys := make([]trackingItemKey, 0, len(records)*2)
	seen := make(map[string]struct{}, len(records)*2)
	for _, record := range records {
		pk := record.PK
		if pk == "" {
			pk = fmt.Sprintf("USER#%s", record.UserId)
		}
		addTrackingItemKey(&keys, seen, pk, record.SK)
		for _, sk := range trackingKeys(valueobject.MediaType(record.MediaType), valueobject.NewMediaId(record.MediaId)) {
			addTrackingItemKey(&keys, seen, pk, sk)
		}
	}

	return r.deleteTrackingItems(ctx, keys)
}

func (r *TrackingDynamoRepository) DeleteByUserAndMedia(ctx context.Context, userId valueobject.UserId, mediaId valueobject.MediaId, mediaType valueobject.MediaType) error {
	pk := fmt.Sprintf("USER#%s", userId.String())
	keys := make([]trackingItemKey, 0, 2)
	seen := make(map[string]struct{}, 2)
	for _, sk := range trackingKeys(mediaType, mediaId) {
		addTrackingItemKey(&keys, seen, pk, sk)
	}
	return r.deleteTrackingItems(ctx, keys)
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
			ExpiresAt: dEvent.OccurredOn().Unix() + outboxTTLSeconds,
		}
	}

	metadataJSON, err := json.Marshal(tac.Metadata)
	if err != nil {
		metadataJSON = []byte("{}")
	}

	return outboxRecord{
		PK:         fmt.Sprintf("USER#%s", userId.String()),
		SK:         fmt.Sprintf("OUTBOX#%d#%s", dEvent.OccurredOn().UnixNano(), dEvent.EventId()),
		EventId:    dEvent.EventId(),
		EventType:  string(tac.ActivityType),
		UserId:     userId.String(),
		MediaId:    tac.MediaId.String(),
		MediaType:  string(tac.MediaType),
		MediaTitle: tac.MediaTitle,
		Metadata:   string(metadataJSON),
		CreatedAt:  dEvent.OccurredOn().Format(time.RFC3339Nano),
		ExpiresAt:  dEvent.OccurredOn().Unix() + outboxTTLSeconds,
	}
}

// toDomainEvent reconstructs a TrackingActionCompleted from a persisted outbox
// record so the drain can republish it with its original event id and
// occurrence time (making retries idempotent downstream).
func (r outboxRecord) toDomainEvent() (*event.TrackingActionCompleted, error) {
	activityType := event.ActivityType(r.EventType)
	if !activityType.IsValid() {
		return nil, fmt.Errorf("invalid outbox activity type: %q", r.EventType)
	}
	occurredAt, err := time.Parse(time.RFC3339Nano, r.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("invalid outbox created at %q: %w", r.CreatedAt, err)
	}
	metadata := make(map[string]interface{})
	if r.Metadata != "" {
		if err := json.Unmarshal([]byte(r.Metadata), &metadata); err != nil {
			return nil, fmt.Errorf("invalid outbox metadata: %w", err)
		}
	}
	return event.NewTrackingActionCompletedWithID(
		r.EventId,
		occurredAt,
		valueobject.NewUserId(r.UserId),
		activityType,
		valueobject.NewMediaId(r.MediaId),
		valueobject.MediaType(r.MediaType),
		r.MediaTitle,
		metadata,
	), nil
}

// drainOutbox republishes pending outbox events for the user, deleting each
// record once its publish succeeds. Failures are logged and the record is left
// in place so a later Save can retry it (records also expire via TTL).
func (r *TrackingDynamoRepository) drainOutbox(ctx context.Context, userId valueobject.UserId) {
	records, err := r.listOutboxRecords(ctx, userId)
	if err != nil {
		log.Printf("user-tracking: failed to list outbox records for user %s: %v", userId.String(), err)
		return
	}
	for _, rec := range records {
		evt, err := rec.toDomainEvent()
		if err != nil {
			log.Printf("user-tracking: skipping unreadable outbox record %s: %v", rec.EventId, err)
			continue
		}
		if err := r.publishWithRetry(ctx, evt); err != nil {
			log.Printf("user-tracking: failed to publish outbox event %s: %v", rec.EventId, err)
			continue
		}
		if err := r.deleteOutboxRecord(ctx, rec); err != nil {
			log.Printf("user-tracking: failed to delete outbox record %s: %v", rec.EventId, err)
		}
	}
}

// listOutboxRecords returns the pending outbox records for the user. The query
// is strongly consistent so a record written by the just-committed transaction
// is always visible to the drain.
func (r *TrackingDynamoRepository) listOutboxRecords(ctx context.Context, userId valueobject.UserId) ([]outboxRecord, error) {
	input := &dynamodb.QueryInput{
		TableName:              aws.String(r.tableName),
		ConsistentRead:         aws.Bool(true),
		KeyConditionExpression: aws.String("PK = :pk AND begins_with(SK, :outboxPrefix)"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pk":           &types.AttributeValueMemberS{Value: fmt.Sprintf("USER#%s", userId.String())},
			":outboxPrefix": &types.AttributeValueMemberS{Value: "OUTBOX#"},
		},
	}
	var records []outboxRecord
	for {
		result, err := r.client.Query(ctx, input)
		if err != nil {
			return nil, err
		}
		for _, item := range result.Items {
			var rec outboxRecord
			if err := attributevalue.UnmarshalMap(item, &rec); err != nil {
				log.Printf("user-tracking: skipping malformed outbox record: %v", err)
				continue
			}
			records = append(records, rec)
		}
		if len(result.LastEvaluatedKey) == 0 {
			return records, nil
		}
		input.ExclusiveStartKey = result.LastEvaluatedKey
	}
}

// publishWithRetry publishes the event, retrying transient failures with a
// short backoff. Each attempt is bounded by publishAttemptTimeout so the whole
// Save stays well under the Lambda timeout even if the downstream service is
// slow to respond.
func (r *TrackingDynamoRepository) publishWithRetry(ctx context.Context, evt *event.TrackingActionCompleted) error {
	var err error
	for attempt := 0; attempt < publishMaxAttempts; attempt++ {
		if attempt > 0 {
			time.Sleep(time.Duration(attempt) * 100 * time.Millisecond)
		}
		attemptCtx, cancel := context.WithTimeout(ctx, publishAttemptTimeout)
		err = r.publisher.PublishTrackingActionCompleted(attemptCtx, evt)
		cancel()
		if err == nil {
			return nil
		}
	}
	return err
}

func (r *TrackingDynamoRepository) deleteOutboxRecord(ctx context.Context, rec outboxRecord) error {
	_, err := r.client.DeleteItem(ctx, &dynamodb.DeleteItemInput{
		TableName: aws.String(r.tableName),
		Key: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: rec.PK},
			"SK": &types.AttributeValueMemberS{Value: rec.SK},
		},
	})
	return err
}

func (r *TrackingDynamoRepository) toRecord(t *entity.TrackedMedia) trackingRecord {
	ratingPK, ratingSK := RatingIndexKeys(t)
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
		GSI4PK:           ratingPK,
		GSI4SK:           ratingSK,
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
