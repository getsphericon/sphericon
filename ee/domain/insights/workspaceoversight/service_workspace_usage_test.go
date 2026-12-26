package workspaceoversight_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ee/domain/insights/usages"
	"github.com/getsphericon/sphericon/ee/eetest"
	serviceapi "github.com/getsphericon/sphericon/ee/gen/service"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func readWorkspaceUsage(t *testing.T, c *serviceapi.Client, id int64, period serviceapi.OptString) *serviceapi.WorkspaceUsageResource {
	t.Helper()
	got, err := c.ServiceWorkspaceUsageGet(t.Context(), serviceapi.ServiceWorkspaceUsageGetParams{
		WorkspaceID: testhelper.EID[serviceapi.EntityID](id), Period: period,
	})
	require.NoError(t, err)
	return got
}

func figureOf(t *testing.T, u *serviceapi.WorkspaceUsageResource, m serviceapi.UsageMetric) serviceapi.UsageFigure {
	t.Helper()
	for _, f := range u.Figures {
		if f.Metric == m {
			return f
		}
	}
	require.Failf(t, "no figure", "no %s figure", m)
	return serviceapi.UsageFigure{}
}

// The Inflight Workspace holds one send in flight, claimed at FixturesNow, and no sent message: the
// clock stands there, in the month the claim was taken.
func TestAServiceReadsOneWorkspacesLiveUsageWithItsInFlightSends(t *testing.T) {
	h := newHarness(t)
	now := h.env.FixturesNow().UTC()
	h.clock.Set(now)

	got := readWorkspaceUsage(t, eetest.ServiceClient(t, h.env, primary), fixtures.InflightID, serviceapi.OptString{})

	assert.Equal(t, usages.PeriodOf(now).Format("2006-01"), got.Period)
	assert.Equal(t, testhelper.EID[serviceapi.EntityID](fixtures.InflightID), got.WorkspaceID)
	sent := figureOf(t, got, serviceapi.UsageMetricEmailsSent)
	assert.False(t, sent.Final)
	assert.WithinDuration(t, now, time.Time(sent.ComputedAt), time.Second)
	assert.EqualValues(t, 0, sent.Value, "the in-flight send is not counted as sent")
	inFlight := figureOf(t, got, serviceapi.UsageMetricInFlightSends)
	assert.EqualValues(t, 1, inFlight.Value)
	metrics := lo.Map(got.Figures, func(f serviceapi.UsageFigure, _ int) serviceapi.UsageMetric { return f.Metric })
	assert.ElementsMatch(t, []serviceapi.UsageMetric{
		serviceapi.UsageMetricEmailsSent, serviceapi.UsageMetricInFlightSends, serviceapi.UsageMetricContacts,
	}, metrics, "one figure per metric, nothing about price or plan")
}

func TestAServiceReadsOneWorkspacesClosedPeriodAsFinalSnapshots(t *testing.T) {
	h := newHarness(t)

	got := readWorkspaceUsage(t, eetest.ServiceClient(t, h.env, primary), fixtures.AcmeID, serviceapi.NewOptString("2025-12")) // AcmeUsageSnapshot

	assert.Equal(t, "2025-12", got.Period)
	require.NotEmpty(t, got.Figures)
	for _, f := range got.Figures {
		assert.True(t, f.Final, string(f.Metric))
	}
}

func TestReadingTheUsageOfAnUnknownWorkspaceIsNotFound(t *testing.T) {
	h := newHarness(t)

	_, err := eetest.ServiceClient(t, h.env, primary).ServiceWorkspaceUsageGet(t.Context(), serviceapi.ServiceWorkspaceUsageGetParams{WorkspaceID: testhelper.EID[serviceapi.EntityID](999999)})
	eetest.ServiceRefusal(t, err, http.StatusNotFound)
}

func TestReadingOneWorkspacesUsageNeedsTheReadUsageScope(t *testing.T) {
	h := newHarness(t)

	rec := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/service/workspaces/1/usage", nil)
	req.Header.Set("Authorization", "Bearer "+holdsOnly)
	h.env.Internal.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusForbidden, rec.Code)

	got := readWorkspaceUsage(t, eetest.ServiceClient(t, h.env, readOnly), fixtures.AcmeID, serviceapi.OptString{})
	assert.NotNil(t, got)
}

func TestWithoutALicenseTheWorkspaceUsageRouteIsNotServed(t *testing.T) {
	env := eetest.Setup(t, eetest.WithoutLicense())

	rec := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/service/workspaces/1/usage", nil)
	req.Header.Set("Authorization", "Bearer "+primary)
	env.Server.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusNotFound, rec.Code)
	internal := httptest.NewRecorder()
	env.Internal.ServeHTTP(internal, req)
	assert.Equal(t, http.StatusNotFound, internal.Code, "the internal listener routes no service endpoint without the license")
}
