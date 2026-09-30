package infrastructure

import (
	"context"
	"encoding/base64"
	stderrors "errors"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/lorebase/lorebase-backend/shared/pkg/errors"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/aggregate"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/entity"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/event"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func newDDBItem(userId, mediaId, status string) map[string]types.AttributeValue {
	now := time.Now().UTC().Format(time.RFC3339)
	return map[string]types.AttributeValue{
		"PK":          &types.AttributeValueMemberS{Value: "USER#" + userId},
		"SK":          &types.AttributeValueMemberS{Value: "TRACKING#" + mediaId},
		"GSI1PK":      &types.AttributeValueMemberS{Value: "MEDIA#" + mediaId},
		"GSI1SK":      &types.AttributeValueMemberS{Value: "USER#" + userId},
		"GSI2PK":      &types.AttributeValueMemberS{Value: "STATUS#" + status},
		"GSI2SK":      &types.AttributeValueMemberS{Value: "MEDIA_TYPE#SERIES#USER#" + userId + "#MEDIA#" + mediaId},
		"trackingId":  &types.AttributeValueMemberS{Value: "track-" + mediaId},
		"userId":      &types.AttributeValueMemberS{Value: userId},
		"mediaId":     &types.AttributeValueMemberS{Value: mediaId},
		"mediaType":   &types.AttributeValueMemberS{Value: "SERIES"},
		"status":      &types.AttributeValueMemberS{Value: status},
		"addedAt":     &types.AttributeValueMemberS{Value: now},
		"lastUpdated": &types.AttributeValueMemberS{Value: now},
	}
}

func newDDBItemWithType(userId, mediaId, status, mediaType string) map[string]types.AttributeValue {
	now := time.Now().UTC().Format(time.RFC3339)
	return map[string]types.AttributeValue{
		"PK":          &types.AttributeValueMemberS{Value: "USER#" + userId},
		"SK":          &types.AttributeValueMemberS{Value: "TRACKING#" + mediaId},
		"GSI1PK":      &types.AttributeValueMemberS{Value: "MEDIA#" + mediaId},
		"GSI1SK":      &types.AttributeValueMemberS{Value: "USER#" + userId},
		"GSI2PK":      &types.AttributeValueMemberS{Value: "STATUS#" + status},
		"GSI2SK":      &types.AttributeValueMemberS{Value: "MEDIA_TYPE#" + mediaType + "#USER#" + userId + "#MEDIA#" + mediaId},
		"trackingId":  &types.AttributeValueMemberS{Value: "track-" + mediaId},
		"userId":      &types.AttributeValueMemberS{Value: userId},
		"mediaId":     &types.AttributeValueMemberS{Value: mediaId},
		"mediaType":   &types.AttributeValueMemberS{Value: mediaType},
		"status":      &types.AttributeValueMemberS{Value: status},
		"addedAt":     &types.AttributeValueMemberS{Value: now},
		"lastUpdated": &types.AttributeValueMemberS{Value: now},
	}
}

func TestNewTrackingDynamoRepository(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")
	assert.NotNil(t, repo)
}

func TestTrackingRepo_GetByUserAndMedia_Success(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")

	mc.On("GetItem", mock.Anything, mock.Anything).
		Return(&dynamodb.GetItemOutput{Item: newDDBItem("u1", "s1", "WANT_TO_WATCH")}, nil)

	tr, err := repo.GetByUserAndMedia(context.Background(), valueobject.NewUserId("u1"), valueobject.NewMediaId("s1"), valueobject.MediaTypeSeries)
	require.NoError(t, err)
	assert.Equal(t, "u1", tr.UserId.String())
	assert.Equal(t, "s1", tr.MediaId.String())
	assert.Equal(t, domain.TrackingStatusWantToWatch, tr.Status)
}

func TestTrackingRepo_GetByUserAndMedia_NotFound(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")

	mc.On("GetItem", mock.Anything, mock.Anything).
		Return(&dynamodb.GetItemOutput{Item: nil}, nil)

	_, err := repo.GetByUserAndMedia(context.Background(), valueobject.NewUserId("u1"), valueobject.NewMediaId("x"), valueobject.MediaTypeSeries)
	assert.True(t, errors.IsNotFound(err))
}

func TestTrackingRepo_GetByUserAndMedia_Error(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")

	mc.On("GetItem", mock.Anything, mock.Anything).Return(nil, assert.AnError)

	_, err := repo.GetByUserAndMedia(context.Background(), valueobject.NewUserId("u1"), valueobject.NewMediaId("s1"), valueobject.MediaTypeSeries)
	assert.Error(t, err)
}

func TestTrackingRepo_GetById_Success(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")

	mc.On("Scan", mock.Anything, mock.Anything).
		Return(&dynamodb.ScanOutput{Items: []map[string]types.AttributeValue{newDDBItem("u1", "s1", "WATCHING")}}, nil)

	tr, err := repo.GetById(context.Background(), valueobject.NewTrackingId("track-s1"))
	require.NoError(t, err)
	assert.Equal(t, "track-s1", tr.TrackingId.String())
}

func TestTrackingRepo_GetById_NotFound(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")

	mc.On("Scan", mock.Anything, mock.Anything).
		Return(&dynamodb.ScanOutput{Items: []map[string]types.AttributeValue{}}, nil)

	_, err := repo.GetById(context.Background(), valueobject.NewTrackingId("x"))
	assert.True(t, errors.IsNotFound(err))
}

func TestTrackingRepo_GetById_Error(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")

	mc.On("Scan", mock.Anything, mock.Anything).Return(nil, assert.AnError)

	_, err := repo.GetById(context.Background(), valueobject.NewTrackingId("x"))
	assert.Error(t, err)
}

func TestTrackingRepo_ListByUser_NoStatus(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")

	mc.On("Query", mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
		return in.IndexName == nil
	})).Return(&dynamodb.QueryOutput{Items: []map[string]types.AttributeValue{newDDBItem("u1", "s1", "WATCHING")}}, nil)

	page, err := repo.ListByUser(context.Background(), valueobject.NewUserId("u1"), "", nil, 10, "")
	require.NoError(t, err)
	assert.Len(t, page.Items, 1)
}

func TestTrackingRepo_ListByUser_WithStatus(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")

	mc.On("Query", mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
		return in.IndexName != nil && *in.IndexName == "status-index"
	})).Return(&dynamodb.QueryOutput{
		Items:            []map[string]types.AttributeValue{newDDBItem("u1", "s1", "WATCHING")},
		LastEvaluatedKey: map[string]types.AttributeValue{},
	}, nil).Once()

	page, err := repo.ListByUser(context.Background(), valueobject.NewUserId("u1"), domain.TrackingStatusWatching, nil, 10, "")
	require.NoError(t, err)
	assert.Len(t, page.Items, 1)
	mc.AssertExpectations(t)
}

func TestTrackingRepo_ListByUser_WithStatusWithoutMediaType_PaginatesPastEmptyFilteredPage(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")

	lastKey := map[string]types.AttributeValue{
		"GSI2PK": &types.AttributeValueMemberS{Value: "STATUS#WATCHING"},
		"GSI2SK": &types.AttributeValueMemberS{Value: "MEDIA_TYPE#SERIES#USER#other#MEDIA#s1"},
	}

	mc.On("Query", mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
		return in.IndexName != nil && *in.IndexName == "status-index" &&
			in.FilterExpression != nil && in.ExclusiveStartKey == nil
	})).Return(&dynamodb.QueryOutput{
		Items:            []map[string]types.AttributeValue{},
		LastEvaluatedKey: lastKey,
	}, nil).Once()

	mc.On("Query", mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
		return in.IndexName != nil && *in.IndexName == "status-index" &&
			in.FilterExpression != nil && reflect.DeepEqual(in.ExclusiveStartKey, lastKey)
	})).Return(&dynamodb.QueryOutput{
		Items: []map[string]types.AttributeValue{newDDBItem("u1", "s2", "WATCHING")},
	}, nil).Once()

	page, err := repo.ListByUser(context.Background(), valueobject.NewUserId("u1"), domain.TrackingStatusWatching, nil, 2, "")
	require.NoError(t, err)
	require.Len(t, page.Items, 1)
	assert.Equal(t, "s2", page.Items[0].MediaId.String())
	mc.AssertExpectations(t)
}

func TestTrackingRepo_ListByUser_WithStatusAndMediaType(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")

	mt := valueobject.MediaTypeSeries
	mc.On("Query", mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
		return in.IndexName != nil && *in.IndexName == "status-index" && in.FilterExpression == nil
	})).Return(&dynamodb.QueryOutput{Items: []map[string]types.AttributeValue{newDDBItem("u1", "s1", "WATCHING")}}, nil).Once()

	page, err := repo.ListByUser(context.Background(), valueobject.NewUserId("u1"), domain.TrackingStatusWatching, &mt, 10, "")
	require.NoError(t, err)
	assert.Len(t, page.Items, 1)
	mc.AssertExpectations(t)
}

