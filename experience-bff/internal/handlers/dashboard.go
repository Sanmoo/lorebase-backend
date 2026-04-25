package handlers

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/aws/aws-lambda-go/events"
	"github.com/lorebase/lorebase-backend/experience-bff/internal/aggregator"
	httputil "github.com/lorebase/lorebase-backend/shared/pkg/http"
)

// DashboardHandler handles dashboard-related requests
type DashboardHandler struct {
	builder *aggregator.DashboardBuilder
}

// NewDashboardHandler creates a new DashboardHandler
func NewDashboardHandler(builder *aggregator.DashboardBuilder) *DashboardHandler {
	return &DashboardHandler{builder: builder}
}

// Handle handles GET /dashboard requests
func (h *DashboardHandler) Handle(ctx context.Context, request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	userID := ""
	authToken := ""
	if request.RequestContext.Authorizer != nil {
		if uid, ok := request.RequestContext.Authorizer["userId"].(string); ok {
			userID = uid
		}
		if tok, ok := request.RequestContext.Authorizer["authToken"].(string); ok {
			authToken = tok
		}
	}
	if userID == "" {
		return httputil.ErrorResponse(http.StatusUnauthorized, "UNAUTHORIZED", "missing user identification"), nil
	}

	dashboard, err := h.builder.Build(ctx, userID, 10, authToken)
	if err != nil {
		return httputil.ErrorResponse(http.StatusInternalServerError, "INTERNAL_ERROR", err.Error()), nil
	}

	body, err := json.Marshal(dashboard)
	if err != nil {
		return httputil.ErrorResponse(http.StatusInternalServerError, "INTERNAL_ERROR", err.Error()), nil
	}

	return events.APIGatewayProxyResponse{
		StatusCode: http.StatusOK,
		Body:       string(body),
		Headers:    map[string]string{"Content-Type": "application/json"},
	}, nil
}
