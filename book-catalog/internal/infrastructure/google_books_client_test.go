package infrastructure

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/lorebase/lorebase-backend/book-catalog/internal/domain"
	"github.com/lorebase/lorebase-backend/book-catalog/internal/ports"
	sharedErr "github.com/lorebase/lorebase-backend/shared/pkg/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeGoogleBooksServer is a tiny httptest.Server-backed Google Books
// API server. It records the last request path and query so tests can
// assert on the query parameters the client sends.
type fakeGoogleBooksServer struct {
	Server    *httptest.Server
	Calls     int32
	LastPath  string
	LastQuery string
	StatusFn  func() (status int, payload string)
}

func newFakeGoogleBooksServer(t *testing.T) *fakeGoogleBooksServer {
	t.Helper()
	f := &fakeGoogleBooksServer{
		StatusFn: func() (int, string) {
			return http.StatusOK, `{"totalItems": 0, "items": []}`
		},
	}
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&f.Calls, 1)
		f.LastPath = r.URL.Path
		f.LastQuery = r.URL.RawQuery
		status, payload := f.StatusFn()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(payload))
	}))
	t.Cleanup(f.Server.Close)
	return f
}

func newBooksClient(f *fakeGoogleBooksServer) *GoogleBooksClient {
	return NewGoogleBooksClientWithURLs("test-api-key", strings.TrimRight(f.Server.URL, "/"), f.Server.Client())
}

func TestNewGoogleBooksClient_BuildsClient(t *testing.T) {
	c := NewGoogleBooksClient("api-key")
	assert.NotNil(t, c)
}

func TestNewGoogleBooksClientWithURLs_DefaultsToProductionURL(t *testing.T) {
	c := NewGoogleBooksClientWithURLs("api-key", "", nil)
	require.NotNil(t, c)
	assert.Equal(t, "https://www.googleapis.com/books/v1", c.baseURL)
	assert.NotNil(t, c.httpClient)
	assert.Equal(t, 10*time.Second, c.httpClient.Timeout)
}

func TestNewGoogleBooksClientWithURLs_PreservesCustomValues(t *testing.T) {
	httpClient := &http.Client{Timeout: 5 * time.Second}
	c := NewGoogleBooksClientWithURLs("api-key", "https://books.example", httpClient)
	require.NotNil(t, c)
	assert.Equal(t, "https://books.example", c.baseURL)
	assert.Same(t, httpClient, c.httpClient)
}

func TestGoogleBooksClient_SatisfiesBookMetadataProvider(t *testing.T) {
	var _ ports.BookMetadataProvider = NewGoogleBooksClient("c")
}

func TestSearchBooks_SendsQueryParameters(t *testing.T) {
	f := newFakeGoogleBooksServer(t)
	f.StatusFn = func() (int, string) {
		return http.StatusOK, `{"totalItems": 1, "items": [{"id": "vol-1", "volumeInfo": {"title": "Dune"}}]}`
	}
	c := newBooksClient(f)

	results, err := c.SearchBooks(context.Background(), "dune herbert", 3, 20)
	require.NoError(t, err)
	require.Len(t, results, 1)

	assert.Equal(t, "/volumes", f.LastPath)
	query := f.LastQuery
	assert.Contains(t, query, "q=dune+herbert")
	assert.Contains(t, query, "maxResults=20")
	assert.Contains(t, query, "startIndex=40") // (page-1)*limit = 2*20
	assert.Contains(t, query, "key=test-api-key")
}

func TestSearchBooks_MapsAllFields(t *testing.T) {
	payload := `{
		"totalItems": 1,
		"items": [{
			"id": "zyTCAlFPjgYC",
			"volumeInfo": {
				"title": "The Hobbit",
				"authors": ["J.R.R. Tolkien"],
				"publisher": "Houghton Mifflin",
				"publishedDate": "1937-09-21",
				"description": "Bilbo Baggins is a hobbit.",
				"pageCount": 300,
				"categories": ["Fantasy", "Juvenile Fiction"],
				"imageLinks": {"thumbnail": "http://books.google.com/cover.jpg?id=zyTCAlFPjgYC&zoom=1"},
				"industryIdentifiers": [
					{"type": "ISBN_10", "identifier": "0395489326"},
					{"type": "ISBN_13", "identifier": "9780547928227"}
				]
			}
		}]
	}`
	f := newFakeGoogleBooksServer(t)
	f.StatusFn = func() (int, string) { return http.StatusOK, payload }
	c := newBooksClient(f)

	results, err := c.SearchBooks(context.Background(), "hobbit", 1, 10)
	require.NoError(t, err)
	require.Len(t, results, 1)

	r := results[0]
	assert.Equal(t, "zyTCAlFPjgYC", r.BookId)
	assert.Equal(t, "The Hobbit", r.Title)
	assert.Equal(t, []string{"J.R.R. Tolkien"}, r.Authors)
	// ISBN_13 is preferred over ISBN_10.
	assert.Equal(t, "9780547928227", r.Isbn)
	assert.Equal(t, 300, r.PageCount)
	assert.Equal(t, "https://books.google.com/cover.jpg?id=zyTCAlFPjgYC&zoom=1", r.CoverUrl)
	assert.Equal(t, "Houghton Mifflin", r.Publisher)
	assert.Equal(t, "1937-09-21", r.PublishedDate)
	assert.Equal(t, "Bilbo Baggins is a hobbit.", r.Description)
	// Genre is the primary category, a single string.
	assert.Equal(t, "Fantasy", r.Genre)
}

