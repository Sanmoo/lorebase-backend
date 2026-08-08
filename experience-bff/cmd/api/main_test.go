package main

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/golang-jwt/jwt/v5"
	"github.com/lorebase/lorebase-backend/experience-bff/internal/clients"
	"github.com/lorebase/lorebase-backend/experience-bff/internal/handlers"
	"github.com/lorebase/lorebase-backend/shared/pkg/auth"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeSocialOperator struct {
	activityCalls     int
	affinityCalls     int
	listsCalls        int
	updateAvatarCalls int
	avatarBody        []byte
	avatarContentType string
	avatarAuthToken   string
}

func (f *fakeSocialOperator) GetProfile(ctx context.Context, userId, authToken string) (*clients.ProfileResponse, error) {
	return &clients.ProfileResponse{UserId: userId, DisplayName: "User"}, nil
}

func (f *fakeSocialOperator) UpdateProfile(ctx context.Context, body clients.UpdateProfileBody, authToken string) (*clients.ProfileResponse, error) {
	return &clients.ProfileResponse{UserId: "user-1", DisplayName: body.DisplayName}, nil
}

func (f *fakeSocialOperator) UpdateAvatar(ctx context.Context, body []byte, contentType, authToken string) (*clients.ProfileResponse, error) {
	f.updateAvatarCalls++
	f.avatarBody = append([]byte(nil), body...)
	f.avatarContentType = contentType
	f.avatarAuthToken = authToken
	return &clients.ProfileResponse{UserId: "user-1", AvatarURL: "https://example.com/avatar.jpg"}, nil
}

func (f *fakeSocialOperator) Follow(ctx context.Context, userId, authToken string) error { return nil }
func (f *fakeSocialOperator) Unfollow(ctx context.Context, userId, authToken string) error {
	return nil
}

func (f *fakeSocialOperator) ListFollowing(ctx context.Context, userId string, limit int, cursor, authToken string) (*clients.ListResponse, error) {
	return &clients.ListResponse{Items: []clients.FollowItem{}}, nil
}

func (f *fakeSocialOperator) ListFollowers(ctx context.Context, userId string, limit int, cursor, authToken string) (*clients.ListResponse, error) {
	return &clients.ListResponse{Items: []clients.FollowItem{}}, nil
}

func (f *fakeSocialOperator) GetFeed(ctx context.Context, limit int, cursor, authToken string) (*clients.FeedResponse, error) {
	return &clients.FeedResponse{Items: []clients.FeedItem{}}, nil
}

func (f *fakeSocialOperator) Discover(ctx context.Context, limit int, cursor, authToken string) (*clients.DiscoveryResponse, error) {
	return &clients.DiscoveryResponse{Items: []clients.DiscoveryItem{}}, nil
}

func (f *fakeSocialOperator) GetProfileActivity(ctx context.Context, userId string, limit int, cursor, authToken string) (*clients.ProfileActivityResponse, error) {
	f.activityCalls++
	return &clients.ProfileActivityResponse{Items: []clients.ProfileActivityItem{}}, nil
}

func (f *fakeSocialOperator) GetProfileAffinity(ctx context.Context, userId, authToken string) (*clients.ProfileAffinityResponse, error) {
	f.affinityCalls++
	return &clients.ProfileAffinityResponse{UserId: userId, CommonGenres: []string{}, CommonMediaIds: []string{}, CommonMedia: []clients.DiscoverMedia{}}, nil
}

func (f *fakeSocialOperator) GetProfileLists(ctx context.Context, userId, status, mediaType string, limit int, cursor, authToken string) (*clients.ProfileListsResponse, error) {
	f.listsCalls++
	return &clients.ProfileListsResponse{Items: []clients.ProfileListItem{}}, nil
}

func TestMainRouterRoutesAvatarUpload(t *testing.T) {
	token := installTestJWKSAndCreateToken(t)
	fake := &fakeSocialOperator{}
	originalSocialHandler := socialHandler
	socialHandler = handlers.NewSocialHandler(fake, log)
	t.Cleanup(func() { socialHandler = originalSocialHandler })

	req := testRequestWithMethod(http.MethodPut, "/users/me/avatar", token)
	req.Body = "avatar-bytes"
	req.Headers["Content-Type"] = "image/jpeg"

	resp, err := handler(context.Background(), req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, 1, fake.updateAvatarCalls)
	assert.Equal(t, []byte("avatar-bytes"), fake.avatarBody)
	assert.Equal(t, "image/jpeg", fake.avatarContentType)
	assert.Equal(t, token, fake.avatarAuthToken)
	assert.Contains(t, resp.Body, `"avatarUrl":"https://example.com/avatar.jpg"`)
}