func TestTrackingRepo_ListByUser_WithStatusAndMediaType_PaginatesWithLastEvaluatedKey(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")
	mt := valueobject.MediaTypeSeries

	lastKey := map[string]types.AttributeValue{
		"GSI2PK": &types.AttributeValueMemberS{Value: "STATUS#COMPLETED"},
		"GSI2SK": &types.AttributeValueMemberS{Value: "MEDIA_TYPE#SERIES#USER#u1#MEDIA#s1"},
	}

	mc.On("Query", mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
		return in.IndexName != nil && *in.IndexName == "status-index" && in.ExclusiveStartKey == nil
	})).Return(&dynamodb.QueryOutput{
		Items: []map[string]types.AttributeValue{
			newDDBItemWithType("u1", "s1", "COMPLETED", "SERIES"),
		},
		LastEvaluatedKey: lastKey,
	}, nil).Once()

	mc.On("Query", mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
		return in.IndexName != nil && *in.IndexName == "status-index" && in.ExclusiveStartKey != nil && reflect.DeepEqual(in.ExclusiveStartKey, lastKey)
	})).Return(&dynamodb.QueryOutput{
		Items: []map[string]types.AttributeValue{
			newDDBItemWithType("u1", "s2", "COMPLETED", "SERIES"),
		},
	}, nil).Once()

	page, err := repo.ListByUser(context.Background(), valueobject.NewUserId("u1"), domain.TrackingStatusCompleted, &mt, 10, "")
	require.NoError(t, err)
	require.Len(t, page.Items, 2)
	assert.Equal(t, "s1", page.Items[0].MediaId.String())
	assert.Equal(t, "s2", page.Items[1].MediaId.String())
	mc.AssertExpectations(t)
}

func TestTrackingRepo_ListByUser_WithStatus_SkipsUnmarshalErrors(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")

	mc.On("Query", mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
		return in.IndexName != nil && *in.IndexName == "status-index" && in.FilterExpression != nil
	})).Return(&dynamodb.QueryOutput{Items: []map[string]types.AttributeValue{
		{"trackingId": &types.AttributeValueMemberBOOL{Value: true}},
		newDDBItemWithType("u1", "s1", "WATCHING", "SERIES"),
	}}, nil).Once()

	page, err := repo.ListByUser(context.Background(), valueobject.NewUserId("u1"), domain.TrackingStatusWatching, nil, 10, "")
	require.NoError(t, err)
	require.Len(t, page.Items, 1)
	assert.Equal(t, "s1", page.Items[0].MediaId.String())
	mc.AssertExpectations(t)
}

func TestTrackingRepo_ListByUser_WithStatus_StopsAtLimitWithinPage(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")

	mc.On("Query", mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
		return in.IndexName != nil && *in.IndexName == "status-index"
	})).Return(&dynamodb.QueryOutput{Items: []map[string]types.AttributeValue{
		newDDBItemWithType("u1", "s1", "WATCHING", "SERIES"),
		newDDBItemWithType("u1", "s2", "WATCHING", "SERIES"),
	}}, nil).Once()

	page, err := repo.ListByUser(context.Background(), valueobject.NewUserId("u1"), domain.TrackingStatusWatching, nil, 1, "")
	require.NoError(t, err)
	require.Len(t, page.Items, 1)
	assert.Equal(t, "s1", page.Items[0].MediaId.String())
	mc.AssertExpectations(t)
}

func TestTrackingRepo_ListByUser_Error(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")

	mc.On("Query", mock.Anything, mock.Anything).Return(nil, assert.AnError)

	_, err := repo.ListByUser(context.Background(), valueobject.NewUserId("u1"), "", nil, 10, "")
	assert.Error(t, err)
}

func TestTrackingRepo_ListByUser_NoStatus_WithMediaType_PaginatesWithLastEvaluatedKey(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")

	mt := valueobject.MediaTypeMovie

	// First query: returns 2 SERIES items (won't match MOVIE filter) + LastEvaluatedKey
	lastKey := map[string]types.AttributeValue{
		"PK": &types.AttributeValueMemberS{Value: "USER#u1"},
		"SK": &types.AttributeValueMemberS{Value: "TRACKING#s2"},
	}
	mc.On("Query", mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
		return in.IndexName == nil && in.FilterExpression != nil && in.ExclusiveStartKey == nil
	})).Return(&dynamodb.QueryOutput{
		Items: []map[string]types.AttributeValue{
			newDDBItemWithType("u1", "s1", "WATCHING", "SERIES"),
			newDDBItemWithType("u1", "s2", "COMPLETED", "SERIES"),
		},
		LastEvaluatedKey: lastKey,
	}, nil).Once()

	// Second query: returns 1 MOVIE item (matches filter)
	mc.On("Query", mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
		return in.IndexName == nil && in.FilterExpression != nil && in.ExclusiveStartKey != nil
	})).Return(&dynamodb.QueryOutput{
		Items: []map[string]types.AttributeValue{
			newDDBItemWithType("u1", "m1", "COMPLETED", "MOVIE"),
		},
	}, nil).Once()

	page, err := repo.ListByUser(context.Background(), valueobject.NewUserId("u1"), "", &mt, 3, "")
	require.NoError(t, err)
	assert.Len(t, page.Items, 1)
	assert.Equal(t, "m1", page.Items[0].MediaId.String())
	assert.Equal(t, valueobject.MediaTypeMovie, page.Items[0].MediaType)
	mc.AssertExpectations(t)
}

func TestTrackingRepo_ListByUser_NoStatus_WithMediaType_StopsOnEmptyLastEvaluatedKey(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")

	mt := valueobject.MediaTypeMovie
	mc.On("Query", mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
		return in.IndexName == nil && in.FilterExpression != nil && in.ExclusiveStartKey == nil
	})).Return(&dynamodb.QueryOutput{
		Items: []map[string]types.AttributeValue{
			newDDBItemWithType("u1", "m1", "COMPLETED", "MOVIE"),
		},
		LastEvaluatedKey: map[string]types.AttributeValue{},
	}, nil).Once()

	page, err := repo.ListByUser(context.Background(), valueobject.NewUserId("u1"), "", &mt, 10, "")
	require.NoError(t, err)
	require.Len(t, page.Items, 1)
	assert.Equal(t, "m1", page.Items[0].MediaId.String())
	assert.Equal(t, valueobject.MediaTypeMovie, page.Items[0].MediaType)
	mc.AssertExpectations(t)
}

func TestTrackingRepo_ListByStatus_Success(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")

	mc.On("Query", mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
		return in.IndexName != nil && *in.IndexName == "status-index"
	})).Return(&dynamodb.QueryOutput{Items: []map[string]types.AttributeValue{newDDBItem("u1", "s1", "COMPLETED")}}, nil)

	r, err := repo.ListByStatus(context.Background(), domain.TrackingStatusCompleted, 10)
	require.NoError(t, err)
	assert.Len(t, r, 1)
}

func TestTrackingRepo_ListByStatus_InvalidStatus(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")

	_, err := repo.ListByStatus(context.Background(), domain.TrackingStatus("INVALID"), 10)
	assert.Error(t, err)
}

func TestTrackingRepo_ListByStatus_Error(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")

	mc.On("Query", mock.Anything, mock.Anything).Return(nil, assert.AnError)

	_, err := repo.ListByStatus(context.Background(), domain.TrackingStatusCompleted, 10)
	assert.Error(t, err)
}

func TestTrackingRepo_Save_Success(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")

	tr := entity.NewTrackedMedia(valueobject.NewTrackingId("t-1"), valueobject.NewUserId("u1"), valueobject.NewMediaId("s1"), valueobject.MediaTypeSeries, domain.TrackingStatusWantToWatch)
	agg := aggregate.NewUserMediaTracking(valueobject.NewUserId("u1"))
	agg.AddTracking(*tr)

	// Expect the canonical write and the legacy-key cleanup (no domain events from AddTracking).
	mc.On("TransactWriteItems", mock.Anything, mock.MatchedBy(func(in *dynamodb.TransactWriteItemsInput) bool {
		return len(in.TransactItems) == 2
	})).Return(&dynamodb.TransactWriteItemsOutput{}, nil)

	assert.NoError(t, repo.Save(context.Background(), agg))
}

func TestTrackingRepo_Save_Error(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")

	tr := entity.NewTrackedMedia(valueobject.NewTrackingId("t-1"), valueobject.NewUserId("u1"), valueobject.NewMediaId("s1"), valueobject.MediaTypeSeries, domain.TrackingStatusWantToWatch)
	agg := aggregate.NewUserMediaTracking(valueobject.NewUserId("u1"))
	agg.AddTracking(*tr)

	mc.On("TransactWriteItems", mock.Anything, mock.Anything).Return(nil, assert.AnError)

	assert.Error(t, repo.Save(context.Background(), agg))
}

