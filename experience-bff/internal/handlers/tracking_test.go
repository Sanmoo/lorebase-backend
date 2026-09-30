package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/aws/aws-lambda-go/events"
	"github.com/lorebase/lorebase-backend/experience-bff/internal/clients"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// intPtr returns a pointer to v for optional numeric response fields.
func intPtr(v int) *int { return &v }

func TestTrackingHandler_HandleList_Success(t *testing.T) {
	mockClient := new(MockTrackingOperator)
	mockClient.On("ListTracking", mock.Anything, "u1", "", "", 1, 10, "tok", "pt-BR", mock.Anything).
		Return(&clients.ListTrackingResponse{
			Items:      []clients.TrackedMedia{{TrackingId: "t-1", MediaId: "m-1"}},
			TotalCount: intPtr(1), Page: 1, PageSize: 10,
		}, nil)
	h := &TrackingHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: map[string]string{"sub": "u1", "authToken": "tok"}}},
		},
	}
	resp, err := h.HandleList(context.Background(), req, "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestTrackingHandler_HandleList_NoUser(t *testing.T) {
	h := &TrackingHandler{log: &mockLogger{}}
	resp, _ := h.HandleList(context.Background(), events.APIGatewayV2HTTPRequest{}, "pt-BR")
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestTrackingHandler_HandleList_ClientError(t *testing.T) {
	mockClient := new(MockTrackingOperator)
	mockClient.On("ListTracking", mock.Anything, "u1", "", "", 1, 10, "", "pt-BR", mock.Anything).
		Return(nil, assert.AnError)
	h := &TrackingHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: map[string]string{"sub": "u1"}}},
		},
	}
	resp, _ := h.HandleList(context.Background(), req, "pt-BR")
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}

func TestTrackingHandler_HandleList_WithParams(t *testing.T) {
	mockClient := new(MockTrackingOperator)
	mockClient.On("ListTracking", mock.Anything, "u1", "WATCHING", "", 2, 5, "tok", "pt-BR", mock.Anything).
		Return(&clients.ListTrackingResponse{Items: []clients.TrackedMedia{}, TotalCount: intPtr(0)}, nil)
	h := &TrackingHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: map[string]string{"sub": "u1", "authToken": "tok"}}},
		},
		QueryStringParameters: map[string]string{"status": "WATCHING", "page": "2", "pageSize": "5"},
	}
	resp, _ := h.HandleList(context.Background(), req, "pt-BR")
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestTrackingHandler_HandleList_InvalidPageParams(t *testing.T) {
	mockClient := new(MockTrackingOperator)
	mockClient.On("ListTracking", mock.Anything, "u1", "", "", 1, 10, "tok", "pt-BR", mock.Anything).
		Return(&clients.ListTrackingResponse{Items: []clients.TrackedMedia{}, TotalCount: intPtr(0)}, nil)
	h := &TrackingHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: map[string]string{"sub": "u1", "authToken": "tok"}}},
		},
		QueryStringParameters: map[string]string{"page": "0", "pageSize": "-1"},
	}
	resp, _ := h.HandleList(context.Background(), req, "pt-BR")
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestTrackingHandler_HandleCreate_Success(t *testing.T) {
	mockClient := new(MockTrackingOperator)
	mockClient.On("StartTracking", mock.Anything, "u1", "m-1", "SERIES", "WANT_TO_WATCH", (*string)(nil), (*float64)(nil), (*int)(nil), (*string)(nil), "tok", "pt-BR").
		Return(&clients.TrackedMedia{TrackingId: "t-1", MediaId: "m-1"}, nil)
	h := &TrackingHandler{client: mockClient, log: &mockLogger{}}
	body, _ := json.Marshal(CreateTrackingRequest{MediaId: "m-1", MediaType: "SERIES"})
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: map[string]string{"sub": "u1", "authToken": "tok"}}},
		},
		Body: string(body),
	}
	resp, err := h.HandleCreate(context.Background(), req, "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
}

