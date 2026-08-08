package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/lorebase/lorebase-backend/book-catalog/internal/application"
	"github.com/lorebase/lorebase-backend/book-catalog/internal/domain"
	"github.com/lorebase/lorebase-backend/book-catalog/internal/dto"
	"github.com/lorebase/lorebase-backend/book-catalog/internal/ports"
	sharedErr "github.com/lorebase/lorebase-backend/shared/pkg/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeProvider is an in-memory implementation of
// ports.BookMetadataProvider used by the API tests. It returns the
// pre-seeded search results and book from each test.
type fakeProvider struct {
	searchResults  []ports.BookSearchResult
	searchErr      error
	details        *domain.Book
	detailsErr     error
	searchCalls    int
	detailsCalls   int
	lastQuery      string
	lastPage       int
	lastLimit      int
	lastProviderID string
}

func (p *fakeProvider) SearchBooks(ctx context.Context, query string, page, limit int) ([]ports.BookSearchResult, error) {
	p.searchCalls++
	p.lastQuery = query
	p.lastPage = page
	p.lastLimit = limit
	if p.searchErr != nil {
		return nil, p.searchErr
	}
	return p.searchResults, nil
}

func (p *fakeProvider) GetBookDetails(ctx context.Context, providerBookId string) (*domain.Book, error) {
	p.detailsCalls++
	p.lastProviderID = providerBookId
	if p.detailsErr != nil {
		return nil, p.detailsErr
	}
	if p.details == nil {
		// No pre-seeded details means the upstream has no such book.
		return nil, sharedErr.NewNotFound("Book")
	}
	return p.details, nil
}

// fakeRepository is an in-memory implementation of
// ports.BookRepository used by the API tests.
type fakeRepository struct {
	byID    map[domain.BookId]*domain.Book
	saveErr error
	getErr  error
}

func newFakeRepository() *fakeRepository {
	return &fakeRepository{
		byID: make(map[domain.BookId]*domain.Book),
	}
}

func (r *fakeRepository) GetById(ctx context.Context, id domain.BookId) (*domain.Book, error) {
	if r.getErr != nil {
		return nil, r.getErr
	}
	if b, ok := r.byID[id]; ok {
		return b, nil
	}
	return nil, errors.New("not found")
}

func (r *fakeRepository) SearchByTitle(ctx context.Context, query string, limit int) ([]*domain.Book, error) {
	return nil, nil
}

func (r *fakeRepository) BatchGetByIDs(ctx context.Context, ids []domain.BookId) (map[domain.BookId]*domain.Book, error) {
	result := make(map[domain.BookId]*domain.Book, len(ids))
	for _, id := range ids {
		if b, ok := r.byID[id]; ok {
			result[id] = b
		}
	}
	return result, nil
}

func (r *fakeRepository) Save(ctx context.Context, b *domain.Book) error {
	if r.saveErr != nil {
		return r.saveErr
	}
	r.byID[b.BookId] = b
	return nil
}

