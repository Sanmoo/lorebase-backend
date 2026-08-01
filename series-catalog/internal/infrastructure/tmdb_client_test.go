package infrastructure

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/lorebase/lorebase-backend/series-catalog/internal/domain"
	"github.com/lorebase/lorebase-backend/series-catalog/internal/ports"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockTransport struct {
	fn func(req *http.Request) (*http.Response, error)
}

func (m *mockTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return m.fn(req)
}

func jsonResponse(v any) *http.Response {
	b, _ := json.Marshal(v)
	return &http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(strings.NewReader(string(b))),
	}
}

func TestNewHttpTmdbClient(t *testing.T) {
	client := NewHttpTmdbClient("test-key")
	assert.NotNil(t, client)
}

func TestIsJWT_JWTKey(t *testing.T) {
	client := &HttpTmdbClient{apiKey: "eyJhbGciOiJIUzI1NiJ9.eyJ"}
	assert.True(t, client.isJWT())
}

func TestIsJWT_RegularKey(t *testing.T) {
	client := &HttpTmdbClient{apiKey: "abc123def456"}
	assert.False(t, client.isJWT())
}

func TestIsJWT_EmptyKey(t *testing.T) {
	client := &HttpTmdbClient{apiKey: ""}
	assert.False(t, client.isJWT())
}

func TestHttpTmdbClient_SearchSeries_Success(t *testing.T) {
	var capturedReq *http.Request
	client := &HttpTmdbClient{
		apiKey:  "fake-key",
		baseURL: tmdbBaseURL,
		httpClient: &http.Client{
			Transport: &mockTransport{
				fn: func(req *http.Request) (*http.Response, error) {
					capturedReq = req
					return jsonResponse(tmdbSearchResponse{
						Results: []tmdbSearchResult{
							{
								Id:            123,
								Title:         "Test Show",
								Description:   "A test show",
								GenreIds:      []int{18},
								PosterPath:    "/poster.jpg",
								VoteAverage:   8.7,
								VoteCount:     321,
								Popularity:    99.5,
								OriginCountry: []string{"US", "CA"},
							},
						},
					}), nil
				},
			},
		},
	}

	results, err := client.SearchSeries(context.Background(), "test-show", "en-US")
	require.NoError(t, err)
	require.Len(t, results, 1)
	assert.Equal(t, 123, results[0].Id)
	assert.Equal(t, "Test Show", results[0].Title)
	assert.Equal(t, "A test show", results[0].Description)
	assert.Equal(t, "Drama", results[0].Genre)
	assert.Equal(t, "https://image.tmdb.org/t/p/w500/poster.jpg", results[0].PosterUrl)
	assert.InDelta(t, 8.7, results[0].VoteAverage, 0.0001)
	assert.Equal(t, 321, results[0].VoteCount)
	assert.InDelta(t, 99.5, results[0].Popularity, 0.0001)
	assert.Equal(t, []string{"US", "CA"}, results[0].OriginCountry)

	require.NotNil(t, capturedReq)
	assert.Equal(t, "/3/search/tv", capturedReq.URL.Path)
	assert.Equal(t, "test-show", capturedReq.URL.Query().Get("query"))
	assert.Equal(t, "fake-key", capturedReq.URL.Query().Get("api_key"))
	assert.Equal(t, "en-US", capturedReq.URL.Query().Get("language"))
}

func TestHttpTmdbClient_SearchSeries_EmptyResults(t *testing.T) {
	client := &HttpTmdbClient{
		apiKey:  "fake-key",
		baseURL: tmdbBaseURL,
		httpClient: &http.Client{
			Transport: &mockTransport{
				fn: func(req *http.Request) (*http.Response, error) {
					return jsonResponse(tmdbSearchResponse{Results: []tmdbSearchResult{}}), nil
				},
			},
		},
	}

	results, err := client.SearchSeries(context.Background(), "nonexistent", "")
	require.NoError(t, err)
	assert.Empty(t, results)
}

