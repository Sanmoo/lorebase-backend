package application

import (
	"context"
	"github.com/stretchr/testify/mock"
)

type MockUserTrackingClient struct {
	mock.Mock
}

func (m *MockUserTrackingClient) GetWantToWatchList(ctx context.Context, userId string, authToken string) ([]string, error) {
	args := m.Called(ctx, userId, authToken)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]string), args.Error(1)
}
