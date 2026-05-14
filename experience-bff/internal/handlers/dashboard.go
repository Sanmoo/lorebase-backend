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
	Build(ctx context.Context, userID string, pageSize int, authToken string, locale string, mediaType string) (*dto.DashboardResponse, error)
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
func (h *DashboardHandler) Handle(ctx context.Context, request events.APIGatewayV2HTTPRequest, locale string) (events.APIGatewayV2HTTPResponse, error) {
	userID := ""
	authToken := ""
	if request.RequestContext.Authorizer != nil && request.RequestContext.Authorizer.JWT != nil {
		userID = request.RequestContext.Authorizer.JWT.Claims["sub"]
		authToken = request.RequestContext.Authorizer.JWT.Claims["authToken"]
	}
	if userID == "" {
		return httputil.ErrorResponseV2(http.StatusUnauthorized, "UNAUTHORIZED", "missing user identification"), nil
	}

	mediaType := request.QueryStringParameters["mediaType"]
	dashboard, err := h.builder.Build(ctx, userID, 1000, authToken, locale, mediaType)
	if err != nil {
		return h.serviceError("build dashboard failed", err), nil
	}

	body, _ := json.Marshal(dashboard)

	return events.APIGatewayV2HTTPResponse{
		StatusCode: http.StatusOK,
		Body:       string(body),
		Headers:    map[string]string{"Content-Type": "application/json"},
	}, nil
}

func (h *DashboardHandler) internalError(msg string, err error) events.APIGatewayV2HTTPResponse {
	return httputil.InternalErrorResponseV2(h.log, msg, err)
}

func (h *DashboardHandler) serviceError(msg string, err error) events.APIGatewayV2HTTPResponse {
	return httputil.ServiceErrorResponseV2(h.log, msg, err)
}
