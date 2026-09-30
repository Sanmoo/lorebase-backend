package infrastructure

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/lorebase/lorebase-backend/shared/pkg/errors"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/entity"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/ports"
)

// ListByUserRating reads the ordered index directly, without post-query filters.
// It returns one page plus the token that resumes the same ordering.
func (r *TrackingDynamoRepository) ListByUserRating(ctx context.Context, userId valueobject.UserId, status domain.TrackingStatus, mediaType valueobject.MediaType, limit int, cursor string) (*ports.TrackingRepositoryPage, error) {
	if limit <= 0 {
		limit = 20
	}

	scope := trackingCursorScope{
		userId:        userId.String(),
		status:        string(status),
		mediaType:     mediaType.String(),
		sortBy:        sortByRating,
		keyAttributes: []string{"PK", "SK", "GSI4PK", "GSI4SK"},
	}
	startKey, err := decodeTrackingCursor(cursor, scope)
	if err != nil {
		return nil, errors.NewValidation("cursor", "invalid cursor")
	}

	result, err := r.client.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(r.tableName),
		IndexName:              aws.String("rating-index"),
		KeyConditionExpression: aws.String("GSI4PK = :status AND begins_with(GSI4SK, :prefix)"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":status": &types.AttributeValueMemberS{Value: fmt.Sprintf("STATUS#%s", status)},
			":prefix": &types.AttributeValueMemberS{Value: fmt.Sprintf("MEDIA_TYPE#%s#USER#%s#RATING#", mediaType.String(), userId.String())},
		},
		ScanIndexForward:  aws.Bool(true),
		Limit:             aws.Int32(int32(limit)),
		ExclusiveStartKey: startKey,
	})
	if err != nil {
		return nil, err
	}
	items := make([]*entity.TrackedMedia, 0, len(result.Items))
	for _, item := range result.Items {
		var record trackingRecord
		if err := attributevalue.UnmarshalMap(item, &record); err != nil {
			return nil, err
		}
		items = append(items, r.toDomain(record))
	}

	next, err := encodeTrackingCursor(scope, result.LastEvaluatedKey)
	if err != nil {
		return nil, err
	}
	return &ports.TrackingRepositoryPage{Items: items, NextCursor: next}, nil
}
