//go:build integration

package infrastructure

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/aggregate"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/entity"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/valueobject"
)

const socialLocalEndpoint = "http://localhost:8000"

func isSocialDynamoDBLocalAvailable() bool {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	client := createSocialLocalDynamoClient()
	_, err := client.ListTables(ctx, &dynamodb.ListTablesInput{})
	return err == nil
}

func createSocialLocalDynamoClient() *dynamodb.Client {
	cfg, err := config.LoadDefaultConfig(context.Background(),
		config.WithRegion("us-east-1"),
		config.WithEndpointResolverWithOptions(
			aws.EndpointResolverWithOptionsFunc(
				func(service, region string, options ...interface{}) (aws.Endpoint, error) {
					return aws.Endpoint{
						URL:           socialLocalEndpoint,
						SigningRegion: "us-east-1",
					}, nil
				},
			),
		),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(
			"dummy", "dummy", "dummy",
		)),
	)
	if err != nil {
		panic(fmt.Sprintf("unable to load SDK config: %v", err))
	}

	return dynamodb.NewFromConfig(cfg)
}

func createSocialTable(t *testing.T, client *dynamodb.Client, tableName string) {
	ctx := context.Background()

	input := &dynamodb.CreateTableInput{
		TableName: aws.String(tableName),
		AttributeDefinitions: []types.AttributeDefinition{
			{
				AttributeName: aws.String("PK"),
				AttributeType: types.ScalarAttributeTypeS,
			},
			{
				AttributeName: aws.String("SK"),
				AttributeType: types.ScalarAttributeTypeS,
			},
			{
				AttributeName: aws.String("GSI1PK"),
				AttributeType: types.ScalarAttributeTypeS,
			},
			{
				AttributeName: aws.String("GSI1SK"),
				AttributeType: types.ScalarAttributeTypeS,
			},
			{
				AttributeName: aws.String("GSI2PK"),
				AttributeType: types.ScalarAttributeTypeS,
			},
			{
				AttributeName: aws.String("GSI2SK"),
				AttributeType: types.ScalarAttributeTypeS,
			},
		},
		KeySchema: []types.KeySchemaElement{
			{
				AttributeName: aws.String("PK"),
				KeyType:       types.KeyTypeHash,
			},
			{
				AttributeName: aws.String("SK"),
				KeyType:       types.KeyTypeRange,
			},
		},
		BillingMode: types.BillingModePayPerRequest,
		GlobalSecondaryIndexes: []types.GlobalSecondaryIndex{
			{
				IndexName: aws.String("followed-index"),
				KeySchema: []types.KeySchemaElement{
					{
						AttributeName: aws.String("GSI1PK"),
						KeyType:       types.KeyTypeHash,
					},
					{
						AttributeName: aws.String("GSI1SK"),
						KeyType:       types.KeyTypeRange,
					},
				},
				Projection: &types.Projection{
					ProjectionType: types.ProjectionTypeAll,
				},
			},
			{
				IndexName: aws.String("activity-by-user-index"),
				KeySchema: []types.KeySchemaElement{
					{
						AttributeName: aws.String("GSI2PK"),
						KeyType:       types.KeyTypeHash,
					},
					{
						AttributeName: aws.String("GSI2SK"),
						KeyType:       types.KeyTypeRange,
					},
				},
				Projection: &types.Projection{
					ProjectionType: types.ProjectionTypeAll,
				},
			},
		},
	}

	_, err := client.CreateTable(ctx, input)
	if err != nil {
		t.Fatalf("Failed to create table: %v", err)
	}

	err = waitForSocialTableActive(t, client, tableName)
	if err != nil {
		t.Fatalf("Table did not become active: %v", err)
	}
}

func waitForSocialTableActive(t *testing.T, client *dynamodb.Client, tableName string) error {
	ctx := context.Background()
	maxRetries := 30

	for i := 0; i < maxRetries; i++ {
		describeInput := &dynamodb.DescribeTableInput{
			TableName: aws.String(tableName),
		}
		result, err := client.DescribeTable(ctx, describeInput)
		if err != nil {
			return err
		}

		if result.Table.TableStatus == types.TableStatusActive {
			return nil
		}

		time.Sleep(1 * time.Second)
	}

	return fmt.Errorf("table %s did not become active after %d retries", tableName, maxRetries)
}

func deleteSocialTable(t *testing.T, client *dynamodb.Client, tableName string) {
	ctx := context.Background()

	_, err := client.DeleteTable(ctx, &dynamodb.DeleteTableInput{
		TableName: aws.String(tableName),
	})
	if err != nil {
		t.Logf("Warning: Failed to delete table %s: %v", tableName, err)
	}
}