func TestTrackingRepo_Save_RemovesLegacyRecordWhenWritingMediaTypeAwareKey(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")

	tr := entity.NewTrackedMedia(valueobject.NewTrackingId("t-1"), valueobject.NewUserId("u1"), valueobject.NewMediaId("s1"), valueobject.MediaTypeSeries, domain.TrackingStatusWantToWatch)
	agg := aggregate.NewUserMediaTracking(valueobject.NewUserId("u1"))
	agg.AddTracking(*tr)

	mc.On("TransactWriteItems", mock.Anything, mock.MatchedBy(func(in *dynamodb.TransactWriteItemsInput) bool {
		if len(in.TransactItems) != 2 {
			return false
		}
		var hasCanonicalPut, hasLegacyDelete bool
		for _, item := range in.TransactItems {
			if item.Put != nil {
				pk := item.Put.Item["PK"].(*types.AttributeValueMemberS).Value
				sk := item.Put.Item["SK"].(*types.AttributeValueMemberS).Value
				hasCanonicalPut = pk == "USER#u1" && sk == "TRACKING#SERIES#s1"
			}
			if item.Delete != nil {
				pk := item.Delete.Key["PK"].(*types.AttributeValueMemberS).Value
				sk := item.Delete.Key["SK"].(*types.AttributeValueMemberS).Value
				hasLegacyDelete = pk == "USER#u1" && sk == "TRACKING#s1"
			}
		}
		return hasCanonicalPut && hasLegacyDelete
	})).Return(&dynamodb.TransactWriteItemsOutput{}, nil)

	require.NoError(t, repo.Save(context.Background(), agg))
	mc.AssertExpectations(t)
}

func TestTrackingRepo_Delete_Success(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")

	mc.On("Scan", mock.Anything, mock.Anything).
		Return(&dynamodb.ScanOutput{Items: []map[string]types.AttributeValue{newDDBItem("u1", "s1", "WATCHING")}}, nil)
	mc.On("TransactWriteItems", mock.Anything, mock.MatchedBy(func(in *dynamodb.TransactWriteItemsInput) bool {
		return len(in.TransactItems) == 2
	})).Return(&dynamodb.TransactWriteItemsOutput{}, nil)

	assert.NoError(t, repo.Delete(context.Background(), valueobject.NewTrackingId("track-s1")))
}

func TestTrackingRepo_Delete_RemovesMediaTypeAwareAndLegacySeriesKeys(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")

	mc.On("Scan", mock.Anything, mock.Anything).
		Return(&dynamodb.ScanOutput{Items: []map[string]types.AttributeValue{newDDBItem("u1", "s1", "WATCHING")}}, nil)
	mc.On("TransactWriteItems", mock.Anything, mock.MatchedBy(func(in *dynamodb.TransactWriteItemsInput) bool {
		if len(in.TransactItems) != 2 {
			return false
		}
		deleted := map[string]bool{}
		for _, item := range in.TransactItems {
			if item.Delete == nil {
				return false
			}
			pk := item.Delete.Key["PK"].(*types.AttributeValueMemberS).Value
			sk := item.Delete.Key["SK"].(*types.AttributeValueMemberS).Value
			deleted[pk+"|"+sk] = true
		}
		return deleted["USER#u1|TRACKING#SERIES#s1"] && deleted["USER#u1|TRACKING#s1"]
	})).Return(&dynamodb.TransactWriteItemsOutput{}, nil)

	err := repo.Delete(context.Background(), valueobject.NewTrackingId("track-s1"))
	require.NoError(t, err)
	mc.AssertExpectations(t)
}

func TestTrackingRepo_Delete_RemovesMediaTypeAwareAndLegacyGameKeys(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")

	mc.On("Scan", mock.Anything, mock.Anything).
		Return(&dynamodb.ScanOutput{Items: []map[string]types.AttributeValue{newDDBItemWithType("u1", "g1", "PLAYING", "GAME")}}, nil)
	mc.On("TransactWriteItems", mock.Anything, mock.MatchedBy(func(in *dynamodb.TransactWriteItemsInput) bool {
		if len(in.TransactItems) != 2 {
			return false
		}
		deleted := map[string]bool{}
		for _, item := range in.TransactItems {
			if item.Delete == nil {
				return false
			}
			pk := item.Delete.Key["PK"].(*types.AttributeValueMemberS).Value
			sk := item.Delete.Key["SK"].(*types.AttributeValueMemberS).Value
			deleted[pk+"|"+sk] = true
		}
		return deleted["USER#u1|TRACKING#GAME#g1"] && deleted["USER#u1|TRACKING#g1"]
	})).Return(&dynamodb.TransactWriteItemsOutput{}, nil)

	err := repo.Delete(context.Background(), valueobject.NewTrackingId("track-g1"))
	require.NoError(t, err)
	mc.AssertExpectations(t)
}

func TestTrackingRepo_Delete_NotFound(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")

	mc.On("Scan", mock.Anything, mock.Anything).
		Return(&dynamodb.ScanOutput{Items: []map[string]types.AttributeValue{}}, nil)

	err := repo.Delete(context.Background(), valueobject.NewTrackingId("x"))
	assert.Error(t, err)
}

func TestTrackingRepo_Delete_GetByIdError(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")

	mc.On("Scan", mock.Anything, mock.Anything).Return(nil, assert.AnError)

	assert.Error(t, repo.Delete(context.Background(), valueobject.NewTrackingId("x")))
}

func TestTrackingRepo_GetById_PrefersMediaTypeAwareRecordAcrossScanPages(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")
	legacy := newDDBItemWithType("u1", "s1", "WATCHING", "SERIES")
	canonical := newDDBItemWithType("u1", "s1", "COMPLETED", "SERIES")
	canonical["SK"] = &types.AttributeValueMemberS{Value: "TRACKING#SERIES#s1"}
	lastKey := map[string]types.AttributeValue{
		"PK": &types.AttributeValueMemberS{Value: "USER#u1"},
		"SK": &types.AttributeValueMemberS{Value: "TRACKING#s1"},
	}

	mc.On("Scan", mock.Anything, mock.MatchedBy(func(in *dynamodb.ScanInput) bool {
		return in.ExclusiveStartKey == nil
	})).Return(&dynamodb.ScanOutput{
		Items:            []map[string]types.AttributeValue{legacy},
		LastEvaluatedKey: lastKey,
	}, nil).Once()
	mc.On("Scan", mock.Anything, mock.MatchedBy(func(in *dynamodb.ScanInput) bool {
		return reflect.DeepEqual(in.ExclusiveStartKey, lastKey)
	})).Return(&dynamodb.ScanOutput{
		Items: []map[string]types.AttributeValue{canonical},
	}, nil).Once()

	tracking, err := repo.GetById(context.Background(), valueobject.NewTrackingId("track-s1"))

	require.NoError(t, err)
	assert.Equal(t, domain.TrackingStatusCompleted, tracking.Status)
	mc.AssertExpectations(t)
}

func TestTrackingRepo_Delete_RemovesAllDuplicatePhysicalRecords(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")
	legacy := newDDBItemWithType("u1", "s1", "WATCHING", "SERIES")
	canonical := newDDBItemWithType("u1", "s1", "COMPLETED", "SERIES")
	canonical["SK"] = &types.AttributeValueMemberS{Value: "TRACKING#SERIES#s1"}

	mc.On("Scan", mock.Anything, mock.Anything).
		Return(&dynamodb.ScanOutput{Items: []map[string]types.AttributeValue{legacy, canonical}}, nil)
	mc.On("TransactWriteItems", mock.Anything, mock.MatchedBy(func(in *dynamodb.TransactWriteItemsInput) bool {
		if len(in.TransactItems) != 2 {
			return false
		}
		deleted := map[string]bool{}
		for _, item := range in.TransactItems {
			if item.Delete == nil {
				return false
			}
			pk := item.Delete.Key["PK"].(*types.AttributeValueMemberS).Value
			sk := item.Delete.Key["SK"].(*types.AttributeValueMemberS).Value
			deleted[pk+"|"+sk] = true
		}
		return deleted["USER#u1|TRACKING#s1"] && deleted["USER#u1|TRACKING#SERIES#s1"]
	})).Return(&dynamodb.TransactWriteItemsOutput{}, nil)

	require.NoError(t, repo.Delete(context.Background(), valueobject.NewTrackingId("track-s1")))
	mc.AssertExpectations(t)
}

func TestTrackingRepo_ListByUser_LimitZero(t *testing.T) {
	for _, limit := range []int{0, -1} {
		t.Run(fmt.Sprintf("limit_%d", limit), func(t *testing.T) {
			mc := new(MockDynamoDBClient)
			repo := NewTrackingDynamoRepository(mc, "t")

			mc.On("Query", mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
				return in.IndexName == nil && in.Limit != nil && *in.Limit == 20
			})).Return(&dynamodb.QueryOutput{Items: []map[string]types.AttributeValue{}}, nil)

			_, err := repo.ListByUser(context.Background(), valueobject.NewUserId("u1"), "", nil, limit, "")
			assert.NoError(t, err)
			mc.AssertExpectations(t)
		})
	}
}

func TestTrackingRepo_GetById_UnmarshalError(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")

	mc.On("Scan", mock.Anything, mock.Anything).
		Return(&dynamodb.ScanOutput{
			Items: []map[string]types.AttributeValue{
				{"addedAt": &types.AttributeValueMemberS{Value: "invalid-time"}},
			},
		}, nil)

	_, err := repo.GetById(context.Background(), valueobject.NewTrackingId("x"))
	assert.Error(t, err)
}

func TestTrackingRepo_GetByUserAndMedia_UnmarshalError(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")

	mc.On("GetItem", mock.Anything, mock.Anything).
		Return(&dynamodb.GetItemOutput{
			Item: map[string]types.AttributeValue{
				"trackingId": &types.AttributeValueMemberS{Value: "t-1"},
				"addedAt":    &types.AttributeValueMemberS{Value: "invalid-time"},
			},
		}, nil)

	_, err := repo.GetByUserAndMedia(context.Background(), valueobject.NewUserId("u1"), valueobject.NewMediaId("s1"), valueobject.MediaTypeSeries)
	assert.Error(t, err)
}

