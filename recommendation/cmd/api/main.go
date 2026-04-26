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
	"github.com/lorebase/lorebase-backend/shared/pkg/logger"
	"github.com/lorebase/lorebase-backend/recommendation/internal/clients"
	"github.com/lorebase/lorebase-backend/recommendation/internal/handlers"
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

	// Get UserTracking Lambda function name and local URL
	userTrackingFn := os.Getenv("USER_TRACKING_FUNCTION_NAME")
	userTrackingLocalURL := os.Getenv("USER_TRACKING_LOCAL_URL")
	if userTrackingLocalURL == "" {
		userTrackingLocalURL = os.Getenv("USER_TRACKING_URL")
	}
	if userTrackingFn == "" && userTrackingLocalURL == "" {
		log.Error("USER_TRACKING_FUNCTION_NAME or USER_TRACKING_LOCAL_URL environment variable is required", nil, nil)
		os.Exit(1)
	}

	// Initialize Lambda client
	lambdaClient, err := sharedaws.NewLambdaClient(cfg)
	if err != nil {
		log.Error("Failed to create Lambda client", err, nil)
		os.Exit(1)
	}

	// Initialize UserTracking client
	userTrackingClient := clients.NewUserTrackingClient(lambdaClient, userTrackingFn, userTrackingLocalURL)

	// Initialize recommendation handler
	recommendationHandler = handlers.NewRecommendationHandler(userTrackingClient, log)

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

func handler(ctx context.Context, request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	log.Info("Received request", map[string]interface{}{
		"path":   request.Path,
		"method": request.HTTPMethod,
	})

	// Extract and validate JWT
	userId, authToken, err := extractAuth(request)
	if err != nil {
		return httputil.ErrorResponse(http.StatusUnauthorized, "UNAUTHORIZED", err.Error()), nil
	}

	// Inject into request context for handlers
	request.RequestContext.Authorizer = map[string]interface{}{
		"userId":    userId,
		"authToken": authToken,
	}

	// Route handling
	switch request.HTTPMethod {
	case "GET":
		if request.Path == "/recommendation/next" {
			return recommendationHandler.HandleNextRecommendation(ctx, request)
		}
		return httputil.ErrorResponse(http.StatusNotFound, "NOT_FOUND", "Path not found"), nil
	default:
		return httputil.ErrorResponse(http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Method not allowed"), nil
	}
}

func extractAuth(request events.APIGatewayProxyRequest) (string, string, error) {
	authHeader := request.Headers["authorization"]
	if authHeader == "" {
		authHeader = request.Headers["Authorization"]
	}

	if authHeader == "" {
		if request.RequestContext.Authorizer != nil {
			if uid, ok := request.RequestContext.Authorizer["userId"].(string); ok && uid != "" {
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
