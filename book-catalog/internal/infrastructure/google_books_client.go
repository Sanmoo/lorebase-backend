package infrastructure

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/lorebase/lorebase-backend/book-catalog/internal/domain"
	"github.com/lorebase/lorebase-backend/book-catalog/internal/ports"
	"github.com/lorebase/lorebase-backend/shared/pkg/errors"
)

// Default Google Books API endpoint. It can be overridden via
// NewGoogleBooksClientWithURLs in tests.
const (
	defaultGoogleBooksBaseURL = "https://www.googleapis.com/books/v1"
	defaultTimeout            = 10 * time.Second
)

// googleBooksDefaultSearchLimit and googleBooksMaxSearchLimit clamp the
// page size requested from Google Books. The API itself caps at 40 and
// defaults to 10; the constants mirror the repository-level defaults in
// the same package.
const (
	googleBooksDefaultSearchLimit = 10
	googleBooksMaxSearchLimit     = 40
)

// GoogleBooksClient is the Google Books API-backed implementation of
// ports.BookMetadataProvider. Search and detail calls are plain GETs
// against /volumes with the API key passed as a query parameter.
type GoogleBooksClient struct {
	apiKey     string
	httpClient *http.Client
	baseURL    string
}

// NewGoogleBooksClient wires a production GoogleBooksClient using the
// default Google Books endpoint. The returned value satisfies
// ports.BookMetadataProvider.
func NewGoogleBooksClient(apiKey string) ports.BookMetadataProvider {
	return NewGoogleBooksClientWithURLs(apiKey, "", nil)
}

// NewGoogleBooksClientWithURLs wires a GoogleBooksClient with the
// supplied base URL and HTTP client. The constructor is used by tests
// to inject a fake server. An empty base URL falls back to the
// production default. A nil httpClient is replaced with a 10-second
// timeout client.
func NewGoogleBooksClientWithURLs(apiKey, baseURL string, httpClient *http.Client) *GoogleBooksClient {
	if baseURL == "" {
		baseURL = defaultGoogleBooksBaseURL
	}
	if httpClient == nil {
		httpClient = &http.Client{Timeout: defaultTimeout}
	}
	return &GoogleBooksClient{
		apiKey:     apiKey,
		httpClient: httpClient,
		baseURL:    baseURL,
	}
}

// googleBooksSearchResponse is the JSON body returned by
// /volumes?q=... The TotalItems count is ignored by the projection
// (search always returns the items present in the response page).
type googleBooksSearchResponse struct {
	TotalItems int                 `json:"totalItems"`
	Items      []googleBooksVolume `json:"items"`
}

// googleBooksVolume is the shape of a single item in the response.
// Only the fields the client projects are decoded.
type googleBooksVolume struct {
	ID         string                `json:"id"`
	VolumeInfo googleBooksVolumeInfo `json:"volumeInfo"`
}

type googleBooksVolumeInfo struct {
	Title               string                  `json:"title"`
	Authors             []string                `json:"authors"`
	Publisher           string                  `json:"publisher"`
	PublishedDate       string                  `json:"publishedDate"`
	Description         string                  `json:"description"`
	PageCount           int                     `json:"pageCount"`
	Categories          []string                `json:"categories"`
	ImageLinks          *googleBooksImageLinks  `json:"imageLinks"`
	IndustryIdentifiers []googleBooksIdentifier `json:"industryIdentifiers"`
}

type googleBooksImageLinks struct {
	Thumbnail string `json:"thumbnail"`
}

type googleBooksIdentifier struct {
	Type       string `json:"type"`
	Identifier string `json:"identifier"`
}

// normalizeCoverURL converts a Google Books thumbnail URL into a
// fully-qualified https URL. Google Books serves thumbnails over plain
// http; some responses are protocol-relative. URLs that already carry
// an https scheme are returned unchanged.
func normalizeCoverURL(raw string) string {
	if raw == "" {
		return ""
	}
	if strings.HasPrefix(raw, "http://") {
		return "https://" + strings.TrimPrefix(raw, "http://")
	}
	if strings.HasPrefix(raw, "//") {
		return "https:" + raw
	}
	return raw
}

// isbnFromIdentifiers projects the ISBN attribute from the volume's
// industry identifiers. ISBN-13 is preferred when present (CONTEXT.md:
// "ISBN-13 quando disponível"); ISBN-10 is the fallback so older
// editions still surface an ISBN in search.
func isbnFromIdentifiers(identifiers []googleBooksIdentifier) string {
	isbn10 := ""
	for _, id := range identifiers {
		switch id.Type {
		case "ISBN_13":
			return id.Identifier
		case "ISBN_10":
			isbn10 = id.Identifier
		}
	}
	return isbn10
}

// firstCategory returns the primary category of the volume, or "" when
// the volume has no categories. It feeds the Book.Genre attribute,
// consistent with the other catalogs' single-string genre.
func firstCategory(categories []string) string {
	if len(categories) == 0 {
		return ""
	}
	return categories[0]
}

