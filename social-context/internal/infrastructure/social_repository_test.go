package infrastructure

import (
	"context"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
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
