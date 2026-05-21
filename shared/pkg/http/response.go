package http

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/aws/aws-lambda-go/events"
	"github.com/lorebase/lorebase-backend/shared/pkg/errors"
)

type Response struct {
	StatusCode int
	Body       interface{}
}

func JSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func Error(w http.ResponseWriter, status int, code, message string) {
	JSON(w, status, map[string]interface{}{
		"error": map[string]string{
			"code":    code,
			"message": message,
		},
	})
}

func Success(w http.ResponseWriter, data interface{}) {
	JSON(w, http.StatusOK, data)
}

func ErrorResponse(status int, code, message string) events.APIGatewayProxyResponse {
	body, _ := json.Marshal(map[string]interface{}{
		"error": map[string]string{
			"code":    code,
			"message": message,
		},
	})

	return events.APIGatewayProxyResponse{
		StatusCode: status,
		Body:       string(body),
	}
}

type Logger interface {
	Error(msg string, err error, fields map[string]interface{})
}

// ServiceErrorResponse handles errors from downstream service calls.
// If the error chain contains a DomainError with a 4xx StatusCode, it returns
// the matching HTTP status with a generic message. Otherwise, it logs and masks as 500.
func ServiceErrorResponse(logger Logger, msg string, err error) events.APIGatewayProxyResponse {
	if de := findDomainError(err); de != nil && de.StatusCode >= 400 && de.StatusCode < 500 {
		return clientErrorResponse(de)
	}
	return InternalErrorResponse(logger, msg, err)
}

func findDomainError(err error) *errors.DomainError {
	for {
		if de, ok := err.(*errors.DomainError); ok {
			return de
		}
		unwrapper, ok := err.(interface{ Unwrap() error })
		if !ok {
			return nil
		}
		err = unwrapper.Unwrap()
	}
}

func clientErrorResponse(de *errors.DomainError) events.APIGatewayProxyResponse {
	message := de.Message
	switch de.StatusCode {
	case http.StatusNotFound:
		message = "Resource not found"
	case http.StatusBadRequest:
		message = "Invalid request"
	case http.StatusConflict:
		message = "Resource conflict"
	default:
		if message == "" {
			message = fmt.Sprintf("Downstream error: %d", de.StatusCode)
		}
	}
	body, _ := json.Marshal(map[string]interface{}{
		"error": map[string]string{
			"code":    de.Code,
			"message": message,
		},
	})
	return events.APIGatewayProxyResponse{
		StatusCode: de.StatusCode,
		Body:       string(body),
	}
}

func InternalErrorResponse(logger Logger, msg string, err error) events.APIGatewayProxyResponse {
	logger.Error(msg, err, nil)
	body, _ := json.Marshal(map[string]interface{}{
		"error": map[string]string{
			"code":    "INTERNAL_ERROR",
			"message": "Internal server error",
		},
	})
	return events.APIGatewayProxyResponse{
		StatusCode: http.StatusInternalServerError,
		Body:       string(body),
	}
}

// ── V2 (Function URL / HTTP API) helpers ─────────────────

func ErrorResponseV2(status int, code, message string) events.APIGatewayV2HTTPResponse {
	return events.APIGatewayV2HTTPResponse{
		StatusCode: status,
		Body:       string(mustMarshalError(code, message)),
	}
}

func mustMarshalError(code, message string) []byte {
	body, _ := json.Marshal(map[string]interface{}{
		"error": map[string]string{
			"code":    code,
			"message": message,
		},
	})
	return body
}

func ServiceErrorResponseV2(logger Logger, msg string, err error) events.APIGatewayV2HTTPResponse {
	if de := findDomainError(err); de != nil && de.StatusCode >= 400 && de.StatusCode < 600 {
		if de.StatusCode >= 500 {
			logger.Error(msg, err, nil)
		}
		return events.APIGatewayV2HTTPResponse{
			StatusCode: de.StatusCode,
			Body:       string(mustMarshalError(de.Code, messageForStatus(de.StatusCode, de.Message))),
		}
	}
	return InternalErrorResponseV2(logger, msg, err)
}

func InternalErrorResponseV2(logger Logger, msg string, err error) events.APIGatewayV2HTTPResponse {
	logger.Error(msg, err, nil)
	return events.APIGatewayV2HTTPResponse{
		StatusCode: http.StatusInternalServerError,
		Body:       string(mustMarshalError("INTERNAL_ERROR", "Internal server error")),
	}
}

func messageForStatus(status int, fallback string) string {
	switch status {
	case http.StatusNotFound:
		return "Resource not found"
	case http.StatusBadRequest:
		return "Invalid request"
	case http.StatusConflict:
		return "Resource conflict"
	default:
		if fallback != "" {
			return fallback
		}
		return fmt.Sprintf("Downstream error: %d", status)
	}
}
