package infrastructure

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/lorebase/lorebase-backend/game-catalog/internal/ports"
	"github.com/lorebase/lorebase-backend/shared/pkg/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeIGDBServer is a tiny httptest.Server-backed IGDB API + Twitch
// token server. It records the bodies it receives, the number of token
// calls, and the number of IGDB calls so individual tests can assert
// on call counts.
type fakeIGDBServer struct {
	Server        *httptest.Server
	TokenCalls    int32
	IGDBCalls     int32
	LastIGDBBody  string
	LastIGDBPath  string
	LastIGDBQuery string
	TokenFn       func() (status int, body string)
	IGDBFn        func(path string, body string) (status int, payload string)
	NowFn         func() time.Time
}

func newFakeIGDBServer(t *testing.T) *fakeIGDBServer {
	t.Helper()
	f := &fakeIGDBServer{
		TokenFn: func() (int, string) {
			return http.StatusOK, `{"access_token":"twitch-token-1","expires_in":3600,"token_type":"bearer"}`
		},
		IGDBFn: func(path string, body string) (int, string) {
			// default: empty JSON array
			return http.StatusOK, "[]"
		},
	}
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, "/oauth2/token"):
			atomic.AddInt32(&f.TokenCalls, 1)
			status, body := f.TokenFn()
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(status)
			_, _ = w.Write([]byte(body))
		default:
			atomic.AddInt32(&f.IGDBCalls, 1)
			bodyBytes := make([]byte, 0, 256)
			buf := make([]byte, 256)
			for {
				n, _ := r.Body.Read(buf)
				if n > 0 {
					bodyBytes = append(bodyBytes, buf[:n]...)
				}
				if n == 0 {
					break
				}
			}
			f.LastIGDBPath = r.URL.Path
			f.LastIGDBQuery = r.URL.RawQuery
			f.LastIGDBBody = string(bodyBytes)
			status, payload := f.IGDBFn(r.URL.Path, string(bodyBytes))
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(status)
			_, _ = w.Write([]byte(payload))
		}
	}))
	t.Cleanup(f.Server.Close)
	return f
}

// newClient wires an IgdbClient to the fake server. The base URL is
// stripped of any trailing slash so the client can append "/v4/games"
// without producing a double slash.
func newClient(f *fakeIGDBServer) *IgdbClient {
	igdbBase := strings.TrimRight(f.Server.URL, "/")
	tokenURL := igdbBase + "/oauth2/token"
	return NewIgdbClientWithURLs("test-client", "test-secret", igdbBase, tokenURL, f.Server.Client(), f.NowFn)
}

func TestNewIgdbClient_BuildsClient(t *testing.T) {
	c := NewIgdbClient("client", "secret")
	assert.NotNil(t, c)
}

func TestNewIgdbClientWithURLs_DefaultsToProductionURLs(t *testing.T) {
	c := NewIgdbClientWithURLs("client", "secret", "", "", nil, nil)
	require.NotNil(t, c)
	assert.Equal(t, "https://api.igdb.com", c.igdbBaseURL)
	assert.Equal(t, "https://id.twitch.tv/oauth2/token", c.tokenURL)
	assert.NotNil(t, c.httpClient)
	assert.Equal(t, 10*time.Second, c.httpClient.Timeout)
}

func TestNewIgdbClientWithURLs_PreservesCustomValues(t *testing.T) {
	httpClient := &http.Client{Timeout: 5 * time.Second}
	c := NewIgdbClientWithURLs("client", "secret", "https://igdb.example", "https://token.example", httpClient, nil)
	require.NotNil(t, c)
	assert.Equal(t, "https://igdb.example", c.igdbBaseURL)
	assert.Equal(t, "https://token.example", c.tokenURL)
	assert.Same(t, httpClient, c.httpClient)
}

func TestIgdbClient_SatisfiesGameMetadataProvider(t *testing.T) {
	var _ ports.GameMetadataProvider = NewIgdbClient("c", "s")
}

func TestIgdbClient_FetchesAndCachesTwitchToken(t *testing.T) {
	f := newFakeIGDBServer(t)
	f.IGDBFn = func(path string, body string) (int, string) {
		return http.StatusOK, `[{"id": 1020, "name": "Example"}]`
	}
	c := newClient(f)

	ctx := context.Background()
	_, err := c.SearchGames(ctx, "zelda", 1, 5)
	require.NoError(t, err)
	_, err = c.SearchGames(ctx, "mario", 1, 5)
	require.NoError(t, err)

	assert.EqualValues(t, 1, atomic.LoadInt32(&f.TokenCalls))
}