func TestMainRouterRoutesBase64AvatarUpload(t *testing.T) {
	token := installTestJWKSAndCreateToken(t)
	fake := &fakeSocialOperator{}
	originalSocialHandler := socialHandler
	socialHandler = handlers.NewSocialHandler(fake, log)
	t.Cleanup(func() { socialHandler = originalSocialHandler })

	req := testRequestWithMethod(http.MethodPut, "/users/me/avatar", token)
	req.Body = base64.StdEncoding.EncodeToString([]byte("binary-avatar"))
	req.IsBase64Encoded = true
	req.Headers["content-type"] = "image/png"

	resp, err := handler(context.Background(), req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, 1, fake.updateAvatarCalls)
	assert.Equal(t, []byte("binary-avatar"), fake.avatarBody)
	assert.Equal(t, "image/png", fake.avatarContentType)
}

type fakeGameGetter struct {
	searchCalls int
	getCalls    int
	searchResp  *clients.GameSearchResponse
	getResp     *clients.Game
}

func (f *fakeGameGetter) Search(ctx context.Context, query string, page, limit int, locale string) (*clients.GameSearchResponse, error) {
	f.searchCalls++
	return f.searchResp, nil
}

func (f *fakeGameGetter) Get(ctx context.Context, gameID string, locale string) (*clients.Game, error) {
	f.getCalls++
	return f.getResp, nil
}

func TestMainRouterRoutesGameSearch(t *testing.T) {
	token := installTestJWKSAndCreateToken(t)
	fake := &fakeGameGetter{
		searchResp: &clients.GameSearchResponse{Items: []clients.Game{{GameId: "1020", Title: "Zelda"}}, Query: "zelda", Count: 1, Page: 1, Limit: 20},
	}
	originalHandler := gameHandler
	gameHandler = handlers.NewGameHandler(fake, noopLogger{})
	t.Cleanup(func() { gameHandler = originalHandler })

	req := testRequestWithMethod(http.MethodGet, "/games", token)
	req.QueryStringParameters = map[string]string{"q": "zelda"}
	resp, err := handler(context.Background(), req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, 1, fake.searchCalls)
}

func TestMainRouterRoutesGameGet(t *testing.T) {
	token := installTestJWKSAndCreateToken(t)
	fake := &fakeGameGetter{
		getResp: &clients.Game{GameId: "1020", Title: "Zelda"},
	}
	originalHandler := gameHandler
	gameHandler = handlers.NewGameHandler(fake, noopLogger{})
	t.Cleanup(func() { gameHandler = originalHandler })

	req := testRequestWithMethod(http.MethodGet, "/games/1020", token)
	req.PathParameters = map[string]string{"id": "1020"}
	resp, err := handler(context.Background(), req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, 1, fake.getCalls)
}

func TestMainRouterGamesUnavailable(t *testing.T) {
	token := installTestJWKSAndCreateToken(t)
	originalHandler := gameHandler
	gameHandler = nil
	t.Cleanup(func() { gameHandler = originalHandler })

	req := testRequestWithMethod(http.MethodGet, "/games/1020", token)
	resp, err := handler(context.Background(), req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusServiceUnavailable, resp.StatusCode)
}

type fakeBookGetter struct {
	searchCalls int
	getCalls    int
	searchResp  *clients.BookSearchResponse
	getResp     *clients.Book
}

func (f *fakeBookGetter) Search(ctx context.Context, query string, page, limit int, locale string) (*clients.BookSearchResponse, error) {
	f.searchCalls++
	return f.searchResp, nil
}

func (f *fakeBookGetter) Get(ctx context.Context, bookID string, locale string) (*clients.Book, error) {
	f.getCalls++
	return f.getResp, nil
}

func TestMainRouterRoutesBookSearch(t *testing.T) {
	token := installTestJWKSAndCreateToken(t)
	fake := &fakeBookGetter{
		searchResp: &clients.BookSearchResponse{Items: []clients.Book{{BookId: "zyTCAlFPjgYC", Title: "The Hobbit"}}, Query: "hobbit", Count: 1, Page: 1, Limit: 20},
	}
	originalHandler := bookHandler
	bookHandler = handlers.NewBookHandler(fake, noopLogger{})
	t.Cleanup(func() { bookHandler = originalHandler })

	req := testRequestWithMethod(http.MethodGet, "/books", token)
	req.QueryStringParameters = map[string]string{"q": "hobbit"}
	resp, err := handler(context.Background(), req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, 1, fake.searchCalls)
}

func TestMainRouterRoutesBookGet(t *testing.T) {
	token := installTestJWKSAndCreateToken(t)
	fake := &fakeBookGetter{
		getResp: &clients.Book{BookId: "zyTCAlFPjgYC", Title: "The Hobbit"},
	}
	originalHandler := bookHandler
	bookHandler = handlers.NewBookHandler(fake, noopLogger{})
	t.Cleanup(func() { bookHandler = originalHandler })

	req := testRequestWithMethod(http.MethodGet, "/books/zyTCAlFPjgYC", token)
	req.PathParameters = map[string]string{"id": "zyTCAlFPjgYC"}
	resp, err := handler(context.Background(), req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, 1, fake.getCalls)
}

