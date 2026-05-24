package infrastructure

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	sharedaws "github.com/lorebase/lorebase-backend/shared/pkg/aws"
	"github.com/lorebase/lorebase-backend/shared/pkg/errors"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/aggregate"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/entity"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/valueobject"
	"github.com/lorebase/lorebase-backend/social-context/internal/ports"
)

// marshalItem is a package-level function for DynamoDB item marshaling.
// Overridden in tests to inject marshal errors for coverage.
var marshalItem = attributevalue.MarshalMap

// SocialDynamoRepository implements ports.SocialRepository using a single DynamoDB table.
type SocialDynamoRepository struct {
	client    sharedaws.DynamoDBClient
	tableName string
}

// NewSocialDynamoRepository creates a new SocialDynamoRepository.
func NewSocialDynamoRepository(client sharedaws.DynamoDBClient, tableName string) ports.SocialRepository {
	return &SocialDynamoRepository{
		client:    client,
		tableName: tableName,
	}
}

// ---------------------------------------------------------------------------
// Record types
// ---------------------------------------------------------------------------

type userProfileRecord struct {
	PK          string    `dynamodbav:"PK"`
	SK          string    `dynamodbav:"SK"`
	UserId      string    `dynamodbav:"userId"`
	DisplayName string    `dynamodbav:"displayName"`
	AvatarUrl   string    `dynamodbav:"avatarUrl"`
	IsPublic    bool      `dynamodbav:"isPublic"`
	CreatedAt   time.Time `dynamodbav:"createdAt"`
	UpdatedAt   time.Time `dynamodbav:"updatedAt"`
}

func (r *userProfileRecord) toDomain() *aggregate.UserProfile {
	return &aggregate.UserProfile{
		UserId:      valueobject.NewUserId(r.UserId),
		DisplayName: r.DisplayName,
		AvatarUrl:   r.AvatarUrl,
		IsPublic:    r.IsPublic,
		CreatedAt:   r.CreatedAt,
		UpdatedAt:   r.UpdatedAt,
	}
}

type followRelationshipRecord struct {
	PK         string    `dynamodbav:"PK"`
	SK         string    `dynamodbav:"SK"`
	GSI1PK     string    `dynamodbav:"GSI1PK"`
	GSI1SK     string    `dynamodbav:"GSI1SK"`
	FollowerId string    `dynamodbav:"followerId"`
	FollowedId string    `dynamodbav:"followedId"`
	FollowedAt time.Time `dynamodbav:"followedAt"`
}

func (r *followRelationshipRecord) toDomain() *entity.FollowRelationship {
	return &entity.FollowRelationship{
		FollowerId: valueobject.NewUserId(r.FollowerId),
		FollowedId: valueobject.NewUserId(r.FollowedId),
		FollowedAt: r.FollowedAt,
	}
}

type activityEventRecord struct {
	PK           string                 `dynamodbav:"PK"`
	SK           string                 `dynamodbav:"SK"`
	GSI2PK       string                 `dynamodbav:"GSI2PK"`
	GSI2SK       string                 `dynamodbav:"GSI2SK"`
	EventId      string                 `dynamodbav:"eventId"`
	UserId       string                 `dynamodbav:"userId"`
	ActivityType string                 `dynamodbav:"activityType"`
	MediaId      string                 `dynamodbav:"mediaId"`
	MediaType    string                 `dynamodbav:"mediaType"`
	MediaTitle   string                 `dynamodbav:"mediaTitle"`
	Metadata     map[string]interface{} `dynamodbav:"metadata,omitempty"`
	CreatedAt    time.Time              `dynamodbav:"createdAt"`
}

func (r *activityEventRecord) toDomain() *entity.ActivityEvent {
	return &entity.ActivityEvent{
		EventId:      valueobject.NewEventIdFromString(r.EventId),
		UserId:       valueobject.NewUserId(r.UserId),
		ActivityType: valueobject.ActivityType(r.ActivityType),
		MediaId:      valueobject.NewMediaId(r.MediaId),
		MediaType:    valueobject.MediaType(r.MediaType),
		MediaTitle:   r.MediaTitle,
		Metadata:     r.Metadata,
		CreatedAt:    r.CreatedAt,
	}
}

// ---------------------------------------------------------------------------
// toRecord helpers
// ---------------------------------------------------------------------------

