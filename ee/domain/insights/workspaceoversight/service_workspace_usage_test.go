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
	serviceapi "github.com/getsphericon/sphericon/gen/service"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func readWorkspaceUsage(t *testing.T, c *serviceapi.Client, id int64, period serviceapi.OptString) *serviceapi.WorkspaceUsageResource {
	t.Helper()
	got, err := c.ServiceWorkspaceUsageGet(t.Context(), serviceapi.ServiceWorkspaceUsageGetParams{
		WorkspaceId: testhelper.EID[serviceapi.EntityId](id), Period: period,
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

func TestAServiceReadsOneWorkspacesLiveUsageWithItsInFlightSends(t *testing.T) {
	h := newHarness(t)
	now := time.Now().UTC()
	// The fixture's pending message holds a claim from a day ago: before the send is in flight, its
	// claim is moved out of the period.
	h.env.ClaimOutbound(t.Context(), fixtures.AcmeID, fixtures.OutboundMessageStaleClaimID, now.AddDate(0, -2, 0))
	h.env.RefreshUsage(t, now)
	first := readWorkspaceUsage(t, h.env.ServiceClient(t, primary), fixtures.AcmeID, serviceapi.OptString{})
	before := figureOf(t, first, serviceapi.UsageMetricEmailsSent)
	inFlightBefore := figureOf(t, first, serviceapi.UsageMetricInFlightSends)

	h.env.ClaimOutbound(t.Context(), fixtures.AcmeID, fixtures.OutboundMessageStaleClaimID, now)
	h.env.RefreshUsage(t, now)

	got := readWorkspaceUsage(t, h.env.ServiceClient(t, primary), fixtures.AcmeID, serviceapi.OptString{})
	assert.Equal(t, usages.PeriodOf(now).Format("2006-01"), got.Period)
	assert.Equal(t, testhelper.EID[serviceapi.EntityId](fixtures.AcmeID), got.WorkspaceId)
	sent := figureOf(t, got, serviceapi.UsageMetricEmailsSent)
	assert.False(t, sent.Final)
	assert.WithinDuration(t, now, time.Time(sent.ComputedAt), time.Minute)
	assert.Equal(t, before.Value, sent.Value, "the in-flight send is not counted as sent")
	inFlight := figureOf(t, got, serviceapi.UsageMetricInFlightSends)
	assert.Equal(t, inFlightBefore.Value+1, inFlight.Value)
	metrics := lo.Map(got.Figures, func(f serviceapi.UsageFigure, _ int) serviceapi.UsageMetric { return f.Metric })
	assert.ElementsMatch(t, []serviceapi.UsageMetric{
		serviceapi.UsageMetricEmailsSent, serviceapi.UsageMetricInFlightSends, serviceapi.UsageMetricContacts,
	}, metrics, "one figure per metric, nothing about price or plan")
}

func TestAServiceReadsOneWorkspacesClosedPeriodAsFinalSnapshots(t *testing.T) {
	h := newHarness(t)

	got := readWorkspaceUsage(t, h.env.ServiceClient(t, primary), fixtures.AcmeID, serviceapi.NewOptString("2025-12")) // AcmeUsageSnapshot

	assert.Equal(t, "2025-12", got.Period)
	require.NotEmpty(t, got.Figures)
	for _, f := range got.Figures {
		assert.True(t, f.Final, string(f.Metric))
	}
}

func TestReadingTheUsageOfAnUnknownWorkspaceIsNotFound(t *testing.T) {
	h := newHarness(t)

	_, err := h.env.ServiceClient(t, primary).ServiceWorkspaceUsageGet(t.Context(), serviceapi.ServiceWorkspaceUsageGetParams{WorkspaceId: testhelper.EID[serviceapi.EntityId](999999)})
	testhelper.ServiceRefusal(t, err, http.StatusNotFound)
}

func TestReadingOneWorkspacesUsageNeedsTheReadUsageScope(t *testing.T) {
	h := newHarness(t)

	rec := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/service/workspaces/1/usage", nil)
	req.Header.Set("Authorization", "Bearer "+holdsOnly)
	h.env.Internal.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusForbidden, rec.Code)

	got := readWorkspaceUsage(t, h.env.ServiceClient(t, readOnly), fixtures.AcmeID, serviceapi.OptString{})
	assert.NotNil(t, got)
}

func TestWithoutALicenseTheWorkspaceUsageRouteIsNotServed(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithoutLicense())

	rec := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/service/workspaces/1/usage", nil)
	req.Header.Set("Authorization", "Bearer "+primary)
	env.Server.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusNotFound, rec.Code)
	internal := httptest.NewRecorder()
	env.Internal.ServeHTTP(internal, req)
	assert.Equal(t, http.StatusNotFound, internal.Code, "the internal listener routes no service endpoint without the license")
}
