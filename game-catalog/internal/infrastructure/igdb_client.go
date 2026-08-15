package infrastructure

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/lorebase/lorebase-backend/game-catalog/internal/domain"
	"github.com/lorebase/lorebase-backend/game-catalog/internal/ports"
	"github.com/lorebase/lorebase-backend/shared/pkg/errors"
)

// Default IGDB and Twitch OAuth endpoints. They can be overridden via
// NewIgdbClientWithURLs in tests.
const (
	defaultIgdbBaseURL = "https://api.igdb.com"
	defaultTokenURL    = "https://id.twitch.tv/oauth2/token"
	defaultTimeout     = 10 * time.Second
)

// Field list requested in every Apicalypse body. The order mirrors the
// project convention (id, name, then the rest alphabetically grouped)
// and is the same in both the search and detail bodies so the result
// records are structurally identical.
const igdbFields = "id,name,summary,first_release_date,genres.name,cover.url,screenshots.id,screenshots.url,screenshots.width,screenshots.height,platforms.name,involved_companies.company.name,involved_companies.developer,involved_companies.publisher,franchises.name,game_modes.name"

// tokenSafetyWindow is subtracted from the expires_in value returned
// by the Twitch token endpoint. Tokens are refreshed proactively so
// that an in-flight request never races a soon-to-expire token.
const tokenSafetyWindow = 60 * time.Second

// igdbDefaultSearchLimit and igdbMaxSearchLimit clamp the page size
// requested from IGDB. The IGDB API itself caps at 500 but we keep
// the limit close to the BFF/UI requirement to keep response
// payloads small. They are prefixed to avoid collision with the
// repository-level defaultSearchLimit constant in the same package.
const (
	igdbDefaultSearchLimit = 20
	igdbMaxSearchLimit     = 50
)

// IgdbClient is the IGDB/Twitch-backed implementation of
// ports.GameMetadataProvider. It transparently refreshes the Twitch
// app access token and serializes concurrent calls with a mutex so
// the first caller of a token refresh performs the network call and
// the rest reuse the freshly-cached token.
type IgdbClient struct {
	clientID       string
	clientSecret   string
	httpClient     *http.Client
	igdbBaseURL    string
	tokenURL       string
	token          string
	tokenExpiresAt time.Time
	now            func() time.Time
	mu             sync.Mutex
}

// NewIgdbClient wires a production IgdbClient using the default IGDB
// and Twitch endpoints. The returned value satisfies
// ports.GameMetadataProvider.
func NewIgdbClient(clientID, clientSecret string) ports.GameMetadataProvider {
	return NewIgdbClientWithURLs(clientID, clientSecret, "", "", nil, nil)
}

// NewIgdbClientWithURLs wires an IgdbClient with the supplied base
// URLs and HTTP client. The constructor is used by tests to inject a
// fake server. Empty base URLs fall back to the production defaults.
// A nil httpClient is replaced with a 10-second timeout client. A
// nil now function is replaced with time.Now.
func NewIgdbClientWithURLs(
	clientID, clientSecret, igdbBaseURL, tokenURL string,
	httpClient *http.Client,
	now func() time.Time,
) *IgdbClient {
	if igdbBaseURL == "" {
		igdbBaseURL = defaultIgdbBaseURL
	}
	if tokenURL == "" {
		tokenURL = defaultTokenURL
	}
	if httpClient == nil {
		httpClient = &http.Client{Timeout: defaultTimeout}
	}
	if now == nil {
		now = time.Now
	}
	return &IgdbClient{
		clientID:     clientID,
		clientSecret: clientSecret,
		httpClient:   httpClient,
		igdbBaseURL:  igdbBaseURL,
		tokenURL:     tokenURL,
		now:          now,
	}
}

// twitchTokenResponse is the JSON body returned by the Twitch OAuth
// token endpoint. Only the fields the client cares about are
// decoded; the rest are ignored.
type twitchTokenResponse struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int    `json:"expires_in"`
	TokenType   string `json:"token_type"`
}

