package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/lorebase/lorebase-backend/game-catalog/internal/application"
	"github.com/lorebase/lorebase-backend/game-catalog/internal/domain"
	"github.com/lorebase/lorebase-backend/game-catalog/internal/dto"
	"github.com/lorebase/lorebase-backend/game-catalog/internal/ports"
	sharedErr "github.com/lorebase/lorebase-backend/shared/pkg/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeProvider is an in-memory implementation of
// ports.GameMetadataProvider used by the API tests. It returns the
// pre-seeded search results and game from each test.
type fakeProvider struct {
	searchResults  []ports.GameSearchResult
	searchErr      error
	details        *domain.Game
	detailsErr     error
	searchCalls    int
	detailsCalls   int
	lastQuery      string
	lastPage       int
	lastLimit      int
	lastProviderID string
}

func (p *fakeProvider) SearchGames(ctx context.Context, query string, page, limit int) ([]ports.GameSearchResult, error) {
	p.searchCalls++
	p.lastQuery = query
	p.lastPage = page
	p.lastLimit = limit
	if p.searchErr != nil {
		return nil, p.searchErr
	}
	return p.searchResults, nil
}

func (p *fakeProvider) GetGameDetails(ctx context.Context, providerGameId string) (*domain.Game, error) {
	p.detailsCalls++
	p.lastProviderID = providerGameId
	if p.detailsErr != nil {
		return nil, p.detailsErr
	}
	if p.details == nil {
		// No pre-seeded details means the upstream has no such game.
		return nil, sharedErr.NewNotFound("Game")
	}
	return p.details, nil
}

// fakeRepository is an in-memory implementation of
// ports.GameRepository used by the API tests.
type fakeRepository struct {
	byID    map[domain.GameId]*domain.Game
	saveErr error
	getErr  error
}

func newFakeRepository() *fakeRepository {
	return &fakeRepository{
		byID: make(map[domain.GameId]*domain.Game),
	}
}

func (r *fakeRepository) GetById(ctx context.Context, id domain.GameId) (*domain.Game, error) {
	if r.getErr != nil {
		return nil, r.getErr
	}
	if g, ok := r.byID[id]; ok {
		return g, nil
	}
	return nil, errors.New("not found")
}

func (r *fakeRepository) SearchByTitle(ctx context.Context, query string, limit int) ([]*domain.Game, error) {
	return nil, nil
}

func (r *fakeRepository) BatchGetByIDs(ctx context.Context, ids []domain.GameId) (map[domain.GameId]*domain.Game, error) {
	result := make(map[domain.GameId]*domain.Game, len(ids))
	for _, id := range ids {
		if g, ok := r.byID[id]; ok {
			result[id] = g
		}
	}
	return result, nil
}

func (r *fakeRepository) Save(ctx context.Context, g *domain.Game) error {
	if r.saveErr != nil {
		return r.saveErr
	}
	r.byID[g.GameId] = g
	return nil
}

func newTestDomainGame(t *testing.T, id, title string) *domain.Game {
	t.Helper()
	g, err := domain.NewGame(
		domain.NewGameId(id),
		title,
		"summary",
		"RPG",
		"https://images.igdb.com/co.jpg",
		"2026-01-01",
		[]string{"PC", "PS5"},
		"Dev",
		"Pub",
		"Franchise",
		[]string{"Single player"},
		id,
	)
	require.NoError(t, err)
	g.BackdropResolved = true
	g.LastUpdated = time.Now().UTC()
	return g
}

func request(method, path, query string) events.APIGatewayV2HTTPRequest {
	return events.APIGatewayV2HTTPRequest{
		RawPath:        path,
		RawQueryString: query,
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			HTTP: events.APIGatewayV2HTTPRequestContextHTTPDescription{
				Method: method,
				Path:   path,
			},
		},
	}
}

// withGlobals temporarily wires the package-level use cases and
// repository globals to the supplied fakes and restores them on
// cleanup. This mirrors the DI pattern used by movie-catalog.
func withGlobals(t *testing.T, p *fakeProvider, r *fakeRepository) {
	t.Helper()
	prevSearch, prevGet, prevRepo := searchUseCase, getGameUseCase, gamePortRepo
	prevLogger := log
	searchUseCase = application.NewSearchGamesUseCase(r, p)
	getGameUseCase = application.NewGetGameUseCase(r, p, 30)
	gamePortRepo = r
	log = nil
	t.Cleanup(func() {
		searchUseCase = prevSearch
		getGameUseCase = prevGet
		gamePortRepo = prevRepo
		log = prevLogger
	})
}

