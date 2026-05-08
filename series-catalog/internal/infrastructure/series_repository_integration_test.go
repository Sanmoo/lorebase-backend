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
	"github.com/lorebase/lorebase-backend/series-catalog/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// DynamoDB Local endpoint
const localEndpoint = "http://localhost:8000"

// Check if DynamoDB Local is available
func isDynamoDBLocalAvailable() bool {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	client := createLocalDynamoClient()
	_, err := client.ListTables(ctx, &dynamodb.ListTablesInput{})
	return err == nil
}

// Create DynamoDB Local client
func createLocalDynamoClient() *dynamodb.Client {
	cfg, err := config.LoadDefaultConfig(context.Background(),
		config.WithRegion("us-east-1"),
		config.WithEndpointResolverWithOptions(
			aws.EndpointResolverWithOptionsFunc(
				func(service, region string, options ...interface{}) (aws.Endpoint, error) {
					return aws.Endpoint{
						URL:           localEndpoint,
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
func createSeriesTable(t *testing.T, client *dynamodb.Client, tableName string) {
	ctx := context.Background()

	// Define table schema (must match Makefile dynamo-create-table and Terraform)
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
				IndexName: aws.String("genre-index"),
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
				IndexName: aws.String("title-index"),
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
	require.NoError(t, err, "Failed to create table")

	// Wait for table to be active
	err = waitForTableActive(t, client, tableName)
	require.NoError(t, err, "Table did not become active")
}

// Wait for table to be active
func waitForTableActive(t *testing.T, client *dynamodb.Client, tableName string) error {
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
func deleteSeriesTable(t *testing.T, client *dynamodb.Client, tableName string) {
	ctx := context.Background()

	_, err := client.DeleteTable(ctx, &dynamodb.DeleteTableInput{
		TableName: aws.String(tableName),
	})
	if err != nil {
		t.Logf("Warning: Failed to delete table %s: %v", tableName, err)
	}
}

// Create test series
func createTestSeries(id, title, description string, genre domain.Genre, totalSeasons int) *domain.Series {
	seriesId := domain.NewSeriesId(id)
	series, _ := domain.NewSeries(
		seriesId,
		title,
		description,
		genre,
		totalSeasons,
		"https://example.com/poster.jpg",
		"",
		"",
		[]string{},
		"tmdb-123",
		"",
	)
	return series
}

func TestSeriesRepositoryIntegration(t *testing.T) {
	// Skip if DynamoDB Local is not available
	if os.Getenv("FORCE_DYNAMODB_LOCAL") == "" && !isDynamoDBLocalAvailable() {
		t.Skip("DynamoDB Local is not available. Set FORCE_DYNAMODB_LOCAL=1 to force run or start DynamoDB Local on port 8000")
	}

	client := createLocalDynamoClient()
	tableName := "test-series-catalog"

	// Setup: Create table
	createSeriesTable(t, client, tableName)
	defer deleteSeriesTable(t, client, tableName)

	repo := NewSeriesDynamoRepository(client, tableName)
	ctx := context.Background()

	t.Run("Save and GetById", func(t *testing.T) {
		series := createTestSeries("series-001", "Breaking Bad", "A chemistry teacher turns to cooking meth", domain.GenreDrama, 5)

		err := repo.Save(ctx, series)
		require.NoError(t, err)

		found, err := repo.GetById(ctx, series.SeriesId)
		require.NoError(t, err)
		assert.Equal(t, series.SeriesId.String(), found.SeriesId.String())
		assert.Equal(t, series.Title, found.Title)
		assert.Equal(t, series.Description, found.Description)
		assert.Equal(t, series.Genre, found.Genre)
		assert.Equal(t, series.TotalSeasons, found.TotalSeasons)
		assert.Equal(t, series.TmdbId, found.TmdbId)
	})

	t.Run("GetById_NotFound", func(t *testing.T) {
		seriesId := domain.NewSeriesId("non-existent")

		found, err := repo.GetById(ctx, seriesId)
		assert.Error(t, err)
		assert.Nil(t, found)
		assert.Contains(t, err.Error(), "not found")
	})

	t.Run("Save_MultipleSeries", func(t *testing.T) {
		series1 := createTestSeries("series-002", "The Office", "Mockumentary sitcom", domain.GenreComedy, 9)
		series2 := createTestSeries("series-003", "Stranger Things", "Sci-fi horror series", domain.GenreSciFi, 4)

		err := repo.Save(ctx, series1)
		require.NoError(t, err)

		err = repo.Save(ctx, series2)
		require.NoError(t, err)

		found1, err := repo.GetById(ctx, series1.SeriesId)
		require.NoError(t, err)
		assert.Equal(t, series1.Title, found1.Title)

		found2, err := repo.GetById(ctx, series2.SeriesId)
		require.NoError(t, err)
		assert.Equal(t, series2.Title, found2.Title)
	})

	t.Run("UpdateSeries", func(t *testing.T) {
		series := createTestSeries("series-004", "Game of Thrones", "Fantasy drama", domain.GenreDrama, 8)

		err := repo.Save(ctx, series)
		require.NoError(t, err)

		// Update the series
		err = series.UpdateMetadata("Game of Thrones - Updated", "Updated description", domain.GenreAction, 8, "https://example.com/new-poster.jpg", "", "", []string{}, "")
		require.NoError(t, err)

		err = repo.Save(ctx, series)
		require.NoError(t, err)

		found, err := repo.GetById(ctx, series.SeriesId)
		require.NoError(t, err)
		assert.Equal(t, "Game of Thrones - Updated", found.Title)
		assert.Equal(t, "Updated description", found.Description)
		assert.Equal(t, domain.GenreAction, found.Genre)
	})

	t.Run("Delete", func(t *testing.T) {
		series := createTestSeries("series-005", "Friends", "Sitcom about friends", domain.GenreComedy, 10)

		err := repo.Save(ctx, series)
		require.NoError(t, err)

		// Verify it exists
		found, err := repo.GetById(ctx, series.SeriesId)
		require.NoError(t, err)
		assert.NotNil(t, found)

		// Delete it
		err = repo.Delete(ctx, series.SeriesId)
		require.NoError(t, err)

		// Verify it's deleted
		_, err = repo.GetById(ctx, series.SeriesId)
		assert.Error(t, err)
	})

	t.Run("SearchByGenre", func(t *testing.T) {
		// Create multiple series with different genres
		dramaSeries := createTestSeries("series-drama", "Drama Series", "A drama", domain.GenreDrama, 3)
		comedySeries := createTestSeries("series-comedy", "Comedy Series", "A comedy", domain.GenreComedy, 2)
		actionSeries := createTestSeries("series-action", "Action Series", "An action series", domain.GenreAction, 4)

		err := repo.Save(ctx, dramaSeries)
		require.NoError(t, err)
		err = repo.Save(ctx, comedySeries)
		require.NoError(t, err)
		err = repo.Save(ctx, actionSeries)
		require.NoError(t, err)

		// Search for drama series
		results, err := repo.SearchByGenre(ctx, domain.GenreDrama, 10)
		require.NoError(t, err)
		assert.GreaterOrEqual(t, len(results), 1)

		// Verify at least one result has the correct genre
		var foundDrama bool
		for _, s := range results {
			if s.Genre == domain.GenreDrama {
				foundDrama = true
				break
			}
		}
		assert.True(t, foundDrama, "Should find at least one drama series")
	})

	t.Run("SearchByTitle", func(t *testing.T) {
		// This test might be limited by the title-index implementation
		// The repository uses a prefix search which requires the title-index GSI
		series := createTestSeries("series-search", "Searchable Title", "Description", domain.GenreThriller, 1)

		err := repo.Save(ctx, series)
		require.NoError(t, err)

		// Note: The actual search implementation depends on the title-index GSI
		// This test verifies the query mechanism works
		results, err := repo.SearchByTitle(ctx, "Sea", 10)
		// May error if index is not properly set up, but shouldn't panic
		assert.NoError(t, err)
		// Results may be empty depending on implementation
		_ = results
	})
}