// igdbGameRecord is the shape of an item in the JSON array returned
// by /v4/games. Only the fields we project are decoded.
type igdbGameRecord struct {
	ID                int64            `json:"id"`
	Name              string           `json:"name"`
	Summary           string           `json:"summary"`
	FirstReleaseDate  int64            `json:"first_release_date"`
	Genres            []igdbNamedItem  `json:"genres"`
	Cover             *igdbCover       `json:"cover"`
	Screenshots       []igdbScreenshot `json:"screenshots"`
	Platforms         []igdbNamedItem  `json:"platforms"`
	GameModes         []igdbNamedItem  `json:"game_modes"`
	InvolvedCompanies []igdbInvolvedCo `json:"involved_companies"`
	Franchises        []igdbNamedItem  `json:"franchises"`
}

type igdbNamedItem struct {
	Name string `json:"name"`
}

type igdbCover struct {
	URL string `json:"url"`
}

// igdbScreenshot carries the dimensions required to reject portrait and
// square images. ID is used as a stable tie-breaker when IGDB returns
// multiple eligible landscape screenshots.
type igdbScreenshot struct {
	ID     int64  `json:"id"`
	URL    string `json:"url"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

type igdbInvolvedCo struct {
	Developer bool          `json:"developer"`
	Publisher bool          `json:"publisher"`
	Company   igdbNamedItem `json:"company"`
}

// ensureToken obtains a fresh Twitch app access token when the cached
// one is missing or about to expire. The mutex makes the
// check-then-act atomic so concurrent first callers only result in
// a single network round-trip.
func (c *IgdbClient) ensureToken(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.token != "" && c.now().Before(c.tokenExpiresAt) {
		return nil
	}

	values := url.Values{}
	values.Set("client_id", c.clientID)
	values.Set("client_secret", c.clientSecret)
	values.Set("grant_type", "client_credentials")

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.tokenURL, strings.NewReader(values.Encode()))
	if err != nil {
		return fmt.Errorf("failed to build twitch token request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to fetch twitch token: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("twitch token endpoint returned status %d", resp.StatusCode)
	}

	var body twitchTokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return fmt.Errorf("failed to decode twitch token response: %w", err)
	}

	expiresIn := time.Duration(body.ExpiresIn) * time.Second
	if expiresIn <= tokenSafetyWindow {
		// Very short or missing lifetime: still allow a single use but
		// schedule the next refresh immediately. This avoids an
		// infinite loop while honouring the safety window.
		expiresIn = tokenSafetyWindow
	}
	c.token = body.AccessToken
	c.tokenExpiresAt = c.now().Add(expiresIn - tokenSafetyWindow)
	return nil
}

// buildApicalypseQuery returns the Apicalypse body used for both
// search and detail calls. The fields clause is the same in both
// cases; the caller is responsible for appending the search/where
// clause and the limit/offset pair. Each clause (including the
// trailing fields clause) is terminated with a semicolon, which is
// the separator the Apicalypse grammar expects.
func buildApicalypseQuery(extraClauses ...string) string {
	parts := make([]string, 0, len(extraClauses)+1)
	parts = append(parts, "fields "+igdbFields)
	parts = append(parts, extraClauses...)
	for i := range parts {
		parts[i] = parts[i] + ";"
	}
	return strings.Join(parts, " ")
}

// escapeApicalypseString escapes a query string for use inside a
// double-quoted Apicalypse string. The Apicalypse grammar only
// recognises a few escape sequences; we replace the three that
// could break the body (backslash, double-quote, newline).
func escapeApicalypseString(s string) string {
	r := strings.NewReplacer(
		`\`, `\\`,
		`"`, `\"`,
		"\n", `\n`,
	)
	return r.Replace(s)
}

// formatReleaseDate converts a Unix timestamp returned by IGDB into
// an ISO-8601 date (YYYY-MM-DD) in UTC. A zero timestamp yields an
// empty string so the caller can distinguish "no data" from
// "1970-01-01".
func formatReleaseDate(unix int64) string {
	if unix <= 0 {
		return ""
	}
	return time.Unix(unix, 0).UTC().Format("2006-01-02")
}