func TestIgdbClient_RefreshesTokenWhenExpired(t *testing.T) {
	current := time.Now().UTC()
	f := newFakeIGDBServer(t)
	f.NowFn = func() time.Time { return current }
	f.IGDBFn = func(path string, body string) (int, string) {
		return http.StatusOK, `[{"id":1,"name":"x"}]`
	}
	c := newClient(f)

	ctx := context.Background()
	_, err := c.SearchGames(ctx, "a", 1, 1)
	require.NoError(t, err)
	// Move clock past expiry
	current = current.Add(2 * time.Hour)
	_, err = c.SearchGames(ctx, "b", 1, 1)
	require.NoError(t, err)

	assert.EqualValues(t, 2, atomic.LoadInt32(&f.TokenCalls))
}

func TestIgdbClient_RefreshesTokenAfterSafetyWindow(t *testing.T) {
	current := time.Now().UTC()
	f := newFakeIGDBServer(t)
	f.NowFn = func() time.Time { return current }
	// expires_in = 60 seconds; safety window is 60s, so any positive elapsed time triggers refresh
	f.TokenFn = func() (int, string) {
		return http.StatusOK, `{"access_token":"twitch-token","expires_in":60,"token_type":"bearer"}`
	}
	f.IGDBFn = func(path string, body string) (int, string) {
		return http.StatusOK, `[{"id":1,"name":"x"}]`
	}
	c := newClient(f)

	ctx := context.Background()
	_, err := c.SearchGames(ctx, "a", 1, 1)
	require.NoError(t, err)
	// Move clock by 1s — past the safety window
	current = current.Add(1 * time.Second)
	_, err = c.SearchGames(ctx, "b", 1, 1)
	require.NoError(t, err)

	assert.EqualValues(t, 2, atomic.LoadInt32(&f.TokenCalls))
}

func TestIgdbClient_SearchGamesMapsFields(t *testing.T) {
	f := newFakeIGDBServer(t)
	f.IGDBFn = func(path string, body string) (int, string) {
		// 1767225600 = 2026-01-01 UTC
		return http.StatusOK, fmt.Sprintf(`[{
			"id": 1020,
			"name": "Example Game",
			"summary": "An example game",
			"first_release_date": 1767225600,
			"genres": [{"name":"RPG"}],
			"cover": {"url":"//images.igdb.com/igdb/image/upload/t_cover_big/co1.jpg"},
			"platforms": [{"name":"PC"},{"name":"PS5"}],
			"game_modes": [{"name":"Single player"},{"name":"Co-op"}],
			"involved_companies": [
				{"developer": true, "company": {"name":"Dev Studio"}},
				{"publisher": true, "company": {"name":"Pub Co"}}
			],
			"franchises": [{"name":"Example Franchise"}]
		}]`)
	}
	c := newClient(f)

	results, err := c.SearchGames(context.Background(), "example", 1, 5)
	require.NoError(t, err)
	require.Len(t, results, 1)

	got := results[0]
	assert.Equal(t, "1020", got.GameId)
	assert.Equal(t, "Example Game", got.Title)
	assert.Equal(t, "An example game", got.Summary)
	assert.Equal(t, "RPG", got.Genre)
	assert.Equal(t, "https://images.igdb.com/igdb/image/upload/t_cover_big/co1.jpg", got.CoverUrl)
	assert.Equal(t, "2026-01-01", got.ReleaseDate)
	assert.Equal(t, []string{"PC", "PS5"}, got.Platforms)
	assert.Equal(t, "Dev Studio", got.Developer)
	assert.Equal(t, "Pub Co", got.Publisher)
	assert.Equal(t, "Example Franchise", got.Franchise)
	assert.Equal(t, []string{"Single player", "Co-op"}, got.GameModes)
	assert.Equal(t, "1020", got.IgdbId)
}

