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

func TestRecommendationHandler_Handle_Success(t *testing.T) {
	mockRec := new(MockRecGetter)
	mockSeries := new(MockSeriesGetter)
	mockRec.On("GetNextRecommendation", mock.Anything, "u1", "tok", "pt-BR").
		Return(&clients.Recommendation{SeriesID: "s-1", RecommendedAt: "now"}, nil)
	mockSeries.On("Get", mock.Anything, "s-1", "pt-BR").
		Return(&clients.Series{SeriesID: "s-1", Title: "Test Series"}, nil)

	h := &RecommendationHandler{client: mockRec, seriesCatalogClient: mockSeries, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: map[string]string{"sub": "u1", "authToken": "tok"}}},
		},
	}
	resp, err := h.Handle(context.Background(), req, "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestRecommendationHandler_Handle_NoUser(t *testing.T) {
	h := &RecommendationHandler{log: &mockLogger{}}
	resp, _ := h.Handle(context.Background(), events.APIGatewayV2HTTPRequest{}, "pt-BR")
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestRecommendationHandler_Handle_RecError(t *testing.T) {
	mockRec := new(MockRecGetter)
	mockRec.On("GetNextRecommendation", mock.Anything, "u1", "", "pt-BR").Return(nil, assert.AnError)
	h := &RecommendationHandler{client: mockRec, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: map[string]string{"sub": "u1"}}},
		},
	}
	resp, _ := h.Handle(context.Background(), req, "pt-BR")
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}

func TestRecommendationHandler_Handle_SeriesGetFails(t *testing.T) {
	mockRec := new(MockRecGetter)
	mockSeries := new(MockSeriesGetter)
	mockRec.On("GetNextRecommendation", mock.Anything, "u1", "", "pt-BR").
		Return(&clients.Recommendation{SeriesID: "s-1", RecommendedAt: "now"}, nil)
	mockSeries.On("Get", mock.Anything, "s-1", "pt-BR").Return(nil, assert.AnError)

	h := &RecommendationHandler{client: mockRec, seriesCatalogClient: mockSeries, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: map[string]string{"sub": "u1"}}},
		},
	}
	resp, err := h.Handle(context.Background(), req, "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestNewRecommendationHandler(t *testing.T) {
	h := NewRecommendationHandler(nil, nil, &mockLogger{})
	assert.NotNil(t, h)
}

func TestRecommendationHandler_internalError(t *testing.T) {
	h := &RecommendationHandler{log: &mockLogger{}}
	resp := h.internalError("test msg", assert.AnError)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}