func TestTrackingHandler_HandleCreate_WithHoursPlayed(t *testing.T) {
	mockClient := new(MockTrackingOperator)
	hours := 10.0
	mockClient.On("StartTracking", mock.Anything, "u1", "m-1", "GAME", "WANT_TO_PLAY", (*string)(nil), &hours, (*int)(nil), (*string)(nil), "tok", "pt-BR").
		Return(&clients.TrackedMedia{TrackingId: "t-1", MediaId: "m-1", MediaType: "GAME", HoursPlayed: &hours}, nil)
	h := &TrackingHandler{client: mockClient, log: &mockLogger{}}
	body, _ := json.Marshal(CreateTrackingRequest{MediaId: "m-1", MediaType: "GAME", Status: "WANT_TO_PLAY", HoursPlayed: &hours})
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: map[string]string{"sub": "u1", "authToken": "tok"}}},
		},
		Body: string(body),
	}
	resp, err := h.HandleCreate(context.Background(), req, "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
	assert.Contains(t, resp.Body, `"hoursPlayed":10`)
	mockClient.AssertExpectations(t)
}

func TestTrackingHandler_HandleCreate_BookDefaultsToWantToRead(t *testing.T) {
	mockClient := new(MockTrackingOperator)
	mockClient.On("StartTracking", mock.Anything, "u1", "m-1", "book", "WANT_TO_READ", (*string)(nil), (*float64)(nil), (*int)(nil), (*string)(nil), "tok", "pt-BR").
		Return(&clients.TrackedMedia{TrackingId: "t-1", MediaId: "m-1", MediaType: "BOOK", Status: "WANT_TO_READ"}, nil)
	h := &TrackingHandler{client: mockClient, log: &mockLogger{}}
	body, _ := json.Marshal(CreateTrackingRequest{MediaId: "m-1", MediaType: "book"})
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: map[string]string{"sub": "u1", "authToken": "tok"}}},
		},
		Body: string(body),
	}
	resp, err := h.HandleCreate(context.Background(), req, "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
	assert.Contains(t, resp.Body, `"status":"WANT_TO_READ"`)
	mockClient.AssertExpectations(t)
}

func TestTrackingHandler_HandleCreate_NoUser(t *testing.T) {
	h := &TrackingHandler{log: &mockLogger{}}
	resp, _ := h.HandleCreate(context.Background(), events.APIGatewayV2HTTPRequest{}, "pt-BR")
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestTrackingHandler_HandleCreate_InvalidBody(t *testing.T) {
	h := &TrackingHandler{log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: map[string]string{"sub": "u1", "authToken": "tok"}}},
		},
		Body: "invalid json",
	}
	resp, _ := h.HandleCreate(context.Background(), req, "pt-BR")
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestTrackingHandler_HandleCreate_MissingMediaId(t *testing.T) {
	h := &TrackingHandler{log: &mockLogger{}}
	body, _ := json.Marshal(CreateTrackingRequest{MediaType: "SERIES"})
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: map[string]string{"sub": "u1", "authToken": "tok"}}},
		},
		Body: string(body),
	}
	resp, _ := h.HandleCreate(context.Background(), req, "pt-BR")
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestTrackingHandler_HandleCreate_MissingMediaType(t *testing.T) {
	h := &TrackingHandler{log: &mockLogger{}}
	body, _ := json.Marshal(CreateTrackingRequest{MediaId: "m-1"})
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: map[string]string{"sub": "u1", "authToken": "tok"}}},
		},
		Body: string(body),
	}
	resp, _ := h.HandleCreate(context.Background(), req, "pt-BR")
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestTrackingHandler_HandleCreate_ClientError(t *testing.T) {
	mockClient := new(MockTrackingOperator)
	mockClient.On("StartTracking", mock.Anything, "u1", "m-1", "SERIES", "WANT_TO_WATCH", (*string)(nil), (*float64)(nil), (*int)(nil), (*string)(nil), "", "pt-BR").
		Return(nil, assert.AnError)
	h := &TrackingHandler{client: mockClient, log: &mockLogger{}}
	body, _ := json.Marshal(CreateTrackingRequest{MediaId: "m-1", MediaType: "SERIES"})
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: map[string]string{"sub": "u1"}}},
		},
		Body: string(body),
	}
	resp, _ := h.HandleCreate(context.Background(), req, "pt-BR")
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}