func TestIgdbClient_SearchGamesSkipsMissingIdOrName(t *testing.T) {
	f := newFakeIGDBServer(t)
	f.IGDBFn = func(path string, body string) (int, string) {
		// Two valid + one missing name + one missing id
		return http.StatusOK, `[
			{"id": 1, "name": "Good A"},
			{"id": 0, "name": "Missing Id"},
			{"id": 2, "name": ""},
			{"id": 3, "name": "Good B"}
		]`
	}
	c := newClient(f)

	results, err := c.SearchGames(context.Background(), "any", 1, 10)
	require.NoError(t, err)
	require.Len(t, results, 2)
	assert.Equal(t, "Good A", results[0].Title)
	assert.Equal(t, "Good B", results[1].Title)
}

func TestIgdbClient_SearchGamesNormalizesCoverURL(t *testing.T) {
	f := newFakeIGDBServer(t)
	f.IGDBFn = func(path string, body string) (int, string) {
		return http.StatusOK, `[
			{"id": 1, "name": "X", "cover": {"url": "//images.igdb.com/co1.jpg"}},
			{"id": 2, "name": "Y", "cover": {"url": "https://other.example/co2.jpg"}},
			{"id": 3, "name": "Z"}
		]`
	}
	c := newClient(f)

	results, err := c.SearchGames(context.Background(), "any", 1, 10)
	require.NoError(t, err)
	require.Len(t, results, 3)
	assert.Equal(t, "https://images.igdb.com/co1.jpg", results[0].CoverUrl)
	assert.Equal(t, "https://other.example/co2.jpg", results[1].CoverUrl)
	assert.Equal(t, "", results[2].CoverUrl)
}

func TestIgdbClient_SearchGamesBuildsApicalypseQuery(t *testing.T) {
	f := newFakeIGDBServer(t)
	f.IGDBFn = func(path string, body string) (int, string) {
		return http.StatusOK, `[{"id":1,"name":"x"}]`
	}
	c := newClient(f)

	_, err := c.SearchGames(context.Background(), "zelda botw", 2, 20)
	require.NoError(t, err)

	body := f.LastIGDBBody
	assert.Contains(t, body, `search "zelda botw"`)
	assert.Contains(t, body, "fields ")
	assert.Contains(t, body, "id,name,summary")
	assert.Contains(t, body, "limit 20;")
	assert.Contains(t, body, "offset 20;")
	assert.Equal(t, "/v4/games", f.LastIGDBPath)
}

func TestIgdbClient_SearchGamesLimitClamping(t *testing.T) {
	cases := []struct {
		name        string
		page, limit int
		wantOffset  string
		wantLimit   string
	}{
		{"limitZeroDefaultsTo20", 1, 0, "offset 0;", "limit 20;"},
		{"limitNegativeDefaultsTo20", 1, -5, "offset 0;", "limit 20;"},
		{"limitAbove50ClampedTo50", 1, 100, "offset 0;", "limit 50;"},
		{"pageZeroTreatedAs1", 0, 10, "offset 0;", "limit 10;"},
		{"pageNegativeTreatedAs1", -3, 10, "offset 0;", "limit 10;"},
		{"page2Limit10Offset10", 2, 10, "offset 10;", "limit 10;"},
		{"page3Limit5Offset10", 3, 5, "offset 10;", "limit 5;"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newFakeIGDBServer(t)
			f.IGDBFn = func(path string, body string) (int, string) {
				return http.StatusOK, `[{"id":1,"name":"x"}]`
			}
			c := newClient(f)
			_, err := c.SearchGames(context.Background(), "q", tc.page, tc.limit)
			require.NoError(t, err)
			assert.Contains(t, f.LastIGDBBody, tc.wantOffset)
			assert.Contains(t, f.LastIGDBBody, tc.wantLimit)
		})
	}
}

func TestIgdbClient_SearchGamesEmptyQueryOmitsSearchClause(t *testing.T) {
	f := newFakeIGDBServer(t)
	f.IGDBFn = func(path string, body string) (int, string) {
		return http.StatusOK, `[]`
	}
	c := newClient(f)

	_, err := c.SearchGames(context.Background(), "", 1, 10)
	require.NoError(t, err)
	assert.NotContains(t, f.LastIGDBBody, "search")
	assert.Contains(t, f.LastIGDBBody, "fields ")
	assert.Contains(t, f.LastIGDBBody, "limit 10;")
	assert.Contains(t, f.LastIGDBBody, "offset 0;")
}