func (r *SocialDynamoRepository) toUserProfileRecord(p *aggregate.UserProfile) userProfileRecord {
	return userProfileRecord{
		PK:          fmt.Sprintf("USER#%s", p.UserId.String()),
		SK:          "PROFILE",
		UserId:      p.UserId.String(),
		DisplayName: p.DisplayName,
		AvatarUrl:   p.AvatarUrl,
		IsPublic:    p.IsPublic,
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,
	}
}

func (r *SocialDynamoRepository) toFollowRelationshipRecord(rel *entity.FollowRelationship) followRelationshipRecord {
	return followRelationshipRecord{
		PK:         fmt.Sprintf("USER#%s", rel.FollowerId.String()),
		SK:         fmt.Sprintf("FOLLOWING#%s", rel.FollowedId.String()),
		GSI1PK:     fmt.Sprintf("FOLLOWED#%s", rel.FollowedId.String()),
		GSI1SK:     fmt.Sprintf("FOLLOWED_AT#%s", rel.FollowedAt.Format(time.RFC3339Nano)),
		FollowerId: rel.FollowerId.String(),
		FollowedId: rel.FollowedId.String(),
		FollowedAt: rel.FollowedAt,
	}
}

func (r *SocialDynamoRepository) toActivityEventRecord(e *entity.ActivityEvent) activityEventRecord {
	return activityEventRecord{
		PK:           fmt.Sprintf("USER#%s", e.UserId.String()),
		SK:           fmt.Sprintf("EVENT#%s#%s", e.CreatedAt.Format(time.RFC3339Nano), e.EventId.String()),
		GSI2PK:       fmt.Sprintf("ACTIVITY_USER#%s", e.UserId.String()),
		GSI2SK:       e.CreatedAt.Format(time.RFC3339Nano) + "#" + e.EventId.String(),
		EventId:      e.EventId.String(),
		UserId:       e.UserId.String(),
		ActivityType: e.ActivityType.String(),
		MediaId:      e.MediaId.String(),
		MediaType:    e.MediaType.String(),
		MediaTitle:   e.MediaTitle,
		Metadata:     e.Metadata,
		CreatedAt:    e.CreatedAt,
	}
}

// ---------------------------------------------------------------------------
// Profile methods
// ---------------------------------------------------------------------------

// GetProfile retrieves a user profile by userId.
// Returns errors.NewNotFound if the profile does not exist.
func (r *SocialDynamoRepository) GetProfile(ctx context.Context, userId valueobject.UserId) (*aggregate.UserProfile, error) {
	result, err := r.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(r.tableName),
		Key: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: fmt.Sprintf("USER#%s", userId.String())},
			"SK": &types.AttributeValueMemberS{Value: "PROFILE"},
		},
	})
	if err != nil {
		return nil, err
	}
	if result.Item == nil {
		return nil, errors.NewNotFound("UserProfile")
	}

	var record userProfileRecord
	if err := attributevalue.UnmarshalMap(result.Item, &record); err != nil {
		return nil, err
	}
	return record.toDomain(), nil
}

// SaveProfile creates or updates a user profile.
func (r *SocialDynamoRepository) SaveProfile(ctx context.Context, profile *aggregate.UserProfile) error {
	record := r.toUserProfileRecord(profile)
	item, err := marshalItem(record)
	if err != nil {
		return err
	}
	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(r.tableName),
		Item:      item,
	})
	return err
}

// ListPublicProfiles scans the table for all public user profiles.
func (r *SocialDynamoRepository) ListPublicProfiles(ctx context.Context) ([]*aggregate.UserProfile, error) {
	result, err := r.client.Scan(ctx, &dynamodb.ScanInput{
		TableName:        aws.String(r.tableName),
		FilterExpression: aws.String("isPublic = :t AND SK = :profile"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":t":       &types.AttributeValueMemberBOOL{Value: true},
			":profile": &types.AttributeValueMemberS{Value: "PROFILE"},
		},
	})
	if err != nil {
		return nil, err
	}

	var profiles []*aggregate.UserProfile
	for _, item := range result.Items {
		var record userProfileRecord
		if err := attributevalue.UnmarshalMap(item, &record); err != nil {
			continue
		}
		profiles = append(profiles, record.toDomain())
	}
	return profiles, nil
}