func TestTrackingHandler_HandleGet_Success(t *testing.T) {
	mockClient := new(MockTrackingOperator)
	mockClient.On("GetTracking", mock.Anything, "u1", "m-1", "series", "tok", "pt-BR").
		Return(&clients.TrackedMedia{TrackingId: "t-1", MediaId: "m-1", MediaType: "SERIES", Status: "WATCHING"}, nil)
	h := &TrackingHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: map[string]string{"sub": "u1", "authToken": "tok"}}},
		},
		PathParameters:        map[string]string{"id": "m-1"},
		QueryStringParameters: map[string]string{"mediaType": "series"},
	}
	resp, err := h.HandleGet(context.Background(), req, "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Contains(t, resp.Body, `"mediaId":"m-1"`)
	mockClient.AssertExpectations(t)
}

func TestTrackingHandler_HandleGet_NoUser(t *testing.T) {
	h := &TrackingHandler{log: &mockLogger{}}
	resp, _ := h.HandleGet(context.Background(), events.APIGatewayV2HTTPRequest{}, "pt-BR")
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestTrackingHandler_HandleGet_MissingID(t *testing.T) {
	h := &TrackingHandler{log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: map[string]string{"sub": "u1", "authToken": "tok"}}},
		},
		PathParameters: map[string]string{},
	}
	resp, _ := h.HandleGet(context.Background(), req, "pt-BR")
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestTrackingHandler_HandleGet_ClientError(t *testing.T) {
	mockClient := new(MockTrackingOperator)
	mockClient.On("GetTracking", mock.Anything, "u1", "m-1", "movie", "", "pt-BR").
		Return(nil, assert.AnError)
	h := &TrackingHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: map[string]string{"sub": "u1"}}},
		},
		PathParameters:        map[string]string{"id": "m-1"},
		QueryStringParameters: map[string]string{"mediaType": "movie"},
	}
	resp, _ := h.HandleGet(context.Background(), req, "pt-BR")
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	mockClient.AssertExpectations(t)
}

func TestTrackingHandler_HandleUpdate_Success(t *testing.T) {
	mockClient := new(MockTrackingOperator)
	status := "COMPLETED"
	mockClient.On("UpdateProgress", mock.Anything, "u1", "m-1",
		clients.UpdateProgressRequest{Status: &status}, "tok", "pt-BR").
		Return(&clients.TrackedMedia{TrackingId: "t-1", MediaId: "m-1"}, nil)
	h := &TrackingHandler{client: mockClient, log: &mockLogger{}}
	body, _ := json.Marshal(UpdateTrackingRequest{Status: &status})
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: map[string]string{"sub": "u1", "authToken": "tok"}}},
		},
		PathParameters: map[string]string{"id": "m-1"},
		Body:           string(body),
	}
	resp, err := h.HandleUpdate(context.Background(), req, "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestTrackingHandler_HandleUpdate_NoUser(t *testing.T) {
	h := &TrackingHandler{log: &mockLogger{}}
	resp, _ := h.HandleUpdate(context.Background(), events.APIGatewayV2HTTPRequest{}, "pt-BR")
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestTrackingHandler_HandleUpdate_MissingID(t *testing.T) {
	h := &TrackingHandler{log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: map[string]string{"sub": "u1", "authToken": "tok"}}},
		},
		PathParameters: map[string]string{},
	}
	resp, _ := h.HandleUpdate(context.Background(), req, "pt-BR")
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestTrackingHandler_HandleUpdate_InvalidBody(t *testing.T) {
	h := &TrackingHandler{log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: map[string]string{"sub": "u1", "authToken": "tok"}}},
		},
		PathParameters: map[string]string{"id": "s-1"},
		Body:           "invalid",
	}
	resp, _ := h.HandleUpdate(context.Background(), req, "pt-BR")
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestTrackingHandler_HandleUpdate_ClientError(t *testing.T) {
	mockClient := new(MockTrackingOperator)
	mockClient.On("UpdateProgress", mock.Anything, "u1", "m-1", mock.Anything, "", "pt-BR").
		Return(nil, assert.AnError)
	h := &TrackingHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: map[string]string{"sub": "u1"}}},
		},
		PathParameters: map[string]string{"id": "m-1"},
		Body:           "{}",
	}
	resp, _ := h.HandleUpdate(context.Background(), req, "pt-BR")
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}

