package infrastructure

import (
	"context"
	"reflect"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/lorebase/lorebase-backend/shared/pkg/errors"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func statusCursorScope(userId string, status domain.TrackingStatus, mediaType *valueobject.MediaType) trackingCursorScope {
	scope := trackingCursorScope{
		userId:        userId,
		status:        string(status),
		keyAttributes: []string{"PK", "SK", "GSI2PK", "GSI2SK"},
	}
	if mediaType != nil {
		scope.mediaType = mediaType.String()
	}
	return scope
}

func tableCursorKey(userId, mediaId, status, mediaType string) map[string]types.AttributeValue {
	return map[string]types.AttributeValue{
		"PK":     &types.AttributeValueMemberS{Value: "USER#" + userId},
		"SK":     &types.AttributeValueMemberS{Value: "TRACKING#" + mediaId},
		"GSI2PK": &types.AttributeValueMemberS{Value: "STATUS#" + status},
		"GSI2SK": &types.AttributeValueMemberS{Value: "MEDIA_TYPE#" + mediaType + "#USER#" + userId + "#MEDIA#" + mediaId},
	}
}

func mustEncodeCursor(t *testing.T, scope trackingCursorScope, key map[string]types.AttributeValue) string {
	t.Helper()
	token, err := encodeTrackingCursor(scope, key)
	require.NoError(t, err)
	require.NotEmpty(t, token)
	return token
}

func TestTrackingRepo_ListByUser_ResumesFromCursor(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")

	scope := trackingCursorScope{userId: "u1", keyAttributes: []string{"PK", "SK"}}
	key := map[string]types.AttributeValue{
		"PK": &types.AttributeValueMemberS{Value: "USER#u1"},
		"SK": &types.AttributeValueMemberS{Value: "TRACKING#s5"},
	}

	mc.On("Query", mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
		return in.IndexName == nil && reflect.DeepEqual(in.ExclusiveStartKey, key)
	})).Return(&dynamodb.QueryOutput{
		Items: []map[string]types.AttributeValue{newDDBItem("u1", "s6", "WATCHING")},
	}, nil).Once()

	page, err := repo.ListByUser(context.Background(), valueobject.NewUserId("u1"), "", nil, 10, mustEncodeCursor(t, scope, key))
	require.NoError(t, err)
	require.Len(t, page.Items, 1)
	assert.Equal(t, "s6", page.Items[0].MediaId.String())
	assert.Empty(t, page.NextCursor)
	mc.AssertExpectations(t)
}

func TestTrackingRepo_ListByUser_WithStatus_ResumesFromCursor(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")

	scope := statusCursorScope("u1", domain.TrackingStatusWatching, nil)
	key := tableCursorKey("u1", "s5", "WATCHING", "SERIES")

	mc.On("Query", mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
		return in.IndexName != nil && *in.IndexName == "status-index" && reflect.DeepEqual(in.ExclusiveStartKey, key)
	})).Return(&dynamodb.QueryOutput{
		Items: []map[string]types.AttributeValue{newDDBItemWithType("u1", "s6", "WATCHING", "SERIES")},
	}, nil).Once()

	page, err := repo.ListByUser(context.Background(), valueobject.NewUserId("u1"), domain.TrackingStatusWatching, nil, 10, mustEncodeCursor(t, scope, key))
	require.NoError(t, err)
	require.Len(t, page.Items, 1)
	assert.Equal(t, "s6", page.Items[0].MediaId.String())
	assert.Empty(t, page.NextCursor)
	mc.AssertExpectations(t)
}

