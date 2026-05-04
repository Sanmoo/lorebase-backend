package handlers

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/aws/aws-lambda-go/events"
	"github.com/lorebase/lorebase-backend/experience-bff/internal/aggregator"
	"github.com/lorebase/lorebase-backend/experience-bff/internal/dto"
	httputil "github.com/lorebase/lorebase-backend/shared/pkg/http"
)

// DashboardBuilder aggregator builder interface
type DashboardBuilder interface {
	Build(ctx context.Context, userID string, pageSize int, authToken string) (*dto.DashboardResponse, error)
}

// DashboardHandler handles dashboard-related requests
type DashboardHandler struct {
	builder DashboardBuilder
	log     httputil.Logger
}

// NewDashboardHandler creates a new DashboardHandler
func NewDashboardHandler(builder *aggregator.DashboardBuilder, log httputil.Logger) *DashboardHandler {
	return &DashboardHandler{builder: builder, log: log}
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
		return h.serviceError("build dashboard failed", err), nil
	}

	body, err := json.Marshal(dashboard)
	if err != nil {
		return h.internalError("marshal dashboard failed", err), nil
	}

	return events.APIGatewayProxyResponse{
		StatusCode: http.StatusOK,
		Body:       string(body),
		Headers:    map[string]string{"Content-Type": "application/json"},
	}, nil
}

func (h *DashboardHandler) internalError(msg string, err error) events.APIGatewayProxyResponse {
	return httputil.InternalErrorResponse(h.log, msg, err)
}

func (h *DashboardHandler) serviceError(msg string, err error) events.APIGatewayProxyResponse {
	return httputil.ServiceErrorResponse(h.log, msg, err)
}
