package site_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The traffic the dashboard judges is in fixtures/events.yml (the Needs attention tests name it too):
// a test moves the clock back to the day Vandelay's mail domain had 10 hard bounces of 200 sent over
// the last 7 days, the deliverability warning's limit.
const warningDay = 79

func daysAgo(days int) func() time.Time {
	return func() time.Time { return time.Now().Add(-time.Duration(days) * 24 * time.Hour) }
}

// The warning is the use case's (internal/usecase/needsattentionreport); the dashboard shows its rate as
// the report holds it.
func TestTheDashboardShowsTheDeliverabilityWarningLiveWithNoLicense(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithoutLicense(), testhelper.WithClock(daysAgo(warningDay)))
	art := env.SiteActor(t, fixtures.VandelayOwnerArtEmail)
	params := siteapi.SiteAttentionGetParams{WorkspaceID: eid(fixtures.VandelayID)}

	attention, err := art.SiteAttentionGet(t.Context(), params)

	require.NoError(t, err)
	warnings := lo.Filter(attention.Items, func(i siteapi.SiteAttentionItem, _ int) bool {
		return i.Kind == siteapi.AttentionKindDeliverabilityWarning
	})
	domains := lo.Map(warnings, func(i siteapi.SiteAttentionItem, _ int) string { return i.Abuse.Value.Domain })
	require.Equal(t, []string{"mail.vandelay.test"}, domains)
	assert.Equal(t, siteapi.AttentionSeverityDegraded, warnings[0].Severity)
	assert.Equal(t, siteapi.AbuseWarning{
		Domain: "mail.vandelay.test", Metric: siteapi.AbuseMetricBounce, Rate: 0.05, Count: 10, Total: 200,
	}, warnings[0].Abuse.Value)
}

func TestSiteWorkspacesGetCarriesTheSupportContactOfASuspendedWorkspace(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) { c.SupportEmail = "support@sphericon.test" }))

	for name, tc := range map[string]struct {
		email       string
		workspaceID int64
		contact     siteapi.NilString
	}{
		"for its banner":                     {fixtures.FrozenOwnerEmail, fixtures.FrozenID, siteapi.NewNilString("support@sphericon.test")},
		"and none of a Workspace that sends": {fixtures.OwnerJohnEmail, fixtures.AcmeID, siteapi.NilString{Null: true}},
	} {
		t.Run(name, func(t *testing.T) {
			owner := env.SiteActor(t, tc.email)
			params := siteapi.SiteWorkspacesGetParams{WorkspaceID: eid(tc.workspaceID)}

			workspace, err := owner.SiteWorkspacesGet(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tc.contact, workspace.SupportEmail)
		})
	}
}
