package errors

import (
	"errors"
	"regexp"
	"strings"
)

type ErrBadRequest struct{ Message string }

func NewErrBadRequest(msg string) *ErrBadRequest { return &ErrBadRequest{Message: msg} }
func (e *ErrBadRequest) Error() string           { return e.Message }

type ErrNotFound struct{ Message string }

func NewErrNotFound(msg string) *ErrNotFound { return &ErrNotFound{Message: msg} }
func (e *ErrNotFound) Error() string         { return e.Message }

type ErrUnauthorized struct{ Message string }

func NewErrUnauthorized(msg string) *ErrUnauthorized { return &ErrUnauthorized{Message: msg} }
func (e *ErrUnauthorized) Error() string             { return e.Message }

type ErrForbidden struct{ Message string }

func NewErrForbidden(msg string) *ErrForbidden { return &ErrForbidden{Message: msg} }
func (e *ErrForbidden) Error() string          { return e.Message }

type ErrInternalServer struct{ Message string }

func NewErrInternalServer(msg string) *ErrInternalServer { return &ErrInternalServer{Message: msg} }
func (e *ErrInternalServer) Error() string               { return e.Message }

type ErrConflict struct{ Message string }

func NewErrConflict(msg string) *ErrConflict { return &ErrConflict{Message: msg} }
func (e *ErrConflict) Error() string         { return e.Message }

type ErrUnprocessable struct{ Message string }

func NewErrUnprocessable(msg string) *ErrUnprocessable { return &ErrUnprocessable{Message: msg} }
func (e *ErrUnprocessable) Error() string              { return e.Message }

// ValidationFieldError represents a single validation error for a field
type ValidationFieldError struct {
	Field   string `json:"field"`
	Tag     string `json:"tag"`
	Message string `json:"message"`
}

// ErrValidation represents a validation error with structured field errors
type ErrValidation struct {
	Message string                 `json:"message"`
	Errors  []ValidationFieldError `json:"errors"`
}

// NewErrValidation creates a validation error with default "validation failed" message
func NewErrValidation(errors []ValidationFieldError) *ErrValidation {
	return &ErrValidation{Message: "validation failed", Errors: errors}
}

// NewErrValidationWithMessage creates a validation error with custom message
func NewErrValidationWithMessage(msg string, errors []ValidationFieldError) *ErrValidation {
	return &ErrValidation{Message: msg, Errors: errors}
}

func (e *ErrValidation) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return "validation failed"
}

// NewErrValidationFromError creates a validation error from a go-playground validator error
// Example: NewErrValidationFromError(validator.Validate.Struct(req).Error())
func NewErrValidationFromError(err error) *ErrValidation {
	if err == nil {
		return nil
	}
	return NewErrValidation(ParseValidationErrors(err.Error()))
}

// validationErrorRegex matches go-playground validator error format
// Example: "Key: 'CreateUserRequest.UserName' Error:Field validation for 'UserName' failed on the 'required' tag"
var validationErrorRegex = regexp.MustCompile(`Key: '([^']+)' Error:Field validation for '([^']+)' failed on the '([^']+)' tag`)

// ParseValidationErrors parses go-playground validator error string into structured errors
func ParseValidationErrors(errStr string) []ValidationFieldError {
	var errors []ValidationFieldError

	// Split by newline for multiple validation errors
	lines := strings.Split(errStr, "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		matches := validationErrorRegex.FindStringSubmatch(line)
		if len(matches) >= 4 {
			// matches[1] = full path (e.g., "CreateUserRequest.UserName")
			// matches[2] = field name (e.g., "UserName")
			// matches[3] = tag/rule (e.g., "required")
			fieldPath := matches[1]
			fieldName := matches[2]
			tag := matches[3]

			// Extract just the field name from the path (remove struct name prefix)
			if idx := strings.LastIndex(fieldPath, "."); idx != -1 {
				fieldName = fieldPath[idx+1:]
			}

			errors = append(errors, ValidationFieldError{
				Field:   fieldName,
				Tag:     tag,
				Message: formatValidationMessage(fieldName, tag),
			})
		}
	}

	return errors
}

// formatValidationMessage creates a human-readable message from field and tag
func formatValidationMessage(field, tag string) string {
	switch tag {
	case "required":
		return field + " is required"
	case "email":
		return field + " must be a valid email address"
	case "min":
		return field + " is too short"
	case "max":
		return field + " is too long"
	case "len":
		return field + " has invalid length"
	case "oneof":
		return field + " has invalid value"
	case "gte":
		return field + " must be greater than or equal to minimum value"
	case "lte":
		return field + " must be less than or equal to maximum value"
	case "gt":
		return field + " must be greater than minimum value"
	case "lt":
		return field + " must be less than maximum value"
	case "numeric":
		return field + " must be numeric"
	case "alphanum":
		return field + " must be alphanumeric"
	case "contains":
		return field + " must contain required value"
	case "startswith":
		return field + " must start with required value"
	case "endswith":
		return field + " must end with required value"
	default:
		return field + " failed validation on " + tag
	}
}

// IsValidationError checks if an error string looks like a go-playground validation error
func IsValidationError(errStr string) bool {
	return validationErrorRegex.MatchString(errStr)
}

// Helper functions to check for error types using errors.As

func IsNotFound(err error) bool {
	var e *ErrNotFound
	return errors.As(err, &e)
}

func IsBadRequest(err error) bool {
	var e *ErrBadRequest
	return errors.As(err, &e)
}

func IsUnauthorized(err error) bool {
	var e *ErrUnauthorized
	return errors.As(err, &e)
}

func IsForbidden(err error) bool {
	var e *ErrForbidden
	return errors.As(err, &e)
}

func IsInternalServer(err error) bool {
	var e *ErrInternalServer
	return errors.As(err, &e)
}

func IsConflict(err error) bool {
	var e *ErrConflict
	return errors.As(err, &e)
}

func IsUnprocessable(err error) bool {
	var e *ErrUnprocessable
	return errors.As(err, &e)
}