func TestSocialRepositoryIntegration(t *testing.T) {
	if os.Getenv("FORCE_DYNAMODB_LOCAL") == "" && !isSocialDynamoDBLocalAvailable() {
		t.Skip("DynamoDB Local is not available. Set FORCE_DYNAMODB_LOCAL=1 to force run or start DynamoDB Local on port 8000")
	}

	client := createSocialLocalDynamoClient()
	tableName := "test-social-context"

	createSocialTable(t, client, tableName)
	defer deleteSocialTable(t, client, tableName)

	repo := NewSocialDynamoRepository(client, tableName).(*SocialDynamoRepository)
	ctx := context.Background()

	t.Run("SaveProfile and GetProfile round-trip", func(t *testing.T) {
		userId := valueobject.NewUserId("integration-user-1")
		profile := aggregate.NewUserProfile(userId, "Integration User", "https://example.com/avatar.jpg", true)

		err := repo.SaveProfile(ctx, profile)
		if err != nil {
			t.Fatalf("SaveProfile failed: %v", err)
		}

		found, err := repo.GetProfile(ctx, userId)
		if err != nil {
			t.Fatalf("GetProfile failed: %v", err)
		}

		if found.UserId.String() != userId.String() {
			t.Errorf("expected UserId %s, got %s", userId.String(), found.UserId.String())
		}
		if found.DisplayName != "Integration User" {
			t.Errorf("expected DisplayName 'Integration User', got '%s'", found.DisplayName)
		}
		if found.AvatarUrl != "https://example.com/avatar.jpg" {
			t.Errorf("expected AvatarUrl 'https://example.com/avatar.jpg', got '%s'", found.AvatarUrl)
		}
		if !found.IsPublic {
			t.Error("expected IsPublic true")
		}
	})

	t.Run("GetProfile not found", func(t *testing.T) {
		_, err := repo.GetProfile(ctx, valueobject.NewUserId("nonexistent-user"))
		if err == nil {
			t.Fatal("expected error for non-existent profile, got nil")
		}
	})

	t.Run("Follow and Unfollow round-trip", func(t *testing.T) {
		followerId := valueobject.NewUserId("integration-follower")
		followedId := valueobject.NewUserId("integration-followed")

		// Follow
		rel, err := entity.NewFollowRelationship(followerId, followedId)
		if err != nil {
			t.Fatal(err)
		}

		err = repo.Follow(ctx, rel)
		if err != nil {
			t.Fatalf("Follow failed: %v", err)
		}

		// Verify IsFollowing
		isFollowing, err := repo.IsFollowing(ctx, followerId, followedId)
		if err != nil {
			t.Fatalf("IsFollowing failed: %v", err)
		}
		if !isFollowing {
			t.Error("expected IsFollowing to be true after follow")
		}

		// Unfollow
		err = repo.Unfollow(ctx, followerId, followedId)
		if err != nil {
			t.Fatalf("Unfollow failed: %v", err)
		}

		// Verify not following
		isFollowing, err = repo.IsFollowing(ctx, followerId, followedId)
		if err != nil {
			t.Fatalf("IsFollowing failed: %v", err)
		}
		if isFollowing {
			t.Error("expected IsFollowing to be false after unfollow")
		}
	})

	t.Run("ListFollowing and ListFollowers", func(t *testing.T) {
		// Create a user and multiple follows
		userId := valueobject.NewUserId("integration-list-user")
		followed1 := valueobject.NewUserId("integration-list-followed-1")
		followed2 := valueobject.NewUserId("integration-list-followed-2")

		rel1, _ := entity.NewFollowRelationship(userId, followed1)
		rel2, _ := entity.NewFollowRelationship(userId, followed2)

		err := repo.Follow(ctx, rel1)
		if err != nil {
			t.Fatalf("Follow 1 failed: %v", err)
		}
		err = repo.Follow(ctx, rel2)
		if err != nil {
			t.Fatalf("Follow 2 failed: %v", err)
		}

		// ListFollowing
		following, err := repo.ListFollowing(ctx, userId, 10, "")
		if err != nil {
			t.Fatalf("ListFollowing failed: %v", err)
		}
		if len(following.Items) != 2 {
			t.Errorf("expected 2 following, got %d", len(following.Items))
		}

		// ListFollowers (followed1 and followed2 should have 1 follower each)
		followersOf1, err := repo.ListFollowers(ctx, followed1, 10, "")
		if err != nil {
			t.Fatalf("ListFollowers failed: %v", err)
		}
		if len(followersOf1.Items) != 1 {
			t.Errorf("expected 1 follower for followed1, got %d", len(followersOf1.Items))
		}

		// Cleanup
		_ = repo.Unfollow(ctx, userId, followed1)
		_ = repo.Unfollow(ctx, userId, followed2)
	})

	t.Run("CountFollowing and CountFollowers", func(t *testing.T) {
		userId := valueobject.NewUserId("integration-count-user")
		followed := valueobject.NewUserId("integration-count-followed")

		rel, _ := entity.NewFollowRelationship(userId, followed)
		err := repo.Follow(ctx, rel)
		if err != nil {
			t.Fatalf("Follow failed: %v", err)
		}

		count, err := repo.CountFollowing(ctx, userId)
		if err != nil {
			t.Fatalf("CountFollowing failed: %v", err)
		}
		if count < 1 {
			t.Errorf("expected at least 1 following, got %d", count)
		}

		count, err = repo.CountFollowers(ctx, followed)
		if err != nil {
			t.Fatalf("CountFollowers failed: %v", err)
		}
		if count < 1 {
			t.Errorf("expected at least 1 follower, got %d", count)
		}

		_ = repo.Unfollow(ctx, userId, followed)
	})

	t.Run("SaveActivityEvent and GetFeed", func(t *testing.T) {
		userId := valueobject.NewUserId("integration-feed-user")
		followedId := valueobject.NewUserId("integration-feed-followed")

		// Save a profile for the followed user so GetProfile works
		followedProfile := aggregate.NewUserProfile(followedId, "Feed Target", "", true)
		err := repo.SaveProfile(ctx, followedProfile)
		if err != nil {
			t.Fatalf("SaveProfile failed: %v", err)
		}

		// Follow the user
		rel, _ := entity.NewFollowRelationship(userId, followedId)
		err = repo.Follow(ctx, rel)
		if err != nil {
			t.Fatalf("Follow failed: %v", err)
		}

		// Save an activity event for the followed user
		event, err := entity.NewActivityEvent(
			valueobject.NewEventId(),
			followedId,
			valueobject.ActivityTypeRated,
			valueobject.NewMediaId("media-integration"),
			valueobject.MediaTypeMovie,
			"Integration Movie",
			map[string]interface{}{"rating": 8},
		)
		if err != nil {
			t.Fatal(err)
		}

		err = repo.SaveActivityEvent(ctx, event)
		if err != nil {
			t.Fatalf("SaveActivityEvent failed: %v", err)
		}

		// Get feed
		events, err := repo.GetFeed(ctx, []valueobject.UserId{followedId}, 10)
		if err != nil {
			t.Fatalf("GetFeed failed: %v", err)
		}
		if len(events) < 1 {
			t.Errorf("expected at least 1 feed event, got %d", len(events))
		}

		// Verify event content
		found := false
		for _, e := range events {
			if e.MediaId.String() == "media-integration" && e.MediaTitle == "Integration Movie" {
				found = true
				if e.ActivityType != valueobject.ActivityTypeRated {
					t.Errorf("expected RATED, got %s", e.ActivityType)
				}
				if e.MediaType != valueobject.MediaTypeMovie {
					t.Errorf("expected MOVIE, got %s", e.MediaType)
				}
				break
			}
		}
		if !found {
			t.Error("expected to find the saved activity event in feed")
		}

		_ = repo.Unfollow(ctx, userId, followedId)
	})

	t.Run("ListPublicProfiles", func(t *testing.T) {
		// Save two public profiles
		userA := valueobject.NewUserId("integration-public-a")
		userB := valueobject.NewUserId("integration-public-b")
		userC := valueobject.NewUserId("integration-private-c")

		profileA := aggregate.NewUserProfile(userA, "Public A", "", true)
		profileB := aggregate.NewUserProfile(userB, "Public B", "", true)
		profileC := aggregate.NewUserProfile(userC, "Private C", "", false)

		_ = repo.SaveProfile(ctx, profileA)
		_ = repo.SaveProfile(ctx, profileB)
		_ = repo.SaveProfile(ctx, profileC)

		profiles, err := repo.ListPublicProfiles(ctx)
		if err != nil {
			t.Fatalf("ListPublicProfiles failed: %v", err)
		}

		if len(profiles) < 2 {
			t.Errorf("expected at least 2 public profiles, got %d", len(profiles))
		}

		var foundA, foundB bool
		for _, p := range profiles {
			if p.UserId.String() == userA.String() {
				foundA = true
			}
			if p.UserId.String() == userB.String() {
				foundB = true
			}
		}
		if !foundA {
			t.Error("expected to find Public A")
		}
		if !foundB {
			t.Error("expected to find Public B")
		}
	})
}
