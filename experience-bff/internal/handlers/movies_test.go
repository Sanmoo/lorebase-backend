package handlers

import (
	"context"
	"net/http"
	"testing"

	"github.com/aws/aws-lambda-go/events"
	"github.com/lorebase/lorebase-backend/experience-bff/internal/clients"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type MockMovieGetter struct{ mock.Mock }

func (m *MockMovieGetter) Search(ctx context.Context, query string, limit int, locale string) (*clients.SearchResponse, error) {
	args := m.Called(ctx, query, limit, locale)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*clients.SearchResponse), args.Error(1)
}

func (m *MockMovieGetter) Get(ctx context.Context, movieID string, locale string) (*clients.Movie, error) {
	args := m.Called(ctx, movieID, locale)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*clients.Movie), args.Error(1)
}

func TestMovieHandler_HandleSearch_Success(t *testing.T) {
	mockClient := new(MockMovieGetter)
	mockClient.On("Search", mock.Anything, "test", 10, "pt-BR").Return(&clients.SearchResponse{
		Items: []clients.SearchResult{{TmdbID: 1, Title: "Test Movie"}},
		Query: "test", Count: 1,
	}, nil)

	h := &MovieHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		QueryStringParameters: map[string]string{"q": "test"},
	}

	resp, err := h.HandleSearch(context.Background(), req, "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestMovieHandler_HandleSearch_MissingQuery(t *testing.T) {
	h := &MovieHandler{log: &mockLogger{}}
	resp, _ := h.HandleSearch(context.Background(), events.APIGatewayV2HTTPRequest{
		QueryStringParameters: map[string]string{},
	}, "pt-BR")
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestMovieHandler_HandleSearch_ClientError(t *testing.T) {
	mockClient := new(MockMovieGetter)
	mockClient.On("Search", mock.Anything, "test", 10, "pt-BR").Return(nil, assert.AnError)
	h := &MovieHandler{client: mockClient, log: &mockLogger{}}

	req := events.APIGatewayV2HTTPRequest{
		QueryStringParameters: map[string]string{"q": "test"},
	}
	resp, _ := h.HandleSearch(context.Background(), req, "pt-BR")
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}

func TestMovieHandler_HandleGet_Success(t *testing.T) {
	mockClient := new(MockMovieGetter)
	mockClient.On("Get", mock.Anything, "m-1", "en-US").Return(&clients.Movie{
		MovieId:       "m-1",
		Title:         "Test Movie",
		TmdbID:        27205,
		VoteAverage:   8.4,
		VoteCount:     35000,
		Popularity:    85.0,
		OriginCountry: []string{"US", "UK"},
		Status:        "Released",
	}, nil)

	h := &MovieHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		PathParameters: map[string]string{"id": "m-1"},
	}

	resp, err := h.HandleGet(context.Background(), req, "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Contains(t, resp.Body, `"voteAverage":8.4`)
	assert.Contains(t, resp.Body, `"voteCount":35000`)
	assert.Contains(t, resp.Body, `"popularity":85`)
	assert.Contains(t, resp.Body, `"originCountry":["US","UK"]`)
	assert.Contains(t, resp.Body, `"status":"Released"`)
}

func TestMovieHandler_HandleGet_MissingID(t *testing.T) {
	h := &MovieHandler{log: &mockLogger{}}
	resp, _ := h.HandleGet(context.Background(), events.APIGatewayV2HTTPRequest{
		PathParameters: map[string]string{},
	}, "pt-BR")
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestMovieHandler_HandleGet_ClientError(t *testing.T) {
	mockClient := new(MockMovieGetter)
	mockClient.On("Get", mock.Anything, "m-1", "en-US").Return(nil, assert.AnError)
	h := &MovieHandler{client: mockClient, log: &mockLogger{}}

	req := events.APIGatewayV2HTTPRequest{
		PathParameters: map[string]string{"id": "m-1"},
	}
	resp, _ := h.HandleGet(context.Background(), req, "pt-BR")
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}

func TestMovieHandler_NewMovieHandler(t *testing.T) {
	h := NewMovieHandler(nil, &mockLogger{})
	assert.NotNil(t, h)
}

func TestMovieHandler_HandleSearch_ValidLimit(t *testing.T) {
	mockClient := new(MockMovieGetter)
	mockClient.On("Search", mock.Anything, "test", 5, "pt-BR").Return(&clients.SearchResponse{
		Items: []clients.SearchResult{}, Query: "test", Count: 0,
	}, nil)

	h := &MovieHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		QueryStringParameters: map[string]string{"q": "test", "limit": "5"},
	}
	resp, err := h.HandleSearch(context.Background(), req, "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestMovieHandler_HandleSearch_InvalidLimit(t *testing.T) {
	mockClient := new(MockMovieGetter)
	mockClient.On("Search", mock.Anything, "test", 10, "pt-BR").Return(&clients.SearchResponse{
		Items: []clients.SearchResult{}, Query: "test", Count: 0,
	}, nil)

	h := &MovieHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		QueryStringParameters: map[string]string{"q": "test", "limit": "invalid"},
	}
	resp, err := h.HandleSearch(context.Background(), req, "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestMovieHandler_internalError(t *testing.T) {
	h := &MovieHandler{log: &mockLogger{}}
	resp := h.internalError("test msg", assert.AnError)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}

func TestMovieHandler_HandleGet_NormalizesEnglishLanguage(t *testing.T) {
	mockClient := new(MockMovieGetter)
	h := &MovieHandler{client: mockClient, log: &mockLogger{}}
	mockClient.On("Get", mock.Anything, "m-1", "en-US").Return(&clients.Movie{MovieId: "m-1", TmdbID: 1, Title: "Movie", Language: "en-US"}, nil)
	req := events.APIGatewayV2HTTPRequest{PathParameters: map[string]string{"id": "m-1"}}
	resp, err := h.HandleGet(context.Background(), req, "pt-BR")
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Contains(t, resp.Body, `"language":"en"`)
}
