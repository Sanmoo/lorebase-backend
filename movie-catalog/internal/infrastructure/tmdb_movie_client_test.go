package infrastructure

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/lorebase/lorebase-backend/movie-catalog/internal/domain"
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

func TestNewTmdbMovieClient(t *testing.T) {
	client := NewTmdbMovieClient("test-key")
	assert.NotNil(t, client)
}

func TestTmdbMovieClient_SearchMovies_Success(t *testing.T) {
	var capturedReq *http.Request
	client := &TmdbMovieClient{
		apiKey:  "fake-key",
		baseURL: tmdbMovieBaseURL,
		httpClient: &http.Client{
			Transport: &mockTransport{
				fn: func(req *http.Request) (*http.Response, error) {
					capturedReq = req
					return jsonResponse(tmdbMovieSearchResponse{
						Results: []tmdbMovieResult{
							{
								Id:           27205,
								Title:        "Inception",
								Overview:     "A mind-bending thriller",
								GenreIds:     []int{28, 878},
								PosterPath:   "/inception.jpg",
								BackdropPath: "/inception_bg.jpg",
								ReleaseDate:  "2010-07-16",
								VoteAverage:  8.4,
								VoteCount:    35000,
								Popularity:   85.0,
							},
						},
					}), nil
				},
			},
		},
	}

	results, err := client.SearchMovies(context.Background(), "inception", "en-US")
	require.NoError(t, err)
	require.Len(t, results, 1)
	assert.Equal(t, 27205, results[0].Id)
	assert.Equal(t, "Inception", results[0].Title)
	assert.Equal(t, "A mind-bending thriller", results[0].Overview)
	assert.Equal(t, "Action", results[0].Genre)
	assert.Equal(t, "https://image.tmdb.org/t/p/w500/inception.jpg", results[0].PosterUrl)
	assert.Equal(t, "https://image.tmdb.org/t/p/w500/inception_bg.jpg", results[0].BackdropUrl)
	assert.Equal(t, "2010-07-16", results[0].ReleaseDate)
	assert.Equal(t, 0, results[0].Runtime)
	assert.InDelta(t, 8.4, results[0].VoteAverage, 0.0001)
	assert.Equal(t, 35000, results[0].VoteCount)
	assert.InDelta(t, 85.0, results[0].Popularity, 0.0001)

	require.NotNil(t, capturedReq)
	assert.Equal(t, "/3/search/movie", capturedReq.URL.Path)
	assert.Equal(t, "inception", capturedReq.URL.Query().Get("query"))
	assert.Equal(t, "fake-key", capturedReq.URL.Query().Get("api_key"))
	assert.Equal(t, "en-US", capturedReq.URL.Query().Get("language"))
}

func TestTmdbMovieClient_SearchMovies_EmptyResults(t *testing.T) {
	client := &TmdbMovieClient{
		apiKey:  "fake-key",
		baseURL: tmdbMovieBaseURL,
		httpClient: &http.Client{
			Transport: &mockTransport{
				fn: func(req *http.Request) (*http.Response, error) {
					return jsonResponse(tmdbMovieSearchResponse{Results: []tmdbMovieResult{}}), nil
				},
			},
		},
	}

	results, err := client.SearchMovies(context.Background(), "nonexistent", "")
	require.NoError(t, err)
	assert.Empty(t, results)
}

func TestTmdbMovieClient_SearchMovies_Non200(t *testing.T) {
	client := &TmdbMovieClient{
		apiKey:  "fake-key",
		baseURL: tmdbMovieBaseURL,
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

	results, err := client.SearchMovies(context.Background(), "test", "")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "401")
	assert.Nil(t, results)
}