func TestHandleSearchReturnsGames(t *testing.T) {
	provider := &fakeProvider{
		searchResults: []ports.GameSearchResult{
			{GameId: "1020", Title: "Zelda", Summary: "A", Genre: "RPG", CoverUrl: "https://example.com/c.jpg", ReleaseDate: "2026-01-01", Platforms: []string{"Switch"}, Developer: "Nintendo", Publisher: "Nintendo", Franchise: "Zelda", GameModes: []string{"Single player"}, IgdbId: "1020"},
			{GameId: "2040", Title: "Mario", IgdbId: "2040"},
		},
	}
	repo := newFakeRepository()
	withGlobals(t, provider, repo)

	resp, err := handler(context.Background(), request("GET", "/search", "q=zelda&page=2&limit=20"))
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var body dto.SearchResponse
	require.NoError(t, json.Unmarshal([]byte(resp.Body), &body))
	assert.Equal(t, "zelda", body.Query)
	assert.Equal(t, 2, body.Page)
	assert.Equal(t, 20, body.Limit)
	assert.Equal(t, 2, body.Count)
	require.Len(t, body.Items, 2)
	assert.Equal(t, "1020", body.Items[0].GameId)
	assert.Equal(t, "Zelda", body.Items[0].Title)

	// Provider called once with the original query and the original page/limit
	assert.Equal(t, 1, provider.searchCalls)
	assert.Equal(t, "zelda", provider.lastQuery)
	assert.Equal(t, 2, provider.lastPage)
	assert.Equal(t, 20, provider.lastLimit)
}

func TestHandleSearchRequiresQuery(t *testing.T) {
	provider := &fakeProvider{}
	repo := newFakeRepository()
	withGlobals(t, provider, repo)

	resp, err := handler(context.Background(), request("GET", "/search", ""))
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	assert.Contains(t, resp.Body, "Query parameter 'q' is required")
	assert.Equal(t, 0, provider.searchCalls)
}

func TestHandleSearchServiceErrorReturns500(t *testing.T) {
	// The use case always returns nil error; a provider error is
	// logged and the search still returns the cache results. To
	// force a 500 we need an actual error path on the handler; the
	// simplest one is when the cache error AND the provider error
	// bubble up. In the current implementation both are tolerated,
	// so we instead set the use case to nil and assert the handler
	// still responds 500. We use a "service error" stand-in by
	// wiring nil dependencies on the handler.
	withGlobals(t, &fakeProvider{}, newFakeRepository())
	searchUseCase = nil

	resp, err := handler(context.Background(), request("GET", "/search", "q=zelda"))
	require.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}

func TestHandleGetGameReturnsDetail(t *testing.T) {
	game := newTestDomainGame(t, "1020", "Example Game")
	provider := &fakeProvider{
		details: game,
	}
	repo := newFakeRepository()
	withGlobals(t, provider, repo)

	resp, err := handler(context.Background(), request("GET", "/1020", ""))
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var body dto.GameResponse
	require.NoError(t, json.Unmarshal([]byte(resp.Body), &body))
	assert.Equal(t, "1020", body.GameId)
	assert.Equal(t, "Example Game", body.Title)
	assert.Equal(t, []string{"PC", "PS5"}, body.Platforms)
}

func TestHandleGetGameExposesLandscapeBackdrop(t *testing.T) {
	game := newTestDomainGame(t, "5678", "Backdrop Game")
	game.BackdropUrl = "https://images.igdb.com/igdb/image/upload/t_1080p/screenshot.jpg"
	provider := &fakeProvider{details: game}
	repo := newFakeRepository()
	withGlobals(t, provider, repo)

	resp, err := handler(context.Background(), request("GET", "/5678", ""))
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode)

	var body map[string]any
	require.NoError(t, json.Unmarshal([]byte(resp.Body), &body))
	assert.Equal(t, game.BackdropUrl, body["backdropUrl"])
	assert.NotContains(t, body["backdropUrl"], "t_thumb")
}

func TestHandleGetGameOmitsBackdropWithoutLandscapeScreenshot(t *testing.T) {
	game := newTestDomainGame(t, "5679", "No Backdrop Game")
	provider := &fakeProvider{details: game}
	repo := newFakeRepository()
	withGlobals(t, provider, repo)

	resp, err := handler(context.Background(), request("GET", "/5679", ""))
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode)

	var body map[string]any
	require.NoError(t, json.Unmarshal([]byte(resp.Body), &body))
	assert.NotContains(t, body, "backdropUrl")
}

func TestHandleBatchGetReturnsGames(t *testing.T) {
	g1 := newTestDomainGame(t, "1020", "Zelda")
	g2 := newTestDomainGame(t, "2040", "Mario")
	provider := &fakeProvider{}
	repo := newFakeRepository()
	// Pre-seed cache so the use case can resolve both ids from cache
	// without falling back to the provider.
	repo.byID[g1.GameId] = g1
	repo.byID[g2.GameId] = g2
	withGlobals(t, provider, repo)

	resp, err := handler(context.Background(), request("GET", "/games", "ids=1020,2040"))
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var body dto.GameBatchResponse
	require.NoError(t, json.Unmarshal([]byte(resp.Body), &body))
	require.Len(t, body.Games, 2)
	assert.Equal(t, "1020", body.Games[0].GameId)
	assert.Equal(t, "Zelda", body.Games[0].Title)
	assert.Equal(t, "2040", body.Games[1].GameId)
	assert.Equal(t, "Mario", body.Games[1].Title)
}

