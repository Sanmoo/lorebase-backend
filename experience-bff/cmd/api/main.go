package main

import (
	"context"
	"net/http"
	"os"
	"strings"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/lorebase/lorebase-backend/experience-bff/internal/aggregator"
	"github.com/lorebase/lorebase-backend/experience-bff/internal/clients"
	"github.com/lorebase/lorebase-backend/experience-bff/internal/handlers"
	"github.com/lorebase/lorebase-backend/experience-bff/internal/middleware"
	sharedaws "github.com/lorebase/lorebase-backend/shared/pkg/aws"
	httputil "github.com/lorebase/lorebase-backend/shared/pkg/http"
	"github.com/lorebase/lorebase-backend/shared/pkg/i18n"
	"github.com/lorebase/lorebase-backend/shared/pkg/logger"
)

var (
	log                  *logger.Logger
	seriesCatalogClient  *clients.SeriesCatalogClient
	userTrackingClient   *clients.UserTrackingClient
	recommendationClient *clients.RecommendationClient
	socialClient         *clients.SocialClient
	gameCatalogClient    *clients.GameCatalogClient
	bookCatalogClient    *clients.BookCatalogClient

	// Handlers
	dashboardHandler      *handlers.DashboardHandler
	seriesHandler         *handlers.SeriesHandler
	movieHandler          *handlers.MovieHandler
	trackingHandler       *handlers.TrackingHandler
	recommendationHandler *handlers.RecommendationHandler
	socialHandler         *handlers.SocialHandler
	gameHandler           *handlers.GameHandler
	bookHandler           *handlers.BookHandler
)

