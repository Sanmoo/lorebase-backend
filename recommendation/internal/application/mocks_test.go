package application

import (
	"context"
	"github.com/stretchr/testify/mock"
)

type MockUserTrackingClient struct {
	mock.Mock
}

func (m *MockUserTrackingClient) GetListByStatus(ctx context.Context, userId, mediaType, status, authToken string) ([]string, error) {
	args := m.Called(ctx, userId, mediaType, status, authToken)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]string), args.Error(1)
}