func TestTrackingRepo_ListByUser_UnmarshalContinue(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")

	mc.On("Query", mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
		return in.IndexName == nil
	})).Return(&dynamodb.QueryOutput{
		Items: []map[string]types.AttributeValue{
			newDDBItem("u1", "s1", "WATCHING"),
			{"addedAt": &types.AttributeValueMemberS{Value: "invalid-time"}},
		},
	}, nil)

	page, err := repo.ListByUser(context.Background(), valueobject.NewUserId("u1"), "", nil, 10, "")
	require.NoError(t, err)
	assert.Len(t, page.Items, 1)
}

func TestTrackingRepo_ListByStatus_LimitZero(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")

	mc.On("Query", mock.Anything, mock.Anything).
		Return(&dynamodb.QueryOutput{Items: []map[string]types.AttributeValue{newDDBItem("u1", "s1", "COMPLETED")}}, nil)

	r, err := repo.ListByStatus(context.Background(), domain.TrackingStatusCompleted, 0)
	require.NoError(t, err)
	assert.Len(t, r, 1)
}

func TestTrackingRepo_CountByUserAndStatus_Success(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")

	mc.On("Query", mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
		return in.Select == types.SelectCount && in.IndexName != nil && *in.IndexName == "status-index"
	})).Return(&dynamodb.QueryOutput{
		Count: 5,
	}, nil)

	count, err := repo.CountByUserAndStatus(context.Background(), valueobject.NewUserId("u1"), domain.TrackingStatusWatching, nil)
	require.NoError(t, err)
	assert.Equal(t, 5, count)
}

func TestTrackingRepo_CountByUserAndStatus_WithMediaType(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")

	mt := valueobject.MediaTypeSeries
	mc.On("Query", mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
		return in.Select == types.SelectCount && in.IndexName != nil && *in.IndexName == "status-index" && in.FilterExpression == nil
	})).Return(&dynamodb.QueryOutput{
		Count: 3,
	}, nil)

	count, err := repo.CountByUserAndStatus(context.Background(), valueobject.NewUserId("u1"), domain.TrackingStatusWatching, &mt)
	require.NoError(t, err)
	assert.Equal(t, 3, count)
}

func TestTrackingRepo_CountByUserAndStatus_PaginatesCounts(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")
	mt := valueobject.MediaTypeSeries

	lastKey := map[string]types.AttributeValue{
		"GSI2PK": &types.AttributeValueMemberS{Value: "STATUS#COMPLETED"},
		"GSI2SK": &types.AttributeValueMemberS{Value: "MEDIA_TYPE#SERIES#USER#u1#MEDIA#s80"},
	}

	mc.On("Query", mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
		return in.IndexName != nil && *in.IndexName == "status-index" && in.Select == types.SelectCount && in.ExclusiveStartKey == nil
	})).Return(&dynamodb.QueryOutput{Count: 80, LastEvaluatedKey: lastKey}, nil).Once()

	mc.On("Query", mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
		return in.IndexName != nil && *in.IndexName == "status-index" && in.Select == types.SelectCount && reflect.DeepEqual(in.ExclusiveStartKey, lastKey)
	})).Return(&dynamodb.QueryOutput{Count: 20}, nil).Once()

	count, err := repo.CountByUserAndStatus(context.Background(), valueobject.NewUserId("u1"), domain.TrackingStatusCompleted, &mt)
	require.NoError(t, err)
	assert.Equal(t, 100, count)
	mc.AssertExpectations(t)
}

func TestTrackingRepo_CountByUserAndStatus_NoStatus(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")

	mc.On("Query", mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
		return in.Select == types.SelectCount && in.IndexName == nil
	})).Return(&dynamodb.QueryOutput{
		Count: 3,
	}, nil)

	count, err := repo.CountByUserAndStatus(context.Background(), valueobject.NewUserId("u1"), "", nil)
	require.NoError(t, err)
	assert.Equal(t, 3, count)
}

func TestTrackingRepo_CountByUserAndStatus_Error(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")

	mc.On("Query", mock.Anything, mock.Anything).Return(nil, assert.AnError)

	_, err := repo.CountByUserAndStatus(context.Background(), valueobject.NewUserId("u1"), domain.TrackingStatusWatching, nil)
	assert.Error(t, err)
}

func TestTrackingRepo_ListByStatus_UnmarshalContinue(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")

	mc.On("Query", mock.Anything, mock.Anything).
		Return(&dynamodb.QueryOutput{
			Items: []map[string]types.AttributeValue{
				newDDBItem("u1", "s1", "COMPLETED"),
				{"addedAt": &types.AttributeValueMemberS{Value: "invalid-time"}},
			},
		}, nil)

	r, err := repo.ListByStatus(context.Background(), domain.TrackingStatusCompleted, 10)
	require.NoError(t, err)
	assert.Len(t, r, 1)
}

func TestTrackingRepo_ListByUser_WithStatus_Error(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")

	mc.On("Query", mock.Anything, mock.Anything).Return(nil, assert.AnError)

	_, err := repo.ListByUser(context.Background(), valueobject.NewUserId("u1"), domain.TrackingStatusWatching, nil, 10, "")
	assert.Error(t, err)
}

func TestTrackingRepo_ListByUser_WithStatusAndMediaType_Error(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")

	mt := valueobject.MediaTypeSeries
	mc.On("Query", mock.Anything, mock.Anything).Return(nil, assert.AnError)

	_, err := repo.ListByUser(context.Background(), valueobject.NewUserId("u1"), domain.TrackingStatusWatching, &mt, 10, "")
	assert.Error(t, err)
}

func TestTrackingRepo_ListByUser_NoStatus_WithMediaType_Error(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")

	mt := valueobject.MediaTypeMovie
	mc.On("Query", mock.Anything, mock.Anything).Return(nil, assert.AnError)

	_, err := repo.ListByUser(context.Background(), valueobject.NewUserId("u1"), "", &mt, 10, "")
	assert.Error(t, err)
}

func TestTrackingRepo_CountByUserAndStatus_NoStatus_WithMediaType(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")

	mt := valueobject.MediaTypeMovie
	mc.On("Query", mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
		return in.Select == types.SelectCount && in.IndexName == nil && in.FilterExpression != nil
	})).Return(&dynamodb.QueryOutput{
		Count: 2,
	}, nil)

	count, err := repo.CountByUserAndStatus(context.Background(), valueobject.NewUserId("u1"), "", &mt)
	require.NoError(t, err)
	assert.Equal(t, 2, count)
}

func TestTrackingRepo_ListByUser_NoStatus_WithMediaType_ReachesLimitInLoop(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")

	mt := valueobject.MediaTypeMovie

	// Return enough matching items (≥ limit) from a single query so the inner loop
	// hits the `len(collected) >= limit` break.
	mc.On("Query", mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
		return in.IndexName == nil && in.FilterExpression != nil
	})).Return(&dynamodb.QueryOutput{
		Items: []map[string]types.AttributeValue{
			newDDBItemWithType("u1", "m1", "COMPLETED", "MOVIE"),
			newDDBItemWithType("u1", "m2", "WATCHING", "MOVIE"),
			newDDBItemWithType("u1", "m3", "WANT_TO_WATCH", "MOVIE"),
		},
	}, nil).Once()

	page, err := repo.ListByUser(context.Background(), valueobject.NewUserId("u1"), "", &mt, 2, "")
	require.NoError(t, err)
	assert.Len(t, page.Items, 2)
	mc.AssertExpectations(t)
}

func TestTrackingRepo_ListByUser_NoStatus_WithMediaType_UnmarshalErrorInLoop(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")

	mt := valueobject.MediaTypeMovie

	// First item fails unmarshal → continue; second item is valid.
	mc.On("Query", mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
		return in.IndexName == nil && in.FilterExpression != nil
	})).Return(&dynamodb.QueryOutput{
		Items: []map[string]types.AttributeValue{
			{"addedAt": &types.AttributeValueMemberS{Value: "invalid-time"}},
			newDDBItemWithType("u1", "m1", "COMPLETED", "MOVIE"),
		},
	}, nil).Once()

	page, err := repo.ListByUser(context.Background(), valueobject.NewUserId("u1"), "", &mt, 2, "")
	require.NoError(t, err)
	assert.Len(t, page.Items, 1)
	assert.Equal(t, "m1", page.Items[0].MediaId.String())
	mc.AssertExpectations(t)
}

func TestTrackingRepo_Save_EmptyTracking(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")

	agg := aggregate.NewUserMediaTracking(valueobject.NewUserId("u1"))
	// No tracking added — aggregate is empty

	err := repo.Save(context.Background(), agg)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "no tracked media to save")
}

