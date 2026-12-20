package server_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/server"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// bearerStub admits one token, so a refused request is told from an admitted one.
type bearerStub struct{}

func (bearerStub) HandleBearerAuth(ctx context.Context, _ externalapi.OperationName, t externalapi.BearerAuth) (context.Context, error) {
	if t.Token != "good" {
		return ctx, errors.New("refused")
	}
	return ctx, nil
}

func (bearerStub) HandleBootstrapTokenAuth(ctx context.Context, _ externalapi.OperationName, _ externalapi.BootstrapTokenAuth) (context.Context, error) {
	return ctx, errors.New("refused")
}

func TestADeprecatedOperationAnswersDeprecationAndSunset(t *testing.T) {
	srv, err := externalapi.NewServer(externalapi.UnimplementedHandler{}, bearerStub{}, externalapi.WithPathPrefix("/api"))
	require.NoError(t, err)
	handler := server.DeprecationHeaders(srv, map[externalapi.OperationName]server.Retirement{
		externalapi.AuthMeGetOperation: {Deprecated: server.Day(2027, 1, 15), Sunset: server.Day(2027, 7, 1)},
	}, srv)
	get := func(path, bearer string) *httptest.ResponseRecorder {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
		req.Header.Set("Authorization", "Bearer "+bearer)
		return testhelper.ServeHandler(handler, req)
	}

	for name, rec := range map[string]*httptest.ResponseRecorder{
		"a success": get("/api/me", "good"),
		"a refusal": get("/api/me", "bad"),
	} {
		assert.Equal(t, "@1799971200", rec.Header().Get("Deprecation"), "%s: RFC 9745, the day as a Unix time", name)
		assert.Equal(t, "Thu, 01 Jul 2027 00:00:00 GMT", rec.Header().Get("Sunset"), "%s: RFC 8594, an HTTP-date", name)
	}
	current := get("/api/workspace", "good")
	assert.Empty(t, current.Header().Values("Deprecation"), "an operation that is not deprecated")
	assert.Empty(t, current.Header().Values("Sunset"))
}
