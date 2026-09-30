package infrastructure

import (
	"context"
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestListByUserRating(t *testing.T) {
	for _, mode := range []string{"success", "query error", "invalid record"} {
		t.Run(mode, func(t *testing.T) {
			client := new(MockDynamoDBClient)
			repo := &TrackingDynamoRepository{client: client, tableName: "tracking"}
			rated := newDDBItem("u", "a", "COMPLETED")
			rated["rating"] = &types.AttributeValueMemberN{Value: "9"}
			output := &dynamodb.QueryOutput{Items: []map[string]types.AttributeValue{rated, newDDBItem("u", "b", "COMPLETED")}}
			var queryErr error
			if mode == "query error" {
				queryErr = errors.New("unavailable")
			}
			if mode == "invalid record" {
				output.Items[0]["rating"] = &types.AttributeValueMemberS{Value: "invalid"}
			}
			client.On("Query", mock.Anything, mock.MatchedBy(func(in *dynamodb.QueryInput) bool {
				require.Equal(t, "tracking", *in.TableName)
				require.Equal(t, "rating-index", *in.IndexName)
				require.Equal(t, "GSI4PK = :status AND begins_with(GSI4SK, :prefix)", *in.KeyConditionExpression)
				require.Equal(t, &types.AttributeValueMemberS{Value: "STATUS#COMPLETED"}, in.ExpressionAttributeValues[":status"])
				require.Equal(t, &types.AttributeValueMemberS{Value: "MEDIA_TYPE#SERIES#USER#u#RATING#"}, in.ExpressionAttributeValues[":prefix"])
				require.Equal(t, int32(3), *in.Limit)
				require.True(t, *in.ScanIndexForward)
				require.Nil(t, in.FilterExpression)
				return true
			})).Return(output, queryErr).Once()
			page, err := repo.ListByUserRating(context.Background(), valueobject.NewUserId("u"), domain.TrackingStatusCompleted, valueobject.MediaTypeSeries, 3, "")
			if mode != "success" {
				require.Error(t, err)
				require.Nil(t, page)
			} else {
				require.NoError(t, err)
				items := page.Items
				require.Len(t, items, 2)
				require.Equal(t, "a", items[0].MediaId.String())
				require.Equal(t, 9, *items[0].Rating)
				require.Equal(t, "b", items[1].MediaId.String())
				require.Nil(t, items[1].Rating)
				require.Empty(t, page.NextCursor)
			}
			client.AssertExpectations(t)
		})
	}
}
