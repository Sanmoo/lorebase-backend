package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"testing"

	"github.com/aws/aws-lambda-go/events"
	"github.com/lorebase/lorebase-backend/social-context/internal/application"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/aggregate"
	"github.com/lorebase/lorebase-backend/social-context/internal/domain/valueobject"
)

type mockUpdateAvatarUseCase struct {
	input  application.UpdateAvatarInput
	err    error
	called bool
}

func (m *mockUpdateAvatarUseCase) Execute(ctx context.Context, input application.UpdateAvatarInput) (*application.UpdateAvatarOutput, error) {
	m.called = true
	m.input = input
	if m.err != nil {
		return nil, m.err
	}
	return &application.UpdateAvatarOutput{Profile: aggregate.NewUserProfile(input.UserId, "Alice", "https://cdn.test/avatar.webp", true)}, nil
}

func avatarMultipartRequest(t *testing.T, contentType string, content []byte) events.APIGatewayV2HTTPRequest {
	t.Helper()
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	part, err := w.CreateFormFile("avatar", "avatar.webp")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(content); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	req := authorizedRequest("/profiles/me/avatar", http.MethodPut)
	req.Headers["content-type"] = w.FormDataContentType()
	req.Body = body.String()
	if contentType != "" {
		// multipart.CreateFormFile always uses application/octet-stream; rebuild with explicit part header.
		body.Reset()
		w = multipart.NewWriter(&body)
		h := make(textproto.MIMEHeader)
		h.Set("Content-Disposition", `form-data; name="avatar"; filename="avatar.webp"`)
		h.Set("Content-Type", contentType)
		part, err = w.CreatePart(h)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := part.Write(content); err != nil {
			t.Fatal(err)
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		req.Headers["content-type"] = w.FormDataContentType()
		req.Body = body.String()
	}
	return req
}

var (
	validJPEGAvatar = []byte{0xff, 0xd8, 0xff, 0xe0, 0x00, 0x10, 'J', 'F', 'I', 'F', 0x00, 0x01}
	validPNGAvatar  = []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n', 0x00, 0x00, 0x00, '\r', 'I', 'H', 'D', 'R'}
	validWebPAvatar = []byte{'R', 'I', 'F', 'F', 0x04, 0x00, 0x00, 0x00, 'W', 'E', 'B', 'P', 'V', 'P', '8', ' '}
)

func setupAvatarHandlerTest(t *testing.T) *mockUpdateAvatarUseCase {
	t.Helper()
	oldUpdateAvatarUC := updateAvatarUC
	oldRepo := repo
	t.Cleanup(func() {
		updateAvatarUC = oldUpdateAvatarUC
		repo = oldRepo
	})
	mock := &mockUpdateAvatarUseCase{}
	updateAvatarUC = mock
	repo = &handlerRepo{profiles: map[string]*aggregate.UserProfile{"test-user-123": aggregate.NewUserProfile(valueobject.NewUserId("test-user-123"), "Alice", "", true)}}
	return mock
}

func TestHandleUpdateAvatar_SuccessMultipartUpload(t *testing.T) {
	mock := setupAvatarHandlerTest(t)

	resp := handleHTTP(context.Background(), avatarMultipartRequest(t, "image/webp", validWebPAvatar))
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status=%d body=%s", resp.StatusCode, resp.Body)
	}
	if mock.input.UserId.String() != "test-user-123" || mock.input.ContentType != "image/webp" || mock.input.Extension != ".webp" || mock.input.Size != int64(len(validWebPAvatar)) {
		t.Fatalf("bad input: %#v", mock.input)
	}
	var body map[string]interface{}
	if err := json.Unmarshal([]byte(resp.Body), &body); err != nil {
		t.Fatal(err)
	}
	if body["avatarUrl"] != "https://cdn.test/avatar.webp" {
		t.Fatalf("bad body: %s", resp.Body)
	}
}

func TestHandleUpdateAvatar_MissingFile(t *testing.T) {
	setupAvatarHandlerTest(t)
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	_ = w.WriteField("other", "x")
	_ = w.Close()
	req := authorizedRequest("/profiles/me/avatar", http.MethodPut)
	req.Headers["content-type"] = w.FormDataContentType()
	req.Body = body.String()
	resp := handleHTTP(context.Background(), req)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status=%d body=%s", resp.StatusCode, resp.Body)
	}
	assertErrorResponse(t, resp.Body, "VALIDATION_ERROR", "avatar file is required")
}

func TestHandleUpdateAvatar_UseCaseUploadFailureMapsToBadGateway(t *testing.T) {
	mock := setupAvatarHandlerTest(t)
	mock.err = errors.New("upload avatar: s3 unavailable")

	resp := handleHTTP(context.Background(), avatarMultipartRequest(t, "image/png", validPNGAvatar))

	if resp.StatusCode != http.StatusBadGateway {
		t.Fatalf("status=%d body=%s", resp.StatusCode, resp.Body)
	}
	assertErrorResponse(t, resp.Body, "UPLOAD_FAILED", "failed to upload avatar")
}

