package app_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"github.com/samber/do/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/domain/insights/auditlog"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The core alone, a program given no Edition, builds whole and serves none of an Edition's parts.
func TestTheCoreAloneBuildsWithNothingOfAnEdition(t *testing.T) {
	baseline(t)
	t.Setenv("SPHERICON_MODE", "selfhosted")
	t.Setenv("SPHERICON_INTERNAL_ADDR", unboundAddr)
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

func TestTheCoreAloneRefusesTheSaaSModeInProduction(t *testing.T) {
	saas(t)

	_, err := app.New(config.EnvProduction)

	require.ErrorContains(t, err, "SPHERICON_MODE=saas needs an Edition that grants the `staff` feature")
}

// The dev stack runs the core alone in the saas Mode (ADR 0060).
func TestADevBuildOfTheCoreAloneStartsInTheSaaSMode(t *testing.T) {
	saas(t)

	a, err := app.New(config.EnvDevelopment)

	require.NoError(t, err)
	app.ReportShutdown(a.Shutdown(t.Context()))
}

// A program outside the core's tree brings the frontend it built, which the core serves in place of its
// own.
func TestTheServerServesTheFrontendOfItsEdition(t *testing.T) {
	const page = "<!doctype html><title>of the Edition</title>"
	env := testhelper.Setup(t, testhelper.WithEditionOverride(func(i do.Injector) {
		do.OverrideValue(i, app.EditionParts{Frontend: fstest.MapFS{"index.html": {Data: []byte(page)}}})
	}))

	got := testhelper.ServeHandler(env.Server, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil))

	assert.Equal(t, http.StatusOK, got.Code)
	assert.Contains(t, got.Body.String(), "of the Edition")
}