func init() {
	log = logger.New("experience-bff")

	ctx := context.Background()

	// Load AWS config
	cfg, err := config.LoadDefaultConfig(ctx,
		config.WithRegion(getEnv("AWS_REGION", "us-east-1")),
	)
	if err != nil {
		log.Error("Failed to load AWS config", err, nil)
		os.Exit(1)
	}

	// Initialize Lambda client for service-to-service calls
	lambdaClient, err := sharedaws.NewLambdaClient(cfg)
	if err != nil {
		log.Error("Failed to create Lambda client", err, nil)
		os.Exit(1)
	}

	// Get service URLs from environment
	seriesCatalogURL := os.Getenv("SERIES_CATALOG_URL")
	movieCatalogURL := os.Getenv("MOVIE_CATALOG_URL")
	userTrackingURL := os.Getenv("USER_TRACKING_URL")
	recommendationURL := os.Getenv("RECOMMENDATION_URL")
	socialContextURL := os.Getenv("SOCIAL_CONTEXT_URL")
	gameCatalogURL := os.Getenv("GAME_CATALOG_URL")
	bookCatalogURL := os.Getenv("BOOK_CATALOG_URL")

	// Initialize clients
	if seriesCatalogURL != "" {
		seriesCatalogClient = clients.NewSeriesCatalogClient(lambdaClient, seriesCatalogURL)
	}
	if movieCatalogURL != "" {
		movieCatalogClient := clients.NewMovieCatalogClient(lambdaClient, movieCatalogURL)
		movieHandler = handlers.NewMovieHandler(movieCatalogClient, log)
	}
	if userTrackingURL != "" {
		userTrackingClient = clients.NewUserTrackingClient(lambdaClient, userTrackingURL)
	}
	if recommendationURL != "" {
		recommendationClient = clients.NewRecommendationClient(lambdaClient, recommendationURL)
	}

	// Initialize aggregator
	dashboardBuilder := aggregator.NewDashboardBuilder(userTrackingClient, recommendationClient)

	// Initialize handlers
	dashboardHandler = handlers.NewDashboardHandler(dashboardBuilder, log)
	seriesHandler = handlers.NewSeriesHandler(seriesCatalogClient, log)
	trackingHandler = handlers.NewTrackingHandler(userTrackingClient, log)
	recommendationHandler = handlers.NewRecommendationHandler(recommendationClient, seriesCatalogClient, log)

	if socialContextURL != "" {
		socialClient = clients.NewSocialClient(lambdaClient, socialContextURL)
		socialHandler = handlers.NewSocialHandler(socialClient, log)
	}
	if gameCatalogURL != "" {
		gameCatalogClient = clients.NewGameCatalogClient(lambdaClient, gameCatalogURL)
		gameHandler = handlers.NewGameHandler(gameCatalogClient, log)
	}
	if bookCatalogURL != "" {
		bookCatalogClient = clients.NewBookCatalogClient(lambdaClient, bookCatalogURL)
		bookHandler = handlers.NewBookHandler(bookCatalogClient, log)
	}

	log.Info("Dependencies initialized successfully", map[string]interface{}{
		"seriesCatalogOK":  seriesCatalogClient != nil,
		"userTrackingOK":   userTrackingClient != nil,
		"recommendationOK": recommendationClient != nil,
		"socialOK":         socialClient != nil,
		"gameCatalogOK":    gameCatalogClient != nil,
		"bookCatalogOK":    bookCatalogClient != nil,
	})
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func redactHeaderValue(value string) string {
	if value == "" {
		return ""
	}
	return "[REDACTED]"
}

func resolveLocale(request events.APIGatewayV2HTTPRequest) string {
	locale := request.Headers["accept-language"]
	if locale == "" {
		locale = request.Headers["Accept-Language"]
	}
	if locale == "" {
		return "pt-BR"
	}
	return i18n.ParseAcceptLanguage(locale, "pt-BR", "pt-BR", "en-US", "es")
}

func handler(ctx context.Context, request events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	log.Info("Received request", map[string]interface{}{
		"path":                  request.RawPath,
		"method":                request.RequestContext.HTTP.Method,
		"version":               request.Version,
		"routeKey":              request.RouteKey,
		"rawQuery":              request.RawQueryString,
		"pathParameters":        request.PathParameters,
		"query":                 request.QueryStringParameters,
		"headers.authorization": redactHeaderValue(request.Headers["authorization"]),
		"headers.Authorization": redactHeaderValue(request.Headers["Authorization"]),
	})

	// Handle CORS preflight (before auth — browsers don't send auth on OPTIONS)
	if corsResponse, handled := middleware.HandleCORS(request); handled {
		return corsResponse, nil
	}

	origin := middleware.GetOrigin(request)

	// Extract and validate JWT token
	userId, authToken, err := middleware.ExtractAuth(request)
	if err != nil {
		log.Error("auth failed", err, nil)
		return middleware.ApplyCORSHeaders(
			httputil.ErrorResponseV2(http.StatusUnauthorized, "UNAUTHORIZED", "Invalid or expired token"),
			origin,
		), nil
	}

	// Add userId and auth token to request context for downstream handlers
	request.RequestContext.Authorizer = &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{
		JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{
			Claims: map[string]string{
				"sub":       userId,
				"authToken": authToken,
			},
		},
	}

	// Route handling based on path and method
	path := request.RawPath
	method := request.RequestContext.HTTP.Method

	locale := resolveLocale(request)

	// Dashboard routes
	if path == "/dashboard" && method == "GET" {
		resp, handlerErr := dashboardHandler.Handle(ctx, request, locale)
		return middleware.ApplyCORSHeaders(resp, origin), handlerErr
	}

	// Movie routes
	if strings.HasPrefix(path, "/movies") {
		if movieHandler == nil {
			return middleware.ApplyCORSHeaders(
				httputil.ErrorResponseV2(503, "SERVICE_UNAVAILABLE", "movie catalog not configured"),
				origin,
			), nil
		}
		if method == "GET" {
			if request.QueryStringParameters["q"] != "" {
				resp, handlerErr := movieHandler.HandleSearch(ctx, request, locale)
				return middleware.ApplyCORSHeaders(resp, origin), handlerErr
			}
			request.PathParameters["id"] = strings.TrimPrefix(path, "/movies/")
			resp, handlerErr := movieHandler.HandleGet(ctx, request, locale)
			return middleware.ApplyCORSHeaders(resp, origin), handlerErr
		}
		return middleware.ApplyCORSHeaders(
			httputil.ErrorResponseV2(http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed"),
			origin,
		), nil
	}

	// Series routes
	if path == "/series" && method == "GET" {
		resp, handlerErr := seriesHandler.HandleSearch(ctx, request, locale)
		return middleware.ApplyCORSHeaders(resp, origin), handlerErr
	}
	if strings.HasPrefix(path, "/series/") && method == "GET" {
		request.PathParameters["id"] = strings.TrimPrefix(path, "/series/")
		resp, handlerErr := seriesHandler.HandleGet(ctx, request, locale)
		return middleware.ApplyCORSHeaders(resp, origin), handlerErr
	}

	// Game routes
	if strings.HasPrefix(path, "/games") {
		if gameHandler == nil {
			return middleware.ApplyCORSHeaders(
				httputil.ErrorResponseV2(503, "SERVICE_UNAVAILABLE", "game catalog not configured"),
				origin,
			), nil
		}
		if method != "GET" {
			return middleware.ApplyCORSHeaders(
				httputil.ErrorResponseV2(http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed"),
				origin,
			), nil
		}
		if path == "/games" || strings.HasSuffix(path, "/search") || request.QueryStringParameters["q"] != "" {
			resp, handlerErr := gameHandler.HandleSearch(ctx, request, locale)
			return middleware.ApplyCORSHeaders(resp, origin), handlerErr
		}
		request.PathParameters["id"] = strings.TrimPrefix(path, "/games/")
		resp, handlerErr := gameHandler.HandleGet(ctx, request, locale)
		return middleware.ApplyCORSHeaders(resp, origin), handlerErr
	}

	// Book routes
	if strings.HasPrefix(path, "/books") {
		if bookHandler == nil {
			return middleware.ApplyCORSHeaders(
				httputil.ErrorResponseV2(503, "SERVICE_UNAVAILABLE", "book catalog not configured"),
				origin,
			), nil
		}
		if method != "GET" {
			return middleware.ApplyCORSHeaders(
				httputil.ErrorResponseV2(http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed"),
				origin,
			), nil
		}
		if path == "/books" || strings.HasSuffix(path, "/search") || request.QueryStringParameters["q"] != "" {
			resp, handlerErr := bookHandler.HandleSearch(ctx, request, locale)
			return middleware.ApplyCORSHeaders(resp, origin), handlerErr
		}
		request.PathParameters["id"] = strings.TrimPrefix(path, "/books/")
		resp, handlerErr := bookHandler.HandleGet(ctx, request, locale)
		return middleware.ApplyCORSHeaders(resp, origin), handlerErr
	}

	// Tracking routes
	if path == "/tracking" {
		switch method {
		case "GET":
			resp, handlerErr := trackingHandler.HandleList(ctx, request, locale)
			return middleware.ApplyCORSHeaders(resp, origin), handlerErr
		case "POST":
			resp, handlerErr := trackingHandler.HandleCreate(ctx, request, locale)
			return middleware.ApplyCORSHeaders(resp, origin), handlerErr
		}
	}
	if strings.HasPrefix(path, "/tracking/") {
		request.PathParameters["id"] = strings.TrimPrefix(path, "/tracking/")
		switch method {
		case "GET":
			resp, handlerErr := trackingHandler.HandleGet(ctx, request, locale)
			return middleware.ApplyCORSHeaders(resp, origin), handlerErr
		case "PUT":
			resp, handlerErr := trackingHandler.HandleUpdate(ctx, request, locale)
			return middleware.ApplyCORSHeaders(resp, origin), handlerErr
		case "DELETE":
			resp, handlerErr := trackingHandler.HandleDelete(ctx, request, locale)
			return middleware.ApplyCORSHeaders(resp, origin), handlerErr
		}
	}

	// Recommendation routes
	if path == "/recommendation/next" && method == "GET" {
		resp, handlerErr := recommendationHandler.Handle(ctx, request, locale)
		return middleware.ApplyCORSHeaders(resp, origin), handlerErr
	}

	// Social routes
	if socialHandler != nil {
		// /profiles/* → public profile social endpoints
		if path == "/profiles" || strings.HasPrefix(path, "/profiles/") {
			if strings.HasSuffix(path, "/activity") && method == "GET" {
				resp, handlerErr := socialHandler.HandleGetProfileActivity(ctx, request, locale)
				return middleware.ApplyCORSHeaders(resp, origin), handlerErr
			}
			if strings.HasSuffix(path, "/affinity") && method == "GET" {
				resp, handlerErr := socialHandler.HandleGetProfileAffinity(ctx, request, locale)
				return middleware.ApplyCORSHeaders(resp, origin), handlerErr
			}
			if strings.HasSuffix(path, "/lists") && method == "GET" {
				resp, handlerErr := socialHandler.HandleGetProfileLists(ctx, request, locale)
				return middleware.ApplyCORSHeaders(resp, origin), handlerErr
			}
		}
		// /users/* → profile, avatar, follow, following, followers
		if path == "/users" || strings.HasPrefix(path, "/users/") {
			if path == "/users/me/avatar" && method == "PUT" {
				resp, handlerErr := socialHandler.HandleUpdateAvatar(ctx, request, locale)
				return middleware.ApplyCORSHeaders(resp, origin), handlerErr
			}
			if path == "/users/me/profile" && method == "PUT" {
				resp, handlerErr := socialHandler.HandleUpdateProfile(ctx, request, locale)
				return middleware.ApplyCORSHeaders(resp, origin), handlerErr
			}
			if strings.HasSuffix(path, "/profile") && method == "GET" {
				request.RawPath = strings.TrimSuffix(path, "/profile")
				resp, handlerErr := socialHandler.HandleGetProfile(ctx, request, locale)
				return middleware.ApplyCORSHeaders(resp, origin), handlerErr
			}
			if strings.HasSuffix(path, "/activity") && method == "GET" {
				resp, handlerErr := socialHandler.HandleGetProfileActivity(ctx, request, locale)
				return middleware.ApplyCORSHeaders(resp, origin), handlerErr
			}
			if strings.HasSuffix(path, "/affinity") && method == "GET" {
				resp, handlerErr := socialHandler.HandleGetProfileAffinity(ctx, request, locale)
				return middleware.ApplyCORSHeaders(resp, origin), handlerErr
			}
			if strings.HasSuffix(path, "/lists") && method == "GET" {
				resp, handlerErr := socialHandler.HandleGetProfileLists(ctx, request, locale)
				return middleware.ApplyCORSHeaders(resp, origin), handlerErr
			}
			if strings.HasSuffix(path, "/following") && method == "GET" {
				resp, handlerErr := socialHandler.HandleListFollowing(ctx, request, locale)
				return middleware.ApplyCORSHeaders(resp, origin), handlerErr
			}
			if strings.HasSuffix(path, "/followers") && method == "GET" {
				resp, handlerErr := socialHandler.HandleListFollowers(ctx, request, locale)
				return middleware.ApplyCORSHeaders(resp, origin), handlerErr
			}
			if strings.HasSuffix(path, "/follow") && method == "POST" {
				resp, handlerErr := socialHandler.HandleFollow(ctx, request, locale)
				return middleware.ApplyCORSHeaders(resp, origin), handlerErr
			}
			if strings.HasSuffix(path, "/follow") && method == "DELETE" {
				resp, handlerErr := socialHandler.HandleUnfollow(ctx, request, locale)
				return middleware.ApplyCORSHeaders(resp, origin), handlerErr
			}
			// Profile routes: GET /users/{id} and PUT /users
			if path == "/users" && method == "PUT" {
				resp, handlerErr := socialHandler.HandleUpdateProfile(ctx, request, locale)
				return middleware.ApplyCORSHeaders(resp, origin), handlerErr
			}
			if path != "/users" && path != "/users/" && method == "GET" {
				resp, handlerErr := socialHandler.HandleGetProfile(ctx, request, locale)
				return middleware.ApplyCORSHeaders(resp, origin), handlerErr
			}
		}
		// /feed → getFeed
		if path == "/feed" && method == "GET" {
			resp, handlerErr := socialHandler.HandleGetFeed(ctx, request, locale)
			return middleware.ApplyCORSHeaders(resp, origin), handlerErr
		}
		// /discover → discover
		if path == "/discover" && method == "GET" {
			resp, handlerErr := socialHandler.HandleDiscover(ctx, request, locale)
			return middleware.ApplyCORSHeaders(resp, origin), handlerErr
		}
	}

	return middleware.ApplyCORSHeaders(
		httputil.ErrorResponseV2(http.StatusNotFound, "NOT_FOUND", "Route not found"),
		origin,
	), nil
}

func main() {
	lambda.Start(handler)
}
