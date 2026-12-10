package server_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestExternalAPIAnswersOnlyUnderItsVersion(t *testing.T) {
	env := testhelper.Setup(t)
	get := func(path string) *httptest.ResponseRecorder {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
		req.Header.Set("Authorization", "Bearer "+anchorBearer())
		return env.Serve(req)
	}

	assert.Equal(t, http.StatusOK, get("/api/v1/auth/me").Code)
	for _, old := range []string{"/api/auth/me", "/api/contacts", "/api/", "/api/v2/auth/me"} {
		rec := get(old)
		assert.Equal(t, http.StatusNotFound, rec.Code, old)
		assert.NotContains(t, rec.Header().Get("Content-Type"), "text/html", "%s never falls through to the app's page", old)
	}
}