// ---------------------------------------------------------------------------
// Follow methods
// ---------------------------------------------------------------------------

// Follow creates a follow relationship.
func (r *SocialDynamoRepository) Follow(ctx context.Context, relationship *entity.FollowRelationship) error {
	record := r.toFollowRelationshipRecord(relationship)
	item, err := marshalItem(record)
	if err != nil {
		return err
	}
	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(r.tableName),
		Item:      item,
	})
	return err
}

// Unfollow removes a follow relationship.
func (r *SocialDynamoRepository) Unfollow(ctx context.Context, followerId, followedId valueobject.UserId) error {
	_, err := r.client.DeleteItem(ctx, &dynamodb.DeleteItemInput{
		TableName: aws.String(r.tableName),
		Key: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: fmt.Sprintf("USER#%s", followerId.String())},
			"SK": &types.AttributeValueMemberS{Value: fmt.Sprintf("FOLLOWING#%s", followedId.String())},
		},
	})
	return err
}

// IsFollowing checks whether a follow relationship exists.
func (r *SocialDynamoRepository) IsFollowing(ctx context.Context, followerId, followedId valueobject.UserId) (bool, error) {
	result, err := r.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(r.tableName),
		Key: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: fmt.Sprintf("USER#%s", followerId.String())},
			"SK": &types.AttributeValueMemberS{Value: fmt.Sprintf("FOLLOWING#%s", followedId.String())},
		},
	})
	if err != nil {
		return false, err
	}
	return result.Item != nil, nil
}

// ListFollowing returns the list of users that the given user follows.
func (r *SocialDynamoRepository) ListFollowing(ctx context.Context, userId valueobject.UserId, limit int, cursor string) (*ports.FollowPage, error) {
	if limit <= 0 {
		limit = 20
	}
	exclusiveStartKey, err := decodeFollowCursor(cursor, "PK", fmt.Sprintf("USER#%s", userId.String()), []string{"PK", "SK"})
	if err != nil {
		return nil, err
	}

	result, err := r.client.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(r.tableName),
		KeyConditionExpression: aws.String("PK = :pk AND begins_with(SK, :skPrefix)"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pk":       &types.AttributeValueMemberS{Value: fmt.Sprintf("USER#%s", userId.String())},
			":skPrefix": &types.AttributeValueMemberS{Value: "FOLLOWING#"},
		},
		Limit:             aws.Int32(int32(limit + 1)),
		ExclusiveStartKey: exclusiveStartKey,
	})
	if err != nil {
		return nil, err
	}

	return followPageFromItems(result.Items, limit)
}

// ListFollowers returns the list of users following the given user.
func (r *SocialDynamoRepository) ListFollowers(ctx context.Context, userId valueobject.UserId, limit int, cursor string) (*ports.FollowPage, error) {
	if limit <= 0 {
		limit = 20
	}
	exclusiveStartKey, err := decodeFollowCursor(cursor, "GSI1PK", fmt.Sprintf("FOLLOWED#%s", userId.String()), followCursorKeyComponents)
	if err != nil {
		return nil, err
	}

	result, err := r.client.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(r.tableName),
		IndexName:              aws.String("followed-index"),
		KeyConditionExpression: aws.String("GSI1PK = :gsi1pk"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":gsi1pk": &types.AttributeValueMemberS{Value: fmt.Sprintf("FOLLOWED#%s", userId.String())},
		},
		Limit:             aws.Int32(int32(limit + 1)),
		ExclusiveStartKey: exclusiveStartKey,
	})
	if err != nil {
		return nil, err
	}

	return followPageFromItems(result.Items, limit)
}

var followCursorKeyComponents = []string{"PK", "SK", "GSI1PK", "GSI1SK"}

func followPageFromItems(rawItems []map[string]types.AttributeValue, limit int) (*ports.FollowPage, error) {
	relationships := make([]*entity.FollowRelationship, 0, len(rawItems))
	for _, item := range rawItems {
		var record followRelationshipRecord
		if err := attributevalue.UnmarshalMap(item, &record); err != nil {
			continue
		}
		relationships = append(relationships, record.toDomain())
	}
	hasMore := len(relationships) > limit
	if hasMore {
		relationships = relationships[:limit]
	}
	nextCursor := ""
	if hasMore {
		var err error
		nextCursor, err = encodeFollowCursor(rawItems[limit-1])
		if err != nil {
			return nil, err
		}
	}
	return &ports.FollowPage{Items: relationships, NextCursor: nextCursor, HasMore: hasMore}, nil
}