// normalizeCoverURL converts a protocol-relative IGDB cover URL
// (//images.igdb.com/...) into a fully-qualified https URL. URLs
// that already carry a scheme are returned unchanged.
func normalizeCoverURL(raw string) string {
	if raw == "" {
		return ""
	}
	if strings.HasPrefix(raw, "//") {
		return "https:" + raw
	}
	return raw
}

// selectBackdropURL picks the landscape screenshot with the smallest IGDB ID,
// making the choice stable even if IGDB changes response order. The returned
// URL uses IGDB's 1080p rendition rather than the thumbnail rendition used by
// covers. Portrait, square, incomplete, and missing-URL screenshots are not
// eligible for a header backdrop.
func selectBackdropURL(screenshots []igdbScreenshot) string {
	var selected *igdbScreenshot
	for i := range screenshots {
		screenshot := &screenshots[i]
		if screenshot.URL == "" || screenshot.Height <= 0 || screenshot.Width <= screenshot.Height {
			continue
		}
		if selected == nil || screenshot.ID < selected.ID {
			selected = screenshot
		}
	}
	if selected == nil {
		return ""
	}
	return strings.Replace(normalizeCoverURL(selected.URL), "/t_thumb/", "/t_1080p/", 1)
}

// toSearchResult projects a single IGDB record onto the lightweight
// ports.GameSearchResult shape. The returned slices are defensive
// copies; the caller is free to mutate them.
func toSearchResult(rec igdbGameRecord) (ports.GameSearchResult, bool) {
	if rec.ID <= 0 || strings.TrimSpace(rec.Name) == "" {
		return ports.GameSearchResult{}, false
	}
	id := strconv.FormatInt(rec.ID, 10)
	var genres, platforms, gameModes, franchises []string
	if len(rec.Genres) > 0 {
		genres = []string{rec.Genres[0].Name}
	}
	for _, p := range rec.Platforms {
		platforms = append(platforms, p.Name)
	}
	for _, m := range rec.GameModes {
		gameModes = append(gameModes, m.Name)
	}
	if len(rec.Franchises) > 0 {
		franchises = []string{rec.Franchises[0].Name}
	}
	var developer, publisher string
	for _, ic := range rec.InvolvedCompanies {
		if ic.Developer && developer == "" {
			developer = ic.Company.Name
		}
		if ic.Publisher && publisher == "" {
			publisher = ic.Company.Name
		}
	}

	var cover string
	if rec.Cover != nil {
		cover = normalizeCoverURL(rec.Cover.URL)
	}

	return ports.GameSearchResult{
		GameId:      id,
		Title:       rec.Name,
		Summary:     rec.Summary,
		Genre:       firstOrEmpty(genres),
		CoverUrl:    cover,
		ReleaseDate: formatReleaseDate(rec.FirstReleaseDate),
		Platforms:   platforms,
		Developer:   developer,
		Publisher:   publisher,
		Franchise:   firstOrEmpty(franchises),
		GameModes:   gameModes,
		IgdbId:      id,
	}, true
}

// toDomainGame projects a single IGDB record onto a *domain.Game. It
// is used by GetGameDetails. The record is validated up front (id and
// title are both required) and the resulting Game is built directly
// from the record's fields because the inputs are already known to
// be valid; the use case's cache logic relies on the
// LastUpdated-stamped aggregate. The returned game has a non-zero
// LastUpdated so the use case can decide whether to cache it.
func toDomainGame(rec igdbGameRecord) (*domain.Game, error) {
	if rec.ID <= 0 || strings.TrimSpace(rec.Name) == "" {
		return nil, errors.NewNotFound("Game")
	}
	id := strconv.FormatInt(rec.ID, 10)

	var genre string
	if len(rec.Genres) > 0 {
		genre = rec.Genres[0].Name
	}
	platforms := make([]string, 0, len(rec.Platforms))
	for _, p := range rec.Platforms {
		platforms = append(platforms, p.Name)
	}
	gameModes := make([]string, 0, len(rec.GameModes))
	for _, m := range rec.GameModes {
		gameModes = append(gameModes, m.Name)
	}
	var franchise string
	if len(rec.Franchises) > 0 {
		franchise = rec.Franchises[0].Name
	}
	var developer, publisher string
	for _, ic := range rec.InvolvedCompanies {
		if ic.Developer && developer == "" {
			developer = ic.Company.Name
		}
		if ic.Publisher && publisher == "" {
			publisher = ic.Company.Name
		}
	}

	var cover string
	if rec.Cover != nil {
		cover = normalizeCoverURL(rec.Cover.URL)
	}

	return &domain.Game{
		GameId:           domain.NewGameId(id),
		Title:            rec.Name,
		Summary:          rec.Summary,
		Genre:            genre,
		CoverUrl:         cover,
		BackdropUrl:      selectBackdropURL(rec.Screenshots),
		BackdropResolved: true,
		ReleaseDate:      formatReleaseDate(rec.FirstReleaseDate),
		Platforms:        platforms,
		Developer:        developer,
		Publisher:        publisher,
		Franchise:        franchise,
		GameModes:        gameModes,
		IgdbId:           id,
		LastUpdated:      time.Now().UTC(),
	}, nil
}

