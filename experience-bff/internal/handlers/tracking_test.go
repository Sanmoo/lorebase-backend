package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/aws/aws-lambda-go/events"
	"github.com/lorebase/lorebase-backend/experience-bff/internal/clients"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestTrackingHandler_HandleList_Success(t *testing.T) {
	mockClient := new(MockTrackingOperator)
	mockClient.On("ListTracking", mock.Anything, "u1", "", 1, 10, "tok", "pt-BR").
		Return(&clients.ListTrackingResponse{
			Items: []clients.TrackedSeries{{TrackingID: "t-1", SeriesID: "s-1"}},
			TotalCount: 1, Page: 1, PageSize: 10,
		}, nil)
	h := &TrackingHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: map[string]string{"sub": "u1", "authToken": "tok"}}},
		},
	}
	resp, err := h.HandleList(context.Background(), req, "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestTrackingHandler_HandleList_NoUser(t *testing.T) {
	h := &TrackingHandler{log: &mockLogger{}}
	resp, _ := h.HandleList(context.Background(), events.APIGatewayV2HTTPRequest{}, "pt-BR")
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestTrackingHandler_HandleList_ClientError(t *testing.T) {
	mockClient := new(MockTrackingOperator)
	mockClient.On("ListTracking", mock.Anything, "u1", "", 1, 10, "", "pt-BR").
		Return(nil, assert.AnError)
	h := &TrackingHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: map[string]string{"sub": "u1"}}},
		},
	}
	resp, _ := h.HandleList(context.Background(), req, "pt-BR")
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}

func TestTrackingHandler_HandleList_WithParams(t *testing.T) {
	mockClient := new(MockTrackingOperator)
	mockClient.On("ListTracking", mock.Anything, "u1", "WATCHING", 2, 5, "tok", "pt-BR").
		Return(&clients.ListTrackingResponse{Items: []clients.TrackedSeries{}, TotalCount: 0}, nil)
	h := &TrackingHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: map[string]string{"sub": "u1", "authToken": "tok"}}},
		},
		QueryStringParameters: map[string]string{"status": "WATCHING", "page": "2", "pageSize": "5"},
	}
	resp, _ := h.HandleList(context.Background(), req, "pt-BR")
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestTrackingHandler_HandleList_InvalidPageParams(t *testing.T) {
	mockClient := new(MockTrackingOperator)
	mockClient.On("ListTracking", mock.Anything, "u1", "", 1, 10, "tok", "pt-BR").
		Return(&clients.ListTrackingResponse{Items: []clients.TrackedSeries{}, TotalCount: 0}, nil)
	h := &TrackingHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: map[string]string{"sub": "u1", "authToken": "tok"}}},
		},
		QueryStringParameters: map[string]string{"page": "0", "pageSize": "-1"},
	}
	resp, _ := h.HandleList(context.Background(), req, "pt-BR")
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestTrackingHandler_HandleCreate_Success(t *testing.T) {
	mockClient := new(MockTrackingOperator)
	mockClient.On("StartTracking", mock.Anything, "u1", "s-1", "WANT_TO_WATCH", "tok", "pt-BR").
		Return(&clients.TrackedSeries{TrackingID: "t-1", SeriesID: "s-1"}, nil)
	h := &TrackingHandler{client: mockClient, log: &mockLogger{}}
	body, _ := json.Marshal(CreateTrackingRequest{SeriesID: "s-1"})
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: map[string]string{"sub": "u1", "authToken": "tok"}}},
		},
		Body: string(body),
	}
	resp, err := h.HandleCreate(context.Background(), req, "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
}

func TestTrackingHandler_HandleCreate_NoUser(t *testing.T) {
	h := &TrackingHandler{log: &mockLogger{}}
	resp, _ := h.HandleCreate(context.Background(), events.APIGatewayV2HTTPRequest{}, "pt-BR")
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestTrackingHandler_HandleCreate_InvalidBody(t *testing.T) {
	h := &TrackingHandler{log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: map[string]string{"sub": "u1", "authToken": "tok"}}},
		},
		Body: "invalid json",
	}
	resp, _ := h.HandleCreate(context.Background(), req, "pt-BR")
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestTrackingHandler_HandleCreate_MissingSeriesID(t *testing.T) {
	h := &TrackingHandler{log: &mockLogger{}}
	body, _ := json.Marshal(CreateTrackingRequest{})
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: map[string]string{"sub": "u1", "authToken": "tok"}}},
		},
		Body: string(body),
	}
	resp, _ := h.HandleCreate(context.Background(), req, "pt-BR")
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestTrackingHandler_HandleCreate_ClientError(t *testing.T) {
	mockClient := new(MockTrackingOperator)
	mockClient.On("StartTracking", mock.Anything, "u1", "s-1", "WANT_TO_WATCH", "", "pt-BR").
		Return(nil, assert.AnError)
	h := &TrackingHandler{client: mockClient, log: &mockLogger{}}
	body, _ := json.Marshal(CreateTrackingRequest{SeriesID: "s-1"})
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: map[string]string{"sub": "u1"}}},
		},
		Body: string(body),
	}
	resp, _ := h.HandleCreate(context.Background(), req, "pt-BR")
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}

