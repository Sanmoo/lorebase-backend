package http

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/lorebase/lorebase-backend/shared/pkg/errors"
	"github.com/stretchr/testify/assert"
)

type mockLogger struct {
	logged bool
	msg    string
	err    error
	fields map[string]interface{}
}

func (m *mockLogger) Error(msg string, err error, fields map[string]interface{}) {
	m.logged = true
	m.msg = msg
	m.err = err
	m.fields = fields
}

func TestErrorResponse_404(t *testing.T) {
	resp := ErrorResponse(404, "NOT_FOUND", "Series not found")
	assert.Equal(t, 404, resp.StatusCode)
	assert.Contains(t, resp.Body, "NOT_FOUND")
	assert.Contains(t, resp.Body, "Series not found")
}

func TestErrorResponse_400(t *testing.T) {
	resp := ErrorResponse(400, "VALIDATION_ERROR", "Invalid input")
	assert.Equal(t, 400, resp.StatusCode)
	assert.Contains(t, resp.Body, "VALIDATION_ERROR")
	assert.Contains(t, resp.Body, "Invalid input")
}

func TestErrorResponse_500(t *testing.T) {
	resp := ErrorResponse(500, "INTERNAL_ERROR", "Internal server error")
	assert.Equal(t, 500, resp.StatusCode)
	assert.Contains(t, resp.Body, "INTERNAL_ERROR")
	assert.Contains(t, resp.Body, "Internal server error")
}

func TestJSON(t *testing.T) {
	w := httptest.NewRecorder()
	JSON(w, http.StatusOK, map[string]string{"key": "value"})
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "application/json", w.Header().Get("Content-Type"))
	assert.JSONEq(t, `{"key":"value"}`, w.Body.String())
}

func TestSuccess(t *testing.T) {
	w := httptest.NewRecorder()
	Success(w, "hello")
	assert.Equal(t, http.StatusOK, w.Code)
	assert.JSONEq(t, `"hello"`, w.Body.String())
}

func TestError(t *testing.T) {
	w := httptest.NewRecorder()
	Error(w, http.StatusBadRequest, "BAD_REQUEST", "invalid")
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.JSONEq(t, `{"error":{"code":"BAD_REQUEST","message":"invalid"}}`, w.Body.String())
}

func TestInternalErrorResponse_LogsAndReturns500(t *testing.T) {
	logger := &mockLogger{}
	original := fmt.Errorf("something broke")

	resp := InternalErrorResponse(logger, "failed operation", original)
	assert.Equal(t, 500, resp.StatusCode)
	assert.True(t, logger.logged)
	assert.Equal(t, "failed operation", logger.msg)
	assert.Equal(t, original, logger.err)

	var body map[string]interface{}
	json.Unmarshal([]byte(resp.Body), &body)
	errMap := body["error"].(map[string]interface{})
	assert.Equal(t, "INTERNAL_ERROR", errMap["code"])
	assert.Equal(t, "Internal server error", errMap["message"])
}

func TestServiceErrorResponse_PlainError_Returns500Logged(t *testing.T) {
	logger := &mockLogger{}
	err := fmt.Errorf("network error")

	resp := ServiceErrorResponse(logger, "call failed", err)
	assert.Equal(t, 500, resp.StatusCode)
	assert.True(t, logger.logged)
}

func TestServiceErrorResponse_DomainError4xx_ReturnsStatusNotLogged(t *testing.T) {
	logger := &mockLogger{}
	de := &errors.DomainError{Code: "NOT_FOUND", Message: "Series not found", StatusCode: 404}

	resp := ServiceErrorResponse(logger, "call failed", de)
	assert.Equal(t, 404, resp.StatusCode)
	assert.False(t, logger.logged)
}

func TestServiceErrorResponse_DomainError5xx_Returns500Logged(t *testing.T) {
	logger := &mockLogger{}
	de := &errors.DomainError{Code: "UPSTREAM_ERR", Message: "upstream down", StatusCode: 502}

	resp := ServiceErrorResponse(logger, "call failed", de)
	assert.Equal(t, 500, resp.StatusCode)
	assert.True(t, logger.logged)
}

