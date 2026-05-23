package infrastructure

import (
	"context"
	"encoding/json"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
)

var marshalSummaryRefreshMessage = json.Marshal

// SQSAPI is the subset of the SQS client used by SQSSummaryRefreshQueue.
type SQSAPI interface {
	SendMessage(ctx context.Context, params *sqs.SendMessageInput, optFns ...func(*sqs.Options)) (*sqs.SendMessageOutput, error)
}

// SQSSummaryRefreshQueue enqueues summary refresh requests to SQS.
type SQSSummaryRefreshQueue struct {
	client   SQSAPI
	queueURL string
}

func NewSQSSummaryRefreshQueue(client SQSAPI, queueURL string) *SQSSummaryRefreshQueue {
	return &SQSSummaryRefreshQueue{client: client, queueURL: queueURL}
}

func (q *SQSSummaryRefreshQueue) EnqueueSummaryRefresh(ctx context.Context, userId valueobject.UserId, delaySeconds int32) error {
	body, err := marshalSummaryRefreshMessage(map[string]string{"userId": userId.String()})
	if err != nil {
		return err
	}
	_, err = q.client.SendMessage(ctx, &sqs.SendMessageInput{
		QueueUrl:     aws.String(q.queueURL),
		MessageBody:  aws.String(string(body)),
		DelaySeconds: delaySeconds,
	})
	return err
}