func TestHttpTmdbClient_SearchSeries_Non200(t *testing.T) {
	client := &HttpTmdbClient{
		apiKey:  "fake-key",
		baseURL: tmdbBaseURL,
		httpClient: &http.Client{
			Transport: &mockTransport{
				fn: func(req *http.Request) (*http.Response, error) {
					return &http.Response{
						StatusCode: http.StatusUnauthorized,
						Body:       io.NopCloser(strings.NewReader("")),
					}, nil
				},
			},
		},
	}

	results, err := client.SearchSeries(context.Background(), "test", "")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "401")
	assert.Nil(t, results)

	var apiErr *ports.TmdbApiError
	assert.ErrorAs(t, err, &apiErr)
	if assert.NotNil(t, apiErr) {
		assert.Equal(t, http.StatusUnauthorized, apiErr.StatusCode)
	}
}

func TestHttpTmdbClient_SearchSeries_WithJWT(t *testing.T) {
	var capturedReq *http.Request
	client := &HttpTmdbClient{
		apiKey:  "eyJhbGciOiJIUzI1NiJ9.test",
		baseURL: tmdbBaseURL,
		httpClient: &http.Client{
			Transport: &mockTransport{
				fn: func(req *http.Request) (*http.Response, error) {
					capturedReq = req
					return jsonResponse(tmdbSearchResponse{
						Results: []tmdbSearchResult{
							{
								Id:          456,
								Title:       "JWT Show",
								Description: "Authenticated with JWT",
								GenreIds:    []int{35},
								PosterPath:  "/jwt.jpg",
							},
						},
					}), nil
				},
			},
		},
	}

	results, err := client.SearchSeries(context.Background(), "jwt-show", "en-US")
	require.NoError(t, err)
	require.Len(t, results, 1)
	assert.Equal(t, "JWT Show", results[0].Title)
	assert.Equal(t, "Comedy", results[0].Genre)

	require.NotNil(t, capturedReq)
	assert.Empty(t, capturedReq.URL.Query().Get("api_key"))
	assert.Equal(t, "Bearer eyJhbGciOiJIUzI1NiJ9.test", capturedReq.Header.Get("Authorization"))
	assert.Equal(t, "application/json;charset=utf-8", capturedReq.Header.Get("Content-Type"))
	assert.Equal(t, "en-US", capturedReq.URL.Query().Get("language"))
}