func TestServiceErrorResponse_WrappedDomainError_ReturnsMatchingStatus(t *testing.T) {
	logger := &mockLogger{}
	de := &errors.DomainError{Code: "NOT_FOUND", Message: "Series not found", StatusCode: 404}
	wrapped := fmt.Errorf("wrapped: %w", de)

	resp := ServiceErrorResponse(logger, "call failed", wrapped)
	assert.Equal(t, 404, resp.StatusCode)
	assert.False(t, logger.logged)
}

func TestClientErrorResponse_NotFound(t *testing.T) {
	de := &errors.DomainError{Code: "NOT_FOUND", Message: "Series not found", StatusCode: 404}
	resp := clientErrorResponse(de)
	assert.Equal(t, 404, resp.StatusCode)

	var body map[string]interface{}
	json.Unmarshal([]byte(resp.Body), &body)
	errMap := body["error"].(map[string]interface{})
	assert.Equal(t, "NOT_FOUND", errMap["code"])
	assert.Equal(t, "Resource not found", errMap["message"])
}

func TestClientErrorResponse_Conflict(t *testing.T) {
	de := &errors.DomainError{Code: "CONFLICT", Message: "", StatusCode: 409}
	resp := clientErrorResponse(de)
	assert.Equal(t, 409, resp.StatusCode)

	var body map[string]interface{}
	json.Unmarshal([]byte(resp.Body), &body)
	errMap := body["error"].(map[string]interface{})
	assert.Equal(t, "CONFLICT", errMap["code"])
	assert.Equal(t, "Resource conflict", errMap["message"])
}

func TestClientErrorResponse_BadRequest(t *testing.T) {
	de := &errors.DomainError{Code: "VALIDATION_ERROR", Message: "invalid email", StatusCode: 400}
	resp := clientErrorResponse(de)
	assert.Equal(t, 400, resp.StatusCode)

	var body map[string]interface{}
	json.Unmarshal([]byte(resp.Body), &body)
	errMap := body["error"].(map[string]interface{})
	assert.Equal(t, "VALIDATION_ERROR", errMap["code"])
	assert.Equal(t, "Invalid request", errMap["message"])
}

func TestClientErrorResponse_Unknown4xx(t *testing.T) {
	de := &errors.DomainError{Code: "RATE_LIMITED", Message: "", StatusCode: 429}
	resp := clientErrorResponse(de)
	assert.Equal(t, 429, resp.StatusCode)

	var body map[string]interface{}
	json.Unmarshal([]byte(resp.Body), &body)
	errMap := body["error"].(map[string]interface{})
	assert.Equal(t, "RATE_LIMITED", errMap["code"])
	assert.Equal(t, "Downstream error: 429", errMap["message"])
}

func TestClientErrorResponse_Unknown4xx_WithMessage(t *testing.T) {
	de := &errors.DomainError{Code: "RATE_LIMITED", Message: "too many requests", StatusCode: 429}
	resp := clientErrorResponse(de)
	assert.Equal(t, 429, resp.StatusCode)

	var body map[string]interface{}
	json.Unmarshal([]byte(resp.Body), &body)
	errMap := body["error"].(map[string]interface{})
	assert.Equal(t, "RATE_LIMITED", errMap["code"])
	assert.Equal(t, "too many requests", errMap["message"])
}

func TestFindDomainError_Nil(t *testing.T) {
	assert.Nil(t, findDomainError(nil))
}

func TestFindDomainError_PlainError(t *testing.T) {
	err := fmt.Errorf("plain error")
	assert.Nil(t, findDomainError(err))
}

func TestFindDomainError_DirectDomainError(t *testing.T) {
	de := &errors.DomainError{Code: "NOT_FOUND", Message: "test", StatusCode: 404}
	result := findDomainError(de)
	assert.Equal(t, de, result)
}

func TestFindDomainError_WrappedDomainError(t *testing.T) {
	de := &errors.DomainError{Code: "NOT_FOUND", Message: "test", StatusCode: 404}
	wrapped := fmt.Errorf("wrapped: %w", de)
	result := findDomainError(wrapped)
	assert.Equal(t, de, result)
}

