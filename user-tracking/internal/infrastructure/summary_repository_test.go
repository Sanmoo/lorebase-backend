package infrastructure

import (
	"context"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/ports"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestSummaryDynamoRepository_SaveAndGetSummary(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewSummaryDynamoRepository(mc, "table")
	now := time.Unix(100, 0).UTC()
	summary := &ports.PersistedSummary{UserId: valueobject.NewUserId("u1"), Genres: map[string]int{"Action": 2}, RecentMedia: []ports.MediaSummary{{MediaId: "m1", MediaType: "series", Title: "One"}}, TotalTracked: 1, ComputedAt: now, UpdatedAt: now}
	mc.On("PutItem", mock.Anything, mock.MatchedBy(func(in *dynamodb.PutItemInput) bool {
		_, hasDirty := in.Item["dirtySince"]
		_, hasRecomputeAfter := in.Item["recomputeAfter"]
		_, hasLock := in.Item["recomputeInFlightUntil"]
		return *in.TableName == "table" && in.Item["PK"].(*types.AttributeValueMemberS).Value == "USER#u1" && in.Item["SK"].(*types.AttributeValueMemberS).Value == "SUMMARY" && !hasDirty && !hasRecomputeAfter && !hasLock
	})).Return(&dynamodb.PutItemOutput{}, nil).Once()
	require.NoError(t, repo.SaveComputedSummary(context.Background(), summary, nil))

	mc.On("GetItem", mock.Anything, mock.Anything).Return(&dynamodb.GetItemOutput{Item: map[string]types.AttributeValue{
		"PK": &types.AttributeValueMemberS{Value: "USER#u1"}, "SK": &types.AttributeValueMemberS{Value: "SUMMARY"}, "userId": &types.AttributeValueMemberS{Value: "u1"},
		"genres":       &types.AttributeValueMemberM{Value: map[string]types.AttributeValue{"Action": &types.AttributeValueMemberN{Value: "2"}}},
		"recentMedia":  &types.AttributeValueMemberL{Value: []types.AttributeValue{&types.AttributeValueMemberM{Value: map[string]types.AttributeValue{"mediaId": &types.AttributeValueMemberS{Value: "m1"}, "mediaType": &types.AttributeValueMemberS{Value: "series"}, "title": &types.AttributeValueMemberS{Value: "One"}}}}},
		"totalTracked": &types.AttributeValueMemberN{Value: "1"}, "computedAt": &types.AttributeValueMemberS{Value: formatSummaryTime(now)}, "updatedAt": &types.AttributeValueMemberS{Value: formatSummaryTime(now)},
	}}, nil).Once()
	got, err := repo.GetSummary(context.Background(), valueobject.NewUserId("u1"))
	require.NoError(t, err)
	assert.Equal(t, 1, got.TotalTracked)
	assert.Equal(t, 2, got.Genres["Action"])
	mc.AssertExpectations(t)
}

func TestSummaryDynamoRepository_GetSummaryMissingReturnsNil(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewSummaryDynamoRepository(mc, "table")
	mc.On("GetItem", mock.Anything, mock.MatchedBy(func(in *dynamodb.GetItemInput) bool {
		return in.Key["PK"].(*types.AttributeValueMemberS).Value == "USER#missing" && in.Key["SK"].(*types.AttributeValueMemberS).Value == "SUMMARY"
	})).Return(&dynamodb.GetItemOutput{}, nil).Once()
	got, err := repo.GetSummary(context.Background(), valueobject.NewUserId("missing"))
	require.NoError(t, err)
	assert.Nil(t, got)
	mc.AssertExpectations(t)
}

func TestSummaryDynamoRepository_GetSummaryAcceptsRFC3339NanoWithoutFractionalSeconds(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewSummaryDynamoRepository(mc, "table")
	now := time.Unix(100, 0).UTC()
	mc.On("GetItem", mock.Anything, mock.Anything).Return(&dynamodb.GetItemOutput{Item: map[string]types.AttributeValue{
		"userId":     &types.AttributeValueMemberS{Value: "u1"},
		"computedAt": &types.AttributeValueMemberS{Value: now.Format(time.RFC3339Nano)},
		"updatedAt":  &types.AttributeValueMemberS{Value: now.Format(time.RFC3339Nano)},
	}}, nil).Once()
	got, err := repo.GetSummary(context.Background(), valueobject.NewUserId("u1"))
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, now, got.ComputedAt)
	assert.Equal(t, now, got.UpdatedAt)
	mc.AssertExpectations(t)
}

