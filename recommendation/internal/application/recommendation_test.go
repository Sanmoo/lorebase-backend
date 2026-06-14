package application

import (
	"context"
	"math/rand"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestRecommendationUseCase_SeriesSelectsFromWantToWatchList(t *testing.T) {
	mockClient := new(MockUserTrackingClient)
	mockClient.On("GetListByStatus", mock.Anything, "user-1", "", "WANT_TO_WATCH", "token").
		Return([]string{"s1", "s2", "s3"}, nil)

	uc := NewRecommendationUseCase(mockClient, rand.New(rand.NewSource(42)))
	output, err := uc.Execute(context.Background(), NextRecommendationInput{UserId: "user-1", AuthToken: "token"})

	assert.NoError(t, err)
	assert.NotNil(t, output)
	assert.Contains(t, []string{"s1", "s2", "s3"}, output.MediaId)
	assert.Equal(t, "SERIES", output.MediaType)
	assert.Equal(t, "reason.from_watchlist", output.Reason)
	mockClient.AssertExpectations(t)
}

func TestRecommendationUseCase_GameSelectsFromWantToPlayList(t *testing.T) {
	mockClient := new(MockUserTrackingClient)
	mockClient.On("GetListByStatus", mock.Anything, "user-1", "GAME", "WANT_TO_PLAY", "token").
		Return([]string{"g1", "g2", "g3"}, nil)

	uc := NewRecommendationUseCase(mockClient, rand.New(rand.NewSource(7)))
	output, err := uc.Execute(context.Background(), NextRecommendationInput{UserId: "user-1", AuthToken: "token", MediaType: "game"})

	assert.NoError(t, err)
	assert.NotNil(t, output)
	assert.Contains(t, []string{"g1", "g2", "g3"}, output.MediaId)
	assert.Equal(t, "GAME", output.MediaType)
	assert.Equal(t, "reason.from_watchlist", output.Reason)
	mockClient.AssertExpectations(t)
}

func TestRecommendationUseCase_EmptyListReturnsNil(t *testing.T) {
	mockClient := new(MockUserTrackingClient)
	mockClient.On("GetListByStatus", mock.Anything, "user-1", "", "WANT_TO_WATCH", "").
		Return([]string{}, nil)

	uc := NewRecommendationUseCase(mockClient, rand.New(rand.NewSource(0)))
	output, err := uc.Execute(context.Background(), NextRecommendationInput{UserId: "user-1"})

	assert.NoError(t, err)
	assert.Nil(t, output)
	mockClient.AssertExpectations(t)
}

func TestRecommendationUseCase_GameEmptyListReturnsNil(t *testing.T) {
	mockClient := new(MockUserTrackingClient)
	mockClient.On("GetListByStatus", mock.Anything, "user-1", "GAME", "WANT_TO_PLAY", "").
		Return([]string{}, nil)

	uc := NewRecommendationUseCase(mockClient, rand.New(rand.NewSource(0)))
	output, err := uc.Execute(context.Background(), NextRecommendationInput{UserId: "user-1", MediaType: "GAME"})

	assert.NoError(t, err)
	assert.Nil(t, output)
	mockClient.AssertExpectations(t)
}

func TestRecommendationUseCase_ClientError(t *testing.T) {
	mockClient := new(MockUserTrackingClient)
	mockClient.On("GetListByStatus", mock.Anything, "user-1", "", "WANT_TO_WATCH", "").
		Return(nil, assert.AnError)

	uc := NewRecommendationUseCase(mockClient, rand.New(rand.NewSource(0)))
	_, err := uc.Execute(context.Background(), NextRecommendationInput{UserId: "user-1"})

	assert.Error(t, err)
	mockClient.AssertExpectations(t)
}

func TestRecommendationUseCase_SingleResult(t *testing.T) {
	mockClient := new(MockUserTrackingClient)
	mockClient.On("GetListByStatus", mock.Anything, "user-1", "", "WANT_TO_WATCH", "").
		Return([]string{"only-series"}, nil)

	uc := NewRecommendationUseCase(mockClient, rand.New(rand.NewSource(0)))
	output, err := uc.Execute(context.Background(), NextRecommendationInput{UserId: "user-1"})

	assert.NoError(t, err)
	assert.Equal(t, "only-series", output.MediaId)
	assert.Equal(t, "SERIES", output.MediaType)
}