func TestIgdbClient_SearchGamesMultipleGenresJoinedWithFirst(t *testing.T) {
	f := newFakeIGDBServer(t)
	f.IGDBFn = func(path string, body string) (int, string) {
		return http.StatusOK, `[
			{"id": 1, "name": "X", "genres": [{"name":"Action"}, {"name":"Adventure"}]}
		]`
	}
	c := newClient(f)

	results, err := c.SearchGames(context.Background(), "any", 1, 1)
	require.NoError(t, err)
	require.Len(t, results, 1)
	// First genre wins (matches the spec / search_games.go pattern)
	assert.Equal(t, "Action", results[0].Genre)
}

func TestIgdbClient_SearchGamesMultipleFranchisesJoinedWithFirst(t *testing.T) {
	f := newFakeIGDBServer(t)
	f.IGDBFn = func(path string, body string) (int, string) {
		return http.StatusOK, `[
			{"id": 1, "name": "X", "franchises": [{"name":"A"}, {"name":"B"}]}
		]`
	}
	c := newClient(f)
	results, err := c.SearchGames(context.Background(), "any", 1, 1)
	require.NoError(t, err)
	require.Len(t, results, 1)
	assert.Equal(t, "A", results[0].Franchise)
}

func TestIgdbClient_SearchGamesSkipsReleaseDateWhenZero(t *testing.T) {
	f := newFakeIGDBServer(t)
	f.IGDBFn = func(path string, body string) (int, string) {
		return http.StatusOK, `[
			{"id": 1, "name": "X", "first_release_date": 0}
		]`
	}
	c := newClient(f)
	results, err := c.SearchGames(context.Background(), "any", 1, 1)
	require.NoError(t, err)
	require.Len(t, results, 1)
	assert.Equal(t, "", results[0].ReleaseDate)
}

func TestIgdbClient_GetGameDetailsMapsFullRecord(t *testing.T) {
	f := newFakeIGDBServer(t)
	f.IGDBFn = func(path string, body string) (int, string) {
		return http.StatusOK, fmt.Sprintf(`[{
			"id": 1020,
			"name": "Example Game",
			"summary": "An example game",
			"first_release_date": 1767225600,
			"genres": [{"name":"RPG"}],
			"cover": {"url":"//images.igdb.com/igdb/image/upload/t_cover_big/co1.jpg"},
			"screenshots": [
				{"id": 30, "url": "//images.igdb.com/igdb/image/upload/t_thumb/portrait.jpg", "width": 600, "height": 900},
				{"id": 20, "url": "//images.igdb.com/igdb/image/upload/t_thumb/second.jpg", "width": 1920, "height": 1080},
				{"id": 10, "url": "//images.igdb.com/igdb/image/upload/t_thumb/first.jpg", "width": 1280, "height": 720}
			],
			"platforms": [{"name":"PC"},{"name":"PS5"}],
			"game_modes": [{"name":"Single player"}],
			"involved_companies": [
				{"developer": true, "company": {"name":"Dev Studio"}},
				{"publisher": true, "company": {"name":"Pub Co"}}
			],
			"franchises": [{"name":"Example Franchise"}]
		}]`)
	}
	c := newClient(f)

	got, err := c.GetGameDetails(context.Background(), "1020")
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "1020", got.GameId.String())
	assert.Equal(t, "Example Game", got.Title)
	assert.Equal(t, "An example game", got.Summary)
	assert.Equal(t, "RPG", got.Genre)
	assert.Equal(t, "https://images.igdb.com/igdb/image/upload/t_cover_big/co1.jpg", got.CoverUrl)
	assert.Equal(t, "https://images.igdb.com/igdb/image/upload/t_1080p/first.jpg", got.BackdropUrl)
	assert.True(t, got.BackdropResolved)
	assert.Equal(t, "2026-01-01", got.ReleaseDate)
	assert.Equal(t, []string{"PC", "PS5"}, got.Platforms)
	assert.Equal(t, "Dev Studio", got.Developer)
	assert.Equal(t, "Pub Co", got.Publisher)
	assert.Equal(t, "Example Franchise", got.Franchise)
	assert.Equal(t, []string{"Single player"}, got.GameModes)
	assert.Equal(t, "1020", got.IgdbId)
	assert.False(t, got.LastUpdated.IsZero())
}