func TestSummaryDynamoRepository_GetSummaryInvalidComputedAtReturnsError(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewSummaryDynamoRepository(mc, "table")
	mc.On("GetItem", mock.Anything, mock.Anything).Return(&dynamodb.GetItemOutput{Item: map[string]types.AttributeValue{
		"userId":     &types.AttributeValueMemberS{Value: "u1"},
		"computedAt": &types.AttributeValueMemberS{Value: "not-a-time"},
	}}, nil).Once()
	got, err := repo.GetSummary(context.Background(), valueobject.NewUserId("u1"))
	require.Error(t, err)
	assert.Nil(t, got)
	mc.AssertExpectations(t)
}

func TestSummaryDynamoRepository_GetSummariesSkipsMissing(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewSummaryDynamoRepository(mc, "table")
	now := time.Unix(100, 123).UTC()
	mc.On("GetItem", mock.Anything, mock.Anything).Return(&dynamodb.GetItemOutput{Item: map[string]types.AttributeValue{
		"userId":     &types.AttributeValueMemberS{Value: "u1"},
		"computedAt": &types.AttributeValueMemberS{Value: formatSummaryTime(now)},
		"updatedAt":  &types.AttributeValueMemberS{Value: formatSummaryTime(now)},
	}}, nil).Once()
	mc.On("GetItem", mock.Anything, mock.Anything).Return(&dynamodb.GetItemOutput{}, nil).Once()
	got, err := repo.GetSummaries(context.Background(), []valueobject.UserId{valueobject.NewUserId("u1"), valueobject.NewUserId("u2")})
	require.NoError(t, err)
	assert.Contains(t, got, "u1")
	assert.NotContains(t, got, "u2")
	mc.AssertExpectations(t)
}

func TestSummaryDynamoRepository_SaveComputedSummaryConditionsOnObservedDirtySince(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewSummaryDynamoRepository(mc, "table")
	now := time.Unix(100, 0).UTC()
	dirty := now.Add(-time.Minute)
	mc.On("PutItem", mock.Anything, mock.MatchedBy(func(in *dynamodb.PutItemInput) bool {
		return *in.ConditionExpression == "dirtySince = :observedDirtySince" && in.ExpressionAttributeValues[":observedDirtySince"].(*types.AttributeValueMemberS).Value == formatSummaryTime(dirty)
	})).Return(&dynamodb.PutItemOutput{}, nil).Once()
	require.NoError(t, repo.SaveComputedSummary(context.Background(), &ports.PersistedSummary{UserId: valueobject.NewUserId("u1"), ComputedAt: now, UpdatedAt: now}, &dirty))
	mc.AssertExpectations(t)
}

func TestSummaryDynamoRepository_MarkDirtyPreservesDirtySince(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewSummaryDynamoRepository(mc, "table")
	now := time.Unix(100, 0).UTC()
	after := now.Add(30 * time.Second)
	mc.On("UpdateItem", mock.Anything, mock.MatchedBy(func(in *dynamodb.UpdateItemInput) bool {
		return *in.ConditionExpression == "attribute_not_exists(dirtySince)" && in.ExpressionAttributeValues[":dirtySince"].(*types.AttributeValueMemberS).Value == formatSummaryTime(now)
	})).Return(nil, &types.ConditionalCheckFailedException{}).Once()
	mc.On("UpdateItem", mock.Anything, mock.MatchedBy(func(in *dynamodb.UpdateItemInput) bool {
		return *in.ConditionExpression == "attribute_exists(dirtySince) AND attribute_exists(recomputeInFlightUntil)"
	})).Return(nil, &types.ConditionalCheckFailedException{}).Once()
	mc.On("UpdateItem", mock.Anything, mock.MatchedBy(func(in *dynamodb.UpdateItemInput) bool {
		return *in.ConditionExpression == "attribute_exists(dirtySince)" && in.ExpressionAttributeValues[":recomputeAfter"].(*types.AttributeValueMemberS).Value == formatSummaryTime(after)
	})).Return(&dynamodb.UpdateItemOutput{}, nil).Once()
	require.NoError(t, repo.MarkDirty(context.Background(), valueobject.NewUserId("u1"), now, after))
	mc.AssertExpectations(t)
}