func TestTrackingRepo_Save_WithDomainEvents(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")

	// Use StartTracking which produces a domain event via aggregate
	agg := aggregate.NewUserMediaTracking(valueobject.NewUserId("u1"))
	agg.StartTracking(
		valueobject.NewMediaId("s1"),
		valueobject.MediaTypeSeries,
		domain.TrackingStatusWatching,
		"Test Series",
	)
	// Verify domain events were produced
	require.Len(t, agg.DomainEvents(), 1)

	// Expect 1 tracking write, 1 legacy-key cleanup, and 1 outbox record.
	mc.On("TransactWriteItems", mock.Anything, mock.MatchedBy(func(in *dynamodb.TransactWriteItemsInput) bool {
		return len(in.TransactItems) == 3
	})).Return(&dynamodb.TransactWriteItemsOutput{}, nil)

	err := repo.Save(context.Background(), agg)
	assert.NoError(t, err)
	mc.AssertExpectations(t)
}

// mockDomainEvent implements event.DomainEvent but is not *event.TrackingActionCompleted
type mockDomainEvent struct{}

func (m mockDomainEvent) EventId() string       { return "mock-event-id" }
func (m mockDomainEvent) OccurredOn() time.Time { return time.Now().UTC() }

func TestTrackingRepo_toOutboxRecord_NonTrackingActionCompleted(t *testing.T) {
	repo := &TrackingDynamoRepository{}
	userId := valueobject.NewUserId("u1")

	result := repo.toOutboxRecord(userId, mockDomainEvent{})

	assert.Equal(t, "USER#u1", result.PK)
	assert.Contains(t, result.SK, "OUTBOX#")
	assert.Equal(t, "mock-event-id", result.EventId)
	assert.Equal(t, "UNKNOWN", result.EventType)
	assert.Equal(t, "u1", result.UserId)
}

func TestTrackingDynamoRepository_ListPublicByUser_AllStatuses(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")
	mc.On("Query", mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
		return in.IndexName != nil && *in.IndexName == "public-user-updated-index" && in.FilterExpression == nil && in.ScanIndexForward != nil && !*in.ScanIndexForward
	})).Return(&dynamodb.QueryOutput{Items: []map[string]types.AttributeValue{newDDBItem("u1", "s1", "WATCHING")}}, nil)
	out, err := repo.ListPublicByUser(context.Background(), valueobject.NewUserId("u1"), "", nil, 10, "")
	require.NoError(t, err)
	assert.Len(t, out.Items, 1)
	mc.AssertExpectations(t)
}

func TestTrackingDynamoRepository_ListPublicByUser_FiltersMediaType(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")
	mt := valueobject.MediaTypeMovie
	mc.On("Query", mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
		return in.FilterExpression != nil && *in.FilterExpression == "mediaType = :mediaType"
	})).Return(&dynamodb.QueryOutput{Items: []map[string]types.AttributeValue{newDDBItemWithType("u1", "m1", "COMPLETED", "MOVIE")}}, nil)
	out, err := repo.ListPublicByUser(context.Background(), valueobject.NewUserId("u1"), "", &mt, 10, "")
	require.NoError(t, err)
	assert.Equal(t, valueobject.MediaTypeMovie, out.Items[0].MediaType)
}

func TestTrackingDynamoRepository_ListPublicByUser_CursorPagination(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")
	last := map[string]types.AttributeValue{"GSI3PK": &types.AttributeValueMemberS{Value: "USER#u1"}, "GSI3SK": &types.AttributeValueMemberS{Value: "UPDATED#1"}}
	cursor, err := encodeCursor(last)
	require.NoError(t, err)
	mc.On("Query", mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
		return in.ExclusiveStartKey != nil && in.ExclusiveStartKey["GSI3SK"].(*types.AttributeValueMemberS).Value == "UPDATED#1"
	})).Return(&dynamodb.QueryOutput{Items: []map[string]types.AttributeValue{newDDBItem("u1", "s1", "WATCHING")}, LastEvaluatedKey: last}, nil)
	out, err := repo.ListPublicByUser(context.Background(), valueobject.NewUserId("u1"), "", nil, 1, cursor)
	require.NoError(t, err)
	assert.NotEmpty(t, out.NextCursor)
}

func TestTrackingDynamoRepository_ListPublicByUser_RejectsMalformedCursor(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")
	_, err := repo.ListPublicByUser(context.Background(), valueobject.NewUserId("u1"), "", nil, 10, "not-base64")
	assert.Error(t, err)
	mc.AssertNotCalled(t, "Query", mock.Anything, mock.Anything)
}

func TestTrackingDynamoRepository_ListPublicByUser_RejectsCrossUserCursor(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")
	cursor, err := encodeCursor(map[string]types.AttributeValue{
		"GSI3PK": &types.AttributeValueMemberS{Value: "USER#other"},
		"GSI3SK": &types.AttributeValueMemberS{Value: "UPDATED#1"},
	})
	require.NoError(t, err)
	_, err = repo.ListPublicByUser(context.Background(), valueobject.NewUserId("u1"), "", nil, 10, cursor)
	assert.Error(t, err)
	mc.AssertNotCalled(t, "Query", mock.Anything, mock.Anything)
}

func TestTrackingDynamoRepository_ListPublicByUser_ContinuesFilteredPagination(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")
	last := map[string]types.AttributeValue{"GSI3PK": &types.AttributeValueMemberS{Value: "USER#u1"}, "GSI3SK": &types.AttributeValueMemberS{Value: "UPDATED#1"}}
	mt := valueobject.MediaTypeMovie
	mc.On("Query", mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
		return in.ExclusiveStartKey == nil && in.Limit != nil && *in.Limit == 1
	})).Return(&dynamodb.QueryOutput{Items: nil, LastEvaluatedKey: last}, nil).Once()
	mc.On("Query", mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
		return in.ExclusiveStartKey != nil && in.ExclusiveStartKey["GSI3SK"].(*types.AttributeValueMemberS).Value == "UPDATED#1" && in.Limit != nil && *in.Limit == 1
	})).Return(&dynamodb.QueryOutput{Items: []map[string]types.AttributeValue{newDDBItemWithType("u1", "m1", "COMPLETED", "MOVIE")}}, nil).Once()
	out, err := repo.ListPublicByUser(context.Background(), valueobject.NewUserId("u1"), "", &mt, 1, "")
	require.NoError(t, err)
	assert.Len(t, out.Items, 1)
	assert.Empty(t, out.NextCursor)
	mc.AssertExpectations(t)
}

func TestTrackingDynamoRepository_ListPublicByUser_ReturnsUnmarshalError(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")
	bad := newDDBItem("u1", "m1", "COMPLETED")
	bad["lastUpdated"] = &types.AttributeValueMemberBOOL{Value: true}
	mc.On("Query", mock.Anything, mock.Anything).Return(&dynamodb.QueryOutput{Items: []map[string]types.AttributeValue{bad}}, nil)
	_, err := repo.ListPublicByUser(context.Background(), valueobject.NewUserId("u1"), "", nil, 10, "")
	assert.Error(t, err)
}

func TestTrackingDynamoRepository_ListPublicByUser_StatusAndMediaTypeFilter(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")
	mt := valueobject.MediaTypeMovie
	mc.On("Query", mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
		return in.FilterExpression != nil && *in.FilterExpression == "#status = :status AND mediaType = :mediaType" && in.ExpressionAttributeNames["#status"] == "status"
	})).Return(&dynamodb.QueryOutput{}, nil)
	out, err := repo.ListPublicByUser(context.Background(), valueobject.NewUserId("u1"), domain.TrackingStatusCompleted, &mt, 10, "")
	require.NoError(t, err)
	assert.Empty(t, out.Items)
}

func TestTrackingDynamoRepository_ListPublicByUser_StatusOnlyFilter(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")
	mc.On("Query", mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
		statusValue, ok := in.ExpressionAttributeValues[":status"].(*types.AttributeValueMemberS)
		return ok && statusValue.Value == "WATCHING" && in.FilterExpression != nil && *in.FilterExpression == "#status = :status" && in.ExpressionAttributeNames["#status"] == "status"
	})).Return(&dynamodb.QueryOutput{}, nil)
	out, err := repo.ListPublicByUser(context.Background(), valueobject.NewUserId("u1"), domain.TrackingStatusWatching, nil, 10, "")
	require.NoError(t, err)
	assert.Empty(t, out.Items)
	mc.AssertExpectations(t)
}

func TestTrackingDynamoRepository_ListPublicByUser_QueryError(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")
	mc.On("Query", mock.Anything, mock.Anything).Return(nil, assert.AnError)
	_, err := repo.ListPublicByUser(context.Background(), valueobject.NewUserId("u1"), "", nil, 10, "")
	assert.Error(t, err)
}

func TestTrackingDynamoRepository_ListPublicByUser_DefaultLimit(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")
	mc.On("Query", mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
		return in.Limit != nil && *in.Limit == 20
	})).Return(&dynamodb.QueryOutput{}, nil)
	_, err := repo.ListPublicByUser(context.Background(), valueobject.NewUserId("u1"), "", nil, 0, "")
	require.NoError(t, err)
}