func TestHttpTmdbClient_GetSeriesDetails_Success(t *testing.T) {
	var capturedReq *http.Request
	client := &HttpTmdbClient{
		apiKey:  "fake-key",
		baseURL: tmdbBaseURL,
		httpClient: &http.Client{
			Transport: &mockTransport{
				fn: func(req *http.Request) (*http.Response, error) {
					capturedReq = req
					return jsonResponse(tmdbSeriesDetails{
						Id:              789,
						Title:           "Detailed Show",
						Description:     "Full details",
						NumberOfSeasons: 5,
						PosterPath:      "/details.jpg",
						BackdropPath:    "/backdrop.jpg",
						FirstAirDate:    "2023-01-15",
						Networks: []struct {
							Name string `json:"name"`
						}{
							{Name: "Netflix"},
						},
						Status:          "Ended",
						VoteAverage:     8.2,
						VoteCount:       500,
						Popularity:      100.0,
						OriginCountry:   []string{"US"},
						EpisodeRunTime:  []int{60},
						NumberOfEpisodes: 10,
						CreatedBy: []struct {
							Name string `json:"name"`
						}{
							{Name: "Creator Name"},
						},
						Type: "Scripted",
						LastEpisodeToAir: &tmdbEpisodeAirInfo{
							AirDate:       "2024-01-01",
							EpisodeNumber: 10,
							SeasonNumber:  5,
							Name:          "Finale",
							Overview:      "The finale",
						},
						NextEpisodeToAir: &tmdbEpisodeAirInfo{
							AirDate:       "2024-06-01",
							EpisodeNumber: 11,
							SeasonNumber:  6,
							Name:          "Next Ep",
							Overview:      "Upcoming episode",
						},
						Genres: []struct {
							Id   int    `json:"id"`
							Name string `json:"name"`
						}{
							{Id: 18, Name: "Drama"},
						},
					}), nil
				},
			},
		},
	}

	series, err := client.GetSeriesDetails(context.Background(), 789, "")
	require.NoError(t, err)
	assert.Equal(t, "Detailed Show", series.Title)
	assert.Equal(t, "Full details", series.Description)
	assert.Equal(t, domain.GenreDrama, series.Genre)
	assert.Equal(t, 5, series.TotalSeasons)
	assert.Equal(t, "https://image.tmdb.org/t/p/w500/details.jpg", series.PosterUrl)
	assert.Equal(t, "789", series.TmdbId)
	assert.Equal(t, "Ended", series.Status)
	assert.Equal(t, "pt-BR", series.Language)
	require.NotNil(t, series.TmdbEnrichment)
	assert.Equal(t, 8.2, series.TmdbEnrichment.VoteAverage)
	assert.Equal(t, 500, series.TmdbEnrichment.VoteCount)
	assert.Equal(t, 100.0, series.TmdbEnrichment.Popularity)
	assert.Equal(t, []string{"US"}, series.TmdbEnrichment.OriginCountry)
	assert.Equal(t, []int{60}, series.TmdbEnrichment.EpisodeRunTime)
	assert.Equal(t, 10, series.TmdbEnrichment.NumberOfEpisodes)
	assert.Equal(t, []string{"Creator Name"}, series.TmdbEnrichment.CreatedBy)
	assert.Equal(t, "Scripted", series.TmdbEnrichment.Type)
	require.NotNil(t, series.TmdbEnrichment.LastEpisodeToAir)
	assert.Equal(t, "Finale", series.TmdbEnrichment.LastEpisodeToAir.Name)
	assert.Equal(t, "2024-01-01", series.TmdbEnrichment.LastEpisodeToAir.AirDate)
	assert.Equal(t, 10, series.TmdbEnrichment.LastEpisodeToAir.EpisodeNumber)
	assert.Equal(t, 5, series.TmdbEnrichment.LastEpisodeToAir.SeasonNumber)
	assert.Equal(t, "The finale", series.TmdbEnrichment.LastEpisodeToAir.Overview)
	require.NotNil(t, series.TmdbEnrichment.NextEpisodeToAir)
	assert.Equal(t, "Next Ep", series.TmdbEnrichment.NextEpisodeToAir.Name)
	assert.Equal(t, "2024-06-01", series.TmdbEnrichment.NextEpisodeToAir.AirDate)
	assert.Equal(t, 11, series.TmdbEnrichment.NextEpisodeToAir.EpisodeNumber)
	assert.Equal(t, 6, series.TmdbEnrichment.NextEpisodeToAir.SeasonNumber)
	assert.Equal(t, "Upcoming episode", series.TmdbEnrichment.NextEpisodeToAir.Overview)

	require.NotNil(t, capturedReq)
	assert.Equal(t, "/3/tv/789", capturedReq.URL.Path)
	assert.Equal(t, "pt-BR", capturedReq.URL.Query().Get("language"))
}

func TestHttpTmdbClient_GetSeriesDetails_MultipleGenres(t *testing.T) {
	client := &HttpTmdbClient{
		apiKey:  "fake-key",
		baseURL: tmdbBaseURL,
		httpClient: &http.Client{
			Transport: &mockTransport{
				fn: func(req *http.Request) (*http.Response, error) {
					return jsonResponse(tmdbSeriesDetails{
						Id:              101,
						Title:           "Multi Genre",
						Description:     "Has multiple genres",
						NumberOfSeasons: 3,
						Genres: []struct {
							Id   int    `json:"id"`
							Name string `json:"name"`
						}{
							{Id: 35, Name: "Comedy"},
							{Id: 10749, Name: "Romance"},
						},
					}), nil
				},
			},
		},
	}

	series, err := client.GetSeriesDetails(context.Background(), 101, "en-US")
	require.NoError(t, err)
	assert.Equal(t, domain.GenreComedy, series.Genre)
	assert.Equal(t, "en-US", series.Language)
}

func TestHttpTmdbClient_GetSeriesDetails_Non200(t *testing.T) {
	client := &HttpTmdbClient{
		apiKey:  "fake-key",
		baseURL: tmdbBaseURL,
		httpClient: &http.Client{
			Transport: &mockTransport{
				fn: func(req *http.Request) (*http.Response, error) {
					return &http.Response{
						StatusCode: http.StatusNotFound,
						Body:       io.NopCloser(strings.NewReader("")),
					}, nil
				},
			},
		},
	}

	series, err := client.GetSeriesDetails(context.Background(), 999, "")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "404")
	assert.Nil(t, series)

	var apiErr *ports.TmdbApiError
	assert.ErrorAs(t, err, &apiErr)
	if assert.NotNil(t, apiErr) {
		assert.Equal(t, http.StatusNotFound, apiErr.StatusCode)
	}
}

