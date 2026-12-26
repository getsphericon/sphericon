package workspaceoversight_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/getsphericon/sphericon/ee/eetest"
	"github.com/getsphericon/sphericon/internal/testhelper"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ee/domain/insights/usages"
	serviceapi "github.com/getsphericon/sphericon/ee/gen/service"
	"github.com/getsphericon/sphericon/internal/fixtures"
)

// usageOf is the figure of a metric of a Workspace in a page of the usage read.
func usageOf(t *testing.T, page *serviceapi.ServiceUsageListOK, workspaceID int64, metric serviceapi.UsageMetric) serviceapi.UsageFigure {
	t.Helper()
	for _, w := range page.Items {
		if w.WorkspaceID != testhelper.EID[serviceapi.EntityID](workspaceID) {
			continue
		}
		for _, f := range w.Figures {
			if f.Metric == metric {
				return f
			}
		}
	}
	require.Failf(t, "no figure", "workspace %s has no %s figure", workspaceID, metric)
	return serviceapi.UsageFigure{}
}

// usageWorkspaceIDs is the Workspace of each item of a usage page, in the page's order.
func usageWorkspaceIDs(items []serviceapi.WorkspaceUsageResource) []serviceapi.EntityID {
	return lo.Map(items, func(w serviceapi.WorkspaceUsageResource, _ int) serviceapi.EntityID { return w.WorkspaceID })
}

func readUsage(t *testing.T, c *serviceapi.Client, params serviceapi.ServiceUsageListParams) *serviceapi.ServiceUsageListOK {
	t.Helper()
	res, err := c.ServiceUsageList(t.Context(), params)
	require.NoError(t, err)
	page := res
	return page
}

func TestAServiceReadsLiveUsageOfTheCurrentPeriodByDefault(t *testing.T) {
	h := newHarness(t)
	now := h.env.FixturesNow().UTC()
	h.clock.Set(now)

	page := readUsage(t, eetest.ServiceClient(t, h.env, primary), serviceapi.ServiceUsageListParams{PageSize: serviceapi.NewOptInt32(100)})

	// The Inflight Workspace's live figures of the current period count a send in flight, claimed at FixturesNow.
	sent := usageOf(t, page, fixtures.InflightID, serviceapi.UsageMetricEmailsSent)
	assert.False(t, sent.Final)
	assert.WithinDuration(t, now, time.Time(sent.ComputedAt), time.Second)
	inFlight := usageOf(t, page, fixtures.InflightID, serviceapi.UsageMetricInFlightSends)
	assert.EqualValues(t, 1, inFlight.Value, "the in-flight send is its own figure")
	assert.Equal(t, usages.PeriodOf(now).Format("2006-01"), page.Items[0].Period)
}

func TestAServiceReadsAClosedPeriodAsFinalSnapshots(t *testing.T) {
	h := newHarness(t)

	page := readUsage(t, eetest.ServiceClient(t, h.env, primary), serviceapi.ServiceUsageListParams{
		Period: serviceapi.NewOptString("2025-12"), // AcmeUsageSnapshot
	})

	require.NotEmpty(t, page.Items)
	sent := usageOf(t, page, fixtures.AcmeID, serviceapi.UsageMetricEmailsSent)
	assert.True(t, sent.Final)
	assert.EqualValues(t, 7, sent.Value)
	assert.Equal(t, "2025-12", page.Items[0].Period)
}

func TestTheUsageReadIsPageable(t *testing.T) {
	h := newHarness(t)
	h.clock.Set(h.env.FixturesNow())

	first := readUsage(t, eetest.ServiceClient(t, h.env, primary), serviceapi.ServiceUsageListParams{PageSize: serviceapi.NewOptInt32(1)})
	second := readUsage(t, eetest.ServiceClient(t, h.env, primary), serviceapi.ServiceUsageListParams{PageSize: serviceapi.NewOptInt32(1), Page: serviceapi.NewOptInt32(2)})

	// weak assert: a precondition of the page walk, whose two pages are asserted by identity below; a total is not what is under test
	require.Greater(t, first.TotalPages, int32(1))
	// The Workspaces are listed by id.
	assert.Equal(t, []serviceapi.EntityID{testhelper.EID[serviceapi.EntityID](fixtures.InflightID)}, usageWorkspaceIDs(first.Items))
	assert.Equal(t, []serviceapi.EntityID{testhelper.EID[serviceapi.EntityID](fixtures.UsageLiveID)}, usageWorkspaceIDs(second.Items))
}

func TestTheUsageReadNeedsTheReadUsageScope(t *testing.T) {
	h := newHarness(t)

	rec := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/service/usage", nil)
	req.Header.Set("Authorization", "Bearer "+holdsOnly)
	h.env.Internal.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusForbidden, rec.Code)

	rec = httptest.NewRecorder()
	req = httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/service/usage", nil)
	h.env.Internal.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusUnauthorized, rec.Code)

	page := readUsage(t, eetest.ServiceClient(t, h.env, readOnly), serviceapi.ServiceUsageListParams{})
	assert.NotNil(t, page, "a read-only credential carries the scope")
}

func TestAMalformedPeriodIsRefusedAndThePublicPortHasNoUsageRoute(t *testing.T) {
	h := newHarness(t)

	rec := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/service/usage?period=2027-13", nil)
	req.Header.Set("Authorization", "Bearer "+primary)
	h.env.Internal.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusBadRequest, rec.Code)

	rec = httptest.NewRecorder()
	req = httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/service/usage", nil)
	req.Header.Set("Authorization", "Bearer "+primary)
	h.env.Server.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusNotFound, rec.Code)
	assert.NotContains(t, rec.Body.String(), "figures")
}