func TestHandleUpdateAvatar_UseCaseProfileUpdateFailureMapsToInternalError(t *testing.T) {
	mock := setupAvatarHandlerTest(t)
	mock.err = errors.New("update profile avatar: conditional write failed")

	resp := handleHTTP(context.Background(), avatarMultipartRequest(t, "image/png", validPNGAvatar))

	if resp.StatusCode != http.StatusInternalServerError {
		t.Fatalf("status=%d body=%s", resp.StatusCode, resp.Body)
	}
	assertErrorResponse(t, resp.Body, "PROFILE_UPDATE_FAILED", "failed to update profile avatar")
}

func TestHandleUpdateAvatar_InvalidMultipart(t *testing.T) {
	setupAvatarHandlerTest(t)
	req := authorizedRequest("/profiles/me/avatar", http.MethodPut)
	req.Headers["content-type"] = "multipart/form-data; boundary=bad"
	req.Body = "not multipart"
	resp := handleHTTP(context.Background(), req)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status=%d body=%s", resp.StatusCode, resp.Body)
	}
	assertErrorResponse(t, resp.Body, "VALIDATION_ERROR", "Invalid multipart form data")
}

func TestHandleUpdateAvatar_UnsupportedMediaType(t *testing.T) {
	mock := setupAvatarHandlerTest(t)
	resp := handleHTTP(context.Background(), avatarMultipartRequest(t, "image/gif", []byte("gif")))
	if resp.StatusCode != http.StatusUnsupportedMediaType {
		t.Fatalf("status=%d body=%s", resp.StatusCode, resp.Body)
	}
	assertErrorResponse(t, resp.Body, "UNSUPPORTED_MEDIA_TYPE", "avatar must be JPEG, PNG, or WebP")
	if mock.called {
		t.Fatal("use case was called for unsupported media type")
	}
}

func TestHandleUpdateAvatar_SpoofedContentTypeRejected(t *testing.T) {
	mock := setupAvatarHandlerTest(t)
	resp := handleHTTP(context.Background(), avatarMultipartRequest(t, "image/png", []byte("not actually an image")))
	if resp.StatusCode != http.StatusUnsupportedMediaType {
		t.Fatalf("status=%d body=%s", resp.StatusCode, resp.Body)
	}
	if mock.called {
		t.Fatal("use case was called for spoofed avatar content")
	}
}

func TestHandleUpdateAvatar_PayloadTooLarge(t *testing.T) {
	setupAvatarHandlerTest(t)
	resp := handleHTTP(context.Background(), avatarMultipartRequest(t, "image/png", bytes.Repeat([]byte("a"), int(maxAvatarUploadBytes)+1)))
	if resp.StatusCode != http.StatusRequestEntityTooLarge {
		t.Fatalf("status=%d body=%s", resp.StatusCode, resp.Body)
	}
	assertErrorResponse(t, resp.Body, "PAYLOAD_TOO_LARGE", "avatar must be at most 10 MB")
}

func TestHandleUpdateAvatar_DecodesBase64Body(t *testing.T) {
	mock := setupAvatarHandlerTest(t)
	req := avatarMultipartRequest(t, "image/jpeg", validJPEGAvatar)
	req.Body = base64.StdEncoding.EncodeToString([]byte(req.Body))
	req.IsBase64Encoded = true
	resp := handleHTTP(context.Background(), req)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status=%d body=%s", resp.StatusCode, resp.Body)
	}
	if mock.input.ContentType != "image/jpeg" || mock.input.Extension != ".jpg" {
		t.Fatalf("bad input: %#v", mock.input)
	}
}

func TestHandleUpdateAvatar_NotConfigured(t *testing.T) {
	oldUpdateAvatarUC := updateAvatarUC
	t.Cleanup(func() { updateAvatarUC = oldUpdateAvatarUC })
	updateAvatarUC = nil
	resp := handleHTTP(context.Background(), avatarMultipartRequest(t, "image/png", validPNGAvatar))
	if resp.StatusCode != http.StatusInternalServerError {
		t.Fatalf("status=%d body=%s", resp.StatusCode, resp.Body)
	}
}

func assertErrorResponse(t *testing.T, body, wantCode, wantMessage string) {
	t.Helper()
	var payload struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal([]byte(body), &payload); err != nil {
		t.Fatalf("invalid error response body %q: %v", body, err)
	}
	if payload.Error.Code != wantCode || payload.Error.Message != wantMessage {
		t.Fatalf("error=(%q, %q), want (%q, %q); body=%s", payload.Error.Code, payload.Error.Message, wantCode, wantMessage, body)
	}
}