func TestMapGenreIds(t *testing.T) {
	client := &HttpTmdbClient{}

	tests := []struct {
		name string
		ids  []int
		want string
	}{
		{"drama", []int{18}, "Drama"},
		{"comedy", []int{35}, "Comedy"},
		{"action", []int{10759}, "Action"},
		{"scifi", []int{10765}, "Sci-Fi"},
		{"horror", []int{27}, "Horror"},
		{"thriller maps to horror", []int{53}, "Horror"},
		{"romance", []int{10749}, "Romance"},
		{"unknown", []int{999}, "Other"},
		{"empty", []int{}, "Other"},
		{"first genre wins", []int{18, 35}, "Drama"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := client.mapGenreIds(tt.ids)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestMapGenreId(t *testing.T) {
	client := &HttpTmdbClient{}

	tests := []struct {
		id   int
		want domain.Genre
	}{
		{18, domain.GenreDrama},
		{35, domain.GenreComedy},
		{10759, domain.GenreAction},
		{10765, domain.GenreSciFi},
		{27, domain.GenreHorror},
		{53, domain.GenreHorror},
		{10749, domain.GenreRomance},
		{999, domain.GenreOther},
		{0, domain.GenreOther},
	}
	for _, tt := range tests {
		t.Run(string(tt.want), func(t *testing.T) {
			got := client.mapGenreId(tt.id)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestMapGenreName(t *testing.T) {
	client := &HttpTmdbClient{}

	tests := []struct {
		name string
		want domain.Genre
	}{
		{"Drama", domain.GenreDrama},
		{"Comedy", domain.GenreComedy},
		{"Action", domain.GenreAction},
		{"Action & Adventure", domain.GenreAction},
		{"Science Fiction", domain.GenreSciFi},
		{"Sci-Fi & Fantasy", domain.GenreSciFi},
		{"Horror", domain.GenreHorror},
		{"Thriller", domain.GenreHorror},
		{"Romance", domain.GenreRomance},
		{"Unknown Genre", domain.GenreOther},
		{"", domain.GenreOther},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := client.mapGenreName(tt.name)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestHttpTmdbClient_SearchSeries_HttpError(t *testing.T) {
	client := &HttpTmdbClient{
		apiKey:  "fake-key",
		baseURL: tmdbBaseURL,
		httpClient: &http.Client{
			Transport: &mockTransport{
				fn: func(req *http.Request) (*http.Response, error) {
					return nil, assert.AnError
				},
			},
		},
	}

	results, err := client.SearchSeries(context.Background(), "test", "")
	assert.Error(t, err)
	assert.Nil(t, results)
}

func TestHttpTmdbClient_SearchSeries_DecodeError(t *testing.T) {
	client := &HttpTmdbClient{
		apiKey:  "fake-key",
		baseURL: tmdbBaseURL,
		httpClient: &http.Client{
			Transport: &mockTransport{
				fn: func(req *http.Request) (*http.Response, error) {
					return &http.Response{
						StatusCode: http.StatusOK,
						Body:       io.NopCloser(strings.NewReader("invalid json")),
					}, nil
				},
			},
		},
	}

	results, err := client.SearchSeries(context.Background(), "test", "")
	assert.Error(t, err)
	assert.Nil(t, results)
}

func TestHttpTmdbClient_GetSeriesDetails_HttpError(t *testing.T) {
	client := &HttpTmdbClient{
		apiKey:  "fake-key",
		baseURL: tmdbBaseURL,
		httpClient: &http.Client{
			Transport: &mockTransport{
				fn: func(req *http.Request) (*http.Response, error) {
					return nil, assert.AnError
				},
			},
		},
	}

	series, err := client.GetSeriesDetails(context.Background(), 123, "")
	assert.Error(t, err)
	assert.Nil(t, series)
}

func TestHttpTmdbClient_GetSeriesDetails_DecodeError(t *testing.T) {
	client := &HttpTmdbClient{
		apiKey:  "fake-key",
		baseURL: tmdbBaseURL,
		httpClient: &http.Client{
			Transport: &mockTransport{
				fn: func(req *http.Request) (*http.Response, error) {
					return &http.Response{
						StatusCode: http.StatusOK,
						Body:       io.NopCloser(strings.NewReader("invalid json")),
					}, nil
				},
			},
		},
	}

	series, err := client.GetSeriesDetails(context.Background(), 123, "")
	assert.Error(t, err)
	assert.Nil(t, series)
}

func TestHttpTmdbClient_GetSeriesDetails_EmptyTitle(t *testing.T) {
	client := &HttpTmdbClient{
		apiKey:  "fake-key",
		baseURL: tmdbBaseURL,
		httpClient: &http.Client{
			Transport: &mockTransport{
				fn: func(req *http.Request) (*http.Response, error) {
					return jsonResponse(tmdbSeriesDetails{
						Id:              999,
						Title:           "",
						Description:     "No title",
						NumberOfSeasons: 1,
						Genres: []struct {
							Id   int    `json:"id"`
							Name string `json:"name"`
						}{
							{Id: 18, Name: "Drama"},
						},
					}), nil
				},
			},
		},
	}

	series, err := client.GetSeriesDetails(context.Background(), 999, "")
	assert.Error(t, err)
	assert.Nil(t, series)
}

func TestHttpTmdbClient_GetSeriesDetails_DomainValidationError(t *testing.T) {
	client := &HttpTmdbClient{
		apiKey:  "fake-key",
		baseURL: tmdbBaseURL,
		httpClient: &http.Client{
			Transport: &mockTransport{
				fn: func(req *http.Request) (*http.Response, error) {
					return jsonResponse(tmdbSeriesDetails{
						Id:              123,
						Title:           "",
						Description:     "A test overview",
						NumberOfSeasons: 3,
						Genres: []struct {
							Id   int    `json:"id"`
							Name string `json:"name"`
						}{
							{Id: 18, Name: "Drama"},
						},
						Status: "Ended",
					}), nil
				},
			},
		},
	}

	series, err := client.GetSeriesDetails(context.Background(), 123, "")
	assert.Error(t, err)
	assert.Nil(t, series)
}

func TestBuildPosterUrl(t *testing.T) {
	client := &HttpTmdbClient{}

	tests := []struct {
		name string
		path string
		want string
	}{
		{"valid path", "/abc.jpg", "https://image.tmdb.org/t/p/w500/abc.jpg"},
		{"with subdirectories", "/path/to/poster.jpg", "https://image.tmdb.org/t/p/w500/path/to/poster.jpg"},
		{"empty path", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := client.buildPosterUrl(tt.path)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestHttpTmdbClient_GetSeriesDetails_WithNewFields(t *testing.T) {
	mockResponse := `{
		"id": 123,
		"name": "Test Series",
		"overview": "A test overview",
		"genres": [{"id": 18, "name": "Drama"}],
		"number_of_seasons": 3,
		"poster_path": "/poster.jpg",
		"backdrop_path": "/backdrop.jpg",
		"first_air_date": "2023-01-15",
		"networks": [{"name": "Netflix"}, {"name": "HBO"}],
		"status": "Ended",
		"vote_average": 8.4,
		"vote_count": 120,
		"popularity": 77.3,
		"origin_country": ["US"],
		"episode_run_time": [42],
		"number_of_episodes": 10,
		"created_by": [{"name": "Creator One"}, {"name": "Creator Two"}],
		"type": "Scripted",
		"last_episode_to_air": {
			"air_date": "2024-02-01",
			"episode_number": 10,
			"season_number": 1,
			"name": "Finale",
			"overview": "The final episode"
		},
		"next_episode_to_air": {
			"air_date": "2024-02-08",
			"episode_number": 11,
			"season_number": 1,
			"name": "Next",
			"overview": "The next episode"
		}
	}`

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(mockResponse))
	}))
	defer server.Close()

	client := &HttpTmdbClient{
		apiKey:     "test-key",
		baseURL:    server.URL,
		httpClient: server.Client(),
	}

	ctx := context.Background()
	series, err := client.GetSeriesDetails(ctx, 123, "")

	assert.NoError(t, err)
	assert.NotNil(t, series)
	assert.Equal(t, "Test Series", series.Title)
	assert.Equal(t, "https://image.tmdb.org/t/p/w1280/backdrop.jpg", series.BackdropUrl)
	assert.Equal(t, "2023-01-15", series.FirstAirDate)
	assert.Equal(t, []string{"Netflix", "HBO"}, series.Networks)
	assert.Equal(t, "Ended", series.Status)
	assert.Equal(t, "pt-BR", series.Language)
	require.NotNil(t, series.TmdbEnrichment)
	assert.InDelta(t, 8.4, series.TmdbEnrichment.VoteAverage, 0.0001)
	assert.Equal(t, 120, series.TmdbEnrichment.VoteCount)
	assert.InDelta(t, 77.3, series.TmdbEnrichment.Popularity, 0.0001)
	assert.Equal(t, []string{"US"}, series.TmdbEnrichment.OriginCountry)
	assert.Equal(t, []int{42}, series.TmdbEnrichment.EpisodeRunTime)
	assert.Equal(t, 10, series.TmdbEnrichment.NumberOfEpisodes)
	assert.Equal(t, []string{"Creator One", "Creator Two"}, series.TmdbEnrichment.CreatedBy)
	assert.Equal(t, "Scripted", series.TmdbEnrichment.Type)
	require.NotNil(t, series.TmdbEnrichment.LastEpisodeToAir)
	assert.Equal(t, "Finale", series.TmdbEnrichment.LastEpisodeToAir.Name)
	require.NotNil(t, series.TmdbEnrichment.NextEpisodeToAir)
	assert.Equal(t, "Next", series.TmdbEnrichment.NextEpisodeToAir.Name)
}

func TestHttpTmdbClient_buildBackdropUrl(t *testing.T) {
	client := &HttpTmdbClient{}
	assert.Equal(t, "", client.buildBackdropUrl(""))
	assert.Equal(t, "https://image.tmdb.org/t/p/w1280/path.jpg", client.buildBackdropUrl("/path.jpg"))
}

func TestResolveLanguage(t *testing.T) {
	c := &HttpTmdbClient{}

	tests := []struct {
		name   string
		locale string
		want   string
	}{
		{"default empty", "", "pt-BR"},
		{"pt-BR explicit", "pt-BR", "pt-BR"},
		{"en-US explicit", "en-US", "en-US"},
		{"es explicit", "es", "es"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := c.resolveLanguage(tt.locale)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestSearchSeries_LocalePropagation(t *testing.T) {
	searchJSON := `{"results": [{"id": 1, "name": "Test", "overview": "desc", "genre_ids": [18], "poster_path": "/p.jpg", "backdrop_path": "/b.jpg", "first_air_date": "2023-01-01"}]}`

	tests := []struct {
		name         string
		locale       string
		wantLanguage string
	}{
		{"en-US", "en-US", "en-US"},
		{"pt-BR", "pt-BR", "pt-BR"},
		{"default empty string", "", "pt-BR"},
		{"es", "es", "es"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var capturedLanguage string

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				capturedLanguage = r.URL.Query().Get("language")
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusOK)
				w.Write([]byte(searchJSON))
			}))
			defer server.Close()

			client := &HttpTmdbClient{
				apiKey:     "test-key",
				baseURL:    server.URL,
				httpClient: server.Client(),
			}

			results, err := client.SearchSeries(context.Background(), "test", tt.locale)
			require.NoError(t, err)
			require.Len(t, results, 1)
			assert.Equal(t, tt.wantLanguage, capturedLanguage,
				"expected language=%s for locale=%q", tt.wantLanguage, tt.locale)
		})
	}
}

func TestGetSeriesDetails_LocalePropagation(t *testing.T) {
	detailsJSON := `{"id": 1, "name": "Test", "overview": "desc", "genres": [], "number_of_seasons": 1, "poster_path": "", "backdrop_path": "", "first_air_date": "", "networks": [], "status": "Ended"}`

	tests := []struct {
		name         string
		locale       string
		wantLanguage string
	}{
		{"en-US", "en-US", "en-US"},
		{"pt-BR", "pt-BR", "pt-BR"},
		{"default empty", "", "pt-BR"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var capturedLanguage string

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				capturedLanguage = r.URL.Query().Get("language")
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusOK)
				w.Write([]byte(detailsJSON))
			}))
			defer server.Close()

			client := &HttpTmdbClient{
				apiKey:     "test-key",
				baseURL:    server.URL,
				httpClient: server.Client(),
			}

			series, err := client.GetSeriesDetails(context.Background(), 1, tt.locale)
			require.NoError(t, err)
			require.NotNil(t, series)
			assert.Equal(t, tt.wantLanguage, capturedLanguage,
				"expected language=%s for locale=%q", tt.wantLanguage, tt.locale)
		})
	}
}
