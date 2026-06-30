package response_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	pkgerrors "golangpdf/pkg/errors"
	"golangpdf/pkg/response"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWriteResponse_Success(t *testing.T) {
	w := httptest.NewRecorder()
	response.WriteResponse(w, nil, map[string]string{"key": "value"})

	assert.Equal(t, http.StatusOK, w.Code)
	var resp response.Response
	require.NoError(t, json.NewDecoder(w.Body).Decode(&resp))
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, "success", resp.Message)
}

func TestWriteResponse_NotFound(t *testing.T) {
	w := httptest.NewRecorder()
	response.WriteResponse(w, pkgerrors.NewErrNotFound("user not found"), nil)

	assert.Equal(t, http.StatusNotFound, w.Code)
	var resp response.Response
	require.NoError(t, json.NewDecoder(w.Body).Decode(&resp))
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	assert.Equal(t, "user not found", resp.Message)
}

func TestWriteResponse_BadRequest(t *testing.T) {
	w := httptest.NewRecorder()
	response.WriteResponse(w, pkgerrors.NewErrBadRequest("invalid input"), nil)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestWriteResponse_Unauthorized(t *testing.T) {
	w := httptest.NewRecorder()
	response.WriteResponse(w, pkgerrors.NewErrUnauthorized("unauthorized"), nil)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestWriteResponse_Forbidden(t *testing.T) {
	w := httptest.NewRecorder()
	response.WriteResponse(w, pkgerrors.NewErrForbidden("forbidden"), nil)

	assert.Equal(t, http.StatusForbidden, w.Code)
}

func TestWriteResponse_InternalServer(t *testing.T) {
	w := httptest.NewRecorder()
	response.WriteResponse(w, pkgerrors.NewErrInternalServer("internal error"), nil)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestWriteResponse_Conflict(t *testing.T) {
	w := httptest.NewRecorder()
	response.WriteResponse(w, pkgerrors.NewErrConflict("already exists"), nil)

	assert.Equal(t, http.StatusConflict, w.Code)
}

func TestWriteResponse_ValidationError(t *testing.T) {
	w := httptest.NewRecorder()
	validationErrors := []pkgerrors.ValidationFieldError{
		{Field: "UserName", Tag: "required", Message: "UserName is required"},
		{Field: "Email", Tag: "email", Message: "Email must be a valid email address"},
	}
	response.WriteResponse(w, pkgerrors.NewErrValidation(validationErrors), nil)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var resp response.ValidationErrorResponse
	require.NoError(t, json.NewDecoder(w.Body).Decode(&resp))
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	assert.Equal(t, "validation failed", resp.Message)
	assert.Len(t, resp.Errors, 2)
	assert.Equal(t, "UserName", resp.Errors[0].Field)
	assert.Equal(t, "required", resp.Errors[0].Tag)
}
