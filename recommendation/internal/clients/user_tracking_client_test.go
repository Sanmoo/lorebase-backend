package clients

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	sharedaws "github.com/lorebase/lorebase-backend/shared/pkg/aws"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUserTrackingClient_GetWantToWatchList_Success(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "GET", r.Method)
		assert.Equal(t, "/tracking", r.URL.Path)
		assert.Equal(t, "WANT_TO_WATCH", r.URL.Query().Get("status"))
		assert.Equal(t, "user-1", r.URL.Query().Get("userId"))

		entries := []TrackingEntry{
			{UserId: "user-1", SeriesId: "s1", Status: "WANT_TO_WATCH"},
			{UserId: "user-1", SeriesId: "s2", Status: "WANT_TO_WATCH"},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(entries)
	}))
	defer ts.Close()

	client := NewUserTrackingClient(sharedaws.NewLambdaClientWithHTTP(ts.Client(), false), ts.URL)

	ids, err := client.GetWantToWatchList(context.Background(), "user-1", "token")
	require.NoError(t, err)
	assert.Equal(t, []string{"s1", "s2"}, ids)
}

func TestUserTrackingClient_GetWantToWatchList_Empty(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode([]TrackingEntry{})
	}))
	defer ts.Close()

	client := NewUserTrackingClient(sharedaws.NewLambdaClientWithHTTP(ts.Client(), false), ts.URL)

	ids, err := client.GetWantToWatchList(context.Background(), "user-1", "")
	require.NoError(t, err)
	assert.Empty(t, ids)
}

func TestUserTrackingClient_GetWantToWatchList_APIError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer ts.Close()

	client := NewUserTrackingClient(sharedaws.NewLambdaClientWithHTTP(ts.Client(), false), ts.URL)

	_, err := client.GetWantToWatchList(context.Background(), "user-1", "")
	assert.Error(t, err)
}
