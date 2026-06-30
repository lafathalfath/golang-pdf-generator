package scalar_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	_ "golangpdf/docs"
	"golangpdf/server/scalar"
)

func TestRegisterRoutes(t *testing.T) {
	r := chi.NewRouter()
	scalar.RegisterRoutes(r)

	t.Run("GET /docs returns HTML with scalar reference tag", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/docs", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Header().Get("Content-Type"), "text/html")
		assert.Contains(t, w.Body.String(), `id="api-reference"`)
	})

	t.Run("GET /docs/scalar.js returns non-empty JavaScript", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/docs/scalar.js", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Header().Get("Content-Type"), "application/javascript")
		assert.NotEmpty(t, w.Body.Bytes())
	})

	t.Run("GET /docs/openapi.json returns JSON spec", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/docs/openapi.json", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Header().Get("Content-Type"), "application/json")
		assert.NotEmpty(t, w.Body.Bytes())
	})
}