func TestTrackingDynamoRepository_ListPublicByUser_ReturnsCursorEncodeError(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")
	last := map[string]types.AttributeValue{"GSI3PK": &types.AttributeValueMemberS{Value: "USER#u1"}, "GSI3SK": &types.AttributeValueMemberS{Value: "UPDATED#1"}}
	mc.On("Query", mock.Anything, mock.Anything).Return(&dynamodb.QueryOutput{Items: []map[string]types.AttributeValue{newDDBItem("u1", "s1", "WATCHING")}, LastEvaluatedKey: last}, nil)
	original := marshalCursorJSON
	marshalCursorJSON = func(v interface{}) ([]byte, error) { return nil, stderrors.New("marshal failed") }
	defer func() { marshalCursorJSON = original }()
	_, err := repo.ListPublicByUser(context.Background(), valueobject.NewUserId("u1"), "", nil, 1, "")
	assert.Error(t, err)
}

func TestDecodePublicUserCursor_RejectsMissingGSI3SK(t *testing.T) {
	cursor, err := encodeCursor(map[string]types.AttributeValue{"GSI3PK": &types.AttributeValueMemberS{Value: "USER#u1"}})
	require.NoError(t, err)
	_, err = decodePublicUserCursor(cursor, "USER#u1")
	assert.Error(t, err)
}

func TestDecodeCursor_RejectsInvalidJSON(t *testing.T) {
	cursor := base64.RawURLEncoding.EncodeToString([]byte("not-json"))
	_, err := decodeCursor(cursor)
	assert.Error(t, err)
}

func TestDecodeCursor_RejectsInvalidBase64(t *testing.T) {
	_, err := decodeCursor("!")
	assert.Error(t, err)
}

func TestEncodeCursor_IgnoresNonStringAttributes(t *testing.T) {
	cursor, err := encodeCursor(map[string]types.AttributeValue{"N": &types.AttributeValueMemberN{Value: "1"}})
	require.NoError(t, err)
	decoded, err := decodeCursor(cursor)
	require.NoError(t, err)
	assert.Empty(t, decoded)
}

func TestEncodeCursor_EmptyKeyReturnsEmptyCursor(t *testing.T) {
	cursor, err := encodeCursor(nil)
	require.NoError(t, err)
	assert.Empty(t, cursor)
}

func TestEncodeCursor_ReturnsMarshalError(t *testing.T) {
	original := marshalCursorJSON
	marshalCursorJSON = func(v interface{}) ([]byte, error) { return nil, stderrors.New("marshal failed") }
	defer func() { marshalCursorJSON = original }()
	_, err := encodeCursor(map[string]types.AttributeValue{"GSI3PK": &types.AttributeValueMemberS{Value: "USER#u1"}})
	assert.Error(t, err)
}

func TestDecodeCursor_EmptyCursorReturnsNilKey(t *testing.T) {
	decoded, err := decodeCursor("")
	require.NoError(t, err)
	assert.Nil(t, decoded)
}

func TestDecodeCursor_RoundTripStringAttributes(t *testing.T) {
	cursor, err := encodeCursor(map[string]types.AttributeValue{
		"GSI3PK": &types.AttributeValueMemberS{Value: "USER#u1"},
		"GSI3SK": &types.AttributeValueMemberS{Value: "UPDATED#1"},
	})
	require.NoError(t, err)
	decoded, err := decodeCursor(cursor)
	require.NoError(t, err)
	assert.Equal(t, "USER#u1", decoded["GSI3PK"].(*types.AttributeValueMemberS).Value)
	assert.Equal(t, "UPDATED#1", decoded["GSI3SK"].(*types.AttributeValueMemberS).Value)
}

type recordingPublisher struct {
	calls int
	err   error
}

func (p *recordingPublisher) PublishTrackingActionCompleted(ctx context.Context, evt *event.TrackingActionCompleted) error {
	p.calls++
	return p.err
}

// flakyPublisher fails the first failTimes calls, then succeeds.
type flakyPublisher struct {
	calls     int
	failTimes int
}

func (p *flakyPublisher) PublishTrackingActionCompleted(ctx context.Context, evt *event.TrackingActionCompleted) error {
	p.calls++
	if p.calls <= p.failTimes {
		return stderrors.New("transient publish failure")
	}
	return nil
}

func outboxRecordFor(t *testing.T, repo *TrackingDynamoRepository, agg *aggregate.UserMediaTracking) outboxRecord {
	t.Helper()
	dEvent, ok := agg.DomainEvents()[0].(*event.TrackingActionCompleted)
	require.True(t, ok)
	return repo.toOutboxRecord(agg.UserId, dEvent)
}

func isOutboxDrainQuery(in *dynamodb.QueryInput) bool {
	return in.ConsistentRead != nil && *in.ConsistentRead
}

func TestTrackingRepo_Save_PublishesTrackingActionAfterSuccessfulWrite(t *testing.T) {
	mc := new(MockDynamoDBClient)
	publisher := &recordingPublisher{}
	repo := NewTrackingDynamoRepositoryWithPublisher(mc, "t", publisher).(*TrackingDynamoRepository)
	agg := aggregate.NewUserMediaTracking(valueobject.NewUserId("u1"))
	agg.StartTracking(valueobject.NewMediaId("s1"), valueobject.MediaTypeSeries, domain.TrackingStatusWatching, "Series")

	rec := outboxRecordFor(t, repo, agg)
	item, err := attributevalue.MarshalMap(rec)
	require.NoError(t, err)

	mc.On("TransactWriteItems", mock.Anything, mock.MatchedBy(func(in *dynamodb.TransactWriteItemsInput) bool {
		return len(in.TransactItems) == 3
	})).Return(&dynamodb.TransactWriteItemsOutput{}, nil)
	mc.On("Query", mock.Anything, mock.MatchedBy(isOutboxDrainQuery)).Return(&dynamodb.QueryOutput{
		Items: []map[string]types.AttributeValue{item},
	}, nil)
	mc.On("DeleteItem", mock.Anything, mock.MatchedBy(func(in *dynamodb.DeleteItemInput) bool {
		return in.Key["PK"].(*types.AttributeValueMemberS).Value == rec.PK && in.Key["SK"].(*types.AttributeValueMemberS).Value == rec.SK
	})).Return(&dynamodb.DeleteItemOutput{}, nil)

	require.NoError(t, repo.Save(context.Background(), agg))
	assert.Equal(t, 1, publisher.calls)
	mc.AssertExpectations(t)
}

func TestTrackingRepo_Save_PublisherFailureDoesNotBreakTrackingWrite(t *testing.T) {
	mc := new(MockDynamoDBClient)
	publisher := &recordingPublisher{err: stderrors.New("social down")}
	repo := NewTrackingDynamoRepositoryWithPublisher(mc, "t", publisher).(*TrackingDynamoRepository)
	agg := aggregate.NewUserMediaTracking(valueobject.NewUserId("u1"))
	agg.StartTracking(valueobject.NewMediaId("s1"), valueobject.MediaTypeSeries, domain.TrackingStatusWatching, "Series")

	rec := outboxRecordFor(t, repo, agg)
	item, err := attributevalue.MarshalMap(rec)
	require.NoError(t, err)

	mc.On("TransactWriteItems", mock.Anything, mock.Anything).Return(&dynamodb.TransactWriteItemsOutput{}, nil)
	mc.On("Query", mock.Anything, mock.MatchedBy(isOutboxDrainQuery)).Return(&dynamodb.QueryOutput{
		Items: []map[string]types.AttributeValue{item},
	}, nil)

	require.NoError(t, repo.Save(context.Background(), agg))
	assert.Equal(t, 3, publisher.calls)
	mc.AssertNotCalled(t, "DeleteItem", mock.Anything, mock.Anything)
	mc.AssertExpectations(t)
}

func TestTrackingRepo_Save_QueryFailureDoesNotBreakTrackingWrite(t *testing.T) {
	mc := new(MockDynamoDBClient)
	publisher := &recordingPublisher{}
	repo := NewTrackingDynamoRepositoryWithPublisher(mc, "t", publisher).(*TrackingDynamoRepository)
	agg := aggregate.NewUserMediaTracking(valueobject.NewUserId("u1"))
	agg.StartTracking(valueobject.NewMediaId("s1"), valueobject.MediaTypeSeries, domain.TrackingStatusWatching, "Series")

	mc.On("TransactWriteItems", mock.Anything, mock.Anything).Return(&dynamodb.TransactWriteItemsOutput{}, nil)
	mc.On("Query", mock.Anything, mock.MatchedBy(isOutboxDrainQuery)).Return(nil, stderrors.New("query down"))

	require.NoError(t, repo.Save(context.Background(), agg))
	assert.Equal(t, 0, publisher.calls)
	mc.AssertExpectations(t)
}

func TestTrackingRepo_Save_DrainSkipsUnreadableOutboxRecord(t *testing.T) {
	mc := new(MockDynamoDBClient)
	publisher := &recordingPublisher{}
	repo := NewTrackingDynamoRepositoryWithPublisher(mc, "t", publisher).(*TrackingDynamoRepository)
	agg := aggregate.NewUserMediaTracking(valueobject.NewUserId("u1"))
	agg.StartTracking(valueobject.NewMediaId("s1"), valueobject.MediaTypeSeries, domain.TrackingStatusWatching, "Series")

	mc.On("TransactWriteItems", mock.Anything, mock.Anything).Return(&dynamodb.TransactWriteItemsOutput{}, nil)
	mc.On("Query", mock.Anything, mock.MatchedBy(isOutboxDrainQuery)).Return(&dynamodb.QueryOutput{
		Items: []map[string]types.AttributeValue{
			{
				"PK":        &types.AttributeValueMemberS{Value: "USER#u1"},
				"SK":        &types.AttributeValueMemberS{Value: "OUTBOX#1#broken"},
				"eventId":   &types.AttributeValueMemberS{Value: "broken"},
				"eventType": &types.AttributeValueMemberS{Value: "ADDED_TO_LIST"},
				"userId":    &types.AttributeValueMemberS{Value: "u1"},
				"createdAt": &types.AttributeValueMemberS{Value: "not-a-timestamp"},
			},
		},
	}, nil)

	require.NoError(t, repo.Save(context.Background(), agg))
	assert.Equal(t, 0, publisher.calls)
	mc.AssertNotCalled(t, "DeleteItem", mock.Anything, mock.Anything)
	mc.AssertExpectations(t)
}