func TestSummaryDynamoRepository_MarkDirtyRetriesCreateWhenDirtySinceClearedDuringFallbacks(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewSummaryDynamoRepository(mc, "table")
	now := time.Unix(100, 0).UTC()
	after := now.Add(30 * time.Second)
	mc.On("UpdateItem", mock.Anything, mock.MatchedBy(func(in *dynamodb.UpdateItemInput) bool {
		return *in.ConditionExpression == "attribute_not_exists(dirtySince)"
	})).Return(nil, &types.ConditionalCheckFailedException{}).Once()
	mc.On("UpdateItem", mock.Anything, mock.MatchedBy(func(in *dynamodb.UpdateItemInput) bool {
		return *in.ConditionExpression == "attribute_exists(dirtySince) AND attribute_exists(recomputeInFlightUntil)"
	})).Return(nil, &types.ConditionalCheckFailedException{}).Once()
	mc.On("UpdateItem", mock.Anything, mock.MatchedBy(func(in *dynamodb.UpdateItemInput) bool {
		return *in.ConditionExpression == "attribute_exists(dirtySince)"
	})).Return(nil, &types.ConditionalCheckFailedException{}).Once()
	mc.On("UpdateItem", mock.Anything, mock.MatchedBy(func(in *dynamodb.UpdateItemInput) bool {
		return *in.ConditionExpression == "attribute_not_exists(dirtySince)" &&
			*in.UpdateExpression == "SET userId = :userId, dirtySince = :dirtySince, recomputeAfter = :recomputeAfter, updatedAt = :updatedAt" &&
			in.ExpressionAttributeValues[":dirtySince"].(*types.AttributeValueMemberS).Value == formatSummaryTime(now) &&
			in.ExpressionAttributeValues[":recomputeAfter"].(*types.AttributeValueMemberS).Value == formatSummaryTime(after)
	})).Return(&dynamodb.UpdateItemOutput{}, nil).Once()
	require.NoError(t, repo.MarkDirty(context.Background(), valueobject.NewUserId("u1"), now, after))
	mc.AssertExpectations(t)
}

func TestSummaryDynamoRepository_MarkDirtyRefreshesDirtySinceWhenRecomputeInFlight(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewSummaryDynamoRepository(mc, "table")
	now := time.Unix(100, 1).UTC()
	after := now.Add(30 * time.Second)
	mc.On("UpdateItem", mock.Anything, mock.MatchedBy(func(in *dynamodb.UpdateItemInput) bool {
		return *in.ConditionExpression == "attribute_not_exists(dirtySince)"
	})).Return(nil, &types.ConditionalCheckFailedException{}).Once()
	mc.On("UpdateItem", mock.Anything, mock.MatchedBy(func(in *dynamodb.UpdateItemInput) bool {
		_, hasNow := in.ExpressionAttributeValues[":now"]
		return *in.ConditionExpression == "attribute_exists(dirtySince) AND attribute_exists(recomputeInFlightUntil)" &&
			*in.UpdateExpression == "SET userId = :userId, dirtySince = :dirtySince, recomputeAfter = :recomputeAfter, updatedAt = :updatedAt" &&
			in.ExpressionAttributeValues[":dirtySince"].(*types.AttributeValueMemberS).Value == formatSummaryTime(now) &&
			!hasNow &&
			in.ExpressionAttributeValues[":recomputeAfter"].(*types.AttributeValueMemberS).Value == formatSummaryTime(after)
	})).Return(&dynamodb.UpdateItemOutput{}, nil).Once()
	require.NoError(t, repo.MarkDirty(context.Background(), valueobject.NewUserId("u1"), now, after))
	mc.AssertExpectations(t)
}

func TestSummaryDynamoRepository_TryAcquireLock(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewSummaryDynamoRepository(mc, "table")
	now := time.Unix(100, 0).UTC()
	lockUntil := now.Add(2 * time.Minute)
	mc.On("UpdateItem", mock.Anything, mock.MatchedBy(func(in *dynamodb.UpdateItemInput) bool {
		return in.ReturnValues == types.ReturnValueAllNew && in.ExpressionAttributeValues[":lockUntil"].(*types.AttributeValueMemberS).Value == formatSummaryTime(lockUntil)
	})).Return(&dynamodb.UpdateItemOutput{Attributes: map[string]types.AttributeValue{"userId": &types.AttributeValueMemberS{Value: "u1"}, "dirtySince": &types.AttributeValueMemberS{Value: formatSummaryTime(now)}}}, nil).Once()
	acquired, summary, err := repo.TryAcquireRecomputeLock(context.Background(), valueobject.NewUserId("u1"), now, lockUntil)
	require.NoError(t, err)
	assert.True(t, acquired)
	assert.Equal(t, "u1", summary.UserId.String())
	mc.AssertExpectations(t)
}

func TestSummaryDynamoRepository_TryAcquireLockConditionalFailure(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewSummaryDynamoRepository(mc, "table")
	mc.On("UpdateItem", mock.Anything, mock.Anything).Return(nil, &types.ConditionalCheckFailedException{}).Once()
	acquired, summary, err := repo.TryAcquireRecomputeLock(context.Background(), valueobject.NewUserId("u1"), time.Unix(100, 0).UTC(), time.Unix(200, 0).UTC())
	require.NoError(t, err)
	assert.False(t, acquired)
	assert.Nil(t, summary)
	mc.AssertExpectations(t)
}
