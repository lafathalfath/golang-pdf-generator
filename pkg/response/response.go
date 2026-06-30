package response

import (
	"encoding/json"
	"net/http"

	pkgerrors "golangpdf/pkg/errors"

	"github.com/rs/zerolog/log"
)

type Response struct {
	StatusCode int    `json:"status_code"`
	Message    string `json:"message"`
	Data       any    `json:"data,omitempty"`
}

// ValidationErrorResponse is used when validation fails
type ValidationErrorResponse struct {
	StatusCode int                              `json:"status_code"`
	Message    string                           `json:"message"`
	Errors     []pkgerrors.ValidationFieldError `json:"errors"`
}

func WriteResponse(w http.ResponseWriter, err error, data any) {
	w.Header().Set("Content-Type", "application/json")

	var statusCode int
	var message string

	switch e := err.(type) {
	case *pkgerrors.ErrValidation:
		// Handle structured validation errors
		w.WriteHeader(http.StatusBadRequest)
		resp := ValidationErrorResponse{
			StatusCode: http.StatusBadRequest,
			Message:    "validation failed",
			Errors:     e.Errors,
		}
		if err := json.NewEncoder(w).Encode(resp); err != nil {
			log.Error().Err(err).Msg("response: failed to encode validation error json")
		}
		return
	case *pkgerrors.ErrBadRequest:
		statusCode = http.StatusBadRequest
		message = err.Error()

		// Check if this is actually a validation error disguised as bad request
		if pkgerrors.IsValidationError(message) {
			w.WriteHeader(http.StatusBadRequest)
			resp := ValidationErrorResponse{
				StatusCode: http.StatusBadRequest,
				Message:    "validation failed",
				Errors:     pkgerrors.ParseValidationErrors(message),
			}
			if err := json.NewEncoder(w).Encode(resp); err != nil {
				log.Error().Err(err).Msg("response: failed to encode validation error json")
			}
			return
		}
	case *pkgerrors.ErrNotFound:
		statusCode = http.StatusNotFound
		message = err.Error()
	case *pkgerrors.ErrUnauthorized:
		statusCode = http.StatusUnauthorized
		message = err.Error()
	case *pkgerrors.ErrForbidden:
		statusCode = http.StatusForbidden
		message = err.Error()
	case *pkgerrors.ErrInternalServer:
		statusCode = http.StatusInternalServerError
		message = err.Error()
	case *pkgerrors.ErrConflict:
		statusCode = http.StatusConflict
		message = err.Error()
	case *pkgerrors.ErrUnprocessable:
		statusCode = http.StatusUnprocessableEntity
		message = err.Error()
	case nil:
		statusCode = http.StatusOK
		message = "success"
	default:
		statusCode = http.StatusInternalServerError
		message = "internal server error"
	}

	w.WriteHeader(statusCode)
	resp := Response{StatusCode: statusCode, Message: message, Data: data}
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Error().Err(err).Msg("response: failed to encode json")
	}
}
