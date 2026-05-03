package application

import (
	"context"
	"math/rand"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestRecommendationUseCase_Success(t *testing.T) {
	mockClient := new(MockUserTrackingClient)
	mockClient.On("GetWantToWatchList", mock.Anything, "user-1", "token").Return([]string{"s1", "s2", "s3"}, nil)

	uc := NewRecommendationUseCase(mockClient, rand.New(rand.NewSource(42)))
	output, err := uc.Execute(context.Background(), NextRecommendationInput{UserId: "user-1", AuthToken: "token"})

	assert.NoError(t, err)
	assert.NotNil(t, output)
	assert.Contains(t, []string{"s1", "s2", "s3"}, output.SeriesId)
	mockClient.AssertExpectations(t)
}

func TestRecommendationUseCase_EmptyList(t *testing.T) {
	mockClient := new(MockUserTrackingClient)
	mockClient.On("GetWantToWatchList", mock.Anything, "user-1", "").Return([]string{}, nil)

	uc := NewRecommendationUseCase(mockClient, rand.New(rand.NewSource(0)))
	output, err := uc.Execute(context.Background(), NextRecommendationInput{UserId: "user-1"})

	assert.NoError(t, err)
	assert.Nil(t, output)
	mockClient.AssertExpectations(t)
}

func TestRecommendationUseCase_ClientError(t *testing.T) {
	mockClient := new(MockUserTrackingClient)
	mockClient.On("GetWantToWatchList", mock.Anything, "user-1", "").Return(nil, assert.AnError)

	uc := NewRecommendationUseCase(mockClient, rand.New(rand.NewSource(0)))
	_, err := uc.Execute(context.Background(), NextRecommendationInput{UserId: "user-1"})

	assert.Error(t, err)
	mockClient.AssertExpectations(t)
}

func TestRecommendationUseCase_SingleResult(t *testing.T) {
	mockClient := new(MockUserTrackingClient)
	mockClient.On("GetWantToWatchList", mock.Anything, "user-1", "").Return([]string{"only-series"}, nil)

	uc := NewRecommendationUseCase(mockClient, rand.New(rand.NewSource(0)))
	output, err := uc.Execute(context.Background(), NextRecommendationInput{UserId: "user-1"})

	assert.NoError(t, err)
	assert.Equal(t, "only-series", output.SeriesId)
}