func TestFindDomainError_DoubleWrappedDomainError(t *testing.T) {
	de := &errors.DomainError{Code: "NOT_FOUND", Message: "test", StatusCode: 404}
	wrapped := fmt.Errorf("first: %w", de)
	doubleWrapped := fmt.Errorf("second: %w", wrapped)
	result := findDomainError(doubleWrapped)
	assert.Equal(t, de, result)
}

// ── V2 function tests ─────────────────────────────────────

func TestErrorResponseV2(t *testing.T) {
	resp := ErrorResponseV2(http.StatusNotFound, "NOT_FOUND", "Resource not found")
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	assert.Contains(t, resp.Body, `"code":"NOT_FOUND"`)
	assert.Contains(t, resp.Body, `"message":"Resource not found"`)
}

func TestErrorResponseV2_500(t *testing.T) {
	resp := ErrorResponseV2(http.StatusInternalServerError, "SERVER_ERROR", "Server error")
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	assert.Contains(t, resp.Body, `"code":"SERVER_ERROR"`)
}

func TestMustMarshalError(t *testing.T) {
	body := mustMarshalError("TEST_CODE", "test message")
	assert.Contains(t, string(body), `"code":"TEST_CODE"`)
	assert.Contains(t, string(body), `"message":"test message"`)
}

func TestMessageForStatus_NotFound(t *testing.T) {
	assert.Equal(t, "Resource not found", messageForStatus(http.StatusNotFound, ""))
}

func TestMessageForStatus_BadRequest(t *testing.T) {
	assert.Equal(t, "Invalid request", messageForStatus(http.StatusBadRequest, ""))
}

func TestMessageForStatus_Conflict(t *testing.T) {
	assert.Equal(t, "Resource conflict", messageForStatus(http.StatusConflict, ""))
}

func TestMessageForStatus_Fallback(t *testing.T) {
	assert.Equal(t, "custom fallback", messageForStatus(http.StatusTeapot, "custom fallback"))
}

func TestMessageForStatus_Default(t *testing.T) {
	assert.Equal(t, "Downstream error: 418", messageForStatus(http.StatusTeapot, ""))
}

func TestServiceErrorResponseV2_DomainError(t *testing.T) {
	de := &errors.DomainError{Code: "NOT_FOUND", StatusCode: http.StatusNotFound, Message: "missing"}
	log := &mockLogger{}
	resp := ServiceErrorResponseV2(log, "test", de)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	assert.Contains(t, resp.Body, `"code":"NOT_FOUND"`)
}

func TestServiceErrorResponseV2_GatewayTimeoutDomainError(t *testing.T) {
	log := &mockLogger{}
	de := &errors.DomainError{Code: "GATEWAY_TIMEOUT", StatusCode: http.StatusGatewayTimeout, Message: "upstream request timed out"}

	resp := ServiceErrorResponseV2(log, "test", de)

	assert.Equal(t, http.StatusGatewayTimeout, resp.StatusCode)
	assert.JSONEq(t, `{"error":{"code":"GATEWAY_TIMEOUT","message":"upstream request timed out"}}`, resp.Body)
	assert.True(t, log.logged)
}

func TestServiceErrorResponseV2_NonTimeoutServerDomainErrorIsMasked(t *testing.T) {
	log := &mockLogger{}
	de := &errors.DomainError{Code: "LAMBDA_ERROR", StatusCode: http.StatusBadGateway, Message: "raw upstream body"}

	resp := ServiceErrorResponseV2(log, "test", de)

	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	assert.JSONEq(t, `{"error":{"code":"INTERNAL_ERROR","message":"Internal server error"}}`, resp.Body)
	assert.NotContains(t, resp.Body, "raw upstream body")
	assert.True(t, log.logged)
}

func TestServiceErrorResponseV2_PlainError(t *testing.T) {
	log := &mockLogger{}
	resp := ServiceErrorResponseV2(log, "test", fmt.Errorf("some error"))
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	assert.Contains(t, resp.Body, `"code":"INTERNAL_ERROR"`)
	assert.True(t, log.logged)
}

func TestInternalErrorResponseV2(t *testing.T) {
	log := &mockLogger{}
	resp := InternalErrorResponseV2(log, "test", fmt.Errorf("some error"))
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	assert.Contains(t, resp.Body, `"code":"INTERNAL_ERROR"`)
	assert.True(t, log.logged)
}
