package infrastructure

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	sharedaws "github.com/lorebase/lorebase-backend/shared/pkg/aws"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/ports"
)

const (
	summarySortKey    = "SUMMARY"
	summaryTimeLayout = "2006-01-02T15:04:05.000000000Z"
)

type SummaryDynamoRepository struct {
	client    sharedaws.DynamoDBClient
	tableName string
}

var marshalSummaryRecord = attributevalue.MarshalMap

func NewSummaryDynamoRepository(client sharedaws.DynamoDBClient, tableName string) *SummaryDynamoRepository {
	return &SummaryDynamoRepository{client: client, tableName: tableName}
}

type summaryRecord struct {
	PK                     string               `dynamodbav:"PK"`
	SK                     string               `dynamodbav:"SK"`
	UserId                 string               `dynamodbav:"userId"`
	Genres                 map[string]int       `dynamodbav:"genres,omitempty"`
	RecentMedia            []ports.MediaSummary `dynamodbav:"recentMedia,omitempty"`
	TotalTracked           int                  `dynamodbav:"totalTracked"`
	ComputedAt             string               `dynamodbav:"computedAt,omitempty"`
	DirtySince             string               `dynamodbav:"dirtySince,omitempty"`
	RecomputeAfter         string               `dynamodbav:"recomputeAfter,omitempty"`
	RecomputeInFlightUntil string               `dynamodbav:"recomputeInFlightUntil,omitempty"`
	UpdatedAt              string               `dynamodbav:"updatedAt,omitempty"`
}

func summaryPartitionKey(userId valueobject.UserId) string {
	return fmt.Sprintf("USER#%s", userId.String())
}

func summaryKey(userId valueobject.UserId) map[string]types.AttributeValue {
	return map[string]types.AttributeValue{
		"PK": &types.AttributeValueMemberS{Value: summaryPartitionKey(userId)},
		"SK": &types.AttributeValueMemberS{Value: summarySortKey},
	}
}

func recordFromPersisted(s *ports.PersistedSummary) summaryRecord {
	r := summaryRecord{
		PK:           summaryPartitionKey(s.UserId),
		SK:           summarySortKey,
		UserId:       s.UserId.String(),
		Genres:       s.Genres,
		RecentMedia:  s.RecentMedia,
		TotalTracked: s.TotalTracked,
		ComputedAt:   formatSummaryTime(s.ComputedAt),
		UpdatedAt:    formatSummaryTime(s.UpdatedAt),
	}
	if s.DirtySince != nil {
		r.DirtySince = formatSummaryTime(*s.DirtySince)
	}
	if s.RecomputeAfter != nil {
		r.RecomputeAfter = formatSummaryTime(*s.RecomputeAfter)
	}
	if s.RecomputeInFlightUntil != nil {
		r.RecomputeInFlightUntil = formatSummaryTime(*s.RecomputeInFlightUntil)
	}
	return r
}

func (r summaryRecord) toPersisted() (*ports.PersistedSummary, error) {
	computedAt, err := parseSummaryTime(r.ComputedAt)
	if err != nil {
		return nil, fmt.Errorf("parse computedAt: %w", err)
	}
	dirtySince, err := parseSummaryTimePtr(r.DirtySince)
	if err != nil {
		return nil, fmt.Errorf("parse dirtySince: %w", err)
	}
	recomputeAfter, err := parseSummaryTimePtr(r.RecomputeAfter)
	if err != nil {
		return nil, fmt.Errorf("parse recomputeAfter: %w", err)
	}
	recomputeInFlightUntil, err := parseSummaryTimePtr(r.RecomputeInFlightUntil)
	if err != nil {
		return nil, fmt.Errorf("parse recomputeInFlightUntil: %w", err)
	}
	updatedAt, err := parseSummaryTime(r.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("parse updatedAt: %w", err)
	}
	return &ports.PersistedSummary{
		UserId:                 valueobject.NewUserId(r.UserId),
		Genres:                 r.Genres,
		RecentMedia:            r.RecentMedia,
		TotalTracked:           r.TotalTracked,
		ComputedAt:             computedAt,
		DirtySince:             dirtySince,
		RecomputeAfter:         recomputeAfter,
		RecomputeInFlightUntil: recomputeInFlightUntil,
		UpdatedAt:              updatedAt,
	}, nil
}

func formatSummaryTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(summaryTimeLayout)
}

func parseSummaryTime(s string) (time.Time, error) {
	if s == "" {
		return time.Time{}, nil
	}
	t, err := time.Parse(summaryTimeLayout, s)
	if err == nil {
		return t, nil
	}
	fallback, fallbackErr := time.Parse(time.RFC3339Nano, s)
	if fallbackErr == nil {
		return fallback, nil
	}
	return time.Time{}, err
}

