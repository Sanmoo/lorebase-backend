package errors

import (
	"errors"
	"testing"
)

func TestDomainError_Error(t *testing.T) {
	tests := []struct {
		name     string
		error    *DomainError
		expected string
	}{
		{
			name: "not found error",
			error: &DomainError{
				Code:    "NOT_FOUND",
				Message: "User not found",
			},
			expected: "[NOT_FOUND] User not found",
		},
		{
			name: "validation error",
			error: &DomainError{
				Code:    "VALIDATION_ERROR",
				Message: "email: invalid format",
			},
			expected: "[VALIDATION_ERROR] email: invalid format",
		},
		{
			name: "conflict error",
			error: &DomainError{
				Code:    "CONFLICT",
				Message: "user already exists",
			},
			expected: "[CONFLICT] user already exists",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.error.Error(); got != tt.expected {
				t.Errorf("Error() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestNewNotFound(t *testing.T) {
	tests := []struct {
		name     string
		resource string
		expected *DomainError
	}{
		{
			name:     "user not found",
			resource: "User",
			expected: &DomainError{
				Code:    "NOT_FOUND",
				Message: "User not found",
			},
		},
		{
			name:     "document not found",
			resource: "Document",
			expected: &DomainError{
				Code:    "NOT_FOUND",
				Message: "Document not found",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NewNotFound(tt.resource)
			if got.Code != tt.expected.Code {
				t.Errorf("NewNotFound() Code = %v, want %v", got.Code, tt.expected.Code)
			}
			if got.Message != tt.expected.Message {
				t.Errorf("NewNotFound() Message = %v, want %v", got.Message, tt.expected.Message)
			}
		})
	}
}

func TestNewValidation(t *testing.T) {
	tests := []struct {
		name     string
		field    string
		reason   string
		expected *DomainError
	}{
		{
			name:   "email validation error",
			field:  "email",
			reason: "invalid format",
			expected: &DomainError{
				Code:    "VALIDATION_ERROR",
				Message: "email: invalid format",
			},
		},
		{
			name:   "password validation error",
			field:  "password",
			reason: "too short",
			expected: &DomainError{
				Code:    "VALIDATION_ERROR",
				Message: "password: too short",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NewValidation(tt.field, tt.reason)
			if got.Code != tt.expected.Code {
				t.Errorf("NewValidation() Code = %v, want %v", got.Code, tt.expected.Code)
			}
			if got.Message != tt.expected.Message {
				t.Errorf("NewValidation() Message = %v, want %v", got.Message, tt.expected.Message)
			}
		})
	}
}

func TestNewConflict(t *testing.T) {
	tests := []struct {
		name     string
		message  string
		expected *DomainError
	}{
		{
			name:    "user already exists",
			message: "user with this email already exists",
			expected: &DomainError{
				Code:    "CONFLICT",
				Message: "user with this email already exists",
			},
		},
		{
			name:    "duplicate resource",
			message: "duplicate resource ID",
			expected: &DomainError{
				Code:    "CONFLICT",
				Message: "duplicate resource ID",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NewConflict(tt.message)
			if got.Code != tt.expected.Code {
				t.Errorf("NewConflict() Code = %v, want %v", got.Code, tt.expected.Code)
			}
			if got.Message != tt.expected.Message {
				t.Errorf("NewConflict() Message = %v, want %v", got.Message, tt.expected.Message)
			}
		})
	}
}

func TestIsNotFound(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected bool
	}{
		{
			name:     "nil error",
			err:      nil,
			expected: false,
		},
		{
			name:     "standard error",
			err:      errors.New("some error"),
			expected: false,
		},
		{
			name:     "domain error with NOT_FOUND code",
			err:      NewNotFound("User"),
			expected: true,
		},
		{
			name:     "domain error with VALIDATION_ERROR code",
			err:      NewValidation("email", "invalid"),
			expected: false,
		},
		{
			name:     "domain error with CONFLICT code",
			err:      NewConflict("duplicate"),
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsNotFound(tt.err); got != tt.expected {
				t.Errorf("IsNotFound() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestErrorInterface(t *testing.T) {
	// Ensure DomainError implements the error interface
	var _ error = (*DomainError)(nil)
	
	// Ensure constructors return error interface compatible types
	var err error = NewNotFound("User")
	if err == nil {
		t.Error("NewNotFound should return a non-nil error")
	}
	
	err = NewValidation("email", "invalid")
	if err == nil {
		t.Error("NewValidation should return a non-nil error")
	}
	
	err = NewConflict("duplicate")
	if err == nil {
		t.Error("NewConflict should return a non-nil error")
	}
}