func newTestDomainBook(t *testing.T, id, title string) *domain.Book {
	t.Helper()
	b, err := domain.NewBook(
		domain.NewBookId(id),
		title,
		[]string{"J.R.R. Tolkien"},
		"9780547928227",
		300,
		"https://books.google.com/c.jpg",
		"Publisher",
		"1937-09-21",
		"description",
		"Fantasy",
	)
	require.NoError(t, err)
	b.LastUpdated = time.Now().UTC()
	return b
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
// cleanup. This mirrors the DI pattern used by game-catalog.
func withGlobals(t *testing.T, p *fakeProvider, r *fakeRepository) {
	t.Helper()
	prevSearch, prevGet, prevRepo := searchUseCase, getBookUseCase, bookPortRepo
	prevLogger := log
	searchUseCase = application.NewSearchBooksUseCase(r, p)
	getBookUseCase = application.NewGetBookUseCase(r, p, 30)
	bookPortRepo = r
	log = nil
	t.Cleanup(func() {
		searchUseCase = prevSearch
		getBookUseCase = prevGet
		bookPortRepo = prevRepo
		log = prevLogger
	})
}

func TestHandleSearchReturnsBooks(t *testing.T) {
	provider := &fakeProvider{
		searchResults: []ports.BookSearchResult{
			{BookId: "zyTCAlFPjgYC", Title: "The Hobbit", Authors: []string{"J.R.R. Tolkien"}, Isbn: "9780547928227", PageCount: 300, CoverUrl: "https://books.google.com/c.jpg", Publisher: "Houghton Mifflin", PublishedDate: "1937-09-21", Description: "Bilbo Baggins is a hobbit.", Genre: "Fantasy"},
			{BookId: "vol-2", Title: "Dune"},
		},
	}
	repo := newFakeRepository()
	withGlobals(t, provider, repo)

	resp, err := handler(context.Background(), request("GET", "/search", "q=hobbit&page=2&limit=20"))
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var body dto.SearchResponse
	require.NoError(t, json.Unmarshal([]byte(resp.Body), &body))
	assert.Equal(t, "hobbit", body.Query)
	assert.Equal(t, 2, body.Page)
	assert.Equal(t, 20, body.Limit)
	assert.Equal(t, 2, body.Count)
	require.Len(t, body.Items, 2)
	assert.Equal(t, "zyTCAlFPjgYC", body.Items[0].BookId)
	assert.Equal(t, "The Hobbit", body.Items[0].Title)
	assert.Equal(t, []string{"J.R.R. Tolkien"}, body.Items[0].Authors)
	assert.Equal(t, "9780547928227", body.Items[0].Isbn)
	assert.Equal(t, 300, body.Items[0].PageCount)
	assert.Equal(t, "Fantasy", body.Items[0].Genre)

	// Provider called once with the original query and the original page/limit
	assert.Equal(t, 1, provider.searchCalls)
	assert.Equal(t, "hobbit", provider.lastQuery)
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
	withGlobals(t, &fakeProvider{}, newFakeRepository())
	searchUseCase = nil

	resp, err := handler(context.Background(), request("GET", "/search", "q=hobbit"))
	require.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}

func TestHandleGetBookReturnsDetail(t *testing.T) {
	book := newTestDomainBook(t, "zyTCAlFPjgYC", "The Hobbit")
	provider := &fakeProvider{
		details: book,
	}
	repo := newFakeRepository()
	withGlobals(t, provider, repo)

	resp, err := handler(context.Background(), request("GET", "/zyTCAlFPjgYC", ""))
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var body dto.BookResponse
	require.NoError(t, json.Unmarshal([]byte(resp.Body), &body))
	assert.Equal(t, "zyTCAlFPjgYC", body.BookId)
	assert.Equal(t, "The Hobbit", body.Title)
	assert.Equal(t, []string{"J.R.R. Tolkien"}, body.Authors)
}

func TestHandleBatchGetReturnsBooks(t *testing.T) {
	b1 := newTestDomainBook(t, "vol-1", "The Hobbit")
	b2 := newTestDomainBook(t, "vol-2", "Dune")
	provider := &fakeProvider{}
	repo := newFakeRepository()
	// Pre-seed cache so the use case can resolve both ids from cache
	// without falling back to the provider.
	repo.byID[b1.BookId] = b1
	repo.byID[b2.BookId] = b2
	withGlobals(t, provider, repo)

	resp, err := handler(context.Background(), request("GET", "/books", "ids=vol-1,vol-2"))
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var body dto.BookBatchResponse
	require.NoError(t, json.Unmarshal([]byte(resp.Body), &body))
	require.Len(t, body.Books, 2)
	assert.Equal(t, "vol-1", body.Books[0].BookId)
	assert.Equal(t, "The Hobbit", body.Books[0].Title)
	assert.Equal(t, "vol-2", body.Books[1].BookId)
	assert.Equal(t, "Dune", body.Books[1].Title)
}

func TestHandleBatchGetRequiresIDs(t *testing.T) {
	withGlobals(t, &fakeProvider{}, newFakeRepository())

	resp, err := handler(context.Background(), request("GET", "/books", ""))
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	assert.Contains(t, resp.Body, "ids")
}

func TestHandleBatchGetTooManyIDs(t *testing.T) {
	withGlobals(t, &fakeProvider{}, newFakeRepository())

	ids := make([]string, 201)
	for i := range ids {
		ids[i] = "vol-" + string(rune('a'+i%26))
	}
	resp, err := handler(context.Background(), request("GET", "/books", "ids="+joinIDs(ids)))
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	assert.Contains(t, resp.Body, "too many ids")
}

func joinIDs(ids []string) string {
	out := ""
	for i, id := range ids {
		if i > 0 {
			out += ","
		}
		out += id
	}
	return out
}

func TestHandleValidateReturnsExistsTrue(t *testing.T) {
	repo := newFakeRepository()
	b := newTestDomainBook(t, "vol-1", "The Hobbit")
	repo.byID[b.BookId] = b
	provider := &fakeProvider{}
	withGlobals(t, provider, repo)

	resp, err := handler(context.Background(), request("GET", "/validate", "mediaId=vol-1"))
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

	resp, err := handler(context.Background(), request("GET", "/validate", "mediaId=unknown-id"))
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Contains(t, resp.Body, `"exists":false`)
	// The provider was consulted and confirmed the book does not exist.
	assert.Equal(t, 1, provider.detailsCalls)
	assert.Equal(t, "unknown-id", provider.lastProviderID)
}

// TestHandleValidateFallsBackToProvider pins the cold-catalog behavior:
// with an empty cache table, /validate must still answer exists=true
// for a real book by consulting the provider (and warm the cache), so
// user-tracking can create book tracking entries.
func TestHandleValidateFallsBackToProvider(t *testing.T) {
	book := newTestDomainBook(t, "zyTCAlFPjgYC", "The Hobbit")
	provider := &fakeProvider{details: book}
	repo := newFakeRepository()
	withGlobals(t, provider, repo)

	resp, err := handler(context.Background(), request("GET", "/validate", "mediaId=zyTCAlFPjgYC"))
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Contains(t, resp.Body, `"exists":true`)
	assert.Equal(t, 1, provider.detailsCalls)
	// The provider hit was persisted, warming the cache for later
	// detail/batch lookups.
	assert.NotNil(t, repo.byID[domain.NewBookId("zyTCAlFPjgYC")])
}

func TestHandleValidateRequiresMediaId(t *testing.T) {
	withGlobals(t, &fakeProvider{}, newFakeRepository())

	resp, err := handler(context.Background(), request("GET", "/validate", ""))
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	assert.Contains(t, resp.Body, "mediaId")
}

// TestHandleValidateWithoutProviderFallsBackToCache pins the
// provider-less path: when GOOGLE_BOOKS_API_KEY is unset the use cases
// are nil and /validate answers from the raw cache.
func TestHandleValidateWithoutProviderFallsBackToCache(t *testing.T) {
	repo := newFakeRepository()
	b := newTestDomainBook(t, "vol-1", "The Hobbit")
	repo.byID[b.BookId] = b
	withGlobals(t, &fakeProvider{}, repo)
	// Simulate the provider-less configuration.
	searchUseCase = nil
	getBookUseCase = nil

	resp, err := handler(context.Background(), request("GET", "/validate", "mediaId=vol-1"))
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Contains(t, resp.Body, `"exists":true`)

	resp, err = handler(context.Background(), request("GET", "/validate", "mediaId=missing"))
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Contains(t, resp.Body, `"exists":false`)
}

func TestHandleGetBookNotFoundReturns404(t *testing.T) {
	provider := &fakeProvider{
		detailsErr: sharedErr.NewNotFound("Book"),
	}
	repo := newFakeRepository()
	withGlobals(t, provider, repo)

	resp, err := handler(context.Background(), request("GET", "/unknown-id", ""))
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

// TestHandler_GetBookUsesProviderWhenCacheMisses exercises the
// provider-fallback path of the GetBookUseCase via the handler.
func TestHandler_GetBookUsesProviderWhenCacheMisses(t *testing.T) {
	fresh := newTestDomainBook(t, "vol-1", "Provider Book")
	provider := &fakeProvider{details: fresh}
	repo := newFakeRepository()
	withGlobals(t, provider, repo)

	resp, err := handler(context.Background(), request("GET", "/vol-1", ""))
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Contains(t, resp.Body, `"title":"Provider Book"`)
	// Cached value should also have been written.
	assert.NotNil(t, repo.byID[domain.NewBookId("vol-1")])
}

// TestSearchResponse_IncludesPageLimit asserts the SearchResponse
// shape via the JSON encoder (i.e. handler response body).
func TestSearchResponse_IncludesPageLimit(t *testing.T) {
	provider := &fakeProvider{
		searchResults: []ports.BookSearchResult{
			{BookId: "vol-1", Title: "Only"},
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

// TestHandler_UnknownPathFallsBackToGetBook pins the id-based fallback:
// any unrecognized GET path is treated as a BookId lookup.
func TestHandler_UnknownPathFallsBackToGetBook(t *testing.T) {
	provider := &fakeProvider{
		details: newTestDomainBook(t, "zyTCAlFPjgYC", "The Hobbit"),
	}
	repo := newFakeRepository()
	withGlobals(t, provider, repo)

	resp, err := handler(context.Background(), request("GET", "/zyTCAlFPjgYC", ""))
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Contains(t, resp.Body, `"title":"The Hobbit"`)
}

func TestHandler_GetBookUnavailableWhenNotConfigured(t *testing.T) {
	withGlobals(t, &fakeProvider{}, newFakeRepository())
	getBookUseCase = nil

	resp, err := handler(context.Background(), request("GET", "/vol-1", ""))
	require.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)

	resp, err = handler(context.Background(), request("GET", "/books", "ids=vol-1"))
	require.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}

func TestHandler_GetBookInternalError(t *testing.T) {
	provider := &fakeProvider{
		detailsErr: errors.New("google books outage"),
	}
	repo := newFakeRepository()
	withGlobals(t, provider, repo)

	resp, err := handler(context.Background(), request("GET", "/vol-1", ""))
	require.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}
