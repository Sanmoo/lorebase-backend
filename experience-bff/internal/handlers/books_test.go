package handlers

import (
	"context"
	"net/http"
	"testing"

	"github.com/aws/aws-lambda-go/events"
	"github.com/lorebase/lorebase-backend/experience-bff/internal/clients"
	sharederrors "github.com/lorebase/lorebase-backend/shared/pkg/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type MockBookGetter struct{ mock.Mock }

func (m *MockBookGetter) Search(ctx context.Context, query string, page, limit int, locale string) (*clients.BookSearchResponse, error) {
	args := m.Called(ctx, query, page, limit, locale)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*clients.BookSearchResponse), args.Error(1)
}

func (m *MockBookGetter) Get(ctx context.Context, bookID string, locale string) (*clients.Book, error) {
	args := m.Called(ctx, bookID, locale)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*clients.Book), args.Error(1)
}

func TestHandleBookSearchSuccess(t *testing.T) {
	mockClient := new(MockBookGetter)
	mockClient.On("Search", mock.Anything, "tolkien", 1, 20, "pt-BR").Return(&clients.BookSearchResponse{
		Items: []clients.Book{{
			BookId:    "zyTCAlFPjgYC",
			Title:     "The Hobbit",
			Authors:   []string{"J.R.R. Tolkien"},
			Isbn:      "9780547928227",
			PageCount: 300,
			CoverUrl:  "https://books.google.com/c.jpg",
			Genre:     "Fantasy",
		}},
		Query: "tolkien", Count: 1, Page: 1, Limit: 20,
	}, nil)

	h := &BookHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		QueryStringParameters: map[string]string{"q": "tolkien", "page": "1", "limit": "20"},
	}

	resp, err := h.HandleSearch(context.Background(), req, "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Contains(t, resp.Body, `"bookId":"zyTCAlFPjgYC"`)
	assert.Contains(t, resp.Body, `"title":"The Hobbit"`)
	assert.Contains(t, resp.Body, `"authors":["J.R.R. Tolkien"]`)
	assert.Contains(t, resp.Body, `"genre":"Fantasy"`)
}

func TestHandleBookSearchRequiresQ(t *testing.T) {
	h := &BookHandler{log: &mockLogger{}}
	resp, _ := h.HandleSearch(context.Background(), events.APIGatewayV2HTTPRequest{
		QueryStringParameters: map[string]string{},
	}, "pt-BR")
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestHandleBookSearchServiceError(t *testing.T) {
	mockClient := new(MockBookGetter)
	mockClient.On("Search", mock.Anything, "tolkien", mock.Anything, mock.Anything, "pt-BR").Return(nil, assert.AnError)
	h := &BookHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		QueryStringParameters: map[string]string{"q": "tolkien"},
	}
	resp, _ := h.HandleSearch(context.Background(), req, "pt-BR")
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}

func TestHandleBookGetSuccess(t *testing.T) {
	mockClient := new(MockBookGetter)
	mockClient.On("Get", mock.Anything, "zyTCAlFPjgYC", "pt-BR").Return(&clients.Book{
		BookId:        "zyTCAlFPjgYC",
		Title:         "The Hobbit",
		Authors:       []string{"J.R.R. Tolkien"},
		Isbn:          "9780547928227",
		PageCount:     300,
		CoverUrl:      "https://books.google.com/c.jpg",
		Publisher:     "Houghton Mifflin",
		PublishedDate: "1937-09-21",
		Description:   "Bilbo Baggins is a hobbit.",
		Genre:         "Fantasy",
	}, nil)

	h := &BookHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		PathParameters: map[string]string{"id": "zyTCAlFPjgYC"},
	}

	resp, err := h.HandleGet(context.Background(), req, "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Contains(t, resp.Body, `"bookId":"zyTCAlFPjgYC"`)
	assert.Contains(t, resp.Body, `"title":"The Hobbit"`)
	assert.Contains(t, resp.Body, `"publisher":"Houghton Mifflin"`)
}

func TestHandleBookGetMissingID(t *testing.T) {
	h := &BookHandler{log: &mockLogger{}}
	resp, _ := h.HandleGet(context.Background(), events.APIGatewayV2HTTPRequest{
		PathParameters: map[string]string{},
	}, "pt-BR")
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestHandleBookGetServiceError(t *testing.T) {
	mockClient := new(MockBookGetter)
	mockClient.On("Get", mock.Anything, "zyTCAlFPjgYC", "pt-BR").Return(nil, assert.AnError)
	h := &BookHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		PathParameters: map[string]string{"id": "zyTCAlFPjgYC"},
	}
	resp, _ := h.HandleGet(context.Background(), req, "pt-BR")
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}

func TestHandleBookGetNotFoundPropagates(t *testing.T) {
	mockClient := new(MockBookGetter)
	mockClient.On("Get", mock.Anything, "unknown-id", "pt-BR").Return(nil, &sharederrors.DomainError{Code: "NOT_FOUND", Message: "book not found", StatusCode: http.StatusNotFound})
	h := &BookHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		PathParameters: map[string]string{"id": "unknown-id"},
	}
	resp, _ := h.HandleGet(context.Background(), req, "pt-BR")
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	assert.Contains(t, resp.Body, `"code":"NOT_FOUND"`)
}

func TestNewBookHandler(t *testing.T) {
	h := NewBookHandler(nil, &mockLogger{})
	assert.NotNil(t, h)
}

func TestBookHandler_internalError(t *testing.T) {
	h := &BookHandler{log: &mockLogger{}}
	resp := h.internalError("test msg", assert.AnError)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}

func TestHandleBookSearch_DefaultsPageLimit(t *testing.T) {
	mockClient := new(MockBookGetter)
	mockClient.On("Search", mock.Anything, "tolkien", 1, 20, "pt-BR").Return(&clients.BookSearchResponse{
		Items: []clients.Book{}, Query: "tolkien", Count: 0, Page: 1, Limit: 20,
	}, nil)
	h := &BookHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		QueryStringParameters: map[string]string{"q": "tolkien"},
	}
	resp, err := h.HandleSearch(context.Background(), req, "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}