func TestMainRouterBooksUnavailable(t *testing.T) {
	token := installTestJWKSAndCreateToken(t)
	originalHandler := bookHandler
	bookHandler = nil
	t.Cleanup(func() { bookHandler = originalHandler })

	req := testRequestWithMethod(http.MethodGet, "/books/zyTCAlFPjgYC", token)
	resp, err := handler(context.Background(), req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusServiceUnavailable, resp.StatusCode)
}

func TestMainRouterProfileSocialRoutes(t *testing.T) {
	token := installTestJWKSAndCreateToken(t)
	fake := &fakeSocialOperator{}
	originalSocialHandler := socialHandler
	socialHandler = handlers.NewSocialHandler(fake, log)
	t.Cleanup(func() { socialHandler = originalSocialHandler })

	tests := []struct {
		name          string
		path          string
		wantStatus    int
		activityCalls int
		affinityCalls int
		listsCalls    int
	}{
		{name: "profile activity", path: "/profiles/user-2/activity", wantStatus: http.StatusOK, activityCalls: 1},
		{name: "profile affinity", path: "/profiles/user-2/affinity", wantStatus: http.StatusOK, affinityCalls: 1},
		{name: "profile lists", path: "/profiles/user-2/lists", wantStatus: http.StatusOK, listsCalls: 1},
		{name: "malformed profiles prefix", path: "/profilesfoo/activity", wantStatus: http.StatusNotFound},
		{name: "malformed users prefix", path: "/usersfoo/activity", wantStatus: http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake.activityCalls = 0
			fake.affinityCalls = 0
			fake.listsCalls = 0
			resp, err := handler(context.Background(), testRequest(tt.path, token))
			require.NoError(t, err)
			assert.Equal(t, tt.wantStatus, resp.StatusCode)
			assert.Equal(t, tt.activityCalls, fake.activityCalls)
			assert.Equal(t, tt.affinityCalls, fake.affinityCalls)
			assert.Equal(t, tt.listsCalls, fake.listsCalls)
		})
	}
}

func testRequest(path, token string) events.APIGatewayV2HTTPRequest {
	return testRequestWithMethod(http.MethodGet, path, token)
}

func testRequestWithMethod(method, path, token string) events.APIGatewayV2HTTPRequest {
	return events.APIGatewayV2HTTPRequest{
		RawPath: path,
		Headers: map[string]string{
			"Authorization": "Bearer " + token,
		},
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			HTTP: events.APIGatewayV2HTTPRequestContextHTTPDescription{Method: method},
		},
		QueryStringParameters: map[string]string{},
		PathParameters:        map[string]string{},
	}
}

var (
	testAuthMu    sync.Mutex
	testAuthToken string
	testAuthJWKS  auth.JWKS
)

func installTestJWKSAndCreateToken(t *testing.T) string {
	t.Helper()
	var token string
	var jwks auth.JWKS
	func() {
		testAuthMu.Lock()
		defer testAuthMu.Unlock()
		token, jwks = testAuthTokenAndJWKS(t)
	}()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(jwks); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}))
	t.Cleanup(ts.Close)

	origTransport := http.DefaultTransport
	http.DefaultTransport = roundTripperFunc(func(req *http.Request) (*http.Response, error) {
		if strings.Contains(req.URL.Host, "cognito-idp") {
			u, _ := url.Parse(ts.URL)
			req.URL.Scheme = u.Scheme
			req.URL.Host = u.Host
		}
		return origTransport.RoundTrip(req)
	})
	t.Cleanup(func() { http.DefaultTransport = origTransport })

	t.Setenv("COGNITO_USER_POOL_ID", "test-pool")
	t.Setenv("AWS_REGION", "us-east-1")

	return token
}

func testAuthTokenAndJWKS(t *testing.T) (string, auth.JWKS) {
	t.Helper()
	if testAuthToken == "" {
		privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
		require.NoError(t, err)

		n := base64.RawURLEncoding.EncodeToString(privateKey.PublicKey.N.Bytes())
		eBytes := big.NewInt(int64(privateKey.PublicKey.E)).Bytes()
		e := base64.RawURLEncoding.EncodeToString(eBytes)
		testAuthJWKS = auth.JWKS{Keys: []auth.JWK{{N: n, E: e, Kty: "RSA", Alg: "RS256", Use: "sig", Kid: "test-key"}}}

		now := time.Now()
		claims := auth.CognitoClaims{
			Sub:      "user-1",
			TokenUse: "access",
			RegisteredClaims: jwt.RegisteredClaims{
				ExpiresAt: jwt.NewNumericDate(now.Add(1 * time.Hour)),
				IssuedAt:  jwt.NewNumericDate(now),
			},
		}
		tok := jwt.NewWithClaims(jwt.SigningMethodRS256, &claims)
		tok.Header["kid"] = "test-key"
		signed, err := tok.SignedString(privateKey)
		require.NoError(t, err)
		testAuthToken = signed
	}
	return testAuthToken, testAuthJWKS
}

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

// noopLogger is a no-op httputil.Logger used by router tests.
type noopLogger struct{}

func (noopLogger) Error(msg string, err error, fields map[string]interface{}) {}