func TestSelectBackdropURL_ReturnsEmptyWithoutLandscapeScreenshot(t *testing.T) {
	assert.Empty(t, selectBackdropURL([]igdbScreenshot{
		{ID: 1, URL: "//images.igdb.com/igdb/image/upload/t_thumb/portrait.jpg", Width: 600, Height: 900},
		{ID: 2, URL: "//images.igdb.com/igdb/image/upload/t_thumb/square.jpg", Width: 800, Height: 800},
		{ID: 3, URL: "", Width: 1920, Height: 1080},
		{ID: 4, URL: "//images.igdb.com/igdb/image/upload/t_thumb/missing-size.jpg", Width: 1920},
	}))
}

func TestIgdbClient_GetGameDetailsBuildsWhereQuery(t *testing.T) {
	f := newFakeIGDBServer(t)
	f.IGDBFn = func(path string, body string) (int, string) {
		return http.StatusOK, `[]`
	}
	c := newClient(f)

	_, _ = c.GetGameDetails(context.Background(), "4242")
	assert.Equal(t, "/v4/games", f.LastIGDBPath)
	assert.Contains(t, f.LastIGDBBody, "where id = 4242;")
	assert.Contains(t, f.LastIGDBBody, "limit 1;")
	assert.Contains(t, f.LastIGDBBody, "screenshots.id,screenshots.url,screenshots.width,screenshots.height")
}

func TestIgdbClient_GetGameDetailsNotFound(t *testing.T) {
	f := newFakeIGDBServer(t)
	f.IGDBFn = func(path string, body string) (int, string) {
		return http.StatusOK, `[]`
	}
	c := newClient(f)

	got, err := c.GetGameDetails(context.Background(), "99999")
	assert.Nil(t, got)
	require.Error(t, err)
	assert.True(t, errors.IsNotFound(err))
}

func TestIgdbClient_TokenEndpointError(t *testing.T) {
	f := newFakeIGDBServer(t)
	f.TokenFn = func() (int, string) {
		return http.StatusBadRequest, `{"status":400,"message":"invalid client"}`
	}
	f.IGDBFn = func(path string, body string) (int, string) {
		return http.StatusOK, `[{"id":1,"name":"x"}]`
	}
	c := newClient(f)

	_, err := c.SearchGames(context.Background(), "x", 1, 1)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "twitch token")
}

func TestIgdbClient_IGDBError(t *testing.T) {
	f := newFakeIGDBServer(t)
	f.IGDBFn = func(path string, body string) (int, string) {
		return http.StatusInternalServerError, `internal error`
	}
	c := newClient(f)

	_, err := c.SearchGames(context.Background(), "x", 1, 1)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "500")
}

func TestIgdbClient_IGDBErrorOnGetGameDetails(t *testing.T) {
	f := newFakeIGDBServer(t)
	f.IGDBFn = func(path string, body string) (int, string) {
		return http.StatusInternalServerError, `internal error`
	}
	c := newClient(f)

	_, err := c.GetGameDetails(context.Background(), "1")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "500")
}

func TestIgdbClient_IGDBDecodeError(t *testing.T) {
	f := newFakeIGDBServer(t)
	f.IGDBFn = func(path string, body string) (int, string) {
		return http.StatusOK, `{not json`
	}
	c := newClient(f)

	_, err := c.SearchGames(context.Background(), "x", 1, 1)
	require.Error(t, err)
}

func TestIgdbClient_IGDBDecodeErrorOnGetGameDetails(t *testing.T) {
	f := newFakeIGDBServer(t)
	f.IGDBFn = func(path string, body string) (int, string) {
		return http.StatusOK, `{not json`
	}
	c := newClient(f)

	_, err := c.GetGameDetails(context.Background(), "1")
	require.Error(t, err)
}

