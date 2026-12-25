package app_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/domain/insights/auditlog"
)

// The core alone, a program given no Edition, builds whole and serves none of an Edition's parts.
func TestTheCoreAloneBuildsWithNothingOfAnEdition(t *testing.T) {
	baseline(t)
	t.Setenv("SPHERICON_MODE", "selfhosted")
	t.Setenv("SPHERICON_LICENSE_KEY", "")
	t.Setenv("SPHERICON_INTERNAL_ADDR", freeAddr(t))
	a, err := app.New("test")
	require.NoError(t, err)
	t.Cleanup(func() { app.ReportShutdown(a.Shutdown(context.WithoutCancel(t.Context()))) })

	audit, err := app.EditionService[*auditlog.Log](a)
	require.NoError(t, err)
	service := httptest.NewRecorder()
	a.Internal.Handler().ServeHTTP(service, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/service/usage", nil))

	assert.False(t, audit.Licensed())
	assert.Equal(t, http.StatusNotFound, service.Code)
}

func TestTheCoreAloneRefusesTheSaaSMode(t *testing.T) {
	saas(t)

	_, err := app.New("test")

	require.ErrorContains(t, err, "SPHERICON_MODE=saas needs a license key with the `staff` feature")
}
