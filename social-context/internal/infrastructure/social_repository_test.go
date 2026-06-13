package infrastructure

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	sharedaws "github.com/lorebase/lorebase-backend/shared/pkg/aws"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/aggregate"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/entity"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/valueobject"
	"github.com/lorebase/lorebase-backend/social-context/internal/ports"
)

// ---------------------------------------------------------------------------
// Mock DynamoDB client
// ---------------------------------------------------------------------------

type mockDynamoDB struct {
	sharedaws.DynamoDBClient
	getItemFn            func(ctx context.Context, params *dynamodb.GetItemInput, optFns ...func(*dynamodb.Options)) (*dynamodb.GetItemOutput, error)
	putItemFn            func(ctx context.Context, params *dynamodb.PutItemInput, optFns ...func(*dynamodb.Options)) (*dynamodb.PutItemOutput, error)
	queryFn              func(ctx context.Context, params *dynamodb.QueryInput, optFns ...func(*dynamodb.Options)) (*dynamodb.QueryOutput, error)
	deleteItemFn         func(ctx context.Context, params *dynamodb.DeleteItemInput, optFns ...func(*dynamodb.Options)) (*dynamodb.DeleteItemOutput, error)
	scanFn               func(ctx context.Context, params *dynamodb.ScanInput, optFns ...func(*dynamodb.Options)) (*dynamodb.ScanOutput, error)
	transactWriteItemsFn func(ctx context.Context, params *dynamodb.TransactWriteItemsInput, optFns ...func(*dynamodb.Options)) (*dynamodb.TransactWriteItemsOutput, error)
}

func (m *mockDynamoDB) GetItem(ctx context.Context, params *dynamodb.GetItemInput, optFns ...func(*dynamodb.Options)) (*dynamodb.GetItemOutput, error) {
	if m.getItemFn != nil {
		return m.getItemFn(ctx, params, optFns...)
	}
	return &dynamodb.GetItemOutput{}, nil
}

func (m *mockDynamoDB) PutItem(ctx context.Context, params *dynamodb.PutItemInput, optFns ...func(*dynamodb.Options)) (*dynamodb.PutItemOutput, error) {
	if m.putItemFn != nil {
		return m.putItemFn(ctx, params, optFns...)
	}
	return &dynamodb.PutItemOutput{}, nil
}

func (m *mockDynamoDB) Query(ctx context.Context, params *dynamodb.QueryInput, optFns ...func(*dynamodb.Options)) (*dynamodb.QueryOutput, error) {
	if m.queryFn != nil {
		return m.queryFn(ctx, params, optFns...)
	}
	return &dynamodb.QueryOutput{}, nil
}

func (m *mockDynamoDB) DeleteItem(ctx context.Context, params *dynamodb.DeleteItemInput, optFns ...func(*dynamodb.Options)) (*dynamodb.DeleteItemOutput, error) {
	if m.deleteItemFn != nil {
		return m.deleteItemFn(ctx, params, optFns...)
	}
	return &dynamodb.DeleteItemOutput{}, nil
}

func (m *mockDynamoDB) Scan(ctx context.Context, params *dynamodb.ScanInput, optFns ...func(*dynamodb.Options)) (*dynamodb.ScanOutput, error) {
	if m.scanFn != nil {
		return m.scanFn(ctx, params, optFns...)
	}
	return &dynamodb.ScanOutput{}, nil
}

func (m *mockDynamoDB) TransactWriteItems(ctx context.Context, params *dynamodb.TransactWriteItemsInput, optFns ...func(*dynamodb.Options)) (*dynamodb.TransactWriteItemsOutput, error) {
	if m.transactWriteItemsFn != nil {
		return m.transactWriteItemsFn(ctx, params, optFns...)
	}
	return nil, nil
}

// ---------------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------------

func TestNewSocialDynamoRepository(t *testing.T) {
	mock := &mockDynamoDB{}
	repo := NewSocialDynamoRepository(mock, "social-context-test")

	if repo == nil {
		t.Fatal("expected non-nil repository")
	}

	socialRepo, ok := repo.(*SocialDynamoRepository)
	if !ok {
		t.Fatal("expected repository to be *SocialDynamoRepository")
	}

	if socialRepo.client != mock {
		t.Error("client not set correctly")
	}
	if socialRepo.tableName != "social-context-test" {
		t.Errorf("expected tableName 'social-context-test', got '%s'", socialRepo.tableName)
	}
}

func TestImplementsInterface(t *testing.T) {
	mock := &mockDynamoDB{}
	repo := NewSocialDynamoRepository(mock, "test-table")

	// Compile-time interface check
	var _ ports.SocialRepository = repo
	_ = repo
}

func TestUserProfileRecord_toDomain(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)

	record := &userProfileRecord{
		PK:          "USER#user123",
		SK:          "PROFILE",
		UserId:      "user123",
		DisplayName: "John Doe",
		AvatarUrl:   "https://example.com/avatar.jpg",
		IsPublic:    true,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	profile := record.toDomain()

	if profile.UserId.String() != "user123" {
		t.Errorf("expected UserId 'user123', got '%s'", profile.UserId.String())
	}
	if profile.DisplayName != "John Doe" {
		t.Errorf("expected DisplayName 'John Doe', got '%s'", profile.DisplayName)
	}
	if profile.AvatarUrl != "https://example.com/avatar.jpg" {
		t.Errorf("expected AvatarUrl 'https://example.com/avatar.jpg', got '%s'", profile.AvatarUrl)
	}
	if profile.IsPublic != true {
		t.Errorf("expected IsPublic true, got %v", profile.IsPublic)
	}
	if !profile.CreatedAt.Equal(now) {
		t.Errorf("expected CreatedAt %v, got %v", now, profile.CreatedAt)
	}
	if !profile.UpdatedAt.Equal(now) {
		t.Errorf("expected UpdatedAt %v, got %v", now, profile.UpdatedAt)
	}
}

func TestUserProfileRecord_toDomain_defaults(t *testing.T) {
	record := &userProfileRecord{
		PK:          "USER#user456",
		SK:          "PROFILE",
		UserId:      "user456",
		DisplayName: "Jane Smith",
		AvatarUrl:   "",
		IsPublic:    false,
	}

	profile := record.toDomain()

	if profile.UserId.String() != "user456" {
		t.Errorf("expected UserId 'user456', got '%s'", profile.UserId.String())
	}
	if profile.DisplayName != "Jane Smith" {
		t.Errorf("expected DisplayName 'Jane Smith', got '%s'", profile.DisplayName)
	}
	if profile.AvatarUrl != "" {
		t.Errorf("expected empty AvatarUrl, got '%s'", profile.AvatarUrl)
	}
	if profile.IsPublic != false {
		t.Errorf("expected IsPublic false, got %v", profile.IsPublic)
	}
}

func TestFollowRelationshipRecord_toDomain(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)

	record := &followRelationshipRecord{
		PK:         "USER#follower1",
		SK:         "FOLLOWING#followed1",
		GSI1PK:     "FOLLOWED#followed1",
		GSI1SK:     "FOLLOWED_AT#" + now.Format(time.RFC3339Nano),
		FollowerId: "follower1",
		FollowedId: "followed1",
		FollowedAt: now,
	}

	rel := record.toDomain()

	if rel.FollowerId.String() != "follower1" {
		t.Errorf("expected FollowerId 'follower1', got '%s'", rel.FollowerId.String())
	}
	if rel.FollowedId.String() != "followed1" {
		t.Errorf("expected FollowedId 'followed1', got '%s'", rel.FollowedId.String())
	}
	if !rel.FollowedAt.Equal(now) {
		t.Errorf("expected FollowedAt %v, got %v", now, rel.FollowedAt)
	}
}

func TestActivityEventRecord_toDomain(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	eventId := valueobject.NewEventId()

	record := &activityEventRecord{
		PK:           "USER#user1",
		SK:           "EVENT#" + now.Format(time.RFC3339Nano) + "#" + eventId.String(),
		EventId:      eventId.String(),
		UserId:       "user1",
		ActivityType: "RATED",
		MediaId:      "media123",
		MediaType:    "MOVIE",
		MediaTitle:   "Inception",
		Metadata: map[string]interface{}{
			"rating": 4.5,
		},
		CreatedAt: now,
	}

	event := record.toDomain()

	if event.EventId.String() != eventId.String() {
		t.Errorf("expected EventId '%s', got '%s'", eventId.String(), event.EventId.String())
	}
	if event.UserId.String() != "user1" {
		t.Errorf("expected UserId 'user1', got '%s'", event.UserId.String())
	}
	if event.ActivityType != valueobject.ActivityTypeRated {
		t.Errorf("expected ActivityType 'RATED', got '%s'", event.ActivityType)
	}
	if event.MediaId.String() != "media123" {
		t.Errorf("expected MediaId 'media123', got '%s'", event.MediaId.String())
	}
	if event.MediaType != valueobject.MediaTypeMovie {
		t.Errorf("expected MediaType 'MOVIE', got '%s'", event.MediaType)
	}
	if event.MediaTitle != "Inception" {
		t.Errorf("expected MediaTitle 'Inception', got '%s'", event.MediaTitle)
	}
	if event.Metadata == nil {
		t.Error("expected non-nil Metadata")
	} else {
		rating, ok := event.Metadata["rating"]
		if !ok {
			t.Error("expected 'rating' key in Metadata")
		}
		if rating != 4.5 {
			t.Errorf("expected rating 4.5, got %v", rating)
		}
	}
	if !event.CreatedAt.Equal(now) {
		t.Errorf("expected CreatedAt %v, got %v", now, event.CreatedAt)
	}
}

