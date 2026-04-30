package errors

import "fmt"

type DomainError struct {
	Code       string
	Message    string
	StatusCode int // HTTP status code from downstream service (0 if not applicable)
}

func (e *DomainError) Error() string {
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

func NewNotFound(resource string) *DomainError {
	return &DomainError{
		Code:    "NOT_FOUND",
		Message: resource + " not found",
	}
}

func NewValidation(field string, reason string) *DomainError {
	return &DomainError{
		Code:    "VALIDATION_ERROR",
		Message: fmt.Sprintf("%s: %s", field, reason),
	}
}

func NewConflict(message string) *DomainError {
	return &DomainError{
		Code:    "CONFLICT",
		Message: message,
	}
}

func IsNotFound(err error) bool {
	if de, ok := err.(*DomainError); ok {
		return de.Code == "NOT_FOUND"
	}
	return false
}
