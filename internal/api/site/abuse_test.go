package site_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/needsattentionreport"
)

// The traffic the dashboard judges is in fixtures/events.yml (the Needs attention tests name it too):
// a test moves the clock back to the day Vandelay's mail domain had 10 hard bounces of 200 sent over
// the last 7 days, the deliverability warning's limit.
const warningDay = 79

func daysAgo(days int) func() time.Time {
	return func() time.Time { return time.Now().Add(-time.Duration(days) * 24 * time.Hour) }
}

// warning is the deliverability warning among what needs attention in the Workspace, nil when
// there is none.
func warning(t *testing.T, env *testhelper.TestEnv, email string, workspaceID siteapi.EntityId) *siteapi.SiteAttentionItem {
	t.Helper()
	items := attentionOf(t, env.SiteActor(t, email), workspaceID)
	found, ok := lo.Find(items, func(i siteapi.SiteAttentionItem) bool {
		return i.Kind == siteapi.AttentionKindDeliverabilityWarning
	})
	return lo.Ternary(ok, &found, nil)
}

// The warning the report reads is the use case's (internal/usecase/needsattentionreport); the
// dashboard shows its rate as the report holds it.
func TestTheDashboardShowsTheDeliverabilityWarningLiveWithNoLicense(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithoutLicense(), testhelper.WithClock(daysAgo(warningDay)))
	held, ok := lo.Find(reportOf(t, env, fixtures.VandelayID), func(i needsattentionreport.Item) bool {
		return i.Kind == needsattentionreport.KindDeliverabilityWarning
	})
	require.True(t, ok)

	item := warning(t, env, fixtures.VandelayOwnerArtEmail, testhelper.EID[siteapi.EntityId](fixtures.VandelayID))

	require.NotNil(t, item)
	assert.Equal(t, siteapi.AttentionSeverityDegraded, item.Severity)
	abuse := item.Abuse.Value
	assert.Equal(t, held.Abuse.Domain, abuse.Domain)
	assert.Equal(t, siteapi.AbuseMetricBounce, abuse.Metric)
	assert.InDelta(t, held.Abuse.Rate(), abuse.Rate, 1e-9)
	assert.EqualValues(t, 10, abuse.Count)
	assert.EqualValues(t, 200, abuse.Total)
}

func TestASuspendedWorkspaceCarriesTheSupportContactForItsBanner(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) { c.SupportEmail = "support@sphericon.test" }))
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	active := workspaceOf(t, c, testhelper.EID[siteapi.EntityId](fixtures.AcmeID))
	// test writes: the suspension is the transition under test: the banner contact is read before and after it
	_, err := testhelper.Module[*suspension.Suspender](env).Suspend(t.Context(), fixtures.AcmeID, suspension.SuspendInput{By: suspension.System, Reason: "complaint rate"})
	require.NoError(t, err)
	suspended := workspaceOf(t, c, testhelper.EID[siteapi.EntityId](fixtures.AcmeID))

	assert.True(t, active.SupportEmail.Null, "a Workspace that can send needs no appeal address")
	assert.Equal(t, "support@sphericon.test", suspended.SupportEmail.Value)
}