// Regression guard for the media type filter loop: the token must come from the
// query the collection stopped at, not the first one, otherwise the next page
// re-reads the same window and pagination never advances.
func TestTrackingRepo_ListByUser_WithMediaType_ReturnsCursorFromLastQueryExecuted(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")
	mt := valueobject.MediaTypeMovie

	firstKey := map[string]types.AttributeValue{
		"PK": &types.AttributeValueMemberS{Value: "USER#u1"},
		"SK": &types.AttributeValueMemberS{Value: "TRACKING#s2"},
	}
	lastKey := map[string]types.AttributeValue{
		"PK": &types.AttributeValueMemberS{Value: "USER#u1"},
		"SK": &types.AttributeValueMemberS{Value: "TRACKING#s4"},
	}

	// First query: nothing matches the media type filter, so the collection keeps
	// going from its continuation key.
	mc.On("Query", mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
		return in.IndexName == nil && in.FilterExpression != nil && in.ExclusiveStartKey == nil
	})).Return(&dynamodb.QueryOutput{
		Items: []map[string]types.AttributeValue{
			newDDBItemWithType("u1", "s1", "WATCHING", "SERIES"),
			newDDBItemWithType("u1", "s2", "WATCHING", "SERIES"),
		},
		LastEvaluatedKey: firstKey,
	}, nil).Once()

	mc.On("Query", mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
		return in.IndexName == nil && in.FilterExpression != nil && reflect.DeepEqual(in.ExclusiveStartKey, firstKey)
	})).Return(&dynamodb.QueryOutput{
		Items: []map[string]types.AttributeValue{
			newDDBItemWithType("u1", "m1", "COMPLETED", "MOVIE"),
		},
		LastEvaluatedKey: lastKey,
	}, nil).Once()

	page, err := repo.ListByUser(context.Background(), valueobject.NewUserId("u1"), "", &mt, 1, "")
	require.NoError(t, err)
	require.Len(t, page.Items, 1)
	assert.Equal(t, "m1", page.Items[0].MediaId.String())

	scope := trackingCursorScope{userId: "u1", mediaType: "MOVIE", keyAttributes: []string{"PK", "SK"}}
	resumed, err := decodeTrackingCursor(page.NextCursor, scope)
	require.NoError(t, err)
	assert.Equal(t, lastKey, resumed)
	mc.AssertExpectations(t)
}

func TestTrackingRepo_ListByUser_InvalidCursor(t *testing.T) {
	for name, status := range map[string]domain.TrackingStatus{
		"whole list":  "",
		"status list": domain.TrackingStatusWatching,
	} {
		t.Run(name, func(t *testing.T) {
			mc := new(MockDynamoDBClient)
			repo := NewTrackingDynamoRepository(mc, "t")

			page, err := repo.ListByUser(context.Background(), valueobject.NewUserId("u1"), status, nil, 10, "not-a-token")

			require.Error(t, err)
			assert.Nil(t, page)
			var domainErr *errors.DomainError
			require.ErrorAs(t, err, &domainErr)
			assert.Equal(t, "VALIDATION_ERROR", domainErr.Code)
			mc.AssertNotCalled(t, "Query", mock.Anything, mock.Anything)
		})
	}
}

func TestTrackingRepo_ListByUser_CursorFromAnotherOrderingIsRejected(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")
	mt := valueobject.MediaTypeSeries

	// A token minted for the status index cannot be replayed on the table query.
	statusScope := statusCursorScope("u1", domain.TrackingStatusCompleted, &mt)
	token := mustEncodeCursor(t, statusScope, tableCursorKey("u1", "s1", "COMPLETED", "SERIES"))

	page, err := repo.ListByUser(context.Background(), valueobject.NewUserId("u1"), "", &mt, 10, token)

	require.Error(t, err)
	assert.Nil(t, page)
	mc.AssertNotCalled(t, "Query", mock.Anything, mock.Anything)
}

func TestTrackingRepo_ListByUser_ExhaustedListHasNoCursor(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")

	mc.On("Query", mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
		return in.IndexName == nil
	})).Return(&dynamodb.QueryOutput{
		Items:            []map[string]types.AttributeValue{newDDBItem("u1", "s1", "WATCHING")},
		LastEvaluatedKey: map[string]types.AttributeValue{},
	}, nil).Once()

	page, err := repo.ListByUser(context.Background(), valueobject.NewUserId("u1"), "", nil, 10, "")
	require.NoError(t, err)
	require.Len(t, page.Items, 1)
	assert.Empty(t, page.NextCursor)
}

func ratingCursorScope(userId string, status domain.TrackingStatus, mediaType valueobject.MediaType) trackingCursorScope {
	return trackingCursorScope{
		userId:        userId,
		status:        string(status),
		mediaType:     mediaType.String(),
		sortBy:        "rating",
		keyAttributes: []string{"PK", "SK", "GSI4PK", "GSI4SK"},
	}
}

func ratingCursorKey(userId, mediaId, status, mediaType, bucket string) map[string]types.AttributeValue {
	return map[string]types.AttributeValue{
		"PK":     &types.AttributeValueMemberS{Value: "USER#" + userId},
		"SK":     &types.AttributeValueMemberS{Value: "TRACKING#" + mediaId},
		"GSI4PK": &types.AttributeValueMemberS{Value: "STATUS#" + status},
		"GSI4SK": &types.AttributeValueMemberS{Value: "MEDIA_TYPE#" + mediaType + "#USER#" + userId + "#RATING#" + bucket + "#MEDIA#" + mediaId},
	}
}