func TestSearchBooks_FallsBackToISBN10(t *testing.T) {
	payload := `{
		"items": [{
			"id": "vol-2",
			"volumeInfo": {
				"title": "Only Isbn10",
				"industryIdentifiers": [{"type": "ISBN_10", "identifier": "0395489326"}]
			}
		}]
	}`
	f := newFakeGoogleBooksServer(t)
	f.StatusFn = func() (int, string) { return http.StatusOK, payload }
	c := newBooksClient(f)

	results, err := c.SearchBooks(context.Background(), "isbn", 1, 10)
	require.NoError(t, err)
	require.Len(t, results, 1)
	assert.Equal(t, "0395489326", results[0].Isbn)
}

func TestSearchBooks_SkipsInvalidRecords(t *testing.T) {
	payload := `{
		"items": [
			{"id": "", "volumeInfo": {"title": "No Id"}},
			{"id": "vol-x", "volumeInfo": {}},
			{"id": "vol-ok", "volumeInfo": {"title": "Valid"}}
		]
	}`
	f := newFakeGoogleBooksServer(t)
	f.StatusFn = func() (int, string) { return http.StatusOK, payload }
	c := newBooksClient(f)

	results, err := c.SearchBooks(context.Background(), "q", 1, 10)
	require.NoError(t, err)
	require.Len(t, results, 1)
	assert.Equal(t, "vol-ok", results[0].BookId)
	assert.Equal(t, "Valid", results[0].Title)
}

func TestSearchBooks_ClampsLimitAndPage(t *testing.T) {
	f := newFakeGoogleBooksServer(t)
	f.StatusFn = func() (int, string) { return http.StatusOK, `{"items": []}` }
	c := newBooksClient(f)

	// limit 0 → default 10, page 0 → page 1
	_, err := c.SearchBooks(context.Background(), "q", 0, 0)
	require.NoError(t, err)
	assert.Contains(t, f.LastQuery, "maxResults=10")
	assert.Contains(t, f.LastQuery, "startIndex=0")

	// limit above the API cap is clamped to 40
	_, err = c.SearchBooks(context.Background(), "q", 1, 100)
	require.NoError(t, err)
	assert.Contains(t, f.LastQuery, "maxResults=40")
}

func TestSearchBooks_Non200ReturnsError(t *testing.T) {
	f := newFakeGoogleBooksServer(t)
	f.StatusFn = func() (int, string) { return http.StatusBadRequest, `{"error": {"message": "bad request"}}` }
	c := newBooksClient(f)

	_, err := c.SearchBooks(context.Background(), "q", 1, 10)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "400")
}

func TestSearchBooks_InvalidJSONReturnsError(t *testing.T) {
	f := newFakeGoogleBooksServer(t)
	f.StatusFn = func() (int, string) { return http.StatusOK, `not json` }
	c := newBooksClient(f)

	_, err := c.SearchBooks(context.Background(), "q", 1, 10)
	require.Error(t, err)
}

func TestSearchBooks_NetworkErrorReturnsError(t *testing.T) {
	// A server that closes immediately produces a connection error.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("connection closed")
	}))
	server.Close()
	c := NewGoogleBooksClientWithURLs("key", strings.TrimRight(server.URL, "/"), server.Client())

	_, err := c.SearchBooks(context.Background(), "q", 1, 10)
	require.Error(t, err)
}

func TestSearchBooks_NewRequestError(t *testing.T) {
	// A base URL containing a space makes the concatenated volumes URL
	// invalid, exercising the first error path in doGet.
	c := NewGoogleBooksClientWithURLs("key", "ht tp://invalid", &http.Client{})

	_, err := c.SearchBooks(context.Background(), "q", 1, 10)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "google books request")
}

