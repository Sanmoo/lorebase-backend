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
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/aggregate"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/entity"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/ports"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// DynamoDB Local endpoint
const trackingLocalEndpoint = "http://localhost:8000"

// Check if DynamoDB Local is available
func isTrackingDynamoDBLocalAvailable() bool {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	client := createTrackingLocalDynamoClient()
	_, err := client.ListTables(ctx, &dynamodb.ListTablesInput{})
	return err == nil
}

// Create DynamoDB Local client
func createTrackingLocalDynamoClient() *dynamodb.Client {
	cfg, err := config.LoadDefaultConfig(context.Background(),
		config.WithRegion("us-east-1"),
		config.WithEndpointResolverWithOptions(
			aws.EndpointResolverWithOptionsFunc(
				func(service, region string, options ...interface{}) (aws.Endpoint, error) {
					return aws.Endpoint{
						URL:           trackingLocalEndpoint,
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

// Create test table
func createTrackingTable(t *testing.T, client *dynamodb.Client, tableName string) {
	ctx := context.Background()

	// Define table schema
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
			{
				AttributeName: aws.String("GSI4PK"),
				AttributeType: types.ScalarAttributeTypeS,
			},
			{
				AttributeName: aws.String("GSI4SK"),
				AttributeType: types.ScalarAttributeTypeS,
			},
			{
				AttributeName: aws.String("trackingId"),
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
				IndexName: aws.String("series-users-index"),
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
				IndexName: aws.String("status-index"),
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
			{
				IndexName: aws.String("tracking-index"),
				KeySchema: []types.KeySchemaElement{
					{
						AttributeName: aws.String("trackingId"),
						KeyType:       types.KeyTypeHash,
					},
				},
				Projection: &types.Projection{
					ProjectionType: types.ProjectionTypeAll,
				},
			},
			{
				IndexName: aws.String("rating-index"),
				KeySchema: []types.KeySchemaElement{
					{
						AttributeName: aws.String("GSI4PK"),
						KeyType:       types.KeyTypeHash,
					},
					{
						AttributeName: aws.String("GSI4SK"),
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
	require.NoError(t, err, "Failed to create table")

	// Wait for table to be active
	err = waitForTrackingTableActive(t, client, tableName)
	require.NoError(t, err, "Table did not become active")
}

// Wait for table to be active
func waitForTrackingTableActive(t *testing.T, client *dynamodb.Client, tableName string) error {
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

// Delete test table
func deleteTrackingTable(t *testing.T, client *dynamodb.Client, tableName string) {
	ctx := context.Background()

	_, err := client.DeleteTable(ctx, &dynamodb.DeleteTableInput{
		TableName: aws.String(tableName),
	})
	if err != nil {
		t.Logf("Warning: Failed to delete table %s: %v", tableName, err)
	}
}

// Create test tracked media
func createTestTrackedMedia(t *testing.T, trackingId, userId, mediaId string, status domain.TrackingStatus) *entity.TrackedMedia {
	t.Helper()
	tid := valueobject.NewTrackingId(trackingId)
	uid := valueobject.NewUserId(userId)
	mid := valueobject.NewMediaId(mediaId)
	tracked := entity.NewTrackedMedia(tid, uid, mid, valueobject.MediaTypeSeries, status)
	return tracked
}

// saveTrackedMedia is a helper to create an aggregate, add the tracked media,
// and save it through the repository.
func saveTrackedMedia(t *testing.T, repo ports.TrackingRepository, ctx context.Context, tracked *entity.TrackedMedia) {
	t.Helper()
	agg := aggregate.NewUserMediaTracking(tracked.UserId)
	agg.AddTracking(*tracked)
	err := repo.Save(ctx, agg)
	require.NoError(t, err)
	// Copy back the tracking ID in case the aggregate modified it (it doesn't, but be safe)
	tracked.TrackingId = agg.Tracking[0].TrackingId
}

func TestTrackingRepositoryIntegration(t *testing.T) {
	// Skip if DynamoDB Local is not available
	if os.Getenv("FORCE_DYNAMODB_LOCAL") == "" && !isTrackingDynamoDBLocalAvailable() {
		t.Skip("DynamoDB Local is not available. Set FORCE_DYNAMODB_LOCAL=1 to force run or start DynamoDB Local on port 8000")
	}

	client := createTrackingLocalDynamoClient()
	tableName := "test-user-tracking"

	// Setup: Create table
	createTrackingTable(t, client, tableName)
	defer deleteTrackingTable(t, client, tableName)

	repo := NewTrackingDynamoRepository(client, tableName)
	ctx := context.Background()

	t.Run("Save and GetById", func(t *testing.T) {
		tracked := createTestTrackedMedia(
			t,
			"tracking-001",
			"user-001",
			"media-001",
			domain.TrackingStatusWatching,
		)

		saveTrackedMedia(t, repo, ctx, tracked)

		found, err := repo.GetById(ctx, tracked.TrackingId)
		require.NoError(t, err)
		assert.Equal(t, tracked.TrackingId.String(), found.TrackingId.String())
		assert.Equal(t, tracked.UserId.String(), found.UserId.String())
		assert.Equal(t, tracked.MediaId.String(), found.MediaId.String())
		assert.Equal(t, tracked.Status, found.Status)
	})

	t.Run("Save and GetByUserAndMedia", func(t *testing.T) {
		tracked := createTestTrackedMedia(
			t,
			"tracking-002",
			"user-002",
			"media-002",
			domain.TrackingStatusWantToWatch,
		)

		saveTrackedMedia(t, repo, ctx, tracked)

		found, err := repo.GetByUserAndMedia(ctx, tracked.UserId, tracked.MediaId, tracked.MediaType)
		require.NoError(t, err)
		assert.Equal(t, tracked.TrackingId.String(), found.TrackingId.String())
		assert.Equal(t, tracked.Status, found.Status)
	})

	t.Run("GetByUserAndMedia_NotFound", func(t *testing.T) {
		userId := valueobject.NewUserId("non-existent-user")
		mediaId := valueobject.NewMediaId("non-existent-media")

		found, err := repo.GetByUserAndMedia(ctx, userId, mediaId, valueobject.MediaTypeSeries)
		assert.Error(t, err)
		assert.Nil(t, found)
		assert.Contains(t, err.Error(), "not found")
	})

	t.Run("GetById_NotFound", func(t *testing.T) {
		trackingId := valueobject.NewTrackingId("non-existent-tracking")

		found, err := repo.GetById(ctx, trackingId)
		assert.Error(t, err)
		assert.Nil(t, found)
		assert.Contains(t, err.Error(), "not found")
	})

	t.Run("ListByUser", func(t *testing.T) {
		userId := valueobject.NewUserId("user-003")

		// Create multiple tracking entries for the same user
		tracked1 := entity.NewTrackedMedia(
			valueobject.NewTrackingId("tracking-003a"),
			userId,
			valueobject.NewMediaId("media-003a"),
			valueobject.MediaTypeSeries,
			domain.TrackingStatusWatching,
		)
		tracked2 := entity.NewTrackedMedia(
			valueobject.NewTrackingId("tracking-003b"),
			userId,
			valueobject.NewMediaId("media-003b"),
			valueobject.MediaTypeSeries,
			domain.TrackingStatusCompleted,
		)

		saveTrackedMedia(t, repo, ctx, tracked1)
		saveTrackedMedia(t, repo, ctx, tracked2)

		// List all for user (no status filter)
		page, err := repo.ListByUser(ctx, userId, "", nil, 10, "")
		require.NoError(t, err)
		assert.GreaterOrEqual(t, len(page.Items), 2)

		// Verify both entries are found
		var found1, found2 bool
		for _, r := range page.Items {
			if r.TrackingId.String() == tracked1.TrackingId.String() {
				found1 = true
			}
			if r.TrackingId.String() == tracked2.TrackingId.String() {
				found2 = true
			}
		}
		assert.True(t, found1, "Should find first tracking entry")
		assert.True(t, found2, "Should find second tracking entry")
	})

	t.Run("ListByUser_WithStatusFilter", func(t *testing.T) {
		userId := valueobject.NewUserId("user-004")

		// Create entries with different statuses
		tracked1 := entity.NewTrackedMedia(
			valueobject.NewTrackingId("tracking-004a"),
			userId,
			valueobject.NewMediaId("media-004a"),
			valueobject.MediaTypeSeries,
			domain.TrackingStatusWatching,
		)
		tracked2 := entity.NewTrackedMedia(
			valueobject.NewTrackingId("tracking-004b"),
			userId,
			valueobject.NewMediaId("media-004b"),
			valueobject.MediaTypeSeries,
			domain.TrackingStatusWantToWatch,
		)

		saveTrackedMedia(t, repo, ctx, tracked1)
		saveTrackedMedia(t, repo, ctx, tracked2)

		// List with status filter
		page, err := repo.ListByUser(ctx, userId, domain.TrackingStatusWatching, nil, 10, "")
		require.NoError(t, err)

		// Verify only Watching entries are found
		for _, r := range page.Items {
			assert.Equal(t, domain.TrackingStatusWatching, r.Status)
		}

		// At least the Watching entry should be found
		var foundWatching bool
		for _, r := range page.Items {
			if r.TrackingId.String() == tracked1.TrackingId.String() {
				foundWatching = true
				break
			}
		}
		assert.True(t, foundWatching, "Should find the Watching entry")
	})

	t.Run("ListByStatus", func(t *testing.T) {
		// Create entries with different statuses for different users
		tracked1 := entity.NewTrackedMedia(
			valueobject.NewTrackingId("tracking-005a"),
			valueobject.NewUserId("user-005a"),
			valueobject.NewMediaId("media-005a"),
			valueobject.MediaTypeSeries,
			domain.TrackingStatusCompleted,
		)
		tracked2 := entity.NewTrackedMedia(
			valueobject.NewTrackingId("tracking-005b"),
			valueobject.NewUserId("user-005b"),
			valueobject.NewMediaId("media-005b"),
			valueobject.MediaTypeSeries,
			domain.TrackingStatusCompleted,
		)
		tracked3 := entity.NewTrackedMedia(
			valueobject.NewTrackingId("tracking-005c"),
			valueobject.NewUserId("user-005c"),
			valueobject.NewMediaId("media-005c"),
			valueobject.MediaTypeSeries,
			domain.TrackingStatusWatching,
		)

		saveTrackedMedia(t, repo, ctx, tracked1)
		saveTrackedMedia(t, repo, ctx, tracked2)
		saveTrackedMedia(t, repo, ctx, tracked3)

		// List all Completed entries
		results, err := repo.ListByStatus(ctx, domain.TrackingStatusCompleted, 10)
		require.NoError(t, err)

		// Verify all results have Completed status
		for _, r := range results {
			assert.Equal(t, domain.TrackingStatusCompleted, r.Status)
		}

		// Verify at least our two completed entries are found
		var found1, found2 bool
		for _, r := range results {
			if r.TrackingId.String() == tracked1.TrackingId.String() {
				found1 = true
			}
			if r.TrackingId.String() == tracked2.TrackingId.String() {
				found2 = true
			}
		}
		assert.True(t, found1, "Should find first completed entry")
		assert.True(t, found2, "Should find second completed entry")
	})

	t.Run("UpdateStatus", func(t *testing.T) {
		tracked := createTestTrackedMedia(
			t,
			"tracking-006",
			"user-006",
			"media-006",
			domain.TrackingStatusWantToWatch,
		)

		saveTrackedMedia(t, repo, ctx, tracked)

		// Update status
		err := tracked.UpdateStatus(domain.TrackingStatusWatching)
		require.NoError(t, err)

		saveTrackedMedia(t, repo, ctx, tracked)

		// Verify update
		found, err := repo.GetById(ctx, tracked.TrackingId)
		require.NoError(t, err)
		assert.Equal(t, domain.TrackingStatusWatching, found.Status)
	})

	t.Run("UpdateRating", func(t *testing.T) {
		tracked := createTestTrackedMedia(
			t,
			"tracking-007",
			"user-007",
			"media-007",
			domain.TrackingStatusCompleted,
		)

		saveTrackedMedia(t, repo, ctx, tracked)

		// Update rating
		err := tracked.UpdateRating(9)
		require.NoError(t, err)

		saveTrackedMedia(t, repo, ctx, tracked)

		// Verify update
		found, err := repo.GetById(ctx, tracked.TrackingId)
		require.NoError(t, err)
		assert.NotNil(t, found.Rating)
		assert.Equal(t, 9, *found.Rating)
	})

	t.Run("UpdateReview", func(t *testing.T) {
		tracked := createTestTrackedMedia(
			t,
			"tracking-008",
			"user-008",
			"media-008",
			domain.TrackingStatusCompleted,
		)

		saveTrackedMedia(t, repo, ctx, tracked)

		// Update review
		tracked.UpdateReview("Amazing series! Highly recommended.")

		saveTrackedMedia(t, repo, ctx, tracked)

		// Verify update
		found, err := repo.GetById(ctx, tracked.TrackingId)
		require.NoError(t, err)
		assert.Equal(t, "Amazing series! Highly recommended.", found.Review)
	})

	t.Run("AddSeasonRating", func(t *testing.T) {
		tracked := createTestTrackedMedia(
			t,
			"tracking-009",
			"user-009",
			"media-009",
			domain.TrackingStatusWatching,
		)

		saveTrackedMedia(t, repo, ctx, tracked)

		// Add season rating
		seasonRating, err := valueobject.NewSeasonRating(1, 8)
		require.NoError(t, err)
		tracked.AddSeasonRating(*seasonRating)

		saveTrackedMedia(t, repo, ctx, tracked)

		// Verify update
		found, err := repo.GetById(ctx, tracked.TrackingId)
		require.NoError(t, err)
		assert.Len(t, found.SeasonRatings, 1)
		assert.Equal(t, 1, found.SeasonRatings[0].SeasonNumber)
		assert.Equal(t, 8, found.SeasonRatings[0].Rating)
	})

	t.Run("Delete", func(t *testing.T) {
		tracked := createTestTrackedMedia(
			t,
			"tracking-010",
			"user-010",
			"media-010",
			domain.TrackingStatusWantToWatch,
		)

		saveTrackedMedia(t, repo, ctx, tracked)

		// Verify it exists
		found, err := repo.GetById(ctx, tracked.TrackingId)
		require.NoError(t, err)
		assert.NotNil(t, found)

		// Delete it
		err = repo.Delete(ctx, tracked.TrackingId)
		require.NoError(t, err)

		// Verify it's deleted
		_, err = repo.GetById(ctx, tracked.TrackingId)
		assert.Error(t, err)
	})

	t.Run("LimitResults", func(t *testing.T) {
		userId := valueobject.NewUserId("user-limit")

		// Create 5 entries
		for i := 1; i <= 5; i++ {
			tracked := entity.NewTrackedMedia(
				valueobject.NewTrackingId(fmt.Sprintf("tracking-limit-%d", i)),
				userId,
				valueobject.NewMediaId(fmt.Sprintf("media-limit-%d", i)),
				valueobject.MediaTypeSeries,
				domain.TrackingStatusWatching,
			)
			saveTrackedMedia(t, repo, ctx, tracked)
		}

		// Query with limit of 3
		page, err := repo.ListByUser(ctx, userId, "", nil, 3, "")
		require.NoError(t, err)
		assert.LessOrEqual(t, len(page.Items), 3)
	})
}

// TestTrackingRepositoryCursorPaginationIntegration pages a list longer than the
// 20 item default with a small limit and asserts the union of the pages is exactly
// the original items, with no item repeated and none skipped, on every read path:
// the table partition, the status index, the media type filter and the rating
// index.
func TestTrackingRepositoryCursorPaginationIntegration(t *testing.T) {
	if os.Getenv("FORCE_DYNAMODB_LOCAL") == "" && !isTrackingDynamoDBLocalAvailable() {
		t.Skip("DynamoDB Local is not available. Set FORCE_DYNAMODB_LOCAL=1 to force run or start DynamoDB Local on port 8000")
	}

	client := createTrackingLocalDynamoClient()
	tableName := "test-user-tracking-pagination"
	createTrackingTable(t, client, tableName)
	defer deleteTrackingTable(t, client, tableName)

	repo := NewTrackingDynamoRepository(client, tableName)
	ctx := context.Background()

	// More than the 20 items a single default page shows, so the 21st item is
	// only reachable by following nextCursor.
	const totalItems = 21
	const limit = 5
	userId := valueobject.NewUserId("user-paged")
	otherUser := valueobject.NewUserId("user-other")

	// Series items for the paged user. Ratings must stay in 1..10, so the first ten
	// get a distinct rating (a stable descending order in the rating index) and the
	// rest stay unrated (the index puts them last, ordered by media id).
	const ratedItems = 10
	for i := 0; i < totalItems; i++ {
		tracked := entity.NewTrackedMedia(
			valueobject.NewTrackingId(fmt.Sprintf("tracking-paged-%02d", i)),
			userId,
			valueobject.NewMediaId(fmt.Sprintf("series-paged-%02d", i)),
			valueobject.MediaTypeSeries,
			domain.TrackingStatusWatching,
		)
		if i < ratedItems {
			require.NoError(t, tracked.UpdateRating(ratedItems-i))
		}
		saveTrackedMedia(t, repo, ctx, tracked)
	}

	// A movie for the same user, so the media type filter has something to drop.
	movie := entity.NewTrackedMedia(
		valueobject.NewTrackingId("tracking-paged-movie"),
		userId,
		valueobject.NewMediaId("movie-paged-00"),
		valueobject.MediaTypeMovie,
		domain.TrackingStatusWatching,
	)
	saveTrackedMedia(t, repo, ctx, movie)

	// Noise in the shared status-index partition: the status query filters these
	// out with a FilterExpression, which is the path that had to keep resuming
	// from the last query it ran.
	for i := 0; i < 3; i++ {
		other := entity.NewTrackedMedia(
			valueobject.NewTrackingId(fmt.Sprintf("tracking-other-%02d", i)),
			otherUser,
			valueobject.NewMediaId(fmt.Sprintf("series-other-%02d", i)),
			valueobject.MediaTypeSeries,
			domain.TrackingStatusWatching,
		)
		saveTrackedMedia(t, repo, ctx, other)
	}

	series := valueobject.MediaTypeSeries

	// Every read path has its own expected id set: the whole list carries the
	// movie too, the media type filter and the rating index only carry series.
	seriesIDs := make([]string, 0, totalItems)
	for i := 0; i < totalItems; i++ {
		seriesIDs = append(seriesIDs, fmt.Sprintf("tracking-paged-%02d", i))
	}
	wholeListIDs := append(append([]string{}, seriesIDs...), "tracking-paged-movie")

	paths := []struct {
		name  string
		ids   []string
		fetch func(cursor string) (*ports.TrackingRepositoryPage, error)
	}{
		{
			name: "table partition",
			ids:  wholeListIDs,
			fetch: func(cursor string) (*ports.TrackingRepositoryPage, error) {
				return repo.ListByUser(ctx, userId, "", nil, limit, cursor)
			},
		},
		{
			name: "status index",
			ids:  wholeListIDs,
			fetch: func(cursor string) (*ports.TrackingRepositoryPage, error) {
				return repo.ListByUser(ctx, userId, domain.TrackingStatusWatching, nil, limit, cursor)
			},
		},
		{
			name: "media type filter",
			ids:  seriesIDs,
			fetch: func(cursor string) (*ports.TrackingRepositoryPage, error) {
				return repo.ListByUser(ctx, userId, "", &series, limit, cursor)
			},
		},
		{
			name: "rating index",
			ids:  seriesIDs,
			fetch: func(cursor string) (*ports.TrackingRepositoryPage, error) {
				return repo.ListByUserRating(ctx, userId, domain.TrackingStatusWatching, series, limit, cursor)
			},
		},
	}

	for _, path := range paths {
		t.Run(path.name, func(t *testing.T) {
			expected := make(map[string]int, len(path.ids))
			for _, id := range path.ids {
				expected[id] = 1
			}

			seen := map[string]int{}
			cursor := ""
			pages := 0
			for {
				page, err := path.fetch(cursor)
				require.NoError(t, err)
				require.LessOrEqual(t, len(page.Items), limit, "page must not exceed pageSize")
				for _, item := range page.Items {
					seen[item.TrackingId.String()]++
				}
				pages++
				require.LessOrEqual(t, pages, len(path.ids)+1, "pagination did not terminate")
				if page.NextCursor == "" {
					break
				}
				cursor = page.NextCursor
			}

			require.Greater(t, pages, 1, "a %d item list must span more than one page of %d", len(path.ids), limit)
			assert.Equal(t, expected, seen, "every item must be returned exactly once")
		})
	}

	t.Run("rating index preserves rating order across pages", func(t *testing.T) {
		var ratings []int
		unrated := 0
		cursor := ""
		for {
			page, err := repo.ListByUserRating(ctx, userId, domain.TrackingStatusWatching, series, limit, cursor)
			require.NoError(t, err)
			for _, item := range page.Items {
				if item.Rating == nil {
					unrated++
					continue
				}
				require.Zero(t, unrated, "unrated items must come after every rated item")
				ratings = append(ratings, *item.Rating)
			}
			if page.NextCursor == "" {
				break
			}
			cursor = page.NextCursor
		}
		require.Len(t, ratings, ratedItems)
		require.Equal(t, totalItems-ratedItems, unrated)
		for i := 1; i < len(ratings); i++ {
			assert.Greater(t, ratings[i-1], ratings[i], "ratings must descend across page boundaries")
		}
	})
}