func TestHandleBatchGetRequiresIDs(t *testing.T) {
	withGlobals(t, &fakeProvider{}, newFakeRepository())

	resp, err := handler(context.Background(), request("GET", "/games", ""))
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	assert.Contains(t, resp.Body, "ids")
}

func TestHandleValidateReturnsExistsTrue(t *testing.T) {
	repo := newFakeRepository()
	g := newTestDomainGame(t, "1020", "Zelda")
	repo.byID[g.GameId] = g
	provider := &fakeProvider{}
	withGlobals(t, provider, repo)

	resp, err := handler(context.Background(), request("GET", "/validate", "mediaId=1020"))
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Contains(t, resp.Body, `"exists":true`)
	// Fresh cache hit: the provider must not be consulted.
	assert.Equal(t, 0, provider.detailsCalls)
}

func TestHandleValidateReturnsExistsFalse(t *testing.T) {
	repo := newFakeRepository()
	provider := &fakeProvider{}
	withGlobals(t, provider, repo)

	resp, err := handler(context.Background(), request("GET", "/validate", "mediaId=99999"))
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Contains(t, resp.Body, `"exists":false`)
	// The provider was consulted and confirmed the game does not exist.
	assert.Equal(t, 1, provider.detailsCalls)
	assert.Equal(t, "99999", provider.lastProviderID)
}

// TestHandleValidateFallsBackToProvider pins the regression behind the
// QA games-catalog bug: with an empty cache table, /validate must still
// answer exists=true for a real game by consulting the provider (and
// warm the cache), so user-tracking can create game tracking entries.
func TestHandleValidateFallsBackToProvider(t *testing.T) {
	game := newTestDomainGame(t, "113112", "Hades")
	provider := &fakeProvider{details: game}
	repo := newFakeRepository()
	withGlobals(t, provider, repo)

	resp, err := handler(context.Background(), request("GET", "/validate", "mediaId=113112"))
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Contains(t, resp.Body, `"exists":true`)
	assert.Equal(t, 1, provider.detailsCalls)
	// The provider hit was persisted, warming the cache for later
	// detail/batch lookups.
	assert.NotNil(t, repo.byID[domain.NewGameId("113112")])
}

func TestHandleValidateRequiresMediaId(t *testing.T) {
	withGlobals(t, &fakeProvider{}, newFakeRepository())

	resp, err := handler(context.Background(), request("GET", "/validate", ""))
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	assert.Contains(t, resp.Body, "mediaId")
}

func TestHandleGetGameNotFoundReturns404(t *testing.T) {
	provider := &fakeProvider{
		detailsErr: sharedErr.NewNotFound("Game"),
	}
	repo := newFakeRepository()
	withGlobals(t, provider, repo)

	resp, err := handler(context.Background(), request("GET", "/99999", ""))
	require.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
}

func TestHandler_MethodNotAllowed(t *testing.T) {
	withGlobals(t, &fakeProvider{}, newFakeRepository())

	resp, err := handler(context.Background(), request("POST", "/search", ""))
	require.NoError(t, err)
	assert.Equal(t, http.StatusMethodNotAllowed, resp.StatusCode)
}

func TestHandler_EmptyPathReturns400(t *testing.T) {
	withGlobals(t, &fakeProvider{}, newFakeRepository())

	resp, err := handler(context.Background(), request("GET", "/", ""))
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

// TestHandler_GetGameUsesProviderWhenCacheMisses exercises the
// provider-fallback path of the GetGameUseCase via the handler.
func TestHandler_GetGameUsesProviderWhenCacheMisses(t *testing.T) {
	fresh := newTestDomainGame(t, "1020", "Provider")
	provider := &fakeProvider{details: fresh}
	repo := newFakeRepository()
	withGlobals(t, provider, repo)

	resp, err := handler(context.Background(), request("GET", "/1020", ""))
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Contains(t, resp.Body, `"title":"Provider"`)
	// Cached value should also have been written.
	assert.NotNil(t, repo.byID[domain.NewGameId("1020")])
}

// TestSearchResponse_IncludesPageLimit asserts the SearchResponse
// shape via the JSON encoder (i.e. handler response body).
func TestSearchResponse_IncludesPageLimit(t *testing.T) {
	provider := &fakeProvider{
		searchResults: []ports.GameSearchResult{
			{GameId: "1", Title: "Only"},
		},
	}
	repo := newFakeRepository()
	withGlobals(t, provider, repo)

	resp, err := handler(context.Background(), request("GET", "/search", "q=x&page=3&limit=15"))
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Contains(t, resp.Body, `"page":3`)
	assert.Contains(t, resp.Body, `"limit":15`)
	assert.Contains(t, resp.Body, `"count":1`)
}

// Ensure the legacy path field on the request is preserved (test
// pattern for movie-catalog uses RawPath).
func TestHandler_UnknownPathFallsBackToGetGame(t *testing.T) {
	provider := &fakeProvider{
		details: newTestDomainGame(t, "abc", "X"),
	}
	repo := newFakeRepository()
	withGlobals(t, provider, repo)

	resp, err := handler(context.Background(), request("GET", "/abc", ""))
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Contains(t, resp.Body, `"title":"X"`)
}
