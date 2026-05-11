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

func TestSeriesHandler_HandleSearch_Success(t *testing.T) {
	mockClient := new(MockSeriesGetter)
	mockClient.On("Search", mock.Anything, "test", 10, "pt-BR").Return(&clients.SearchResponse{
		Items: []clients.SearchResult{{TmdbID: 1, Title: "Test Show"}},
		Query: "test", Count: 1,
	}, nil)

	h := &SeriesHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		QueryStringParameters: map[string]string{"q": "test"},
	}

	resp, err := h.HandleSearch(context.Background(), req, "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestSeriesHandler_HandleSearch_MissingQuery(t *testing.T) {
	h := &SeriesHandler{log: &mockLogger{}}
	resp, _ := h.HandleSearch(context.Background(), events.APIGatewayV2HTTPRequest{
		QueryStringParameters: map[string]string{},
	}, "pt-BR")
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestSeriesHandler_HandleSearch_ClientError(t *testing.T) {
	mockClient := new(MockSeriesGetter)
	mockClient.On("Search", mock.Anything, "test", 10, "pt-BR").Return(nil, assert.AnError)
	h := &SeriesHandler{client: mockClient, log: &mockLogger{}}

	req := events.APIGatewayV2HTTPRequest{
		QueryStringParameters: map[string]string{"q": "test"},
	}
	resp, _ := h.HandleSearch(context.Background(), req, "pt-BR")
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}

func TestSeriesHandler_HandleGet_Success(t *testing.T) {
	mockClient := new(MockSeriesGetter)
	mockClient.On("Get", mock.Anything, "s-1", "pt-BR").Return(&clients.Series{
		SeriesID: "s-1", Title: "Test Series",
	}, nil)

	h := &SeriesHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		PathParameters: map[string]string{"id": "s-1"},
	}

	resp, err := h.HandleGet(context.Background(), req, "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestSeriesHandler_HandleGet_MissingID(t *testing.T) {
	h := &SeriesHandler{log: &mockLogger{}}
	resp, _ := h.HandleGet(context.Background(), events.APIGatewayV2HTTPRequest{
		PathParameters: map[string]string{},
	}, "pt-BR")
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestSeriesHandler_HandleGet_ClientError(t *testing.T) {
	mockClient := new(MockSeriesGetter)
	mockClient.On("Get", mock.Anything, "s-1", "pt-BR").Return(nil, assert.AnError)
	h := &SeriesHandler{client: mockClient, log: &mockLogger{}}

	req := events.APIGatewayV2HTTPRequest{
		PathParameters: map[string]string{"id": "s-1"},
	}
	resp, _ := h.HandleGet(context.Background(), req, "pt-BR")
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}

func TestNewSeriesHandler(t *testing.T) {
	h := NewSeriesHandler(nil, &mockLogger{})
	assert.NotNil(t, h)
}

func TestSeriesHandler_internalError(t *testing.T) {
	h := &SeriesHandler{log: &mockLogger{}}
	resp := h.internalError("test msg", assert.AnError)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}

func TestSeriesHandler_HandleSearch_ValidLimit(t *testing.T) {
	mockClient := new(MockSeriesGetter)
	mockClient.On("Search", mock.Anything, "test", 5, "pt-BR").Return(&clients.SearchResponse{
		Items: []clients.SearchResult{}, Query: "test", Count: 0,
	}, nil)

	h := &SeriesHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		QueryStringParameters: map[string]string{"q": "test", "limit": "5"},
	}
	resp, err := h.HandleSearch(context.Background(), req, "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestSeriesHandler_HandleSearch_InvalidLimit(t *testing.T) {
	mockClient := new(MockSeriesGetter)
	mockClient.On("Search", mock.Anything, "test", 10, "pt-BR").Return(&clients.SearchResponse{
		Items: []clients.SearchResult{}, Query: "test", Count: 0,
	}, nil)

	h := &SeriesHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		QueryStringParameters: map[string]string{"q": "test", "limit": "invalid"},
	}
	resp, err := h.HandleSearch(context.Background(), req, "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}
