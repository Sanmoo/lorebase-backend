package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/lorebase/lorebase-backend/shared/pkg/auth"
	sharedaws "github.com/lorebase/lorebase-backend/shared/pkg/aws"
	httputil "github.com/lorebase/lorebase-backend/shared/pkg/http"
	"github.com/lorebase/lorebase-backend/shared/pkg/i18n"
	"github.com/lorebase/lorebase-backend/shared/pkg/logger"
	"github.com/lorebase/lorebase-backend/recommendation/internal/clients"
	"github.com/lorebase/lorebase-backend/recommendation/internal/handlers"
	"github.com/lorebase/lorebase-backend/recommendation/locales"
)

var (
	log                     *logger.Logger
	recommendationHandler   *handlers.RecommendationHandler
)

func init() {
	log = logger.New("recommendation")

	ctx := context.Background()

	// Load AWS config
	cfg, err := config.LoadDefaultConfig(ctx,
		config.WithRegion(getEnv("AWS_REGION", "us-east-1")),
	)
	if err != nil {
		log.Error("Failed to load AWS config", err, nil)
		os.Exit(1)
	}

	// Get UserTracking service URL
	userTrackingURL := os.Getenv("USER_TRACKING_URL")
	if userTrackingURL == "" {
		log.Error("USER_TRACKING_URL environment variable is required", nil, nil)
		os.Exit(1)
	}

	// Initialize Lambda client
	lambdaClient, err := sharedaws.NewLambdaClient(cfg)
	if err != nil {
		log.Error("Failed to create Lambda client", err, nil)
		os.Exit(1)
	}

	// Initialize UserTracking client
	userTrackingClient := clients.NewUserTrackingClient(lambdaClient, userTrackingURL)

	// Initialize i18n bundle
	bundle, err := i18n.New(locales.FS, "*.json")
	if err != nil {
		log.Error("failed to load i18n bundle", err, nil)
	}

	// Initialize recommendation handler
	recommendationHandler = handlers.NewRecommendationHandler(userTrackingClient, log, bundle)

	log.Info("Dependencies initialized successfully", map[string]interface{}{
		"userTrackingOK": userTrackingClient != nil,
	})
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func handler(ctx context.Context, request events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	log.Info("Received request", map[string]interface{}{
		"path":   request.RawPath,
		"method": request.RequestContext.HTTP.Method,
	})

	// Extract and validate JWT
	userId, authToken, err := extractAuth(request)
	if err != nil {
		log.Error("auth failed", err, nil)
		return httputil.ErrorResponseV2(http.StatusUnauthorized, "UNAUTHORIZED", "Invalid or expired token"), nil
	}

	// Inject into request context for handlers
	request.RequestContext.Authorizer = &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{
		JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{
			Claims: map[string]string{
				"userId":    userId,
				"authToken": authToken,
			},
		},
	}

	// Route handling
	switch request.RequestContext.HTTP.Method {
	case "GET":
		if request.RawPath == "/recommendation/next" {
			return recommendationHandler.HandleNextRecommendation(ctx, request)
		}
		return httputil.ErrorResponseV2(http.StatusNotFound, "NOT_FOUND", "Path not found"), nil
	default:
		return httputil.ErrorResponseV2(http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Method not allowed"), nil
	}
}

func extractAuth(request events.APIGatewayV2HTTPRequest) (string, string, error) {
	authHeader := request.Headers["authorization"]
	if authHeader == "" {
		authHeader = request.Headers["Authorization"]
	}

	if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") && !strings.HasPrefix(authHeader, "bearer ") {
		if xfa := request.Headers["x-forwarded-authorization"]; xfa != "" {
			authHeader = xfa
		}
	}

	if authHeader == "" {
		if request.RequestContext.Authorizer != nil && request.RequestContext.Authorizer.JWT != nil {
			if uid := request.RequestContext.Authorizer.JWT.Claims["sub"]; uid != "" {
				return uid, "", nil
			}
		}
		return "", "", errors.New("missing authorization header")
	}

	tokenString := strings.TrimPrefix(authHeader, "Bearer ")
	tokenString = strings.TrimPrefix(tokenString, "bearer ")

	claims, err := auth.ValidateToken(tokenString)
	if err != nil {
		return "", "", fmt.Errorf("invalid token: %w", err)
	}

	return claims.Sub, tokenString, nil
}

func main() {
	lambda.Start(handler)
}