// firstOrEmpty returns the first element of a string slice or "" if
// the slice is empty/nil. It exists to keep the projection code
// readable.
func firstOrEmpty(s []string) string {
	if len(s) == 0 {
		return ""
	}
	return s[0]
}

// clampSearchLimit normalizes the limit parameter: non-positive
// values default to 20, values greater than 50 are clamped to 50.
func clampSearchLimit(limit int) int {
	if limit <= 0 {
		return igdbDefaultSearchLimit
	}
	if limit > igdbMaxSearchLimit {
		return igdbMaxSearchLimit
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

// doIGDB POSTs the supplied Apicalypse body to /v4/games and decodes
// the JSON array response. It transparently ensures a valid Twitch
// token first and wraps non-200 status codes as errors.
func (c *IgdbClient) doIGDB(ctx context.Context, body string) ([]igdbGameRecord, error) {
	if err := c.ensureToken(ctx); err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.igdbBaseURL+"/v4/games", strings.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to build igdb request: %w", err)
	}
	req.Header.Set("Client-ID", c.clientID)
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "text/plain")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute igdb request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("igdb returned status %d", resp.StatusCode)
	}

	var records []igdbGameRecord
	if err := json.NewDecoder(resp.Body).Decode(&records); err != nil {
		return nil, fmt.Errorf("failed to decode igdb response: %w", err)
	}
	return records, nil
}

// SearchGames queries IGDB for games whose title matches the query.
// page and limit are normalized: non-positive page defaults to 1,
// non-positive limit defaults to 20, limit > 50 is clamped to 50.
// An empty query omits the search clause so the same call shape can
// be reused for "list" semantics. Records missing an id or a name
// are silently dropped.
func (c *IgdbClient) SearchGames(ctx context.Context, query string, page, limit int) ([]ports.GameSearchResult, error) {
	limit = clampSearchLimit(limit)
	page = clampPage(page)
	offset := (page - 1) * limit

	clauses := []string{}
	if query != "" {
		clauses = append(clauses, fmt.Sprintf(`search "%s"`, escapeApicalypseString(query)))
	}
	clauses = append(clauses,
		fmt.Sprintf("limit %d", limit),
		fmt.Sprintf("offset %d", offset),
	)
	body := buildApicalypseQuery(clauses...)

	records, err := c.doIGDB(ctx, body)
	if err != nil {
		return nil, err
	}

	results := make([]ports.GameSearchResult, 0, len(records))
	for _, rec := range records {
		if r, ok := toSearchResult(rec); ok {
			results = append(results, r)
		}
	}
	return results, nil
}

// GetGameDetails fetches a single game by its IGDB id. The empty
// result case is treated as not found so the caller can surface a
// 404 via the use case.
func (c *IgdbClient) GetGameDetails(ctx context.Context, providerGameId string) (*domain.Game, error) {
	body := buildApicalypseQuery(
		fmt.Sprintf("where id = %s", providerGameId),
		"limit 1",
	)

	records, err := c.doIGDB(ctx, body)
	if err != nil {
		return nil, err
	}
	if len(records) == 0 {
		return nil, errors.NewNotFound("Game")
	}
	return toDomainGame(records[0])
}