func encodeFollowCursor(key map[string]types.AttributeValue) (string, error) {
	plain := make(map[string]string, len(followCursorKeyComponents))
	for _, component := range followCursorKeyComponents {
		value, ok := key[component]
		if !ok {
			return "", fmt.Errorf("invalid follow cursor key: missing %s", component)
		}
		stringValue, ok := value.(*types.AttributeValueMemberS)
		if !ok {
			return "", fmt.Errorf("invalid follow cursor key: %s must be a string", component)
		}
		plain[component] = stringValue.Value
	}
	b, _ := json.Marshal(plain)
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func decodeFollowCursor(cursor, ownerComponent, expectedOwner string, keyComponents []string) (map[string]types.AttributeValue, error) {
	if cursor == "" {
		return nil, nil
	}
	b, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return nil, fmt.Errorf("invalid follow cursor: malformed base64")
	}
	var plain map[string]string
	if err := json.Unmarshal(b, &plain); err != nil {
		return nil, fmt.Errorf("invalid follow cursor: malformed JSON")
	}
	key := make(map[string]types.AttributeValue, len(keyComponents))
	for _, component := range keyComponents {
		value, ok := plain[component]
		if !ok {
			return nil, fmt.Errorf("invalid follow cursor: missing %s", component)
		}
		key[component] = &types.AttributeValueMemberS{Value: value}
	}
	if plain[ownerComponent] != expectedOwner {
		return nil, fmt.Errorf("invalid follow cursor: cursor does not belong to requested user")
	}
	return key, nil
}

// CountFollowing returns the number of users that the given user follows.
func (r *SocialDynamoRepository) CountFollowing(ctx context.Context, userId valueobject.UserId) (int, error) {
	result, err := r.client.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(r.tableName),
		Select:                 types.SelectCount,
		KeyConditionExpression: aws.String("PK = :pk AND begins_with(SK, :skPrefix)"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pk":       &types.AttributeValueMemberS{Value: fmt.Sprintf("USER#%s", userId.String())},
			":skPrefix": &types.AttributeValueMemberS{Value: "FOLLOWING#"},
		},
	})
	if err != nil {
		return 0, err
	}
	return int(result.Count), nil
}

// CountFollowers returns the number of followers for the given user.
func (r *SocialDynamoRepository) CountFollowers(ctx context.Context, userId valueobject.UserId) (int, error) {
	result, err := r.client.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(r.tableName),
		IndexName:              aws.String("followed-index"),
		Select:                 types.SelectCount,
		KeyConditionExpression: aws.String("GSI1PK = :gsi1pk"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":gsi1pk": &types.AttributeValueMemberS{Value: fmt.Sprintf("FOLLOWED#%s", userId.String())},
		},
	})
	if err != nil {
		return 0, err
	}
	return int(result.Count), nil
}

// ---------------------------------------------------------------------------
// Activity Event methods
// ---------------------------------------------------------------------------

// SaveActivityEvent persists an activity event.
func (r *SocialDynamoRepository) SaveActivityEvent(ctx context.Context, event *entity.ActivityEvent) error {
	record := r.toActivityEventRecord(event)
	item, err := marshalItem(record)
	if err != nil {
		return err
	}
	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(r.tableName),
		Item:      item,
	})
	return err
}

// ListActivityByUser retrieves activity events for one user from the activity-by-user GSI.
func (r *SocialDynamoRepository) ListActivityByUser(ctx context.Context, userId valueobject.UserId, limit int, cursor string) (*ports.ActivityPage, error) {
	if limit <= 0 {
		limit = 20
	}
	exclusiveStartKey, err := decodeActivityCursor(cursor, userId)
	if err != nil {
		return nil, err
	}
	queryLimit := limit + 1
	result, err := r.client.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(r.tableName),
		IndexName:              aws.String("activity-by-user-index"),
		KeyConditionExpression: aws.String("GSI2PK = :pk"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pk": &types.AttributeValueMemberS{Value: fmt.Sprintf("ACTIVITY_USER#%s", userId.String())},
		},
		Limit:             aws.Int32(int32(queryLimit)),
		ScanIndexForward:  aws.Bool(false),
		ExclusiveStartKey: exclusiveStartKey,
	})
	if err != nil {
		return nil, err
	}
	items := make([]*entity.ActivityEvent, 0, len(result.Items))
	for _, item := range result.Items {
		var record activityEventRecord
		if err := attributevalue.UnmarshalMap(item, &record); err != nil {
			continue
		}
		items = append(items, record.toDomain())
	}
	hasMore := len(items) > limit
	if hasMore {
		items = items[:limit]
	}
	nextCursor := ""
	if hasMore {
		var err error
		nextCursor, err = encodeActivityCursor(result.Items[limit-1])
		if err != nil {
			return nil, err
		}
	}
	return &ports.ActivityPage{Items: items, NextCursor: nextCursor, HasMore: hasMore}, nil
}

