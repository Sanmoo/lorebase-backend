package infrastructure

import (
	"context"
	"errors"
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

func TestSummaryDynamoRepository_GetSummariesEmptyInputReturnsEmpty(t *testing.T) {
	repo := NewSummaryDynamoRepository(new(MockDynamoDBClient), "table")
	got, err := repo.GetSummaries(context.Background(), nil)
	require.NoError(t, err)
	assert.Empty(t, got)
}

func TestSummaryDynamoRepository_GetSummariesSkipsMissing(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewSummaryDynamoRepository(mc, "table")
	now := time.Unix(100, 123).UTC()
	mc.On("BatchGetItem", mock.Anything, mock.MatchedBy(func(in *dynamodb.BatchGetItemInput) bool {
		return len(in.RequestItems["table"].Keys) == 2
	})).Return(&dynamodb.BatchGetItemOutput{Responses: map[string][]map[string]types.AttributeValue{
		"table": {{
			"userId":     &types.AttributeValueMemberS{Value: "u1"},
			"computedAt": &types.AttributeValueMemberS{Value: formatSummaryTime(now)},
			"updatedAt":  &types.AttributeValueMemberS{Value: formatSummaryTime(now)},
		}},
	}}, nil).Once()
	got, err := repo.GetSummaries(context.Background(), []valueobject.UserId{valueobject.NewUserId("u1"), valueobject.NewUserId("u2")})
	require.NoError(t, err)
	assert.Contains(t, got, "u1")
	assert.NotContains(t, got, "u2")
	mc.AssertExpectations(t)
}

func TestSummaryDynamoRepository_GetSummariesRetriesUnprocessedKeys(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewSummaryDynamoRepository(mc, "table")
	now := time.Unix(100, 0).UTC()
	key := summaryKey(valueobject.NewUserId("u1"))
	mc.On("BatchGetItem", mock.Anything, mock.MatchedBy(func(in *dynamodb.BatchGetItemInput) bool {
		return len(in.RequestItems["table"].Keys) == 1
	})).Return(&dynamodb.BatchGetItemOutput{UnprocessedKeys: map[string]types.KeysAndAttributes{
		"table": {Keys: []map[string]types.AttributeValue{key}},
	}}, nil).Once()
	mc.On("BatchGetItem", mock.Anything, mock.MatchedBy(func(in *dynamodb.BatchGetItemInput) bool {
		return len(in.RequestItems["table"].Keys) == 1
	})).Return(&dynamodb.BatchGetItemOutput{Responses: map[string][]map[string]types.AttributeValue{
		"table": {{"userId": &types.AttributeValueMemberS{Value: "u1"}, "computedAt": &types.AttributeValueMemberS{Value: formatSummaryTime(now)}, "updatedAt": &types.AttributeValueMemberS{Value: formatSummaryTime(now)}}},
	}}, nil).Once()

	got, err := repo.GetSummaries(context.Background(), []valueobject.UserId{valueobject.NewUserId("u1")})
	require.NoError(t, err)
	assert.Contains(t, got, "u1")
	mc.AssertExpectations(t)
}

func TestSummaryDynamoRepository_GetSummariesReturnsErrorAfterUnprocessedRetries(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewSummaryDynamoRepository(mc, "table")
	key := summaryKey(valueobject.NewUserId("u1"))
	mc.On("BatchGetItem", mock.Anything, mock.Anything).Return(&dynamodb.BatchGetItemOutput{UnprocessedKeys: map[string]types.KeysAndAttributes{
		"table": {Keys: []map[string]types.AttributeValue{key}},
	}}, nil).Times(4)

	got, err := repo.GetSummaries(context.Background(), []valueobject.UserId{valueobject.NewUserId("u1")})
	require.Error(t, err)
	assert.Nil(t, got)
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

func TestSummaryDynamoRepository_SaveComputedSummaryDirtyChangedSentinel(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewSummaryDynamoRepository(mc, "table")
	now := time.Unix(100, 0).UTC()
	dirty := now.Add(-time.Minute)
	mc.On("PutItem", mock.Anything, mock.Anything).Return(nil, &types.ConditionalCheckFailedException{}).Once()

	err := repo.SaveComputedSummary(context.Background(), &ports.PersistedSummary{UserId: valueobject.NewUserId("u1"), ComputedAt: now, UpdatedAt: now}, &dirty)

	require.ErrorIs(t, err, ports.ErrSummaryDirtySinceChanged)
	mc.AssertExpectations(t)
}

func TestSummaryDynamoRepository_ClearRecomputeLock(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewSummaryDynamoRepository(mc, "table")
	dirty := time.Unix(100, 0).UTC()
	mc.On("UpdateItem", mock.Anything, mock.MatchedBy(func(in *dynamodb.UpdateItemInput) bool {
		return *in.UpdateExpression == "REMOVE recomputeInFlightUntil" &&
			*in.ConditionExpression == "dirtySince = :observedDirtySince" &&
			in.ExpressionAttributeValues[":observedDirtySince"].(*types.AttributeValueMemberS).Value == formatSummaryTime(dirty)
	})).Return(&dynamodb.UpdateItemOutput{}, nil).Once()

	require.NoError(t, repo.ClearRecomputeLock(context.Background(), valueobject.NewUserId("u1"), &dirty))
	mc.AssertExpectations(t)
}

func TestSummaryDynamoRepository_ClearRecomputeLockConditionalChangedIsNil(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewSummaryDynamoRepository(mc, "table")
	dirty := time.Unix(100, 0).UTC()
	mc.On("UpdateItem", mock.Anything, mock.Anything).Return(nil, &types.ConditionalCheckFailedException{}).Once()
	require.NoError(t, repo.ClearRecomputeLock(context.Background(), valueobject.NewUserId("u1"), &dirty))
	mc.AssertExpectations(t)
}

func TestSummaryDynamoRepository_ClearRecomputeLockReturnsErrors(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewSummaryDynamoRepository(mc, "table")
	errBoom := errors.New("boom")
	mc.On("UpdateItem", mock.Anything, mock.Anything).Return(nil, errBoom).Once()
	require.ErrorIs(t, repo.ClearRecomputeLock(context.Background(), valueobject.NewUserId("u1"), nil), errBoom)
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

func TestSummaryRecordRoundTripWithOptionalTimesAndZeroTime(t *testing.T) {
	zero := time.Time{}
	now := time.Unix(100, 123).UTC()
	after := now.Add(time.Second)
	lock := now.Add(2 * time.Second)
	s := &ports.PersistedSummary{UserId: valueobject.NewUserId("u1"), Genres: map[string]int{"g": 1}, TotalTracked: 1, ComputedAt: zero, DirtySince: &now, RecomputeAfter: &after, RecomputeInFlightUntil: &lock, UpdatedAt: now}
	rec := recordFromPersisted(s)
	assert.Empty(t, rec.ComputedAt)
	assert.Equal(t, formatSummaryTime(now), rec.DirtySince)
	got, err := rec.toPersisted()
	require.NoError(t, err)
	assert.True(t, got.ComputedAt.IsZero())
	require.NotNil(t, got.DirtySince)
	assert.Equal(t, now, *got.DirtySince)
	require.NotNil(t, got.RecomputeAfter)
	assert.Equal(t, after, *got.RecomputeAfter)
	require.NotNil(t, got.RecomputeInFlightUntil)
	assert.Equal(t, lock, *got.RecomputeInFlightUntil)
	assert.Empty(t, formatSummaryTime(time.Time{}))
	ptr, err := parseSummaryTimePtr("")
	require.NoError(t, err)
	assert.Nil(t, ptr)
}

func TestSummaryRecordToPersistedInvalidOptionalTimes(t *testing.T) {
	base := summaryRecord{UserId: "u1", ComputedAt: formatSummaryTime(time.Unix(1, 0).UTC()), UpdatedAt: formatSummaryTime(time.Unix(2, 0).UTC())}
	for name, mutate := range map[string]func(*summaryRecord){
		"dirtySince":             func(r *summaryRecord) { r.DirtySince = "bad" },
		"recomputeAfter":         func(r *summaryRecord) { r.RecomputeAfter = "bad" },
		"recomputeInFlightUntil": func(r *summaryRecord) { r.RecomputeInFlightUntil = "bad" },
		"updatedAt":              func(r *summaryRecord) { r.UpdatedAt = "bad" },
	} {
		t.Run(name, func(t *testing.T) {
			rec := base
			mutate(&rec)
			got, err := rec.toPersisted()
			require.Error(t, err)
			assert.Nil(t, got)
		})
	}
}

func TestSummaryDynamoRepository_GetSummaryReturnsClientAndUnmarshalErrors(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewSummaryDynamoRepository(mc, "table")
	mc.On("GetItem", mock.Anything, mock.Anything).Return(nil, assert.AnError).Once()
	got, err := repo.GetSummary(context.Background(), valueobject.NewUserId("u1"))
	require.ErrorIs(t, err, assert.AnError)
	assert.Nil(t, got)
	mc.On("GetItem", mock.Anything, mock.Anything).Return(&dynamodb.GetItemOutput{Item: map[string]types.AttributeValue{"totalTracked": &types.AttributeValueMemberS{Value: "not-a-number"}}}, nil).Once()
	got, err = repo.GetSummary(context.Background(), valueobject.NewUserId("u1"))
	require.Error(t, err)
	assert.Nil(t, got)
	mc.AssertExpectations(t)
}

func TestSummaryDynamoRepository_GetSummariesReturnsUnmarshalAndPersistedErrors(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewSummaryDynamoRepository(mc, "table")
	mc.On("BatchGetItem", mock.Anything, mock.Anything).Return(&dynamodb.BatchGetItemOutput{Responses: map[string][]map[string]types.AttributeValue{
		"table": {{"totalTracked": &types.AttributeValueMemberS{Value: "not-a-number"}}},
	}}, nil).Once()
	got, err := repo.GetSummaries(context.Background(), []valueobject.UserId{valueobject.NewUserId("u1")})
	require.Error(t, err)
	assert.Nil(t, got)

	mc.On("BatchGetItem", mock.Anything, mock.Anything).Return(&dynamodb.BatchGetItemOutput{Responses: map[string][]map[string]types.AttributeValue{
		"table": {{"userId": &types.AttributeValueMemberS{Value: "u1"}, "computedAt": &types.AttributeValueMemberS{Value: "not-a-time"}}},
	}}, nil).Once()
	got, err = repo.GetSummaries(context.Background(), []valueobject.UserId{valueobject.NewUserId("u1")})
	require.Error(t, err)
	assert.Nil(t, got)
	mc.AssertExpectations(t)
}

func TestSummaryDynamoRepository_GetSummariesReturnsError(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewSummaryDynamoRepository(mc, "table")
	mc.On("BatchGetItem", mock.Anything, mock.Anything).Return(nil, assert.AnError).Once()
	got, err := repo.GetSummaries(context.Background(), []valueobject.UserId{valueobject.NewUserId("u1")})
	require.ErrorIs(t, err, assert.AnError)
	assert.Nil(t, got)
	mc.AssertExpectations(t)
}

func TestSummaryDynamoRepository_SaveComputedSummaryReturnsMarshalError(t *testing.T) {
	expectedErr := errors.New("marshal summary")
	original := marshalSummaryRecord
	marshalSummaryRecord = func(any) (map[string]types.AttributeValue, error) {
		return nil, expectedErr
	}
	t.Cleanup(func() { marshalSummaryRecord = original })

	repo := NewSummaryDynamoRepository(new(MockDynamoDBClient), "table")
	err := repo.SaveComputedSummary(context.Background(), &ports.PersistedSummary{UserId: valueobject.NewUserId("u1")}, nil)
	require.ErrorIs(t, err, expectedErr)
}

func TestSummaryDynamoRepository_SaveComputedSummaryReturnsPutError(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewSummaryDynamoRepository(mc, "table")
	mc.On("PutItem", mock.Anything, mock.Anything).Return(nil, assert.AnError).Once()
	err := repo.SaveComputedSummary(context.Background(), &ports.PersistedSummary{UserId: valueobject.NewUserId("u1")}, nil)
	require.ErrorIs(t, err, assert.AnError)
	mc.AssertExpectations(t)
}

func TestSummaryDynamoRepository_MarkDirtyReturnsNonConditionalErrors(t *testing.T) {
	now := time.Unix(100, 0).UTC()
	after := now.Add(time.Second)
	for name, setup := range map[string]func(*MockDynamoDBClient){
		"first": func(mc *MockDynamoDBClient) {
			mc.On("UpdateItem", mock.Anything, mock.Anything).Return(nil, assert.AnError).Once()
		},
		"second": func(mc *MockDynamoDBClient) {
			mc.On("UpdateItem", mock.Anything, mock.Anything).Return(nil, &types.ConditionalCheckFailedException{}).Once()
			mc.On("UpdateItem", mock.Anything, mock.Anything).Return(nil, assert.AnError).Once()
		},
		"third": func(mc *MockDynamoDBClient) {
			mc.On("UpdateItem", mock.Anything, mock.Anything).Return(nil, &types.ConditionalCheckFailedException{}).Twice()
			mc.On("UpdateItem", mock.Anything, mock.Anything).Return(nil, assert.AnError).Once()
		},
	} {
		t.Run(name, func(t *testing.T) {
			mc := new(MockDynamoDBClient)
			setup(mc)
			repo := NewSummaryDynamoRepository(mc, "table")
			require.ErrorIs(t, repo.MarkDirty(context.Background(), valueobject.NewUserId("u1"), now, after), assert.AnError)
			mc.AssertExpectations(t)
		})
	}
}

func TestSummaryDynamoRepository_TryAcquireLockReturnsErrors(t *testing.T) {
	now := time.Unix(100, 0).UTC()
	lockUntil := now.Add(time.Minute)
	for name, output := range map[string]*dynamodb.UpdateItemOutput{
		"unmarshal": {Attributes: map[string]types.AttributeValue{"totalTracked": &types.AttributeValueMemberS{Value: "bad"}}},
		"persisted": {Attributes: map[string]types.AttributeValue{"userId": &types.AttributeValueMemberS{Value: "u1"}, "computedAt": &types.AttributeValueMemberS{Value: "bad"}}},
	} {
		t.Run(name, func(t *testing.T) {
			mc := new(MockDynamoDBClient)
			repo := NewSummaryDynamoRepository(mc, "table")
			mc.On("UpdateItem", mock.Anything, mock.Anything).Return(output, nil).Once()
			acquired, summary, err := repo.TryAcquireRecomputeLock(context.Background(), valueobject.NewUserId("u1"), now, lockUntil)
			require.Error(t, err)
			assert.False(t, acquired)
			assert.Nil(t, summary)
			mc.AssertExpectations(t)
		})
	}
	mc := new(MockDynamoDBClient)
	repo := NewSummaryDynamoRepository(mc, "table")
	mc.On("UpdateItem", mock.Anything, mock.Anything).Return(nil, assert.AnError).Once()
	acquired, summary, err := repo.TryAcquireRecomputeLock(context.Background(), valueobject.NewUserId("u1"), now, lockUntil)
	require.ErrorIs(t, err, assert.AnError)
	assert.False(t, acquired)
	assert.Nil(t, summary)
	mc.AssertExpectations(t)
}

func TestSummaryDynamoRepository_MarkDirtyCreatesWhenNoDirtySince(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewSummaryDynamoRepository(mc, "table")
	now := time.Unix(100, 0).UTC()
	after := now.Add(time.Second)
	mc.On("UpdateItem", mock.Anything, mock.MatchedBy(func(in *dynamodb.UpdateItemInput) bool {
		return *in.ConditionExpression == "attribute_not_exists(dirtySince)"
	})).Return(&dynamodb.UpdateItemOutput{}, nil).Once()
	require.NoError(t, repo.MarkDirty(context.Background(), valueobject.NewUserId("u1"), now, after))
	mc.AssertExpectations(t)
}