func TestGetBookDetails_ReturnsBook(t *testing.T) {
	payload := `{
		"id": "zyTCAlFPjgYC",
		"volumeInfo": {
			"title": "The Hobbit",
			"authors": ["J.R.R. Tolkien"],
			"publisher": "Houghton Mifflin",
			"publishedDate": "1937-09-21",
			"description": "Bilbo Baggins is a hobbit.",
			"pageCount": 300,
			"categories": ["Fantasy"],
			"imageLinks": {"thumbnail": "https://books.google.com/cover.jpg"},
			"industryIdentifiers": [{"type": "ISBN_13", "identifier": "9780547928227"}]
		}
	}`
	f := newFakeGoogleBooksServer(t)
	f.StatusFn = func() (int, string) { return http.StatusOK, payload }
	c := newBooksClient(f)

	book, err := c.GetBookDetails(context.Background(), "zyTCAlFPjgYC")
	require.NoError(t, err)
	require.NotNil(t, book)

	assert.Equal(t, "zyTCAlFPjgYC", book.BookId.String())
	assert.Equal(t, "The Hobbit", book.Title)
	assert.Equal(t, []string{"J.R.R. Tolkien"}, book.Authors)
	assert.Equal(t, "9780547928227", book.Isbn)
	assert.Equal(t, 300, book.PageCount)
	assert.Equal(t, "https://books.google.com/cover.jpg", book.CoverUrl)
	assert.Equal(t, "Houghton Mifflin", book.Publisher)
	assert.Equal(t, "1937-09-21", book.PublishedDate)
	assert.Equal(t, "Bilbo Baggins is a hobbit.", book.Description)
	assert.Equal(t, "Fantasy", book.Genre)
	assert.False(t, book.LastUpdated.IsZero())

	assert.Equal(t, "/volumes/zyTCAlFPjgYC", f.LastPath)
	assert.Contains(t, f.LastQuery, "key=test-api-key")
}

func TestGetBookDetails_NotFoundOn404(t *testing.T) {
	f := newFakeGoogleBooksServer(t)
	f.StatusFn = func() (int, string) { return http.StatusNotFound, `{"error": {"message": "Not Found"}}` }
	c := newBooksClient(f)

	_, err := c.GetBookDetails(context.Background(), "unknown-id")
	require.Error(t, err)
	assert.True(t, sharedErr.IsNotFound(err))
}

func TestGetBookDetails_InvalidRecordIsNotFound(t *testing.T) {
	// A 200 with a record missing a title is treated as not found,
	// mirroring the game-catalog provider behavior.
	f := newFakeGoogleBooksServer(t)
	f.StatusFn = func() (int, string) { return http.StatusOK, `{"id": "vol-x", "volumeInfo": {}}` }
	c := newBooksClient(f)

	_, err := c.GetBookDetails(context.Background(), "vol-x")
	require.Error(t, err)
	assert.True(t, sharedErr.IsNotFound(err))
}

func TestGetBookDetails_OtherStatusReturnsError(t *testing.T) {
	f := newFakeGoogleBooksServer(t)
	f.StatusFn = func() (int, string) { return http.StatusInternalServerError, `{}` }
	c := newBooksClient(f)

	_, err := c.GetBookDetails(context.Background(), "vol-1")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "500")
}

func TestGetBookDetails_InvalidJSONReturnsError(t *testing.T) {
	f := newFakeGoogleBooksServer(t)
	f.StatusFn = func() (int, string) { return http.StatusOK, `{` }
	c := newBooksClient(f)

	_, err := c.GetBookDetails(context.Background(), "vol-1")
	require.Error(t, err)
}

func TestNormalizeCoverURL(t *testing.T) {
	assert.Equal(t, "", normalizeCoverURL(""))
	assert.Equal(t, "https://books.google.com/c.jpg", normalizeCoverURL("http://books.google.com/c.jpg"))
	assert.Equal(t, "https://books.google.com/c.jpg", normalizeCoverURL("//books.google.com/c.jpg"))
	assert.Equal(t, "https://books.google.com/c.jpg", normalizeCoverURL("https://books.google.com/c.jpg"))
}

func TestIsbnFromIdentifiers(t *testing.T) {
	assert.Equal(t, "", isbnFromIdentifiers(nil))
	assert.Equal(t, "", isbnFromIdentifiers([]googleBooksIdentifier{{Type: "OTHER", Identifier: "x"}}))
	assert.Equal(t, "9780547928227", isbnFromIdentifiers([]googleBooksIdentifier{
		{Type: "ISBN_10", Identifier: "0395489326"},
		{Type: "ISBN_13", Identifier: "9780547928227"},
	}))
	assert.Equal(t, "0395489326", isbnFromIdentifiers([]googleBooksIdentifier{
		{Type: "ISBN_10", Identifier: "0395489326"},
	}))
}

func TestDomainBookFromVolume(t *testing.T) {
	// toDomainBook with a valid record maps like toSearchResult but
	// returns the aggregate.
	vol := googleBooksVolume{
		ID: "vol-1",
		VolumeInfo: googleBooksVolumeInfo{
			Title:      "Valid",
			Authors:    []string{"A"},
			Categories: []string{"Fiction"},
		},
	}
	book, err := toDomainBook(vol)
	require.NoError(t, err)
	require.NotNil(t, book)
	assert.Equal(t, domain.NewBookId("vol-1"), book.BookId)
	assert.Equal(t, "Fiction", book.Genre)

	// Empty id / whitespace-only title are rejected.
	_, err = toDomainBook(googleBooksVolume{ID: "", VolumeInfo: googleBooksVolumeInfo{Title: "X"}})
	assert.True(t, sharedErr.IsNotFound(err))
	_, err = toDomainBook(googleBooksVolume{ID: "v", VolumeInfo: googleBooksVolumeInfo{Title: "   "}})
	assert.True(t, sharedErr.IsNotFound(err))
}
