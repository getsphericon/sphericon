package server_test

import (
	"net/http"
	"testing"

	"github.com/oklog/ulid/v2"
	"github.com/stretchr/testify/assert"
)

// A recovered panic answers a 500 problem with the request id, although the recoverer sits outside
// the request id (ADR 0025 order).
func TestAPanicIsAnswered500WithTheRequestID(t *testing.T) {
	h := internalServer(t, http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("boom") }))

	rec := serveRequest(t, h, http.MethodGet, "/service/explode", map[string]string{"X-Request-ID": "req-abc"})

	assert.Equal(t, "service", rec.Header().Get("X-Test-Renderer"))
	assert.Equal(t, http.StatusInternalServerError, rec.Code)
	assert.Equal(t, "application/problem+json", rec.Header().Get("Content-Type"))
	_, err := ulid.ParseStrict(rec.Header().Get("X-Request-ID"))
	assert.NoError(t, err)
}