var activityCursorKeyComponents = []string{"PK", "SK", "GSI2PK", "GSI2SK"}

func encodeActivityCursor(key map[string]types.AttributeValue) (string, error) {
	if len(key) == 0 {
		return "", nil
	}
	plain := make(map[string]string, len(activityCursorKeyComponents))
	for _, component := range activityCursorKeyComponents {
		value, ok := key[component]
		if !ok {
			return "", fmt.Errorf("invalid activity cursor key: missing %s", component)
		}
		stringValue, ok := value.(*types.AttributeValueMemberS)
		if !ok {
			return "", fmt.Errorf("invalid activity cursor key: %s must be a string", component)
		}
		plain[component] = stringValue.Value
	}
	b, _ := json.Marshal(plain)
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func decodeActivityCursor(cursor string, userId valueobject.UserId) (map[string]types.AttributeValue, error) {
	if cursor == "" {
		return nil, nil
	}
	b, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return nil, fmt.Errorf("invalid activity cursor: malformed base64")
	}
	var plain map[string]string
	if err := json.Unmarshal(b, &plain); err != nil {
		return nil, fmt.Errorf("invalid activity cursor: malformed JSON")
	}
	key := make(map[string]types.AttributeValue, len(activityCursorKeyComponents))
	for _, component := range activityCursorKeyComponents {
		value, ok := plain[component]
		if !ok {
			return nil, fmt.Errorf("invalid activity cursor: missing %s", component)
		}
		key[component] = &types.AttributeValueMemberS{Value: value}
	}
	expectedGSI2PK := fmt.Sprintf("ACTIVITY_USER#%s", userId.String())
	if plain["GSI2PK"] != expectedGSI2PK {
		return nil, fmt.Errorf("invalid activity cursor: cursor does not belong to requested user")
	}
	return key, nil
}

// GetFeed retrieves the most recent activity events from the followed users,
// merged and sorted by CreatedAt DESC, limited to the top 'limit' results.
func (r *SocialDynamoRepository) GetFeed(ctx context.Context, followedUserIds []valueobject.UserId, limit int) ([]*entity.ActivityEvent, error) {
	if limit <= 0 {
		limit = 20
	}

	var allEvents []*entity.ActivityEvent

	for _, uid := range followedUserIds {
		result, err := r.client.Query(ctx, &dynamodb.QueryInput{
			TableName:              aws.String(r.tableName),
			KeyConditionExpression: aws.String("PK = :pk AND begins_with(SK, :skPrefix)"),
			ExpressionAttributeValues: map[string]types.AttributeValue{
				":pk":       &types.AttributeValueMemberS{Value: fmt.Sprintf("USER#%s", uid.String())},
				":skPrefix": &types.AttributeValueMemberS{Value: "EVENT#"},
			},
			Limit:            aws.Int32(int32(limit)),
			ScanIndexForward: aws.Bool(false),
		})
		if err != nil {
			return nil, err
		}

		for _, item := range result.Items {
			var record activityEventRecord
			if err := attributevalue.UnmarshalMap(item, &record); err != nil {
				continue
			}
			allEvents = append(allEvents, record.toDomain())
		}
	}

	// Sort all events by CreatedAt DESC
	sort.Slice(allEvents, func(i, j int) bool {
		return allEvents[i].CreatedAt.After(allEvents[j].CreatedAt)
	})

	// Return top 'limit' results
	if len(allEvents) > limit {
		allEvents = allEvents[:limit]
	}

	return allEvents, nil
}