func TestTrackingHandler_HandleDelete_Success(t *testing.T) {
	mockClient := new(MockTrackingOperator)
	mockClient.On("DeleteTracking", mock.Anything, "u1", "m-1", "series", "tok", "pt-BR").Return(nil)
	h := &TrackingHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: map[string]string{"sub": "u1", "authToken": "tok"}}},
		},
		PathParameters:        map[string]string{"id": "m-1"},
		QueryStringParameters: map[string]string{"mediaType": "series"},
	}
	resp, err := h.HandleDelete(context.Background(), req, "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, http.StatusNoContent, resp.StatusCode)
}

func TestTrackingHandler_HandleDelete_NoUser(t *testing.T) {
	h := &TrackingHandler{log: &mockLogger{}}
	resp, _ := h.HandleDelete(context.Background(), events.APIGatewayV2HTTPRequest{}, "pt-BR")
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestTrackingHandler_HandleDelete_MissingID(t *testing.T) {
	h := &TrackingHandler{log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: map[string]string{"sub": "u1", "authToken": "tok"}}},
		},
		PathParameters: map[string]string{},
	}
	resp, _ := h.HandleDelete(context.Background(), req, "pt-BR")
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestTrackingHandler_HandleDelete_ClientError(t *testing.T) {
	mockClient := new(MockTrackingOperator)
	mockClient.On("DeleteTracking", mock.Anything, "u1", "m-1", "series", "", "pt-BR").Return(assert.AnError)
	h := &TrackingHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: map[string]string{"sub": "u1"}}},
		},
		PathParameters:        map[string]string{"id": "m-1"},
		QueryStringParameters: map[string]string{"mediaType": "series"},
	}
	resp, _ := h.HandleDelete(context.Background(), req, "pt-BR")
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}

func TestNewTrackingHandler(t *testing.T) {
	h := NewTrackingHandler(nil, &mockLogger{})
	assert.NotNil(t, h)
}

func TestTrackingHandler_internalError(t *testing.T) {
	h := &TrackingHandler{log: &mockLogger{}}
	resp := h.internalError("test msg", assert.AnError)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}

func TestCreateTrackingGameDefaultsToWantToPlay(t *testing.T) {
	mockClient := new(MockTrackingOperator)
	platform := "PC"
	mockClient.On("StartTracking", mock.Anything, "u1", "1020", "GAME", "WANT_TO_PLAY", &platform, (*float64)(nil), (*int)(nil), (*string)(nil), "tok", "pt-BR").
		Return(&clients.TrackedMedia{TrackingId: "t-1", MediaId: "1020", Status: "WANT_TO_PLAY"}, nil)
	h := &TrackingHandler{client: mockClient, log: &mockLogger{}}
	body, _ := json.Marshal(CreateTrackingRequest{MediaId: "1020", MediaType: "GAME", SelectedPlatform: &platform})
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: map[string]string{"sub": "u1", "authToken": "tok"}}},
		},
		Body: string(body),
	}
	resp, err := h.HandleCreate(context.Background(), req, "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
}

func TestCreateTrackingGamePassesSelectedPlatform(t *testing.T) {
	mockClient := new(MockTrackingOperator)
	platform := "PlayStation 5"
	mockClient.On("StartTracking", mock.Anything, "u1", "1020", "game", "WANT_TO_PLAY", &platform, (*float64)(nil), (*int)(nil), (*string)(nil), "", "pt-BR").
		Return(&clients.TrackedMedia{TrackingId: "t-1", MediaId: "1020"}, nil)
	h := &TrackingHandler{client: mockClient, log: &mockLogger{}}
	body, _ := json.Marshal(CreateTrackingRequest{MediaId: "1020", MediaType: "game", SelectedPlatform: &platform})
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: map[string]string{"sub": "u1"}}},
		},
		Body: string(body),
	}
	resp, _ := h.HandleCreate(context.Background(), req, "pt-BR")
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
}