func TestTmdbMovieClient_GetMovieDetails_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/movie/27205", r.URL.Path)
		assert.Equal(t, "en-US", r.URL.Query().Get("language"))

		resp := tmdbMovieDetails{
			Id:            27205,
			Title:         "Inception",
			Overview:      "A mind-bending thriller",
			Runtime:       148,
			ReleaseDate:   "2010-07-16",
			PosterPath:    "/inception.jpg",
			BackdropPath:  "/inception_bg.jpg",
			VoteAverage:   8.4,
			VoteCount:     35000,
			Popularity:    85.0,
			OriginCountry: []string{"US", "UK"},
			Status:        "Released",
			Genres: []tmdbGenre{
				{Id: 28, Name: "Action"},
				{Id: 878, Name: "Sci-Fi"},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := &TmdbMovieClient{
		apiKey:     "test-key",
		baseURL:    server.URL,
		httpClient: server.Client(),
	}

	movie, err := client.GetMovieDetails(context.Background(), 27205, "en-US")
	require.NoError(t, err)
	require.NotNil(t, movie)
	assert.Equal(t, "Inception", movie.Title)
	assert.Equal(t, "A mind-bending thriller", movie.Overview)
	assert.Equal(t, domain.GenreAction, movie.Genre)
	assert.Equal(t, 148, movie.Runtime)
	assert.Equal(t, "2010-07-16", movie.ReleaseDate)
	assert.Equal(t, "https://image.tmdb.org/t/p/w500/inception.jpg", movie.PosterUrl)
	assert.Equal(t, "https://image.tmdb.org/t/p/w500/inception_bg.jpg", movie.BackdropUrl)
	assert.Equal(t, "27205", movie.TmdbId)
	assert.Equal(t, "en-US", movie.Language)
	assert.InDelta(t, 8.4, movie.VoteAverage, 0.0001)
	assert.Equal(t, 35000, movie.VoteCount)
	assert.InDelta(t, 85.0, movie.Popularity, 0.0001)
	assert.Equal(t, []string{"US", "UK"}, movie.OriginCountry)
	assert.Equal(t, "Released", movie.Status)
}

func TestTmdbMovieClient_GetMovieDetails_Non200(t *testing.T) {
	client := &TmdbMovieClient{
		apiKey:  "fake-key",
		baseURL: tmdbMovieBaseURL,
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

	movie, err := client.GetMovieDetails(context.Background(), 999, "")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "404")
	assert.Nil(t, movie)
}

func TestImagePath(t *testing.T) {
	tests := []struct {
		name string
		path string
		want string
	}{
		{"valid path", "/abc.jpg", "https://image.tmdb.org/t/p/w500/abc.jpg"},
		{"empty path", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := imagePath(tt.path)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestBuildGenreMap(t *testing.T) {
	genreMap := buildGenreMap()

	assert.Equal(t, "Action", genreMap[28])
	assert.Equal(t, "Comedy", genreMap[35])
	assert.Equal(t, "Drama", genreMap[18])
	assert.Equal(t, "Horror", genreMap[27])
	assert.Equal(t, "Sci-Fi", genreMap[878])
	assert.Equal(t, "Romance", genreMap[10749])
	assert.Equal(t, "Thriller", genreMap[53])
	assert.Equal(t, "Western", genreMap[37])
	assert.Equal(t, "Documentary", genreMap[99])
}

func TestMapGenreIdsToName(t *testing.T) {
	genreMap := buildGenreMap()

	tests := []struct {
		name string
		ids  []int
		want string
	}{
		{"valid ID", []int{28}, "Action"},
		{"first genre wins", []int{35, 18}, "Comedy"},
		{"empty", []int{}, "Other"},
		{"unknown", []int{99999}, "Other"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := mapGenreIdsToName(tt.ids, genreMap)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestTmdbMovieClient_SearchMovies_HTTPError(t *testing.T) {
	client := &TmdbMovieClient{
		apiKey:  "fake-key",
		baseURL: tmdbMovieBaseURL,
		httpClient: &http.Client{
			Transport: &mockTransport{
				fn: func(req *http.Request) (*http.Response, error) {
					return nil, assert.AnError
				},
			},
		},
	}

	_, err := client.SearchMovies(context.Background(), "test", "en-US")
	assert.Error(t, err)
}

func TestTmdbMovieClient_SearchMovies_DecodeError(t *testing.T) {
	client := &TmdbMovieClient{
		apiKey:  "fake-key",
		baseURL: tmdbMovieBaseURL,
		httpClient: &http.Client{
			Transport: &mockTransport{
				fn: func(req *http.Request) (*http.Response, error) {
					return &http.Response{
						StatusCode: http.StatusOK,
						Body:       io.NopCloser(strings.NewReader(`{invalid json`)),
					}, nil
				},
			},
		},
	}

	_, err := client.SearchMovies(context.Background(), "test", "en-US")
	assert.Error(t, err)
}

func TestTmdbMovieClient_GetMovieDetails_HTTPError(t *testing.T) {
	client := &TmdbMovieClient{
		apiKey:  "fake-key",
		baseURL: tmdbMovieBaseURL,
		httpClient: &http.Client{
			Transport: &mockTransport{
				fn: func(req *http.Request) (*http.Response, error) {
					return nil, assert.AnError
				},
			},
		},
	}

	_, err := client.GetMovieDetails(context.Background(), 1, "en-US")
	assert.Error(t, err)
}

func TestTmdbMovieClient_GetMovieDetails_DecodeError(t *testing.T) {
	client := &TmdbMovieClient{
		apiKey:  "fake-key",
		baseURL: tmdbMovieBaseURL,
		httpClient: &http.Client{
			Transport: &mockTransport{
				fn: func(req *http.Request) (*http.Response, error) {
					return &http.Response{
						StatusCode: http.StatusOK,
						Body:       io.NopCloser(strings.NewReader(`{invalid json`)),
					}, nil
				},
			},
		},
	}

	_, err := client.GetMovieDetails(context.Background(), 1, "en-US")
	assert.Error(t, err)
}

func TestTmdbMovieClient_SearchMovies_DefaultLocale(t *testing.T) {
	var capturedLanguage string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedLanguage = r.URL.Query().Get("language")
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(tmdbMovieSearchResponse{Results: []tmdbMovieResult{}})
	}))
	defer server.Close()

	client := &TmdbMovieClient{
		apiKey:     "test-key",
		baseURL:    server.URL,
		httpClient: server.Client(),
	}

	_, err := client.SearchMovies(context.Background(), "test", "")
	require.NoError(t, err)
	assert.Equal(t, "pt-BR", capturedLanguage)
}

func TestTmdbMovieClient_GetMovieDetails_NewMovieValidationError(t *testing.T) {
	client := &TmdbMovieClient{
		apiKey:  "fake-key",
		baseURL: tmdbMovieBaseURL,
		httpClient: &http.Client{
			Transport: &mockTransport{
				fn: func(req *http.Request) (*http.Response, error) {
					return jsonResponse(tmdbMovieDetails{
						Id: 1, Title: "", Runtime: 120, ReleaseDate: "2020-01-01",
						Genres: []tmdbGenre{{Id: 28, Name: "Action"}},
					}), nil
				},
			},
		},
	}

	_, err := client.GetMovieDetails(context.Background(), 1, "en-US")
	assert.Error(t, err)
}

func TestTmdbMovieClient_GetMovieDetails_EmptyGenres(t *testing.T) {
	client := &TmdbMovieClient{
		apiKey:  "fake-key",
		baseURL: tmdbMovieBaseURL,
		httpClient: &http.Client{
			Transport: &mockTransport{
				fn: func(req *http.Request) (*http.Response, error) {
					return jsonResponse(tmdbMovieDetails{
						Id: 1, Title: "No Genre", Runtime: 100, ReleaseDate: "2020-01-01",
						Genres: []tmdbGenre{},
					}), nil
				},
			},
		},
	}

	movie, err := client.GetMovieDetails(context.Background(), 1, "en-US")
	require.NoError(t, err)
	assert.Equal(t, domain.GenreOther, movie.Genre)
}

func TestTmdbMovieClient_GetMovieDetails_DefaultLocale(t *testing.T) {
	var capturedLanguage string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedLanguage = r.URL.Query().Get("language")
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(tmdbMovieDetails{
			Id:    1,
			Title: "Test",
			Genres: []tmdbGenre{
				{Id: 18, Name: "Drama"},
			},
			Runtime: 120,
		})
	}))
	defer server.Close()

	client := &TmdbMovieClient{
		apiKey:     "test-key",
		baseURL:    server.URL,
		httpClient: server.Client(),
	}

	_, err := client.GetMovieDetails(context.Background(), 1, "")
	require.NoError(t, err)
	assert.Equal(t, "pt-BR", capturedLanguage)
}

func TestTmdbMovieClient_isJWT_JWTKey(t *testing.T) {
	client := &TmdbMovieClient{apiKey: "eyJhbGciOiJIUzI1NiJ9.eyJ"}
	assert.True(t, client.isJWT())
}

func TestTmdbMovieClient_isJWT_RegularKey(t *testing.T) {
	client := &TmdbMovieClient{apiKey: "abc123def456"}
	assert.False(t, client.isJWT())
}

func TestTmdbMovieClient_isJWT_EmptyKey(t *testing.T) {
	client := &TmdbMovieClient{apiKey: ""}
	assert.False(t, client.isJWT())
}

func TestTmdbMovieClient_SearchMovies_WithJWT(t *testing.T) {
	var capturedReq *http.Request
	client := &TmdbMovieClient{
		apiKey:  "eyJhbGciOiJIUzI1NiJ9.test",
		baseURL: tmdbMovieBaseURL,
		httpClient: &http.Client{
			Transport: &mockTransport{
				fn: func(req *http.Request) (*http.Response, error) {
					capturedReq = req
					return jsonResponse(tmdbMovieSearchResponse{
						Results: []tmdbMovieResult{
							{
								Id:          123,
								Title:       "Test",
								GenreIds:    []int{18},
								PosterPath:  "/poster.jpg",
								VoteAverage: 8.5,
								VoteCount:   100,
								Popularity:  50.0,
							},
						},
					}), nil
				},
			},
		},
	}

	results, err := client.SearchMovies(context.Background(), "test", "en-US")
	require.NoError(t, err)
	require.Len(t, results, 1)

	require.NotNil(t, capturedReq)
	// JWT path: no api_key in URL
	assert.NotContains(t, capturedReq.URL.RawQuery, "api_key")
	// JWT path: Authorization header with Bearer
	assert.Equal(t, "Bearer eyJhbGciOiJIUzI1NiJ9.test", capturedReq.Header.Get("Authorization"))
	assert.Equal(t, "application/json;charset=utf-8", capturedReq.Header.Get("Content-Type"))
}
