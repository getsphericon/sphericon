package tracking_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestAnalyticsCountsMachineOpenedMessagesBesideHumanOpens(t *testing.T) {
	env := testhelper.Setup(t)
	client := env.SiteActor(t, fixtures.OwnerJohnEmail)
	email := func() *siteapi.SiteAnalyticsEmailReport {
		t.Helper()
		report, err := client.SiteAnalyticsEmailReport(t.Context(), siteapi.SiteAnalyticsEmailReportParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
		require.NoError(t, err)
		return report
	}
	hours := func() *siteapi.SiteAnalyticsOpensByHour {
		t.Helper()
		report, err := client.SiteAnalyticsOpensByHour(t.Context(), siteapi.SiteAnalyticsOpensByHourParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
		require.NoError(t, err)
		return report
	}
	before, beforeHours := email(), hours()
	first := openPath(t, env, fixtures.OutboundMessageUnengagedFirstID)
	hit(t, env, first, scannerUA, personAddr)
	hit(t, env, first, personUA, relayAddr)
	hit(t, env, openPath(t, env, fixtures.OutboundMessageUnengagedSecondID), scannerUA, personAddr)
	hit(t, env, openPath(t, env, fixtures.OutboundMessageWelcomeID), scannerUA, personAddr)        // transactional
	hit(t, env, openPath(t, env, fixtures.OutboundMessageTrackingSampleID), scannerUA, personAddr) // outside both periods
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})

	after, afterHours := email(), hours()
	want := before.Current
	want.MachineOpened = siteapi.OpenCount{Value: 2, Confidence: siteapi.FigureConfidenceLow}
	assert.Equal(t, want, after.Current, "only the distinct machine-opened messages in the send cohort change")
	assert.Equal(t, before.Previous, after.Previous)
	assert.Equal(t, before.Timeseries, after.Timeseries)
	assert.Equal(t, beforeHours, afterHours)

	wantOpened := before.Current.Opened.Value + 1
	hit(t, env, first, personUA, personAddr)
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	both := email()
	assert.Equal(t, want.MachineOpened, both.Current.MachineOpened)
	assert.Equal(t, wantOpened, both.Current.Opened.Value)
}