func TestUpdateTrackingGamePassesAllFields(t *testing.T) {
	mockClient := new(MockTrackingOperator)
	mediaType := "GAME"
	status := "PLAYING"
	rating := 9
	platform := "PC"
	review := "Great combat"
	hours := 42.5

	expectedReq := clients.UpdateProgressRequest{
		MediaType:        &mediaType,
		Status:           &status,
		Rating:           &rating,
		Review:           &review,
		SelectedPlatform: &platform,
		HoursPlayed:      &hours,
	}
	mockClient.On("UpdateProgress", mock.Anything, "u1", "1020", expectedReq, "tok", "pt-BR").
		Return(&clients.TrackedMedia{TrackingId: "t-1", MediaId: "1020", Status: "PLAYING"}, nil)
	h := &TrackingHandler{client: mockClient, log: &mockLogger{}}
	body, _ := json.Marshal(UpdateTrackingRequest{
		MediaType:        &mediaType,
		Status:           &status,
		Rating:           &rating,
		Review:           &review,
		SelectedPlatform: &platform,
		HoursPlayed:      &hours,
	})
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: map[string]string{"sub": "u1", "authToken": "tok"}}},
		},
		PathParameters: map[string]string{"id": "1020"},
		Body:           string(body),
	}
	resp, err := h.HandleUpdate(context.Background(), req, "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestUpdateTrackingSeriesMirrorsRatingToSeriesRating(t *testing.T) {
	mockClient := new(MockTrackingOperator)
	status := "WATCHING"
	rating := 8
	review := "Solid"

	expectedReq := clients.UpdateProgressRequest{
		Status:       &status,
		Rating:       &rating,
		Review:       &review,
		SeriesRating: &rating,
		SeriesReview: &review,
	}
	mockClient.On("UpdateProgress", mock.Anything, "u1", "s-1", expectedReq, "tok", "pt-BR").
		Return(&clients.TrackedMedia{TrackingId: "t-1", MediaId: "s-1"}, nil)
	h := &TrackingHandler{client: mockClient, log: &mockLogger{}}
	body, _ := json.Marshal(UpdateTrackingRequest{Status: &status, Rating: &rating, Review: &review})
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: map[string]string{"sub": "u1", "authToken": "tok"}}},
		},
		PathParameters: map[string]string{"id": "s-1"},
		Body:           string(body),
	}
	resp, err := h.HandleUpdate(context.Background(), req, "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestDeleteTrackingPassesMediaTypeQuery(t *testing.T) {
	mockClient := new(MockTrackingOperator)
	mockClient.On("DeleteTracking", mock.Anything, "u1", "1020", "game", "tok", "pt-BR").Return(nil)
	h := &TrackingHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: map[string]string{"sub": "u1", "authToken": "tok"}}},
		},
		PathParameters:        map[string]string{"id": "1020"},
		QueryStringParameters: map[string]string{"mediaType": "game"},
	}
	resp, err := h.HandleDelete(context.Background(), req, "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, http.StatusNoContent, resp.StatusCode)
}

func TestTrackingHandler_HandleCreate_WithRatingAndReview(t *testing.T) {
	mockClient := new(MockTrackingOperator)
	hours := 10.0
	rating := 9
	review := "Combate fluido."
	mockClient.On("StartTracking", mock.Anything, "u1", "m-1", "GAME", "WANT_TO_PLAY", (*string)(nil), &hours, &rating, &review, "tok", "pt-BR").
		Return(&clients.TrackedMedia{TrackingId: "t-1", MediaId: "m-1", MediaType: "GAME", Rating: &rating, Review: review}, nil)
	h := &TrackingHandler{client: mockClient, log: &mockLogger{}}
	body, _ := json.Marshal(CreateTrackingRequest{MediaId: "m-1", MediaType: "GAME", Status: "WANT_TO_PLAY", HoursPlayed: &hours, Rating: &rating, Review: &review})
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: map[string]string{"sub": "u1", "authToken": "tok"}}},
		},
		Body: string(body),
	}
	resp, err := h.HandleCreate(context.Background(), req, "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
	assert.Contains(t, resp.Body, `"rating":9`)
	mockClient.AssertExpectations(t)
}

