package errors_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	pkgerrors "golangpdf/pkg/errors"
)

func TestErrBadRequest_Error(t *testing.T) {
	err := pkgerrors.NewErrBadRequest("invalid input")
	assert.Equal(t, "invalid input", err.Error())
}

func TestErrNotFound_Error(t *testing.T) {
	err := pkgerrors.NewErrNotFound("user not found")
	assert.Equal(t, "user not found", err.Error())
}

func TestErrUnauthorized_Error(t *testing.T) {
	err := pkgerrors.NewErrUnauthorized("unauthorized")
	assert.Equal(t, "unauthorized", err.Error())
}

func TestErrForbidden_Error(t *testing.T) {
	err := pkgerrors.NewErrForbidden("forbidden")
	assert.Equal(t, "forbidden", err.Error())
}

func TestErrInternalServer_Error(t *testing.T) {
	err := pkgerrors.NewErrInternalServer("something went wrong")
	assert.Equal(t, "something went wrong", err.Error())
}

func TestErrConflict_Error(t *testing.T) {
	err := pkgerrors.NewErrConflict("already exists")
	assert.Equal(t, "already exists", err.Error())
}

func TestParseValidationErrors(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []pkgerrors.ValidationFieldError
	}{
		{
			name:  "single required error",
			input: "Key: 'CreateUserRequest.UserName' Error:Field validation for 'UserName' failed on the 'required' tag",
			expected: []pkgerrors.ValidationFieldError{
				{Field: "UserName", Tag: "required", Message: "UserName is required"},
			},
		},
		{
			name: "multiple validation errors",
			input: `Key: 'CreateUserRequest.UserName' Error:Field validation for 'UserName' failed on the 'required' tag
Key: 'CreateUserRequest.Email' Error:Field validation for 'Email' failed on the 'required' tag`,
			expected: []pkgerrors.ValidationFieldError{
				{Field: "UserName", Tag: "required", Message: "UserName is required"},
				{Field: "Email", Tag: "required", Message: "Email is required"},
			},
		},
		{
			name:  "email validation",
			input: "Key: 'LoginRequest.Email' Error:Field validation for 'Email' failed on the 'email' tag",
			expected: []pkgerrors.ValidationFieldError{
				{Field: "Email", Tag: "email", Message: "Email must be a valid email address"},
			},
		},
		{
			name:     "empty string",
			input:    "",
			expected: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := pkgerrors.ParseValidationErrors(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestIsValidationError(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected bool
	}{
		{
			name:     "valid validation error",
			input:    "Key: 'CreateUserRequest.UserName' Error:Field validation for 'UserName' failed on the 'required' tag",
			expected: true,
		},
		{
			name:     "not a validation error",
			input:    "some random error",
			expected: false,
		},
		{
			name:     "empty string",
			input:    "",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := pkgerrors.IsValidationError(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestNewErrValidationFromError(t *testing.T) {
	// Test with a validation error string
	validationErr := assert.AnError
	result := pkgerrors.NewErrValidationFromError(validationErr)

	// Since assert.AnError is not a validation error format, it should still create an error
	// but with empty errors array
	assert.NotNil(t, result)
	assert.Equal(t, "validation failed", result.Message)

	// Test with nil
	nilResult := pkgerrors.NewErrValidationFromError(nil)
	assert.Nil(t, nilResult)
}