func parseSummaryTimePtr(s string) (*time.Time, error) {
	if s == "" {
		return nil, nil
	}
	t, err := parseSummaryTime(s)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *SummaryDynamoRepository) GetSummary(ctx context.Context, userId valueobject.UserId) (*ports.PersistedSummary, error) {
	out, err := r.client.GetItem(ctx, &dynamodb.GetItemInput{TableName: aws.String(r.tableName), Key: summaryKey(userId)})
	if err != nil {
		return nil, err
	}
	if out.Item == nil || len(out.Item) == 0 {
		return nil, nil
	}
	var rec summaryRecord
	if err := attributevalue.UnmarshalMap(out.Item, &rec); err != nil {
		return nil, err
	}
	return rec.toPersisted()
}

func (r *SummaryDynamoRepository) GetSummaries(ctx context.Context, userIds []valueobject.UserId) (map[string]*ports.PersistedSummary, error) {
	result := make(map[string]*ports.PersistedSummary, len(userIds))
	if len(userIds) == 0 {
		return result, nil
	}

	const (
		maxBatchGetKeys = 100
		maxBatchRetries = 3
	)
	for start := 0; start < len(userIds); start += maxBatchGetKeys {
		end := start + maxBatchGetKeys
		if end > len(userIds) {
			end = len(userIds)
		}
		keys := make([]map[string]types.AttributeValue, 0, end-start)
		for _, id := range userIds[start:end] {
			keys = append(keys, summaryKey(id))
		}

		requestItems := map[string]types.KeysAndAttributes{
			r.tableName: {Keys: keys},
		}
		for attempt := 0; ; attempt++ {
			out, err := r.client.BatchGetItem(ctx, &dynamodb.BatchGetItemInput{RequestItems: requestItems})
			if err != nil {
				return nil, err
			}
			for _, item := range out.Responses[r.tableName] {
				var rec summaryRecord
				if err := attributevalue.UnmarshalMap(item, &rec); err != nil {
					return nil, err
				}
				summary, err := rec.toPersisted()
				if err != nil {
					return nil, err
				}
				result[summary.UserId.String()] = summary
			}

			unprocessed := out.UnprocessedKeys[r.tableName]
			if len(unprocessed.Keys) == 0 {
				break
			}
			if attempt >= maxBatchRetries {
				return nil, fmt.Errorf("batch get summaries still has %d unprocessed keys after %d retries", len(unprocessed.Keys), maxBatchRetries)
			}
			requestItems = out.UnprocessedKeys
		}
	}
	return result, nil
}

func (r *SummaryDynamoRepository) SaveComputedSummary(ctx context.Context, summary *ports.PersistedSummary, observedDirtySince *time.Time) error {
	item, err := marshalSummaryRecord(recordFromPersisted(summary))
	if err != nil {
		return err
	}
	input := &dynamodb.PutItemInput{TableName: aws.String(r.tableName), Item: item}
	if observedDirtySince != nil {
		input.ConditionExpression = aws.String("dirtySince = :observedDirtySince")
		input.ExpressionAttributeValues = map[string]types.AttributeValue{
			":observedDirtySince": &types.AttributeValueMemberS{Value: formatSummaryTime(*observedDirtySince)},
		}
	}
	_, err = r.client.PutItem(ctx, input)
	if err != nil && observedDirtySince != nil {
		var conditional *types.ConditionalCheckFailedException
		if errors.As(err, &conditional) {
			return ports.ErrSummaryDirtySinceChanged
		}
	}
	return err
}

func (r *SummaryDynamoRepository) ClearRecomputeLock(ctx context.Context, userId valueobject.UserId, observedDirtySince *time.Time) error {
	input := &dynamodb.UpdateItemInput{
		TableName:        aws.String(r.tableName),
		Key:              summaryKey(userId),
		UpdateExpression: aws.String("REMOVE recomputeInFlightUntil"),
	}
	if observedDirtySince != nil {
		input.ConditionExpression = aws.String("dirtySince = :observedDirtySince")
		input.ExpressionAttributeValues = map[string]types.AttributeValue{
			":observedDirtySince": &types.AttributeValueMemberS{Value: formatSummaryTime(*observedDirtySince)},
		}
	}
	_, err := r.client.UpdateItem(ctx, input)
	if err != nil && observedDirtySince != nil {
		var conditional *types.ConditionalCheckFailedException
		if errors.As(err, &conditional) {
			return nil
		}
	}
	return err
}