func TestTrackingHandler_HandleCreate_LegacyAliasFallback(t *testing.T) {
	mockClient := new(MockTrackingOperator)
	rating := 8
	review := "Ótima obra."
	mockClient.On("StartTracking", mock.Anything, "u1", "m-1", "SERIES", "WANT_TO_WATCH", (*string)(nil), (*float64)(nil), &rating, &review, "tok", "pt-BR").
		Return(&clients.TrackedMedia{TrackingId: "t-1", MediaId: "m-1", MediaType: "SERIES", Rating: &rating, Review: review}, nil)
	h := &TrackingHandler{client: mockClient, log: &mockLogger{}}
	body, _ := json.Marshal(CreateTrackingRequest{MediaId: "m-1", MediaType: "SERIES", Status: "WANT_TO_WATCH", SeriesRating: &rating, SeriesReview: &review})
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: map[string]string{"sub": "u1", "authToken": "tok"}}},
		},
		Body: string(body),
	}
	resp, err := h.HandleCreate(context.Background(), req, "pt-BR")
	require.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
	assert.Contains(t, resp.Body, `"rating":8`)
	mockClient.AssertExpectations(t)
}

// The BFF deserializes the service response and re-serializes it, so every field
// the client needs must exist on ListTrackingResponse. nextCursor is the
// authoritative "there is more" signal, and totalCount is absent on cursor pages
// because the service does not compute it there.
func TestTrackingHandler_HandleList_ForwardsCursorAndKeepsNextCursor(t *testing.T) {
	mockClient := new(MockTrackingOperator)
	var forwarded []clients.ListTrackingOptions
	mockClient.On("ListTracking", mock.Anything, "u1", "WATCHING", "", 1, 5, "tok", "pt-BR", mock.Anything).
		Run(func(args mock.Arguments) {
			forwarded = append(forwarded, args.Get(8).(clients.ListTrackingOptions))
		}).
		Return(&clients.ListTrackingResponse{
			Items:      []clients.TrackedMedia{{TrackingId: "t-6", MediaId: "m-6"}},
			NextCursor: "opaque-token",
			Page:       1,
			PageSize:   5,
		}, nil)
	h := &TrackingHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: map[string]string{"sub": "u1", "authToken": "tok"}}},
		},
		QueryStringParameters: map[string]string{"status": "WATCHING", "pageSize": "5", "cursor": "previous-token"},
	}

	resp, err := h.HandleList(context.Background(), req, "pt-BR")

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	require.Len(t, forwarded, 1)
	assert.Equal(t, "previous-token", forwarded[0].Cursor)

	var body struct {
		Items      []clients.TrackedMedia `json:"items"`
		TotalCount *int                   `json:"totalCount"`
		NextCursor string                 `json:"nextCursor"`
	}
	require.NoError(t, json.Unmarshal([]byte(resp.Body), &body))
	assert.Len(t, body.Items, 1)
	assert.Equal(t, "opaque-token", body.NextCursor, "nextCursor must survive the re-serialization")
	assert.Nil(t, body.TotalCount, "a cursor page must not report totalCount")
	mockClient.AssertExpectations(t)
}

func TestTrackingHandler_HandleList_FirstPageKeepsTotalCountWithoutNextCursor(t *testing.T) {
	mockClient := new(MockTrackingOperator)
	mockClient.On("ListTracking", mock.Anything, "u1", "", "", 1, 10, "tok", "pt-BR", mock.Anything).
		Return(&clients.ListTrackingResponse{
			Items:      []clients.TrackedMedia{{TrackingId: "t-1", MediaId: "m-1"}},
			TotalCount: intPtr(1),
			Page:       1,
			PageSize:   10,
		}, nil)
	h := &TrackingHandler{client: mockClient, log: &mockLogger{}}
	req := events.APIGatewayV2HTTPRequest{
		RequestContext: events.APIGatewayV2HTTPRequestContext{
			Authorizer: &events.APIGatewayV2HTTPRequestContextAuthorizerDescription{JWT: &events.APIGatewayV2HTTPRequestContextAuthorizerJWTDescription{Claims: map[string]string{"sub": "u1", "authToken": "tok"}}},
		},
	}

	resp, err := h.HandleList(context.Background(), req, "pt-BR")

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Contains(t, resp.Body, `"totalCount":1`)
	assert.NotContains(t, resp.Body, "nextCursor")
	mockClient.AssertExpectations(t)
}