func TestTrackingRepo_Save_DrainSkipsMalformedOutboxRecord(t *testing.T) {
	mc := new(MockDynamoDBClient)
	publisher := &recordingPublisher{}
	repo := NewTrackingDynamoRepositoryWithPublisher(mc, "t", publisher).(*TrackingDynamoRepository)
	agg := aggregate.NewUserMediaTracking(valueobject.NewUserId("u1"))
	agg.StartTracking(valueobject.NewMediaId("s1"), valueobject.MediaTypeSeries, domain.TrackingStatusWatching, "Series")

	// expiresAt with a string value cannot unmarshal into int64 → record skipped.
	mc.On("TransactWriteItems", mock.Anything, mock.Anything).Return(&dynamodb.TransactWriteItemsOutput{}, nil)
	mc.On("Query", mock.Anything, mock.MatchedBy(isOutboxDrainQuery)).Return(&dynamodb.QueryOutput{
		Items: []map[string]types.AttributeValue{
			{
				"PK":        &types.AttributeValueMemberS{Value: "USER#u1"},
				"SK":        &types.AttributeValueMemberS{Value: "OUTBOX#1#broken"},
				"eventId":   &types.AttributeValueMemberS{Value: "broken"},
				"eventType": &types.AttributeValueMemberS{Value: "ADDED_TO_LIST"},
				"userId":    &types.AttributeValueMemberS{Value: "u1"},
				"createdAt": &types.AttributeValueMemberS{Value: time.Now().UTC().Format(time.RFC3339Nano)},
				"expiresAt": &types.AttributeValueMemberS{Value: "not-a-number"},
			},
		},
	}, nil)

	require.NoError(t, repo.Save(context.Background(), agg))
	assert.Equal(t, 0, publisher.calls)
	mc.AssertNotCalled(t, "DeleteItem", mock.Anything, mock.Anything)
	mc.AssertExpectations(t)
}

func TestTrackingRepo_Save_DeleteFailureDoesNotBreakSave(t *testing.T) {
	mc := new(MockDynamoDBClient)
	publisher := &recordingPublisher{}
	repo := NewTrackingDynamoRepositoryWithPublisher(mc, "t", publisher).(*TrackingDynamoRepository)
	agg := aggregate.NewUserMediaTracking(valueobject.NewUserId("u1"))
	agg.StartTracking(valueobject.NewMediaId("s1"), valueobject.MediaTypeSeries, domain.TrackingStatusWatching, "Series")

	rec := outboxRecordFor(t, repo, agg)
	item, err := attributevalue.MarshalMap(rec)
	require.NoError(t, err)

	mc.On("TransactWriteItems", mock.Anything, mock.Anything).Return(&dynamodb.TransactWriteItemsOutput{}, nil)
	mc.On("Query", mock.Anything, mock.MatchedBy(isOutboxDrainQuery)).Return(&dynamodb.QueryOutput{
		Items: []map[string]types.AttributeValue{item},
	}, nil)
	mc.On("DeleteItem", mock.Anything, mock.Anything).Return(nil, stderrors.New("delete down"))

	require.NoError(t, repo.Save(context.Background(), agg))
	assert.Equal(t, 1, publisher.calls)
	mc.AssertExpectations(t)
}

func TestTrackingRepo_Save_DrainPaginatesOutboxRecords(t *testing.T) {
	mc := new(MockDynamoDBClient)
	publisher := &recordingPublisher{}
	repo := NewTrackingDynamoRepositoryWithPublisher(mc, "t", publisher).(*TrackingDynamoRepository)
	agg := aggregate.NewUserMediaTracking(valueobject.NewUserId("u1"))
	agg.StartTracking(valueobject.NewMediaId("s1"), valueobject.MediaTypeSeries, domain.TrackingStatusWatching, "Series")

	rec := outboxRecordFor(t, repo, agg)
	item, err := attributevalue.MarshalMap(rec)
	require.NoError(t, err)
	last := map[string]types.AttributeValue{"SK": &types.AttributeValueMemberS{Value: rec.SK}}

	mc.On("TransactWriteItems", mock.Anything, mock.Anything).Return(&dynamodb.TransactWriteItemsOutput{}, nil)
	mc.On("Query", mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
		return isOutboxDrainQuery(in) && in.ExclusiveStartKey == nil
	})).Return(&dynamodb.QueryOutput{Items: []map[string]types.AttributeValue{item}, LastEvaluatedKey: last}, nil).Once()
	mc.On("Query", mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
		return isOutboxDrainQuery(in) && in.ExclusiveStartKey != nil
	})).Return(&dynamodb.QueryOutput{Items: nil}, nil).Once()
	mc.On("DeleteItem", mock.Anything, mock.Anything).Return(&dynamodb.DeleteItemOutput{}, nil)

	require.NoError(t, repo.Save(context.Background(), agg))
	assert.Equal(t, 1, publisher.calls)
	mc.AssertExpectations(t)
}

func TestTrackingRepo_publishWithRetry_SucceedsAfterTransientFailure(t *testing.T) {
	repo := &TrackingDynamoRepository{}
	publisher := &flakyPublisher{failTimes: 1}
	repo.publisher = publisher
	evt := event.NewTrackingActionCompleted(valueobject.NewUserId("u1"), event.ActivityTypeCompleted, valueobject.NewMediaId("m1"), valueobject.MediaTypeSeries, "T", nil)

	err := repo.publishWithRetry(context.Background(), evt)

	require.NoError(t, err)
	assert.Equal(t, 2, publisher.calls)
}

func TestTrackingRepo_publishWithRetry_AllAttemptsFail(t *testing.T) {
	repo := &TrackingDynamoRepository{}
	publisher := &flakyPublisher{failTimes: 99}
	repo.publisher = publisher
	evt := event.NewTrackingActionCompleted(valueobject.NewUserId("u1"), event.ActivityTypeCompleted, valueobject.NewMediaId("m1"), valueobject.MediaTypeSeries, "T", nil)

	err := repo.publishWithRetry(context.Background(), evt)

	require.Error(t, err)
	assert.Equal(t, 3, publisher.calls)
}

func TestTrackingRepo_toOutboxRecord_TrackingActionCompleted(t *testing.T) {
	repo := &TrackingDynamoRepository{}
	userId := valueobject.NewUserId("u1")
	occurredAt := time.Date(2026, 8, 1, 12, 0, 0, 123456789, time.UTC)
	dEvent := event.NewTrackingActionCompletedWithID("evt-1", occurredAt, userId, event.ActivityTypeAddedToList, valueobject.NewMediaId("m1"), valueobject.MediaTypeGame, "Hades", map[string]interface{}{"status": "WANT_TO_PLAY", "listName": "Quero jogar"})

	result := repo.toOutboxRecord(userId, dEvent)

	assert.Equal(t, "USER#u1", result.PK)
	assert.Equal(t, fmt.Sprintf("OUTBOX#%d#evt-1", occurredAt.UnixNano()), result.SK)
	assert.Equal(t, "evt-1", result.EventId)
	assert.Equal(t, "ADDED_TO_LIST", result.EventType)
	assert.Equal(t, "u1", result.UserId)
	assert.Equal(t, "m1", result.MediaId)
	assert.Equal(t, "GAME", result.MediaType)
	assert.Equal(t, "Hades", result.MediaTitle)
	assert.Equal(t, `{"listName":"Quero jogar","status":"WANT_TO_PLAY"}`, result.Metadata)
	assert.Equal(t, occurredAt.Format(time.RFC3339Nano), result.CreatedAt)
	assert.Equal(t, occurredAt.Unix()+300, result.ExpiresAt)
}

func TestTrackingRepo_toOutboxRecord_MetadataMarshalError(t *testing.T) {
	repo := &TrackingDynamoRepository{}
	userId := valueobject.NewUserId("u1")
	dEvent := event.NewTrackingActionCompletedWithID("evt-1", time.Now().UTC(), userId, event.ActivityTypeRated, valueobject.NewMediaId("m1"), valueobject.MediaTypeMovie, "T", map[string]interface{}{"bad": make(chan int)})

	result := repo.toOutboxRecord(userId, dEvent)

	assert.Equal(t, "{}", result.Metadata)
}