// toSearchResult projects a single volume onto the lightweight
// ports.BookSearchResult shape. Volumes missing an id or a title are
// rejected (false). The returned Authors slice is a defensive copy.
func toSearchResult(vol googleBooksVolume) (ports.BookSearchResult, bool) {
	if strings.TrimSpace(vol.ID) == "" || strings.TrimSpace(vol.VolumeInfo.Title) == "" {
		return ports.BookSearchResult{}, false
	}
	info := vol.VolumeInfo
	var cover string
	if info.ImageLinks != nil {
		cover = normalizeCoverURL(info.ImageLinks.Thumbnail)
	}
	return ports.BookSearchResult{
		BookId:        vol.ID,
		Title:         info.Title,
		Authors:       append([]string(nil), info.Authors...),
		Isbn:          isbnFromIdentifiers(info.IndustryIdentifiers),
		PageCount:     info.PageCount,
		CoverUrl:      cover,
		Publisher:     info.Publisher,
		PublishedDate: info.PublishedDate,
		Description:   info.Description,
		Genre:         firstCategory(info.Categories),
	}, true
}

// toDomainBook projects a single volume onto a *domain.Book. It is
// used by GetBookDetails. A record missing an id or a title is treated
// as not found, mirroring the game-catalog provider behavior, so a
// malformed upstream response never materializes as a bogus Book.
func toDomainBook(vol googleBooksVolume) (*domain.Book, error) {
	if strings.TrimSpace(vol.ID) == "" || strings.TrimSpace(vol.VolumeInfo.Title) == "" {
		return nil, errors.NewNotFound("Book")
	}
	info := vol.VolumeInfo
	var cover string
	if info.ImageLinks != nil {
		cover = normalizeCoverURL(info.ImageLinks.Thumbnail)
	}
	return &domain.Book{
		BookId:        domain.NewBookId(vol.ID),
		Title:         info.Title,
		Authors:       append([]string(nil), info.Authors...),
		Isbn:          isbnFromIdentifiers(info.IndustryIdentifiers),
		PageCount:     info.PageCount,
		CoverUrl:      cover,
		Publisher:     info.Publisher,
		PublishedDate: info.PublishedDate,
		Description:   info.Description,
		Genre:         firstCategory(info.Categories),
		LastUpdated:   time.Now().UTC(),
	}, nil
}

// clampSearchLimit normalizes the limit parameter: non-positive values
// default to 10, values greater than 40 are clamped to 40 (the Google
// Books API cap).
func clampSearchLimit(limit int) int {
	if limit <= 0 {
		return googleBooksDefaultSearchLimit
	}
	if limit > googleBooksMaxSearchLimit {
		return googleBooksMaxSearchLimit
	}
	return limit
}

// clampPage normalizes the page parameter: non-positive values are
// treated as page 1.
func clampPage(page int) int {
	if page <= 0 {
		return 1
	}
	return page
}

// doGet performs a GET against the supplied path with the API key as a
// query parameter and decodes a JSON body into out. Non-200 statuses
// are wrapped as errors; 404 is mapped to a not-found DomainError so
// callers can surface a 404 via the use case.
func (c *GoogleBooksClient) doGet(ctx context.Context, path string, out interface{}) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return fmt.Errorf("failed to build google books request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to execute google books request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return errors.NewNotFound("Book")
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("google books returned status %d", resp.StatusCode)
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf("failed to decode google books response: %w", err)
	}
	return nil
}

// SearchBooks queries Google Books for volumes matching the query.
// page and limit are normalized: non-positive page defaults to 1,
// non-positive limit defaults to 10, limit > 40 is clamped to 40.
// The query is passed through as the q parameter, which matches
// title, author, ISBN, and subject. Volumes missing an id or a title
// are silently dropped.
func (c *GoogleBooksClient) SearchBooks(ctx context.Context, query string, page, limit int) ([]ports.BookSearchResult, error) {
	limit = clampSearchLimit(limit)
	page = clampPage(page)
	startIndex := (page - 1) * limit

	params := url.Values{}
	params.Set("q", query)
	params.Set("maxResults", strconv.Itoa(limit))
	params.Set("startIndex", strconv.Itoa(startIndex))
	params.Set("key", c.apiKey)

	var body googleBooksSearchResponse
	if err := c.doGet(ctx, "/volumes?"+params.Encode(), &body); err != nil {
		return nil, err
	}

	results := make([]ports.BookSearchResult, 0, len(body.Items))
	for _, vol := range body.Items {
		if r, ok := toSearchResult(vol); ok {
			results = append(results, r)
		}
	}
	return results, nil
}

// GetBookDetails fetches a single book by its Google Books volume id.
// A 404 from the API (and an empty/invalid record) is treated as not
// found so the caller can surface a 404 via the use case.
func (c *GoogleBooksClient) GetBookDetails(ctx context.Context, providerBookId string) (*domain.Book, error) {
	params := url.Values{}
	params.Set("key", c.apiKey)

	var vol googleBooksVolume
	if err := c.doGet(ctx, "/volumes/"+url.PathEscape(providerBookId)+"?"+params.Encode(), &vol); err != nil {
		return nil, err
	}
	return toDomainBook(vol)
}
