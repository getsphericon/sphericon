package external_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// WhatsApp's figures of messages sent and reported through Meta (ADR 0211, ADR 0286).

// acmeWhatsAppReport is the frontend's WhatsApp report of Acme over its default window.
func acmeWhatsAppReport(t *testing.T, env whatsAppEnv) siteapi.SiteAnalyticsWhatsAppPeriod {
	t.Helper()
	report, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteAnalyticsWhatsAppReport(t.Context(), siteapi.SiteAnalyticsWhatsAppReportParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID),
	})
	require.NoError(t, err)
	return report.Current
}

// A message Meta reports read, and never reported delivered, counts as delivered and as read in the
// Broadcast, in the WhatsApp report and in Subscribed people, and as no open anywhere.
func TestAWhatsAppReadOfABroadcastReachesEveryReport(t *testing.T) {
	env, c := whatsAppBroadcasts(t)
	id := draftWhatsApp(t.Context(), t, env, c, springSaleContent())
	sendWhatsApp(t, env, c, id)

	code := env.deliver(t, statusWebhook("wamid.fixture-1", "read", ""))

	require.Equal(t, http.StatusOK, code)
	broadcast, err := c.WhatsappBroadcastsReport(t.Context(), externalapi.WhatsappBroadcastsReportParams{BroadcastID: id})
	require.NoError(t, err)
	assert.Equal(t, externalapi.NewNilInt32(1), broadcast.DeliveredCount)
	assert.Equal(t, externalapi.NewNilInt32(1), broadcast.ReadCount)
	assert.Equal(t, externalapi.NewNilInt32(0), broadcast.UndeliveredCount)
	got := acmeWhatsAppReport(t, env)
	assert.Equal(t, []int32{1, 1, 1, 0}, []int32{got.Sent, got.Delivered, got.Read, got.Undelivered})
	overview, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteAnalyticsOverview(t.Context(), siteapi.SiteAnalyticsOverviewParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID),
	})
	require.NoError(t, err)
	row, found := lo.Find(overview.Channels, func(r siteapi.SiteAnalyticsOverviewChannel) bool {
		return r.Channel == siteapi.SiteAnalyticsChannelWhatsapp
	})
	require.True(t, found, "no WhatsApp row")
	assert.Equal(t, int32(1), row.Current.Sent)
	people, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteAnalyticsSubscribedPeople(t.Context(), siteapi.SiteAnalyticsSubscribedPeopleParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID),
	})
	require.NoError(t, err)
	whatsApp, found := lo.Find(people.Channels, func(r siteapi.SiteAnalyticsChannelSubscribers) bool {
		return r.Channel == siteapi.SiteAnalyticsChannelWhatsapp
	})
	require.True(t, found, "no WhatsApp part")
	assert.Equal(t, int32(1), whatsApp.Current)
}

// An Automation step's figures hold the messages read and those Meta did not deliver.
func TestAnAutomationWhatsAppStepReportsReadsAndUndelivered(t *testing.T) {
	for status, tc := range map[string]struct {
		extra string
		want  externalapi.AutomationWhatsAppFigures
	}{
		"read": {want: externalapi.AutomationWhatsAppFigures{
			Channel: externalapi.AutomationWhatsAppFiguresChannelWhatsapp, Delivered: 1, Read: 1,
		}},
		"failed": {extra: `,"errors":[{"code":131049,"title":"limit"}]`, want: externalapi.AutomationWhatsAppFigures{
			Channel: externalapi.AutomationWhatsAppFiguresChannelWhatsapp, Undelivered: 1,
		}},
	} {
		t.Run(status, func(t *testing.T) {
			env := confirmedWhatsApp(t)
			env.Meta.SetTemplates("2000000001", marketingTemplate("spring_sale"))
			c := automationClient(t, env)
			a := createAutomation(t.Context(), t, c, testhelper.ExternalTrigger("cart_abandoned"), whatsAppStep(springSaleContent()))
			require.NoError(t, publishAutomation(t.Context(), c, a))
			startOnCart(t, env)

			code := env.deliver(t, statusWebhook("wamid.fixture-1", status, tc.extra))

			require.Equal(t, http.StatusOK, code)
			report, err := c.AutomationsReport(t.Context(), externalapi.AutomationsReportParams{AutomationID: a.ID})
			require.NoError(t, err)
			require.NotEmpty(t, report.Steps)
			got, ok := report.Steps[0].Figures.OneOf.GetAutomationWhatsAppFigures()
			require.True(t, ok)
			assert.Equal(t, tc.want, got)
		})
	}
}