func TestTrackingRepo_outboxRecord_toDomainEvent(t *testing.T) {
	occurredAt := time.Date(2026, 8, 1, 12, 0, 0, 123456789, time.UTC)
	rec := outboxRecord{
		PK: "USER#u1", SK: "OUTBOX#1#evt-1", EventId: "evt-1", EventType: "ADDED_TO_LIST",
		UserId: "u1", MediaId: "m1", MediaType: "GAME", MediaTitle: "Hades",
		Metadata: "", CreatedAt: occurredAt.Format(time.RFC3339Nano), ExpiresAt: 0,
	}

	evt, err := rec.toDomainEvent()

	require.NoError(t, err)
	assert.Equal(t, "evt-1", evt.EventId())
	assert.Equal(t, occurredAt, evt.OccurredOn())
	assert.Equal(t, valueobject.NewUserId("u1"), evt.UserId)
	assert.Equal(t, event.ActivityTypeAddedToList, evt.ActivityType)
	assert.Equal(t, valueobject.NewMediaId("m1"), evt.MediaId)
	assert.Equal(t, valueobject.MediaTypeGame, evt.MediaType)
	assert.Equal(t, "Hades", evt.MediaTitle)
	assert.Empty(t, evt.Metadata)
}

func TestTrackingRepo_outboxRecord_toDomainEvent_InvalidActivityType(t *testing.T) {
	rec := outboxRecord{EventType: "UNKNOWN", CreatedAt: time.Now().UTC().Format(time.RFC3339Nano)}
	_, err := rec.toDomainEvent()
	assert.Error(t, err)
}

func TestTrackingRepo_outboxRecord_toDomainEvent_InvalidCreatedAt(t *testing.T) {
	rec := outboxRecord{EventType: "ADDED_TO_LIST", CreatedAt: "not-a-timestamp"}
	_, err := rec.toDomainEvent()
	assert.Error(t, err)
}

func TestTrackingRepo_outboxRecord_toDomainEvent_InvalidMetadata(t *testing.T) {
	rec := outboxRecord{EventType: "ADDED_TO_LIST", CreatedAt: time.Now().UTC().Format(time.RFC3339Nano), Metadata: "not-json"}
	_, err := rec.toDomainEvent()
	assert.Error(t, err)
}

func TestTrackingRepo_Save_DoesNotPublishWhenWriteFails(t *testing.T) {
	mc := new(MockDynamoDBClient)
	publisher := &recordingPublisher{}
	repo := NewTrackingDynamoRepositoryWithPublisher(mc, "t", publisher)
	agg := aggregate.NewUserMediaTracking(valueobject.NewUserId("u1"))
	agg.StartTracking(valueobject.NewMediaId("s1"), valueobject.MediaTypeSeries, domain.TrackingStatusWatching, "Series")

	mc.On("TransactWriteItems", mock.Anything, mock.Anything).Return(nil, assert.AnError)

	assert.Error(t, repo.Save(context.Background(), agg))
	assert.Equal(t, 0, publisher.calls)
	mc.AssertExpectations(t)
}

func TestTrackingRepo_DeleteByUserAndMedia_RemovesMediaTypeAwareAndLegacyKeys(t *testing.T) {
	client := new(MockDynamoDBClient)
	repo := &TrackingDynamoRepository{client: client, tableName: "test-table"}
	client.On("TransactWriteItems", mock.Anything, mock.MatchedBy(func(input *dynamodb.TransactWriteItemsInput) bool {
		if len(input.TransactItems) != 2 {
			return false
		}
		deleted := map[string]bool{}
		for _, item := range input.TransactItems {
			if item.Delete == nil {
				return false
			}
			pk := item.Delete.Key["PK"].(*types.AttributeValueMemberS).Value
			sk := item.Delete.Key["SK"].(*types.AttributeValueMemberS).Value
			deleted[pk+"|"+sk] = true
		}
		return deleted["USER#u1|TRACKING#GAME#1020"] && deleted["USER#u1|TRACKING#1020"]
	})).Return(&dynamodb.TransactWriteItemsOutput{}, nil).Once()

	err := repo.DeleteByUserAndMedia(context.Background(), valueobject.NewUserId("u1"), valueobject.NewMediaId("1020"), valueobject.MediaTypeGame)

	assert.NoError(t, err)
	client.AssertExpectations(t)
}

func TestGetByUserAndMedia_FallsBackToLegacyKey(t *testing.T) {
	client := new(MockDynamoDBClient)
	repo := &TrackingDynamoRepository{client: client, tableName: "test-table"}
	record := trackingRecord{PK: "USER#u1", SK: "TRACKING#1020", TrackingId: "track-1", UserId: "u1", MediaId: "1020", MediaType: "GAME", Status: "PLAYING", AddedAt: time.Now().UTC(), LastUpdated: time.Now().UTC()}
	item, _ := attributevalue.MarshalMap(record)
	client.On("GetItem", mock.Anything, mock.MatchedBy(func(input *dynamodb.GetItemInput) bool {
		return input.Key["SK"].(*types.AttributeValueMemberS).Value == "TRACKING#GAME#1020"
	})).Return(&dynamodb.GetItemOutput{}, nil).Once()
	client.On("GetItem", mock.Anything, mock.MatchedBy(func(input *dynamodb.GetItemInput) bool {
		return input.Key["SK"].(*types.AttributeValueMemberS).Value == "TRACKING#1020"
	})).Return(&dynamodb.GetItemOutput{Item: item}, nil).Once()

	tracking, err := repo.GetByUserAndMedia(context.Background(), valueobject.NewUserId("u1"), valueobject.NewMediaId("1020"), valueobject.MediaTypeGame)

	assert.NoError(t, err)
	assert.Equal(t, "track-1", tracking.TrackingId.String())
	client.AssertExpectations(t)
}

func TestTrackingRepo_Save_LegacyMediaTypeDoesNotAddCleanupDelete(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")

	tr := entity.NewTrackedMedia(valueobject.NewTrackingId("t-1"), valueobject.NewUserId("u1"), valueobject.NewMediaId("s1"), valueobject.MediaType(""), domain.TrackingStatusWatching)
	agg := aggregate.NewUserMediaTracking(valueobject.NewUserId("u1"))
	agg.AddTracking(*tr)

	mc.On("TransactWriteItems", mock.Anything, mock.MatchedBy(func(in *dynamodb.TransactWriteItemsInput) bool {
		return len(in.TransactItems) == 1 && in.TransactItems[0].Put != nil
	})).Return(&dynamodb.TransactWriteItemsOutput{}, nil)

	require.NoError(t, repo.Save(context.Background(), agg))
	mc.AssertExpectations(t)
}

func TestPreferredTrackingRecord_PrefersCanonicalAndThenNewest(t *testing.T) {
	legacy := trackingRecord{
		SK:          "TRACKING#s1",
		MediaId:     "s1",
		MediaType:   "SERIES",
		LastUpdated: time.Date(2026, 5, 31, 19, 23, 30, 0, time.UTC),
	}
	canonical := trackingRecord{
		SK:          "TRACKING#SERIES#s1",
		MediaId:     "s1",
		MediaType:   "SERIES",
		LastUpdated: time.Date(2026, 5, 1, 19, 23, 30, 0, time.UTC),
	}
	assert.Equal(t, canonical.SK, preferredTrackingRecord([]trackingRecord{legacy, canonical}).SK)

	newerCanonical := canonical
	newerCanonical.LastUpdated = time.Date(2026, 8, 15, 20, 6, 5, 0, time.UTC)
	assert.Equal(t, newerCanonical.LastUpdated, preferredTrackingRecord([]trackingRecord{canonical, newerCanonical}).LastUpdated)
}

func TestIsMediaTypeAwareTrackingRecord_RejectsIncompleteAndLegacyRecords(t *testing.T) {
	assert.False(t, isMediaTypeAwareTrackingRecord(trackingRecord{}))
	assert.False(t, isMediaTypeAwareTrackingRecord(trackingRecord{SK: "TRACKING#SERIES#s1", MediaId: "s1"}))
	assert.False(t, isMediaTypeAwareTrackingRecord(trackingRecord{SK: "TRACKING#s1", MediaId: "s1", MediaType: "SERIES"}))
}

func TestTrackingKeys_InvalidMediaTypeOnlyReturnsLegacyKey(t *testing.T) {
	assert.Equal(t, []string{"TRACKING#s1"}, trackingKeys(valueobject.MediaType(""), valueobject.NewMediaId("s1")))
}

func TestTrackingRepo_Delete_UsesUserIdWhenPersistedPKIsMissing(t *testing.T) {
	mc := new(MockDynamoDBClient)
	repo := NewTrackingDynamoRepository(mc, "t")
	item := newDDBItem("u1", "s1", "WATCHING")
	delete(item, "PK")

	mc.On("Scan", mock.Anything, mock.Anything).
		Return(&dynamodb.ScanOutput{Items: []map[string]types.AttributeValue{item}}, nil)
	mc.On("TransactWriteItems", mock.Anything, mock.Anything).Return(nil, assert.AnError)

	assert.Error(t, repo.Delete(context.Background(), valueobject.NewTrackingId("track-s1")))
}

func TestTrackingRepo_DeleteTrackingItems_EmptyAndTooMany(t *testing.T) {
	repo := &TrackingDynamoRepository{}
	assert.NoError(t, repo.deleteTrackingItems(context.Background(), nil))

	keys := make([]trackingItemKey, 101)
	assert.Error(t, repo.deleteTrackingItems(context.Background(), keys))
}