func TestIgdbClient_SendsAuthHeaders(t *testing.T) {
	f := newFakeIGDBServer(t)
	capturedHeaders := http.Header{}
	f.Server.Close()
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, "/oauth2/token"):
			atomic.AddInt32(&f.TokenCalls, 1)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"access_token":"abc","expires_in":3600,"token_type":"bearer"}`))
		default:
			atomic.AddInt32(&f.IGDBCalls, 1)
			capturedHeaders = r.Header.Clone()
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`[{"id":1,"name":"x"}]`))
		}
	}))
	t.Cleanup(f.Server.Close)

	c := newClient(f)
	_, err := c.SearchGames(context.Background(), "x", 1, 1)
	require.NoError(t, err)

	assert.Equal(t, "test-client", capturedHeaders.Get("Client-ID"))
	assert.Equal(t, "Bearer abc", capturedHeaders.Get("Authorization"))
	assert.Equal(t, "text/plain", capturedHeaders.Get("Content-Type"))
}

func TestIgdbClient_SearchGamesReturnsEmptySliceForEmptyResponse(t *testing.T) {
	f := newFakeIGDBServer(t)
	f.IGDBFn = func(path string, body string) (int, string) {
		return http.StatusOK, `[]`
	}
	c := newClient(f)
	results, err := c.SearchGames(context.Background(), "x", 1, 1)
	require.NoError(t, err)
	assert.NotNil(t, results)
	assert.Empty(t, results)
}

func TestIgdbClient_SearchGamesEmptyCoverURLString(t *testing.T) {
	// `{"cover": {"url": ""}}` exercises the `normalizeCoverURL("")`
	// branch (the Cover pointer is non-nil but the URL field is empty).
	f := newFakeIGDBServer(t)
	f.IGDBFn = func(path string, body string) (int, string) {
		return http.StatusOK, `[
			{"id": 1, "name": "X", "cover": {"url": ""}}
		]`
	}
	c := newClient(f)
	results, err := c.SearchGames(context.Background(), "any", 1, 1)
	require.NoError(t, err)
	require.Len(t, results, 1)
	assert.Equal(t, "", results[0].CoverUrl)
}

func TestIgdbClient_TokenEndpointDecodeError(t *testing.T) {
	// 200 OK with a body that is not JSON triggers the decoder error
	// path in ensureToken.
	f := newFakeIGDBServer(t)
	f.TokenFn = func() (int, string) {
		return http.StatusOK, `{not valid json`
	}
	f.IGDBFn = func(path string, body string) (int, string) {
		return http.StatusOK, `[{"id":1,"name":"x"}]`
	}
	c := newClient(f)
	_, err := c.SearchGames(context.Background(), "x", 1, 1)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "twitch token")
}

func TestIgdbClient_TokenEndpointNetworkError(t *testing.T) {
	// Inject a client whose transport always returns a network error
	// so the httpClient.Do error path in ensureToken is exercised.
	f := newFakeIGDBServer(t)
	igdbBase := strings.TrimRight(f.Server.URL, "/")
	tokenURL := igdbBase + "/oauth2/token"
	c := NewIgdbClientWithURLs(
		"c", "s",
		igdbBase, tokenURL,
		&http.Client{Transport: errTransport{err: errTestNetwork}},
		nil,
	)
	_, err := c.SearchGames(context.Background(), "x", 1, 1)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "twitch token")
}

func TestIgdbClient_IGDBNetworkError(t *testing.T) {
	// Inject a client whose transport returns a network error for
	// non-token requests so doIGDB's httpClient.Do error path is
	// exercised.
	f := newFakeIGDBServer(t)
	igdbBase := strings.TrimRight(f.Server.URL, "/")
	tokenURL := igdbBase + "/oauth2/token"
	c := NewIgdbClientWithURLs(
		"c", "s",
		igdbBase, tokenURL,
		&http.Client{Transport: tokenAwareTransport{tokenURL: tokenURL, err: errTestNetwork}},
		nil,
	)
	_, err := c.SearchGames(context.Background(), "x", 1, 1)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "igdb request")
}

func TestIgdbClient_NewRequestErrorOnTokenFetch(t *testing.T) {
	// A token URL containing a space is rejected by
	// http.NewRequestWithContext, exercising the first error path
	// in ensureToken.
	c := NewIgdbClientWithURLs("c", "s", "https://igdb.example", "ht tp://invalid", &http.Client{}, nil)
	_, err := c.SearchGames(context.Background(), "x", 1, 1)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "twitch token request")
}

func TestIgdbClient_NewRequestErrorOnIGDBFetch(t *testing.T) {
	// A base URL containing a space makes the concatenated IGDB URL
	// invalid, exercising the first error path in doIGDB. The token
	// URL must be valid so ensureToken succeeds first.
	f := newFakeIGDBServer(t)
	tokenURL := strings.TrimRight(f.Server.URL, "/") + "/oauth2/token"
	c := NewIgdbClientWithURLs("c", "s", "ht tp://igdb", tokenURL, f.Server.Client(), nil)
	_, err := c.SearchGames(context.Background(), "x", 1, 1)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "igdb request")
}

func TestIgdbClient_GetGameDetailsInvalidRecordReturnsNotFound(t *testing.T) {
	// An IGDB record with a non-zero id but an empty name is rejected
	// by toDomainGame via the `rec.ID <= 0 || strings.TrimSpace(...)`
	// branch. Because GetGameDetails only invokes toDomainGame for
	// non-empty records, we have to feed a record that passes the
	// empty-array guard but fails the in-record check. The
	// toSearchResult-equivalent check lives inside toDomainGame.
	f := newFakeIGDBServer(t)
	f.IGDBFn = func(path string, body string) (int, string) {
		return http.StatusOK, `[{"id": 0, "name": "x"}]`
	}
	c := newClient(f)
	got, err := c.GetGameDetails(context.Background(), "0")
	assert.Nil(t, got)
	require.Error(t, err)
	assert.True(t, errors.IsNotFound(err))
}

func TestIgdbClient_toDomainGame_RejectsInvalidRecord(t *testing.T) {
	// Direct test of toDomainGame for an invalid record (id == 0).
	_, err := toDomainGame(igdbGameRecord{ID: 0, Name: "x"})
	require.Error(t, err)
	assert.True(t, errors.IsNotFound(err))
}

func TestNormalizeCoverURL(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"empty", "", ""},
		{"protocol_relative", "//images.igdb.com/x.jpg", "https://images.igdb.com/x.jpg"},
		{"https", "https://images.igdb.com/x.jpg", "https://images.igdb.com/x.jpg"},
		{"http", "http://images.igdb.com/x.jpg", "http://images.igdb.com/x.jpg"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, normalizeCoverURL(tc.in))
		})
	}
}

func TestEscapeApicalypseString(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"plain", "zelda", "zelda"},
		{"with_quotes", `zel"da`, `zel\"da`},
		{"with_backslash", `zel\da`, `zel\\da`},
		{"with_newline", "zel\nda", `zel\nda`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, escapeApicalypseString(tc.in))
		})
	}
}

