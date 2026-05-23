package infrastructure

import (
	"context"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type mockSQSClient struct{ mock.Mock }

func (m *mockSQSClient) SendMessage(ctx context.Context, in *sqs.SendMessageInput, optFns ...func(*sqs.Options)) (*sqs.SendMessageOutput, error) {
	args := m.Called(ctx, in)
	return args.Get(0).(*sqs.SendMessageOutput), args.Error(1)
}

func TestSummaryRefreshQueue_EnqueueSummaryRefresh(t *testing.T) {
	mc := new(mockSQSClient)
	q := NewSQSSummaryRefreshQueue(mc, "queue-url")
	mc.On("SendMessage", mock.Anything, mock.MatchedBy(func(in *sqs.SendMessageInput) bool {
		return *in.QueueUrl == "queue-url" && in.DelaySeconds == int32(30) && assert.JSONEq(t, `{"userId":"u1"}`, *in.MessageBody)
	})).Return(&sqs.SendMessageOutput{}, nil).Once()
	require.NoError(t, q.EnqueueSummaryRefresh(context.Background(), valueobject.NewUserId("u1"), 30))
	mc.AssertExpectations(t)
}

func TestSummaryRefreshQueue_EnqueueSummaryRefreshReturnsSendError(t *testing.T) {
	mc := new(mockSQSClient)
	q := NewSQSSummaryRefreshQueue(mc, "queue-url")
	mc.On("SendMessage", mock.Anything, mock.Anything).Return(&sqs.SendMessageOutput{}, assert.AnError).Once()
	require.ErrorIs(t, q.EnqueueSummaryRefresh(context.Background(), valueobject.NewUserId("u1"), 30), assert.AnError)
	mc.AssertExpectations(t)
}

func TestSummaryRefreshQueue_EnqueueSummaryRefreshReturnsMarshalError(t *testing.T) {
	originalMarshal := marshalSummaryRefreshMessage
	marshalSummaryRefreshMessage = func(v any) ([]byte, error) {
		return nil, assert.AnError
	}
	t.Cleanup(func() { marshalSummaryRefreshMessage = originalMarshal })

	mc := new(mockSQSClient)
	q := NewSQSSummaryRefreshQueue(mc, "queue-url")

	require.ErrorIs(t, q.EnqueueSummaryRefresh(context.Background(), valueobject.NewUserId("u1"), 30), assert.AnError)
	mc.AssertNotCalled(t, "SendMessage", mock.Anything, mock.Anything)
}
