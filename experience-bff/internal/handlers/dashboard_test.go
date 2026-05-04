package handlers

import (
	"context"
	"net/http"
	"testing"

	"github.com/aws/aws-lambda-go/events"
	"github.com/lorebase/lorebase-backend/experience-bff/internal/dto"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestDashboardHandler_Handle_Success(t *testing.T) {
	mb := new(MockDashboardBuilder)
	mb.On("Build", mock.Anything, "u1", 10, "tok").Return(&dto.DashboardResponse{}, nil)
	h := &DashboardHandler{builder: mb, log: &mockLogger{}}

	req := events.APIGatewayProxyRequest{
		RequestContext: events.APIGatewayProxyRequestContext{
			Authorizer: map[string]interface{}{"userId": "u1", "authToken": "tok"},
		},
	}
	resp, err := h.Handle(context.Background(), req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestDashboardHandler_Handle_NoUser(t *testing.T) {
	h := &DashboardHandler{log: &mockLogger{}}
	resp, _ := h.Handle(context.Background(), events.APIGatewayProxyRequest{})
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestDashboardHandler_Handle_BuilderError(t *testing.T) {
	mb := new(MockDashboardBuilder)
	mb.On("Build", mock.Anything, "u1", 10, "").Return(nil, assert.AnError)
	h := &DashboardHandler{builder: mb, log: &mockLogger{}}

	req := events.APIGatewayProxyRequest{
		RequestContext: events.APIGatewayProxyRequestContext{
			Authorizer: map[string]interface{}{"userId": "u1"},
		},
	}
	resp, _ := h.Handle(context.Background(), req)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}

func TestDashboardHandler_NewDashboardHandler(t *testing.T) {
	h := NewDashboardHandler(nil, &mockLogger{})
	assert.NotNil(t, h)
}

func TestDashboardHandler_internalError(t *testing.T) {
	h := &DashboardHandler{log: &mockLogger{}}
	resp := h.internalError("test msg", assert.AnError)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}
