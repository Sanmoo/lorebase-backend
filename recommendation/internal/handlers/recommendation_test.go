package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/aws/aws-lambda-go/events"
	"github.com/lorebase/lorebase-backend/recommendation/internal/application"
	"github.com/lorebase/lorebase-backend/recommendation/locales"
	"github.com/lorebase/lorebase-backend/shared/pkg/i18n"
	"github.com/lorebase/lorebase-backend/shared/pkg/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestNewRecommendationHandler(t *testing.T) {
	h := NewRecommendationHandler(nil, logger.New("test"), nil)
	assert.NotNil(t, h)
}

func TestHandleNextRecommendation_Success(t *testing.T) {
	mockUC := new(MockRecommendationUseCase)
	mockUC.On("Execute", mock.Anything, application.NextRecommendationInput{UserId: "u1", AuthToken: "tok"}).
		Return(&application.NextRecommendationOutput{SeriesId: "s-1"}, nil)

	h := &RecommendationHandler{useCase: mockUC, log: logger.New("t")}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{
				JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{
					Claims: map[string]string{"userId": "u1", "authToken": "tok"},
				},
			},
		},
	}

	resp, err := h.HandleNextRecommendation(context.Background(), req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var body RecommendationResponse
	json.Unmarshal([]byte(resp.Body), &body)
	assert.Equal(t, "s-1", body.SeriesId)
}

func TestHandleNextRecommendation_MissingUser(t *testing.T) {
	h := &RecommendationHandler{log: logger.New("t")}
	resp, err := h.HandleNextRecommendation(context.Background(), events.APIGatewayV2HTTPRequest{})
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestHandleNextRecommendation_UseCaseError(t *testing.T) {
	mockUC := new(MockRecommendationUseCase)
	mockUC.On("Execute", mock.Anything, mock.Anything).Return(nil, assert.AnError)
	h := &RecommendationHandler{useCase: mockUC, log: logger.New("t")}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{
				JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{
					Claims: map[string]string{"userId": "u1"},
				},
			},
		},
	}
	resp, _ := h.HandleNextRecommendation(context.Background(), req)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}

func TestHandleNextRecommendation_EmptyList(t *testing.T) {
	mockUC := new(MockRecommendationUseCase)
	mockUC.On("Execute", mock.Anything, mock.Anything).Return(nil, nil)
	h := &RecommendationHandler{useCase: mockUC, log: logger.New("t")}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{
				JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{
					Claims: map[string]string{"userId": "u1"},
				},
			},
		},
	}
	resp, _ := h.HandleNextRecommendation(context.Background(), req)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
}

func TestHandleNextRecommendation_WithLocale(t *testing.T) {
	bundle, err := i18n.New(locales.FS, "*.json")
	require.NoError(t, err)

	mockUC := new(MockRecommendationUseCase)
	mockUC.On("Execute", mock.Anything, application.NextRecommendationInput{UserId: "u1", AuthToken: "tok"}).
		Return(&application.NextRecommendationOutput{SeriesId: "s-1", Reason: "reason.from_watchlist"}, nil)

	h := &RecommendationHandler{useCase: mockUC, log: logger.New("t"), bundle: bundle}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{
				JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{
					Claims: map[string]string{"userId": "u1", "authToken": "tok"},
				},
			},
		},
		Headers: map[string]string{"Accept-Language": "en-US"},
	}

	resp, err := h.HandleNextRecommendation(context.Background(), req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var body RecommendationResponse
	json.Unmarshal([]byte(resp.Body), &body)
	assert.Equal(t, "s-1", body.SeriesId)
	assert.Equal(t, "From your Want to Watch list", body.Reason)
}

func TestHandleNextRecommendation_WithNonLocaleHeaders(t *testing.T) {
	mockUC := new(MockRecommendationUseCase)
	mockUC.On("Execute", mock.Anything, application.NextRecommendationInput{UserId: "u1", AuthToken: "tok"}).
		Return(&application.NextRecommendationOutput{SeriesId: "s-2"}, nil)

	h := &RecommendationHandler{useCase: mockUC, log: logger.New("t")}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{
				JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{
					Claims: map[string]string{"userId": "u1", "authToken": "tok"},
				},
			},
		},
		Headers: map[string]string{"Content-Type": "application/json"},
	}

	resp, err := h.HandleNextRecommendation(context.Background(), req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var body RecommendationResponse
	json.Unmarshal([]byte(resp.Body), &body)
	assert.Equal(t, "s-2", body.SeriesId)
}
