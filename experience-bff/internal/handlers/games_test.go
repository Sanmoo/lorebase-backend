package handlers

import (
	"context"
	"net/http"
	"testing"

	"github.com/aws/aws-lambda-go/events"
	"github.com/lorebase/lorebase-backend/experience-bff/internal/clients"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type MockGameGetter struct{ mock.Mock }

func (m *MockGameGetter) Search(ctx context.Context, query string, page, limit int, locale string) (*clients.GameSearchResponse, error) {
	args := m.Called(ctx, query, page, limit, locale)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*clients.GameSearchResponse), args.Error(1)
}

func (m *MockGameGetter) Get(ctx context.Context, gameID string, locale string) (*clients.Game, error) {
	args := m.Called(ctx, gameID, locale)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*clients.Game), args.Error(1)
}

func TestHandleGameSearchSuccess(t *testing.T) {
	mockClient := new(MockGameGetter)
	mockClient.On("Search", mock.Anything, "test", 1, 20, "pt-BR").Return(&clients.GameSearchResponse{
		Items: []clients.Game{{
			GameId:    "1020",
			Title:     "Test Game",
			Genre:     "RPG",
			CoverUrl:  "https://example.com/cover.jpg",
			Platforms: []string{"PC", "PlayStation 5"},
		}},
		Query: "test", Count: 1, Page: 1, Limit: 20,
	}, nil)

	h := &GameHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		QueryStringParameters: map[string]string{"q": "test", "page": "1", "limit": "20"},
	}

	resp, err := h.HandleSearch(context.Background(), req, "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Contains(t, resp.Body, `"gameId":"1020"`)
	assert.Contains(t, resp.Body, `"genre":"RPG"`)
	assert.Contains(t, resp.Body, `"platforms":["PC","PlayStation 5"]`)
}

func TestHandleGameSearchRequiresQ(t *testing.T) {
	h := &GameHandler{log: &mockLogger{}}
	resp, _ := h.HandleSearch(context.Background(), events.APIGatewayV2HTTPRequest{
		QueryStringParameters: map[string]string{},
	}, "pt-BR")
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestHandleGameSearchServiceError(t *testing.T) {
	mockClient := new(MockGameGetter)
	mockClient.On("Search", mock.Anything, "test", mock.Anything, mock.Anything, "pt-BR").Return(nil, assert.AnError)
	h := &GameHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		QueryStringParameters: map[string]string{"q": "test"},
	}
	resp, _ := h.HandleSearch(context.Background(), req, "pt-BR")
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}

func TestHandleGameGetSuccess(t *testing.T) {
	mockClient := new(MockGameGetter)
	mockClient.On("Get", mock.Anything, "1020", "pt-BR").Return(&clients.Game{
		GameId:      "1020",
		Title:       "Test Game",
		Genre:       "RPG",
		BackdropUrl: "https://images.igdb.com/igdb/image/upload/t_1080p/screenshot.jpg",
		Platforms:   []string{"PC"},
		GameModes:   []string{"Single player"},
		Developer:   "Dev",
		Publisher:   "Pub",
		Franchise:   "Franchise",
		ReleaseDate: "2026-01-01",
	}, nil)

	h := &GameHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		PathParameters: map[string]string{"id": "1020"},
	}

	resp, err := h.HandleGet(context.Background(), req, "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Contains(t, resp.Body, `"gameId":"1020"`)
	assert.Contains(t, resp.Body, `"title":"Test Game"`)
	assert.Contains(t, resp.Body, `"backdropUrl":"https://images.igdb.com/igdb/image/upload/t_1080p/screenshot.jpg"`)
}

func TestHandleGameGetMissingID(t *testing.T) {
	h := &GameHandler{log: &mockLogger{}}
	resp, _ := h.HandleGet(context.Background(), events.APIGatewayV2HTTPRequest{
		PathParameters: map[string]string{},
	}, "pt-BR")
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestHandleGameGetServiceError(t *testing.T) {
	mockClient := new(MockGameGetter)
	mockClient.On("Get", mock.Anything, "1020", "pt-BR").Return(nil, assert.AnError)
	h := &GameHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		PathParameters: map[string]string{"id": "1020"},
	}
	resp, _ := h.HandleGet(context.Background(), req, "pt-BR")
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}

func TestNewGameHandler(t *testing.T) {
	h := NewGameHandler(nil, &mockLogger{})
	assert.NotNil(t, h)
}

func TestGameHandler_internalError(t *testing.T) {
	h := &GameHandler{log: &mockLogger{}}
	resp := h.internalError("test msg", assert.AnError)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}

func TestHandleGameSearch_DefaultsPageLimit(t *testing.T) {
	mockClient := new(MockGameGetter)
	mockClient.On("Search", mock.Anything, "test", 1, 20, "pt-BR").Return(&clients.GameSearchResponse{
		Items: []clients.Game{}, Query: "test", Count: 0, Page: 1, Limit: 20,
	}, nil)
	h := &GameHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		QueryStringParameters: map[string]string{"q": "test"},
	}
	resp, err := h.HandleSearch(context.Background(), req, "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}