func (r *SummaryDynamoRepository) MarkDirty(ctx context.Context, userId valueobject.UserId, now time.Time, recomputeAfter time.Time) error {
	_, err := r.client.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName:           aws.String(r.tableName),
		Key:                 summaryKey(userId),
		UpdateExpression:    aws.String("SET userId = :userId, dirtySince = :dirtySince, recomputeAfter = :recomputeAfter, updatedAt = :updatedAt"),
		ConditionExpression: aws.String("attribute_not_exists(dirtySince)"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":userId":         &types.AttributeValueMemberS{Value: userId.String()},
			":dirtySince":     &types.AttributeValueMemberS{Value: formatSummaryTime(now)},
			":recomputeAfter": &types.AttributeValueMemberS{Value: formatSummaryTime(recomputeAfter)},
			":updatedAt":      &types.AttributeValueMemberS{Value: formatSummaryTime(now)},
		},
	})
	if err == nil {
		return nil
	}
	var conditional *types.ConditionalCheckFailedException
	if !errors.As(err, &conditional) {
		return err
	}
	_, err = r.client.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName:           aws.String(r.tableName),
		Key:                 summaryKey(userId),
		UpdateExpression:    aws.String("SET userId = :userId, dirtySince = :dirtySince, recomputeAfter = :recomputeAfter, updatedAt = :updatedAt"),
		ConditionExpression: aws.String("attribute_exists(dirtySince) AND attribute_exists(recomputeInFlightUntil)"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":userId":         &types.AttributeValueMemberS{Value: userId.String()},
			":dirtySince":     &types.AttributeValueMemberS{Value: formatSummaryTime(now)},
			":recomputeAfter": &types.AttributeValueMemberS{Value: formatSummaryTime(recomputeAfter)},
			":updatedAt":      &types.AttributeValueMemberS{Value: formatSummaryTime(now)},
		},
	})
	if err == nil {
		return nil
	}
	if !errors.As(err, &conditional) {
		return err
	}
	_, err = r.client.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName:           aws.String(r.tableName),
		Key:                 summaryKey(userId),
		UpdateExpression:    aws.String("SET userId = :userId, recomputeAfter = :recomputeAfter, updatedAt = :updatedAt"),
		ConditionExpression: aws.String("attribute_exists(dirtySince)"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":userId":         &types.AttributeValueMemberS{Value: userId.String()},
			":recomputeAfter": &types.AttributeValueMemberS{Value: formatSummaryTime(recomputeAfter)},
			":updatedAt":      &types.AttributeValueMemberS{Value: formatSummaryTime(now)},
		},
	})
	if err == nil {
		return nil
	}
	if !errors.As(err, &conditional) {
		return err
	}
	_, err = r.client.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName:           aws.String(r.tableName),
		Key:                 summaryKey(userId),
		UpdateExpression:    aws.String("SET userId = :userId, dirtySince = :dirtySince, recomputeAfter = :recomputeAfter, updatedAt = :updatedAt"),
		ConditionExpression: aws.String("attribute_not_exists(dirtySince)"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":userId":         &types.AttributeValueMemberS{Value: userId.String()},
			":dirtySince":     &types.AttributeValueMemberS{Value: formatSummaryTime(now)},
			":recomputeAfter": &types.AttributeValueMemberS{Value: formatSummaryTime(recomputeAfter)},
			":updatedAt":      &types.AttributeValueMemberS{Value: formatSummaryTime(now)},
		},
	})
	return err
}

func (r *SummaryDynamoRepository) TryAcquireRecomputeLock(ctx context.Context, userId valueobject.UserId, now time.Time, lockUntil time.Time) (bool, *ports.PersistedSummary, error) {
	out, err := r.client.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName:           aws.String(r.tableName),
		Key:                 summaryKey(userId),
		UpdateExpression:    aws.String("SET recomputeInFlightUntil = :lockUntil, updatedAt = :updatedAt"),
		ConditionExpression: aws.String("attribute_exists(dirtySince) AND (attribute_not_exists(recomputeInFlightUntil) OR recomputeInFlightUntil < :now)"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":lockUntil": &types.AttributeValueMemberS{Value: formatSummaryTime(lockUntil)},
			":now":       &types.AttributeValueMemberS{Value: formatSummaryTime(now)},
			":updatedAt": &types.AttributeValueMemberS{Value: formatSummaryTime(now)},
		},
		ReturnValues: types.ReturnValueAllNew,
	})
	if err != nil {
		var conditional *types.ConditionalCheckFailedException
		if errors.As(err, &conditional) {
			return false, nil, nil
		}
		return false, nil, err
	}
	var rec summaryRecord
	if err := attributevalue.UnmarshalMap(out.Attributes, &rec); err != nil {
		return false, nil, err
	}
	summary, err := rec.toPersisted()
	if err != nil {
		return false, nil, err
	}
	return true, summary, nil
}