func TestFormatReleaseDate(t *testing.T) {
	cases := []struct {
		name string
		in   int64
		want string
	}{
		{"zero", 0, ""},
		{"negative", -1, ""},
		{"known_date", 1767225600, "2026-01-01"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, formatReleaseDate(tc.in))
		})
	}
}

func TestClampHelpers(t *testing.T) {
	assert.Equal(t, 20, clampSearchLimit(0))
	assert.Equal(t, 20, clampSearchLimit(-1))
	assert.Equal(t, 20, clampSearchLimit(20))
	assert.Equal(t, 50, clampSearchLimit(51))
	assert.Equal(t, 50, clampSearchLimit(50))
	assert.Equal(t, 1, clampPage(0))
	assert.Equal(t, 1, clampPage(-3))
	assert.Equal(t, 5, clampPage(5))
}

func TestFirstOrEmpty(t *testing.T) {
	assert.Equal(t, "", firstOrEmpty(nil))
	assert.Equal(t, "", firstOrEmpty([]string{}))
	assert.Equal(t, "a", firstOrEmpty([]string{"a", "b"}))
}

// errTestNetwork is a sentinel error used by the transport-level
// error-injection helpers below.
var errTestNetwork = errTransportSentinel("simulated network error")

type errTransportSentinel string

func (e errTransportSentinel) Error() string { return string(e) }

// errTransport always returns err from RoundTrip. It is used to
// exercise the httpClient.Do error path in ensureToken.
type errTransport struct{ err error }

func (t errTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return nil, t.err
}

// tokenAwareTransport delegates token calls to a real handler and
// returns err for IGDB calls. It exercises the doIGDB network error
// path while still allowing the prerequisite token fetch to succeed.
type tokenAwareTransport struct {
	tokenURL string
	err      error
}

func (t tokenAwareTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.URL.String() == t.tokenURL {
		// Forward to a real handler for the token endpoint so the
		// client can obtain a token.
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"access_token":"abc","expires_in":3600,"token_type":"bearer"}`))
		}))
		defer server.Close()
		req2 := req.Clone(req.Context())
		req2.URL, _ = url.Parse(server.URL + "/oauth2/token")
		httpClient := &http.Client{Transport: http.DefaultTransport}
		return httpClient.Do(req2)
	}
	return nil, t.err
}