func TestTrackingRepo_ListByUserRating_ResumesFromCursorAndEmitsNext(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")

	scope := ratingCursorScope("u", domain.TrackingStatusCompleted, valueobject.MediaTypeSeries)
	startKey := ratingCursorKey("u", "a", "COMPLETED", "SERIES", "02")
	nextKey := ratingCursorKey("u", "b", "COMPLETED", "SERIES", "04")

	mc.On("Query", mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
		return in.IndexName != nil && *in.IndexName == "rating-index" && reflect.DeepEqual(in.ExclusiveStartKey, startKey)
	})).Return(&dynamodb.QueryOutput{
		Items:            []map[string]types.AttributeValue{newDDBItem("u", "b", "COMPLETED")},
		LastEvaluatedKey: nextKey,
	}, nil).Once()

	page, err := repo.ListByUserRating(context.Background(), valueobject.NewUserId("u"), domain.TrackingStatusCompleted, valueobject.MediaTypeSeries, 3, mustEncodeCursor(t, scope, startKey))
	require.NoError(t, err)
	require.Len(t, page.Items, 1)
	assert.Equal(t, "b", page.Items[0].MediaId.String())

	resumed, err := decodeTrackingCursor(page.NextCursor, scope)
	require.NoError(t, err)
	assert.Equal(t, nextKey, resumed)
	mc.AssertExpectations(t)
}

func TestTrackingRepo_ListByUserRating_InvalidCursor(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")

	page, err := repo.ListByUserRating(context.Background(), valueobject.NewUserId("u"), domain.TrackingStatusCompleted, valueobject.MediaTypeSeries, 3, "not-a-token")

	require.Error(t, err)
	assert.Nil(t, page)
	var domainErr *errors.DomainError
	require.ErrorAs(t, err, &domainErr)
	assert.Equal(t, "VALIDATION_ERROR", domainErr.Code)
	mc.AssertNotCalled(t, "Query", mock.Anything, mock.Anything)
}

func TestTrackingRepo_ListByUserRating_DefaultsLimit(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")

	mc.On("Query", mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
		return in.IndexName != nil && *in.IndexName == "rating-index" && in.Limit != nil && *in.Limit == 20
	})).Return(&dynamodb.QueryOutput{}, nil).Once()

	page, err := repo.ListByUserRating(context.Background(), valueobject.NewUserId("u"), domain.TrackingStatusCompleted, valueobject.MediaTypeSeries, 0, "")
	require.NoError(t, err)
	assert.Empty(t, page.Items)
	assert.Empty(t, page.NextCursor)
	mc.AssertExpectations(t)
}

func TestTrackingRepo_ListByUserRating_ReportsQueryError(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")

	mc.On("Query", mock.Anything, mock.Anything).Return(nil, assert.AnError)

	page, err := repo.ListByUserRating(context.Background(), valueobject.NewUserId("u"), domain.TrackingStatusCompleted, valueobject.MediaTypeSeries, 3, "")
	require.Error(t, err)
	assert.Nil(t, page)
}

func TestTrackingRepo_ListByUserRating_EncodeError(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")

	mc.On("Query", mock.Anything, mock.Anything).Return(&dynamodb.QueryOutput{
		Items: []map[string]types.AttributeValue{newDDBItem("u", "a", "COMPLETED")},
		LastEvaluatedKey: map[string]types.AttributeValue{
			"GSI4PK": &types.AttributeValueMemberS{Value: "STATUS#COMPLETED"},
		},
	}, nil).Once()

	previous := marshalTrackingCursorJSON
	marshalTrackingCursorJSON = func(any) ([]byte, error) { return nil, assert.AnError }
	defer func() { marshalTrackingCursorJSON = previous }()

	page, err := repo.ListByUserRating(context.Background(), valueobject.NewUserId("u"), domain.TrackingStatusCompleted, valueobject.MediaTypeSeries, 3, "")
	require.Error(t, err)
	assert.Nil(t, page)
}

func TestTrackingRepo_ListByUser_EncodeError(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")

	mc.On("Query", mock.Anything, mock.Anything).Return(&dynamodb.QueryOutput{
		Items: []map[string]types.AttributeValue{newDDBItem("u1", "s1", "WATCHING")},
		LastEvaluatedKey: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: "USER#u1"},
			"SK": &types.AttributeValueMemberS{Value: "TRACKING#s1"},
		},
	}, nil).Once()

	previous := marshalTrackingCursorJSON
	marshalTrackingCursorJSON = func(any) ([]byte, error) { return nil, assert.AnError }
	defer func() { marshalTrackingCursorJSON = previous }()

	page, err := repo.ListByUser(context.Background(), valueobject.NewUserId("u1"), "", nil, 1, "")
	require.Error(t, err)
	assert.Nil(t, page)
}