func TestTrackingHandler_HandleUpdate_Success(t *testing.T) {
	mockClient := new(MockTrackingOperator)
	status := "COMPLETED"
	mockClient.On("UpdateProgress", mock.Anything, "u1", "s-1",
		clients.UpdateProgressRequest{Status: &status}, "tok", "pt-BR").
		Return(&clients.TrackedSeries{TrackingID: "t-1", SeriesID: "s-1"}, nil)
	h := &TrackingHandler{client: mockClient, log: &mockLogger{}}
	body, _ := json.Marshal(UpdateTrackingRequest{Status: &status})
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: map[string]string{"sub": "u1", "authToken": "tok"}}},
		},
		PathParameters: map[string]string{"id": "s-1"},
		Body:           string(body),
	}
	resp, err := h.HandleUpdate(context.Background(), req, "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestTrackingHandler_HandleUpdate_NoUser(t *testing.T) {
	h := &TrackingHandler{log: &mockLogger{}}
	resp, _ := h.HandleUpdate(context.Background(), events.APIGatewayV2HTTPRequest{}, "pt-BR")
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestTrackingHandler_HandleUpdate_MissingID(t *testing.T) {
	h := &TrackingHandler{log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: map[string]string{"sub": "u1", "authToken": "tok"}}},
		},
		PathParameters: map[string]string{},
	}
	resp, _ := h.HandleUpdate(context.Background(), req, "pt-BR")
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestTrackingHandler_HandleUpdate_InvalidBody(t *testing.T) {
	h := &TrackingHandler{log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: map[string]string{"sub": "u1", "authToken": "tok"}}},
		},
		PathParameters: map[string]string{"id": "s-1"},
		Body:           "invalid",
	}
	resp, _ := h.HandleUpdate(context.Background(), req, "pt-BR")
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestTrackingHandler_HandleUpdate_ClientError(t *testing.T) {
	mockClient := new(MockTrackingOperator)
	mockClient.On("UpdateProgress", mock.Anything, "u1", "s-1", mock.Anything, "", "pt-BR").
		Return(nil, assert.AnError)
	h := &TrackingHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: map[string]string{"sub": "u1"}}},
		},
		PathParameters: map[string]string{"id": "s-1"},
		Body:           "{}",
	}
	resp, _ := h.HandleUpdate(context.Background(), req, "pt-BR")
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}

func TestTrackingHandler_HandleDelete_Success(t *testing.T) {
	mockClient := new(MockTrackingOperator)
	mockClient.On("DeleteTracking", mock.Anything, "u1", "s-1", "tok", "pt-BR").Return(nil)
	h := &TrackingHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: map[string]string{"sub": "u1", "authToken": "tok"}}},
		},
		PathParameters: map[string]string{"id": "s-1"},
	}
	resp, err := h.HandleDelete(context.Background(), req, "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, http.StatusNoContent, resp.StatusCode)
}

func TestTrackingHandler_HandleDelete_NoUser(t *testing.T) {
	h := &TrackingHandler{log: &mockLogger{}}
	resp, _ := h.HandleDelete(context.Background(), events.APIGatewayV2HTTPRequest{}, "pt-BR")
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestTrackingHandler_HandleDelete_MissingID(t *testing.T) {
	h := &TrackingHandler{log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: map[string]string{"sub": "u1", "authToken": "tok"}}},
		},
		PathParameters: map[string]string{},
	}
	resp, _ := h.HandleDelete(context.Background(), req, "pt-BR")
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestTrackingHandler_HandleDelete_ClientError(t *testing.T) {
	mockClient := new(MockTrackingOperator)
	mockClient.On("DeleteTracking", mock.Anything, "u1", "s-1", "", "pt-BR").Return(assert.AnError)
	h := &TrackingHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: map[string]string{"sub": "u1"}}},
		},
		PathParameters: map[string]string{"id": "s-1"},
	}
	resp, _ := h.HandleDelete(context.Background(), req, "pt-BR")
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}

func TestNewTrackingHandler(t *testing.T) {
	h := NewTrackingHandler(nil, &mockLogger{})
	assert.NotNil(t, h)
}

func TestTrackingHandler_internalError(t *testing.T) {
	h := &TrackingHandler{log: &mockLogger{}}
	resp := h.internalError("test msg", assert.AnError)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}