func TestActivityEventRecord_toDomain_nilMetadata(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	eventId := valueobject.NewEventId()

	record := &activityEventRecord{
		PK:           "USER#user2",
		SK:           "EVENT#" + now.Format(time.RFC3339Nano) + "#" + eventId.String(),
		EventId:      eventId.String(),
		UserId:       "user2",
		ActivityType: "STARTED_WATCHING",
		MediaId:      "media456",
		MediaType:    "SERIES",
		MediaTitle:   "Breaking Bad",
		CreatedAt:    now,
	}

	event := record.toDomain()

	if event.Metadata == nil {
		// nil metadata is preserved from the record
		t.Log("nil Metadata preserved correctly")
	} else {
		// If toDomain initializes empty map, that's also acceptable
		if len(event.Metadata) != 0 {
			t.Errorf("expected empty Metadata, got %v", event.Metadata)
		}
	}
}

// ---------------------------------------------------------------------------
// Repository toRecord round-trip tests
// ---------------------------------------------------------------------------

func TestUserProfileRecord_RoundTrip(t *testing.T) {
	mock := &mockDynamoDB{}
	repo := &SocialDynamoRepository{client: mock, tableName: "test-table"}

	now := time.Now().UTC().Truncate(time.Second)
	profile := &aggregate.UserProfile{
		UserId:      valueobject.NewUserId("user_roundtrip"),
		DisplayName: "Round Trip",
		AvatarUrl:   "https://example.com/rt.jpg",
		IsPublic:    true,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	record := repo.toUserProfileRecord(profile)

	if record.PK != "USER#user_roundtrip" {
		t.Errorf("expected PK 'USER#user_roundtrip', got '%s'", record.PK)
	}
	if record.SK != "PROFILE" {
		t.Errorf("expected SK 'PROFILE', got '%s'", record.SK)
	}
	if record.UserId != "user_roundtrip" {
		t.Errorf("expected UserId 'user_roundtrip', got '%s'", record.UserId)
	}
	if record.DisplayName != "Round Trip" {
		t.Errorf("expected DisplayName 'Round Trip', got '%s'", record.DisplayName)
	}
	if record.AvatarUrl != "https://example.com/rt.jpg" {
		t.Errorf("expected AvatarUrl 'https://example.com/rt.jpg', got '%s'", record.AvatarUrl)
	}
	if record.IsPublic != true {
		t.Errorf("expected IsPublic true, got %v", record.IsPublic)
	}
	if !record.CreatedAt.Equal(now) {
		t.Errorf("expected CreatedAt %v, got %v", now, record.CreatedAt)
	}
	if !record.UpdatedAt.Equal(now) {
		t.Errorf("expected UpdatedAt %v, got %v", now, record.UpdatedAt)
	}

	// Verify round-trip: record -> toDomain -> toRecord
	domainBack := record.toDomain()
	recordBack := repo.toUserProfileRecord(domainBack)

	if record.PK != recordBack.PK {
		t.Errorf("PK round-trip mismatch: '%s' vs '%s'", record.PK, recordBack.PK)
	}
	if record.SK != recordBack.SK {
		t.Errorf("SK round-trip mismatch: '%s' vs '%s'", record.SK, recordBack.SK)
	}
	if record.UserId != recordBack.UserId {
		t.Errorf("UserId round-trip mismatch: '%s' vs '%s'", record.UserId, recordBack.UserId)
	}
	if record.DisplayName != recordBack.DisplayName {
		t.Errorf("DisplayName round-trip mismatch: '%s' vs '%s'", record.DisplayName, recordBack.DisplayName)
	}
	if record.AvatarUrl != recordBack.AvatarUrl {
		t.Errorf("AvatarUrl round-trip mismatch: '%s' vs '%s'", record.AvatarUrl, recordBack.AvatarUrl)
	}
	if record.IsPublic != recordBack.IsPublic {
		t.Errorf("IsPublic round-trip mismatch: '%v' vs '%v'", record.IsPublic, recordBack.IsPublic)
	}
}

func TestFollowRelationshipRecord_RoundTrip(t *testing.T) {
	mock := &mockDynamoDB{}
	repo := &SocialDynamoRepository{client: mock, tableName: "test-table"}

	now := time.Now().UTC().Truncate(time.Second)
	rel := &entity.FollowRelationship{
		FollowerId: valueobject.NewUserId("follower_rt"),
		FollowedId: valueobject.NewUserId("followed_rt"),
		FollowedAt: now,
	}

	record := repo.toFollowRelationshipRecord(rel)

	if record.PK != "USER#follower_rt" {
		t.Errorf("expected PK 'USER#follower_rt', got '%s'", record.PK)
	}
	if record.SK != "FOLLOWING#followed_rt" {
		t.Errorf("expected SK 'FOLLOWING#followed_rt', got '%s'", record.SK)
	}
	if record.GSI1PK != "FOLLOWED#followed_rt" {
		t.Errorf("expected GSI1PK 'FOLLOWED#followed_rt', got '%s'", record.GSI1PK)
	}
	if record.FollowerId != "follower_rt" {
		t.Errorf("expected FollowerId 'follower_rt', got '%s'", record.FollowerId)
	}
	if record.FollowedId != "followed_rt" {
		t.Errorf("expected FollowedId 'followed_rt', got '%s'", record.FollowedId)
	}
	if !record.FollowedAt.Equal(now) {
		t.Errorf("expected FollowedAt %v, got %v", now, record.FollowedAt)
	}

	// Verify round-trip
	domainBack := record.toDomain()
	recordBack := repo.toFollowRelationshipRecord(domainBack)

	if record.PK != recordBack.PK {
		t.Errorf("PK round-trip mismatch: '%s' vs '%s'", record.PK, recordBack.PK)
	}
	if record.SK != recordBack.SK {
		t.Errorf("SK round-trip mismatch: '%s' vs '%s'", record.SK, recordBack.SK)
	}
	if record.GSI1PK != recordBack.GSI1PK {
		t.Errorf("GSI1PK round-trip mismatch: '%s' vs '%s'", record.GSI1PK, recordBack.GSI1PK)
	}
	if record.FollowerId != recordBack.FollowerId {
		t.Errorf("FollowerId round-trip mismatch: '%s' vs '%s'", record.FollowerId, recordBack.FollowerId)
	}
	if record.FollowedId != recordBack.FollowedId {
		t.Errorf("FollowedId round-trip mismatch: '%s' vs '%s'", record.FollowedId, recordBack.FollowedId)
	}
}

func TestActivityEventRecord_RoundTrip(t *testing.T) {
	mock := &mockDynamoDB{}
	repo := &SocialDynamoRepository{client: mock, tableName: "test-table"}

	now := time.Now().UTC().Truncate(time.Second)
	eventId := valueobject.NewEventId()

	event := &entity.ActivityEvent{
		EventId:      eventId,
		UserId:       valueobject.NewUserId("user_rt"),
		ActivityType: valueobject.ActivityTypeCompleted,
		MediaId:      valueobject.NewMediaId("media_rt"),
		MediaType:    valueobject.MediaTypeSeries,
		MediaTitle:   "Test Series",
		Metadata: map[string]interface{}{
			"episodes": 10.0,
		},
		CreatedAt: now,
	}

	record := repo.toActivityEventRecord(event)

	if record.PK != "USER#user_rt" {
		t.Errorf("expected PK 'USER#user_rt', got '%s'", record.PK)
	}
	if record.UserId != "user_rt" {
		t.Errorf("expected UserId 'user_rt', got '%s'", record.UserId)
	}
	if record.ActivityType != "COMPLETED" {
		t.Errorf("expected ActivityType 'COMPLETED', got '%s'", record.ActivityType)
	}
	if record.MediaId != "media_rt" {
		t.Errorf("expected MediaId 'media_rt', got '%s'", record.MediaId)
	}
	if record.MediaType != "SERIES" {
		t.Errorf("expected MediaType 'SERIES', got '%s'", record.MediaType)
	}
	if record.MediaTitle != "Test Series" {
		t.Errorf("expected MediaTitle 'Test Series', got '%s'", record.MediaTitle)
	}
	if record.Metadata == nil {
		t.Fatal("expected non-nil Metadata")
	}
	episodes, ok := record.Metadata["episodes"]
	if !ok {
		t.Error("expected 'episodes' key in Metadata")
	}
	if episodes != 10.0 {
		t.Errorf("expected episodes 10.0, got %v", episodes)
	}
	if !record.CreatedAt.Equal(now) {
		t.Errorf("expected CreatedAt %v, got %v", now, record.CreatedAt)
	}

	// Verify round-trip
	domainBack := record.toDomain()
	recordBack := repo.toActivityEventRecord(domainBack)

	if record.PK != recordBack.PK {
		t.Errorf("PK round-trip mismatch: '%s' vs '%s'", record.PK, recordBack.PK)
	}
	if record.UserId != recordBack.UserId {
		t.Errorf("UserId round-trip mismatch: '%s' vs '%s'", record.UserId, recordBack.UserId)
	}
	if record.ActivityType != recordBack.ActivityType {
		t.Errorf("ActivityType round-trip mismatch: '%s' vs '%s'", record.ActivityType, recordBack.ActivityType)
	}
	if record.MediaId != recordBack.MediaId {
		t.Errorf("MediaId round-trip mismatch: '%s' vs '%s'", record.MediaId, recordBack.MediaId)
	}
	if record.MediaType != recordBack.MediaType {
		t.Errorf("MediaType round-trip mismatch: '%s' vs '%s'", record.MediaType, recordBack.MediaType)
	}
	if record.MediaTitle != recordBack.MediaTitle {
		t.Errorf("MediaTitle round-trip mismatch: '%s' vs '%s'", record.MediaTitle, recordBack.MediaTitle)
	}
}

func TestActivityEventRecord_RoundTrip_GameAndStartedPlaying(t *testing.T) {
	mock := &mockDynamoDB{}
	repo := &SocialDynamoRepository{client: mock, tableName: "test-table"}

	now := time.Now().UTC().Truncate(time.Second)
	eventId := valueobject.NewEventId()

	event := &entity.ActivityEvent{
		EventId:      eventId,
		UserId:       valueobject.NewUserId("user_game"),
		ActivityType: valueobject.ActivityTypeStartedPlaying,
		MediaId:      valueobject.NewMediaId("game-1"),
		MediaType:    valueobject.MediaTypeGame,
		MediaTitle:   "Hades",
		Metadata: map[string]interface{}{
			"playtimeMinutes": 90.0,
		},
		CreatedAt: now,
	}

	record := repo.toActivityEventRecord(event)

	if record.ActivityType != "STARTED_PLAYING" {
		t.Errorf("expected ActivityType 'STARTED_PLAYING', got '%s'", record.ActivityType)
	}
	if record.MediaType != "GAME" {
		t.Errorf("expected MediaType 'GAME', got '%s'", record.MediaType)
	}

	// Verify round-trip preserves GAME + STARTED_PLAYING
	domainBack := record.toDomain()
	recordBack := repo.toActivityEventRecord(domainBack)

	if record.ActivityType != recordBack.ActivityType {
		t.Errorf("ActivityType round-trip mismatch: '%s' vs '%s'", record.ActivityType, recordBack.ActivityType)
	}
	if record.MediaType != recordBack.MediaType {
		t.Errorf("MediaType round-trip mismatch: '%s' vs '%s'", record.MediaType, recordBack.MediaType)
	}
	if domainBack.ActivityType != valueobject.ActivityTypeStartedPlaying {
		t.Errorf("expected domain ActivityType 'STARTED_PLAYING', got '%s'", domainBack.ActivityType)
	}
	if domainBack.MediaType != valueobject.MediaTypeGame {
		t.Errorf("expected domain MediaType 'GAME', got '%s'", domainBack.MediaType)
	}
}

// ---------------------------------------------------------------------------
// Repository method tests via mock DynamoDB
// ---------------------------------------------------------------------------

func TestSocialDynamoRepository_GetProfile(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	record := userProfileRecord{
		PK: "USER#user1", SK: "PROFILE",
		UserId: "user1", DisplayName: "Alice", AvatarUrl: "avatar", IsPublic: true,
		CreatedAt: now, UpdatedAt: now,
	}
	item, err := attributevalue.MarshalMap(record)
	if err != nil {
		t.Fatal(err)
	}

	mock := &mockDynamoDB{
		getItemFn: func(_ context.Context, params *dynamodb.GetItemInput, _ ...func(*dynamodb.Options)) (*dynamodb.GetItemOutput, error) {
			if params.TableName != nil && *params.TableName != "test-table" {
				t.Errorf("expected table 'test-table', got '%s'", *params.TableName)
			}
			return &dynamodb.GetItemOutput{Item: item}, nil
		},
	}
	repo := &SocialDynamoRepository{client: mock, tableName: "test-table"}

	profile, err := repo.GetProfile(context.Background(), valueobject.NewUserId("user1"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if profile.UserId.String() != "user1" {
		t.Errorf("expected user1, got %s", profile.UserId.String())
	}
	if profile.DisplayName != "Alice" {
		t.Errorf("expected Alice, got %s", profile.DisplayName)
	}
}

func TestSocialDynamoRepository_GetProfile_NotFound(t *testing.T) {
	mock := &mockDynamoDB{
		getItemFn: func(_ context.Context, _ *dynamodb.GetItemInput, _ ...func(*dynamodb.Options)) (*dynamodb.GetItemOutput, error) {
			return &dynamodb.GetItemOutput{Item: nil}, nil
		},
	}
	repo := &SocialDynamoRepository{client: mock, tableName: "test-table"}

	_, err := repo.GetProfile(context.Background(), valueobject.NewUserId("nonexistent"))
	if err == nil {
		t.Fatal("expected error for not found, got nil")
	}
}

func TestSocialDynamoRepository_SaveProfile(t *testing.T) {
	mock := &mockDynamoDB{
		putItemFn: func(_ context.Context, params *dynamodb.PutItemInput, _ ...func(*dynamodb.Options)) (*dynamodb.PutItemOutput, error) {
			if params.TableName != nil && *params.TableName != "test-table" {
				t.Errorf("expected table 'test-table', got '%s'", *params.TableName)
			}
			return &dynamodb.PutItemOutput{}, nil
		},
	}
	repo := &SocialDynamoRepository{client: mock, tableName: "test-table"}

	profile := aggregate.NewUserProfile(valueobject.NewUserId("user1"), "Alice", "avatar", true)
	err := repo.SaveProfile(context.Background(), profile)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestSocialDynamoRepository_ListPublicProfiles(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	records := []userProfileRecord{
		{PK: "USER#u1", SK: "PROFILE", UserId: "u1", DisplayName: "A", IsPublic: true, CreatedAt: now, UpdatedAt: now},
		{PK: "USER#u2", SK: "PROFILE", UserId: "u2", DisplayName: "B", IsPublic: true, CreatedAt: now, UpdatedAt: now},
	}

	var items []map[string]types.AttributeValue
	for _, r := range records {
		item, err := attributevalue.MarshalMap(r)
		if err != nil {
			t.Fatal(err)
		}
		items = append(items, item)
	}

	mock := &mockDynamoDB{
		scanFn: func(_ context.Context, params *dynamodb.ScanInput, _ ...func(*dynamodb.Options)) (*dynamodb.ScanOutput, error) {
			if params.TableName != nil && *params.TableName != "test-table" {
				t.Errorf("expected table 'test-table', got '%s'", *params.TableName)
			}
			return &dynamodb.ScanOutput{Items: items, Count: int32(len(items))}, nil
		},
	}
	repo := &SocialDynamoRepository{client: mock, tableName: "test-table"}

	profiles, err := repo.ListPublicProfiles(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(profiles) != 2 {
		t.Errorf("expected 2 profiles, got %d", len(profiles))
	}
}

func TestSocialDynamoRepository_Follow(t *testing.T) {
	mock := &mockDynamoDB{
		putItemFn: func(_ context.Context, params *dynamodb.PutItemInput, _ ...func(*dynamodb.Options)) (*dynamodb.PutItemOutput, error) {
			if params.TableName != nil && *params.TableName != "test-table" {
				t.Errorf("expected table 'test-table', got '%s'", *params.TableName)
			}
			return &dynamodb.PutItemOutput{}, nil
		},
	}
	repo := &SocialDynamoRepository{client: mock, tableName: "test-table"}

	rel, err := entity.NewFollowRelationship(valueobject.NewUserId("follower-1"), valueobject.NewUserId("followed-1"))
	if err != nil {
		t.Fatal(err)
	}
	err = repo.Follow(context.Background(), rel)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestSocialDynamoRepository_Unfollow(t *testing.T) {
	mock := &mockDynamoDB{
		deleteItemFn: func(_ context.Context, params *dynamodb.DeleteItemInput, _ ...func(*dynamodb.Options)) (*dynamodb.DeleteItemOutput, error) {
			if params.TableName != nil && *params.TableName != "test-table" {
				t.Errorf("expected table 'test-table', got '%s'", *params.TableName)
			}
			return &dynamodb.DeleteItemOutput{}, nil
		},
	}
	repo := &SocialDynamoRepository{client: mock, tableName: "test-table"}

	err := repo.Unfollow(context.Background(), valueobject.NewUserId("follower-1"), valueobject.NewUserId("followed-1"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestSocialDynamoRepository_IsFollowing_True(t *testing.T) {
	rel := followRelationshipRecord{
		PK: "USER#follower-1", SK: "FOLLOWING#followed-1",
		FollowerId: "follower-1", FollowedId: "followed-1",
	}
	item, err := attributevalue.MarshalMap(rel)
	if err != nil {
		t.Fatal(err)
	}

	mock := &mockDynamoDB{
		getItemFn: func(_ context.Context, _ *dynamodb.GetItemInput, _ ...func(*dynamodb.Options)) (*dynamodb.GetItemOutput, error) {
			return &dynamodb.GetItemOutput{Item: item}, nil
		},
	}
	repo := &SocialDynamoRepository{client: mock, tableName: "test-table"}

	result, err := repo.IsFollowing(context.Background(), valueobject.NewUserId("follower-1"), valueobject.NewUserId("followed-1"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result {
		t.Error("expected IsFollowing to be true")
	}
}

func TestSocialDynamoRepository_IsFollowing_False(t *testing.T) {
	mock := &mockDynamoDB{
		getItemFn: func(_ context.Context, _ *dynamodb.GetItemInput, _ ...func(*dynamodb.Options)) (*dynamodb.GetItemOutput, error) {
			return &dynamodb.GetItemOutput{Item: nil}, nil
		},
	}
	repo := &SocialDynamoRepository{client: mock, tableName: "test-table"}

	result, err := repo.IsFollowing(context.Background(), valueobject.NewUserId("follower-1"), valueobject.NewUserId("followed-1"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result {
		t.Error("expected IsFollowing to be false")
	}
}

func TestSocialDynamoRepository_ListFollowing(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	records := []followRelationshipRecord{
		{PK: "USER#user1", SK: "FOLLOWING#fu1", GSI1PK: "FOLLOWED#fu1", FollowerId: "user1", FollowedId: "fu1", FollowedAt: now},
		{PK: "USER#user1", SK: "FOLLOWING#fu2", GSI1PK: "FOLLOWED#fu2", FollowerId: "user1", FollowedId: "fu2", FollowedAt: now},
	}

	var items []map[string]types.AttributeValue
	for _, r := range records {
		item, err := attributevalue.MarshalMap(r)
		if err != nil {
			t.Fatal(err)
		}
		items = append(items, item)
	}

	mock := &mockDynamoDB{
		queryFn: func(_ context.Context, params *dynamodb.QueryInput, _ ...func(*dynamodb.Options)) (*dynamodb.QueryOutput, error) {
			if params.TableName != nil && *params.TableName != "test-table" {
				t.Errorf("expected table 'test-table', got '%s'", *params.TableName)
			}
			return &dynamodb.QueryOutput{Items: items, Count: int32(len(items))}, nil
		},
	}
	repo := &SocialDynamoRepository{client: mock, tableName: "test-table"}

	rels, err := repo.ListFollowing(context.Background(), valueobject.NewUserId("user1"), 10, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(rels.Items) != 2 {
		t.Errorf("expected 2 relationships, got %d", len(rels.Items))
	}
}

func TestSocialDynamoRepository_ListFollowing_ReturnsCursorPage(t *testing.T) {
	mock := &mockDynamoDB{
		queryFn: func(_ context.Context, params *dynamodb.QueryInput, _ ...func(*dynamodb.Options)) (*dynamodb.QueryOutput, error) {
			if params.Limit == nil || *params.Limit != 2 {
				t.Fatalf("expected query limit 2 for page size 1, got %v", params.Limit)
			}
			return &dynamodb.QueryOutput{Items: []map[string]types.AttributeValue{
				followTestItem("user1", "followed1"),
				followTestItem("user1", "followed2"),
			}}, nil
		},
	}
	repo := &SocialDynamoRepository{client: mock, tableName: "test-table"}

	page, err := repo.ListFollowing(context.Background(), valueobject.NewUserId("user1"), 1, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(page.Items) != 1 || !page.HasMore || page.NextCursor == "" {
		t.Fatalf("unexpected page: %#v", page)
	}
}

func TestSocialDynamoRepository_ListFollowers_RejectsInvalidCursor(t *testing.T) {
	mock := &mockDynamoDB{
		queryFn: func(_ context.Context, _ *dynamodb.QueryInput, _ ...func(*dynamodb.Options)) (*dynamodb.QueryOutput, error) {
			t.Fatal("Query should not be called for invalid cursor")
			return nil, nil
		},
	}
	repo := &SocialDynamoRepository{client: mock, tableName: "test-table"}

	_, err := repo.ListFollowers(context.Background(), valueobject.NewUserId("user1"), 1, "not base64!")
	if err == nil || !strings.Contains(err.Error(), "invalid follow cursor") {
		t.Fatalf("expected invalid follow cursor error, got %v", err)
	}
}

func TestSocialDynamoRepository_ListFollowing_RejectsWrongUserCursor(t *testing.T) {
	cursor := mustFollowCursor(t, followTestItem("other", "followed1"))
	repo := &SocialDynamoRepository{client: &mockDynamoDB{}, tableName: "test-table"}

	_, err := repo.ListFollowing(context.Background(), valueobject.NewUserId("user1"), 1, cursor)
	if err == nil || !strings.Contains(err.Error(), "invalid follow cursor") {
		t.Fatalf("expected invalid follow cursor error, got %v", err)
	}
}

func TestSocialDynamoRepository_ListFollowing_AppliesDecodedCursorWithTableKeyOnly(t *testing.T) {
	startKey := followTestItem("user1", "followed1")
	cursor := mustFollowCursor(t, startKey)
	mock := &mockDynamoDB{
		queryFn: func(_ context.Context, params *dynamodb.QueryInput, _ ...func(*dynamodb.Options)) (*dynamodb.QueryOutput, error) {
			for _, component := range []string{"PK", "SK"} {
				got := params.ExclusiveStartKey[component].(*types.AttributeValueMemberS).Value
				want := startKey[component].(*types.AttributeValueMemberS).Value
				if got != want {
					t.Fatalf("unexpected exclusive start key component %s: got %q want %q", component, got, want)
				}
			}
			for _, component := range []string{"GSI1PK", "GSI1SK"} {
				if _, ok := params.ExclusiveStartKey[component]; ok {
					t.Fatalf("base table following query must not include %s in exclusive start key: %#v", component, params.ExclusiveStartKey)
				}
			}
			return &dynamodb.QueryOutput{Items: []map[string]types.AttributeValue{followTestItem("user1", "followed2")}}, nil
		},
	}
	repo := &SocialDynamoRepository{client: mock, tableName: "test-table"}

	page, err := repo.ListFollowing(context.Background(), valueobject.NewUserId("user1"), 1, cursor)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(page.Items) != 1 || page.HasMore || page.NextCursor != "" {
		t.Fatalf("unexpected page: %#v", page)
	}
}

func TestSocialDynamoRepository_ListFollowers_AppliesDecodedCursor(t *testing.T) {
	startKey := followTestItem("follower1", "user1")
	cursor := mustFollowCursor(t, startKey)
	mock := &mockDynamoDB{
		queryFn: func(_ context.Context, params *dynamodb.QueryInput, _ ...func(*dynamodb.Options)) (*dynamodb.QueryOutput, error) {
			for _, component := range []string{"PK", "SK", "GSI1PK", "GSI1SK"} {
				got := params.ExclusiveStartKey[component].(*types.AttributeValueMemberS).Value
				want := startKey[component].(*types.AttributeValueMemberS).Value
				if got != want {
					t.Fatalf("unexpected exclusive start key component %s: got %q want %q", component, got, want)
				}
			}
			return &dynamodb.QueryOutput{Items: []map[string]types.AttributeValue{followTestItem("follower2", "user1")}}, nil
		},
	}
	repo := &SocialDynamoRepository{client: mock, tableName: "test-table"}

	page, err := repo.ListFollowers(context.Background(), valueobject.NewUserId("user1"), 1, cursor)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(page.Items) != 1 || page.HasMore || page.NextCursor != "" {
		t.Fatalf("unexpected page: %#v", page)
	}
}

func TestSocialDynamoRepository_ListFollowers(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	records := []followRelationshipRecord{
		{PK: "USER#fu1", SK: "FOLLOWING#user1", GSI1PK: "FOLLOWED#user1", FollowerId: "fu1", FollowedId: "user1", FollowedAt: now},
		{PK: "USER#fu2", SK: "FOLLOWING#user1", GSI1PK: "FOLLOWED#user1", FollowerId: "fu2", FollowedId: "user1", FollowedAt: now},
	}

	var items []map[string]types.AttributeValue
	for _, r := range records {
		item, err := attributevalue.MarshalMap(r)
		if err != nil {
			t.Fatal(err)
		}
		items = append(items, item)
	}

	mock := &mockDynamoDB{
		queryFn: func(_ context.Context, params *dynamodb.QueryInput, _ ...func(*dynamodb.Options)) (*dynamodb.QueryOutput, error) {
			if params.TableName != nil && *params.TableName != "test-table" {
				t.Errorf("expected table 'test-table', got '%s'", *params.TableName)
			}
			if params.IndexName == nil || *params.IndexName != "followed-index" {
				t.Errorf("expected index 'followed-index', got %v", params.IndexName)
			}
			return &dynamodb.QueryOutput{Items: items, Count: int32(len(items))}, nil
		},
	}
	repo := &SocialDynamoRepository{client: mock, tableName: "test-table"}

	rels, err := repo.ListFollowers(context.Background(), valueobject.NewUserId("user1"), 10, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(rels.Items) != 2 {
		t.Errorf("expected 2 followers, got %d", len(rels.Items))
	}
}

func TestSocialDynamoRepository_CountFollowing(t *testing.T) {
	mock := &mockDynamoDB{
		queryFn: func(_ context.Context, params *dynamodb.QueryInput, _ ...func(*dynamodb.Options)) (*dynamodb.QueryOutput, error) {
			if params.Select != types.SelectCount {
				t.Errorf("expected Select=COUNT, got %v", params.Select)
			}
			return &dynamodb.QueryOutput{Count: 3, ScannedCount: 3}, nil
		},
	}
	repo := &SocialDynamoRepository{client: mock, tableName: "test-table"}

	count, err := repo.CountFollowing(context.Background(), valueobject.NewUserId("user1"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if count != 3 {
		t.Errorf("expected count 3, got %d", count)
	}
}

func TestSocialDynamoRepository_CountFollowers(t *testing.T) {
	mock := &mockDynamoDB{
		queryFn: func(_ context.Context, params *dynamodb.QueryInput, _ ...func(*dynamodb.Options)) (*dynamodb.QueryOutput, error) {
			if params.Select != types.SelectCount {
				t.Errorf("expected Select=COUNT, got %v", params.Select)
			}
			if params.IndexName == nil || *params.IndexName != "followed-index" {
				t.Errorf("expected index 'followed-index', got %v", params.IndexName)
			}
			return &dynamodb.QueryOutput{Count: 5, ScannedCount: 5}, nil
		},
	}
	repo := &SocialDynamoRepository{client: mock, tableName: "test-table"}

	count, err := repo.CountFollowers(context.Background(), valueobject.NewUserId("user1"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if count != 5 {
		t.Errorf("expected count 5, got %d", count)
	}
}

func TestSocialDynamoRepository_SaveActivityEvent(t *testing.T) {
	mock := &mockDynamoDB{
		putItemFn: func(_ context.Context, params *dynamodb.PutItemInput, _ ...func(*dynamodb.Options)) (*dynamodb.PutItemOutput, error) {
			if params.TableName != nil && *params.TableName != "test-table" {
				t.Errorf("expected table 'test-table', got '%s'", *params.TableName)
			}
			return &dynamodb.PutItemOutput{}, nil
		},
	}
	repo := &SocialDynamoRepository{client: mock, tableName: "test-table"}

	event, err := entity.NewActivityEvent(
		valueobject.NewEventId(),
		valueobject.NewUserId("user1"),
		valueobject.ActivityTypeRated,
		valueobject.NewMediaId("media1"),
		valueobject.MediaTypeMovie,
		"Test Movie",
		map[string]interface{}{"rating": 8},
	)
	if err != nil {
		t.Fatal(err)
	}

	err = repo.SaveActivityEvent(context.Background(), event)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestSocialDynamoRepository_GetFeed(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	eventRecords := []activityEventRecord{
		{PK: "USER#followed1", SK: "EVENT#" + now.Add(-time.Hour).Format(time.RFC3339Nano) + "#e1", EventId: "e1", UserId: "followed1", ActivityType: "RATED", MediaId: "m1", MediaType: "MOVIE", MediaTitle: "Movie 1", CreatedAt: now.Add(-time.Hour)},
		{PK: "USER#followed2", SK: "EVENT#" + now.Format(time.RFC3339Nano) + "#e2", EventId: "e2", UserId: "followed2", ActivityType: "COMPLETED", MediaId: "m2", MediaType: "SERIES", MediaTitle: "Series 1", CreatedAt: now},
	}

	var items1, items2 []map[string]types.AttributeValue
	item1, _ := attributevalue.MarshalMap(eventRecords[0])
	items1 = append(items1, item1)
	item2, _ := attributevalue.MarshalMap(eventRecords[1])
	items2 = append(items2, item2)

	queryCount := 0
	mock := &mockDynamoDB{
		queryFn: func(_ context.Context, params *dynamodb.QueryInput, _ ...func(*dynamodb.Options)) (*dynamodb.QueryOutput, error) {
			queryCount++
			if queryCount == 1 {
				return &dynamodb.QueryOutput{Items: items1, Count: 1}, nil
			}
			return &dynamodb.QueryOutput{Items: items2, Count: 1}, nil
		},
	}
	repo := &SocialDynamoRepository{client: mock, tableName: "test-table"}

	events, err := repo.GetFeed(context.Background(), []valueobject.UserId{valueobject.NewUserId("followed1"), valueobject.NewUserId("followed2")}, 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Should have both events sorted by CreatedAt DESC
	if len(events) != 2 {
		t.Errorf("expected 2 events, got %d", len(events))
	}
	// Most recent first
	if len(events) > 1 && events[0].CreatedAt.Before(events[1].CreatedAt) {
		t.Error("expected events sorted by CreatedAt DESC")
	}
}

func TestSocialDynamoRepository_GetFeed_Empty(t *testing.T) {
	mock := &mockDynamoDB{}
	repo := &SocialDynamoRepository{client: mock, tableName: "test-table"}

	events, err := repo.GetFeed(context.Background(), []valueobject.UserId{}, 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(events) != 0 {
		t.Errorf("expected 0 events for empty input, got %d", len(events))
	}
}

func TestSocialDynamoRepository_GetFeed_DefaultLimit(t *testing.T) {
	mock := &mockDynamoDB{}
	repo := &SocialDynamoRepository{client: mock, tableName: "test-table"}

	events, err := repo.GetFeed(context.Background(), []valueobject.UserId{valueobject.NewUserId("someone")}, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// nil or empty is acceptable for no results
	if events != nil && len(events) != 0 {
		t.Errorf("expected no events, got %d", len(events))
	}
}

// ---------------------------------------------------------------------------
// Error path tests — DynamoDB client errors
// ---------------------------------------------------------------------------

func TestSocialDynamoRepository_GetProfile_DynamoDBError(t *testing.T) {
	mock := &mockDynamoDB{
		getItemFn: func(_ context.Context, _ *dynamodb.GetItemInput, _ ...func(*dynamodb.Options)) (*dynamodb.GetItemOutput, error) {
			return nil, fmt.Errorf("dynamodb error")
		},
	}
	repo := &SocialDynamoRepository{client: mock, tableName: "test-table"}

	_, err := repo.GetProfile(context.Background(), valueobject.NewUserId("user1"))
	if err == nil {
		t.Fatal("expected dynamodb error, got nil")
	}
}

func TestSocialDynamoRepository_SaveProfile_DynamoDBError(t *testing.T) {
	mock := &mockDynamoDB{
		putItemFn: func(_ context.Context, _ *dynamodb.PutItemInput, _ ...func(*dynamodb.Options)) (*dynamodb.PutItemOutput, error) {
			return nil, fmt.Errorf("dynamodb error")
		},
	}
	repo := &SocialDynamoRepository{client: mock, tableName: "test-table"}

	profile := aggregate.NewUserProfile(valueobject.NewUserId("user1"), "Alice", "avatar", true)
	err := repo.SaveProfile(context.Background(), profile)
	if err == nil {
		t.Fatal("expected dynamodb error, got nil")
	}
}

func TestSocialDynamoRepository_ListPublicProfiles_DynamoDBError(t *testing.T) {
	mock := &mockDynamoDB{
		scanFn: func(_ context.Context, _ *dynamodb.ScanInput, _ ...func(*dynamodb.Options)) (*dynamodb.ScanOutput, error) {
			return nil, fmt.Errorf("dynamodb error")
		},
	}
	repo := &SocialDynamoRepository{client: mock, tableName: "test-table"}

	_, err := repo.ListPublicProfiles(context.Background())
	if err == nil {
		t.Fatal("expected dynamodb error, got nil")
	}
}

func TestSocialDynamoRepository_Follow_DynamoDBError(t *testing.T) {
	mock := &mockDynamoDB{
		putItemFn: func(_ context.Context, _ *dynamodb.PutItemInput, _ ...func(*dynamodb.Options)) (*dynamodb.PutItemOutput, error) {
			return nil, fmt.Errorf("dynamodb error")
		},
	}
	repo := &SocialDynamoRepository{client: mock, tableName: "test-table"}

	rel, err := entity.NewFollowRelationship(valueobject.NewUserId("follower-1"), valueobject.NewUserId("followed-1"))
	if err != nil {
		t.Fatal(err)
	}
	err = repo.Follow(context.Background(), rel)
	if err == nil {
		t.Fatal("expected dynamodb error, got nil")
	}
}

func TestSocialDynamoRepository_Unfollow_DynamoDBError(t *testing.T) {
	mock := &mockDynamoDB{
		deleteItemFn: func(_ context.Context, _ *dynamodb.DeleteItemInput, _ ...func(*dynamodb.Options)) (*dynamodb.DeleteItemOutput, error) {
			return nil, fmt.Errorf("dynamodb error")
		},
	}
	repo := &SocialDynamoRepository{client: mock, tableName: "test-table"}

	err := repo.Unfollow(context.Background(), valueobject.NewUserId("follower-1"), valueobject.NewUserId("followed-1"))
	if err == nil {
		t.Fatal("expected dynamodb error, got nil")
	}
}

func TestSocialDynamoRepository_IsFollowing_DynamoDBError(t *testing.T) {
	mock := &mockDynamoDB{
		getItemFn: func(_ context.Context, _ *dynamodb.GetItemInput, _ ...func(*dynamodb.Options)) (*dynamodb.GetItemOutput, error) {
			return nil, fmt.Errorf("dynamodb error")
		},
	}
	repo := &SocialDynamoRepository{client: mock, tableName: "test-table"}

	_, err := repo.IsFollowing(context.Background(), valueobject.NewUserId("follower-1"), valueobject.NewUserId("followed-1"))
	if err == nil {
		t.Fatal("expected dynamodb error, got nil")
	}
}

func TestSocialDynamoRepository_ListFollowing_DynamoDBError(t *testing.T) {
	mock := &mockDynamoDB{
		queryFn: func(_ context.Context, _ *dynamodb.QueryInput, _ ...func(*dynamodb.Options)) (*dynamodb.QueryOutput, error) {
			return nil, fmt.Errorf("dynamodb error")
		},
	}
	repo := &SocialDynamoRepository{client: mock, tableName: "test-table"}

	_, err := repo.ListFollowing(context.Background(), valueobject.NewUserId("user1"), 10, "")
	if err == nil {
		t.Fatal("expected dynamodb error, got nil")
	}
}

func TestSocialDynamoRepository_ListFollowers_DynamoDBError(t *testing.T) {
	mock := &mockDynamoDB{
		queryFn: func(_ context.Context, _ *dynamodb.QueryInput, _ ...func(*dynamodb.Options)) (*dynamodb.QueryOutput, error) {
			return nil, fmt.Errorf("dynamodb error")
		},
	}
	repo := &SocialDynamoRepository{client: mock, tableName: "test-table"}

	_, err := repo.ListFollowers(context.Background(), valueobject.NewUserId("user1"), 10, "")
	if err == nil {
		t.Fatal("expected dynamodb error, got nil")
	}
}

func TestSocialDynamoRepository_CountFollowing_DynamoDBError(t *testing.T) {
	mock := &mockDynamoDB{
		queryFn: func(_ context.Context, _ *dynamodb.QueryInput, _ ...func(*dynamodb.Options)) (*dynamodb.QueryOutput, error) {
			return nil, fmt.Errorf("dynamodb error")
		},
	}
	repo := &SocialDynamoRepository{client: mock, tableName: "test-table"}

	_, err := repo.CountFollowing(context.Background(), valueobject.NewUserId("user1"))
	if err == nil {
		t.Fatal("expected dynamodb error, got nil")
	}
}

func TestSocialDynamoRepository_CountFollowers_DynamoDBError(t *testing.T) {
	mock := &mockDynamoDB{
		queryFn: func(_ context.Context, _ *dynamodb.QueryInput, _ ...func(*dynamodb.Options)) (*dynamodb.QueryOutput, error) {
			return nil, fmt.Errorf("dynamodb error")
		},
	}
	repo := &SocialDynamoRepository{client: mock, tableName: "test-table"}

	_, err := repo.CountFollowers(context.Background(), valueobject.NewUserId("user1"))
	if err == nil {
		t.Fatal("expected dynamodb error, got nil")
	}
}

func TestSocialDynamoRepository_SaveActivityEvent_DynamoDBError(t *testing.T) {
	mock := &mockDynamoDB{
		putItemFn: func(_ context.Context, _ *dynamodb.PutItemInput, _ ...func(*dynamodb.Options)) (*dynamodb.PutItemOutput, error) {
			return nil, fmt.Errorf("dynamodb error")
		},
	}
	repo := &SocialDynamoRepository{client: mock, tableName: "test-table"}

	event, err := entity.NewActivityEvent(
		valueobject.NewEventId(),
		valueobject.NewUserId("user1"),
		valueobject.ActivityTypeRated,
		valueobject.NewMediaId("media1"),
		valueobject.MediaTypeMovie,
		"Test Movie",
		map[string]interface{}{"rating": 8},
	)
	if err != nil {
		t.Fatal(err)
	}

	err = repo.SaveActivityEvent(context.Background(), event)
	if err == nil {
		t.Fatal("expected dynamodb error, got nil")
	}
}

func TestSocialDynamoRepository_GetFeed_DynamoDBError(t *testing.T) {
	mock := &mockDynamoDB{
		queryFn: func(_ context.Context, _ *dynamodb.QueryInput, _ ...func(*dynamodb.Options)) (*dynamodb.QueryOutput, error) {
			return nil, fmt.Errorf("dynamodb error")
		},
	}
	repo := &SocialDynamoRepository{client: mock, tableName: "test-table"}

	_, err := repo.GetFeed(context.Background(), []valueobject.UserId{valueobject.NewUserId("followed1")}, 10)
	if err == nil {
		t.Fatal("expected dynamodb error, got nil")
	}
}

func TestSocialDynamoRepository_ListFollowing_DefaultLimit(t *testing.T) {
	mock := &mockDynamoDB{
		queryFn: func(_ context.Context, params *dynamodb.QueryInput, _ ...func(*dynamodb.Options)) (*dynamodb.QueryOutput, error) {
			if params.Limit != nil && *params.Limit != 21 {
				t.Errorf("expected default query limit 21, got %d", *params.Limit)
			}
			return &dynamodb.QueryOutput{}, nil
		},
	}
	repo := &SocialDynamoRepository{client: mock, tableName: "test-table"}

	_, err := repo.ListFollowing(context.Background(), valueobject.NewUserId("user1"), 0, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestSocialDynamoRepository_ListFollowers_DefaultLimit(t *testing.T) {
	mock := &mockDynamoDB{
		queryFn: func(_ context.Context, params *dynamodb.QueryInput, _ ...func(*dynamodb.Options)) (*dynamodb.QueryOutput, error) {
			if params.Limit != nil && *params.Limit != 21 {
				t.Errorf("expected default query limit 21, got %d", *params.Limit)
			}
			return &dynamodb.QueryOutput{}, nil
		},
	}
	repo := &SocialDynamoRepository{client: mock, tableName: "test-table"}

	_, err := repo.ListFollowers(context.Background(), valueobject.NewUserId("user1"), 0, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestSocialDynamoRepository_UnmarshalError_GetProfile(t *testing.T) {
	// Return an item with wrong types that causes UnmarshalMap to fail
	mock := &mockDynamoDB{
		getItemFn: func(_ context.Context, _ *dynamodb.GetItemInput, _ ...func(*dynamodb.Options)) (*dynamodb.GetItemOutput, error) {
			return &dynamodb.GetItemOutput{
				Item: map[string]types.AttributeValue{
					"PK":          &types.AttributeValueMemberS{Value: "USER#user1"},
					"SK":          &types.AttributeValueMemberS{Value: "PROFILE"},
					"userId":      &types.AttributeValueMemberS{Value: "user1"},
					"displayName": &types.AttributeValueMemberS{Value: "Alice"},
					"isPublic":    &types.AttributeValueMemberBOOL{Value: true},
					"createdAt":   &types.AttributeValueMemberBOOL{Value: true}, // BOOL for time.Time causes error
					"updatedAt":   &types.AttributeValueMemberBOOL{Value: true},
				},
			}, nil
		},
	}
	repo := &SocialDynamoRepository{client: mock, tableName: "test-table"}

	_, err := repo.GetProfile(context.Background(), valueobject.NewUserId("user1"))
	if err == nil {
		t.Fatal("expected unmarshal error, got nil")
	}
}

func TestSocialDynamoRepository_ListPublicProfiles_UnmarshalContinue(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	// First item is valid, second item has wrong type for createdAt
	validItem, _ := attributevalue.MarshalMap(userProfileRecord{
		PK: "USER#u1", SK: "PROFILE", UserId: "u1", DisplayName: "A", IsPublic: true,
		CreatedAt: now, UpdatedAt: now,
	})
	invalidItem := map[string]types.AttributeValue{
		"PK":          &types.AttributeValueMemberS{Value: "USER#u2"},
		"SK":          &types.AttributeValueMemberS{Value: "PROFILE"},
		"userId":      &types.AttributeValueMemberS{Value: "u2"},
		"displayName": &types.AttributeValueMemberS{Value: "B"},
		"isPublic":    &types.AttributeValueMemberBOOL{Value: true},
		"createdAt":   &types.AttributeValueMemberBOOL{Value: true}, // BOOL for time.Time causes error
		"updatedAt":   &types.AttributeValueMemberBOOL{Value: true},
	}

	mock := &mockDynamoDB{
		scanFn: func(_ context.Context, _ *dynamodb.ScanInput, _ ...func(*dynamodb.Options)) (*dynamodb.ScanOutput, error) {
			return &dynamodb.ScanOutput{Items: []map[string]types.AttributeValue{validItem, invalidItem}, Count: 2}, nil
		},
	}
	repo := &SocialDynamoRepository{client: mock, tableName: "test-table"}

	profiles, err := repo.ListPublicProfiles(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Should have only the valid profile (the invalid one was skipped)
	if len(profiles) != 1 {
		t.Errorf("expected 1 profile (invalid skipped), got %d", len(profiles))
	}
}

func TestSocialDynamoRepository_ListFollowing_UnmarshalContinue(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	validItem, _ := attributevalue.MarshalMap(followRelationshipRecord{
		PK: "USER#u1", SK: "FOLLOWING#fu1", FollowerId: "u1", FollowedId: "fu1", FollowedAt: now,
	})
	invalidItem := map[string]types.AttributeValue{
		"PK":         &types.AttributeValueMemberS{Value: "USER#u1"},
		"SK":         &types.AttributeValueMemberS{Value: "FOLLOWING#fu2"},
		"followerId": &types.AttributeValueMemberS{Value: "u1"},
		"followedId": &types.AttributeValueMemberS{Value: "fu2"},
		"followedAt": &types.AttributeValueMemberBOOL{Value: true}, // BOOL for time.Time causes error
	}

	mock := &mockDynamoDB{
		queryFn: func(_ context.Context, _ *dynamodb.QueryInput, _ ...func(*dynamodb.Options)) (*dynamodb.QueryOutput, error) {
			return &dynamodb.QueryOutput{Items: []map[string]types.AttributeValue{validItem, invalidItem}, Count: 2}, nil
		},
	}
	repo := &SocialDynamoRepository{client: mock, tableName: "test-table"}

	rels, err := repo.ListFollowing(context.Background(), valueobject.NewUserId("u1"), 10, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(rels.Items) != 1 {
		t.Errorf("expected 1 relationship (invalid skipped), got %d", len(rels.Items))
	}
}

func TestSocialDynamoRepository_GetFeed_UnmarshalContinue(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	validItem, _ := attributevalue.MarshalMap(activityEventRecord{
		PK: "USER#u1", SK: "EVENT#" + now.Format(time.RFC3339Nano) + "#e1",
		EventId: "e1", UserId: "u1", ActivityType: "RATED", MediaId: "m1", MediaType: "MOVIE",
		MediaTitle: "Movie 1", CreatedAt: now,
	})
	invalidItem := map[string]types.AttributeValue{
		"PK":           &types.AttributeValueMemberS{Value: "USER#u2"},
		"SK":           &types.AttributeValueMemberS{Value: "EVENT#" + now.Format(time.RFC3339Nano) + "#e2"},
		"eventId":      &types.AttributeValueMemberS{Value: "e2"},
		"userId":       &types.AttributeValueMemberS{Value: "u2"},
		"activityType": &types.AttributeValueMemberS{Value: "COMPLETED"},
		"mediaId":      &types.AttributeValueMemberS{Value: "m2"},
		"mediaType":    &types.AttributeValueMemberS{Value: "SERIES"},
		"mediaTitle":   &types.AttributeValueMemberS{Value: "Series 2"},
		"createdAt":    &types.AttributeValueMemberBOOL{Value: true}, // BOOL for time.Time causes error
	}

	mock := &mockDynamoDB{
		queryFn: func(_ context.Context, _ *dynamodb.QueryInput, _ ...func(*dynamodb.Options)) (*dynamodb.QueryOutput, error) {
			return &dynamodb.QueryOutput{Items: []map[string]types.AttributeValue{validItem, invalidItem}, Count: 2}, nil
		},
	}
	repo := &SocialDynamoRepository{client: mock, tableName: "test-table"}

	events, err := repo.GetFeed(context.Background(), []valueobject.UserId{valueobject.NewUserId("u1")}, 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Should have only the valid event (the invalid one was skipped)
	if len(events) != 1 {
		t.Errorf("expected 1 event (invalid skipped), got %d", len(events))
	}
}

func TestSocialDynamoRepository_ListFollowers_UnmarshalContinue(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	validItem, _ := attributevalue.MarshalMap(followRelationshipRecord{
		PK: "USER#fu1", SK: "FOLLOWING#u1", GSI1PK: "FOLLOWED#u1", FollowerId: "fu1", FollowedId: "u1", FollowedAt: now,
	})
	invalidItem := map[string]types.AttributeValue{
		"PK":         &types.AttributeValueMemberS{Value: "USER#fu2"},
		"SK":         &types.AttributeValueMemberS{Value: "FOLLOWING#u1"},
		"GSI1PK":     &types.AttributeValueMemberS{Value: "FOLLOWED#u1"},
		"followerId": &types.AttributeValueMemberS{Value: "fu2"},
		"followedId": &types.AttributeValueMemberS{Value: "u1"},
		"followedAt": &types.AttributeValueMemberBOOL{Value: true}, // BOOL for time.Time causes error
	}

	mock := &mockDynamoDB{
		queryFn: func(_ context.Context, params *dynamodb.QueryInput, _ ...func(*dynamodb.Options)) (*dynamodb.QueryOutput, error) {
			return &dynamodb.QueryOutput{Items: []map[string]types.AttributeValue{validItem, invalidItem}, Count: 2}, nil
		},
	}
	repo := &SocialDynamoRepository{client: mock, tableName: "test-table"}

	rels, err := repo.ListFollowers(context.Background(), valueobject.NewUserId("u1"), 10, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(rels.Items) != 1 {
		t.Errorf("expected 1 follower (invalid skipped), got %d", len(rels.Items))
	}
}

func TestSocialDynamoRepository_GetFeed_Truncation(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	// Create events from two users
	event1, _ := attributevalue.MarshalMap(activityEventRecord{
		PK: "USER#u1", SK: "EVENT#" + now.Add(-2*time.Hour).Format(time.RFC3339Nano) + "#e1",
		EventId: "e1", UserId: "u1", ActivityType: "RATED", MediaId: "m1", MediaType: "MOVIE",
		MediaTitle: "Movie 1", CreatedAt: now.Add(-2 * time.Hour),
	})
	event2, _ := attributevalue.MarshalMap(activityEventRecord{
		PK: "USER#u2", SK: "EVENT#" + now.Add(-time.Hour).Format(time.RFC3339Nano) + "#e2",
		EventId: "e2", UserId: "u2", ActivityType: "COMPLETED", MediaId: "m2", MediaType: "SERIES",
		MediaTitle: "Series 2", CreatedAt: now.Add(-time.Hour),
	})

	queryCount := 0
	mock := &mockDynamoDB{
		queryFn: func(_ context.Context, _ *dynamodb.QueryInput, _ ...func(*dynamodb.Options)) (*dynamodb.QueryOutput, error) {
			queryCount++
			if queryCount == 1 {
				return &dynamodb.QueryOutput{Items: []map[string]types.AttributeValue{event1}, Count: 1}, nil
			}
			return &dynamodb.QueryOutput{Items: []map[string]types.AttributeValue{event2}, Count: 1}, nil
		},
	}
	repo := &SocialDynamoRepository{client: mock, tableName: "test-table"}

	// Limit of 1 should truncate 2 events to 1
	events, err := repo.GetFeed(context.Background(), []valueobject.UserId{valueobject.NewUserId("u1"), valueobject.NewUserId("u2")}, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(events) != 1 {
		t.Errorf("expected 1 event (truncated from 2), got %d", len(events))
	}
}

// ---------------------------------------------------------------------------
// Marshal error tests via marshalItem override
// ---------------------------------------------------------------------------

func TestSaveProfile_MarshalError(t *testing.T) {
	originalMarshal := marshalItem
	marshalItem = func(v interface{}) (map[string]types.AttributeValue, error) {
		return nil, fmt.Errorf("simulated marshal error")
	}
	defer func() { marshalItem = originalMarshal }()

	repo := NewSocialDynamoRepository(&mockDynamoDB{}, "test-table")
	profile := aggregate.NewUserProfile(valueobject.NewUserId("user-1"), "Test", "", true)
	err := repo.SaveProfile(context.Background(), profile)
	if err == nil {
		t.Error("expected marshal error")
	}
}

func TestFollow_MarshalError(t *testing.T) {
	originalMarshal := marshalItem
	marshalItem = func(v interface{}) (map[string]types.AttributeValue, error) {
		return nil, fmt.Errorf("simulated marshal error")
	}
	defer func() { marshalItem = originalMarshal }()

	repo := NewSocialDynamoRepository(&mockDynamoDB{}, "test-table")
	rel, _ := entity.NewFollowRelationship(
		valueobject.NewUserId("follower"),
		valueobject.NewUserId("followed"),
	)
	err := repo.Follow(context.Background(), rel)
	if err == nil {
		t.Error("expected marshal error")
	}
}

func TestSaveActivityEvent_MarshalError(t *testing.T) {
	originalMarshal := marshalItem
	marshalItem = func(v interface{}) (map[string]types.AttributeValue, error) {
		return nil, fmt.Errorf("simulated marshal error")
	}
	defer func() { marshalItem = originalMarshal }()

	repo := NewSocialDynamoRepository(&mockDynamoDB{}, "test-table")
	event, _ := entity.NewActivityEvent(
		valueobject.NewEventId(),
		valueobject.NewUserId("user-1"),
		valueobject.ActivityTypeRated,
		valueobject.NewMediaId("tt1"),
		valueobject.MediaTypeSeries,
		"Test", nil,
	)
	err := repo.SaveActivityEvent(context.Background(), event)
	if err == nil {
		t.Error("expected marshal error")
	}
}

func TestSocialDynamoRepository_ListActivityByUser_InvalidCursorDoesNotQuery(t *testing.T) {
	userId := valueobject.NewUserId("user1")
	validCursor := func(t *testing.T, overrides map[string]string) string {
		t.Helper()
		payload := map[string]string{
			"PK":     "USER#user1",
			"SK":     "EVENT#2026-05-20T12:00:00Z#event1",
			"GSI2PK": "ACTIVITY_USER#user1",
			"GSI2SK": "2026-05-20T12:00:00Z#event1",
		}
		for key, value := range overrides {
			if value == "" {
				delete(payload, key)
				continue
			}
			payload[key] = value
		}
		b, err := json.Marshal(payload)
		if err != nil {
			t.Fatalf("marshal cursor: %v", err)
		}
		return base64.RawURLEncoding.EncodeToString(b)
	}
	cases := []struct {
		name   string
		cursor string
	}{
		{name: "malformed base64", cursor: "not base64!"},
		{name: "malformed JSON", cursor: base64.RawURLEncoding.EncodeToString([]byte("{"))},
		{name: "missing component", cursor: validCursor(t, map[string]string{"SK": ""})},
		{name: "non-string component", cursor: base64.RawURLEncoding.EncodeToString([]byte(`{"PK":"USER#user1","SK":"EVENT#2026-05-20T12:00:00Z#event1","GSI2PK":"ACTIVITY_USER#user1","GSI2SK":123}`))},
		{name: "cross user", cursor: validCursor(t, map[string]string{"GSI2PK": "ACTIVITY_USER#user2"})},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := &SocialDynamoRepository{
				tableName: "social-context-test",
				client: &mockDynamoDB{queryFn: func(ctx context.Context, params *dynamodb.QueryInput, optFns ...func(*dynamodb.Options)) (*dynamodb.QueryOutput, error) {
					t.Fatal("Query should not be called for invalid cursor")
					return nil, nil
				}},
			}
			_, err := repo.ListActivityByUser(context.Background(), userId, 2, tc.cursor)
			if err == nil || !strings.Contains(err.Error(), "invalid activity cursor") {
				t.Fatalf("expected controlled invalid cursor error, got %v", err)
			}
		})
	}
}

func TestEncodeActivityCursor_RejectsNonStringKeyComponent(t *testing.T) {
	key := map[string]types.AttributeValue{
		"PK":     &types.AttributeValueMemberS{Value: "USER#user1"},
		"SK":     &types.AttributeValueMemberS{Value: "EVENT#2026-05-20T12:00:00Z#event1"},
		"GSI2PK": &types.AttributeValueMemberS{Value: "ACTIVITY_USER#user1"},
		"GSI2SK": &types.AttributeValueMemberN{Value: "123"},
	}
	cursor, err := encodeActivityCursor(key)
	if err == nil || !strings.Contains(err.Error(), "GSI2SK must be a string") {
		t.Fatalf("expected non-string key component error, got cursor=%q err=%v", cursor, err)
	}
}

func TestSocialDynamoRepository_ListActivityByUser(t *testing.T) {
	userId := valueobject.NewUserId("user1")
	createdAt := time.Date(2026, 5, 20, 12, 0, 0, 0, time.UTC)
	event := &entity.ActivityEvent{
		EventId:      valueobject.NewEventId(),
		UserId:       userId,
		ActivityType: valueobject.ActivityTypeRated,
		MediaId:      valueobject.NewMediaId("movie-1"),
		MediaType:    valueobject.MediaTypeMovie,
		MediaTitle:   "Movie One",
		CreatedAt:    createdAt,
	}
	repo := &SocialDynamoRepository{tableName: "social-context-test"}
	item, err := attributevalue.MarshalMap(repo.toActivityEventRecord(event))
	if err != nil {
		t.Fatalf("marshal item: %v", err)
	}
	lastKey := map[string]types.AttributeValue{
		"PK":     &types.AttributeValueMemberS{Value: "USER#user1"},
		"SK":     &types.AttributeValueMemberS{Value: "EVENT#" + createdAt.Format(time.RFC3339Nano) + "#" + event.EventId.String()},
		"GSI2PK": &types.AttributeValueMemberS{Value: "ACTIVITY_USER#user1"},
		"GSI2SK": &types.AttributeValueMemberS{Value: createdAt.Format(time.RFC3339Nano) + "#" + event.EventId.String()},
	}
	mock := &mockDynamoDB{queryFn: func(ctx context.Context, params *dynamodb.QueryInput, optFns ...func(*dynamodb.Options)) (*dynamodb.QueryOutput, error) {
		if params.IndexName == nil || *params.IndexName != "activity-by-user-index" {
			t.Fatalf("expected activity-by-user-index, got %#v", params.IndexName)
		}
		if params.ScanIndexForward == nil || *params.ScanIndexForward {
			t.Fatal("expected newest first query")
		}
		if params.Limit == nil || *params.Limit != 3 {
			t.Fatalf("expected query limit 3, got %#v", params.Limit)
		}
		pk := params.ExpressionAttributeValues[":pk"].(*types.AttributeValueMemberS).Value
		if pk != "ACTIVITY_USER#user1" {
			t.Fatalf("unexpected GSI partition key: %s", pk)
		}
		if params.ExclusiveStartKey != nil {
			t.Fatalf("unexpected start key on first page: %#v", params.ExclusiveStartKey)
		}
		return &dynamodb.QueryOutput{Items: []map[string]types.AttributeValue{item, item, item}, LastEvaluatedKey: lastKey}, nil
	}}
	repo.client = mock

	page, err := repo.ListActivityByUser(context.Background(), userId, 2, "")
	if err != nil {
		t.Fatalf("ListActivityByUser returned error: %v", err)
	}
	if len(page.Items) != 2 || page.Items[0].EventId.String() != event.EventId.String() {
		t.Fatalf("unexpected items: %#v", page.Items)
	}
	if !page.HasMore || page.NextCursor == "" {
		t.Fatalf("expected next cursor, got %#v", page)
	}

	mock.queryFn = func(ctx context.Context, params *dynamodb.QueryInput, optFns ...func(*dynamodb.Options)) (*dynamodb.QueryOutput, error) {
		if params.ExclusiveStartKey == nil {
			t.Fatal("expected decoded start key")
		}
		if params.ExclusiveStartKey["GSI2PK"].(*types.AttributeValueMemberS).Value != "ACTIVITY_USER#user1" {
			t.Fatalf("unexpected decoded key: %#v", params.ExclusiveStartKey)
		}
		return &dynamodb.QueryOutput{}, nil
	}
	page, err = repo.ListActivityByUser(context.Background(), userId, 2, page.NextCursor)
	if err != nil {
		t.Fatalf("ListActivityByUser with cursor returned error: %v", err)
	}
	if page.HasMore || page.NextCursor != "" || len(page.Items) != 0 {
		t.Fatalf("unexpected final page: %#v", page)
	}
}

func followTestItem(follower, followed string) map[string]types.AttributeValue {
	return map[string]types.AttributeValue{
		"PK":         &types.AttributeValueMemberS{Value: "USER#" + follower},
		"SK":         &types.AttributeValueMemberS{Value: "FOLLOWING#" + followed},
		"GSI1PK":     &types.AttributeValueMemberS{Value: "FOLLOWED#" + followed},
		"GSI1SK":     &types.AttributeValueMemberS{Value: "FOLLOWED_AT#2026-05-24T00:00:00Z"},
		"followerId": &types.AttributeValueMemberS{Value: follower},
		"followedId": &types.AttributeValueMemberS{Value: followed},
		"followedAt": &types.AttributeValueMemberS{Value: "2026-05-24T00:00:00Z"},
	}
}

func mustFollowCursor(t *testing.T, key map[string]types.AttributeValue) string {
	t.Helper()
	plain := make(map[string]string, len(key))
	for _, component := range []string{"PK", "SK", "GSI1PK", "GSI1SK"} {
		plain[component] = key[component].(*types.AttributeValueMemberS).Value
	}
	b, err := json.Marshal(plain)
	if err != nil {
		t.Fatal(err)
	}
	return base64.RawURLEncoding.EncodeToString(b)
}
